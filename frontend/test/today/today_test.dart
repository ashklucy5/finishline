import 'package:finishline/app/finishline_app.dart';
import 'package:finishline/core/configuration/appearance_store.dart';
import 'package:finishline/core/native/native_protocol.dart';
import 'package:finishline/design_system/theme/appearance.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/features/runtime/runtime_controller.dart';
import 'package:finishline/features/today/application/today_repository.dart';
import 'package:finishline/features/today/domain/today_snapshot.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/today_fixtures.dart';
import '../support/workspace_fakes.dart';

void main() {
  group('Today native evidence', () {
    test('loads supported read-only operations', () async {
      final actions = <String>[];

      final repository = fakeTodayRepository(
        onRequest: (action, params) {
          actions.add(action);

          if (action == 'dashboard.get') {
            expect(params['horizon_days'], TodayPolicy.horizonDays);
            expect(params['lookback_days'], TodayPolicy.lookbackDays);
          }

          if (action == 'goal_metric.list') {
            expect(params['parent_id'], todayGoalId);
            expect(params.containsKey('include_archived'), isFalse);
          }
        },
      );

      final result = await repository.load();

      expect(result.dashboard.totalProjects, 1);
      expect(result.dashboard.inbox, 2);

      expect(
        result.dashboard.firstSuggestedProject?.recommendation?.text('task_id'),
        todayTaskId,
      );

      expect(result.commitments.value?.elapsed, 1);
      expect(result.commitments.value?.missed, 0);

      expect(
        result.goals.value?.single.metrics.value?.single.number(
          'progress_percentage',
        ),
        50,
      );

      expect(
        actions,
        everyElement(
          isIn({
            'dashboard.get',
            'commitment.list',
            'goal.list',
            'goal_metric.list',
            'task.get',
          }),
        ),
      );
    });

    test('preserves unknown capacity', () async {
      final repository = fakeTodayRepository(configured: false);

      final result = await repository.load();

      expect(result.dashboard.capacity.flag('configured'), isFalse);

      expect(result.dashboard.capacity.count('unreserved_minutes'), isNull);
    });

    test('preserves verified zero capacity', () {
      final fixture = todayDashboardFixture();

      fixture['shared_capacity'] = {
        'configured': true,
        'calendar_free_minutes': 0,
        'unreserved_minutes': 0,
      };

      final dashboard = TodayDashboard(TodayEvidence.from(fixture));

      expect(dashboard.capacity.count('unreserved_minutes'), 0);
      expect(dashboard.capacity.flag('configured'), isTrue);
    });

    test('unknown effort does not become a zero estimate', () async {
      final result = await fakeTodayRepository().load();

      final project = result.dashboard.projects.single;

      expect(project.workloadComplete, isFalse);

      expect(project.evidence.count('remaining_critical_path_minutes'), isNull);
    });

    test('elapsed commitment is not classified as missed', () async {
      final result = await fakeTodayRepository().load();

      final commitments = result.commitments.value!;

      expect(commitments.elapsed, 1);
      expect(commitments.missed, 0);

      expect(commitments.items.single.attention, CommitmentAttention.elapsed);
    });

    test('recorded missed commitment retains its native state', () async {
      final repository = TodayRepository(
        supports: (action) => action != 'goal.list',
        clock: () => todayFixtureTime,
        read: (action, _) async {
          return switch (action) {
            'dashboard.get' => todayDashboardFixture(),
            'commitment.list' => [todayCommitmentFixture(status: 'missed')],
            _ => throw StateError(action),
          };
        },
      );

      final result = await repository.load();

      expect(result.commitments.value?.missed, 1);
      expect(result.commitments.value?.elapsed, 0);

      expect(
        result.commitments.value?.items.single.attention,
        CommitmentAttention.missed,
      );
    });

    test('supplementary failures do not invent zero values', () async {
      final repository = fakeTodayRepository(
        shouldFail: (action) => action == 'commitment.list',
      );

      final result = await repository.load();

      expect(result.dashboard.totalProjects, 1);
      expect(result.commitments.available, isFalse);
      expect(result.commitments.value, isNull);
      expect(result.goals.available, isTrue);
    });

    test('invalid dashboard evidence is rejected', () {
      final fixture = todayDashboardFixture();

      fixture.remove('as_of');

      expect(
        () => TodayDashboard(TodayEvidence.from(fixture)),
        throwsFormatException,
      );
    });

    test('rejects inconsistent capacity', () {
      final fixture = todayDashboardFixture();

      fixture['shared_capacity'] = {
        'configured': true,
        'calendar_free_minutes': 20,
        'unreserved_minutes': 40,
      };

      expect(
        () => TodayDashboard(TodayEvidence.from(fixture)),
        throwsFormatException,
      );
    });

    test('empty workspace contains no invented recommendation', () async {
      final result = await fakeTodayRepository(empty: true).load();

      expect(result.dashboard.isEmpty, isTrue);
      expect(result.dashboard.firstSuggestedProject, isNull);
      expect(result.goals.value, isEmpty);
    });

    test('freshness uses the native evidence timestamp', () async {
      final result = await fakeTodayRepository().load();

      expect(result.dashboard.isStaleAt(todayFixtureTime), isFalse);

      expect(
        result.dashboard.isStaleAt(
          todayFixtureTime.add(TodayPolicy.staleAfter),
        ),
        isTrue,
      );
    });

    test('cancelled loads do not continue native reads', () async {
      var called = false;

      final repository = fakeTodayRepository(
        onRequest: (_, _) {
          called = true;
        },
      );

      await expectLater(
        repository.load(isCurrent: () => false),
        throwsA(isA<TodayReadCancelled>()),
      );

      expect(called, isFalse);
    });

    test('project detail rejects mixed graph revisions', () async {
      final repository = TodayRepository(
        supports: (_) => true,
        clock: () => todayFixtureTime,
        read: (action, _) async {
          return switch (action) {
            'graph.get' => {'project_id': todayProjectId, 'graph_revision': 4},
            'project.next_action' => {
              'project_id': todayProjectId,
              'graph_revision': 5,
              'read_only': true,
            },
            _ => throw StateError(action),
          };
        },
      );

      await expectLater(
        repository.project(todayProjectId),
        throwsA(
          isA<NativeFailure>().having(
            (error) => error.code,
            'code',
            'stale_evidence',
          ),
        ),
      );
    });

    test('schedule preview uses persisted project timezone', () async {
      final repository = TodayRepository(
        supports: (_) => true,
        clock: () => todayFixtureTime,
        read: (action, params) async {
          if (action == 'project.get') {
            expect(params['id'], todayProjectId);

            return {'id': todayProjectId, 'timezone': 'Asia/Tokyo'};
          }

          expect(action, 'schedule.preview');
          expect(params['project_id'], todayProjectId);
          expect(params['timezone'], 'Asia/Tokyo');

          return {
            'project_id': todayProjectId,
            'graph_revision': 4,
            'read_only': true,
            'decisions': <Object?>[],
            'feasibility': {
              'working_ms': 3600000,
              'available_ms': 3600000,
              'calendar_busy_ms': 0,
              'work_ms': 0,
              'preparation_ms': 0,
              'recovery_ms': 0,
              'remaining_ms': 3600000,
              'scheduled': 0,
              'zero_duration': 0,
              'excluded': 0,
              'unscheduled': 0,
              'findings': <Object?>[],
            },
          };
        },
      );

      final result = await repository.schedule(todayProjectId);

      expect(result.timezone, 'Asia/Tokyo');

      expect(
        result.end.difference(result.start),
        const Duration(days: TodayPolicy.horizonDays),
      );

      expect(result.evidence.flag('read_only'), isTrue);
    });
  });

  group('Today production presentation', () {
    for (final family in ThemeFamily.values) {
      for (final mode in [ThemeMode.light, ThemeMode.dark]) {
        for (final size in const [
          Size(320, 640),
          Size(390, 844),
          Size(1440, 900),
        ]) {
          testWidgets('fits ${family.name} ${mode.name} ${size.width}', (
            tester,
          ) async {
            _setViewport(tester, size);

            await tester.pumpWidget(
              _application(
                repository: fakeTodayRepository(),
                settings: AppearanceSettings(
                  family: family,
                  mode: mode,
                  motion: MotionPreference.off,
                ),
              ),
            );

            await tester.pumpAndSettle();

            expect(
              find.byKey(const ValueKey('today-workspace')),
              findsOneWidget,
            );

            expect(find.text('Next suggested action'), findsOneWidget);

            expect(tester.takeException(), isNull);

            await tester.pumpWidget(const SizedBox.shrink());
          });
        }
      }
    }

    testWidgets('empty state is honest', (tester) async {
      _setViewport(tester, const Size(390, 844));

      await tester.pumpWidget(
        _application(repository: fakeTodayRepository(empty: true)),
      );

      await tester.pumpAndSettle();

      expect(find.text('Your workspace is ready'), findsOneWidget);

      expect(find.text('Review design specification'), findsNothing);

      expect(tester.takeException(), isNull);

      await tester.pumpWidget(const SizedBox.shrink());
    });

    testWidgets('initial dashboard failure offers retry', (tester) async {
      _setViewport(tester, const Size(390, 844));

      await tester.pumpWidget(
        _application(
          repository: fakeTodayRepository(
            shouldFail: (action) => action == 'dashboard.get',
          ),
        ),
      );

      await tester.pumpAndSettle();

      expect(find.text('Dashboard unavailable'), findsOneWidget);
      expect(find.text('Retry'), findsOneWidget);

      expect(tester.takeException(), isNull);

      await tester.pumpWidget(const SizedBox.shrink());
    });

    testWidgets('failed refresh retains previous evidence', (tester) async {
      _setViewport(tester, const Size(1440, 900));

      var fail = false;

      final repository = fakeTodayRepository(
        shouldFail: (action) => fail && action == 'dashboard.get',
      );

      await tester.pumpWidget(_application(repository: repository));

      await tester.pumpAndSettle();

      expect(find.text('Next suggested action'), findsOneWidget);

      fail = true;

      await tester.tap(find.byTooltip('Refresh Today'));
      await tester.pumpAndSettle();

      expect(find.text('Showing previous evidence'), findsOneWidget);

      expect(find.text('Next suggested action'), findsOneWidget);

      expect(tester.takeException(), isNull);

      await tester.pumpWidget(const SizedBox.shrink());
    });

    testWidgets('recommended task opens native inspector', (tester) async {
      _setViewport(tester, const Size(1440, 900));

      await tester.pumpWidget(_application(repository: fakeTodayRepository()));

      await tester.pumpAndSettle();

      final button = find.text('Review task');

      await tester.ensureVisible(button);
      await tester.tap(button);
      await tester.pumpAndSettle();

      expect(find.text('Task details'), findsOneWidget);
      expect(find.text('Likely estimate'), findsOneWidget);

      await tester.tap(find.byTooltip('Close inspector'));
      await tester.pumpAndSettle();

      expect(find.text('Task details'), findsNothing);
      expect(tester.takeException(), isNull);

      await tester.pumpWidget(const SizedBox.shrink());
    });
  });
}

Widget _application({
  required TodayRepository repository,
  AppearanceSettings settings = const AppearanceSettings(
    motion: MotionPreference.off,
  ),
}) {
  return ProviderScope(
    overrides: [
      runtimeGatewayProvider.overrideWithValue(FakeRuntimeGateway()),
      todayRepositoryProvider.overrideWithValue(repository),
    ],
    child: FinishlineApp(
      appearanceStore: MemoryAppearanceStore(),
      initialAppearance: AppearanceLoad(settings: settings),
    ),
  );
}

void _setViewport(WidgetTester tester, Size size) {
  tester.view.devicePixelRatio = 1;
  tester.view.physicalSize = size;

  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
}
