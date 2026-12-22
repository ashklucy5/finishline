import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../design_system/components/controls.dart';
import '../../../design_system/components/feedback.dart';
import '../../../design_system/layout/adaptive_layout.dart';
import '../../../design_system/motion/motion_policy.dart';
import '../../../design_system/surfaces/ambient_backdrop.dart';
import '../../../design_system/surfaces/glass_surface.dart';
import '../../../design_system/tokens/geometry.dart';
import '../../workspace/presentation/workspace_screen.dart'
    show workspaceChangesProvider;
import '../application/planning_repository.dart';
import '../domain/planning_data.dart';
import 'planning_components.dart';
import 'planning_dialog.dart';

enum PlanningSection { calendar, schedule, history }

class PlanningScreen extends ConsumerStatefulWidget {
  const PlanningScreen({super.key, this.initialProjectId});

  final String? initialProjectId;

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
              'Native operation could not be completed or verified. '
              'Refresh before retrying. $error';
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
    await _run((repository) async {
      final projectId = _projectId;

      if (projectId != null) {
        final project = await repository.request('project.get', {
          'id': projectId,
        });

        if (!mounted) {
          return;
        }

        setState(() {
          _projectTitle = project.text('title');

          final timezone = project.optionalText('timezone');

          if (timezone != null && timezone.isNotEmpty) {
            _zone = timezone;
          }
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

    final initialDate =
        DateTime.tryParse(_date.isEmpty ? nativeToday ?? '' : _date) ??
        DateTime.now();

    final result = await showDatePicker(
      context: context,
      initialDate: initialDate,
      firstDate: DateTime(2000),
      lastDate: DateTime(2100, 12, 31),
    );

    if (result == null || !mounted) {
      return;
    }

    await _changePeriod(date: result.toIso8601String().substring(0, 10));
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
      title: 'Planning time zone',
      message:
          'Use an explicit IANA time zone. Calendar boundaries and '
          'availability will be calculated in the Go runtime.',
      confirmLabel: 'Change time zone',
      fields: [
        PlanningField(
          key: 'timezone',
          label: 'Time zone',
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
      title: rule == null ? 'Add working hours' : 'Edit working hours',
      message:
          'This recurring rule affects native planning capacity. '
          'Existing commitments will not be moved.',
      confirmLabel: 'Save working hours',
      fields: [
        PlanningField(
          key: 'weekday',
          label: 'Weekday',
          initial: rule == null
              ? '${DateTime.parse(_planDate).weekday % 7}'
              : '${rule.number('weekday')}',
          options: {
            for (var index = 0; index < planningWeekdays.length; index++)
              '$index': planningWeekdays[index],
          },
        ),
        PlanningField(
          key: 'start_time',
          label: 'Start time',
          initial: rule?.text('start_time') ?? '09:00',
          hint: 'HH:mm',
        ),
        PlanningField(
          key: 'end_time',
          label: 'End time',
          initial: rule?.text('end_time') ?? '17:00',
          hint: 'HH:mm',
        ),
        PlanningField(
          key: 'timezone',
          label: 'Time zone',
          initial: rule?.text('timezone') ?? _zone,
        ),
        PlanningField(
          key: 'effective_from',
          label: 'Effective from',
          initial: rule?.text('effective_from') ?? _planDate,
          hint: 'YYYY-MM-DD',
        ),
        PlanningField(
          key: 'effective_until',
          label: 'Effective until',
          initial: rule?.optionalText('effective_until') ?? '',
          hint: 'YYYY-MM-DD or empty',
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
    }, 'Working hours saved.');
  }

  Future<void> _archiveRule(PlanningMap rule) async {
    final result = await showPlanningDialog(
      context,
      title: 'Archive working hours?',
      message:
          'This rule will no longer contribute to future planning '
          'capacity. Existing commitments remain unchanged.',
      fields: const [],
      confirmLabel: 'Archive rule',
    );

    if (result == null || !mounted) {
      return;
    }

    await _mutate('planning.availability.write', {
      'operation': 'archive',
      'id': rule.text('id'),
      'revision': rule.number('revision'),
      'confirmed': true,
    }, 'Working hours archived.');
  }

  Future<void> _editBlock([PlanningMap? block]) async {
    final value = await showPlanningDialog(
      context,
      title: block == null ? 'Add calendar block' : 'Edit calendar block',
      message:
          'Times use the displayed time zone. Enter YYYY-MM-DD HH:mm, '
          'or RFC3339 with an explicit offset. Existing commitments '
          'will not automatically move.',
      confirmLabel: 'Save calendar block',
      fields: [
        PlanningField(
          key: 'title',
          label: 'Title',
          initial: block?.text('title') ?? '',
        ),
        PlanningField(
          key: 'description',
          label: 'Description',
          initial: block?.optionalText('description') ?? '',
          required: false,
        ),
        PlanningField(
          key: 'kind',
          label: 'Type',
          initial: block?.text('kind') ?? 'external_commitment',
          options: planningBlockKinds,
        ),
        PlanningField(
          key: 'start',
          label: 'Start',
          initial: block?.text('start_edit') ?? '$_planDate 09:00',
        ),
        PlanningField(
          key: 'end',
          label: 'End',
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
    }, 'Calendar block saved.');
  }

  Future<void> _archiveBlock(PlanningMap block) async {
    final result = await showPlanningDialog(
      context,
      title: 'Archive calendar block?',
      message:
          '"${block.text('title')}" will be removed from the active '
          'calendar. Existing task commitments will not change.',
      fields: const [],
      confirmLabel: 'Archive block',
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
    }, 'Calendar block archived.');
  }

  Future<void> _resolveCommitment(PlanningMap entry) async {
    final result = await showPlanningDialog(
      context,
      title: 'Resolve commitment',
      message:
          '${entry.text('title')}\n'
          '${planningIntervalLabel(entry.object('interval'))}\n\n'
          'This changes the commitment record, not the task completion status.',
      confirmLabel: 'Confirm resolution',
      fields: const [
        PlanningField(
          key: 'status',
          label: 'Outcome',
          initial: 'cancelled',
          options: {
            'cancelled': 'Cancelled',
            'missed': 'Missed',
            'fulfilled': 'Fulfilled',
          },
        ),
        PlanningField(key: 'reason', label: 'Reason'),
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
    }, 'Commitment resolution recorded.');
  }

  Future<void> _postponeCommitment(PlanningMap entry) async {
    final result = await showPlanningDialog(
      context,
      title: 'Postpone commitment',
      message:
          'Current reservation:\n'
          '${planningIntervalLabel(entry.object('interval'))}\n\n'
          'Enter the explicitly selected new time using RFC3339 '
          'with its UTC offset. This is a manual scheduling decision, '
          'not an automatically generated plan.',
      confirmLabel: 'Confirm postponement',
      fields: [
        PlanningField(
          key: 'start',
          label: 'New start',
          initial: entry.text('start_edit'),
        ),
        PlanningField(
          key: 'end',
          label: 'New end',
          initial: entry.text('end_edit'),
        ),
        const PlanningField(key: 'reason', label: 'Reason for postponement'),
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
        _error = 'Enter valid RFC3339 timestamps with explicit offsets.';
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
      'Commitment postponed. Previous reservation preserved in history.',
    );
  }

  List<PlanningField> _preferenceFields() {
    return [
      PlanningField(
        key: 'start',
        label: 'Earliest start',
        initial: _preferences.start,
        hint: 'YYYY-MM-DD HH:mm or empty',
        required: false,
      ),
      PlanningField(
        key: 'max_focus_minutes',
        label: 'Maximum focus minutes',
        initial: '${_preferences.maxFocusMinutes}',
      ),
      PlanningField(
        key: 'buffer_before_minutes',
        label: 'Preparation minutes',
        initial: '${_preferences.bufferBeforeMinutes}',
      ),
      PlanningField(
        key: 'break_after_minutes',
        label: 'Recovery minutes',
        initial: '${_preferences.breakAfterMinutes}',
      ),
    ];
  }

  Future<void> _generate() async {
    final values = await showPlanningDialog(
      context,
      title: 'Generate schedule preview',
      message:
          'Zero disables each focus preference. An empty start uses '
          'the selected day or approximately 15 minutes from now. '
          'This saves a historical preview only; it does not create '
          'commitments.',
      confirmLabel: 'Generate and save preview',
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
        _notice = 'Schedule preview saved. No commitments changed.';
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
      title: 'Confirm task commitment',
      message:
          '${decision.text('title')}\n'
          '${planningIntervalLabel(block)}\n\n'
          'Reserve this work interval from schedule version '
          '${version.number('version')}. Preparation and recovery '
          'intervals remain planning guidance, not separate bookings. '
          'The native engine will revalidate the saved slot.',
      fields: const [],
      confirmLabel: 'Confirm commitment',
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
    }, 'Task commitment confirmed.');
  }

  Future<void> _reviewMissed(PlanningMap decision) async {
    final version = _version;

    if (version == null) {
      return;
    }

    final values = await showPlanningDialog(
      context,
      title: 'Review missed work',
      message:
          '${decision.text('title')}\n\n'
          'Confirm that the historical allocation has ended and '
          'unfinished work remains. Enter the remaining effort yourself. '
          'The system will not infer it from elapsed time.',
      confirmLabel: 'Generate alternatives',
      fields: [
        const PlanningField(
          key: 'remaining_minutes',
          label: 'Confirmed remaining minutes',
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
        throw const FormatException('A positive remaining effort is required.');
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
        _notice = 'Alternatives saved for review. No work moved.';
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
      title: 'Approve alternative schedule',
      message:
          'Strategy: ${planningReason(candidate.text('strategy'))}\n'
          'Baseline: ${proposal.number('baseline')}\n\n'
          '${incomplete ? 'Some work remains unscheduled. Explicit acknowledgement is required.\n\n' : ''}'
          'Approval creates an accepted schedule version. Existing '
          'calendar appointments and task commitments are not moved.',
      confirmLabel: 'Approve reviewed alternative',
      fields: [
        const PlanningField(
          key: 'reason',
          label: 'Reason for selecting this alternative',
        ),
        if (incomplete)
          const PlanningField(
            key: 'accept_incomplete',
            label: 'Accept incomplete schedule',
            initial: 'no',
            options: {'no': 'No', 'yes': 'Yes, acknowledge unscheduled work'},
          ),
      ],
    );

    if (values == null || !mounted) {
      return;
    }

    if (incomplete && values['accept_incomplete'] != 'yes') {
      setState(() {
        _error = 'Incomplete work must be explicitly acknowledged.';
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
        'Schedule version $approvedVersion approved. '
        'No existing commitments were moved.',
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
        '${version.number('version')}': 'Version ${version.number('version')}',
    };

    final result = await showPlanningDialog(
      context,
      title: 'Compare schedule versions',
      message:
          'Compare exact historical allocations without changing '
          'the current schedule.',
      confirmLabel: 'Compare',
      fields: [
        PlanningField(
          key: 'baseline',
          label: 'Baseline',
          initial: '${versions[1].number('version')}',
          options: options,
        ),
        PlanningField(
          key: 'target',
          label: 'Target',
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
      return const AppNotice(
        title: 'Calendar unavailable',
        message: 'Refresh to load the native calendar.',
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
                title: day.text('date'),
                action: AppButton(
                  label: 'Add block',
                  icon: Icons.add,
                  onPressed: _busy ? null : () => _editBlock(),
                ),
                children: [
                  if (entries.isEmpty)
                    const AppNotice(
                      title: 'No active reservations',
                      message:
                          'No calendar blocks or active task commitments '
                          'were found for this date.',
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
                title: 'Availability',
                action: AppIconButton(
                  icon: Icons.add,
                  label: 'Add working hours',
                  onPressed: _busy ? null : () => _editRule(),
                ),
                children: [
                  if (rules.isEmpty)
                    const Text('No recurring working hours configured.')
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
                    label: 'Add working hours',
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
          title: 'Rescheduling review',
          children: [
            AppStatus(
              label: alreadyApproved ? 'Previously approved' : 'Saved proposal',
              tone: alreadyApproved ? StatusTone.success : StatusTone.warning,
            ),
            PlanningMetrics(
              values: {
                'Baseline': '${proposal.number('baseline')}',
                'Remaining work': planningDuration(
                  impact.number('remaining_ms'),
                ),
                'Affected tasks': '${impact.number('affected_tasks')}',
              },
            ),
            Text(
              'Missed allocation: '
              '${planningIntervalLabel(impact.object('missed_block'))}',
            ),
            if (impact.flag('graph_revision_changed'))
              const Text(
                'The dependency graph has changed since the baseline.',
              ),
            if (impact.flag('deadline_impossible'))
              const AppStatus(
                label: 'Historical deadline cannot be met',
                tone: StatusTone.error,
              ),
            if (impact.flag('remaining_exceeds_historical_capacity'))
              const AppStatus(
                label: 'Remaining work exceeds historical capacity',
                tone: StatusTone.warning,
              ),
            if (!proposal.flag('risk_available'))
              Text(
                'Deadline risk is incomplete. '
                '${proposal.number('missing_risk_estimates')} '
                'remaining estimates are missing.',
              ),
            for (final risk in proposal.rows('risks'))
              Text(
                '${risk.text('title')}: '
                '${planningReason(risk.text('status'))}'
                '${risk['slack_ms'] is int ? ' · ${planningDuration(risk.number('slack_ms'))} slack' : ''}',
              ),
            Text(
              'Dependency-only deadline margins are optimistic scenarios, '
              'not calendar completion guarantees.',
              style: Theme.of(context).textTheme.bodySmall,
            ),
          ],
        ),
        const SizedBox(height: AppSpace.md),
        PlanningPanel(
          title: 'Compare alternatives',
          children: [
            Wrap(
              spacing: AppSpace.sm,
              runSpacing: AppSpace.sm,
              children: [
                for (final item in candidates)
                  ChoiceChip(
                    selected: _strategy == item.text('strategy'),
                    label: Text(planningReason(item.text('strategy'))),
                    onSelected: _busy
                        ? null
                        : (_) => setState(() {
                            _strategy = item.text('strategy');
                          }),
                  ),
              ],
            ),
            if (candidate == null)
              const Text('Select an alternative to inspect its changes.')
            else ...[
              PlanningMetrics(
                values: {
                  'Known remaining': planningDuration(
                    candidate.number('known_remaining_ms'),
                  ),
                  'Unallocated work': planningDuration(
                    candidate.number('known_unscheduled_ms'),
                  ),
                  'Unknown estimates':
                      '${candidate.number('unknown_remaining_tasks')}',
                },
              ),
              if (candidate.flag('incomplete'))
                const AppStatus(
                  label: 'Incomplete alternative',
                  tone: StatusTone.warning,
                ),
              for (final review in candidate.rows('reviews'))
                Text(planningReason(review.text('kind'))),
              PlanningComparisonView(
                comparison: candidate.object('comparison'),
              ),
              PlanningSnapshotView(snapshot: candidate.object('snapshot')),
              if (!alreadyApproved)
                AppButton(
                  label: 'Approve alternative',
                  icon: Icons.check_outlined,
                  onPressed: _busy ? null : _approve,
                ),
            ],
            AppButton(
              label: 'Close review without approval',
              variant: AppButtonVariant.secondary,
              onPressed: _busy
                  ? null
                  : () => setState(() {
                      _proposal = null;
                      _strategy = null;
                      _notice =
                          'Review closed. No approval or commitment change.';
                    }),
            ),
          ],
        ),
      ],
    );
  }

  Widget _scheduleView() {
    if (_projectId == null) {
      return const AppNotice(
        title: 'Select a project',
        message:
            'Choose a project in the Project Map, then open Planning '
            'to generate its schedule.',
        icon: Icons.account_tree_outlined,
      );
    }

    final proposal = _proposal;
    final version = _version;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        PlanningPanel(
          title: _projectTitle ?? 'Project planning',
          children: [
            Text('$_planDate · $_zone'),
            const Text(
              'Proposals do not reserve time. Confirm individual work '
              'allocations after reviewing the native feasibility report.',
            ),
            AppButton(
              label: 'Generate schedule',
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
            title: 'Schedule version ${version.number('version')}',
            children: [
              const Text(
                'Historical allocation snapshot. Any new commitment '
                'requires native validation against current constraints.',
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
          const AppNotice(
            title: 'No schedule selected',
            message:
                'Generate a new preview or open a saved version from History.',
            icon: Icons.view_timeline_outlined,
          ),
      ],
    );
  }

  Widget _historyView() {
    final history = _history;

    if (_projectId == null || history == null) {
      return const AppNotice(
        title: 'No project history selected',
        message: 'Choose a project and planning date.',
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
          title: 'Schedule versions',
          action: AppButton(
            label: 'Compare',
            variant: AppButtonVariant.secondary,
            onPressed: _busy || versions.length < 2 ? null : _compareVersions,
          ),
          children: [
            if (versions.isEmpty)
              const Text('No saved schedule versions for this date.'),
            for (final version in versions)
              GlassSurface(
                role: GlassRole.elevated,
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      'Version ${version.number('version')}',
                      style: Theme.of(context).textTheme.titleSmall,
                    ),
                    AppStatus(
                      label: version.flag('approved')
                          ? 'Approved rescheduling'
                          : 'Saved version',
                      tone: version.flag('approved')
                          ? StatusTone.success
                          : StatusTone.neutral,
                    ),
                    const SizedBox(height: AppSpace.xs),
                    Text(
                      '${version.number('scheduled')} scheduled · '
                      '${version.number('unscheduled')} unscheduled',
                    ),
                    if (version.optionalText('approval_reason')
                        case final reason?)
                      Text(reason),
                    const SizedBox(height: AppSpace.sm),
                    AppButton(
                      label: 'Open version',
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
                  label: 'Latest versions',
                  variant: AppButtonVariant.secondary,
                  onPressed: _busy ? null : () => _run(_refreshHistory),
                ),
                if (next > 0)
                  AppButton(
                    label: 'Older versions',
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
          title: 'Rescheduling proposals',
          children: [
            if (history.flag('history_incomplete'))
              const AppNotice(
                title: 'Partial approval history',
                message:
                    'The native history scan is bounded. '
                    'Additional historical events may exist.',
                icon: Icons.info_outline,
              ),
            if (proposals.isEmpty)
              const Text('No proposals in the returned history.'),
            PlanningPagedList(
              count: proposals.length,
              itemBuilder: (context, index) {
                final item = proposals[index];

                return GlassSurface(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text('Baseline version ${item.number('baseline')}'),
                      if (item['approved_version'] case final int approved)
                        Text('Approved as version $approved')
                      else
                        const Text('Saved proposal'),
                      const SizedBox(height: AppSpace.sm),
                      AppButton(
                        label: 'Open review',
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

    return Scaffold(
      resizeToAvoidBottomInset: true,
      body: AmbientBackdrop(
        focused: false,
        child: AppSafeContent(
          child: GlassSurface(
            role: GlassRole.frame,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Wrap(
                  spacing: AppSpace.md,
                  runSpacing: AppSpace.sm,
                  crossAxisAlignment: WrapCrossAlignment.center,
                  children: [
                    AppIconButton(
                      icon: Icons.arrow_back,
                      label: 'Back to workspace',
                      onPressed: _busy
                          ? null
                          : () => Navigator.of(context).maybePop(),
                    ),
                    Text(
                      'Planning',
                      style: Theme.of(context).textTheme.headlineMedium,
                    ),
                    AppIconButton(
                      icon: Icons.refresh,
                      label: 'Refresh planning',
                      onPressed: _busy ? null : () => _run(_refreshData),
                    ),
                  ],
                ),
                const Divider(),
                Expanded(
                  child: SingleChildScrollView(
                    keyboardDismissBehavior:
                        ScrollViewKeyboardDismissBehavior.onDrag,
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        Wrap(
                          spacing: AppSpace.sm,
                          runSpacing: AppSpace.sm,
                          children: [
                            AppIconButton(
                              icon: Icons.chevron_left,
                              label: 'Previous period',
                              onPressed: _busy ? null : () => _moveDate(-1),
                            ),
                            AppButton(
                              label: _date.isEmpty ? 'Select date' : _date,
                              icon: Icons.calendar_today_outlined,
                              variant: AppButtonVariant.secondary,
                              onPressed: _busy ? null : _selectDate,
                            ),
                            AppIconButton(
                              icon: Icons.chevron_right,
                              label: 'Next period',
                              onPressed: _busy ? null : () => _moveDate(1),
                            ),
                            AppButton(
                              label: 'Today',
                              variant: AppButtonVariant.secondary,
                              onPressed: _busy
                                  ? null
                                  : () => _changePeriod(date: ''),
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
                              label: const Text('Day'),
                              onSelected: _busy
                                  ? null
                                  : (_) => _changePeriod(days: 1),
                            ),
                            ChoiceChip(
                              selected: _days == 7,
                              label: const Text('7 days'),
                              onSelected: _busy
                                  ? null
                                  : (_) => _changePeriod(days: 7),
                            ),
                          ],
                        ),
                        const SizedBox(height: AppSpace.md),
                        Wrap(
                          spacing: AppSpace.sm,
                          runSpacing: AppSpace.sm,
                          children: [
                            for (final section in PlanningSection.values)
                              ChoiceChip(
                                selected: _section == section,
                                label: Text(switch (section) {
                                  PlanningSection.calendar => 'Calendar',
                                  PlanningSection.schedule => 'Schedule',
                                  PlanningSection.history => 'History',
                                }),
                                onSelected: _busy
                                    ? null
                                    : (_) => setState(() {
                                        _section = section;
                                      }),
                              ),
                          ],
                        ),
                        const SizedBox(height: AppSpace.md),
                        if (_busy) ...[
                          const AppLoading(
                            label: 'Updating planning workspace',
                          ),
                          const SizedBox(height: AppSpace.md),
                        ],
                        if (_error case final error?) ...[
                          AppNotice(
                            title: 'Planning needs attention',
                            message: error,
                            icon: Icons.error_outline,
                            actionLabel: 'Refresh',
                            onAction: _busy ? null : () => _run(_refreshData),
                          ),
                          const SizedBox(height: AppSpace.md),
                        ],
                        if (_notice case final notice?) ...[
                          AppNotice(
                            title: 'Planning updated',
                            message: notice,
                            icon: Icons.check_circle_outline,
                          ),
                          const SizedBox(height: AppSpace.md),
                        ],
                        AppContentTransition(
                          child: KeyedSubtree(
                            key: ValueKey(_section),
                            child: body,
                          ),
                        ),
                      ],
                    ),
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
