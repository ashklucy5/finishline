import 'dart:math' as math;

import 'package:flutter/widgets.dart';

import '../../../design_system/tokens/graph.dart';
import '../domain/project_graph.dart';

@immutable
class GraphLayout {
  GraphLayout(ProjectGraph graph) : this._(graph, _positions(graph));

  GraphLayout._(this.graph, Map<String, Offset> positions)
    : positions = Map.unmodifiable(positions),
      bounds = _bounds(positions.values);

  final ProjectGraph graph;
  final Map<String, Offset> positions;
  final Rect bounds;

  static Map<String, Offset> _positions(ProjectGraph graph) {
    final layers = <int, List<GraphTask>>{};

    for (final task in graph.nodes) {
      layers.putIfAbsent(task.layer, () => []).add(task);
    }

    final result = <String, Offset>{};

    var widest = 1;

    for (final tasks in layers.values) {
      widest = math.max(widest, tasks.length);
    }

    for (final entry in layers.entries) {
      final tasks = entry.value..sort((a, b) => a.id.compareTo(b.id));

      final startingRow = (widest - tasks.length) / 2;

      for (var row = 0; row < tasks.length; row++) {
        final task = tasks[row];

        result[task.id] =
            task.savedPosition ??
            Offset(
              entry.key * GraphMetrics.columnSpacing,
              (startingRow + row) * GraphMetrics.rowSpacing,
            );
      }
    }

    return result;
  }

  static Rect _bounds(Iterable<Offset> positions) {
    if (positions.isEmpty) {
      return const Rect.fromLTWH(
        0,
        0,
        GraphMetrics.minimumCanvasHeight,
        GraphMetrics.minimumCanvasHeight,
      );
    }

    var left = double.infinity;
    var right = double.negativeInfinity;
    var top = double.infinity;
    var bottom = double.negativeInfinity;

    for (final position in positions) {
      left = math.min(left, position.dx);
      right = math.max(right, position.dx);
      top = math.min(top, position.dy);
      bottom = math.max(bottom, position.dy);
    }

    return Rect.fromLTRB(
      left,
      top,
      right,
      bottom,
    ).inflate(GraphMetrics.cullPadding);
  }

  String? hitTest(Offset point, {bool criticalOnly = false}) {
    String? closest;
    var distance = GraphMetrics.hitRadius;

    for (final entry in positions.entries) {
      if (criticalOnly && !graph.tasksById[entry.key]!.critical) {
        continue;
      }

      final candidate = (entry.value - point).distance;

      if (candidate <= distance) {
        distance = candidate;
        closest = entry.key;
      }
    }

    return closest;
  }

  bool canPlace(String id, Offset point) {
    if (!point.dx.isFinite ||
        !point.dy.isFinite ||
        point.dx.abs() > GraphMetrics.maximumSavedCoordinate ||
        point.dy.abs() > GraphMetrics.maximumSavedCoordinate) {
      return false;
    }

    return !positions.entries.any(
      (entry) =>
          entry.key != id &&
          (entry.value - point).distance < GraphMetrics.hitRadius * 2,
    );
  }
}

@immutable
class GraphCamera {
  const GraphCamera({required this.scale, required this.offset});

  final double scale;
  final Offset offset;

  factory GraphCamera.fit(Rect bounds, Size viewport) {
    final scale = math
        .min(
          viewport.width / math.max(bounds.width, 1),
          viewport.height / math.max(bounds.height, 1),
        )
        .clamp(GraphMetrics.minimumZoom, GraphMetrics.preferredZoom)
        .toDouble();

    return GraphCamera(
      scale: scale,
      offset: viewport.center(Offset.zero) - bounds.center * scale,
    );
  }

  Offset toScene(Offset screen) => (screen - offset) / scale;

  Offset toScreen(Offset scene) => scene * scale + offset;

  Rect visibleBounds(Size viewport) {
    return Rect.fromPoints(
      toScene(Offset.zero),
      toScene(viewport.bottomRight(Offset.zero)),
    );
  }

  GraphCamera pan(Offset delta) {
    return GraphCamera(scale: scale, offset: offset + delta);
  }

  GraphCamera zoomAt(double targetScale, Offset anchor) {
    final nextScale = targetScale
        .clamp(GraphMetrics.minimumZoom, GraphMetrics.maximumZoom)
        .toDouble();

    return GraphCamera(
      scale: nextScale,
      offset: anchor - toScene(anchor) * nextScale,
    );
  }

  GraphCamera centerOn(Offset point, Size viewport) {
    final nextScale = math.max(scale, GraphMetrics.preferredZoom);

    return GraphCamera(
      scale: nextScale,
      offset: viewport.center(Offset.zero) - point * nextScale,
    );
  }
}
