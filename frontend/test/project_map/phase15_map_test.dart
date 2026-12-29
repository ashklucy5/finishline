import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/features/project_map/application/project_map_repository.dart';
import 'package:finishline/features/project_map/presentation/graph_paint_surface.dart';
import 'package:finishline/features/project_map/presentation/project_map_screen.dart';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/workspace_graph_fixture.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  const sizes = [
    Size(320, 640),
    Size(360, 640),
    Size(390, 844),
    Size(412, 915),
    Size(768, 1024),
    Size(900, 420),
    Size(1024, 768),
    Size(1440, 900),
    Size(1536, 864),
    Size(1920, 1080),
  ];

  for (final brightness in Brightness.values) {
    for (final family in ThemeFamily.values) {
      for (final size in sizes) {
        testWidgets(
          'Phase 15 ${family.name} '
          '${brightness.name} '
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

            final gateway = WorkspaceGraphGateway();

            await tester.pumpWidget(
              ProviderScope(
                overrides: [
                  projectMapGatewayProvider.overrideWithValue(
                    gateway,
                  ),
                ],
                child: MaterialApp(
                  theme: AppTheme.build(
                    family,
                    brightness,
                  ),
                  home: const Scaffold(
                    body: SafeArea(
                      child: ProjectMapScreen(),
                    ),
                  ),
                ),
              ),
            );

            await tester.pumpAndSettle();

            expect(
              find.text(
                WorkspaceGraphFixture.projectTitle,
              ),
              findsOneWidget,
            );

            await tester.tap(
              find.text(
                WorkspaceGraphFixture.projectTitle,
              ),
            );

            await tester.pumpAndSettle();

            expect(
              find.byKey(
                const ValueKey(
                  'project-graph-canvas',
                ),
              ),
              findsOneWidget,
            );

            expect(
              find.byKey(
                const ValueKey(
                  'map-project-selector',
                ),
              ),
              findsOneWidget,
            );

            expect(
              find.byKey(
                const ValueKey(
                  'map-task-dock',
                ),
              ),
              findsOneWidget,
            );

            final surface = tester.widget<GraphPaintSurface>(
              find.byType(GraphPaintSurface),
            );

            expect(
              surface.selectedId,
              WorkspaceGraphFixture.selectedTaskId,
            );

            expect(
              surface.layout.graph.nodes.length,
              10,
            );

            expect(
              surface.layout.graph.edges.length,
              11,
            );

            expect(
              surface.camera.scale.isFinite,
              isTrue,
            );

            expect(
              surface.camera.scale,
              greaterThan(0),
            );

            expect(
              gateway.positionWrites,
              0,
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
      }
    }
  }

  testWidgets(
    'Phase 15 continuous resize preserves graph state',
    (tester) async {
      tester.view.devicePixelRatio = 1;

      tester.view.physicalSize = const Size(
        1440,
        900,
      );

      addTearDown(
        tester.view.resetPhysicalSize,
      );

      addTearDown(
        tester.view.resetDevicePixelRatio,
      );

      final gateway = WorkspaceGraphGateway();

      await tester.pumpWidget(
        ProviderScope(
          overrides: [
            projectMapGatewayProvider.overrideWithValue(
              gateway,
            ),
          ],
          child: MaterialApp(
            theme: AppTheme.dark(
              ThemeFamily.champagneGold,
            ),
            home: const Scaffold(
              body: ProjectMapScreen(),
            ),
          ),
        ),
      );

      await tester.pumpAndSettle();

      await tester.tap(
        find.text(
          WorkspaceGraphFixture.projectTitle,
        ),
      );

      await tester.pumpAndSettle();

      final graphReads = gateway.graphReads;

      for (
        var width = 1440;
        width >= 320;
        width -= 16
      ) {
        tester.view.physicalSize = Size(
          width.toDouble(),
          800,
        );

        await tester.pump(
          const Duration(milliseconds: 16),
        );

        expect(
          tester.takeException(),
          isNull,
          reason: 'Resize failed at width $width',
        );
      }

      await tester.pumpAndSettle();

      final surface = tester.widget<GraphPaintSurface>(
        find.byType(GraphPaintSurface),
      );

      expect(
        surface.selectedId,
        WorkspaceGraphFixture.selectedTaskId,
      );

      expect(
        gateway.graphReads,
        graphReads,
      );

      expect(
        gateway.positionWrites,
        0,
      );

      await tester.pumpWidget(
        const SizedBox.shrink(),
      );
    },
  );

  testWidgets(
    'Phase 15 camera actions do not write to storage',
    (tester) async {
      tester.view.devicePixelRatio = 1;

      tester.view.physicalSize = const Size(
        1440,
        900,
      );

      addTearDown(
        tester.view.resetPhysicalSize,
      );

      addTearDown(
        tester.view.resetDevicePixelRatio,
      );

      final gateway = WorkspaceGraphGateway();

      await tester.pumpWidget(
        ProviderScope(
          overrides: [
            projectMapGatewayProvider.overrideWithValue(
              gateway,
            ),
          ],
          child: MaterialApp(
            theme: AppTheme.light(
              ThemeFamily.champagneGold,
            ),
            home: const Scaffold(
              body: ProjectMapScreen(),
            ),
          ),
        ),
      );

      await tester.pumpAndSettle();

      await tester.tap(
        find.text(
          WorkspaceGraphFixture.projectTitle,
        ),
      );

      await tester.pumpAndSettle();

      for (final action in [
        'Zoom in',
        'Zoom out',
        'Fit graph',
        'Center selected task',
      ]) {
        await tester.tap(
          find.byTooltip(action),
        );

        await tester.pumpAndSettle();

        expect(
          tester.takeException(),
          isNull,
          reason: action,
        );
      }

      expect(gateway.positionWrites, 0);

      await tester.pumpWidget(
        const SizedBox.shrink(),
      );
    },
  );
}
