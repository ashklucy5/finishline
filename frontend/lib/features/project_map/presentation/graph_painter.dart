import 'dart:math' as math;
import 'dart:ui' as ui;

import 'package:flutter/material.dart';

import '../../../design_system/tokens/colors.dart';
import '../../../design_system/tokens/graph.dart';
import '../../../design_system/tokens/map_tokens.dart';
import '../../../design_system/tokens/typography.dart';
import '../domain/project_graph.dart';
import '../layout/graph_layout.dart';
import 'graph_text_cache.dart';
import 'map_trace.dart';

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

abstract final class GraphFlowPolicy {
  static bool eligible({
    required ProjectGraph graph,
    required GraphDependency edge,
    required String? selectedId,
    required bool criticalOnly,
  }) {
    if (selectedId == null ||
        edge.to != selectedId ||
        edge.from == edge.to) {
      return false;
    }

    if (criticalOnly && !edge.critical) {
      return false;
    }

    if (edge.type != 'finish_to_start' ||
        edge.blocked) {
      return false;
    }

    final source = graph.tasksById[edge.from];

    final target = graph.tasksById[edge.to];

    if (source == null || target == null) {
      return false;
    }

    if (criticalOnly &&
        (!source.critical || !target.critical)) {
      return false;
    }

    if (source.state != GraphNodeState.completed) {
      return false;
    }

    if (target.startBlocked ||
        target.timingUnverified) {
      return false;
    }

    return target.state == GraphNodeState.ready ||
        target.state == GraphNodeState.active;
  }

  static List<GraphDependency> connections({
    required GraphLayout layout,
    required String? selectedId,
    required bool criticalOnly,
  }) {
    if (selectedId == null) {
      return const [];
    }

    final result = <GraphDependency>[];

    final seen = <String>{};

    final trace = MapTrace.of(layout, selectedId, criticalOnly);
    for (final edge in trace.route) {
      if (!eligible(
        graph: layout.graph,
        edge: edge,
        selectedId: selectedId,
        criticalOnly: criticalOnly,
      )) {
        continue;
      }

      if (!seen.add(edge.from)) {
        continue;
      }

      if (!layout.positions.containsKey(edge.from) ||
          !layout.positions.containsKey(edge.to)) {
        continue;
      }

      result.add(edge);
    }

    return List.unmodifiable(result);
  }
}

class GraphConnectionPainter extends CustomPainter {
  GraphConnectionPainter({
    required this.layout,
    required this.camera,
    required this.dark,
    required this.selectedId,
    required this.criticalOnly,
    required this.conservative,
    required this.reduceTransparency,
    this.previewPosition,
  });

  final GraphLayout layout;

  final GraphCamera camera;

  final bool dark;

  final String? selectedId;

  final bool criticalOnly;

  final bool conservative;

  final bool reduceTransparency;

  final Offset? previewPosition;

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

    final glow = camera.scale >=
            GraphMetrics.detailZoom &&
        !conservative &&
        !reduceTransparency;

    canvas.save();

    canvas.clipRect(bounds);

    final trace = MapTrace.of(layout, selectedId, criticalOnly);
    final ordinary = Path();
    final hierarchy = Path();
    for (final pair in trace.children.entries) {
      final a = _position(pair.key);
      final b = _position(pair.value);
      if (a == null || b == null ||
          !visible.overlaps(Rect.fromPoints(a, b).inflate(1))) {
        continue;
      }
      final from = camera.toScreen(a);
      final to = camera.toScreen(b);
      final length = (to - from).distance;
      if (length < 1) continue;
      final steps = math.min(160, (length / 8).ceil());
      for (var i = 0; i < steps; i++) {
        final p = Offset.lerp(from, to, i / steps)!;
        final q = Offset.lerp(from, to, (i + .55) / steps)!;
        hierarchy..moveTo(p.dx, p.dy)..lineTo(q.dx, q.dy);
      }
    }
    canvas.drawPath(hierarchy, Paint()
      ..style = PaintingStyle.stroke
      ..strokeWidth = 1.4
      ..color = palette.completed.withValues(alpha: .75));

    final highlighted = <GraphDependency>[];

    final normalPaint = Paint()
      ..style = PaintingStyle.stroke
      ..strokeCap = StrokeCap.round
      ..strokeWidth = MapGeometry.connectionWidth
      ..isAntiAlias = true
      ..color = palette.connection.withValues(
        alpha: dark ? .43 : .49,
      );

    for (final edge in layout.graph.edges) {
      if (criticalOnly && !edge.critical) {
        continue;
      }

      final from = _position(edge.from);

      final to = _position(edge.to);

      if (from == null || to == null) {
        continue;
      }

      final edgeBounds = Rect.fromPoints(
        from,
        to,
      ).inflate(1);

      if (!visible.overlaps(edgeBounds)) {
        continue;
      }

      final relevant = trace.route.contains(edge) ||
          trace.finished.contains(edge) || trace.contributors.contains(edge);

      if (relevant) {
        highlighted.add(edge);

        continue;
      }

      final start = camera.toScreen(from);

      final end = camera.toScreen(to);

      ordinary
        ..moveTo(start.dx, start.dy)
        ..lineTo(end.dx, end.dy);
    }

    canvas.drawPath(
      ordinary,
      normalPaint,
    );

    for (final edge in highlighted) {
      _paintDependency(
        canvas,
        edge,
        glow,
        trace,
      );
    }

    canvas.restore();
  }

  void _paintDependency(
    Canvas canvas,
    GraphDependency edge,
    bool glow,
    MapTrace trace,
  ) {
    final from = _position(edge.from);

    final to = _position(edge.to);

    if (from == null || to == null) {
      return;
    }

    final start = camera.toScreen(from);

    final end = camera.toScreen(to);

    final distance = (end - start).distance;

    if (distance < .01 || !distance.isFinite) {
      return;
    }

    final onRoute = trace.route.contains(edge);
    final done = trace.finished.contains(edge);
    final sourceDone = layout.graph.tasksById[edge.from]?.state ==
        GraphNodeState.completed;
    final pathColor = palette.selected.withValues(alpha: onRoute ? 1 : .46);
    final startColor = done || sourceDone ? palette.completed : pathColor;
    final endColor = done ? palette.completed : pathColor;

    final shader = ui.Gradient.linear(
      start,
      end,
      [
        startColor,
        endColor,
      ],
    );

    if (glow && (onRoute || done)) {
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

      canvas.drawLine(
        start,
        end,
        glowPaint,
      );
    }

    final paint = Paint()
      ..style = PaintingStyle.stroke
      ..strokeCap = StrokeCap.round
      ..strokeWidth = onRoute ? MapGeometry.highlightedWidth : (done ? 2.1 : 1.35)
      ..shader = shader;

    canvas.drawLine(
      start,
      end,
      paint,
    );
  }

  @override
  bool shouldRepaint(
    covariant GraphConnectionPainter oldDelegate,
  ) {
    return oldDelegate.layout != layout ||
        oldDelegate.camera != camera ||
        oldDelegate.dark != dark ||
        oldDelegate.selectedId != selectedId ||
        oldDelegate.criticalOnly != criticalOnly ||
        oldDelegate.conservative != conservative ||
        oldDelegate.reduceTransparency !=
            reduceTransparency ||
        oldDelegate.previewPosition != previewPosition;
  }
}

class GraphFlowPainter extends CustomPainter {
  GraphFlowPainter({
    required this.layout,
    required this.camera,
    required this.dark,
    required this.connections,
    required this.animation,
  }) : super(repaint: animation);

  final GraphLayout layout;

  final GraphCamera camera;

  final bool dark;

  final List<GraphDependency> connections;

  final Animation<double> animation;

  MapPalette get palette {
    return dark
        ? MapPalette.dark
        : MapPalette.light;
  }

  @override
  void paint(Canvas canvas, Size size) {
    if (size.isEmpty ||
        !size.width.isFinite ||
        !size.height.isFinite ||
        connections.isEmpty ||
        camera.scale < GraphMetrics.detailZoom) {
      return;
    }

    final progress = animation.value;

    if (progress <= 0 || progress >= 1) {
      return;
    }

    final bounds = Offset.zero & size;

    canvas.save();

    canvas.clipRect(bounds);

    for (final edge in connections) {
      final from = layout.positions[edge.from];

      final to = layout.positions[edge.to];

      if (from == null || to == null) {
        continue;
      }

      final start = camera.toScreen(from);

      final end = camera.toScreen(to);

      if (!bounds.inflate(24).overlaps(
            Rect.fromPoints(start, end).inflate(1),
          )) {
        continue;
      }

      _paintFlow(
        canvas,
        start,
        end,
        progress,
      );
    }

    canvas.restore();
  }

  void _paintFlow(
    Canvas canvas,
    Offset start,
    Offset end,
    double progress,
  ) {
    final delta = end - start;

    final distance = delta.distance;

    if (!distance.isFinite || distance < 1) {
      return;
    }

    final direction = delta / distance;

    final sourceRadius =
        MapGeometry.nodeRadius * camera.scale;

    final targetRadius =
        MapGeometry.selectedRadius * camera.scale +
            MapGeometry.selectedRingGap *
                camera.scale.clamp(.7, 1.5);

    final source = start +
        direction * (sourceRadius + 2);

    final target = end -
        direction * (targetRadius + 2);

    final usableDistance = distance -
        sourceRadius -
        targetRadius -
        4;

    if (usableDistance < 26) {
      return;
    }

    final cycle = progress * 2;

    final phase = cycle - cycle.floorToDouble();

    if (phase >= .84) {
      return;
    }

    final t = (phase / .84)
        .clamp(0.0, 1.0)
        .toDouble();

    final fadeIn = (t / .12)
        .clamp(0.0, 1.0)
        .toDouble();

    final fadeOut = ((1 - t) / .15)
        .clamp(0.0, 1.0)
        .toDouble();

    final intensity = math.min(
      fadeIn,
      fadeOut,
    );

    if (intensity <= .001) {
      return;
    }

    final head = Offset.lerp(
      source,
      target,
      t,
    )!;

    final travelled = usableDistance * t;

    final trailLength = math.min(
      travelled,
      math.min(
        usableDistance * .38,
        62.0,
      ),
    );

    final tail = head - direction * trailLength;

    final energy = Color.lerp(
      palette.completed,
      palette.selected,
      t,
    )!;

    final core = dark
        ? const Color(0xFFF5FCFF)
        : const Color(0xFFFFFFFF);

    if (trailLength > 1) {
      final tailGlow = Paint()
        ..strokeCap = StrokeCap.round
        ..strokeWidth = dark ? 7.5 : 6.0
        ..shader = ui.Gradient.linear(
          tail,
          head,
          [
            energy.withValues(alpha: 0),
            energy.withValues(
              alpha: .14 * intensity,
            ),
            energy.withValues(
              alpha: .70 * intensity,
            ),
          ],
          const [
            0,
            .58,
            1,
          ],
        )
        ..maskFilter = const MaskFilter.blur(
          BlurStyle.normal,
          3,
        );

      canvas.drawLine(
        tail,
        head,
        tailGlow,
      );

      final trail = Paint()
        ..strokeCap = StrokeCap.round
        ..strokeWidth = 2.2
        ..shader = ui.Gradient.linear(
          tail,
          head,
          [
            energy.withValues(alpha: 0),
            energy.withValues(
              alpha: .62 * intensity,
            ),
            core.withValues(
              alpha: .98 * intensity,
            ),
          ],
          const [
            0,
            .66,
            1,
          ],
        );

      canvas.drawLine(
        tail,
        head,
        trail,
      );
    }

    final haloRadius = dark ? 12.0 : 10.0;

    final halo = Paint()
      ..shader = RadialGradient(
        colors: [
          core.withValues(
            alpha: .75 * intensity,
          ),
          energy.withValues(
            alpha: .65 * intensity,
          ),
          energy.withValues(alpha: 0),
        ],
        stops: const [
          0,
          .32,
          1,
        ],
      ).createShader(
        Rect.fromCircle(
          center: head,
          radius: haloRadius,
        ),
      );

    canvas.drawCircle(
      head,
      haloRadius,
      halo,
    );

    canvas.drawCircle(
      head,
      MapGeometry.pathLightRadius,
      Paint()
        ..color = core.withValues(
          alpha: intensity,
        ),
    );

    canvas.drawCircle(
      head,
      1.6,
      Paint()
        ..color = Colors.white.withValues(
          alpha: intensity,
        ),
    );
  }

  @override
  bool shouldRepaint(
    covariant GraphFlowPainter oldDelegate,
  ) {
    return oldDelegate.layout != layout ||
        oldDelegate.camera != camera ||
        oldDelegate.dark != dark ||
        oldDelegate.connections != connections ||
        oldDelegate.animation != animation;
  }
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
    this.nodesOnly = false,
  });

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

  final bool nodesOnly;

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

    if (!nodesOnly) {
      canvas.drawRect(
        bounds,
        Paint()..color = palette.canvas,
      );

      GraphConnectionPainter(
        layout: layout,
        camera: camera,
        dark: dark,
        selectedId: selectedId,
        criticalOnly: criticalOnly,
        conservative: conservative,
        reduceTransparency: reduceTransparency,
        previewPosition: previewPosition,
      ).paint(canvas, size);
    }

    final incoming = <String>{};

    final outgoing = <String>{};

    if (selectedId != null) {
      for (final edge in layout.graph.edges) {
        if (criticalOnly && !edge.critical) {
          continue;
        }

        if (edge.to == selectedId) {
          incoming.add(edge.from);
        }

        if (edge.from == selectedId) {
          outgoing.add(edge.to);
        }
      }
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

  void _paintNode(
    Canvas canvas,
    GraphTask task,
    Offset center, {
    required bool selected,
    required bool glow,
  }) {
    final radius = _radius(task.id);

    if (radius <= 0 || !radius.isFinite) {
      return;
    }

    final completed =
        task.state == GraphNodeState.completed;

    final active = task.state == GraphNodeState.active;

    final held =
        task.state == GraphNodeState.held;

    final accent = selected
        ? palette.selected
        : completed
        ? palette.completed
        : active
        ? palette.selected
        : held
        ? palette.warning
        : palette.nodeEdge;

    final highlighted = selected ||
        completed ||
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
    final trace = MapTrace.of(layout, selectedId, criticalOnly);
    final protectedLines = <(Offset, Offset)>[];
    for (final edge in {...trace.route, ...trace.finished}) {
      final a = camera.toScreen(_position(edge.from)!);
      final b = camera.toScreen(_position(edge.to)!);
      if (Rect.fromPoints(a, b).inflate(2).overlaps(Offset.zero & size)) {
        protectedLines.add((a, b));
      }
    }
    bool crosses(Rect box) {
      for (final (a, b) in protectedLines) {
        if (!Rect.fromPoints(a, b).inflate(1).overlaps(box)) continue;
        final delta = b - a;
        final relative = box.center - a;
        final perpendicular =
            (delta.dx * relative.dy - delta.dy * relative.dx).abs();
        if (perpendicular <=
            (delta.dx.abs() * box.height + delta.dy.abs() * box.width) / 2) {
          return true;
        }
      }
      return false;
    }

    final occupied = <Rect>[];

    final obstacles = <Rect>[];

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
      final point = _position(task.id);

      if (point == null) {
        continue;
      }

      final center = camera.toScreen(point);

      final selectedNode = task.id == selectedId;

      final extra = selectedNode
          ? MapGeometry.selectedRingGap *
              camera.scale.clamp(.7, 1.5)
          : 0.0;

      obstacles.add(
        Rect.fromCircle(
          center: center,
          radius: _radius(task.id) + extra + 2,
        ),
      );
    }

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

      final paddingX = chosen ? 12.0 : 5.0;

      final paddingY = chosen ? 7.0 : 3.0;

      final width = math.min(
        compact
            ? MapGeometry.compactLabelWidth
            : MapGeometry.labelMaximumWidth,
        math.max(
          1.0,
          size.width - paddingX * 2 - 8,
        ),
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

      try {
        final labelWidth =
            painter.width + paddingX * 2;

        final labelHeight =
            painter.height + paddingY * 2;

        if (labelWidth > size.width ||
            labelHeight > size.height) {
          continue;
        }

        final radius = _radius(task.id) +
            (chosen ? 12 : 7);

        final minimumX = labelWidth / 2;

        final maximumX = math.max(
          minimumX,
          size.width - labelWidth / 2,
        );

        final safeX = center.dx
            .clamp(minimumX, maximumX)
            .toDouble();

        final above = Offset(
          safeX,
          center.dy - radius - labelHeight / 2,
        );

        final below = Offset(
          safeX,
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
            ? compact || dark
                ? [above, below, right, left]
                : [right, above, below, left]
            : [below, above, right, left];

        Rect? placement;
        Rect? fallback;

        for (final candidate in candidates) {
          final rect = Rect.fromCenter(
            center: candidate,
            width: labelWidth,
            height: labelHeight,
          );

          if (rect.left < 0 ||
              rect.top < 0 ||
              rect.right > size.width ||
              rect.bottom > size.height) {
            continue;
          }

          if (occupied.any(
            (other) => other.inflate(3).overlaps(rect),
          )) {
            continue;
          }

          if (obstacles.any(
            (other) => other.overlaps(rect),
          )) {
            continue;
          }

          if (crosses(rect.inflate(2))) {
            fallback ??= rect;
            continue;
          }
          placement = rect;

          break;
        }

        placement ??= fallback;
        if (placement == null) {
          continue;
        }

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
      } finally {
        if (textCache == null) {
          painter.dispose();
        }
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
        oldDelegate.previewPosition != previewPosition ||
        oldDelegate.textCache != textCache ||
        oldDelegate.nodesOnly != nodesOnly;
  }
}
