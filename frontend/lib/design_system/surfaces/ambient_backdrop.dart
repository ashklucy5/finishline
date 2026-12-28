import 'dart:math' as math;

import 'package:flutter/material.dart';

import '../motion/keyboard_motion.dart';
import '../motion/motion_policy.dart';
import '../theme/appearance.dart';
import '../tokens/colors.dart';
import '../tokens/glass.dart';
import '../tokens/motion.dart';

class AmbientBackdrop extends StatefulWidget {
  const AmbientBackdrop({
    super.key,
    required this.child,
    this.visible = true,
    this.focused = false,
    this.quality = RenderQuality.standard,
  });

  final Widget child;

  final bool visible;

  final bool focused;

  final RenderQuality quality;

  @override
  State<AmbientBackdrop> createState() => _AmbientBackdropState();
}

class _AmbientBackdropState extends State<AmbientBackdrop>
    with SingleTickerProviderStateMixin, WidgetsBindingObserver {
  late final AnimationController _controller;

  bool _foreground = true;

  bool _moving = false;

  @override
  void initState() {
    super.initState();

    WidgetsBinding.instance.addObserver(this);

    final state = WidgetsBinding.instance.lifecycleState;

    _foreground = state == null || state == AppLifecycleState.resumed;

    _controller = AnimationController(vsync: this, duration: AppMotion.ambient);
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();

    _synchronize();
  }

  @override
  void didUpdateWidget(covariant AmbientBackdrop oldWidget) {
    super.didUpdateWidget(oldWidget);

    _synchronize();
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (!mounted) {
      return;
    }

    setState(() {
      _foreground = state == AppLifecycleState.resumed;

      _synchronize();
    });
  }

  void _synchronize() {
    final policy = MotionPolicy.of(
      context,

      visible: widget.visible,

      focused: widget.focused,

      foreground: _foreground,

      quality: widget.quality,
    );

    _moving = policy.ambient;

    // Suspend decorative movement during IME transitions,
    // retaining the current animation position.
    if (_moving && !KeyboardMotionHost.isMovingOf(context)) {
      if (!_controller.isAnimating) {
        _controller.repeat();
      }
    } else {
      _controller.stop();
    }
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);

    _controller.dispose();

    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final colors = AppColors.of(context);

    final dark = Theme.of(context).brightness == Brightness.dark;

    final settings = AppearanceScope.settingsOf(context);

    return Stack(
      fit: StackFit.expand,

      children: [
        Positioned.fill(
          child: IgnorePointer(
            child: RepaintBoundary(
              child: AnimatedBuilder(
                animation: _controller,

                builder: (context, _) {
                  return CustomPaint(
                    painter: _AmbientPainter(
                      colors: colors,

                      dark: dark,

                      reducedTransparency: settings.reduceTransparency,

                      phase: _moving ? _controller.value : 0,
                    ),
                  );
                },
              ),
            ),
          ),
        ),

        widget.child,
      ],
    );
  }
}

class _AmbientPainter extends CustomPainter {
  const _AmbientPainter({
    required this.colors,
    required this.dark,
    required this.reducedTransparency,
    required this.phase,
  });

  final AppColors colors;

  final bool dark;

  final bool reducedTransparency;

  final double phase;

  @override
  void paint(Canvas canvas, Size size) {
    if (size.isEmpty) {
      return;
    }

    final bounds = Offset.zero & size;

    canvas.drawRect(
      bounds,

      Paint()
        ..shader = LinearGradient(
          begin: Alignment.topLeft,
          end: Alignment.bottomRight,

          colors: [
            colors.canvas,

            Color.lerp(colors.canvas, colors.tint, dark ? 0.28 : 0.20)!,

            colors.canvas,
          ],

          stops: const [0, 0.56, 1],
        ).createShader(bounds),
    );

    if (reducedTransparency) {
      return;
    }

    canvas.save();

    canvas.clipRect(bounds);

    final drift = math.sin(phase * math.pi * 2) * AppGlass.ambientTravel;

    final intensity = dark
        ? AppGlass.ambientStrength
        : AppGlass.lightAmbientStrength;

    _reflection(
      canvas,
      size,

      x: 0.23 + drift,

      y: 0.84,

      width: 0.42,

      height: 0.09,

      angle: -0.12,

      color: colors.accent,

      strength: intensity,
    );

    _reflection(
      canvas,
      size,

      x: 0.77 - drift,

      y: 0.18,

      width: 0.39,

      height: 0.08,

      angle: -0.28,

      color: colors.accent,

      strength: intensity * 0.65,
    );

    _reflection(
      canvas,
      size,

      x: 0.50,

      y: 0.98,

      width: 0.52,

      height: 0.045,

      angle: 0,

      color: colors.highlight,

      strength: intensity * 0.85,
    );

    _reflection(
      canvas,
      size,

      x: 0.09,

      y: 0.12,

      width: 0.22,

      height: 0.12,

      angle: -0.25,

      color: colors.highlight,

      strength: intensity * 0.32,
    );

    canvas.restore();
  }

  void _reflection(
    Canvas canvas,
    Size size, {
    required double x,
    required double y,
    required double width,
    required double height,
    required double angle,
    required Color color,
    required double strength,
  }) {
    canvas.save();

    canvas.translate(size.width * x, size.height * y);

    canvas.rotate(angle);

    canvas.scale(size.width * width, size.height * height);

    const area = Rect.fromLTRB(-1, -1, 1, 1);

    final shader = RadialGradient(
      radius: 0.5,

      colors: [
        color.withValues(alpha: strength),

        color.withValues(alpha: strength * 0.25),

        color.withValues(alpha: 0),
      ],

      stops: const [0, 0.52, 1],
    ).createShader(area);

    canvas.drawRect(area, Paint()..shader = shader);

    canvas.restore();
  }

  @override
  bool shouldRepaint(covariant _AmbientPainter oldDelegate) {
    return colors != oldDelegate.colors ||
        dark != oldDelegate.dark ||
        phase != oldDelegate.phase ||
        reducedTransparency != oldDelegate.reducedTransparency;
  }
}
