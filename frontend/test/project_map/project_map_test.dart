import 'package:finishline/core/native/native_protocol.dart';
import 'package:finishline/core/native/workspace_api.dart';
import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/design_system/tokens/graph.dart';
import 'package:finishline/features/project_map/application/project_map_repository.dart';
import 'package:finishline/features/project_map/domain/project_graph.dart';
import 'package:finishline/features/project_map/layout/graph_layout.dart';
import 'package:finishline/features/project_map/presentation/project_map_screen.dart';
import 'package:finishline/features/project_map/presentation/graph_paint_surface.dart';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

Map<String, Object?> taskJson(
  String id,
  int layer, {
  bool blocked = false,
  bool critical = false,
  String state = 'pending',
  Map<String, Object?>? position,
}) {
  return {
    'id': id,
    'title': 'Task $id',
    'status': state == 'completed' ? 'completed' : 'ready',
    'graph_state': state,
    'task_type': 'task',
    'layer': layer,
    'priority': 2,
    'revision': 1,
    'estimate_minutes': 25,
    'parent_task_id': null,
    'milestone_id': null,
    'start_blocked': blocked,
    'finish_blocked': false,
    'timing_unverified': false,
    'critical': critical,
    'float_minutes': critical ? 0 : 25,
    'position': position,
    'layout_revision': position == null ? 0 : 1,
  };
}

Map<String, Object?> edgeJson(String from, String to, {bool critical = false}) {
  return {
    'from': from,
    'to': to,
    'type': 'finish_to_start',
    'lag_minutes': 0,
    'reason_code': 'predecessor_must_finish_before_start',
    'critical': critical,
  };
}

Map<String, Object?> graphJson({
  List<Map<String, Object?>>? nodes,
  List<Map<String, Object?>>? edges,
}) {
  return {
    'version': 1,
    'project_id': 'project-a',
    'title': 'Product launch',
    'graph_revision': 4,
    'scope': 'local_project_dependencies',
    'layout_available': true,
    'critical_path_minutes': 75,
    'critical_path_reason': '',
    'critical_paths_truncated': false,
    'milestones': <Object?>[],
    'nodes':
        nodes ??
        [
          taskJson('A', 0, critical: true),
          taskJson('B', 1, critical: true, blocked: true),
          taskJson('C', 2, critical: true, blocked: true),
          taskJson('D', 1),
        ],
    'edges':
        edges ??
        [
          edgeJson('A', 'B', critical: true),
          edgeJson('B', 'C', critical: true),
        ],
  };
}

class FakeProjectMapGateway implements ProjectMapGateway {
  FakeProjectMapGateway(this.graph);

  ProjectGraph graph;

  bool fail = false;

  int saves = 0;

  @override
  Future<List<MapProject>> projects(int page) async {
    return const [MapProject(id: 'project-a', title: 'Product launch')];
  }

  @override
  Future<ProjectGraph> load(String projectId) async {
    if (fail) {
      throw StateError('Graph unavailable');
    }

    return graph;
  }

  @override
  Future<void> savePosition({
    required String projectId,
    required GraphTask task,
    required Offset position,
    required bool pinned,
  }) async {
    saves++;
  }
}

Widget testApplication(
  FakeProjectMapGateway gateway, {
  ThemeFamily family = ThemeFamily.champagneGold,
  Brightness brightness = Brightness.dark,
  WorkspaceApi? api,
}) {
  return ProviderScope(
    overrides: [
      projectMapGatewayProvider.overrideWithValue(gateway),
      if (api != null) workspaceApiProvider.overrideWithValue(api),
    ],
    child: MaterialApp(
      theme: AppTheme.build(family, brightness),
      home: const Scaffold(body: SafeArea(child: ProjectMapScreen())),
    ),
  );
}

void main() {
  group('Native graph contract', () {
    test('preserves native dependencies and readiness', () {
      final graph = ProjectGraph.fromJson(graphJson());

      expect(graph.nodes.length, 4);
      expect(graph.edges.length, 2);

      expect(graph.tasksById['B']!.state, GraphNodeState.blocked);

      expect(graph.tasksById['A']!.critical, isTrue);
      expect(graph.tasksById['D']!.critical, isFalse);

      expect(graph.criticalPathMinutes, 75);
    });

    test('rejects unknown dependency endpoint', () {
      expect(
        () =>
            ProjectGraph.fromJson(graphJson(edges: [edgeJson('missing', 'B')])),
        throwsFormatException,
      );
    });

    test('rejects backward graph layers', () {
      expect(
        () => ProjectGraph.fromJson(graphJson(edges: [edgeJson('C', 'A')])),
        throwsFormatException,
      );
    });

    test('rejects duplicate task identities', () {
      expect(
        () => ProjectGraph.fromJson(
          graphJson(nodes: [taskJson('A', 0), taskJson('A', 0)], edges: []),
        ),
        throwsFormatException,
      );
    });
  });

  group('Deterministic graph layout', () {
    test('places dependency successors after predecessors', () {
      final graph = ProjectGraph.fromJson(graphJson());
      final layout = GraphLayout(graph);

      expect(layout.positions['A']!.dx, lessThan(layout.positions['B']!.dx));

      expect(layout.positions['B']!.dx, lessThan(layout.positions['C']!.dx));

      expect(layout.positions['B']!.dy, isNot(layout.positions['D']!.dy));
    });

    test('input ordering does not change layout', () {
      final data = graphJson();

      final nodes = graphList(data['nodes']).reversed.map(graphObject).toList();

      final first = GraphLayout(ProjectGraph.fromJson(data));

      final second = GraphLayout(
        ProjectGraph.fromJson(graphJson(nodes: nodes)),
      );

      expect(first.positions, second.positions);
    });

    test('saved node position is preserved', () {
      final graph = ProjectGraph.fromJson(
        graphJson(
          nodes: [
            taskJson('A', 0, position: {'x': 240, 'y': 180}),
          ],
          edges: [],
        ),
      );

      final layout = GraphLayout(graph);

      expect(layout.positions['A'], const Offset(240, 180));
    });

    test(
      'automatic nodes avoid saved coordinates without moving saved nodes',
      () {
        final graph = ProjectGraph.fromJson(
          graphJson(
            nodes: [
              taskJson(
                'A',
                0,
                position: {'x': GraphMetrics.columnSpacing, 'y': 0.0},
              ),
              taskJson('B', 1),
            ],
            edges: [],
          ),
        );

        final layout = GraphLayout(graph);

        expect(
          layout.positions['A'],
          const Offset(GraphMetrics.columnSpacing, 0),
        );

        expect(layout.positions['B'], isNot(layout.positions['A']));

        expect(layout.canPlace('B', layout.positions['B']!), isTrue);
      },
    );

    test('overlapping saved placement is rejected', () {
      final layout = GraphLayout(ProjectGraph.fromJson(graphJson()));

      expect(layout.canPlace('A', layout.positions['B']!), isFalse);
    });

    test('resolves node hit testing', () {
      final layout = GraphLayout(ProjectGraph.fromJson(graphJson()));

      expect(layout.hitTest(layout.positions['A']!), 'A');

      expect(
        layout.hitTest(layout.positions['D']!, criticalOnly: true),
        isNull,
      );
    });

    test('handles a ten-thousand-node chain', () {
      const count = 10000;

      final graph = ProjectGraph.fromJson(
        graphJson(
          nodes: [for (var i = 0; i < count; i++) taskJson('task-$i', i)],
          edges: [
            for (var i = 1; i < count; i++)
              edgeJson('task-${i - 1}', 'task-$i'),
          ],
        ),
      );

      final layout = GraphLayout(graph);

      expect(layout.positions.length, count);
      expect(layout.bounds.width.isFinite, isTrue);

      final camera = GraphCamera.fit(layout.bounds, const Size(1200, 700));

      expect(camera.scale, greaterThan(0));

      expect(camera.scale, greaterThanOrEqualTo(GraphMetrics.minimumZoom));
    });
  });

  group('Camera mathematics', () {
    test('zoom preserves the scene point under the cursor', () {
      const camera = GraphCamera(scale: 1, offset: Offset(20, 30));

      const anchor = Offset(100, 200);

      final scene = camera.toScene(anchor);

      final zoomed = camera.zoomAt(2, anchor);

      expect(zoomed.toScene(anchor), scene);
    });

    test('large maps open at readable scale, explicit fit stays overview', () {
      final layout = GraphLayout(
        ProjectGraph.fromJson(
          graphJson(
            nodes: [for (var i = 0; i < 24; i++) taskJson('task-$i', i)],
            edges: [],
          ),
        ),
      );

      const viewport = Size(320, 500);

      final camera = GraphCamera.initial(layout, viewport, 'task-7');

      final fit = GraphCamera.fit(layout.bounds, viewport);

      expect(camera.scale, GraphMetrics.readableZoom);

      expect(
        camera.toScreen(layout.positions['task-7']!),
        viewport.center(Offset.zero),
      );

      expect(fit.scale, lessThan(camera.scale));

      expect(layout.hitScreen(viewport.center(Offset.zero), camera), 'task-7');

      final halfway = GraphCamera.interpolate(camera, fit, 0.5);

      expect(halfway.scale, closeTo((camera.scale + fit.scale) / 2, 0.000001));
    });

    test('fit centres graph bounds', () {
      const viewport = Size(1000, 700);

      const bounds = Rect.fromLTWH(-200, -100, 600, 400);

      final camera = GraphCamera.fit(bounds, viewport);

      expect(camera.toScreen(bounds.center), viewport.center(Offset.zero));
    });
  });

  group('Production project map', () {
    for (final family in ThemeFamily.values) {
      for (final brightness in Brightness.values) {
        for (final size in [
          const Size(320, 640),
          const Size(390, 844),
          const Size(900, 420),
          const Size(1440, 900),
        ]) {
          testWidgets('${family.name} ${brightness.name} ${size.width}', (
            tester,
          ) async {
            tester.view.devicePixelRatio = 1;
            tester.view.physicalSize = size;

            addTearDown(tester.view.resetPhysicalSize);

            addTearDown(tester.view.resetDevicePixelRatio);

            final gateway = FakeProjectMapGateway(
              ProjectGraph.fromJson(graphJson()),
            );

            await tester.pumpWidget(
              testApplication(gateway, family: family, brightness: brightness),
            );

            await tester.pumpAndSettle();

            await tester.tap(find.text('Product launch'));

            await tester.pumpAndSettle();

            expect(
              find.byKey(const ValueKey('project-graph-canvas')),
              findsOneWidget,
            );

            expect(tester.takeException(), isNull);
            expect(gateway.saves, 0);
          });
        }
      }
    }

    testWidgets('task search selects the correct node', (tester) async {
      final gateway = FakeProjectMapGateway(ProjectGraph.fromJson(graphJson()));

      await tester.pumpWidget(testApplication(gateway));

      await tester.pumpAndSettle();

      await tester.tap(find.text('Product launch'));

      await tester.pumpAndSettle();

      await tester.tap(find.byTooltip('Find task'));

      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), 'Task B');

      await tester.pumpAndSettle();

      await tester.tap(
        find.descendant(
          of: find.byType(AlertDialog),
          matching: find.widgetWithText(ListTile, 'Task B'),
        ),
      );

      await tester.pumpAndSettle();

      expect(find.text('Start blocked'), findsOneWidget);

      expect(gateway.saves, 0);
      expect(tester.takeException(), isNull);
    });

    testWidgets('large mobile map uses remaining height and readable camera', (
      tester,
    ) async {
      tester.view.devicePixelRatio = 1;
      tester.view.physicalSize = const Size(390, 844);

      addTearDown(tester.view.resetDevicePixelRatio);

      addTearDown(tester.view.resetPhysicalSize);

      final gateway = FakeProjectMapGateway(
        ProjectGraph.fromJson(
          graphJson(
            nodes: [for (var i = 0; i < 24; i++) taskJson('task-$i', i)],
            edges: [],
          ),
        ),
      );

      await tester.pumpWidget(testApplication(gateway));

      await tester.pumpAndSettle();

      await tester.tap(find.text('Product launch'));

      await tester.pumpAndSettle();

      final surface = find.byType(GraphPaintSurface);

      expect(tester.getSize(surface).height, greaterThan(844 * 0.55));

      expect(
        tester.widget<GraphPaintSurface>(surface).camera.scale,
        greaterThanOrEqualTo(GraphMetrics.initialDetailZoom),
      );

      await tester.tap(find.byTooltip('Fit graph'));

      await tester.pumpAndSettle();

      expect(
        tester.widget<GraphPaintSurface>(surface).camera.scale,
        lessThan(GraphMetrics.detailZoom),
      );

      await tester.tap(find.byTooltip('Center selected task'));

      await tester.pumpAndSettle();

      expect(
        tester.widget<GraphPaintSurface>(surface).camera.scale,
        greaterThanOrEqualTo(GraphMetrics.initialDetailZoom),
      );

      expect(tester.takeException(), isNull);
    });

    for (final conflict in [false, true]) {
      testWidgets('rename uses the reviewed revision; conflict=$conflict', (
        tester,
      ) async {
        tester.view.devicePixelRatio = 1;
        tester.view.physicalSize = const Size(390, 844);

        addTearDown(tester.view.resetDevicePixelRatio);

        addTearDown(tester.view.resetPhysicalSize);

        final gateway = FakeProjectMapGateway(
          ProjectGraph.fromJson(graphJson()),
        );

        final calls = <String>[];

        final record = <String, Object?>{
          'id': 'A',
          'project_id': 'project-a',
          'revision': 7,
          'title': 'Task A',
          'status': 'ready',
        };

        final api = WorkspaceApi(
          queue: NativeWorkspaceQueue((action, params) async {
            calls.add(action);

            if (action == 'task.get') {
              return record;
            }

            expect(action, 'task.update');

            expect(params, {'id': 'A', 'revision': 7, 'title': 'Renamed task'});

            if (conflict) {
              throw const NativeFailure('conflict', 'Revision conflict');
            }

            gateway.graph = ProjectGraph.fromJson(
              graphJson(
                nodes: [
                  taskJson('A', 0, critical: true)..['title'] = 'Renamed task',
                  taskJson('B', 1, critical: true, blocked: true),
                  taskJson('C', 2, critical: true, blocked: true),
                  taskJson('D', 1),
                ],
              ),
            );

            return {...record, 'title': 'Renamed task', 'revision': 8};
          }),
          actions: const ['task.get', 'task.update'],
          isCurrent: () => true,
        );

        await tester.pumpWidget(testApplication(gateway, api: api));

        await tester.pumpAndSettle();

        await tester.tap(find.text('Product launch'));

        await tester.pumpAndSettle();

        // A genuine node gesture opens the same
        // editor as the dock pencil.
        final surface = find.byType(GraphPaintSurface);

        final paint = tester.widget<GraphPaintSurface>(surface);

        final screenPoint = paint.camera.toScreen(paint.layout.positions['A']!);

        await tester.longPressAt(tester.getTopLeft(surface) + screenPoint);

        await tester.pumpAndSettle();

        expect(find.text('Rename task'), findsOneWidget);

        await tester.enterText(
          find.byKey(const ValueKey('title')),
          'Renamed task',
        );

        final save = find.widgetWithText(FilledButton, 'Save');

        await tester.ensureVisible(save);
        await tester.tap(save);
        await tester.pumpAndSettle();

        expect(calls, ['task.get', 'task.update']);

        if (conflict) {
          expect(find.text('Rename task'), findsOneWidget);

          expect(find.textContaining('Reload and review'), findsOneWidget);

          expect(gateway.graph.tasksById['A']!.title, 'Task A');
        } else {
          expect(find.text('Renamed task'), findsOneWidget);

          expect(gateway.graph.tasksById['A']!.title, 'Renamed task');
        }

        expect(tester.takeException(), isNull);
      });
    }

    testWidgets('graph failure offers retry', (tester) async {
      final gateway = FakeProjectMapGateway(ProjectGraph.fromJson(graphJson()))
        ..fail = true;

      await tester.pumpWidget(testApplication(gateway));

      await tester.pumpAndSettle();

      await tester.tap(find.text('Product launch'));

      await tester.pumpAndSettle();

      expect(find.text('Project map unavailable'), findsOneWidget);

      gateway.fail = false;

      await tester.tap(find.text('Retry'));

      await tester.pumpAndSettle();

      expect(
        find.byKey(const ValueKey('project-graph-canvas')),
        findsOneWidget,
      );
    });
  });
}
