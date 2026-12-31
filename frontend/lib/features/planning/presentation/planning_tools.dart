import 'package:finishline/design_system/localization/deep_localization.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../design_system/components/controls.dart';
import '../../../design_system/components/feedback.dart';
import '../../../design_system/components/section_navigation.dart';
import '../../../design_system/layout/adaptive_layout.dart';
import '../../../design_system/motion/motion_policy.dart';
import '../../../design_system/surfaces/ambient_backdrop.dart';
import '../../../design_system/surfaces/glass_surface.dart';
import '../../../design_system/tokens/geometry.dart';
import '../../workspace/presentation/workspace_screen.dart'
    show workspaceChangesProvider;
import '../application/planning_defaults.dart';
import '../application/planning_repository.dart';
import '../domain/planning_data.dart';
import '../../../core/configuration/time_zone_preferences.dart';
import 'planning_components.dart';
import 'planning_dialog.dart';
import 'plan_date_picker.dart';

enum PlanningSection { calendar, schedule, history }

class PlanningScreen extends ConsumerStatefulWidget {
  const PlanningScreen({
    super.key,
    this.initialProjectId,
    this.embedded = false,
  });

  final String? initialProjectId;

  final bool embedded;

  @override
  ConsumerState<PlanningScreen> createState() => _PlanningScreenState();
}

class _PlanningScreenState extends ConsumerState<PlanningScreen> {
  PlanningSection _section = PlanningSection.calendar;

  PlanningMap? _calendar;
  PlanningMap? _history;
  PlanningMap? _version;
  PlanningMap? _comparison;
  PlanningMap? _proposal;

  late AppLocalizations _copy;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    _copy = context.l10n;
  }

  String? _strategy;
  String? _projectTitle;
  String? _error;
  String? _notice;

  String _zone = 'UTC';
  String _date = '';

  int _days = 1;
  int _selectedDay = 0;

  bool _busy = false;

  PlanningPreferences _preferences = const PlanningPreferences();

  String? get _projectId => widget.initialProjectId;

  List<PlanningMap> get _calendarDays => _calendar?.rows('days') ?? const [];

  PlanningMap? get _day {
    final days = _calendarDays;

    if (_selectedDay >= days.length) {
      return null;
    }

    return days[_selectedDay];
  }

  String get _planDate => _day?.text('date') ?? _date;

  PlanningMap get _scope => {
    'project_id': _projectId,
    'date': _planDate,
    'timezone': _zone,
  };

  PlanningMap? get _candidate {
    final proposal = _proposal;
    final strategy = _strategy;

    if (proposal == null || strategy == null) {
      return null;
    }

    for (final item in proposal.rows('candidates')) {
      if (item.text('strategy') == strategy) {
        return item;
      }
    }

    return null;
  }

  @override
  void initState() {
    super.initState();

    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) {
        _initialize();
      }
    });
  }

  Future<void> _run(
    Future<void> Function(PlanningRepository repository) operation,
  ) async {
    if (!mounted || _busy) {
      return;
    }

    final repository = ref.read(planningRepositoryProvider);

    setState(() {
      _busy = true;
      _error = null;
    });

    try {
      await operation(repository);
    } catch (error) {
      if (mounted) {
        setState(() {
          _error =
              _copy.deepNativeOperationCouldNotBeCompleted(_copy.deepError(error));
        });
      }
    } finally {
      if (mounted) {
        setState(() {
          _busy = false;
        });
      }
    }
  }

  Future<void> _initialize() async {
    final defaultZone = TimeZoneScope.defaultOf(context);

    await _run((repository) async {
      final projectId = _projectId;

      _zone = defaultZone;

      try {
        final defaults = await ref.read(planningDefaultsStoreProvider).load();

        if (!mounted) return;

        _preferences = defaults;
      } catch (_) {
        if (!mounted) return;

        _preferences = const PlanningPreferences();
      }

      if (projectId != null) {
        final project = await repository.request('project.get', {
          'id': projectId,
        });

        if (!mounted) return;

        final timezone = project.optionalText('timezone');

        if (supportedTimeZone(timezone) == null) {
          throw FormatException(
            _copy.deepTheProjectTimeZoneIsInvalid,
          );
        }

        setState(() {
          _projectTitle = project.text('title');

          // Preserve the project's exact saved identifier.
          _zone = timezone!;
        });
      }

      await _refreshData(repository);
    });
  }

  Future<void> _refreshHistory(
    PlanningRepository repository, {
    int before = 0,
  }) async {
    if (_projectId == null || _planDate.isEmpty) {
      return;
    }

    final data = await repository.request('planning.history', {
      ..._scope,
      'before_version': before,
    });

    if (!mounted) {
      return;
    }

    setState(() {
      _history = data;
    });
  }

  Future<void> _refreshData(PlanningRepository repository) async {
    final data = await repository.request('planning.calendar', {
      'date': _date,
      'timezone': _zone,
      'days': _days,
    });

    if (!mounted) {
      return;
    }

    setState(() {
      _calendar = data;
      _date = data.text('date');

      if (_selectedDay >= data.rows('days').length) {
        _selectedDay = 0;
      }
    });

    await _refreshHistory(repository);
  }

  void _clearReview() {
    _version = null;
    _comparison = null;
    _proposal = null;
    _strategy = null;
    _history = null;
  }

  Future<void> _changePeriod({String? date, String? zone, int? days}) async {
    if (_busy) {
      return;
    }

    setState(() {
      _date = date ?? _date;
      _zone = zone ?? _zone;
      _days = days ?? _days;
      _selectedDay = 0;
      _calendar = null;
      _notice = null;
      _clearReview();
    });

    await _run(_refreshData);
  }

  Future<void> _selectDay(int index) async {
    if (_busy || index == _selectedDay) {
      return;
    }

    setState(() {
      _selectedDay = index;
      _clearReview();
    });

    await _run(_refreshHistory);
  }

  Future<void> _selectDate() async {
  final nativeToday = _calendar?.optionalText('today');

  final today = DateTime.tryParse(
        nativeToday ?? '',
      ) ??
      DateTime.now();

  final initialDate = DateTime.tryParse(
        _date.isEmpty ? nativeToday ?? '' : _date,
      ) ??
      today;

  final result = await showPlanDatePicker(
    context: context,
    initialDate: initialDate,
    currentDate: today,
    firstDate: DateTime.utc(2000),
    lastDate: DateTime.utc(2100, 12, 31),
  );

  if (result == null || !mounted) {
    return;
  }

  await _changePeriod(
    date: result.toIso8601String().substring(0, 10),
  );
}

  Future<void> _moveDate(int direction) async {
    final current = DateTime.tryParse(_date);

    if (current == null) {
      return;
    }

    final next = DateTime.utc(
      current.year,
      current.month,
      current.day + direction * _days,
    );

    await _changePeriod(date: next.toIso8601String().substring(0, 10));
  }

  Future<void> _changeZone() async {
    final values = await showPlanningDialog(
      context,
      title: _copy.deepPlanningTimeZone,
      message:
          _copy.deepUseAnExplicitIANATimeZone,
      confirmLabel: _copy.deepChangeTimeZone,
      fields: [
        PlanningField(
          key: 'timezone',
          label: _copy.deepTimeZone,
          initial: _zone,
          hint: 'Asia/Tokyo',
        ),
      ],
    );

    if (values == null || !mounted) {
      return;
    }

    await _changePeriod(zone: values['timezone']);
  }

  void _markChanged(String message) {
    if (!mounted) {
      return;
    }

    ref.read(workspaceChangesProvider.notifier).changed();

    setState(() {
      _notice = message;
    });
  }

  Future<void> _mutate(
    String action,
    PlanningMap parameters,
    String message,
  ) async {
    await _run((repository) async {
      await repository.request(action, parameters);

      if (!mounted) {
        return;
      }

      _markChanged(message);

      await _refreshData(repository);
    });
  }

  Future<void> _editRule([PlanningMap? rule]) async {
    final value = await showPlanningDialog(
      context,
      title: rule == null ? _copy.deepAddWorkingHours : _copy.deepEditWorkingHours,
      message:
          _copy.deepThisRecurringRuleAffectsNativePlanning,
      confirmLabel: _copy.deepSaveWorkingHours,
      fields: [
        PlanningField(
          key: 'weekday',
          label: _copy.deepWeekday,
          initial: rule == null
              ? '${DateTime.parse(_planDate).weekday % 7}'
              : '${rule.number('weekday')}',
          options: {
            for (var index = 0; index < planningWeekdays.length; index++)
              '$index': _copy.deepTerm(planningWeekdays[index]),
          },
        ),
        PlanningField(
          key: 'start_time',
          label: _copy.deepStartTime,
          initial: rule?.text('start_time') ?? '09:00',
          hint: 'HH:mm',
        ),
        PlanningField(
          key: 'end_time',
          label: _copy.deepEndTime,
          initial: rule?.text('end_time') ?? '17:00',
          hint: 'HH:mm',
        ),
        PlanningField(
          key: 'timezone',
          label: _copy.deepTimeZone,
          initial: rule?.text('timezone') ?? _zone,
        ),
        PlanningField(
          key: 'effective_from',
          label: _copy.deepEffectiveFrom,
          initial: rule?.text('effective_from') ?? _planDate,
          hint: 'YYYY-MM-DD',
        ),
        PlanningField(
          key: 'effective_until',
          label: _copy.deepEffectiveUntil,
          initial: rule?.optionalText('effective_until') ?? '',
          hint: _copy.deepYYYYMMDDOrEmpty,
          required: false,
        ),
      ],
    );

    if (value == null || !mounted) {
      return;
    }

    await _mutate('planning.availability.write', {
      'operation': 'save',
      'id': rule?.text('id') ?? '',
      'revision': rule?.number('revision') ?? 0,
      'weekday': int.parse(value['weekday']!),
      'start_time': value['start_time'],
      'end_time': value['end_time'],
      'timezone': value['timezone'],
      'effective_from': value['effective_from'],
      'effective_until': value['effective_until']!.isEmpty
          ? null
          : value['effective_until'],
      'confirmed': true,
    }, _copy.deepWorkingHoursSaved);
  }

  Future<void> _archiveRule(PlanningMap rule) async {
    final result = await showPlanningDialog(
      context,
      title: _copy.deepArchiveWorkingHours,
      message:
          _copy.deepThisRuleWillNoLongerContribute,
      fields: const [],
      confirmLabel: _copy.deepArchiveRule,
    );

    if (result == null || !mounted) {
      return;
    }

    await _mutate('planning.availability.write', {
      'operation': 'archive',
      'id': rule.text('id'),
      'revision': rule.number('revision'),
      'confirmed': true,
    }, _copy.deepWorkingHoursArchived);
  }

  Future<void> _editBlock([PlanningMap? block]) async {
    final value = await showPlanningDialog(
      context,
      title: block == null ? _copy.deepAddCalendarBlock : _copy.deepEditCalendarBlock,
      message:
          _copy.deepTimesUseTheDisplayedTimeZone,
      confirmLabel: _copy.deepSaveCalendarBlock,
      fields: [
        PlanningField(
          key: 'title',
          label: _copy.deepTitle,
          initial: block?.text('title') ?? '',
        ),
        PlanningField(
          key: 'description',
          label: _copy.deepDescription,
          initial: block?.optionalText('description') ?? '',
          required: false,
        ),
        PlanningField(
          key: 'kind',
          label: _copy.deepType,
          initial: block?.text('kind') ?? 'external_commitment',
          options: planningBlockKinds.map((code, text) => MapEntry(code, _copy.deepTerm(text))),
        ),
        PlanningField(
          key: 'start',
          label: _copy.deepStart,
          initial: block?.text('start_edit') ?? '$_planDate 09:00',
        ),
        PlanningField(
          key: 'end',
          label: _copy.deepEnd,
          initial: block?.text('end_edit') ?? '$_planDate 10:00',
        ),
      ],
    );

    if (value == null || !mounted) {
      return;
    }

    await _mutate('planning.calendar.write', {
      ...value,
      'operation': 'save',
      'id': block?.text('id') ?? '',
      'revision': block?.number('revision') ?? 0,
      'timezone': _zone,
      'confirmed': true,
    }, _copy.deepCalendarBlockSaved);
  }

  Future<void> _archiveBlock(PlanningMap block) async {
    final result = await showPlanningDialog(
      context,
      title: _copy.deepArchiveCalendarBlock,
      message:
          _copy.deepRemoveBlockMessage(displayValue(block.text('title'))),
      fields: const [],
      confirmLabel: _copy.deepArchiveBlock,
    );

    if (result == null || !mounted) {
      return;
    }

    await _mutate('planning.calendar.write', {
      'operation': 'archive',
      'id': block.text('id'),
      'revision': block.number('revision'),
      'timezone': _zone,
      'confirmed': true,
    }, _copy.deepCalendarBlockArchived);
  }

  Future<void> _resolveCommitment(PlanningMap entry) async {
    final result = await showPlanningDialog(
      context,
      title: _copy.deepResolveCommitment,
      message:
          _copy.deepResolveCommitmentMessage(displayValue(entry.text('title')), displayValue(_copy.planningIntervalText(entry.object('interval')))),
      confirmLabel: _copy.deepConfirmResolution,
      fields: [
        PlanningField(
          key: 'status',
          label: _copy.deepOutcome,
          initial: 'cancelled',
          options: {
            'cancelled': _copy.deepCancelled,
            'missed': _copy.deepMissed,
            'fulfilled': _copy.deepFulfilled,
          },
        ),
        PlanningField(key: 'reason', label: _copy.deepReason),
      ],
    );

    if (result == null || !mounted) {
      return;
    }

    await _mutate('commitment.resolve', {
      'id': entry.text('id'),
      'revision': entry.number('revision'),
      'status': result['status'],
      'reason': result['reason'],
      'confirmed': true,
    }, _copy.deepCommitmentResolutionRecorded);
  }

  Future<void> _postponeCommitment(PlanningMap entry) async {
    final result = await showPlanningDialog(
      context,
      title: _copy.deepPostponeCommitment,
      message:
          _copy.deepPostponeMessage(displayValue(_copy.planningIntervalText(entry.object('interval')))),
      confirmLabel: _copy.deepConfirmPostponement,
      fields: [
        PlanningField(
          key: 'start',
          label: _copy.deepNewStart,
          initial: entry.text('start_edit'),
        ),
        PlanningField(
          key: 'end',
          label: _copy.deepNewEnd,
          initial: entry.text('end_edit'),
        ),
        PlanningField(key: 'reason', label: _copy.deepReasonForPostponement),
      ],
    );

    if (result == null || !mounted) {
      return;
    }

    final offsetPattern = RegExp(r'(Z|[+-]\d{2}:\d{2})$');

    final start = result['start']!;
    final end = result['end']!;

    if (DateTime.tryParse(start) == null ||
        DateTime.tryParse(end) == null ||
        !offsetPattern.hasMatch(start) ||
        !offsetPattern.hasMatch(end)) {
      setState(() {
        _error = _copy.deepEnterValidRFC3339TimestampsWithExplicit;
      });

      return;
    }

    await _mutate(
      'commitment.postpone',
      {
        ...result,
        'id': entry.text('id'),
        'revision': entry.number('revision'),
        'task_revision': entry.number('task_revision'),
        'timezone': _zone,
        'confirmed': true,
      },
      _copy.deepCommitmentPostponedPreviousReservationPreservedIn,
    );
  }

  List<PlanningField> _preferenceFields() {
    return [
      PlanningField(
        key: 'start',
        label: _copy.deepEarliestStart,
        initial: _preferences.start,
        hint: _copy.deepYYYYMMDDHHMmOr,
        required: false,
      ),
      PlanningField(
        key: 'max_focus_minutes',
        label: _copy.deepMaximumFocusMinutes,
        initial: '${_preferences.maxFocusMinutes}',
      ),
      PlanningField(
        key: 'buffer_before_minutes',
        label: _copy.deepPreparationMinutes,
        initial: '${_preferences.bufferBeforeMinutes}',
      ),
      PlanningField(
        key: 'break_after_minutes',
        label: _copy.deepRecoveryMinutes,
        initial: '${_preferences.breakAfterMinutes}',
      ),
    ];
  }

  Future<void> _generate() async {
    final values = await showPlanningDialog(
      context,
      title: _copy.deepGenerateSchedulePreview,
      message:
          _copy.deepZeroDisablesEachFocusPreferenceAn,
      confirmLabel: _copy.deepGenerateAndSavePreview,
      fields: _preferenceFields(),
    );

    if (values == null || !mounted) {
      return;
    }

    await _run((repository) async {
      final preferences = PlanningPreferences.fromFields(values);

      final result = await repository.request('planning.version.create', {
        ..._scope,
        ...preferences.toJson(),
      });

      if (!mounted) {
        return;
      }

      setState(() {
        _preferences = preferences;
        _version = result;
        _comparison = null;
        _proposal = null;
        _strategy = null;
        _section = PlanningSection.schedule;
        _notice = _copy.deepSchedulePreviewSavedNoCommitmentsChanged;
      });

      await _refreshHistory(repository);
    });
  }

  Future<void> _openVersion(int version) async {
    await _run((repository) async {
      final result = await repository.request('planning.version.get', {
        ..._scope,
        'version': version,
      });

      if (!mounted) {
        return;
      }

      setState(() {
        _version = result;
        _proposal = null;
        _comparison = null;
        _section = PlanningSection.schedule;
      });
    });
  }

  Future<void> _commitDecision(PlanningMap decision) async {
    final version = _version;
    final block = decision.optionalObject('block');

    if (version == null || block == null) {
      return;
    }

    final result = await showPlanningDialog(
      context,
      title: _copy.deepConfirmTaskCommitment,
      message:
          _copy.deepConfirmReservationMessage(displayValue(decision.text('title')), displayValue(_copy.planningIntervalText(block)), displayValue(version.number('version'))),
      fields: const [],
      confirmLabel: _copy.deepConfirmCommitment,
    );

    if (result == null || !mounted) {
      return;
    }

    await _mutate('commitment.create', {
      'task_id': decision.text('task_id'),
      'task_revision': decision.number('task_revision'),
      'timezone': version.text('timezone'),
      'start': block.text('start'),
      'end': block.text('end'),
      'plan': {
        'project_id': version.text('project_id'),
        'date': version.text('date'),
        'timezone': version.text('timezone'),
        'version': version.number('version'),
      },
      'confirmed': true,
    }, _copy.deepTaskCommitmentConfirmed);
  }

  Future<void> _reviewMissed(PlanningMap decision) async {
    final version = _version;

    if (version == null) {
      return;
    }

    final values = await showPlanningDialog(
      context,
      title: _copy.deepReviewMissedWork,
      message:
          _copy.deepReviewMissedMessage(displayValue(decision.text('title'))),
      confirmLabel: _copy.deepGenerateAlternatives,
      fields: [
        PlanningField(
          key: 'remaining_minutes',
          label: _copy.deepConfirmedRemainingMinutes,
        ),
        ..._preferenceFields(),
      ],
    );

    if (values == null || !mounted) {
      return;
    }

    await _run((repository) async {
      final preferences = PlanningPreferences.fromFields(values);

      final remaining = int.tryParse(values['remaining_minutes'] ?? '');

      if (remaining == null || remaining < 1) {
        throw FormatException(_copy.deepAPositiveRemainingEffortIsRequired);
      }

      final proposal = await repository.request('planning.proposal.create', {
        ..._scope,
        ...preferences.toJson(),
        'baseline': version.number('version'),
        'task_id': decision.text('task_id'),
        'remaining_minutes': remaining,
        'confirmed': true,
      });

      if (!mounted) {
        return;
      }

      setState(() {
        _proposal = proposal;
        _strategy = null;
        _preferences = preferences;
        _section = PlanningSection.schedule;
        _notice = _copy.deepAlternativesSavedForReviewNoWork;
      });

      await _refreshHistory(repository);
    });
  }

  Future<void> _openProposal(String id) async {
    await _run((repository) async {
      final proposal = await repository.request('planning.proposal.get', {
        'id': id,
      });

      if (!mounted) {
        return;
      }

      setState(() {
        _proposal = proposal;
        _version = null;
        _comparison = null;
        _strategy = null;
        _section = PlanningSection.schedule;
      });
    });
  }

  Future<void> _approve() async {
    final proposal = _proposal;
    final candidate = _candidate;

    if (proposal == null || candidate == null) {
      return;
    }

    final incomplete = candidate.flag('incomplete');

    final values = await showPlanningDialog(
      context,
      title: _copy.deepApproveAlternativeSchedule,
      message:
          _copy.deepApproveAlternativeMessage(displayValue(_copy.planningReasonText(candidate.text('strategy'))), displayValue(proposal.number('baseline')), displayValue(incomplete ? _copy.deepSomeWorkRemainsUnscheduledExplicitAcknowledgement : '')),
      confirmLabel: _copy.deepApproveReviewedAlternative,
      fields: [
        PlanningField(
          key: 'reason',
          label: _copy.deepReasonForSelectingThisAlternative,
        ),

        if (incomplete)
          PlanningField(
            key: 'accept_incomplete',
            label: _copy.deepAcceptIncompleteSchedule,
            initial: 'no',
            options: {'no': _copy.deepNo, 'yes': _copy.deepYesAcknowledgeUnscheduledWork},
          ),
      ],
    );

    if (values == null || !mounted) {
      return;
    }

    if (incomplete && values['accept_incomplete'] != 'yes') {
      setState(() {
        _error = _copy.deepIncompleteWorkMustBeExplicitlyAcknowledged;
      });

      return;
    }

    await _run((repository) async {
      final approved = await repository.request('planning.proposal.approve', {
        'id': proposal.text('id'),
        'digest': proposal.text('digest'),
        'strategy': candidate.text('strategy'),
        'reason': values['reason'],
        'accept_incomplete': incomplete,
        'confirmed': true,
      });

      if (!mounted) {
        return;
      }

      final approvedVersion = approved.number('version');

      _markChanged(
        _copy.deepScheduleApproved(displayValue(approvedVersion)),
      );

      setState(() {
        _proposal = null;
        _strategy = null;
        _version = null;
      });

      final version = await repository.request('planning.version.get', {
        'project_id': approved.text('project_id'),
        'date': approved.text('date'),
        'timezone': approved.text('timezone'),
        'version': approvedVersion,
      });

      if (!mounted) {
        return;
      }

      setState(() {
        _version = version;
      });

      await _refreshHistory(repository);
    });
  }

  Future<void> _compareVersions() async {
    final versions = _history?.rows('versions') ?? const <PlanningMap>[];

    if (versions.length < 2) {
      return;
    }

    final options = {
      for (final version in versions)
        '${version.number('version')}': _copy.deepVersionNumber(displayValue(version.number('version'))),
    };

    final result = await showPlanningDialog(
      context,
      title: _copy.deepCompareScheduleVersions,
      message:
          _copy.deepCompareExactHistoricalAllocationsWithoutChanging,
      confirmLabel: _copy.deepCompare,
      fields: [
        PlanningField(
          key: 'baseline',
          label: _copy.deepBaseline,
          initial: '${versions[1].number('version')}',
          options: options,
        ),
        PlanningField(
          key: 'target',
          label: _copy.deepTarget,
          initial: '${versions[0].number('version')}',
          options: options,
        ),
      ],
    );

    if (result == null || !mounted) {
      return;
    }

    await _run((repository) async {
      final value = await repository.request('planning.compare', {
        ..._scope,
        'baseline': int.parse(result['baseline']!),
        'target': int.parse(result['target']!),
      });

      if (!mounted) {
        return;
      }

      setState(() {
        _comparison = value;
      });
    });
  }

  Widget _calendarView() {
    final calendar = _calendar;
    final day = _day;

    if (calendar == null || day == null) {
      return AppNotice(
        title: _copy.deepCalendarUnavailable,
        message: _copy.deepRefreshToLoadTheNativeCalendar,
        icon: Icons.calendar_month_outlined,
      );
    }

    final entries = day.rows('entries');
    final rules = calendar.rows('rules');

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (_days == 7) ...[
          PlanningDaySelector(
            days: _calendarDays,
            selected: _selectedDay,
            onSelected: _busy ? null : _selectDay,
          ),
          const SizedBox(height: AppSpace.md),
        ],

        AdaptiveInspectorLayout(
          workspace: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              PlanningPanel(
                title: _copy.calendarDisplay(day.text('date')),
                action: AppButton(
                  label: _copy.deepAddBlock,
                  icon: Icons.add,
                  onPressed: _busy ? null : () => _editBlock(),
                ),
                children: [
                  if (entries.isEmpty)
                    AppNotice(
                      title: _copy.deepNoActiveReservations,
                      message:
                          _copy.deepNoCalendarBlocksOrActiveTask,
                      icon: Icons.event_available_outlined,
                    )
                  else
                    PlanningPagedList(
                      key: ValueKey(day.text('date')),
                      count: entries.length,
                      itemBuilder: (context, index) {
                        final entry = entries[index];

                        return PlanningEntryTile(
                          entry: entry,
                          onEdit: _busy ? null : () => _editBlock(entry),
                          onArchive: _busy ? null : () => _archiveBlock(entry),
                          onResolve: _busy
                              ? null
                              : () => _resolveCommitment(entry),
                          onPostpone: _busy
                              ? null
                              : () => _postponeCommitment(entry),
                        );
                      },
                    ),
                ],
              ),
            ],
          ),

          inspector: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              PlanningCapacity(
                day: day,
                configured: calendar.flag('configured'),
              ),

              const SizedBox(height: AppSpace.md),

              PlanningPanel(
                title: _copy.deepAvailability,
                action: AppIconButton(
                  icon: Icons.add,
                  label: _copy.deepAddWorkingHours,
                  onPressed: _busy ? null : () => _editRule(),
                ),
                children: [
                  if (rules.isEmpty)
                    Text(_copy.deepNoRecurringWorkingHoursConfigured)
                  else
                    PlanningPagedList(
                      count: rules.length,
                      itemBuilder: (context, index) {
                        final rule = rules[index];

                        return PlanningRuleTile(
                          rule: rule,
                          onEdit: _busy ? null : () => _editRule(rule),
                          onArchive: _busy ? null : () => _archiveRule(rule),
                        );
                      },
                    ),

                  AppButton(
                    label: _copy.deepAddWorkingHours,
                    variant: AppButtonVariant.secondary,
                    onPressed: _busy ? null : () => _editRule(),
                  ),
                ],
              ),
            ],
          ),
        ),
      ],
    );
  }

  Widget _proposalView(PlanningMap proposal) {
    final impact = proposal.object('impact');
    final candidates = proposal.rows('candidates');
    final candidate = _candidate;

    final alreadyApproved =
        _history
            ?.rows('proposals')
            .any(
              (item) =>
                  item.text('id') == proposal.text('id') &&
                  item['approved_version'] != null,
            ) ??
        false;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        PlanningPanel(
          title: _copy.deepReschedulingReview,
          children: [
            AppStatus(
              label: alreadyApproved ? _copy.deepPreviouslyApproved : _copy.deepSavedProposal,
              tone: alreadyApproved ? StatusTone.success : StatusTone.warning,
            ),

            PlanningMetrics(
              values: {
                _copy.deepBaseline: '${proposal.number('baseline')}',
                _copy.deepRemainingWork: _copy.deepDuration(
                  impact.number('remaining_ms'),
                ),
                _copy.deepAffectedTasks: '${impact.number('affected_tasks')}',
              },
            ),

            Text(
              _copy.deepMissedAllocation(displayValue(_copy.planningIntervalText(impact.object('missed_block')))),
            ),

            if (impact.flag('graph_revision_changed'))
              Text(
                _copy.deepTheDependencyGraphHasChangedSince,
              ),

            if (impact.flag('deadline_impossible'))
              AppStatus(
                label: _copy.deepHistoricalDeadlineCannotBeMet,
                tone: StatusTone.error,
              ),

            if (impact.flag('remaining_exceeds_historical_capacity'))
              AppStatus(
                label: _copy.deepRemainingWorkExceedsHistoricalCapacity,
                tone: StatusTone.warning,
              ),

            if (!proposal.flag('risk_available'))
              Text(
                _copy.deepMissingRiskCount(displayValue(proposal.number('missing_risk_estimates'))),
              ),

            for (final risk in proposal.rows('risks'))
              Text(
                _copy.deepRiskSummary(displayValue(risk.text('title')), displayValue(_copy.planningReasonText(risk.text('status'))), displayValue(risk['slack_ms'] is int ? _copy.deepSlackTime(displayValue(_copy.deepDuration(risk.number('slack_ms')))) : '')),
              ),

            Text(
              _copy.deepDependencyOnlyDeadlineMarginsAreOptimistic,
              style: Theme.of(context).textTheme.bodySmall,
            ),
          ],
        ),

        const SizedBox(height: AppSpace.md),

        PlanningPanel(
          title: _copy.deepCompareAlternatives,
          children: [
            Wrap(
              spacing: AppSpace.sm,
              runSpacing: AppSpace.sm,
              children: [
                for (final item in candidates)
                  ChoiceChip(
                    selected: _strategy == item.text('strategy'),
                    label: Text(_copy.planningReasonText(item.text('strategy'))),
                    onSelected: _busy
                        ? null
                        : (_) => setState(() {
                            _strategy = item.text('strategy');
                          }),
                  ),
              ],
            ),

            if (candidate == null)
              Text(_copy.deepSelectAnAlternativeToInspectIts)
            else ...[
              PlanningMetrics(
                values: {
                  _copy.deepKnownRemaining: _copy.deepDuration(
                    candidate.number('known_remaining_ms'),
                  ),
                  _copy.deepUnallocatedWork: _copy.deepDuration(
                    candidate.number('known_unscheduled_ms'),
                  ),
                  _copy.deepUnknownEstimates:
                      '${candidate.number('unknown_remaining_tasks')}',
                },
              ),

              if (candidate.flag('incomplete'))
                AppStatus(
                  label: _copy.deepIncompleteAlternative,
                  tone: StatusTone.warning,
                ),

              for (final review in candidate.rows('reviews'))
                Text(_copy.planningReasonText(review.text('kind'))),

              PlanningComparisonView(
                comparison: candidate.object('comparison'),
              ),

              PlanningSnapshotView(snapshot: candidate.object('snapshot')),

              if (!alreadyApproved)
                AppButton(
                  label: _copy.deepApproveAlternative,
                  icon: Icons.check_outlined,
                  onPressed: _busy ? null : _approve,
                ),
            ],

            AppButton(
              label: _copy.deepCloseReviewWithoutApproval,
              variant: AppButtonVariant.secondary,
              onPressed: _busy
                  ? null
                  : () => setState(() {
                      _proposal = null;
                      _strategy = null;
                      _notice =
                          _copy.deepReviewClosedNoApprovalOrCommitment;
                    }),
            ),
          ],
        ),
      ],
    );
  }

  Widget _scheduleView() {
    if (_projectId == null) {
      return AppNotice(
        title: _copy.deepSelectAProject,
        message:
            _copy.deepChooseAProjectInTheProject,
        icon: Icons.account_tree_outlined,
      );
    }

    final proposal = _proposal;
    final version = _version;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        PlanningPanel(
          title: _projectTitle ?? _copy.deepProjectPlanning,
          children: [
            Text('${_copy.calendarDisplay(_planDate)} · $_zone'),

            Text(
              _copy.deepProposalsDoNotReserveTimeConfirm,
            ),

            AppButton(
              label: _copy.deepGenerateSchedule,
              icon: Icons.auto_awesome_outlined,
              onPressed: _busy || _day == null ? null : _generate,
            ),
          ],
        ),

        const SizedBox(height: AppSpace.md),

        if (proposal != null)
          AppContentTransition(
            child: KeyedSubtree(
              key: ValueKey('${proposal.text('id')}-$_strategy'),
              child: _proposalView(proposal),
            ),
          )
        else if (version != null) ...[
          PlanningPanel(
            title: _copy.deepScheduleVersionLabel(displayValue(version.number('version'))),
            children: [
              Text(
                _copy.deepHistoricalAllocationSnapshotAnyNewCommitment,
              ),
            ],
          ),

          const SizedBox(height: AppSpace.md),

          PlanningSnapshotView(
            key: ValueKey(version.number('version')),
            snapshot: version.object('snapshot'),
            onCommit: _busy ? null : _commitDecision,
            onMissed: _busy ? null : _reviewMissed,
          ),
        ] else
          AppNotice(
            title: _copy.deepNoScheduleSelected,
            message:
                _copy.deepGenerateANewPreviewOrOpen,
            icon: Icons.view_timeline_outlined,
          ),
      ],
    );
  }

  Widget _historyView() {
    final history = _history;

    if (_projectId == null || history == null) {
      return AppNotice(
        title: _copy.deepNoProjectHistorySelected,
        message: _copy.deepChooseAProjectAndPlanningDate,
        icon: Icons.history,
      );
    }

    final versions = history.rows('versions');
    final proposals = history.rows('proposals');
    final next = history.number('next_before');

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        PlanningPanel(
          title: _copy.deepScheduleVersions,
          action: AppButton(
            label: _copy.deepCompare,
            variant: AppButtonVariant.secondary,
            onPressed: _busy || versions.length < 2 ? null : _compareVersions,
          ),
          children: [
            if (versions.isEmpty)
              Text(_copy.deepNoSavedScheduleVersionsForThis),

            for (final version in versions)
              GlassSurface(
                role: GlassRole.elevated,
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      _copy.deepVersionNumber(displayValue(version.number('version'))),
                      style: Theme.of(context).textTheme.titleSmall,
                    ),

                    AppStatus(
                      label: version.flag('approved')
                          ? _copy.deepApprovedRescheduling
                          : _copy.deepSavedVersion,
                      tone: version.flag('approved')
                          ? StatusTone.success
                          : StatusTone.neutral,
                    ),

                    const SizedBox(height: AppSpace.xs),

                    Text(
                      _copy.deepScheduledCounts(displayValue(version.number('scheduled')), displayValue(version.number('unscheduled'))),
                    ),

                    if (version.optionalText('approval_reason')
                        case final reason?)
                      Text(reason),

                    const SizedBox(height: AppSpace.sm),

                    AppButton(
                      label: _copy.deepOpenVersion,
                      variant: AppButtonVariant.secondary,
                      onPressed: _busy
                          ? null
                          : () => _openVersion(version.number('version')),
                    ),
                  ],
                ),
              ),

            Wrap(
              spacing: AppSpace.sm,
              runSpacing: AppSpace.sm,
              children: [
                AppButton(
                  label: _copy.deepLatestVersions,
                  variant: AppButtonVariant.secondary,
                  onPressed: _busy ? null : () => _run(_refreshHistory),
                ),

                if (next > 0)
                  AppButton(
                    label: _copy.deepOlderVersions,
                    variant: AppButtonVariant.secondary,
                    onPressed: _busy
                        ? null
                        : () => _run(
                            (repository) =>
                                _refreshHistory(repository, before: next),
                          ),
                  ),
              ],
            ),
          ],
        ),

        const SizedBox(height: AppSpace.md),

        PlanningPanel(
          title: _copy.deepReschedulingProposals,
          children: [
            if (history.flag('history_incomplete'))
              AppNotice(
                title: _copy.deepPartialApprovalHistory,
                message:
                    _copy.deepTheNativeHistoryScanIsBounded,
                icon: Icons.info_outline,
              ),

            if (proposals.isEmpty)
              Text(_copy.deepNoProposalsInTheReturnedHistory),

            PlanningPagedList(
              count: proposals.length,
              itemBuilder: (context, index) {
                final item = proposals[index];

                return GlassSurface(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(_copy.deepBaselineVersion(displayValue(item.number('baseline')))),

                      if (item['approved_version'] case final int approved)
                        Text(_copy.deepApprovedVersion(displayValue(approved)))
                      else
                        Text(_copy.deepSavedProposal),

                      const SizedBox(height: AppSpace.sm),

                      AppButton(
                        label: _copy.deepOpenReview,
                        variant: AppButtonVariant.secondary,
                        onPressed: _busy
                            ? null
                            : () => _openProposal(item.text('id')),
                      ),
                    ],
                  ),
                );
              },
            ),
          ],
        ),

        if (_comparison case final comparison?) ...[
          const SizedBox(height: AppSpace.md),

          AppContentTransition(
            child: PlanningComparisonView(
              key: ObjectKey(comparison),
              comparison: comparison,
            ),
          ),
        ],
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final body = switch (_section) {
      PlanningSection.calendar => _calendarView(),
      PlanningSection.schedule => _scheduleView(),
      PlanningSection.history => _historyView(),
    };

    final content = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Wrap(
          spacing: AppSpace.md,
          runSpacing: AppSpace.sm,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            if (!widget.embedded)
              AppIconButton(
                icon: Icons.arrow_back,
                label: _copy.deepBackToWorkspace,
                onPressed: _busy
                    ? null
                    : () => Navigator.of(context).maybePop(),
              ),

            Text(
              widget.embedded ? _copy.deepPlan : _copy.deepPlanning,
              style: Theme.of(context).textTheme.headlineMedium,
            ),

            AppIconButton(
              icon: Icons.refresh,
              label: _copy.deepRefreshPlanning,
              onPressed: _busy ? null : () => _run(_refreshData),
            ),
          ],
        ),

        AppSectionTabs<PlanningSection>(
          options: {
            PlanningSection.calendar: _copy.deepCalendar,
            PlanningSection.schedule: _copy.deepSchedule,
            PlanningSection.history: _copy.deepHistory,
          },
          selected: _section,
          onSelected: _busy
              ? null
              : (section) {
                  setState(() => _section = section);
                },
        ),

        const Divider(),

        Expanded(
          child: SingleChildScrollView(
            key: PageStorageKey('planning-scroll-${_section.name}'),
            keyboardDismissBehavior: ScrollViewKeyboardDismissBehavior.onDrag,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Wrap(
                  spacing: AppSpace.sm,
                  runSpacing: AppSpace.sm,
                  children: [
                    AppIconButton(
                      icon: Icons.chevron_left,
                      label: _copy.deepPreviousPeriod,
                      onPressed: _busy ? null : () => _moveDate(-1),
                    ),

                    AppButton(
                      label: _date.isEmpty ? _copy.deepSelectDate : _copy.calendarDisplay(_date),
                      icon: Icons.calendar_today_outlined,
                      variant: AppButtonVariant.secondary,
                      onPressed: _busy ? null : _selectDate,
                    ),

                    AppIconButton(
                      icon: Icons.chevron_right,
                      label: _copy.deepNextPeriod,
                      onPressed: _busy ? null : () => _moveDate(1),
                    ),

                    AppButton(
                      label: _copy.deepToday,
                      variant: AppButtonVariant.secondary,
                      onPressed: _busy ? null : () => _changePeriod(date: ''),
                    ),

                    AppButton(
                      label: _zone,
                      icon: Icons.public,
                      variant: AppButtonVariant.secondary,
                      onPressed: _busy ? null : _changeZone,
                    ),
                  ],
                ),

                const SizedBox(height: AppSpace.md),

                Wrap(
                  spacing: AppSpace.sm,
                  runSpacing: AppSpace.sm,
                  children: [
                    ChoiceChip(
                      selected: _days == 1,
                      label: Text(_copy.deepDay),
                      onSelected: _busy ? null : (_) => _changePeriod(days: 1),
                    ),

                    ChoiceChip(
                      selected: _days == 7,
                      label: Text(_copy.deep7Days),
                      onSelected: _busy ? null : (_) => _changePeriod(days: 7),
                    ),
                  ],
                ),

                const SizedBox(height: AppSpace.md),

                if (_busy) ...[
                  AppLoading(label: _copy.deepUpdatingPlanningWorkspace),
                  const SizedBox(height: AppSpace.md),
                ],

                if (_error case final error?) ...[
                  AppNotice(
                    title: _copy.deepPlanningNeedsAttention,
                    message: error,
                    icon: Icons.error_outline,
                    actionLabel: _copy.deepRefresh,
                    onAction: _busy ? null : () => _run(_refreshData),
                  ),
                  const SizedBox(height: AppSpace.md),
                ],

                if (_notice case final notice?) ...[
                  AppNotice(
                    title: _copy.deepPlanningUpdated,
                    message: notice,
                    icon: Icons.check_circle_outline,
                  ),
                  const SizedBox(height: AppSpace.md),
                ],

                AppContentTransition(
                  child: KeyedSubtree(key: ValueKey(_section), child: body),
                ),
              ],
            ),
          ),
        ),
      ],
    );

    if (widget.embedded) {
      return content;
    }

    return Scaffold(
      resizeToAvoidBottomInset: true,
      body: AmbientBackdrop(
        focused: false,
        child: AppSafeContent(child: content),
      ),
    );
  }
}
