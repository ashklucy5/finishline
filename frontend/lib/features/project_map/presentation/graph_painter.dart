import 'dart:math' as math;

import 'package:flutter/material.dart';

import '../../../design_system/tokens/colors.dart';
import '../../../design_system/tokens/geometry.dart';
import '../../../design_system/tokens/glass.dart';
import '../../../design_system/tokens/graph.dart';
import '../../../design_system/tokens/typography.dart';
import '../domain/project_graph.dart';
import '../layout/graph_layout.dart';
import 'graph_text_cache.dart';

Color graphNodeColor(GraphTask task, AppColors colors) {
  return switch (task.state) {
    GraphNodeState.completed => colors.success,
    GraphNodeState.active => colors.accent,
    GraphNodeState.ready => colors.accent,
    GraphNodeState.blocked => colors.blocked,
    GraphNodeState.held => colors.warning,
    GraphNodeState.unavailable => colors.muted,
    GraphNodeState.uncertain => colors.warning,
  };
}

IconData graphNodeIcon(GraphTask task) {
  return switch (task.state) {
    GraphNodeState.completed => Icons.check_rounded,
    GraphNodeState.active => Icons.play_arrow_rounded,
    GraphNodeState.blocked => Icons.lock_outline,
    GraphNodeState.held => Icons.pause_rounded,
    GraphNodeState.unavailable => Icons.remove_circle_outline,
    GraphNodeState.uncertain => Icons.schedule_rounded,
    GraphNodeState.ready =>
      task.milestoneId != null ? Icons.flag_outlined : Icons.circle_outlined,
  };
}

class ProjectGraphPainter extends CustomPainter {
  ProjectGraphPainter({
    required this.layout,
    required this.camera,
    required this.colors,
    required this.scaler,
    required this.selectedId,
    required this.criticalOnly,
    required this.conservative,
    required this.reduceTransparency,
    required this.animation,
    this.previewPosition,
    this.textCache,
  }) : super(repaint: animation);

  final GraphLayout layout;
  final GraphCamera camera;
  final AppColors colors;
  final TextScaler scaler;
  final String? selectedId;
  final bool criticalOnly;
  final bool conservative;
  final bool reduceTransparency;
  final Animation<double> animation;
  final Offset? previewPosition;
  final GraphTextCache? textCache;

  double _radius(String id) {
    return (id == selectedId ? AppSize.graphSelectedNode : AppSize.graphNode) /
        2;
  }

  @override
  void paint(Canvas canvas, Size size) {
    if (size.isEmpty) {
      return;
    }

    final visible = camera
        .visibleBounds(size)
        .inflate(GraphMetrics.cullPadding);

    final detailed = camera.scale >= GraphMetrics.detailZoom;

    final glowEnabled = detailed && !conservative && !reduceTransparency;

    canvas.save();
    canvas.clipRect(Offset.zero & size);

    if (detailed && !conservative && !reduceTransparency) {
      _drawGrid(canvas, size);
    }

    canvas.translate(camera.offset.dx, camera.offset.dy);
    canvas.scale(camera.scale);

    for (final edge in layout.graph.edges) {
      if (criticalOnly && !edge.critical) {
        continue;
      }

      final start = layout.positions[edge.from]!;
      final end = layout.positions[edge.to]!;

      final edgeBounds = Rect.fromPoints(
        start,
        end,
      ).inflate(GraphMetrics.haloRadius);

      if (!edgeBounds.overlaps(visible)) {
        continue;
      }

      _drawEdge(canvas, edge, start, end, glowEnabled);
    }

    for (final task in layout.graph.nodes) {
      if (criticalOnly && !task.critical) {
        continue;
      }

      final position = layout.positions[task.id]!;

      if (!visible.contains(position)) {
        continue;
      }

      _drawNode(canvas, task, position, detailed, glowEnabled);
    }

    final preview = previewPosition;

    if (preview != null) {
      canvas.drawCircle(
        preview,
        AppSize.graphSelectedNode / 2,
        Paint()
          ..style = PaintingStyle.stroke
          ..strokeWidth = AppStroke.focus
          ..color = colors.focus,
      );
    }

    canvas.restore();
  }

  void _drawGrid(Canvas canvas, Size size) {
    // Screen-space grid density is bounded independently
    // of graph size. The grid moves with the camera.
    final step = GraphMetrics.gridSpacing;

    final paint = Paint()
      ..color = colors.muted.withValues(alpha: GraphMetrics.gridOpacity);

    for (var x = camera.offset.dx % step; x < size.width; x += step) {
      for (var y = camera.offset.dy % step; y < size.height; y += step) {
        canvas.drawCircle(Offset(x, y), GraphMetrics.gridDotRadius, paint);
      }
    }
  }

  void _drawEdge(
    Canvas canvas,
    GraphDependency edge,
    Offset source,
    Offset target,
    bool glowEnabled,
  ) {
    final delta = target - source;

    if (delta.distance <= _radius(edge.from) + _radius(edge.to)) {
      return;
    }

    final unit = delta / delta.distance;

    final start = source + unit * _radius(edge.from);
    final end = target - unit * _radius(edge.to);

    final horizontal =
        (end.dx - start.dx).abs() >= (end.dy - start.dy).abs() / 2;

    final controlA = horizontal
        ? Offset((start.dx + end.dx) / 2, start.dy)
        : Offset(start.dx, (start.dy + end.dy) / 2);

    final controlB = horizontal
        ? Offset((start.dx + end.dx) / 2, end.dy)
        : Offset(end.dx, (start.dy + end.dy) / 2);

    final path = Path()
      ..moveTo(start.dx, start.dy)
      ..cubicTo(
        controlA.dx,
        controlA.dy,
        controlB.dx,
        controlB.dy,
        end.dx,
        end.dy,
      );

    final selected = edge.from == selectedId || edge.to == selectedId;

    final illuminated = selected || (criticalOnly && edge.critical);

    final predecessor = layout.graph.tasksById[edge.from]!;

    final baseColor = illuminated
        ? colors.accent
        : predecessor.state == GraphNodeState.completed &&
              !edge.blocked &&
              edge.lagMinutes == 0
        ? colors.success
        : colors.blocked;

    final opacity = illuminated
        ? 1.0
        : selectedId != null
        ? GraphMetrics.dimmedPathOpacity
        : GraphMetrics.normalPathOpacity;

    final color = baseColor.withValues(alpha: opacity);

    if (illuminated && glowEnabled) {
      canvas.drawPath(
        path,
        Paint()
          ..color = baseColor.withValues(alpha: AppGlass.graphGlowOpacity)
          ..style = PaintingStyle.stroke
          ..strokeWidth = GraphMetrics.edgeGlowWidth
          ..maskFilter = const MaskFilter.blur(
            BlurStyle.normal,
            GraphMetrics.edgeGlowBlur,
          ),
      );
    }

    canvas.drawPath(
      path,
      Paint()
        ..style = PaintingStyle.stroke
        ..strokeCap = StrokeCap.round
        ..strokeWidth = illuminated ? AppStroke.focus : AppStroke.normal
        ..color = color,
    );

    if (illuminated && glowEnabled && animation.value < 1) {
      final metric = path.computeMetrics().first;

      final tangent = metric.getTangentForOffset(
        metric.length * animation.value,
      );

      if (tangent != null) {
        canvas.drawCircle(
          tangent.position,
          GraphMetrics.pathDotRadius,
          Paint()..color = colors.highlight,
        );
      }
    }

    if (camera.scale < GraphMetrics.iconZoom) {
      return;
    }

    final tangent = end - controlB;

    final direction = tangent.distance > 0 ? tangent / tangent.distance : unit;

    final normal = Offset(-direction.dy, direction.dx);

    final base = end - direction * GraphMetrics.arrowLength;

    final arrow = Path()
      ..moveTo(end.dx, end.dy)
      ..lineTo(
        (base + normal * GraphMetrics.arrowWidth).dx,
        (base + normal * GraphMetrics.arrowWidth).dy,
      )
      ..lineTo(
        (base - normal * GraphMetrics.arrowWidth).dx,
        (base - normal * GraphMetrics.arrowWidth).dy,
      )
      ..close();

    canvas.drawPath(arrow, Paint()..color = color);
  }

  void _drawNode(
    Canvas canvas,
    GraphTask task,
    Offset position,
    bool detailed,
    bool glowEnabled,
  ) {
    final selected = task.id == selectedId;
    final color = graphNodeColor(task, colors);
    final radius = _radius(task.id);

    if (selected && glowEnabled) {
      final pulse =
          math.sin(animation.value * math.pi) * GraphMetrics.haloPulseStrength;

      final halo = GraphMetrics.haloRadius * (1 + pulse);

      canvas.drawCircle(
        position,
        halo,
        Paint()
          ..shader = RadialGradient(
            colors: [
              colors.accent.withValues(alpha: AppGlass.controlOpacity),
              colors.accent.withValues(alpha: AppGlass.graphGlowOpacity),
              colors.accent.withValues(alpha: 0),
            ],
          ).createShader(Rect.fromCircle(center: position, radius: halo)),
      );
    }

    if (selected) {
      canvas.drawCircle(
        position,
        radius + AppSpace.xs,
        Paint()
          ..color = colors.focus.withValues(alpha: AppGlass.strongRimOpacity)
          ..style = PaintingStyle.stroke
          ..strokeWidth = AppStroke.hairline,
      );
    }

    final fillMix = selected
        ? AppGlass.graphGlowOpacity
        : AppGlass.controlOpacity;

    final fill = Paint()..color = Color.lerp(colors.panel, color, fillMix)!;

    if (detailed && !conservative && !reduceTransparency) {
      fill.shader = LinearGradient(
        begin: Alignment.topLeft,
        end: Alignment.bottomRight,
        colors: [
          Color.lerp(colors.panel, color, fillMix)!,
          selected
              ? Color.lerp(
                  colors.surface,
                  colors.tint,
                  AppGlass.reflectionOpacity,
                )!
              : colors.surface,
        ],
      ).createShader(Rect.fromCircle(center: position, radius: radius));
    }

    canvas.drawCircle(position, radius, fill);

    canvas.drawCircle(
      position,
      radius,
      Paint()
        ..style = PaintingStyle.stroke
        ..strokeWidth = selected ? AppStroke.focus : AppStroke.normal
        ..color = selected
            ? colors.focus
            : color.withValues(alpha: AppGlass.strongRimOpacity),
    );

    if (camera.scale >= GraphMetrics.iconZoom) {
      final icon = graphNodeIcon(task);

      _paintText(
        canvas,
        (
          text: String.fromCharCode(icon.codePoint),
          style: TextStyle(
            fontFamily: icon.fontFamily,
            package: icon.fontPackage,
            fontSize: AppSize.iconSmall,
            color: selected ? colors.focus : color,
          ),
          scaler: TextScaler.noScaling,
          alignment: TextAlign.start,
          maxLines: null,
          ellipsis: null,
          maxWidth: double.infinity,
        ),
        position,
        centerVertically: true,
      );
    }

    if (!detailed) {
      return;
    }

    _paintText(
      canvas,
      (
        text: task.title,
        style: AppTypography.caption.copyWith(
          fontSize: AppTypography.labelSize,
          color: selected ? colors.text : colors.muted,
          fontWeight: selected ? AppTypography.bold : AppTypography.regular,
        ),
        scaler: scaler,
        alignment: TextAlign.center,
        maxLines: 2,
        ellipsis: '…',
        maxWidth: GraphMetrics.labelWidth,
      ),
      Offset(position.dx, position.dy + radius + GraphMetrics.labelBelowNode),
      highlighted: selected,
    );
  }

  void _paintText(
    Canvas canvas,
    GraphTextSpec spec,
    Offset anchor, {
    bool centerVertically = false,
    bool highlighted = false,
  }) {
    final cache = textCache;

    final painter = cache?.obtain(spec) ?? GraphTextCache.createPainter(spec);

    try {
      final origin =
          anchor -
          Offset(painter.width / 2, centerVertically ? painter.height / 2 : 0);

      if (highlighted) {
        final rect = (origin & painter.size).inflate(
          GraphMetrics.selectedLabelPadding,
        );

        canvas.drawRRect(
          RRect.fromRectAndRadius(rect, const Radius.circular(AppRadius.small)),
          Paint()..color = colors.panel,
        );

        canvas.drawRRect(
          RRect.fromRectAndRadius(rect, const Radius.circular(AppRadius.small)),
          Paint()
            ..color = colors.focus.withValues(alpha: AppGlass.strongRimOpacity)
            ..style = PaintingStyle.stroke
            ..strokeWidth = AppStroke.hairline,
        );
      }

      painter.paint(canvas, origin);
    } finally {
      if (cache == null) {
        painter.dispose();
      }
    }
  }

  @override
  bool shouldRepaint(covariant ProjectGraphPainter oldDelegate) {
    return oldDelegate.layout != layout ||
        oldDelegate.camera != camera ||
        oldDelegate.colors != colors ||
        oldDelegate.scaler != scaler ||
        oldDelegate.selectedId != selectedId ||
        oldDelegate.criticalOnly != criticalOnly ||
        oldDelegate.conservative != conservative ||
        oldDelegate.reduceTransparency != reduceTransparency ||
        oldDelegate.previewPosition != previewPosition ||
        oldDelegate.animation != animation ||
        oldDelegate.textCache != textCache;
  }
}
