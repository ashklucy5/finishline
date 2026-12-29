import 'dart:math' as math;

import 'package:flutter/material.dart';

import '../../../design_system/tokens/colors.dart';
import '../../../design_system/tokens/graph.dart';
import '../../../design_system/tokens/map_tokens.dart';
import '../../../design_system/tokens/typography.dart';

import '../domain/project_graph.dart';
import '../layout/graph_layout.dart';

import 'graph_text_cache.dart';

Color graphNodeColor(
  GraphTask task,
  AppColors colors,
) {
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
    GraphNodeState.ready => task.milestoneId != null
        ? Icons.flag_outlined
        : Icons.circle_outlined,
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

  bool get dark {
    return colors.canvas.computeLuminance() < .35;
  }

  MapPalette get palette {
    return dark
        ? MapPalette.dark
        : MapPalette.light;
  }

  Offset? _position(String id) {
    if (id == selectedId && previewPosition != null) {
      return previewPosition;
    }

    return layout.positions[id];
  }

  bool _visibleTask(GraphTask task) {
    return !criticalOnly || task.critical;
  }

  double _radius(String id) {
    final base = id == selectedId
        ? MapGeometry.selectedRadius
        : MapGeometry.nodeRadius;

    return base * camera.scale;
  }

  @override
  void paint(Canvas canvas, Size size) {
    if (size.isEmpty ||
        !size.width.isFinite ||
        !size.height.isFinite) {
      return;
    }

    final bounds = Offset.zero & size;

    final visible = camera
        .visibleBounds(size)
        .inflate(GraphMetrics.cullPadding);

    final detailed =
        camera.scale >= GraphMetrics.detailZoom;

    final glow = detailed &&
        !conservative &&
        !reduceTransparency;

    canvas.save();

    canvas.clipRect(bounds);

    canvas.drawRect(
      bounds,
      Paint()..color = palette.canvas,
    );

    if (!reduceTransparency && !conservative) {
      _paintAtmosphere(
        canvas,
        size,
      );
    }

    final incoming = <String>{};

    final outgoing = <String>{};

    final highlighted = <GraphDependency>[];

    final normal = Paint()
      ..style = PaintingStyle.stroke
      ..strokeCap = StrokeCap.round
      ..strokeWidth = MapGeometry.connectionWidth
      ..isAntiAlias = true
      ..color = palette.connection.withValues(
        alpha: dark ? .43 : .49,
      );

    final ordinaryConnections = Path();

    for (final edge in layout.graph.edges) {
      if (criticalOnly && !edge.critical) {
        continue;
      }

      final from = _position(edge.from);

      final to = _position(edge.to);

      if (from == null || to == null) {
        continue;
      }

      final relevant = edge.from == selectedId ||
          edge.to == selectedId;

      if (edge.to == selectedId) {
        incoming.add(edge.from);
      }

      if (edge.from == selectedId) {
        outgoing.add(edge.to);
      }

      final edgeBounds = Rect.fromPoints(
        from,
        to,
      ).inflate(1);

      if (!visible.overlaps(edgeBounds)) {
        continue;
      }

      if (relevant || (criticalOnly && edge.critical)) {
        highlighted.add(edge);
        continue;
      }

      final start = camera.toScreen(from);

      final end = camera.toScreen(to);

      ordinaryConnections
        ..moveTo(start.dx, start.dy)
        ..lineTo(end.dx, end.dy);
    }

    canvas.drawPath(
      ordinaryConnections,
      normal,
    );

    for (final edge in highlighted) {
      _paintDependency(
        canvas,
        edge,
        glow,
      );
    }

    final visibleTasks = <GraphTask>[];

    GraphTask? selected;

    for (final task in layout.graph.nodes) {
      if (!_visibleTask(task)) {
        continue;
      }

      final position = _position(task.id);

      if (position == null ||
          !visible.contains(position)) {
        continue;
      }

      if (task.id == selectedId) {
        selected = task;
        continue;
      }

      visibleTasks.add(task);

      _paintNode(
        canvas,
        task,
        camera.toScreen(position),
        incoming: incoming.contains(task.id),
        outgoing: outgoing.contains(task.id),
        selected: false,
        glow: glow,
      );
    }

    if (selected != null) {
      final position = _position(selected.id);

      if (position != null) {
        _paintNode(
          canvas,
          selected,
          camera.toScreen(position),
          incoming: false,
          outgoing: false,
          selected: true,
          glow: glow,
        );
      }
    }

    if (detailed) {
      _paintLabels(
        canvas,
        size,
        visibleTasks,
        selected,
        incoming,
        outgoing,
      );
    }

    canvas.restore();
  }

  void _paintAtmosphere(
    Canvas canvas,
    Size size,
  ) {
    final bounds = Offset.zero & size;

    final center = Offset(
      size.width * .5,
      size.height * .48,
    );

    final radius = math.max(
      size.width,
      size.height,
    ) * .62;

    final paint = Paint()
      ..shader = RadialGradient(
        colors: [
          palette.selected.withValues(
            alpha: dark ? .035 : .025,
          ),
          palette.canvas.withValues(alpha: 0),
        ],
      ).createShader(
        Rect.fromCircle(
          center: center,
          radius: radius,
        ),
      );

    canvas.drawRect(bounds, paint);
  }

  void _paintDependency(
    Canvas canvas,
    GraphDependency edge,
    bool glow,
  ) {
    final from = _position(edge.from);

    final to = _position(edge.to);

    if (from == null || to == null) {
      return;
    }

    final start = camera.toScreen(from);

    final end = camera.toScreen(to);

    final delta = end - start;

    final distance = delta.distance;

    if (distance < .01 || !distance.isFinite) {
      return;
    }

    final incoming = edge.to == selectedId;

    final outgoing = edge.from == selectedId;

    final source = layout.graph.tasksById[edge.from];

    final completed =
        source?.state == GraphNodeState.completed;

    final startColor = completed || incoming
        ? palette.completed
        : palette.selected;

    final endColor = outgoing
        ? palette.downstream
        : palette.selected;

    final progress = animation.value
        .clamp(0.0, 1.0)
        .toDouble();

    final strength = .65 + progress * .35;

    final path = Path()
      ..moveTo(start.dx, start.dy)
      ..lineTo(end.dx, end.dy);

    final shader = LinearGradient(
      colors: [
        startColor.withValues(alpha: strength),
        endColor.withValues(alpha: strength),
      ],
    ).createShader(
      Rect.fromPoints(
        start,
        end,
      ).inflate(.5),
    );

    if (glow) {
      final glowPaint = Paint()
        ..style = PaintingStyle.stroke
        ..strokeCap = StrokeCap.round
        ..strokeWidth = MapGeometry.glowWidth
        ..color = endColor.withValues(
          alpha: dark ? .42 : .28,
        )
        ..maskFilter = const MaskFilter.blur(
          BlurStyle.normal,
          MapGeometry.glowBlur,
        );

      canvas.drawPath(path, glowPaint);
    }

    final paint = Paint()
      ..style = PaintingStyle.stroke
      ..strokeCap = StrokeCap.round
      ..strokeWidth = MapGeometry.highlightedWidth
      ..shader = shader;

    canvas.drawPath(path, paint);

    if (conservative ||
        camera.scale < GraphMetrics.detailZoom ||
        distance < 65) {
      return;
    }

    final position = Offset.lerp(
      start,
      end,
      .25 + progress * .25,
    )!;

    if (glow) {
      canvas.drawCircle(
        position,
        6,
        Paint()
          ..color = endColor.withValues(alpha: .64)
          ..maskFilter = const MaskFilter.blur(
            BlurStyle.normal,
            4,
          ),
      );
    }

    canvas.drawCircle(
      position,
      MapGeometry.pathLightRadius,
      Paint()
        ..color = dark
            ? const Color(0xFFFFF5FF)
            : Colors.white,
    );
  }

  void _paintNode(
    Canvas canvas,
    GraphTask task,
    Offset center, {
    required bool incoming,
    required bool outgoing,
    required bool selected,
    required bool glow,
  }) {
    final radius = _radius(task.id);

    if (radius <= 0 || !radius.isFinite) {
      return;
    }

    final completed =
        task.state == GraphNodeState.completed;

    final active =
        task.state == GraphNodeState.active;

    final held =
        task.state == GraphNodeState.held;

    final accent = selected
        ? palette.selected
        : completed || incoming
        ? palette.completed
        : outgoing
        ? palette.downstream
        : active
        ? palette.selected
        : held
        ? palette.warning
        : palette.nodeEdge;

    final highlighted = selected ||
        completed ||
        incoming ||
        outgoing ||
        active ||
        held;

    if (radius < 5 || conservative && radius < 10) {
      canvas.drawCircle(
        center,
        math.max(radius, 1.0),
        Paint()..color = accent,
      );

      return;
    }

    if (glow && highlighted) {
      final halo = Paint()
        ..color = accent.withValues(
          alpha: selected
              ? (dark ? .34 : .24)
              : (dark ? .18 : .13),
        )
        ..maskFilter = MaskFilter.blur(
          BlurStyle.normal,
          selected ? 10 : 5,
        );

      canvas.drawCircle(
        center,
        radius + (selected ? 5 : 2),
        halo,
      );
    }

    if (glow) {
      canvas.drawCircle(
        center + const Offset(0, 2),
        radius,
        Paint()
          ..color = palette.shadow
          ..maskFilter = const MaskFilter.blur(
            BlurStyle.normal,
            3,
          ),
      );
    }

    final fill = highlighted
        ? Color.lerp(
            palette.nodeCenter,
            accent,
            dark ? .22 : .19,
          )!
        : palette.nodeCenter;

    final rect = Rect.fromCircle(
      center: center,
      radius: radius,
    );

    final paint = Paint()
      ..isAntiAlias = true;

    if (reduceTransparency || conservative) {
      paint.color = fill;
    } else {
      paint.shader = RadialGradient(
        center: const Alignment(-.24, -.36),
        radius: .84,
        colors: [
          Color.lerp(
            fill,
            palette.nodeHighlight,
            dark ? .15 : .58,
          )!,
          fill,
          Color.lerp(
            fill,
            accent,
            dark ? .34 : .17,
          )!,
        ],
        stops: const [
          0,
          .64,
          1,
        ],
      ).createShader(rect);
    }

    canvas.drawCircle(
      center,
      radius,
      paint,
    );

    final rim = Paint()
      ..style = PaintingStyle.stroke
      ..strokeWidth = selected ? 1.65 : 1.05
      ..color = accent.withValues(
        alpha: selected ? 1 : .91,
      );

    canvas.drawCircle(
      center,
      radius,
      rim,
    );

    if (!reduceTransparency &&
        !conservative &&
        radius >= 10) {
      final reflection = Paint()
        ..style = PaintingStyle.stroke
        ..strokeCap = StrokeCap.round
        ..strokeWidth = 1.35
        ..color = palette.nodeHighlight.withValues(
          alpha: dark ? .52 : .80,
        );

      canvas.drawArc(
        rect.deflate(1.8),
        math.pi * 1.12,
        math.pi * .6,
        false,
        reflection,
      );
    }

    if (selected) {
      final ringRadius = radius +
          MapGeometry.selectedRingGap *
              camera.scale.clamp(.7, 1.5);

      final ring = Paint()
        ..style = PaintingStyle.stroke
        ..strokeWidth = 1.55
        ..color = palette.selected;

      canvas.drawCircle(
        center,
        ringRadius,
        ring,
      );
    }

    if (completed && radius >= 10) {
      final check = Path()
        ..moveTo(
          center.dx - radius * .32,
          center.dy,
        )
        ..lineTo(
          center.dx - radius * .08,
          center.dy + radius * .23,
        )
        ..lineTo(
          center.dx + radius * .34,
          center.dy - radius * .24,
        );

      canvas.drawPath(
        check,
        Paint()
          ..style = PaintingStyle.stroke
          ..strokeWidth = 2.1
          ..strokeCap = StrokeCap.round
          ..strokeJoin = StrokeJoin.round
          ..color = dark
              ? Colors.white
              : palette.completed,
      );
    }
  }

  void _paintLabels(
    Canvas canvas,
    Size size,
    List<GraphTask> tasks,
    GraphTask? selected,
    Set<String> incoming,
    Set<String> outgoing,
  ) {
    final occupied = <Rect>[];

    final bounds = Offset.zero & size;

    final compact = size.width < 650;

    final maximumLabels = conservative
        ? 18
        : compact
        ? 12
        : 34;

    final ordered = <GraphTask>[
      ?selected,

      ...tasks.where(
        (task) =>
            incoming.contains(task.id) ||
            outgoing.contains(task.id),
      ),

      ...tasks.where(
        (task) =>
            !incoming.contains(task.id) &&
            !outgoing.contains(task.id),
      ),
    ];

    for (final task in ordered) {
      if (occupied.length >= maximumLabels) {
        break;
      }

      final point = _position(task.id);

      if (point == null) {
        continue;
      }

      final center = camera.toScreen(point);

      if (!bounds.inflate(20).contains(center)) {
        continue;
      }

      final chosen = task.id == selectedId;

      final width = math.min(
        compact
            ? MapGeometry.compactLabelWidth
            : MapGeometry.labelMaximumWidth,
        math.max(36.0, size.width - 24),
      );

      final specification = (
        text: task.title,
        style: TextStyle(
          fontFamily: AppTypography.family,
          fontFamilyFallback: const [
            'Microsoft YaHei UI',
            'Microsoft YaHei',
            'Noto Sans CJK SC',
            'sans-serif',
          ],
          color: palette.text,
          fontSize: chosen
              ? (compact ? 15.0 : 17.0)
              : (compact ? 12.5 : 14.5),
          fontWeight: chosen
              ? FontWeight.w600
              : FontWeight.w500,
          height: 1.22,
        ),
        scaler: scaler,
        alignment: TextAlign.center,
        maxLines: 1,
        ellipsis: '…',
        maxWidth: width,
      );

      final painter = textCache?.obtain(
            specification,
          ) ??
          GraphTextCache.createPainter(
            specification,
          );

      final paddingX = chosen ? 12.0 : 5.0;

      final paddingY = chosen ? 7.0 : 3.0;

      final labelWidth = painter.width + paddingX * 2;

      final labelHeight = painter.height + paddingY * 2;

      final radius = _radius(task.id) +
          (chosen ? 12 : 7);

      final above = Offset(
        center.dx,
        center.dy - radius - labelHeight / 2,
      );

      final below = Offset(
        center.dx,
        center.dy + radius + labelHeight / 2,
      );

      final right = Offset(
        center.dx + radius + labelWidth / 2,
        center.dy,
      );

      final left = Offset(
        center.dx - radius - labelWidth / 2,
        center.dy,
      );

      final candidates = chosen
          ? dark
              ? [above, right, below, left]
              : [right, above, below, left]
          : [below, above, right, left];

      Rect? placement;

      for (final candidate in candidates) {
        final rect = Rect.fromCenter(
          center: candidate,
          width: labelWidth,
          height: labelHeight,
        );

        if (!bounds.contains(rect.topLeft) ||
            !bounds.contains(rect.bottomRight)) {
          continue;
        }

        if (occupied.any(
          (other) => other.inflate(3).overlaps(rect),
        )) {
          continue;
        }

        placement = rect;

        break;
      }

      if (placement == null && chosen) {
        final safeWidth = math.min(
          labelWidth,
          size.width,
        );

        final safeHeight = math.min(
          labelHeight,
          size.height,
        );

        placement = Rect.fromLTWH(
          (center.dx - safeWidth / 2)
              .clamp(
                0.0,
                math.max(0.0, size.width - safeWidth),
              )
              .toDouble(),
          (center.dy - radius - safeHeight)
              .clamp(
                0.0,
                math.max(0.0, size.height - safeHeight),
              )
              .toDouble(),
          safeWidth,
          safeHeight,
        );
      }

      if (placement != null) {
        occupied.add(placement);

        final rounded = RRect.fromRectAndRadius(
          placement,
          Radius.circular(chosen ? 20 : 7),
        );

        if (chosen) {
          if (!reduceTransparency) {
            canvas.drawRRect(
              rounded.shift(const Offset(0, 2)),
              Paint()
                ..color = palette.shadow
                ..maskFilter = const MaskFilter.blur(
                  BlurStyle.normal,
                  4,
                ),
            );
          }

          canvas.drawRRect(
            rounded,
            Paint()..color = palette.surface,
          );

          canvas.drawRRect(
            rounded,
            Paint()
              ..style = PaintingStyle.stroke
              ..strokeWidth = .95
              ..color = palette.edge,
          );
        } else {
          canvas.drawRRect(
            rounded,
            Paint()
              ..color = palette.canvas.withValues(
                alpha: reduceTransparency ? 1 : .85,
              ),
          );
        }

        painter.paint(
          canvas,
          Offset(
            placement.center.dx - painter.width / 2,
            placement.center.dy - painter.height / 2,
          ),
        );
      }

      if (textCache == null) {
        painter.dispose();
      }
    }
  }

  @override
  bool shouldRepaint(
    covariant ProjectGraphPainter oldDelegate,
  ) {
    return oldDelegate.layout != layout ||
        oldDelegate.camera != camera ||
        oldDelegate.colors != colors ||
        oldDelegate.scaler != scaler ||
        oldDelegate.selectedId != selectedId ||
        oldDelegate.criticalOnly != criticalOnly ||
        oldDelegate.conservative != conservative ||
        oldDelegate.reduceTransparency !=
            reduceTransparency ||
        oldDelegate.animation != animation ||
        oldDelegate.previewPosition != previewPosition ||
        oldDelegate.textCache != textCache;
  }
}
