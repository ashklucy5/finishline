import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/features/planning/application/planning_repository.dart';
import 'package:finishline/features/planning/domain/planning_data.dart';
import 'package:finishline/features/planning/presentation/planning_components.dart';
import 'package:finishline/features/planning/presentation/planning_dialog.dart';
import 'package:finishline/features/planning/presentation/planning_screen.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

class _PlanningFixture implements PlanningRepository {
  final List<String> requests = [];

  @override
  Future<PlanningMap> request(String action, PlanningMap parameters) async {
    requests.add(action);

    switch (action) {
      case 'project.get':
        return {
          'id': 'project',
          'title': 'Product launch',
          'timezone': 'Asia/Tokyo',
        };

      case 'planning.calendar':
        final date = parameters['date'] as String;

        final selectedDate = date.isEmpty ? '2026-12-22' : date;

        final days = parameters['days'] as int;

        return {
          'date': selectedDate,
          'timezone': parameters['timezone'],
          'today': '2026-12-22',
          'configured': true,
          'days': [
            for (var index = 0; index < days; index++)
              {
                'date': DateTime.parse(
                  selectedDate,
                ).add(Duration(days: index)).toIso8601String().substring(0, 10),
                'working_ms': 28800000,
                'available_ms': 21600000,
                'unreserved_ms': 18000000,
                'future_unreserved_ms': 18000000,
                'entries': <PlanningMap>[],
              },
          ],
          'rules': <PlanningMap>[],
        };

      case 'planning.history':
        return {
          'versions': <PlanningMap>[],
          'proposals': <PlanningMap>[],
          'next_before': 0,
          'history_incomplete': false,
        };

      case 'planning.version.create':
        return {
          'project_id': 'project',
          'version': 1,
          'date': parameters['date'],
          'timezone': parameters['timezone'],
          'snapshot': {
            'graph_revision': 1,
            'algorithm_version': 'slots-v1',
            'horizon': {
              'start_label': 'Dec 22, 09:00 +09:00',
              'end_label': 'Dec 23, 00:00 +09:00',
            },
            'decisions': <PlanningMap>[],
            'feasibility': {
              'working_ms': 28800000,
              'available_ms': 21600000,
              'work_ms': 0,
              'preparation_ms': 0,
              'recovery_ms': 0,
              'remaining_ms': 21600000,
              'scheduled': 0,
              'zero_duration': 0,
              'excluded': 0,
              'unscheduled': 0,
              'findings': <PlanningMap>[],
            },
          },
        };

      default:
        throw StateError('Unexpected native action: $action');
    }
  }
}

void main() {
  group('Planning domain', () {
    test('durations use elapsed milliseconds', () {
      expect(planningDuration(3600000), '1 h');
      expect(planningDuration(5400000), '1 h 30 min');
      expect(planningDuration(900000), '15 min');
      expect(planningDuration(-1800000), '−30 min');
      expect(planningDuration(0), '0 min');
    });

    test('preferences preserve explicit settings', () {
      final preferences = PlanningPreferences.fromFields({
        'start': '2026-12-22 10:00',
        'max_focus_minutes': '90',
        'buffer_before_minutes': '10',
        'break_after_minutes': '15',
      });

      expect(preferences.toJson(), {
        'start': '2026-12-22 10:00',
        'max_focus_minutes': 90,
        'buffer_before_minutes': 10,
        'break_after_minutes': 15,
      });
    });

    test('invalid focus preferences are rejected', () {
      expect(
        () => PlanningPreferences.fromFields({
          'max_focus_minutes': '-10',
          'buffer_before_minutes': '0',
          'break_after_minutes': '0',
        }),
        throwsFormatException,
      );
    });

    test('missing native values are not invented', () {
      final empty = <String, Object?>{};

      expect(() => empty.number('working_ms'), throwsFormatException);
    });
  });

  for (final family in ThemeFamily.values) {
    for (final brightness in Brightness.values) {
      for (final size in const [Size(390, 844), Size(1440, 900)]) {
        testWidgets('planning adapts to ${family.name} ${brightness.name} '
            '${size.width}', (tester) async {
          tester.view.devicePixelRatio = 1;
          tester.view.physicalSize = size;

          addTearDown(tester.view.resetPhysicalSize);
          addTearDown(tester.view.resetDevicePixelRatio);

          final fixture = _PlanningFixture();

          await tester.pumpWidget(
            ProviderScope(
              overrides: [
                planningRepositoryProvider.overrideWithValue(fixture),
              ],
              child: MaterialApp(
                theme: AppTheme.build(family, brightness),
                home: const PlanningScreen(initialProjectId: 'project'),
              ),
            ),
          );

          await tester.pumpAndSettle();

          expect(find.text('Planning'), findsOneWidget);
          expect(find.text('Asia/Tokyo'), findsOneWidget);
          expect(tester.takeException(), isNull);

          await tester.tap(find.text('7 days'));
          await tester.pumpAndSettle();

          expect(fixture.requests, contains('planning.calendar'));
          expect(tester.takeException(), isNull);

          expect(
            fixture.requests.where((action) => action == 'commitment.create'),
            isEmpty,
          );
        });
      }
    }
  }

  testWidgets('schedule generation is explicit and does not commit work', (
    tester,
  ) async {
    tester.view.devicePixelRatio = 1;
    tester.view.physicalSize = const Size(1440, 900);

    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);

    final fixture = _PlanningFixture();

    await tester.pumpWidget(
      ProviderScope(
        overrides: [planningRepositoryProvider.overrideWithValue(fixture)],
        child: MaterialApp(
          theme: AppTheme.dark(ThemeFamily.champagneGold),
          home: const PlanningScreen(initialProjectId: 'project'),
        ),
      ),
    );

    await tester.pumpAndSettle();

    await tester.tap(find.text('Schedule'));
    await tester.pumpAndSettle();

    expect(fixture.requests, isNot(contains('planning.version.create')));

    await tester.tap(find.text('Generate schedule'));
    await tester.pumpAndSettle();

    await tester.tap(find.text('Cancel'));
    await tester.pumpAndSettle();

    expect(fixture.requests, isNot(contains('planning.version.create')));

    await tester.tap(find.text('Generate schedule'));
    await tester.pumpAndSettle();

    await tester.tap(find.text('Generate and save preview'));
    await tester.pumpAndSettle();

    expect(fixture.requests, contains('planning.version.create'));

    expect(fixture.requests, isNot(contains('commitment.create')));

    expect(fixture.requests, isNot(contains('planning.proposal.approve')));

    expect(tester.takeException(), isNull);
  });

  testWidgets('confirmation dialog can be dismissed without submission', (
    tester,
  ) async {
    Map<String, String>? output;

    await tester.pumpWidget(
      MaterialApp(
        theme: AppTheme.dark(ThemeFamily.sunriseCoral),
        home: Scaffold(
          body: Builder(
            builder: (context) {
              return TextButton(
                onPressed: () async {
                  output = await showPlanningDialog(
                    context,
                    title: 'Confirm',
                    message: 'Existing commitments remain unchanged.',
                    fields: const [],
                    confirmLabel: 'Approve',
                  );
                },
                child: const Text('Open review'),
              );
            },
          ),
        ),
      ),
    );

    await tester.tap(find.text('Open review'));
    await tester.pumpAndSettle();

    await tester.tap(find.text('Cancel'));
    await tester.pumpAndSettle();

    expect(output, isNull);
  });

  testWidgets('comparison preserves before and after allocation', (
    tester,
  ) async {
    final totals = <String, Object?>{'work_ms': 3600000, 'unscheduled': 0};

    await tester.pumpWidget(
      MaterialApp(
        theme: AppTheme.dark(ThemeFamily.champagneGold),
        home: Scaffold(
          body: SingleChildScrollView(
            child: PlanningComparisonView(
              comparison: {
                'baseline': 1,
                'target': 2,
                'before': totals,
                'after': totals,
                'delta': {'work_ms': 0},
                'changes': <PlanningMap>[
                  {
                    'task_id': 'task',
                    'start_delta_ms': 3600000,
                    'before': {
                      'title': 'Prepare deliverable',
                      'state': 'scheduled',
                      'reason': 'scheduled',
                      'block': {'start_label': '09:00', 'end_label': '10:00'},
                    },
                    'after': {
                      'title': 'Prepare deliverable',
                      'state': 'scheduled',
                      'reason': 'scheduled',
                      'block': {'start_label': '10:00', 'end_label': '11:00'},
                    },
                  },
                ],
              },
            ),
          ),
        ),
      ),
    );

    await tester.pumpAndSettle();

    expect(find.text('Before'), findsWidgets);
    expect(find.text('After'), findsWidgets);
    expect(find.text('09:00 – 10:00'), findsOneWidget);
    expect(find.text('10:00 – 11:00'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });
}
