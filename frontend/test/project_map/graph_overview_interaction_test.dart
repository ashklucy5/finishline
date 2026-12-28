import 'package:flutter/gestures.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import 'package:finishline/design_system/tokens/graph.dart';
import 'package:finishline/features/project_map/domain/project_graph.dart';
import 'package:finishline/features/project_map/presentation/graph_paint_surface.dart';

import 'project_map_test.dart' as fixtures;

void main() {
  testWidgets('selecting a node from overview restores readable zoom', (
    tester,
  ) async {
    tester.view.devicePixelRatio = 1;
    tester.view.physicalSize = const Size(390, 844);

    addTearDown(tester.view.resetDevicePixelRatio);
    addTearDown(tester.view.resetPhysicalSize);

    final gateway = fixtures.FakeProjectMapGateway(
      ProjectGraph.fromJson(
        fixtures.graphJson(
          nodes: [for (var i = 0; i < 24; i++) fixtures.taskJson('task-$i', i)],
          edges: [],
        ),
      ),
    );

    await tester.pumpWidget(fixtures.testApplication(gateway));

    await tester.pumpAndSettle();

    await tester.tap(find.text('Product launch'));

    await tester.pumpAndSettle();

    final surface = find.byType(GraphPaintSurface);

    expect(surface, findsOneWidget);

    expect(
      tester.widget<GraphPaintSurface>(surface).camera.scale,
      greaterThanOrEqualTo(GraphMetrics.initialDetailZoom),
    );

    await tester.tap(find.byTooltip('Fit graph'));

    await tester.pumpAndSettle();

    final overview = tester.widget<GraphPaintSurface>(surface);

    expect(overview.camera.scale, lessThan(GraphMetrics.initialDetailZoom));

    final point = overview.camera.toScreen(
      overview.layout.positions['task-12']!,
    );

    await tester.tapAt(tester.getTopLeft(surface) + point);

    await tester.pump(kDoubleTapTimeout);

    await tester.pumpAndSettle();

    final detailed = tester.widget<GraphPaintSurface>(surface);

    expect(
      detailed.camera.scale,
      greaterThanOrEqualTo(GraphMetrics.readableZoom),
    );

    expect(detailed.selectedId, 'task-12');

    expect(tester.takeException(), isNull);
  });
}
