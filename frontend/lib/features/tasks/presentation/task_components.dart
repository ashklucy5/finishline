import 'package:flutter/material.dart';
import 'package:intl/intl.dart';

import '../../../core/configuration/time_zone_preferences.dart';
import '../../../core/time/calendar_time.dart';
import '../../../design_system/surfaces/electric_border.dart';
import '../../workspace/domain/workspace_record.dart';
import '../application/task_workspace_data.dart';
import 'task_strings.dart';

class TaskPalette {
  const TaskPalette({
    required this.dark,
  });

  factory TaskPalette.of(BuildContext context) {
    return TaskPalette(
      dark: Theme.of(context).brightness == Brightness.dark,
    );
  }

  final bool dark;

  Color get text => dark
      ? const Color(0xFFF0F1F3)
      : const Color(0xFF222326);

  Color get muted => dark
      ? const Color(0xFFB7BAC0)
      : const Color(0xFF606469);

  Color get edge => dark
      ? const Color(0xFF34363A)
      : const Color(0xFFE3E5E8);

  Color get divider => dark
      ? const Color(0xFF2C2E32)
      : const Color(0xFFE8E9EB);

  Color get green => dark
      ? const Color(0xFFA9DE78)
      : const Color(0xFF537442);

  Color get ready => dark
      ? const Color(0xFF91D95B)
      : const Color(0xFFA5BD91);

  Color get amber => dark
      ? const Color(0xFFF2CF5D)
      : const Color(0xFFE9BA72);

  Color get purple => dark
      ? const Color(0xFFB9A1DE)
      : const Color(0xFFAA8EC0);

  Color get danger => dark
      ? const Color(0xFFFFA29D)
      : const Color(0xFFAB4745);

  Color get selected => dark
      ? const Color(0xFF20321D)
      : const Color(0xFFF0F5EA);

  Color get surface => dark
      ? const Color(0xFF1B1D20)
      : const Color(0xFFFAFBFC);

  Color get highlight => dark
      ? const Color(0xFF34373B)
      : const Color(0xFFFFFFFF);

  Color status(String? status) {
    return switch (status) {
      'ready' => ready,
      'in_progress' => amber,
      'completed' => ready,
      'on_hold' => purple,
      'cancelled' => danger,
      _ => muted,
    };
  }
}

class TaskGlassButton extends StatelessWidget {
  const TaskGlassButton({
    super.key,
    required this.child,
    required this.onPressed,
    this.selected = false,
    this.radius = 22,
    this.padding = const EdgeInsets.symmetric(
      horizontal: 15,
      vertical: 9,
    ),
    this.tooltip,
  });

  final Widget child;

  final VoidCallback? onPressed;

  final bool selected;

  final double radius;

  final EdgeInsetsGeometry padding;

  final String? tooltip;

  @override
  Widget build(BuildContext context) {
    final colors = TaskPalette.of(context);

    final borderRadius = BorderRadius.circular(radius);

    final foreground = selected
        ? colors.green
        : colors.text;

    final surface = selected
        ? colors.selected
        : colors.surface;

    Widget result = ElectricBorder(
      enabled: onPressed != null,
      borderRadius: borderRadius,
      color: colors.green,
      child: DecoratedBox(
        decoration: BoxDecoration(
          borderRadius: borderRadius,
          border: Border.all(
            color: selected
                ? colors.green.withValues(alpha: .45)
                : colors.edge,
          ),
          gradient: LinearGradient(
            begin: Alignment.topLeft,
            end: Alignment.bottomRight,
            colors: [
              Color.lerp(
                surface,
                colors.highlight,
                colors.dark ? .45 : .72,
              )!,
              surface,
              surface,
            ],
            stops: const [0, .47, 1],
          ),
          boxShadow: [
            BoxShadow(
              color: Colors.black.withValues(
                alpha: colors.dark ? .20 : .055,
              ),
              offset: const Offset(0, 2),
              blurRadius: 5,
            ),
          ],
        ),
        child: Material(
          type: MaterialType.transparency,
          child: InkWell(
            borderRadius: borderRadius,
            onTap: onPressed,
            child: Padding(
              padding: padding,
              child: IconTheme(
                data: IconThemeData(
                  color: foreground,
                  size: 19,
                ),
                child: DefaultTextStyle(
                  style: TextStyle(
                    fontFamily: 'Inter',
                    fontSize: 14,
                    fontWeight: selected
                        ? FontWeight.w600
                        : FontWeight.w500,
                    color: foreground,
                  ),
                  child: child,
                ),
              ),
            ),
          ),
        ),
      ),
    );

    if (tooltip != null) {
      result = Tooltip(
        message: tooltip!,
        child: result,
      );
    }

    return Semantics(
      button: true,
      selected: selected,
      enabled: onPressed != null,
      child: Opacity(
        opacity: onPressed == null ? .50 : 1,
        child: result,
      ),
    );
  }
}

class TaskStatusDot extends StatelessWidget {
  const TaskStatusDot({
    super.key,
    required this.status,
    this.size = 13,
  });

  final String? status;

  final double size;

  @override
  Widget build(BuildContext context) {
    final colors = TaskPalette.of(context);

    final color = colors.status(status);

    return Container(
      height: size,
      width: size,
      decoration: BoxDecoration(
        shape: BoxShape.circle,
        color: color,
        border: Border.all(
          color: color.withValues(alpha: .7),
        ),
        boxShadow: [
          if (colors.dark)
            BoxShadow(
              color: color.withValues(alpha: .1),
              blurRadius: 5,
            ),
        ],
      ),
    );
  }
}

class TaskPriorityBars extends StatelessWidget {
  const TaskPriorityBars({
    super.key,
    required this.priority,
  });

  final int priority;

  @override
  Widget build(BuildContext context) {
    final colors = TaskPalette.of(context);

    final strings = TaskStrings.of(context);

    final bars = switch (priority) {
      >= 5 => 3,
      >= 3 => 2,
      >= 2 => 1,
      _ => 0,
    };

    final color = colors.dark
        ? colors.ready
        : bars == 1
        ? colors.purple
        : colors.amber;

    if (bars == 0) {
      return const SizedBox(width: 24);
    }

    return Tooltip(
      message: '${strings.priority} $priority',
      child: SizedBox(
        width: 24,
        child: Row(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            for (var i = 0; i < bars; i++)
              Container(
                margin: const EdgeInsets.symmetric(
                  horizontal: 1.6,
                ),
                height: 15,
                width: 3.4,
                decoration: BoxDecoration(
                  color: color,
                  borderRadius: BorderRadius.circular(1.5),
                ),
              ),
          ],
        ),
      ),
    );
  }
}

class TaskCompletionControl extends StatelessWidget {
  const TaskCompletionControl({
    super.key,
    required this.task,
    required this.onPressed,
  });

  final WorkspaceRecord task;

  final VoidCallback? onPressed;

  @override
  Widget build(BuildContext context) {
    final colors = TaskPalette.of(context);

    final strings = TaskStrings.of(context);

    final completed = task.status == 'completed';

    final progress = task.status == 'in_progress';

    final icon = progress
        ? SizedBox.square(
            dimension: 22,
            child: CircularProgressIndicator(
              value: .56,
              strokeWidth: 2.6,
              color: colors.ready,
              backgroundColor: colors.ready.withValues(
                alpha: .23,
              ),
            ),
          )
        : Icon(
            completed
                ? Icons.check_box_rounded
                : Icons.check_box_outline_blank_rounded,
            size: 23,
            color: completed
                ? colors.ready
                : colors.muted,
          );

    return Semantics(
      checked: completed,
      child: IconButton(
        tooltip: completed
            ? strings.reopen
            : strings.complete,
        onPressed: onPressed,
        padding: EdgeInsets.zero,
        constraints: const BoxConstraints(
          minWidth: 42,
          minHeight: 44,
        ),
        icon: icon,
      ),
    );
  }
}

DateTime? taskDeadline(
  WorkspaceRecord task,
  String zone,
) {
  final date = task.value('deadline.due_date');

  final instant = task.value('deadline.due_at');

  if (date is String && date.isNotEmpty) {
    try {
      final parsed = parseCalendarDate(date);

      return DateTime.utc(
        parsed.year,
        parsed.month,
        parsed.day,
      );
    } on FormatException {
      return null;
    }
  }

  if (instant is String && instant.isNotEmpty) {
    final displayed = projectDateDisplay(
      instant,
      zone,
    );

    if (displayed.length < 10) {
      return null;
    }

    try {
      final parsed = parseCalendarDate(
        displayed.substring(0, 10),
      );

      return DateTime.utc(
        parsed.year,
        parsed.month,
        parsed.day,
      );
    } on FormatException {
      return null;
    }
  }

  return null;
}

String taskDeadlineLabel(
  BuildContext context,
  WorkspaceRecord task, {
  bool relative = true,
}) {
  final strings = TaskStrings.of(context);

  final zone = TimeZoneScope.defaultOf(context);

  final date = taskDeadline(task, zone);

  if (date == null) {
    return '—';
  }

  if (relative) {
    final today = calendarToday(zone);

    final difference = date.difference(today).inDays;

    if (difference == 0) {
      return strings.today;
    }

    if (difference == 1) {
      return strings.tomorrow;
    }

    if (difference == -1) {
      return strings.yesterday;
    }
  }

  if (strings.chinese) {
    return '${date.month}月${date.day}日';
  }

  return DateFormat('EEE, MMM d', 'en').format(date);
}

class TaskGroupHeader extends StatelessWidget {
  const TaskGroupHeader({
    super.key,
    required this.status,
    required this.count,
    required this.expanded,
    required this.onPressed,
    required this.compact,
  });

  final String status;

  final int count;

  final bool expanded;

  final bool compact;

  final VoidCallback onPressed;

  @override
  Widget build(BuildContext context) {
    final colors = TaskPalette.of(context);

    final strings = TaskStrings.of(context);

    return InkWell(
      onTap: onPressed,
      borderRadius: BorderRadius.circular(10),
      child: Container(
        constraints: BoxConstraints(
          minHeight: compact ? 44 : 54,
        ),
        padding: const EdgeInsets.symmetric(
          horizontal: 5,
        ),
        decoration: BoxDecoration(
          border: Border(
            bottom: BorderSide(
              color: colors.divider,
            ),
          ),
        ),
        child: Row(
          children: [
            Icon(
              expanded
                  ? Icons.keyboard_arrow_down_rounded
                  : Icons.keyboard_arrow_right_rounded,
              size: 22,
              color: colors.text,
            ),
            const SizedBox(width: 10),
            TaskStatusDot(status: status),
            const SizedBox(width: 12),
            Flexible(
              child: Text(
                strings.statusLabel(status),
                style: TextStyle(
                  fontSize: compact ? 17 : 19,
                  fontWeight: colors.dark
                      ? FontWeight.w600
                      : FontWeight.w500,
                  color: colors.text,
                ),
              ),
            ),
            const SizedBox(width: 9),
            Text(
              '$count',
              style: TextStyle(
                color: colors.text,
                fontSize: compact ? 16 : 18,
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class TaskTableHeader extends StatelessWidget {
  const TaskTableHeader({
    super.key,
  });

  @override
  Widget build(BuildContext context) {
    final strings = TaskStrings.of(context);

    final colors = TaskPalette.of(context);

    return Container(
      constraints: const BoxConstraints(
        minHeight: 48,
      ),
      padding: const EdgeInsets.symmetric(
        horizontal: 12,
      ),
      decoration: BoxDecoration(
        border: Border(
          bottom: BorderSide(
            color: colors.edge,
          ),
        ),
      ),
      child: DefaultTextStyle(
        style: TextStyle(
          fontFamily: 'Inter',
          fontSize: 14,
          color: colors.muted,
          fontWeight: FontWeight.w500,
        ),
        child: Row(
          children: [
            const SizedBox(width: 46),
            Expanded(
              flex: 46,
              child: Text(strings.task),
            ),
            const SizedBox(width: 42),
            Expanded(
              flex: 24,
              child: Text(strings.project),
            ),
            Expanded(
              flex: 13,
              child: Text(strings.effort),
            ),
            Expanded(
              flex: 19,
              child: Text(strings.due),
            ),
          ],
        ),
      ),
    );
  }
}

class TaskRecordRow extends StatelessWidget {
  const TaskRecordRow({
    super.key,
    required this.task,
    required this.project,
    required this.compact,
    required this.selected,
    required this.onPressed,
    required this.onComplete,
  });

  final WorkspaceRecord task;

  final String project;

  final bool compact;

  final bool selected;

  final VoidCallback onPressed;

  final VoidCallback? onComplete;

  @override
  Widget build(BuildContext context) {
    final colors = TaskPalette.of(context);

    final strings = TaskStrings.of(context);

    final effort = strings.duration(
      taskEffortMinutes(task),
    );

    final due = taskDeadlineLabel(context, task);

    final priority = taskPriority(task);

    final title = Text(
      task.title,
      maxLines: compact ? 2 : 1,
      overflow: TextOverflow.ellipsis,
      style: TextStyle(
        color: task.status == 'completed'
            ? colors.muted
            : colors.text,
        fontWeight: FontWeight.w500,
        fontSize: compact ? 15 : 16,
        decoration: task.status == 'completed'
            ? TextDecoration.lineThrough
            : null,
      ),
    );

    final control = TaskCompletionControl(
      task: task,
      onPressed: onComplete,
    );

    final indicator = TaskPriorityBars(
      priority: priority,
    );

    final radius = BorderRadius.circular(12);

    return Semantics(
      selected: selected,
      child: Material(
        color: Colors.transparent,
        child: InkWell(
          onTap: onPressed,
          borderRadius: radius,
          child: Container(
            constraints: BoxConstraints(
              minHeight: compact ? 58 : 50,
            ),
            padding: EdgeInsets.symmetric(
              horizontal: compact ? 2 : 12,
              vertical: compact ? 5 : 2,
            ),
            decoration: selected
                ? BoxDecoration(
                    borderRadius: radius,
                    color: colors.selected,
                    border: Border.all(
                      color: colors.ready.withValues(
                        alpha: colors.dark ? .23 : .10,
                      ),
                    ),
                  )
                : BoxDecoration(
                    border: Border(
                      bottom: BorderSide(
                        color: colors.divider,
                      ),
                    ),
                  ),
            child: compact
                ? Row(
                    children: [
                      control,
                      const SizedBox(width: 4),
                      Expanded(
                        child: Column(
                          crossAxisAlignment:
                              CrossAxisAlignment.start,
                          mainAxisSize: MainAxisSize.min,
                          children: [
                            title,
                            const SizedBox(height: 4),
                            Text(
                              '$project  ·  $effort  ·  $due',
                              maxLines: 2,
                              overflow: TextOverflow.ellipsis,
                              style: TextStyle(
                                color: colors.muted,
                                fontSize: 12,
                              ),
                            ),
                          ],
                        ),
                      ),
                      const SizedBox(width: 5),
                      indicator,
                    ],
                  )
                : Row(
                    children: [
                      SizedBox(
                        width: 46,
                        child: control,
                      ),
                      Expanded(
                        flex: 46,
                        child: title,
                      ),
                      SizedBox(
                        width: 42,
                        child: indicator,
                      ),
                      Expanded(
                        flex: 24,
                        child: Row(
                          children: [
                            Icon(
                              Icons.layers_outlined,
                              color: colors.muted,
                              size: 19,
                            ),
                            const SizedBox(width: 8),
                            Expanded(
                              child: Text(
                                project,
                                maxLines: 1,
                                overflow: TextOverflow.ellipsis,
                              ),
                            ),
                          ],
                        ),
                      ),
                      Expanded(
                        flex: 13,
                        child: Text(
                          effort,
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                      Expanded(
                        flex: 19,
                        child: Text(
                          due,
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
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
