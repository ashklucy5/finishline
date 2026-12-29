import 'package:finishline/app/finishline_app.dart';
import 'package:finishline/app/navigation/workspace_navigation.dart';
import 'package:finishline/core/configuration/appearance_store.dart';
import 'package:finishline/design_system/theme/appearance.dart';
import 'package:finishline/features/project_map/application/project_map_repository.dart';
import 'package:finishline/features/project_map/domain/project_graph.dart';
import 'package:finishline/features/project_map/layout/graph_layout.dart';
import 'package:finishline/features/project_map/presentation/graph_paint_surface.dart';
import 'package:finishline/features/runtime/runtime_controller.dart';
import 'package:finishline/features/today/application/today_repository.dart';
import 'package:finishline/features/today/presentation/overview_screen.dart';
import 'package:finishline/features/workspace/application/workspace_changes.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/today_fixtures.dart';
import '../support/workspace_fakes.dart';
import '../support/workspace_graph_fixture.dart';

void main() {
  group('Workspace graph fixture regression', () {
    test('contains a complete project dependency graph', () {
      final graph = WorkspaceGraphFixture.graph();

      expect(graph.projectId, WorkspaceGraphFixture.projectId);

      expect(graph.nodes, hasLength(10));
      expect(graph.edges, hasLength(11));
      expect(graph.completedCount, 3);
      expect(graph.hasCriticalPath, isTrue);
      expect(graph.criticalPathMinutes, 225);

      expect(
        graph.tasksById[WorkspaceGraphFixture.selectedTaskId]!.state,
        GraphNodeState.active,
      );

      expect(graph.tasksById['release']!.state, GraphNodeState.blocked);

      expect(graph.tasksById['content']!.state, GraphNodeState.ready);
    });

    test('all graph dependencies reference existing tasks', () {
      final graph = WorkspaceGraphFixture.graph();

      for (final edge in graph.edges) {
        final from = graph.tasksById[edge.from];
        final to = graph.tasksById[edge.to];

        expect(from, isNotNull);
        expect(to, isNotNull);

        expect(from!.layer, lessThan(to!.layer));
      }
    });

    test('layout generates unique finite task positions', () {
      final graph = WorkspaceGraphFixture.graph();

      final layout = GraphLayout(graph);

      expect(layout.positions.length, graph.nodes.length);

      expect(layout.positions.values.toSet().length, graph.nodes.length);

      for (final position in layout.positions.values) {
        expect(position.dx.isFinite, isTrue);
        expect(position.dy.isFinite, isTrue);
      }

      expect(layout.bounds.width, greaterThan(0));
      expect(layout.bounds.height, greaterThan(0));
    });

    test('identical graph input produces stable layout', () {
      final first = GraphLayout(WorkspaceGraphFixture.graph());

      final second = GraphLayout(WorkspaceGraphFixture.graph());

      expect(first.positions, equals(second.positions));

      expect(first.bounds, second.bounds);
    });

    test('invalid dependencies are rejected', () {
      final data = WorkspaceGraphFixture.data();

      data['edges'] = [
        WorkspaceGraphFixture.dependency('missing-task', 'release'),
      ];

      expect(() => ProjectGraph.fromJson(data), throwsFormatException);
    });

    test('backward dependencies are rejected', () {
      final data = WorkspaceGraphFixture.data();

      data['edges'] = [WorkspaceGraphFixture.dependency('release', 'research')];

      expect(() => ProjectGraph.fromJson(data), throwsFormatException);
    });
  });

  group('Workspace application regression', () {
    const viewports = [Size(390, 844), Size(1440, 900)];

    for (final viewport in viewports) {
      for (final mode in [ThemeMode.light, ThemeMode.dark]) {
        testWidgets('dashboard and map navigation '
            '${viewport.width.toInt()} ${mode.name}', (tester) async {
          _configureViewport(tester, viewport);

          final gateway = WorkspaceGraphGateway();

          await tester.pumpWidget(_application(gateway: gateway, mode: mode));

          await tester.pumpAndSettle();

          expect(find.byType(OverviewScreen), findsOneWidget);

          expect(find.text('Next suggested action'), findsOneWidget);

          expect(gateway.graphReads, 0);

          await _openMap(tester);

          expect(gateway.projectReads, greaterThan(0));

          await tester.tap(find.text(WorkspaceGraphFixture.projectTitle));

          await tester.pumpAndSettle();

          final surface = find.byType(GraphPaintSurface);

          expect(surface, findsOneWidget);

          final graph = tester.widget<GraphPaintSurface>(surface);

          expect(graph.layout.graph.nodes, hasLength(10));

          expect(graph.selectedId, WorkspaceGraphFixture.selectedTaskId);

          expect(graph.camera.scale, greaterThan(0));

          expect(gateway.graphReads, greaterThan(0));

          await tester.tap(
            find.byKey(const ValueKey(WorkspaceDestination.today)),
          );

          await tester.pumpAndSettle();

          expect(find.text('Next suggested action'), findsOneWidget);

          await _openMap(tester);

          expect(find.byType(GraphPaintSurface), findsOneWidget);

          expect(
            tester
                .widget<GraphPaintSurface>(find.byType(GraphPaintSurface))
                .selectedId,
            WorkspaceGraphFixture.selectedTaskId,
          );

          expect(tester.takeException(), isNull);

          await tester.pumpWidget(const SizedBox.shrink());
        });
      }
    }

    testWidgets('workspace mutations refresh the selected project graph', (
      tester,
    ) async {
      _configureViewport(tester, const Size(1440, 900));

      final gateway = WorkspaceGraphGateway();

      await tester.pumpWidget(_application(gateway: gateway));

      await tester.pumpAndSettle();

      await _openMap(tester);

      await tester.tap(find.text(WorkspaceGraphFixture.projectTitle));

      await tester.pumpAndSettle();

      final previousReads = gateway.graphReads;

      gateway.current = WorkspaceGraphFixture.graph(
        designTitle: 'Updated visual design',
        revision: 2,
      );

      final container = ProviderScope.containerOf(
        tester.element(find.byType(GraphPaintSurface)),
        listen: false,
      );

      container.read(workspaceChangesProvider.notifier).changed();

      await tester.pumpAndSettle();

      final surface = tester.widget<GraphPaintSurface>(
        find.byType(GraphPaintSurface),
      );

      expect(gateway.graphReads, greaterThan(previousReads));

      expect(surface.layout.graph.revision, 2);

      expect(
        surface
            .layout
            .graph
            .tasksById[WorkspaceGraphFixture.selectedTaskId]!
            .title,
        'Updated visual design',
      );

      expect(tester.takeException(), isNull);

      await tester.pumpWidget(const SizedBox.shrink());
    });

    testWidgets('empty projects retain a project creation action', (
      tester,
    ) async {
      _configureViewport(tester, const Size(390, 844));

      final gateway = WorkspaceGraphGateway()..emptyProjects = true;

      await tester.pumpWidget(_application(gateway: gateway));

      await tester.pumpAndSettle();

      await _openMap(tester);

      expect(find.text('No projects yet'), findsOneWidget);

      expect(find.text('Create project'), findsOneWidget);

      expect(gateway.graphReads, 0);

      expect(tester.takeException(), isNull);

      await tester.pumpWidget(const SizedBox.shrink());
    });

    testWidgets('project map failure is recoverable without restarting', (
      tester,
    ) async {
      _configureViewport(tester, const Size(390, 844));

      final gateway = WorkspaceGraphGateway()..failGraph = true;

      await tester.pumpWidget(_application(gateway: gateway));

      await tester.pumpAndSettle();

      await _openMap(tester);

      await tester.tap(find.text(WorkspaceGraphFixture.projectTitle));

      await tester.pumpAndSettle();

      expect(find.text('Project map unavailable'), findsOneWidget);

      gateway.failGraph = false;

      await tester.tap(find.text('Retry'));

      await tester.pumpAndSettle();

      expect(find.byType(GraphPaintSurface), findsOneWidget);

      expect(tester.takeException(), isNull);

      await tester.pumpWidget(const SizedBox.shrink());
    });
  });
}

Widget _application({
  required WorkspaceGraphGateway gateway,
  ThemeMode mode = ThemeMode.dark,
}) {
  return ProviderScope(
    overrides: [
      runtimeGatewayProvider.overrideWithValue(FakeRuntimeGateway()),
      todayRepositoryProvider.overrideWithValue(fakeTodayRepository()),
      projectMapGatewayProvider.overrideWithValue(gateway),
    ],
    child: FinishlineApp(
      appearanceStore: MemoryAppearanceStore(),
      initialAppearance: AppearanceLoad(
        settings: AppearanceSettings(mode: mode, motion: MotionPreference.off),
      ),
    ),
  );
}

Future<void> _openMap(WidgetTester tester) async {
  final destination = find.byKey(const ValueKey(WorkspaceDestination.map));

  expect(destination, findsOneWidget);

  await tester.tap(destination);

  await tester.pumpAndSettle();
}

void _configureViewport(WidgetTester tester, Size size) {
  tester.view.devicePixelRatio = 1;
  tester.view.physicalSize = size;

  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
}
