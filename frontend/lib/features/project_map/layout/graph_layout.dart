import 'dart:math' as math;

import 'package:flutter/widgets.dart';

import '../../../design_system/tokens/graph.dart';
import '../../../design_system/tokens/geometry.dart';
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
    final occupied = <(int, int), List<Offset>>{};
    const clearance = AppSize.graphSelectedNode + AppSpace.xs;

    (int, int) cell(Offset point) =>
        ((point.dx / clearance).floor(), (point.dy / clearance).floor());

    void reserve(Offset point) {
      occupied.putIfAbsent(cell(point), () => []).add(point);
    }

    bool overlaps(Offset point) {
      final (x, y) = cell(point);

      for (var dx = -1; dx <= 1; dx++) {
        for (var dy = -1; dy <= 1; dy++) {
          final nearby = occupied[(x + dx, y + dy)];

          if (nearby != null &&
              nearby.any((other) => (other - point).distance < clearance)) {
            return true;
          }
        }
      }

      return false;
    }

    for (final task in graph.nodes) {
      final saved = task.savedPosition;

      if (saved != null) {
        reserve(saved);
      }
    }

    var widest = 1;

    for (final tasks in layers.values) {
      widest = math.max(widest, tasks.length);
    }

    // Order parallel nodes by the positions of their prerequisites.
    // This reduces crossing edges without altering dependency layers.
    final predecessors = <String, List<String>>{};

    for (final edge in graph.edges) {
      predecessors.putIfAbsent(edge.to, () => []).add(edge.from);
    }

    final layerNumbers = layers.keys.toList()..sort();

    for (final layer in layerNumbers) {
      final tasks = layers[layer]!;
      final desiredRows = <String, double>{};

      for (final task in tasks) {
        final parents = predecessors[task.id];

        if (parents == null || parents.isEmpty) {
          continue;
        }

        var sum = 0.0;
        var count = 0;

        for (final id in parents..sort()) {
          final point = result[id];

          if (point == null) {
            continue;
          }

          sum += point.dy;
          count++;
        }

        if (count > 0) {
          desiredRows[task.id] = sum / count;
        }
      }

      tasks.sort((a, b) {
        final aRow = desiredRows[a.id] ?? double.infinity;
        final bRow = desiredRows[b.id] ?? double.infinity;

        final order = aRow.compareTo(bRow);

        return order == 0 ? a.id.compareTo(b.id) : order;
      });

      final startingRow = (widest - tasks.length) / 2;
      var nextAutoY = double.negativeInfinity;

      for (var row = 0; row < tasks.length; row++) {
        final task = tasks[row];
        final saved = task.savedPosition;

        if (saved != null) {
          result[task.id] = saved;
          continue;
        }

        var point = Offset(
          layer * GraphMetrics.columnSpacing,
          math.max((startingRow + row) * GraphMetrics.rowSpacing, nextAutoY),
        );

        while (overlaps(point)) {
          point += const Offset(0, GraphMetrics.rowSpacing);
        }

        reserve(point);

        result[task.id] = point;
        nextAutoY = point.dy + GraphMetrics.rowSpacing;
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

  /// Screen-space touch targets remain usable at intermediate zoom.
  /// At overview scale prefer the nearest visible node.
  String? hitScreen(
    Offset screen,
    GraphCamera camera, {
    String? selectedId,
    bool criticalOnly = false,
  }) {
    String? closest;
    var best = double.infinity;

    for (final entry in positions.entries) {
      if (criticalOnly && !graph.tasksById[entry.key]!.critical) {
        continue;
      }

      final center = camera.toScreen(entry.value);

      final nodeRadius =
          (entry.key == selectedId
              ? AppSize.graphSelectedNode
              : AppSize.graphNode) /
          2 *
          camera.scale;

      final distance = (center - screen).distance;

      final touchRadius = math.max(nodeRadius, GraphMetrics.hitRadius);

      if (distance <= touchRadius && distance < best) {
        closest = entry.key;
        best = distance;
      }
    }

    if (closest != null || camera.scale < GraphMetrics.detailZoom) {
      return closest;
    }

    for (final entry in positions.entries) {
      if (criticalOnly && !graph.tasksById[entry.key]!.critical) {
        continue;
      }

      final center = camera.toScreen(entry.value);

      final radius =
          (entry.key == selectedId
              ? AppSize.graphSelectedNode
              : AppSize.graphNode) /
          2;

      final label = Rect.fromCenter(
        center:
            center +
            Offset(
              0,
              (radius +
                      GraphMetrics.labelBelowNode +
                      GraphMetrics.labelHitHeight / 2) *
                  camera.scale,
            ),
        width: GraphMetrics.labelWidth * camera.scale,
        height: GraphMetrics.labelHitHeight * camera.scale,
      );

      final distance = (label.center - screen).distance;

      if (label.contains(screen) && distance < best) {
        closest = entry.key;
        best = distance;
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
          (entry.value - point).distance <
              AppSize.graphSelectedNode + AppSpace.xs,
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

  factory GraphCamera.initial(
    GraphLayout layout,
    Size viewport,
    String? selectedId,
  ) {
    final overview = GraphCamera.fit(layout.bounds, viewport);

    if (layout.positions.isEmpty ||
        overview.scale >= GraphMetrics.initialDetailZoom) {
      return overview;
    }

    final position = layout.positions[selectedId] ?? layout.bounds.center;

    return GraphCamera(
      scale: GraphMetrics.readableZoom,
      offset:
          viewport.center(Offset.zero) - position * GraphMetrics.readableZoom,
    );
  }

  static GraphCamera interpolate(
    GraphCamera from,
    GraphCamera to,
    double progress,
  ) {
    return GraphCamera(
      scale: from.scale + (to.scale - from.scale) * progress,
      offset: Offset.lerp(from.offset, to.offset, progress)!,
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
    final nextScale = math.max(scale, GraphMetrics.readableZoom);

    return GraphCamera(
      scale: nextScale,
      offset: viewport.center(Offset.zero) - point * nextScale,
    );
  }
}
