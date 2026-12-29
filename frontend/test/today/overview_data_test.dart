import 'package:finishline/features/today/domain/overview_data.dart';
import 'package:finishline/features/today/domain/today_snapshot.dart';
import 'package:finishline/features/workspace/domain/workspace_record.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/today_fixtures.dart';

void main() {
  group('Phase 14 Overview calculations', () {
    final day = OverviewDay.from(
      DateTime.utc(2026, 12, 28, 4),
      'Asia/Shanghai',
    );

    test('calendar day follows the configured time zone', () {
      final value = OverviewDay.from(
        DateTime.utc(2026, 12, 27, 17),
        'Asia/Shanghai',
      );

      expect(
        value.date,
        DateTime.utc(2026, 12, 28),
      );

      expect(
        value.tomorrow,
        DateTime.utc(2026, 12, 29),
      );
    });

    test('date-only deadlines retain their calendar date', () {
      final task = OverviewTask.fromRecord(
        _task(
          id: 'a',
          date: '2026-12-28',
        ),
        day,
      );

      expect(
        task.deadline(day),
        OverviewDeadline.today,
      );
    });

    test('tomorrow is classified correctly', () {
      final task = OverviewTask.fromRecord(
        _task(
          id: 'a',
          date: '2026-12-29',
        ),
        day,
      );

      expect(
        task.deadline(day),
        OverviewDeadline.tomorrow,
      );
    });

    test('past deadlines are overdue', () {
      final task = OverviewTask.fromRecord(
        _task(
          id: 'a',
          date: '2026-12-27',
        ),
        day,
      );

      expect(task.overdue(day), isTrue);

      expect(task.dueSoon(day), isFalse);
    });

    test('an elapsed timed deadline today is overdue', () {
      final task = OverviewTask.fromRecord(
        _task(
          id: 'a',
          instant: '2026-12-28T01:00:00Z',
        ),
        day,
      );

      expect(task.overdue(day), isTrue);
    });

    test('due soon includes three calendar dates', () {
      for (final date in [
        '2026-12-28',
        '2026-12-29',
        '2026-12-30',
      ]) {
        final task = OverviewTask.fromRecord(
          _task(id: date, date: date),
          day,
        );

        expect(
          task.dueSoon(day),
          isTrue,
          reason: date,
        );
      }

      final outside = OverviewTask.fromRecord(
        _task(
          id: 'outside',
          date: '2026-12-31',
        ),
        day,
      );

      expect(outside.dueSoon(day), isFalse);
    });

    test('missing deadline is not counted as due soon', () {
      final task = OverviewTask.fromRecord(
        _task(id: 'a'),
        day,
      );

      expect(
        task.deadline(day),
        OverviewDeadline.none,
      );

      expect(task.dueSoon(day), isFalse);
    });

    test('project progress uses non-cancelled work', () {
      final dashboard = TodayDashboard(
        TodayEvidence.from(todayDashboardFixture()),
      );

      final project = OverviewProject.fromProject(
        dashboard.projects.first,
      );

      expect(project.completed, 1);

      expect(project.open, 4);

      expect(project.total, 5);

      expect(project.progress, closeTo(.2, .0001));
    });

    test('incomplete task data does not invent a due count', () async {
      final snapshot = await fakeTodayRepository().load();

      final result = OverviewData.compose(
        snapshot: snapshot,
        day: day,
        records: const [],
        tasksComplete: false,
        focusMinutes: null,
      );

      expect(result.dueSoon, isNull);
      expect(result.focusMinutes, isNull);
    });

    test('native recommendation remains first', () async {
      final snapshot = await fakeTodayRepository().load();

      final result = OverviewData.compose(
        snapshot: snapshot,
        day: day,
        records: [
          _task(
            id: 'other',
            date: '2026-12-27',
            priority: 1,
          ),
          _task(
            id: todayTaskId,
            date: '2026-12-30',
            priority: 5,
          ),
        ],
        tasksComplete: true,
        focusMinutes: 135,
      );

      expect(result.priorities.first.id, todayTaskId);

      expect(result.focusMinutes, 135);
    });

    test('completed and cancelled tasks are excluded', () async {
      final snapshot = await fakeTodayRepository().load();

      final result = OverviewData.compose(
        snapshot: snapshot,
        day: day,
        records: [
          _task(
            id: 'completed',
            status: 'completed',
            date: '2026-12-28',
          ),
          _task(
            id: 'cancelled',
            status: 'cancelled',
            date: '2026-12-28',
          ),
          _task(
            id: 'ready',
            date: '2026-12-28',
          ),
        ],
        tasksComplete: true,
        focusMinutes: 0,
      );

      expect(result.priorities.length, 1);

      expect(result.priorities.single.id, 'ready');

      expect(result.dueSoon, 1);
    });

    test('duplicate task records are counted once', () async {
      final snapshot = await fakeTodayRepository().load();

      final task = _task(
        id: 'same',
        date: '2026-12-28',
      );

      final result = OverviewData.compose(
        snapshot: snapshot,
        day: day,
        records: [task, task],
        tasksComplete: true,
        focusMinutes: 0,
      );

      expect(result.priorities.length, 1);

      expect(result.dueSoon, 1);
    });

    test('priorities show a maximum of three rows', () async {
      final snapshot = await fakeTodayRepository().load();

      final result = OverviewData.compose(
        snapshot: snapshot,
        day: day,
        records: List.generate(
          12,
          (index) => _task(id: 'task-$index'),
        ),
        tasksComplete: true,
        focusMinutes: 0,
      );

      expect(
        result.priorities.length,
        OverviewPolicy.visiblePriorities,
      );
    });

    test('empty workspace remains empty', () async {
      final snapshot = await fakeTodayRepository(
        empty: true,
      ).load();

      final result = OverviewData.compose(
        snapshot: snapshot,
        day: day,
        records: const [],
        tasksComplete: true,
        focusMinutes: 0,
      );

      expect(result.completed, 0);

      expect(result.total, 0);

      expect(result.dueSoon, 0);

      expect(result.focusMinutes, 0);

      expect(result.priorities, isEmpty);

      expect(result.projects, isEmpty);

      expect(result.schedule, isEmpty);
    });
  });
}

WorkspaceRecord _task({
  required String id,
  String? date,
  String? instant,
  String status = 'ready',
  int priority = 3,
}) {
  return WorkspaceRecord.fromJson(
    WorkspaceKind.task,
    {
      'id': id,
      'title': 'Task $id',
      'revision': 1,
      'status': status,
      'priority': priority,
      if (date != null || instant != null)
        'deadline': {
          'kind': 'hard',
          'due_date': ?date,
          'due_at': ?instant,
        },
    },
  );
}
