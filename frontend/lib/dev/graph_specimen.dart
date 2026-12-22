import 'dart:math' as math;

import 'package:flutter/material.dart';

import '../design_system/tokens/colors.dart';
import '../design_system/tokens/geometry.dart';
import '../design_system/tokens/glass.dart';
import '../design_system/tokens/typography.dart';

class GraphSpecimen extends StatelessWidget {
  const GraphSpecimen({super.key});

  @override
  Widget build(BuildContext context) {
    final colors = AppColors.of(context);
    final scaler = MediaQuery.textScalerOf(context);

    final scale = math.max(
      1.0,
      scaler.scale(AppTypography.captionSize) / AppTypography.captionSize,
    );

    return LayoutBuilder(
      builder: (context, constraints) {
        final width = math.max(
          constraints.maxWidth,
          AppSize.graphSpecimenWidth * scale,
        );

        return Semantics(
          image: true,
          label:
              'Example project dependency graph. '
              'Brief and research completed. '
              'Design selected and ready to start. '
              'Development, review and release follow.',
          child: SingleChildScrollView(
            scrollDirection: Axis.horizontal,
            child: RepaintBoundary(
              child: SizedBox(
                width: width,
                height: AppSize.graphSpecimenHeight * scale,
                child: CustomPaint(
                  painter: _GraphSpecimenPainter(
                    colors: colors,
                    scaler: scaler,
                  ),
                ),
              ),
            ),
          ),
        );
      },
    );
  }
}

enum _NodeState { complete, ready, selected, pending, blocked }

class _SpecimenNode {
  const _SpecimenNode(this.label, this.position, this.icon, this.state);

  final String label;
  final Offset position;
  final IconData icon;
  final _NodeState state;

  double get radius {
    return (state == _NodeState.selected
            ? AppSize.graphSelectedNode
            : AppSize.graphNode) /
        2;
  }
}

class _GraphSpecimenPainter extends CustomPainter {
  const _GraphSpecimenPainter({required this.colors, required this.scaler});

  final AppColors colors;
  final TextScaler scaler;

  static const _nodes = [
    _SpecimenNode(
      'Brief',
      Offset(0.07, 0.54),
      Icons.check_rounded,
      _NodeState.complete,
    ),
    _SpecimenNode(
      'Research',
      Offset(0.21, 0.54),
      Icons.check_rounded,
      _NodeState.complete,
    ),
    _SpecimenNode(
      'Requirements',
      Offset(0.35, 0.54),
      Icons.circle_outlined,
      _NodeState.ready,
    ),
    _SpecimenNode(
      'Design',
      Offset(0.49, 0.54),
      Icons.draw_outlined,
      _NodeState.selected,
    ),
    _SpecimenNode(
      'Development',
      Offset(0.65, 0.29),
      Icons.code_rounded,
      _NodeState.pending,
    ),
    _SpecimenNode(
      'Review',
      Offset(0.79, 0.54),
      Icons.lock_outline,
      _NodeState.blocked,
    ),
    _SpecimenNode(
      'Release',
      Offset(0.93, 0.54),
      Icons.lock_outline,
      _NodeState.blocked,
    ),
  ];

  Offset _position(_SpecimenNode node, Size size) {
    return Offset(
      node.position.dx * size.width,
      node.position.dy * size.height,
    );
  }

  @override
  void paint(Canvas canvas, Size size) {
    if (size.isEmpty) return;

    _edge(canvas, size, 0, 1, colors.success);
    _edge(canvas, size, 1, 2, colors.success);

    _edge(canvas, size, 2, 3, colors.accent, illuminated: true);

    _edge(canvas, size, 3, 4, colors.accent, illuminated: true);

    _edge(canvas, size, 4, 5, colors.blocked);

    _edge(canvas, size, 2, 5, colors.blocked, lowerCurve: true);

    _edge(canvas, size, 5, 6, colors.blocked);

    for (final node in _nodes) {
      _drawNode(canvas, size, node);
    }
  }

  void _edge(
    Canvas canvas,
    Size size,
    int from,
    int to,
    Color color, {
    bool illuminated = false,
    bool lowerCurve = false,
  }) {
    final source = _nodes[from];
    final target = _nodes[to];

    final start = _position(source, size) + Offset(source.radius, 0);

    final end = _position(target, size) - Offset(target.radius, 0);

    final middleX = (start.dx + end.dx) / 2;

    final path = Path()..moveTo(start.dx, start.dy);

    if (lowerCurve) {
      final lowerY = size.height * 0.94;

      path.cubicTo(start.dx, lowerY, end.dx, lowerY, end.dx, end.dy);
    } else {
      path.cubicTo(middleX, start.dy, middleX, end.dy, end.dx, end.dy);
    }

    if (illuminated) {
      canvas.drawPath(
        path,
        Paint()
          ..color = color.withValues(alpha: AppGlass.graphGlowOpacity)
          ..style = PaintingStyle.stroke
          ..strokeWidth = AppStroke.focus * 3
          ..maskFilter = const MaskFilter.blur(
            BlurStyle.normal,
            AppStroke.focus * 2,
          ),
      );
    }

    final edgeColor = illuminated
        ? color
        : color.withValues(alpha: AppGlass.graphMutedOpacity * 1.6);

    canvas.drawPath(
      path,
      Paint()
        ..color = edgeColor
        ..strokeWidth = illuminated ? AppStroke.focus : AppStroke.normal
        ..style = PaintingStyle.stroke
        ..strokeCap = StrokeCap.round,
    );

    final metrics = path.computeMetrics().toList();

    if (metrics.isEmpty) return;

    final metric = metrics.first;
    final direction = metric.getTangentForOffset(metric.length);

    if (direction == null) return;

    final unit = direction.vector / direction.vector.distance;

    final normal = Offset(-unit.dy, unit.dx);
    final tip = direction.position;

    final base = tip - unit * AppSpace.xs;

    final arrow = Path()
      ..moveTo(tip.dx, tip.dy)
      ..lineTo(
        (base + normal * AppSpace.xxs).dx,
        (base + normal * AppSpace.xxs).dy,
      )
      ..lineTo(
        (base - normal * AppSpace.xxs).dx,
        (base - normal * AppSpace.xxs).dy,
      )
      ..close();

    canvas.drawPath(arrow, Paint()..color = edgeColor);
  }

  void _drawNode(Canvas canvas, Size size, _SpecimenNode node) {
    final center = _position(node, size);
    final radius = node.radius;

    final color = switch (node.state) {
      _NodeState.complete => colors.success,
      _NodeState.ready => colors.accent,
      _NodeState.selected => colors.focus,
      _NodeState.pending => colors.muted,
      _NodeState.blocked => colors.blocked,
    };

    final selected = node.state == _NodeState.selected;

    if (selected) {
      final haloRadius = radius + AppSpace.lg;

      canvas.drawCircle(
        center,
        haloRadius,
        Paint()
          ..shader = RadialGradient(
            colors: [
              color.withValues(alpha: AppGlass.controlOpacity),
              color.withValues(alpha: AppGlass.graphGlowOpacity),
              color.withValues(alpha: 0),
            ],
            stops: const [0, 0.52, 1],
          ).createShader(Rect.fromCircle(center: center, radius: haloRadius)),
      );

      canvas.drawCircle(
        center,
        radius + AppSpace.xs,
        Paint()
          ..color = color.withValues(alpha: AppGlass.rimOpacity)
          ..style = PaintingStyle.stroke
          ..strokeWidth = AppStroke.hairline,
      );
    }

    final nodeRect = Rect.fromCircle(center: center, radius: radius);

    canvas.drawCircle(
      center,
      radius,
      Paint()
        ..shader = LinearGradient(
          begin: Alignment.topLeft,
          end: Alignment.bottomRight,
          colors: [
            Color.lerp(colors.panel, color, AppGlass.controlOpacity)!,
            colors.surface,
          ],
        ).createShader(nodeRect),
    );

    canvas.drawCircle(
      center,
      radius,
      Paint()
        ..color = color.withValues(
          alpha: selected ? 1 : AppGlass.strongRimOpacity,
        )
        ..style = PaintingStyle.stroke
        ..strokeWidth = selected ? AppStroke.focus : AppStroke.normal,
    );

    _drawIcon(canvas, center, node.icon, color);

    final labelWidth = size.width * 0.14;

    final label = TextPainter(
      text: TextSpan(
        text: node.label,
        style: AppTypography.caption.copyWith(
          color: selected ? colors.text : colors.muted,
          fontWeight: selected ? AppTypography.bold : AppTypography.regular,
        ),
      ),
      textDirection: TextDirection.ltr,
      textAlign: TextAlign.center,
      textScaler: scaler,
      maxLines: 2,
      ellipsis: '…',
    )..layout(maxWidth: labelWidth);

    label.paint(
      canvas,
      Offset(center.dx - label.width / 2, center.dy + radius + AppSpace.xs),
    );

    label.dispose();
  }

  void _drawIcon(Canvas canvas, Offset center, IconData icon, Color color) {
    final painter = TextPainter(
      text: TextSpan(
        text: String.fromCharCode(icon.codePoint),
        style: TextStyle(
          fontFamily: icon.fontFamily,
          package: icon.fontPackage,
          color: color,
          fontSize: AppSize.iconSmall,
        ),
      ),
      textDirection: TextDirection.ltr,
    )..layout();

    painter.paint(
      canvas,
      center - Offset(painter.width / 2, painter.height / 2),
    );

    painter.dispose();
  }

  @override
  bool shouldRepaint(covariant _GraphSpecimenPainter oldDelegate) {
    return colors != oldDelegate.colors || scaler != oldDelegate.scaler;
  }
}
