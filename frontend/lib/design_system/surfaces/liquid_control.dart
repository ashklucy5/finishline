import 'package:flutter/gestures.dart' as gestures;
import 'package:flutter/material.dart';

import '../motion/motion_policy.dart';
import 'electric_border.dart';
import '../theme/appearance.dart';
import '../tokens/colors.dart';
import '../tokens/geometry.dart';
import '../tokens/glass.dart';
import '../tokens/motion.dart';

/// Decorative layer only. The child retains its native semantics,
/// keyboard focus, hit testing and callback.
class LiquidControl extends StatefulWidget {
  const LiquidControl({
    super.key,
    required this.child,
    this.enabled = true,
    this.emphasized = false,
    this.visible = true,
    this.radius = AppRadius.pill,
  });

  final Widget child;
  final bool enabled;
  final bool emphasized;
  final bool visible;
  final double radius;

  @override
  State<LiquidControl> createState() => _LiquidControlState();
}

class _LiquidControlState extends State<LiquidControl> {
  int? _pointer;
  bool _hovered = false;

  void _release(gestures.PointerEvent event) {
    if (_pointer == event.pointer) {
      setState(() => _pointer = null);
    }
  }

  @override
  void didUpdateWidget(covariant LiquidControl oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (!widget.enabled) _pointer = null;
  }

  @override
  Widget build(BuildContext context) {
    final colors = AppColors.of(context);
    final dark = Theme.of(context).brightness == Brightness.dark;
    final reduce = AppearanceScope.settingsOf(context).reduceTransparency;
    final policy = MotionPolicy.of(context);
    final pressed = widget.enabled && _pointer != null;
    final shown = widget.visible || (widget.enabled && _hovered);
    final radius = BorderRadius.circular(widget.radius);
    final factor = widget.emphasized ? AppGlass.focusReflection : 1.0;
    final edge = AppGlass.glassEdge * factor;
    final shadow = dark ? AppGlass.darkShadowAlpha : AppGlass.shadowAlpha;
    final base = dark ? colors.panel : colors.surface;
    final shine = colors.highlight.withValues(alpha: edge);
    final tint = Color.lerp(
      colors.tint,
      colors.accent,
      widget.emphasized || _hovered ? .18 : .06,
    )!.withValues(alpha: AppGlass.controlFill);

    final control = MouseRegion(
      onEnter: (_) => setState(() => _hovered = true),
      onExit: (_) => setState(() => _hovered = false),
      child: Listener(
        onPointerDown: (event) {
          if (widget.enabled && _pointer == null) {
            setState(() => _pointer = event.pointer);
          }
        },
        onPointerUp: _release,
        onPointerCancel: _release,
        child: AnimatedScale(
          scale: pressed && policy.transitions ? AppGlass.pressedScale : 1,
          duration: policy.duration(AppMotion.feedback),
          curve: AppMotion.standard,
          child: AnimatedContainer(
            duration: policy.duration(AppMotion.control),
            curve: AppMotion.standard,
            decoration: BoxDecoration(
              borderRadius: radius,
              color: !shown
                  ? Colors.transparent
                  : reduce
                  ? base
                  : base.withValues(alpha: AppGlass.controlFill),
              gradient: !shown || reduce || !widget.enabled
                  ? null
                  : LinearGradient(
                      begin: Alignment.topLeft,
                      end: Alignment.bottomRight,
                      colors: [
                        shine,
                        base.withValues(alpha: AppGlass.controlFill),
                        tint,
                        shine,
                      ],
                      stops: const [0, 0.43, 0.88, 1],
                    ),
              boxShadow: !shown || reduce || !widget.enabled || pressed
                  ? null
                  : [
                      BoxShadow(
                        blurRadius: AppGlass.shadowBlur,
                        offset: const Offset(0, AppGlass.shadowDrop),
                        color: Colors.black.withValues(alpha: shadow),
                      ),
                    ],
            ),
            child: CustomPaint(
              foregroundPainter: _LiquidEdge(
                radius: widget.radius,
                enabled: shown && widget.enabled && !reduce,
                strength: edge,
                color: dark ? colors.highlight : colors.blocked,
              ),
              child: widget.child,
            ),
          ),
        ),
      ),
    );
    final existing = context.findAncestorWidgetOfExactType<ElectricBorder>();

    if (existing != null) {
      return control;
    }

    return ElectricBorder(
      enabled: widget.enabled,
      borderRadius: radius,
      color: colors.accent,
      child: control,
    );
  }
}

class _LiquidEdge extends CustomPainter {
  const _LiquidEdge({
    required this.radius,
    required this.enabled,
    required this.strength,
    required this.color,
  });

  final double radius;
  final bool enabled;
  final double strength;
  final Color color;

  @override
  void paint(Canvas canvas, Size size) {
    if (!enabled || size.isEmpty) return;
    final rect = (Offset.zero & size).deflate(AppStroke.hairline / 2);
    if (rect.isEmpty) return;
    final rim = RRect.fromRectAndRadius(
      rect,
      Radius.circular(radius),
    ).scaleRadii();
    final pen = Paint()
      ..style = PaintingStyle.stroke
      ..strokeWidth = AppStroke.hairline
      ..shader = LinearGradient(
        begin: Alignment.topLeft,
        end: Alignment.bottomRight,
        colors: [
          color.withValues(alpha: strength),
          color.withValues(alpha: AppGlass.controlOpacity),
          color.withValues(alpha: strength),
        ],
      ).createShader(rect);
    canvas.drawRRect(rim, pen);
    if (rect.shortestSide <= AppGlass.edgeInset * 2) return;
    pen
      ..strokeWidth = AppStroke.normal
      ..shader = LinearGradient(
        begin: Alignment.topCenter,
        end: Alignment.bottomCenter,
        colors: [
          Colors.white.withValues(alpha: strength * 2),
          Colors.transparent,
          Colors.transparent,
          Colors.white.withValues(alpha: strength),
        ],
        stops: const [0, 0.24, 0.79, 1],
      ).createShader(rect);
    canvas.drawRRect(rim.deflate(AppGlass.edgeInset), pen);
  }

  @override
  bool shouldRepaint(_LiquidEdge oldDelegate) =>
      radius != oldDelegate.radius ||
      enabled != oldDelegate.enabled ||
      strength != oldDelegate.strength ||
      color != oldDelegate.color;
}
