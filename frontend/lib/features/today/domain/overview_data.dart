import 'package:flutter/foundation.dart';
import 'package:timezone/timezone.dart' as tz;

import '../../../core/time/calendar_time.dart';
import '../../workspace/domain/workspace_record.dart';
import 'today_snapshot.dart';

abstract final class OverviewPolicy {
  static const int visiblePriorities = 3;

  static const int visibleProjects = 3;

  static const int visibleSchedule = 3;

  static const int dueSoonDays = 3;

  static const int maximumTaskPages = 20;

  static const Duration refreshInterval = Duration(minutes: 1);

  static const Set<String> openStatuses = {
    'ready',
    'in_progress',
    'on_hold',
  };
}

enum OverviewDeadline {
  overdue,
  today,
  tomorrow,
  later,
  none,
}

@immutable
class OverviewDay {
  const OverviewDay({
    required this.zone,
    required this.now,
    required this.date,
    required this.tomorrow,
    required this.dueSoonUntil,
  });

  final String zone;

  final DateTime now;

  final DateTime date;

  final DateTime tomorrow;

  final DateTime dueSoonUntil;

  factory OverviewDay.from(
    DateTime instant,
    String zone,
  ) {
    final location = projectLocation(zone);

    final local = tz.TZDateTime.from(
      instant.toUtc(),
      location,
    );

    final date = DateTime.utc(
      local.year,
      local.month,
      local.day,
    );

    return OverviewDay(
      zone: zone,
      now: local,
      date: date,
      tomorrow: DateTime.utc(
        date.year,
        date.month,
        date.day + 1,
      ),
      dueSoonUntil: DateTime.utc(
        date.year,
        date.month,
        date.day + OverviewPolicy.dueSoonDays,
      ),
    );
  }

  DateTime local(DateTime instant) {
    return tz.TZDateTime.from(
      instant.toUtc(),
      projectLocation(zone),
    );
  }

  DateTime dateOf(DateTime instant) {
    final value = local(instant);

    return DateTime.utc(
      value.year,
      value.month,
      value.day,
    );
  }

  bool contains(DateTime instant) {
    return dateOf(instant) == date;
  }

  OverviewDeadline classify(DateTime? value) {
    if (value == null) {
      return OverviewDeadline.none;
    }

    if (value.isBefore(date)) {
      return OverviewDeadline.overdue;
    }

    if (value == date) {
      return OverviewDeadline.today;
    }

    if (value == tomorrow) {
      return OverviewDeadline.tomorrow;
    }

    return OverviewDeadline.later;
  }
}

@immutable
class OverviewTask {
  const OverviewTask({
    required this.record,
    required this.dueDate,
    required this.dueInstant,
    required this.priority,
  });

  final WorkspaceRecord record;

  final DateTime? dueDate;

  final DateTime? dueInstant;

  final int priority;

  String get id => record.id;

  String get title => record.title;

  String? get projectId {
    final value = record.value('project_id');

    return value is String ? value : null;
  }

  int? get estimateMinutes {
    final value = record.value('estimate.likely_minutes');

    return value is int && value > 0 ? value : null;
  }

  factory OverviewTask.fromRecord(
    WorkspaceRecord record,
    OverviewDay day,
  ) {
    final rawDate = record.value('deadline.due_date');

    final rawInstant = record.value('deadline.due_at') ??
        record.value('deadline.flexible_until');

    DateTime? date;
    DateTime? instant;

    if (rawInstant is String && rawInstant.trim().isNotEmpty) {
      instant = DateTime.tryParse(rawInstant);

      if (instant != null) {
        date = day.dateOf(instant);
      }
    }

    if (date == null && rawDate is String && rawDate.isNotEmpty) {
      try {
        date = parseCalendarDate(
          calendarInstantDate(rawDate),
        );
      } on FormatException {
        date = null;
      }
    }

    final rawPriority = record.value('priority');

    return OverviewTask(
      record: record,
      dueDate: date,
      dueInstant: instant,
      priority: rawPriority is int ? rawPriority : 3,
    );
  }

  bool overdue(OverviewDay day) {
    if (dueInstant != null) {
      return dueInstant!.isBefore(day.now);
    }

    return dueDate?.isBefore(day.date) ?? false;
  }

  bool dueSoon(OverviewDay day) {
    final date = dueDate;

    if (date == null || overdue(day)) {
      return false;
    }

    return !date.isBefore(day.date) &&
        date.isBefore(day.dueSoonUntil);
  }

  OverviewDeadline deadline(OverviewDay day) {
    if (overdue(day)) {
      return OverviewDeadline.overdue;
    }

    return day.classify(dueDate);
  }
}

@immutable
class OverviewProject {
  const OverviewProject({
    required this.project,
    required this.completed,
    required this.open,
  });

  final TodayProject project;

  final int completed;

  final int open;

  int get total => completed + open;

  double? get progress {
    if (total == 0) {
      return null;
    }

    return (completed / total).clamp(0.0, 1.0).toDouble();
  }

  factory OverviewProject.fromProject(TodayProject project) {
    return OverviewProject(
      project: project,
      completed: project.evidence.requireCount('completed'),
      open: project.evidence.requireCount('open'),
    );
  }
}

@immutable
class OverviewScheduleItem {
  const OverviewScheduleItem({
    required this.taskId,
    required this.title,
    required this.start,
    required this.end,
  });

  final String taskId;

  final String? title;

  final DateTime start;

  final DateTime end;
}

@immutable
class OverviewData {
  const OverviewData({
    required this.day,
    required this.completed,
    required this.total,
    required this.dueSoon,
    this.dueTasks = const [],
    required this.focusMinutes,
    required this.priorities,
    required this.projects,
    required this.schedule,
    required this.tasksComplete,
    required this.scheduleComplete,
    required this.activeTaskTitle,
  });

  final OverviewDay day;

  final int completed;

  final int total;

  final int? dueSoon;

  final List<OverviewTask> dueTasks;

  final int? focusMinutes;

  final List<OverviewTask> priorities;

  final List<OverviewProject> projects;

  final List<OverviewScheduleItem> schedule;

  final bool tasksComplete;

  final bool scheduleComplete;

  final String? activeTaskTitle;

  static OverviewData compose({
    required TodaySnapshot snapshot,
    required OverviewDay day,
    required List<WorkspaceRecord> records,
    required bool tasksComplete,
    required int? focusMinutes,
    List<TodayCommitment>? commitments,
    bool? scheduleComplete,
    String?activeTaskTitle,
  }) {
    final dashboard = snapshot.dashboard;

    final counts = dashboard.taskCounts;

    final completed = counts.requireCount('completed');

    final total = completed +
        counts.requireCount('ready') +
        counts.requireCount('in_progress') +
        counts.requireCount('on_hold');

    final unique = <String, OverviewTask>{};

    for (final record in records) {
      if (record.archived ||
          !OverviewPolicy.openStatuses.contains(record.status)) {
        continue;
      }

      unique[record.id] = OverviewTask.fromRecord(
        record,
        day,
      );
    }

    final tasks = unique.values.toList();

    final suggestedId = dashboard.firstSuggestedProject
        ?.recommendation
        ?.text('task_id');

    tasks.sort((left, right) {
      if (left.id == right.id) {
        return 0;
      }

      if (left.id == suggestedId) {
        return -1;
      }

      if (right.id == suggestedId) {
        return 1;
      }

      final leftOverdue = left.overdue(day);

      final rightOverdue = right.overdue(day);

      if (leftOverdue != rightOverdue) {
        return leftOverdue ? -1 : 1;
      }

      final priority = left.priority.compareTo(
        right.priority,
      );

      if (priority != 0) {
        return priority;
      }

      final leftDate = left.dueDate;

      final rightDate = right.dueDate;

      if (leftDate != null && rightDate != null) {
        final date = leftDate.compareTo(rightDate);

        if (date != 0) {
          return date;
        }
      } else if (leftDate != null) {
        return -1;
      } else if (rightDate != null) {
        return 1;
      }

      return left.id.compareTo(right.id);
    });

    final source = snapshot.commitments.value;

    final items = <OverviewScheduleItem>[];

    final seen = <String>{};

    for (final item in commitments ??
        source?.items ??
        const <TodayCommitment>[]) {
      if (item.evidence.text('status') != 'committed') {
        continue;
      }

      if (!day.contains(item.start)) {
        continue;
      }

      final identity = item.evidence.requireText('id');

      if (!seen.add(identity)) {
        continue;
      }

      items.add(
        OverviewScheduleItem(
          taskId: item.taskId,
          title: item.taskTitle ?? unique[item.taskId]?.title,
          start: day.local(item.start),
          end: day.local(item.end),
        ),
      );
    }

    items.sort(
      (a, b) => a.start.compareTo(b.start),
    );

    final due = tasks
        .where(
          (task) => task.dueSoon(day),
        )
        .toList()
      ..sort(
        (a, b) => a.dueDate!.compareTo(b.dueDate!),
      );

    return OverviewData(
      day: day,
      completed: completed,
      total: total,
      dueSoon: tasksComplete ? due.length : null,
      dueTasks: List.unmodifiable(due),
      focusMinutes: focusMinutes,
      priorities: List.unmodifiable(
        tasks.take(
          OverviewPolicy.visiblePriorities,
        ),
      ),
      projects: List.unmodifiable(
        dashboard.projects
            .take(OverviewPolicy.visibleProjects)
            .map(OverviewProject.fromProject),
      ),
      schedule: List.unmodifiable(
        items.take(
          OverviewPolicy.visibleSchedule,
        ),
      ),
      tasksComplete: tasksComplete,
      scheduleComplete: scheduleComplete ??
          (source != null &&
              !source.sourceLimitReached &&
              source.matchingCount <= source.items.length),
      activeTaskTitle: activeTaskTitle,
    );
  }
}
