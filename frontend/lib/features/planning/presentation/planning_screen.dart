import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/configuration/time_zone_preferences.dart';
import '../../../core/time/calendar_time.dart';
import '../../../design_system/localization/localization_extension.dart';

import '../../today/presentation/overview_completion.dart';

import '../../workspace/application/workspace_changes.dart';
import '../../workspace/application/workspace_repository.dart';
import '../../workspace/presentation/workspace_form.dart';

import '../application/plan_calendar_data.dart';
import '../application/planning_repository.dart';
import '../domain/planning_data.dart';

import 'plan_calendar_grid.dart';
import 'planning_dialog.dart';
import 'planning_tools.dart' as tools;

export 'planning_tools.dart' show PlanningSection;

class PlanningScreen extends StatelessWidget {
  const PlanningScreen({
    super.key,
    this.initialProjectId,
    this.embedded = false,
  });

  final String? initialProjectId;
  final bool embedded;

  @override
  Widget build(BuildContext context) {
    if (!embedded || initialProjectId != null) {
      return tools.PlanningScreen(
        initialProjectId: initialProjectId,
        embedded: embedded,
      );
    }

    return const _PlanWorkspace(
      key: ValueKey('plan-calendar-workspace'),
    );
  }
}

enum _PlanMenu {
  today,
  date,
  previous,
  next,
  add,
  zone,
  tools,
  refresh,
}

class _PlanWorkspace extends ConsumerStatefulWidget {
  const _PlanWorkspace({super.key});

  @override
  ConsumerState<_PlanWorkspace> createState() {
    return _PlanWorkspaceState();
  }
}

class _PlanWorkspaceState extends ConsumerState<_PlanWorkspace> {
  DateTime? _selected;
  String? _customZone;

  bool _week = true;
  bool _collapsed = false;
  bool _saving = false;

  String get _zone {
    return _customZone ?? TimeZoneScope.defaultOf(context);
  }

  DateTime get _day {
    return _selected ?? ref.read(planTodayProvider(_zone));
  }

  PlanRequest get _request {
    return (
      monday: calendarDateText(planMonday(_day)),
      zone: _zone,
    );
  }

  void _message(String message) {
    if (!mounted) {
      return;
    }

    final messenger = ScaffoldMessenger.maybeOf(context);

    messenger?.hideCurrentSnackBar();

    messenger?.showSnackBar(
      SnackBar(content: Text(message)),
    );
  }

  void _select(DateTime date) {
    setState(() {
      _selected = planDate(date);
    });
  }

  void _move(int days) {
    _select(_day.add(Duration(days: days)));
  }

  void _refresh() {
    ref.invalidate(planCalendarProvider(_request));
  }

  void _changed() {
    ref.read(workspaceChangesProvider.notifier).changed();
  }

  Future<void> _pickDate() async {
    final selected = await showDatePicker(
      context: context,
      initialDate: _day,
      currentDate: calendarToday(_zone),
      firstDate: DateTime(1),
      lastDate: DateTime(9999, 12, 31),
      initialEntryMode: DatePickerEntryMode.calendarOnly,
    );

    if (!mounted || selected == null) {
      return;
    }

    _select(selected);
  }

  Future<void> _changeZone() async {
    final l10n = context.l10n;

    final result = await showPlanningDialog(
      context,
      title: l10n.timeZone,
      message: l10n.planTimeZoneDescription,
      confirmLabel: l10n.planApply,
      timeZone: _zone,
      fields: [
        PlanningField(
          key: 'timezone',
          label: l10n.timeZone,
          initial: _zone,
        ),
      ],
    );

    if (!mounted || result == null) {
      return;
    }

    final zone = result['timezone'];

    if (supportedTimeZone(zone) == null) {
      return;
    }

    setState(() {
      _customZone = zone;
      _selected = null;
    });
  }

  Future<void> _openTools() async {
    await Navigator.of(context).push<void>(
      MaterialPageRoute<void>(
        builder: (_) => const tools.PlanningScreen(),
      ),
    );

    if (mounted) {
      _refresh();
    }
  }

  Future<void> _write(
    String action,
    PlanningMap parameters,
    String success,
  ) async {
    if (_saving || !mounted) {
      return;
    }

    setState(() {
      _saving = true;
    });

    try {
      final repository = ref.read(
        planningRepositoryProvider,
      );

      await repository.request(
        action,
        parameters,
      );

      if (!mounted) {
        return;
      }

      _changed();
      _message(success);
    } catch (_) {
      if (mounted) {
        _message(context.l10n.planSaveFailed);
      }
    } finally {
      if (mounted) {
        setState(() {
          _saving = false;
        });
      }
    }
  }

  Future<void> _editBlock(
    DateTime date, {
    PlanEntry? entry,
    int? minute,
  }) async {
    if (_saving) {
      return;
    }

    final l10n = context.l10n;

    final zone = _zone;
    final raw = entry?.raw;

    final startMinute = minute ?? planCurrentMinute(zone);

    final result = await showPlanningDialog(
      context,
      timeZone: zone,
      title: entry == null
          ? l10n.planAddAppointment
          : l10n.planEditAppointment,
      message: l10n.planTimesShownIn(zone),
      confirmLabel: l10n.save,
      fields: [
        PlanningField(
          key: 'title',
          label: l10n.planTitle,
          initial: entry?.title ?? '',
        ),
        PlanningField(
          key: 'description',
          label: l10n.planNotes,
          initial: raw?.optionalText('description') ?? '',
          required: false,
        ),
        PlanningField(
          key: 'kind',
          label: l10n.planType,
          initial: entry?.kind ?? 'external_commitment',
          options: {
            'external_commitment': l10n.planAppointment,
            'protected_time': l10n.planProtectedTime,
            'break': l10n.planBreak,
            'unavailable': l10n.planUnavailable,
          },
        ),
        PlanningField(
          key: 'start',
          label: l10n.planStart,
          initial: raw?.text('start_edit') ??
              planDateTimeText(date, startMinute),
        ),
        PlanningField(
          key: 'end',
          label: l10n.planEnd,
          initial: raw?.text('end_edit') ??
              planDateTimeText(date, startMinute + 60),
        ),
      ],
    );

    if (!mounted || result == null) {
      return;
    }

    await _write(
      'planning.calendar.write',
      {
        ...result,
        'operation': 'save',
        'id': entry?.id ?? '',
        'revision': raw?.number('revision') ?? 0,
        'timezone': zone,
        'confirmed': true,
      },
      l10n.planAppointmentSaved,
    );
  }

  Future<void> _archiveBlock(PlanEntry entry) async {
    final l10n = context.l10n;
    final zone = _zone;

    final confirmed = await showPlanningDialog(
      context,
      timeZone: zone,
      title: l10n.planRemoveAppointment,
      message: '${entry.title}\n${entry.timeLabel}',
      fields: const [],
      confirmLabel: l10n.planRemove,
    );

    if (!mounted || confirmed == null) {
      return;
    }

    await _write(
      'planning.calendar.write',
      {
        'operation': 'archive',
        'id': entry.id,
        'revision': entry.raw.number('revision'),
        'timezone': zone,
        'confirmed': true,
      },
      l10n.planAppointmentRemoved,
    );
  }

  Future<void> _scheduleTask(PlanTask task) async {
    if (_saving) {
      return;
    }

    final l10n = context.l10n;
    final date = _day;
    final zone = _zone;

    final duration = task.minutes ?? 30;
    final minute = planCurrentMinute(zone);

    final result = await showPlanningDialog(
      context,
      timeZone: zone,
      title: l10n.planScheduleTask,
      message: '${task.title}\n$zone\n\n'
          '${l10n.planScheduleDescription}',
      confirmLabel: l10n.planAddToCalendar,
      fields: [
        PlanningField(
          key: 'start',
          label: l10n.planStart,
          initial: planDateTimeText(date, minute),
        ),
        PlanningField(
          key: 'end',
          label: l10n.planEnd,
          initial: planDateTimeText(
            date,
            minute + duration,
          ),
        ),
      ],
    );

    if (!mounted || result == null) {
      return;
    }

    try {
      final start = parseProjectTimestamp(
        result['start']!,
        timeZone: zone,
        allowDateOnly: false,
      );

      final end = parseProjectTimestamp(
        result['end']!,
        timeZone: zone,
        allowDateOnly: false,
      );

      if (!DateTime.parse(end).isAfter(DateTime.parse(start))) {
        _message(l10n.planEndAfterStart);
        return;
      }

      await _write(
        'commitment.create',
        {
          'task_id': task.id,
          'task_revision': task.record.revision,
          'timezone': zone,
          'start': start,
          'end': end,
          'confirmed': true,
        },
        l10n.planTaskAdded,
      );
    } on FormatException {
      _message(l10n.planInvalidTime);
    }
  }

  Future<void> _completeTask(PlanTask task) async {
    if (_saving) {
      return;
    }

    final l10n = context.l10n;

    final repository = ref.read(
      workspaceRepositoryProvider,
    );

    if (!repository.supports('task.complete') ||
        !repository.supports('task.completion_review')) {
      _message(l10n.planCompletionUnavailable);
      return;
    }

    final result = await workspaceOverlay<bool>(
      context,
      OverviewCompletion(
        repository: repository,
        task: task.record,
      ),
    );

    if (mounted && result == true) {
      _changed();
      _message(l10n.planTaskCompleted);
    }
  }

  Future<void> _moveCommitment(PlanEntry entry) async {
    final l10n = context.l10n;
    final zone = _zone;

    final result = await showPlanningDialog(
      context,
      timeZone: zone,
      title: l10n.planMoveTask,
      message: '${entry.title}\n$zone\n\n'
          '${l10n.planMoveDescription}',
      confirmLabel: l10n.planMoveTask,
      fields: [
        PlanningField(
          key: 'start',
          label: l10n.planStart,
          initial: entry.raw.text('start_edit'),
        ),
        PlanningField(
          key: 'end',
          label: l10n.planEnd,
          initial: entry.raw.text('end_edit'),
        ),
        PlanningField(
          key: 'reason',
          label: l10n.planReason,
        ),
      ],
    );

    if (!mounted || result == null) {
      return;
    }

    try {
      final start = parseProjectTimestamp(
        result['start']!,
        timeZone: zone,
        allowDateOnly: false,
      );

      final end = parseProjectTimestamp(
        result['end']!,
        timeZone: zone,
        allowDateOnly: false,
      );

      if (!DateTime.parse(end).isAfter(DateTime.parse(start))) {
        _message(l10n.planEndAfterStart);
        return;
      }

      await _write(
        'commitment.postpone',
        {
          'id': entry.id,
          'revision': entry.raw.number('revision'),
          'task_revision': entry.raw.number('task_revision'),
          'timezone': zone,
          'start': start,
          'end': end,
          'reason': result['reason'],
          'confirmed': true,
        },
        l10n.planTaskMoved,
      );
    } on FormatException {
      _message(l10n.planInvalidTime);
    }
  }

  Future<void> _removeCommitment(PlanEntry entry) async {
    final l10n = context.l10n;

    final result = await showPlanningDialog(
      context,
      timeZone: _zone,
      title: l10n.planRemoveFromCalendar,
      message: l10n.planKeepTask,
      confirmLabel: l10n.planRemove,
      fields: [
        PlanningField(
          key: 'reason',
          label: l10n.planReason,
        ),
      ],
    );

    if (!mounted || result == null) {
      return;
    }

    await _write(
      'commitment.resolve',
      {
        'id': entry.id,
        'revision': entry.raw.number('revision'),
        'status': 'cancelled',
        'reason': result['reason'],
        'confirmed': true,
      },
      l10n.planRemovedFromCalendar,
    );
  }

  Future<void> _openEntry(
    PlanDay day,
    PlanEntry entry,
  ) async {
    if (_saving) {
      return;
    }

    final l10n = context.l10n;

    _select(day.date);

    final description =
        (entry.raw['description'] ?? '').toString().trim();

    final date = planFormattedDate(
      context,
      day.date,
      l10n.planDatePattern,
    );

    final result = await workspaceOverlay<String>(
      context,
      Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            entry.title,
            style: Theme.of(context).textTheme.titleLarge,
          ),
          const SizedBox(height: 12),
          Text('$date  ·  ${entry.timeLabel}'),
          const SizedBox(height: 5),
          Text(_zone),
          if (entry.overlap) ...[
            const SizedBox(height: 12),
            Text(
              l10n.planOverlap,
              style: const TextStyle(
                color: Color(0xFFC38935),
              ),
            ),
          ],
          if (description.isNotEmpty) ...[
            const SizedBox(height: 14),
            Text(description),
          ],
          const SizedBox(height: 18),
          Wrap(
            spacing: 8,
            runSpacing: 8,
            children: [
              if (entry.commitment || entry.editable)
                FilledButton(
                  onPressed: () {
                    Navigator.of(context).pop('edit');
                  },
                  child: Text(
                    entry.commitment ? l10n.planMove : l10n.edit,
                  ),
                ),
              if (entry.commitment || entry.editable)
                OutlinedButton(
                  onPressed: () {
                    Navigator.of(context).pop('remove');
                  },
                  child: Text(l10n.planRemove),
                ),
              TextButton(
                onPressed: () {
                  Navigator.of(context).pop();
                },
                child: Text(l10n.close),
              ),
            ],
          ),
        ],
      ),
    );

    if (!mounted || result == null) {
      return;
    }

    if (result == 'edit') {
      if (entry.commitment) {
        await _moveCommitment(entry);
      } else if (entry.editable) {
        await _editBlock(day.date, entry: entry);
      }
    } else if (result == 'remove') {
      if (entry.commitment) {
        await _removeCommitment(entry);
      } else if (entry.editable) {
        await _archiveBlock(entry);
      }
    }
  }

  Future<void> _menu(_PlanMenu value) async {
    switch (value) {
      case _PlanMenu.today:
        ref.invalidate(planTodayProvider(_zone));
        _select(ref.read(planTodayProvider(_zone)));

      case _PlanMenu.date:
        await _pickDate();

      case _PlanMenu.previous:
        _move(-7);

      case _PlanMenu.next:
        _move(7);

      case _PlanMenu.add:
        await _editBlock(_day);

      case _PlanMenu.zone:
        await _changeZone();

      case _PlanMenu.tools:
        await _openTools();

      case _PlanMenu.refresh:
        _refresh();
    }
  }

  String _dateTitle(
    List<PlanDay> days, {
    required bool mobile,
  }) {
    final l10n = context.l10n;

    if (mobile || !_week) {
      return planFormattedDate(
        context,
        _day,
        l10n.planDayPattern,
      );
    }

    final first = days.first.date;
    final last = days.last.date;

    final start = planFormattedDate(
      context,
      first,
      first.year == last.year
          ? l10n.planWeekStartPattern
          : l10n.planDatePattern,
    );

    final end = planFormattedDate(
      context,
      last,
      l10n.planWeekEndPattern,
    );

    return l10n.planDateRange(start, end);
  }

  Widget _dateMenu(
    String title, {
    required bool mobile,
  }) {
    final l10n = context.l10n;

    return PopupMenuButton<_PlanMenu>(
      key: const ValueKey('plan-date-menu'),
      enabled: !_saving,
      tooltip: l10n.planCalendarOptions,
      onSelected: _menu,
      itemBuilder: (context) {
        return [
          PopupMenuItem(
            value: _PlanMenu.today,
            child: Text(l10n.today),
          ),
          PopupMenuItem(
            value: _PlanMenu.date,
            child: Text(l10n.planChooseDate),
          ),
          if (mobile) ...[
            PopupMenuItem(
              value: _PlanMenu.previous,
              child: Text(l10n.planPreviousWeek),
            ),
            PopupMenuItem(
              value: _PlanMenu.next,
              child: Text(l10n.planNextWeek),
            ),
            PopupMenuItem(
              value: _PlanMenu.add,
              child: Text(l10n.planAddAppointment),
            ),
          ],
          const PopupMenuDivider(),
          PopupMenuItem(
            value: _PlanMenu.zone,
            child: Text('${l10n.timeZone} · $_zone'),
          ),
          PopupMenuItem(
            value: _PlanMenu.tools,
            child: Text(l10n.planTools),
          ),
          PopupMenuItem(
            value: _PlanMenu.refresh,
            child: Text(l10n.refresh),
          ),
        ];
      },
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 5),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            Flexible(
              child: Text(
                title,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: TextStyle(
                  color: PlanStyle.text(context),
                  fontSize: mobile ? 15 : 16,
                  fontWeight: FontWeight.w600,
                ),
              ),
            ),
            const SizedBox(width: 4),
            const Icon(
              Icons.keyboard_arrow_down_rounded,
              size: 17,
            ),
          ],
        ),
      ),
    );
  }

  Widget _roundButton(
    IconData icon,
    String tooltip,
    VoidCallback onPressed,
  ) {
    return SizedBox.square(
      dimension: 32,
      child: DecoratedBox(
        decoration: PlanStyle.glass(
          context,
          radius: 16,
        ),
        child: IconButton(
          tooltip: tooltip,
          onPressed: _saving ? null : onPressed,
          padding: EdgeInsets.zero,
          style: IconButton.styleFrom(
            minimumSize: const Size(32, 32),
            maximumSize: const Size(32, 32),
            tapTargetSize: MaterialTapTargetSize.shrinkWrap,
          ),
          icon: Icon(icon, size: 17),
        ),
      ),
    );
  }

  Widget _viewChoice(
    String label,
    bool week,
  ) {
    final selected = _week == week;

    return Material(
      color: Colors.transparent,
      child: InkWell(
        key: ValueKey(
          week ? 'plan-week-view' : 'plan-day-view',
        ),
        borderRadius: BorderRadius.circular(16),
        onTap: () {
          setState(() {
            _week = week;
          });
        },
        child: Container(
          width: 58,
          height: 30,
          alignment: Alignment.center,
          decoration: selected
              ? PlanStyle.glass(
                  context,
                  radius: 16,
                  selected: PlanStyle.dark(context),
                )
              : null,
          child: Text(
            label,
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: TextStyle(
              fontSize: 12.5,
              color: PlanStyle.text(context),
              fontWeight: selected
                  ? FontWeight.w600
                  : FontWeight.w400,
            ),
          ),
        ),
      ),
    );
  }

  Widget _desktopToolbar(List<PlanDay> days) {
    final l10n = context.l10n;

    return SizedBox(
      key: const ValueKey('plan-desktop-toolbar'),
      height: 46,
      child: Row(
        children: [
          _roundButton(
            Icons.chevron_left_rounded,
            l10n.planPrevious,
            () => _move(_week ? -7 : -1),
          ),
          const SizedBox(width: 7),
          _roundButton(
            Icons.chevron_right_rounded,
            l10n.planNext,
            () => _move(_week ? 7 : 1),
          ),
          const SizedBox(width: 13),
          Expanded(
            child: Align(
              alignment: Alignment.centerLeft,
              child: _dateMenu(
                _dateTitle(days, mobile: false),
                mobile: false,
              ),
            ),
          ),
          const SizedBox(width: 10),
          Container(
            padding: const EdgeInsets.all(2),
            decoration: PlanStyle.glass(
              context,
              radius: 18,
            ),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                _viewChoice(l10n.day, false),
                _viewChoice(l10n.week, true),
              ],
            ),
          ),
          const SizedBox(width: 10),
          _roundButton(
            Icons.add_rounded,
            l10n.planAddAppointment,
            () => _editBlock(_day),
          ),
        ],
      ),
    );
  }

  Widget _mobileDays(List<PlanDay> days) {
    return SizedBox(
      height: 46,
      child: Row(
        children: [
          for (final day in days)
            Expanded(
              child: Padding(
                padding: const EdgeInsets.symmetric(
                  horizontal: 2,
                ),
                child: _mobileDay(day),
              ),
            ),
        ],
      ),
    );
  }

  Widget _mobileDay(PlanDay day) {
    final selected = DateUtils.isSameDay(day.date, _day);

    final weekday = planFormattedDate(
      context,
      day.date,
      context.l10n.planWeekdayPattern,
    );

    return Material(
      color: Colors.transparent,
      child: InkWell(
        key: ValueKey(
          'plan-day-${calendarDateText(day.date)}',
        ),
        borderRadius: BorderRadius.circular(12),
        onTap: () => _select(day.date),
        child: Container(
          alignment: Alignment.center,
          padding: const EdgeInsets.symmetric(
            horizontal: 3,
            vertical: 3,
          ),
          decoration: selected
              ? PlanStyle.glass(
                  context,
                  radius: 12,
                  selected: true,
                )
              : null,
          child: FittedBox(
            fit: BoxFit.scaleDown,
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                Text(
                  weekday,
                  style: TextStyle(
                    fontSize: 11.5,
                    fontWeight: selected
                        ? FontWeight.w600
                        : FontWeight.w500,
                    color: selected
                        ? PlanStyle.green(context)
                        : PlanStyle.muted(context),
                  ),
                ),
                const SizedBox(height: 2),
                Text(
                  '${day.date.day}',
                  style: TextStyle(
                    fontSize: 14,
                    color: PlanStyle.text(context),
                    fontWeight: FontWeight.w600,
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }

  Widget _taskCard(
    PlanTask task, {
    BuildContext? sheetContext,
  }) {
    final l10n = context.l10n;
    final dark = PlanStyle.dark(context);

    final mobile = sheetContext != null;

    final dot = task.priority >= 4
        ? dark
            ? const Color(0xFFF2D157)
            : const Color(0xFFE7BB73)
        : dark
            ? const Color(0xFF9DEA62)
            : const Color(0xFFA6C497);

    Future<void> schedule() async {
      if (sheetContext != null) {
        Navigator.of(sheetContext).pop();
      }

      await _scheduleTask(task);
    }

    Future<void> complete() async {
      if (sheetContext != null) {
        Navigator.of(sheetContext).pop();
      }

      await _completeTask(task);
    }

    return Container(
      key: ValueKey('plan-task-${task.id}'),
      margin: const EdgeInsets.only(bottom: 5),
      decoration: PlanStyle.glass(
        context,
        radius: 13,
      ),
      child: Material(
        color: Colors.transparent,
        child: InkWell(
          onTap: _saving ? null : schedule,
          borderRadius: BorderRadius.circular(13),
          child: Padding(
            padding: EdgeInsets.fromLTRB(
              3,
              mobile ? 6 : 5,
              10,
              mobile ? 6 : 5,
            ),
            child: Row(
              children: [
                SizedBox.square(
                  dimension: mobile ? 40 : 32,
                  child: IconButton(
                    tooltip: l10n.overviewCompleteTask,
                    padding: EdgeInsets.zero,
                    style: IconButton.styleFrom(
                      tapTargetSize:
                          MaterialTapTargetSize.shrinkWrap,
                      minimumSize: Size.square(
                        mobile ? 40 : 32,
                      ),
                    ),
                    icon: const Icon(
                      Icons.check_box_outline_blank,
                      size: 17,
                    ),
                    onPressed: _saving ? null : complete,
                  ),
                ),
                const SizedBox(width: 3),
                Expanded(
                  child: Column(
                    mainAxisSize: MainAxisSize.min,
                    crossAxisAlignment:
                        CrossAxisAlignment.start,
                    children: [
                      Tooltip(
                        message: task.title,
                        child: Text(
                          task.title,
                          maxLines: 2,
                          overflow: TextOverflow.ellipsis,
                          style: TextStyle(
                            fontSize: 13,
                            height: 1.2,
                            fontWeight: FontWeight.w600,
                            color: PlanStyle.text(context),
                          ),
                        ),
                      ),
                      const SizedBox(height: 2),
                      Text(
                        planDuration(
                          task.minutes,
                          localizations: l10n,
                        ),
                        maxLines: 1,
                        style: TextStyle(
                          fontSize: 11.5,
                          height: 1.15,
                          color: PlanStyle.muted(context),
                        ),
                      ),
                    ],
                  ),
                ),
                const SizedBox(width: 7),
                Container(
                  width: 8,
                  height: 8,
                  decoration: BoxDecoration(
                    color: dot,
                    shape: BoxShape.circle,
                    boxShadow: dark
                        ? [
                            BoxShadow(
                              color: dot.withValues(alpha: .2),
                              blurRadius: 4,
                            ),
                          ]
                        : null,
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }

  String _taskCount(PlanCalendarData data) {
    final l10n = context.l10n;

    if (data.taskListUnavailable) {
      return l10n.planUnavailable;
    }

    if (data.taskListIncomplete) {
      return l10n.planMoreTasks(data.tasks.length);
    }

    return l10n.planTaskCount(data.tasks.length);
  }

  Widget _taskList(
    PlanCalendarData data, {
    BuildContext? sheetContext,
  }) {
    final l10n = context.l10n;

    if (data.taskListUnavailable) {
      return Center(
        child: TextButton(
          onPressed: () {
            if (sheetContext != null) {
              Navigator.of(sheetContext).pop();
            }

            _refresh();
          },
          child: Text(l10n.planTasksUnavailable),
        ),
      );
    }

    if (data.tasks.isEmpty) {
      return Center(
        child: Padding(
          padding: const EdgeInsets.all(10),
          child: Text(
            l10n.planNoUnscheduled,
            textAlign: TextAlign.center,
          ),
        ),
      );
    }

    return ListView.builder(
      key: const ValueKey('plan-unscheduled-list'),
      primary: false,
      padding: const EdgeInsets.fromLTRB(2, 3, 2, 14),
      itemCount: data.tasks.length,
      itemBuilder: (context, index) {
        return _taskCard(
          data.tasks[index],
          sheetContext: sheetContext,
        );
      },
    );
  }

  Widget _sidePanel(PlanCalendarData data) {
    final l10n = context.l10n;

    return Container(
      key: const ValueKey('plan-unscheduled-panel'),
      decoration: BoxDecoration(
        border: Border(
          left: BorderSide(
            color: PlanStyle.line(context),
            width: .8,
          ),
        ),
      ),
      padding: EdgeInsets.fromLTRB(
        _collapsed ? 3 : 12,
        8,
        0,
        0,
      ),
      child: _collapsed
          ? Align(
              alignment: Alignment.topCenter,
              child: IconButton(
                tooltip: l10n.planShowUnscheduled,
                padding: EdgeInsets.zero,
                onPressed: () {
                  setState(() {
                    _collapsed = false;
                  });
                },
                icon: const Icon(
                  Icons.chevron_left_rounded,
                  size: 19,
                ),
              ),
            )
          : Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                InkWell(
                  key: const ValueKey('plan-collapse-tasks'),
                  borderRadius: BorderRadius.circular(10),
                  onTap: () {
                    setState(() {
                      _collapsed = true;
                    });
                  },
                  child: Padding(
                    padding: const EdgeInsets.symmetric(
                      vertical: 4,
                    ),
                    child: Row(
                      children: [
                        Expanded(
                          child: Text(
                            l10n.planUnscheduled,
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                            style: TextStyle(
                              fontSize: 16,
                              fontWeight: FontWeight.w600,
                              color: PlanStyle.text(context),
                            ),
                          ),
                        ),
                        const Icon(
                          Icons.keyboard_arrow_down_rounded,
                          size: 18,
                        ),
                      ],
                    ),
                  ),
                ),
                const SizedBox(height: 1),
                Text(
                  _taskCount(data),
                  style: TextStyle(
                    fontSize: 12,
                    color: PlanStyle.muted(context),
                  ),
                ),
                const SizedBox(height: 10),
                Expanded(
                  child: _taskList(data),
                ),
              ],
            ),
    );
  }

  Future<void> _openTaskSheet(
    PlanCalendarData data,
  ) async {
    await showModalBottomSheet<void>(
      context: context,
      isScrollControlled: true,
      useSafeArea: true,
      showDragHandle: true,
      clipBehavior: Clip.antiAlias,
      shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(
          top: Radius.circular(24),
        ),
      ),
      builder: (sheetContext) {
        return SafeArea(
          top: false,
          child: SizedBox(
            height: MediaQuery.sizeOf(sheetContext).height * .68,
            child: Padding(
              padding: const EdgeInsets.fromLTRB(
                14,
                0,
                14,
                10,
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Row(
                    children: [
                      Expanded(
                        child: Text(
                          sheetContext.l10n.planUnscheduled,
                          style: const TextStyle(
                            fontSize: 18,
                            fontWeight: FontWeight.w600,
                          ),
                        ),
                      ),
                      IconButton(
                        tooltip: sheetContext.l10n.close,
                        onPressed: () {
                          Navigator.of(sheetContext).pop();
                        },
                        icon: const Icon(
                          Icons.close_rounded,
                          size: 20,
                        ),
                      ),
                    ],
                  ),
                  Text(
                    _taskCount(data),
                    style: TextStyle(
                      fontSize: 12,
                      color: PlanStyle.muted(sheetContext),
                    ),
                  ),
                  const SizedBox(height: 10),
                  Expanded(
                    child: _taskList(
                      data,
                      sheetContext: sheetContext,
                    ),
                  ),
                ],
              ),
            ),
          ),
        );
      },
    );
  }

  Widget _mobileTaskBar(PlanCalendarData data) {
    final l10n = context.l10n;

    final count = data.taskListUnavailable
        ? l10n.overviewUnavailableValue
        : '${data.tasks.length}'
            '${data.taskListIncomplete ? '+' : ''}';

    final summary = data.summary(
      localizations: l10n,
    );

    return Container(
      decoration: PlanStyle.glass(context, radius: 18),
      child: Material(
        color: Colors.transparent,
        child: InkWell(
          key: const ValueKey('plan-unscheduled-bar'),
          borderRadius: BorderRadius.circular(18),
          onTap: () => _openTaskSheet(data),
          child: Padding(
            padding: const EdgeInsets.symmetric(
              horizontal: 13,
              vertical: 8,
            ),
            child: Row(
              children: [
                const Icon(
                  Icons.layers_outlined,
                  size: 20,
                ),
                const SizedBox(width: 10),
                Expanded(
                  child: Column(
                    mainAxisSize: MainAxisSize.min,
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        l10n.planUnscheduledCount(count),
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: const TextStyle(
                          fontSize: 14,
                          fontWeight: FontWeight.w600,
                        ),
                      ),
                      if (summary.isNotEmpty) ...[
                        const SizedBox(height: 2),
                        Text(
                          summary,
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                          style: TextStyle(
                            fontSize: 11,
                            color: PlanStyle.muted(context),
                          ),
                        ),
                      ],
                    ],
                  ),
                ),
                const Icon(
                  Icons.keyboard_arrow_up_rounded,
                  size: 20,
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }

  List<PlanDay> _visibleDays(PlanCalendarData data) {
    if (_day.weekday <= DateTime.friday) {
      return data.days.take(5).toList();
    }

    return data.days.skip(2).take(5).toList();
  }

  Widget _calendar(
    PlanCalendarData data, {
    required bool mobile,
  }) {
    final visible = _visibleDays(data);

    final selectedDay = data.dayFor(_day);

    final grid = PlanCalendarGrid(
      days: mobile || !_week ? [selectedDay] : visible,
      selected: _day,
      mobile: mobile,
      onDaySelected: _select,
      onEntry: _openEntry,
      onEmptyTime: (date, minute) {
        _select(date);

        _editBlock(
          date,
          minute: minute,
        );
      },
    );

    if (mobile) {
      return Padding(
        padding: const EdgeInsets.fromLTRB(
          5,
          0,
          5,
          5,
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Align(
              alignment: Alignment.centerLeft,
              child: _dateMenu(
                _dateTitle(visible, mobile: true),
                mobile: true,
              ),
            ),
            GestureDetector(
              behavior: HitTestBehavior.translucent,
              onHorizontalDragEnd: (details) {
                final velocity = details.primaryVelocity ?? 0;

                if (velocity.abs() > 140) {
                  _move(velocity < 0 ? 7 : -7);
                }
              },
              child: _mobileDays(visible),
            ),
            const SizedBox(height: 4),
            Expanded(child: grid),
            const SizedBox(height: 5),
            _mobileTaskBar(data),
          ],
        ),
      );
    }

    return Padding(
      padding: const EdgeInsets.fromLTRB(
        8,
        0,
        6,
        8,
      ),
      child: LayoutBuilder(
        builder: (context, constraints) {
          final panelWidth = _collapsed
              ? 40.0
              : (constraints.maxWidth * .19)
                  .clamp(210.0, 270.0)
                  .toDouble();

          return Row(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Expanded(
                child: Column(
                  children: [
                    _desktopToolbar(visible),
                    const SizedBox(height: 4),
                    Expanded(child: grid),
                  ],
                ),
              ),
              const SizedBox(width: 12),
              SizedBox(
                width: panelWidth,
                child: _sidePanel(data),
              ),
            ],
          );
        },
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;

    final zone = _zone;

    final today = ref.watch(
      planTodayProvider(zone),
    );

    final selected = _selected ?? today;

    final request = (
      monday: calendarDateText(planMonday(selected)),
      zone: zone,
    );

    final result = ref.watch(
      planCalendarProvider(request),
    );

    return LayoutBuilder(
      builder: (context, constraints) {
        final mobile = constraints.maxWidth < 900;

        if (constraints.maxHeight < 210 ||
            constraints.maxWidth < 220) {
          return Center(
            child: TextButton(
              onPressed: _openTools,
              child: Text(l10n.planOpenTools),
            ),
          );
        }

        return Stack(
          fit: StackFit.expand,
          children: [
            result.when(
              skipLoadingOnRefresh: true,
              skipLoadingOnReload: false,
              data: (data) {
                return _calendar(
                  data,
                  mobile: mobile,
                );
              },
              loading: () {
                return const Center(
                  child: CircularProgressIndicator(),
                );
              },
              error: (error, stack) {
                return Center(
                  child: SingleChildScrollView(
                    child: Padding(
                      padding: const EdgeInsets.all(20),
                      child: Column(
                        mainAxisSize: MainAxisSize.min,
                        children: [
                          const Icon(
                            Icons.calendar_month_outlined,
                            size: 34,
                          ),
                          const SizedBox(height: 12),
                          Text(l10n.planCalendarUnavailable),
                          const SizedBox(height: 12),
                          Wrap(
                            spacing: 8,
                            runSpacing: 8,
                            children: [
                              FilledButton(
                                onPressed: _refresh,
                                child: Text(l10n.retry),
                              ),
                              TextButton(
                                onPressed: _openTools,
                                child: Text(l10n.planTools),
                              ),
                            ],
                          ),
                        ],
                      ),
                    ),
                  ),
                );
              },
            ),
            if (_saving || result.isRefreshing)
              const Positioned(
                top: 0,
                left: 0,
                right: 0,
                child: LinearProgressIndicator(
                  minHeight: 2,
                ),
              ),
          ],
        );
      },
    );
  }
}
