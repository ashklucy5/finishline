import 'dart:math' as math;

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:timezone/timezone.dart' as tz;

import '../../../core/time/calendar_time.dart';
import '../../../l10n/generated/app_localizations.dart';
import '../../../l10n/generated/app_localizations_en.dart';

import '../../workspace/application/workspace_changes.dart';
import '../../workspace/application/workspace_repository.dart';
import '../../workspace/domain/workspace_record.dart';

import '../domain/planning_data.dart';
import 'planning_repository.dart';

typedef PlanRequest = ({
  String monday,
  String zone,
});

final planCalendarProvider = FutureProvider.autoDispose
    .family<PlanCalendarData, PlanRequest>(
  (ref, request) async {
    ref.watch(workspaceChangesProvider);

    final planning = ref.watch(
      planningRepositoryProvider,
    );

    final workspace = ref.watch(
      workspaceRepositoryProvider,
    );

    return PlanCalendarRepository(
      planning: planning,
      workspace: workspace,
    ).load(
      request,
      current: () => ref.mounted,
    );
  },
  retry: (_, _) => null,
);

final planTodayProvider =
    Provider.autoDispose.family<DateTime, String>(
  (ref, zone) => calendarToday(zone),
);

DateTime planDate(DateTime date) {
  return DateTime.utc(
    date.year,
    date.month,
    date.day,
  );
}

DateTime planMonday(DateTime date) {
  final day = planDate(date);

  return day.subtract(
    Duration(days: day.weekday - DateTime.monday),
  );
}

String planTwo(int value) {
  return value.toString().padLeft(2, '0');
}

String planClock(int minute) {
  final value = minute.clamp(0, 1440).toInt() % 1440;

  return '${planTwo(value ~/ 60)}:${planTwo(value % 60)}';
}

int planCurrentMinute(String zone) {
  final now = tz.TZDateTime.now(projectLocation(zone));

  return now.hour * 60 + now.minute;
}

String planDateTimeText(
  DateTime date,
  int minute,
) {
  final value = planDate(date).add(
    Duration(minutes: minute),
  );

  return '${calendarDateText(value)} '
      '${planTwo(value.hour)}:${planTwo(value.minute)}';
}

String planDuration(
  int? minutes, {
  AppLocalizations? localizations,
}) {
  final l10n = localizations ?? AppLocalizationsEn();

  if (minutes == null || minutes <= 0) {
    return l10n.overviewUnavailableValue;
  }

  final hours = minutes ~/ 60;
  final remainder = minutes % 60;

  if (hours == 0) {
    return l10n.overviewCompactMinutes(remainder);
  }

  if (remainder == 0) {
    return l10n.overviewCompactHours(hours);
  }

  return l10n.overviewCompactDuration(
    hours,
    remainder,
  );
}

class PlanTask {
  const PlanTask({
    required this.record,
    required this.minutes,
    required this.priority,
  });

  final WorkspaceRecord record;

  final int? minutes;

  final int priority;

  String get id => record.id;

  String get title => record.title;

  factory PlanTask.fromRecord(
    WorkspaceRecord record,
  ) {
    final likely = record.value(
      'estimate.likely_minutes',
    );

    final minimum = record.value(
      'estimate.minimum_minutes',
    );

    final maximum = record.value(
      'estimate.maximum_minutes',
    );

    final priority = record.value('priority');

    int? minutes;

    if (likely is int && likely > 0) {
      minutes = likely;
    } else if (minimum is int &&
        maximum is int &&
        minimum == maximum &&
        minimum > 0) {
      minutes = minimum;
    }

    return PlanTask(
      record: record,
      minutes: minutes,
      priority: priority is int ? priority : 0,
    );
  }
}

class PlanEntry {
  const PlanEntry({
    required this.id,
    required this.title,
    required this.start,
    required this.end,
    required this.kind,
    required this.commitment,
    required this.overlap,
    required this.raw,
    this.taskId,
  });

  final String id;
  final String title;
  final int start;
  final int end;
  final String kind;
  final bool commitment;
  final bool overlap;
  final String? taskId;
  final PlanningMap raw;

  int get duration => end - start;

  bool get isBreak => kind == 'break';

  bool get editable {
    return !commitment && raw['source'] == 'manual';
  }

  String get timeLabel {
    return '${planClock(start)} – ${planClock(end)}';
  }

  static int _wallMinute(
    String value,
    DateTime day,
  ) {
    final match = RegExp(
      r'^(\d{4}-\d{2}-\d{2})[T ]'
      r'(\d{2}):(\d{2})',
    ).firstMatch(value);

    if (match == null) {
      throw const FormatException(
        'invalid_appointment_time',
      );
    }

    final date = parseCalendarDate(match.group(1)!);

    final hour = int.parse(match.group(2)!);
    final minute = int.parse(match.group(3)!);

    if (hour > 23 || minute > 59) {
      throw const FormatException(
        'invalid_appointment_time',
      );
    }

    final difference = date.difference(
      planDate(day),
    ).inDays;

    return difference * 1440 + hour * 60 + minute;
  }

  factory PlanEntry.fromMap(
    PlanningMap data,
    DateTime day,
  ) {
    final rawStart = data.text('start_edit');
    final rawEnd = data.text('end_edit');

    final from = _wallMinute(rawStart, day);
    final until = _wallMinute(rawEnd, day);

    final start = from.clamp(0, 1439).toInt();

    var end = until.clamp(0, 1440).toInt();

    if (end <= start) {
      final startInstant = DateTime.tryParse(rawStart);
      final endInstant = DateTime.tryParse(rawEnd);

      if (startInstant == null ||
          endInstant == null ||
          !endInstant.isAfter(startInstant)) {
        throw const FormatException(
          'invalid_appointment_end',
        );
      }

      final elapsed = endInstant
          .difference(startInstant)
          .inMinutes;

      end = math.min(
        1440,
        start + math.max(1, elapsed),
      );
    }

    return PlanEntry(
      id: data.text('id'),
      title: data.text('title'),
      start: start,
      end: end,
      kind: data.text('kind'),
      commitment: data.flag('commitment'),
      overlap: data['overlap'] == true,
      taskId: data.optionalText('task_id'),
      raw: Map.unmodifiable(data),
    );
  }
}

class PlanDay {
  const PlanDay({
    required this.date,
    required this.entries,
    required this.workingMinutes,
    required this.availableMinutes,
    required this.unreservedMinutes,
  });

  final DateTime date;
  final List<PlanEntry> entries;
  final int workingMinutes;
  final int availableMinutes;
  final int unreservedMinutes;

  factory PlanDay.fromMap(
    PlanningMap data,
  ) {
    final date = parseCalendarDate(
      data.text('date'),
    );

    final entries = data
        .rows('entries')
        .map(
          (entry) => PlanEntry.fromMap(entry, date),
        )
        .toList();

    entries.sort((a, b) {
      final startOrder = a.start.compareTo(b.start);

      if (startOrder != 0) {
        return startOrder;
      }

      final endOrder = b.end.compareTo(a.end);

      if (endOrder != 0) {
        return endOrder;
      }

      return a.id.compareTo(b.id);
    });

    return PlanDay(
      date: date,
      entries: List.unmodifiable(entries),
      workingMinutes:
          data.number('working_ms') ~/ 60000,
      availableMinutes:
          data.number('available_ms') ~/ 60000,
      unreservedMinutes:
          data.number('unreserved_ms') ~/ 60000,
    );
  }
}

class PlanCalendarData {
  const PlanCalendarData({
    required this.days,
    required this.tasks,
    required this.zone,
    required this.configured,
    this.taskListIncomplete = false,
    this.taskListUnavailable = false,
  });

  final List<PlanDay> days;
  final List<PlanTask> tasks;
  final String zone;
  final bool configured;
  final bool taskListIncomplete;
  final bool taskListUnavailable;

  PlanDay dayFor(DateTime date) {
    final key = calendarDateText(date);

    for (final day in days) {
      if (calendarDateText(day.date) == key) {
        return day;
      }
    }

    throw StateError('calendar_day_unavailable');
  }

  String summary({
    AppLocalizations? localizations,
  }) {
    final l10n = localizations ?? AppLocalizationsEn();

    final counts = <int, int>{};

    var unknown = 0;

    for (final task in tasks) {
      final minutes = task.minutes;

      if (minutes == null) {
        unknown++;
      } else {
        counts[minutes] = (counts[minutes] ?? 0) + 1;
      }
    }

    final parts = <String>[
      for (final entry in counts.entries)
        l10n.planDurationGroup(
          entry.value,
          planDuration(
            entry.key,
            localizations: l10n,
          ),
        ),
      if (unknown > 0)
        l10n.planWithoutEstimate(unknown),
    ];

    return parts.join('  ·  ');
  }
}

class PlanPlacement {
  const PlanPlacement({
    required this.entry,
    required this.column,
    required this.columns,
  });

  final PlanEntry entry;
  final int column;
  final int columns;
}

List<PlanPlacement> planPlacements(
  List<PlanEntry> entries, {
  int minimumMinutes = 1,
}) {
  if (entries.isEmpty) {
    return const [];
  }

  final ordered = [...entries];

  ordered.sort((a, b) {
    final comparison = a.start.compareTo(b.start);

    if (comparison != 0) {
      return comparison;
    }

    return a.id.compareTo(b.id);
  });

  final result = <PlanPlacement>[];

  final group = <({
    PlanEntry entry,
    int column,
  })>[];

  final ends = <int>[];

  var groupEnd = -1;

  void finishGroup() {
    for (final item in group) {
      result.add(
        PlanPlacement(
          entry: item.entry,
          column: item.column,
          columns: ends.length,
        ),
      );
    }

    group.clear();
    ends.clear();

    groupEnd = -1;
  }

  for (final entry in ordered) {
    if (group.isNotEmpty &&
        entry.start >= groupEnd) {
      finishGroup();
    }

    final visibleEnd = math.max(
      entry.end,
      entry.start + minimumMinutes,
    );

    var column = ends.indexWhere(
      (end) => end <= entry.start,
    );

    if (column == -1) {
      column = ends.length;
      ends.add(visibleEnd);
    } else {
      ends[column] = visibleEnd;
    }

    group.add((
      entry: entry,
      column: column,
    ));

    groupEnd = math.max(groupEnd, visibleEnd);
  }

  finishGroup();

  return List.unmodifiable(result);
}

class PlanCalendarRepository {
  const PlanCalendarRepository({
    required this.planning,
    required this.workspace,
  });

  final PlanningRepository planning;
  final WorkspaceRepository workspace;

  Future<PlanCalendarData> load(
    PlanRequest request, {
    required bool Function() current,
  }) async {
    final calendar = await planning.request(
      'planning.calendar',
      {
        'date': request.monday,
        'timezone': request.zone,
        'days': 7,
      },
    );

    if (calendar.text('timezone') != request.zone) {
      throw const FormatException(
        'calendar_timezone_changed',
      );
    }

    final days = calendar
        .rows('days')
        .map(PlanDay.fromMap)
        .toList();

    if (days.length != 7) {
      throw const FormatException(
        'calendar_incomplete_week',
      );
    }

    final monday = parseCalendarDate(
      request.monday,
    );

    for (var i = 0; i < days.length; i++) {
      final expected = monday.add(
        Duration(days: i),
      );

      if (days[i].date != expected) {
        throw const FormatException(
          'calendar_unexpected_day',
        );
      }
    }

    final scheduled = <String>{};

    for (final day in days) {
      for (final entry in day.entries) {
        final taskId = entry.taskId;

        if (entry.commitment && taskId != null) {
          scheduled.add(taskId);
        }
      }
    }

    final tasks = <String, PlanTask>{};

    var incomplete = false;
    var unavailable = false;

    if (workspace.supports('task.list')) {
      try {
        const maximumPages = 100;

        for (var page = 0; page < maximumPages; page++) {
          if (!current()) {
            throw StateError(
              'calendar_request_cancelled',
            );
          }

          final result = await workspace.list(
            const WorkspaceLocation(
              WorkspaceKind.task,
            ),
            page: page,
          );

          for (final record in result.records) {
            if (record.archived ||
                scheduled.contains(record.id)) {
              continue;
            }

            if (record.status != 'ready' &&
                record.status != 'in_progress') {
              continue;
            }

            tasks[record.id] = PlanTask.fromRecord(record);
          }

          if (!result.hasMore) {
            break;
          }

          if (page == maximumPages - 1) {
            incomplete = true;
          }
        }
      } catch (_) {
        if (!current()) {
          rethrow;
        }

        unavailable = tasks.isEmpty;
        incomplete = tasks.isNotEmpty;
      }
    } else {
      unavailable = true;
    }

    return PlanCalendarData(
      days: List.unmodifiable(days),
      tasks: List.unmodifiable(tasks.values),
      zone: request.zone,
      configured: calendar.flag('configured'),
      taskListIncomplete: incomplete,
      taskListUnavailable: unavailable,
    );
  }
}
