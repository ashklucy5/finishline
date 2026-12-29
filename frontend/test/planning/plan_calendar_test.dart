import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/features/planning/application/plan_calendar_data.dart';
import 'package:finishline/features/planning/presentation/planning_screen.dart';
import 'package:finishline/features/workspace/domain/workspace_record.dart';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

PlanEntry sampleEntry(
  String id,
  String title,
  int start,
  int end, {
  String kind = 'task_commitment',
}) {
  return PlanEntry(
    id: id,
    title: title,
    start: start,
    end: end,
    kind: kind,
    commitment: kind == 'task_commitment',
    overlap: false,
    raw: {
      'id': id,
      'title': title,
      'revision': 1,
      'task_revision': 1,
      'source': 'manual',
      'kind': kind,
      'description': '',
      'start_edit': '2026-12-28T09:00:00+09:00',
      'end_edit': '2026-12-28T10:00:00+09:00',
    },
  );
}

PlanCalendarData samplePlan(DateTime monday, {String zone = 'Asia/Tokyo'}) {
  final events = <int, List<PlanEntry>>{
    0: [
      sampleEntry('kickoff', 'Project kickoff', 540, 630),

      sampleEntry('spec', 'Spec review', 660, 720, kind: 'protected_time'),

      sampleEntry('lunch', 'Lunch', 720, 780, kind: 'break'),

      sampleEntry('prototype', 'Build prototype', 840, 930),

      sampleEntry(
        'next',
        'Plan next steps',
        960,
        1020,
        kind: 'external_commitment',
      ),
    ],

    1: [
      sampleEntry('sync', 'Team sync', 540, 600, kind: 'external_commitment'),

      sampleEntry('core', 'Implement core', 810, 900, kind: 'protected_time'),
    ],

    2: [
      sampleEntry(
        'testing',
        'User testing',
        600,
        690,
        kind: 'external_commitment',
      ),

      sampleEntry('feedback', 'Fix feedback', 840, 900),
    ],

    3: [
      sampleEntry('polish', 'Polish & refine', 540, 630),

      sampleEntry('docs', 'Docs update', 780, 840),

      sampleEntry(
        'prep',
        'Release prep',
        930,
        1020,
        kind: 'external_commitment',
      ),
    ],

    4: [
      sampleEntry(
        'review',
        'Release review',
        600,
        660,
        kind: 'external_commitment',
      ),

      sampleEntry('wrap', 'Wrap up', 840, 900),
    ],
  };

  const tasks = [
    ('notes', 'Draft release notes', 30, 2),
    ('roadmap', 'Update roadmap', 45, 2),
    ('android', 'Test on Android', 60, 4),
    ('onboarding', 'Refine onboarding', 30, 2),
    ('assets', 'Clean up assets', 30, 2),
    ('status', 'Send status update', 15, 4),
  ];

  return PlanCalendarData(
    zone: zone,
    configured: true,
    days: [
      for (var index = 0; index < 7; index++)
        PlanDay(
          date: monday.add(Duration(days: index)),
          entries: events[index] ?? const [],
          workingMinutes: 480,
          availableMinutes: 360,
          unreservedMinutes: 180,
        ),
    ],
    tasks: [
      for (final task in tasks)
        PlanTask.fromRecord(
          WorkspaceRecord.fromJson(WorkspaceKind.task, {
            'id': task.$1,
            'title': task.$2,
            'revision': 1,
            'priority': task.$4,
            'status': 'ready',
            'estimate': {'likely_minutes': task.$3},
          }),
        ),
    ],
  );
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  group('Calendar dates', () {
    test('Monday remains Monday', () {
      expect(
        planMonday(DateTime.utc(2026, 12, 28)),
        DateTime.utc(2026, 12, 28),
      );
    });

    test('Sunday belongs to the same week', () {
      expect(planMonday(DateTime.utc(2027, 1, 3)), DateTime.utc(2026, 12, 28));
    });

    test('Week crosses New Year correctly', () {
      expect(planMonday(DateTime.utc(2027, 1, 1)), DateTime.utc(2026, 12, 28));
    });

    test('Clock labels are correct', () {
      expect(planClock(0), '00:00');
      expect(planClock(480), '08:00');
      expect(planClock(540), '09:00');
      expect(planClock(630), '10:30');
      expect(planClock(720), '12:00');
      expect(planClock(1439), '23:59');
      expect(planClock(1440), '00:00');
    });

    test('Task durations are readable', () {
      expect(planDuration(15), '15m');
      expect(planDuration(60), '1h');
      expect(planDuration(90), '1h 30m');
      expect(planDuration(null), '—');
    });
  });

  group('Appointments', () {
    test('Overlapping appointments share space', () {
      final result = planPlacements([
        sampleEntry('a', 'Task A', 540, 660),
        sampleEntry('b', 'Task B', 570, 630),
      ]);

      expect(result, hasLength(2));

      expect(result.first.columns, 2);

      expect(result.last.columns, 2);

      expect(result.first.column, isNot(result.last.column));
    });

    test('Consecutive appointments use full width', () {
      final result = planPlacements([
        sampleEntry('a', 'Task A', 540, 600),
        sampleEntry('b', 'Task B', 600, 660),
      ]);

      expect(result.every((item) => item.columns == 1), isTrue);
    });

    test('Three simultaneous appointments fit', () {
      final result = planPlacements([
        sampleEntry('a', 'Task A', 540, 660),
        sampleEntry('b', 'Task B', 540, 660),
        sampleEntry('c', 'Task C', 540, 660),
      ]);

      expect(result.map((item) => item.column).toSet(), {0, 1, 2});

      expect(result.every((item) => item.columns == 3), isTrue);
    });

    test('Overnight appointment ends at midnight', () {
      final result = PlanEntry.fromMap({
        'id': 'overnight',
        'title': 'Overnight work',
        'kind': 'protected_time',
        'commitment': false,
        'start_edit': '2026-12-28T23:00:00+09:00',
        'end_edit': '2026-12-29T02:00:00+09:00',
      }, DateTime.utc(2026, 12, 28));

      expect(result.start, 1380);

      expect(result.end, 1440);
    });

    test('Overnight appointment continues next day', () {
      final result = PlanEntry.fromMap({
        'id': 'overnight',
        'title': 'Overnight work',
        'kind': 'protected_time',
        'commitment': false,
        'start_edit': '2026-12-28T23:00:00+09:00',
        'end_edit': '2026-12-29T02:00:00+09:00',
      }, DateTime.utc(2026, 12, 29));

      expect(result.start, 0);

      expect(result.end, 120);
    });

    test('Empty calendar has no appointments', () {
      expect(planPlacements(const []), isEmpty);
    });
  });

  for (final brightness in Brightness.values) {
    for (final size in const [
      Size(320, 568),
      Size(360, 800),
      Size(390, 844),
      Size(412, 915),
      Size(768, 1024),
      Size(1024, 768),
      Size(1440, 900),
      Size(1920, 1080),
    ]) {
      testWidgets('Plan ${brightness.name} '
          '${size.width.toInt()}x${size.height.toInt()}', (tester) async {
        tester.view.devicePixelRatio = 1;

        tester.view.physicalSize = size;

        addTearDown(tester.view.resetPhysicalSize);

        addTearDown(tester.view.resetDevicePixelRatio);

        final monday = DateTime.utc(2026, 12, 28);

        await tester.pumpWidget(
          ProviderScope(
            overrides: [
              planTodayProvider.overrideWith((ref, zone) => monday),

              planCalendarProvider.overrideWith((ref, request) async {
                return samplePlan(
                  DateTime.parse('${request.monday}T00:00:00Z'),
                  zone: request.zone,
                );
              }),
            ],
            child: MaterialApp(
              theme: AppTheme.build(ThemeFamily.champagneGold, brightness),
              home: const Scaffold(body: PlanningScreen(embedded: true)),
            ),
          ),
        );

        await tester.pumpAndSettle();

        expect(
          find.byKey(const ValueKey('plan-calendar-workspace')),
          findsOneWidget,
        );

        expect(find.text('Project kickoff'), findsOneWidget);

        expect(tester.takeException(), isNull);

        if (size.width < 900) {
          final bar = find.byKey(const ValueKey('plan-unscheduled-bar'));

          expect(bar, findsOneWidget);

          await tester.tap(bar);

          await tester.pumpAndSettle();

          expect(find.text('Draft release notes'), findsOneWidget);

          expect(tester.takeException(), isNull);

          await tester.binding.handlePopRoute();

          await tester.pumpAndSettle();

          await tester.tap(find.byKey(const ValueKey('plan-day-2026-12-29')));

          await tester.pumpAndSettle();

          expect(find.text('Team sync'), findsOneWidget);

          expect(find.text('Project kickoff'), findsNothing);
        } else {
          expect(find.text('Unscheduled'), findsOneWidget);

          expect(find.text('Draft release notes'), findsOneWidget);

          await tester.tap(find.text('Day'));

          await tester.pumpAndSettle();

          expect(find.text('Team sync'), findsNothing);

          await tester.tap(find.text('Week'));

          await tester.pumpAndSettle();

          expect(find.text('Team sync'), findsOneWidget);
        }

        expect(tester.takeException(), isNull);

        await tester.pumpWidget(const SizedBox.shrink());
      });
    }
  }
}
