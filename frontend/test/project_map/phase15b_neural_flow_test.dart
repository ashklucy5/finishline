import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/features/project_map/domain/project_graph.dart';
import 'package:finishline/features/project_map/layout/graph_layout.dart';
import 'package:finishline/features/project_map/presentation/graph_mesh.dart';
import 'package:finishline/features/project_map/presentation/graph_paint_surface.dart';
import 'package:finishline/features/project_map/presentation/graph_painter.dart';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/workspace_graph_fixture.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  group('Phase 15B neural flow policy', () {
    test(
      'Only completed prerequisites feed the selected task',
      () {
        final layout = GraphLayout(
          WorkspaceGraphFixture.graph(),
        );

        final connections = GraphFlowPolicy.connections(
          layout: layout,
          selectedId: WorkspaceGraphFixture.selectedTaskId,
          criticalOnly: false,
        );

        expect(connections, hasLength(1));

        expect(
          connections.single.from,
          'wireframes',
        );

        expect(
          connections.single.to,
          'visual-design',
        );
      },
    );

    test(
      'Completed target never receives flow',
      () {
        final layout = GraphLayout(
          WorkspaceGraphFixture.graph(),
        );

        final connections = GraphFlowPolicy.connections(
          layout: layout,
          selectedId: 'wireframes',
          criticalOnly: false,
        );

        expect(connections, isEmpty);
      },
    );

    test(
      'Blocked target never receives flow',
      () {
        final layout = GraphLayout(
          WorkspaceGraphFixture.graph(),
        );

        final connections = GraphFlowPolicy.connections(
          layout: layout,
          selectedId: 'implementation',
          criticalOnly: false,
        );

        expect(connections, isEmpty);
      },
    );

    test(
      'Ready task receives flow from completed prerequisite',
      () {
        final layout = GraphLayout(
          WorkspaceGraphFixture.graph(),
        );

        final connections = GraphFlowPolicy.connections(
          layout: layout,
          selectedId: 'content',
          criticalOnly: false,
        );

        expect(connections, hasLength(1));

        expect(
          connections.single.from,
          'requirements',
        );

        expect(
          connections.single.to,
          'content',
        );
      },
    );

    test(
      'Critical filter excludes noncritical flow',
      () {
        final layout = GraphLayout(
          WorkspaceGraphFixture.graph(),
        );

        final connections = GraphFlowPolicy.connections(
          layout: layout,
          selectedId: 'content',
          criticalOnly: true,
        );

        expect(connections, isEmpty);
      },
    );

    test(
      'Critical filter retains eligible critical flow',
      () {
        final layout = GraphLayout(
          WorkspaceGraphFixture.graph(),
        );

        final connections = GraphFlowPolicy.connections(
          layout: layout,
          selectedId: WorkspaceGraphFixture.selectedTaskId,
          criticalOnly: true,
        );

        expect(connections, hasLength(1));

        expect(
          connections.single.from,
          'wireframes',
        );
      },
    );

    test(
      'No selection produces no flow',
      () {
        final layout = GraphLayout(
          WorkspaceGraphFixture.graph(),
        );

        final connections = GraphFlowPolicy.connections(
          layout: layout,
          selectedId: null,
          criticalOnly: false,
        );

        expect(connections, isEmpty);
      },
    );

    test(
      'Unresolved dependency cannot animate',
      () {
        final graph = WorkspaceGraphFixture.graph();

        const edge = GraphDependency(
          from: 'wireframes',
          to: 'visual-design',
          type: 'finish_to_start',
          lagMinutes: 0,
          reasonCode: 'predecessor_must_finish_before_start',
          critical: true,
        );

        expect(
          GraphFlowPolicy.eligible(
            graph: graph,
            edge: edge,
            selectedId: 'visual-design',
            criticalOnly: false,
          ),
          isFalse,
        );
      },
    );

    test(
      'Start-to-start dependency cannot animate',
      () {
        final graph = WorkspaceGraphFixture.graph();

        const edge = GraphDependency(
          from: 'wireframes',
          to: 'visual-design',
          type: 'start_to_start',
          lagMinutes: 0,
          reasonCode: '',
          critical: true,
        );

        expect(
          GraphFlowPolicy.eligible(
            graph: graph,
            edge: edge,
            selectedId: 'visual-design',
            criticalOnly: false,
          ),
          isFalse,
        );
      },
    );

    test(
      'Outgoing connections never receive reverse flow',
      () {
        final graph = WorkspaceGraphFixture.graph();

        for (final edge in graph.edges.where(
          (edge) => edge.from == 'visual-design',
        )) {
          expect(
            GraphFlowPolicy.eligible(
              graph: graph,
              edge: edge,
              selectedId: 'visual-design',
              criticalOnly: false,
            ),
            isFalse,
          );
        }
      },
    );
  });

  group('Phase 15B mesh cache', () {
    test(
      'Geometry is reused at the same viewport size',
      () {
        final cache = GraphMeshCache();

        const size = Size(1440, 900);

        cache.prepare(size);

        final fine = cache.fine;

        final major = cache.major;

        final points = cache.points;

        expect(points, isNotEmpty);

        cache.prepare(size);

        expect(identical(cache.fine, fine), isTrue);

        expect(identical(cache.major, major), isTrue);

        expect(identical(cache.points, points), isTrue);

        cache.clear();
      },
    );

    test(
      'Geometry is regenerated after resizing',
      () {
        final cache = GraphMeshCache();

        cache.prepare(
          const Size(390, 844),
        );

        final previous = cache.fine;

        cache.prepare(
          const Size(1440, 900),
        );

        expect(
          identical(previous, cache.fine),
          isFalse,
        );

        expect(cache.points, isNotEmpty);

        cache.clear();
      },
    );

    test(
      'Mesh clearing releases cached geometry',
      () {
        final cache = GraphMeshCache();

        cache.prepare(
          const Size(390, 844),
        );

        expect(cache.points, isNotEmpty);

        cache.clear();

        expect(cache.points, isEmpty);

        cache.prepare(
          const Size(390, 844),
        );

        expect(cache.points, isNotEmpty);

        cache.clear();
      },
    );
  });

  group('Phase 15B rendering', () {
    for (final brightness in Brightness.values) {
      for (final size in const [
        Size(320, 640),
        Size(390, 844),
        Size(412, 915),
        Size(1440, 900),
        Size(1536, 864),
      ]) {
        testWidgets(
          'Neural map ${brightness.name} '
          '${size.width.toInt()}x${size.height.toInt()}',
          (tester) async {
            tester.view.devicePixelRatio = 1;

            tester.view.physicalSize = size;

            addTearDown(
              tester.view.resetPhysicalSize,
            );

            addTearDown(
              tester.view.resetDevicePixelRatio,
            );

            final layout = GraphLayout(
              WorkspaceGraphFixture.graph(),
            );

            final selected = layout.positions[
                WorkspaceGraphFixture.selectedTaskId]!;

            final camera = GraphCamera(
              scale: 1.1,
              offset: size.center(Offset.zero) -
                  selected * 1.1,
            );

            await tester.pumpWidget(
              MaterialApp(
                theme: AppTheme.build(
                  ThemeFamily.values.first,
                  brightness,
                ),
                home: Scaffold(
                  body: Builder(
                    builder: (context) {
                      return GraphPaintSurface(
                        layout: layout,
                        camera: camera,
                        colors: AppColors.of(context),
                        scaler: TextScaler.noScaling,
                        selectedId:
                            WorkspaceGraphFixture.selectedTaskId,
                        criticalOnly: false,
                        conservative: false,
                        reduceTransparency: false,
                        animation:
                            const AlwaysStoppedAnimation<double>(
                          1,
                        ),
                      );
                    },
                  ),
                ),
              ),
            );

            await tester.pump(
              const Duration(
                milliseconds: 500,
              ),
            );

            expect(
              find.byKey(
                const ValueKey('project-map-mesh'),
              ),
              findsOneWidget,
            );

            expect(
              find.byKey(
                const ValueKey(
                  'project-map-connections',
                ),
              ),
              findsOneWidget,
            );

            expect(
              find.byKey(
                const ValueKey('project-map-flow'),
              ),
              findsOneWidget,
            );

            expect(
              find.byKey(
                const ValueKey('project-map-nodes'),
              ),
              findsOneWidget,
            );

            final flow = tester.widget<CustomPaint>(
              find.byKey(
                const ValueKey('project-map-flow'),
              ),
            );

            final painter =
                flow.painter! as GraphFlowPainter;

            expect(
              painter.connections,
              hasLength(1),
            );

            expect(
              painter.connections.single.from,
              'wireframes',
            );

            expect(
              tester.takeException(),
              isNull,
            );

            await tester.pumpAndSettle(
              const Duration(milliseconds: 100),
              EnginePhase.sendSemanticsUpdate,
              const Duration(seconds: 8),
            );

            expect(
              tester.binding.hasScheduledFrame,
              isFalse,
            );

            expect(
              tester.takeException(),
              isNull,
            );

            await tester.pumpWidget(
              const SizedBox.shrink(),
            );

            await tester.pump();
          },
        );
      }
    }

    testWidgets(
      'Reduced motion prevents neural animation',
      (tester) async {
        final layout = GraphLayout(
          WorkspaceGraphFixture.graph(),
        );

        await tester.pumpWidget(
          MaterialApp(
            theme: AppTheme.build(
              ThemeFamily.values.first,
              Brightness.dark,
            ),
            home: Scaffold(
              body: Builder(
                builder: (context) {
                  return MediaQuery(
                    data: MediaQuery.of(context).copyWith(
                      disableAnimations: true,
                    ),
                    child: GraphPaintSurface(
                      layout: layout,
                      camera: const GraphCamera(
                        scale: 1,
                        offset: Offset(100, 100),
                      ),
                      colors: AppColors.of(context),
                      scaler: TextScaler.noScaling,
                      selectedId:
                          WorkspaceGraphFixture.selectedTaskId,
                      criticalOnly: false,
                      conservative: false,
                      reduceTransparency: false,
                      animation:
                          const AlwaysStoppedAnimation<double>(
                        1,
                      ),
                    ),
                  );
                },
              ),
            ),
          ),
        );

        await tester.pumpAndSettle();

        final flow = tester.widget<CustomPaint>(
          find.byKey(
            const ValueKey('project-map-flow'),
          ),
        );

        final painter = flow.painter! as GraphFlowPainter;

        expect(
          painter.animation.value,
          equals(0),
        );

        expect(
          tester.binding.hasScheduledFrame,
          isFalse,
        );

        expect(
          tester.takeException(),
          isNull,
        );

        await tester.pumpWidget(
          const SizedBox.shrink(),
        );
      },
    );
  });
}
