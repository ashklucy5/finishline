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
  State<AmbientBackdrop> createState() {
    return _AmbientBackdropState();
  }
}

class _AmbientBackdropState extends State<AmbientBackdrop>
    with SingleTickerProviderStateMixin, WidgetsBindingObserver {
  late final AnimationController _controller;

  bool _foreground = true;

  bool _moving = false;

  bool _keyboardMoving = false;

  @override
  void initState() {
    super.initState();

    WidgetsBinding.instance.addObserver(this);

    final state = WidgetsBinding.instance.lifecycleState;

    _foreground =
        state == null || state == AppLifecycleState.resumed;

    _controller = AnimationController(
      vsync: this,
      duration: AppMotion.ambient,
    );
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();

    _resolvePolicy();
  }

  @override
  void didUpdateWidget(
    covariant AmbientBackdrop oldWidget,
  ) {
    super.didUpdateWidget(oldWidget);

    if (oldWidget.visible != widget.visible ||
        oldWidget.focused != widget.focused ||
        oldWidget.quality != widget.quality) {
      _resolvePolicy();
    }
  }

  @override
  void didChangeAppLifecycleState(
    AppLifecycleState state,
  ) {
    if (!mounted) {
      return;
    }

    final foreground =
        state == AppLifecycleState.resumed;

    if (_foreground == foreground) {
      return;
    }

    setState(() {
      _foreground = foreground;

      _resolvePolicy();
    });
  }

  void _resolvePolicy() {
    final policy = MotionPolicy.of(
      context,
      visible: widget.visible,
      focused: widget.focused,
      foreground: _foreground,
      quality: widget.quality,
    );

    final dark =
        Theme.of(context).brightness == Brightness.dark;

    _keyboardMoving =
        KeyboardMotionHost.isMovingOf(context);

    _moving = policy.ambient && dark;

    _synchronizeTicker();
  }

  void _synchronizeTicker() {
    final shouldAnimate =
        _moving && !_keyboardMoving && _foreground;

    if (shouldAnimate) {
      if (!_controller.isAnimating) {
        _controller.repeat();
      }

      return;
    }

    if (_controller.isAnimating) {
      _controller.stop(canceled: false);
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

    final dark =
        Theme.of(context).brightness == Brightness.dark;

    final settings =
        AppearanceScope.settingsOf(context);

    return Stack(
      fit: StackFit.expand,
      children: [
        Positioned.fill(
          child: IgnorePointer(
            child: RepaintBoundary(
              child: CustomPaint(
                painter: _AmbientPainter(
                  colors: colors,
                  dark: dark,
                  reducedTransparency:
                      settings.reduceTransparency,
                  animation: _controller,
                  moving: _moving,
                ),
                willChange: _moving &&
                    !_keyboardMoving &&
                    _foreground,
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
  _AmbientPainter({
    required this.colors,
    required this.dark,
    required this.reducedTransparency,
    required this.animation,
    required this.moving,
  }) : super(
          repaint: moving ? animation : null,
        );

  final AppColors colors;

  final bool dark;

  final bool reducedTransparency;

  final Animation<double> animation;

  final bool moving;

  static const Rect _reflectionArea =
      Rect.fromLTRB(-1, -1, 1, 1);

  static const List<double> _reflectionStops = [
    0,
    .52,
    1,
  ];

  @override
  void paint(Canvas canvas, Size size) {
    if (size.isEmpty) {
      return;
    }

    final bounds = Offset.zero & size;

    canvas.drawRect(
      bounds,
      Paint()..color = colors.canvas,
    );

    if (reducedTransparency || !dark) {
      return;
    }

    canvas.save();

    canvas.clipRect(bounds);

    final phase = moving ? animation.value : 0.0;

    final drift =
        math.sin(phase * math.pi * 2) *
            AppGlass.ambientTravel;

    final intensity = AppGlass.ambientStrength;

    _reflection(
      canvas,
      size,
      x: .23 + drift,
      y: .84,
      width: .42,
      height: .09,
      angle: -.12,
      color: colors.accent,
      strength: intensity,
    );

    _reflection(
      canvas,
      size,
      x: .77 - drift,
      y: .18,
      width: .39,
      height: .08,
      angle: -.28,
      color: colors.accent,
      strength: intensity * .65,
    );

    _reflection(
      canvas,
      size,
      x: .50,
      y: .98,
      width: .52,
      height: .045,
      angle: 0,
      color: colors.highlight,
      strength: intensity * .85,
    );

    _reflection(
      canvas,
      size,
      x: .09,
      y: .12,
      width: .22,
      height: .12,
      angle: -.25,
      color: colors.highlight,
      strength: intensity * .32,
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

    canvas.translate(
      size.width * x,
      size.height * y,
    );

    canvas.rotate(angle);

    canvas.scale(
      size.width * width,
      size.height * height,
    );

    final shader = RadialGradient(
      radius: .5,
      colors: [
        color.withValues(alpha: strength),
        color.withValues(alpha: strength * .25),
        color.withValues(alpha: 0),
      ],
      stops: _reflectionStops,
    ).createShader(_reflectionArea);

    canvas.drawRect(
      _reflectionArea,
      Paint()..shader = shader,
    );

    canvas.restore();
  }

  @override
  bool shouldRepaint(
    covariant _AmbientPainter oldDelegate,
  ) {
    return oldDelegate.colors != colors ||
        oldDelegate.dark != dark ||
        oldDelegate.reducedTransparency !=
            reducedTransparency ||
        oldDelegate.moving != moving ||
        oldDelegate.animation != animation;
  }
}
