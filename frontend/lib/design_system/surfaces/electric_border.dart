import 'dart:math' as math;
import 'dart:ui' as ui;

import 'package:flutter/material.dart';

import '../motion/motion_policy.dart';
import '../theme/appearance.dart';

class ElectricBorder extends StatefulWidget {
  const ElectricBorder({
    super.key,
    required this.child,
    required this.borderRadius,
    this.enabled = true,
    this.color,
    this.duration = const Duration(milliseconds: 2200),
  });

  final Widget child;

  final BorderRadius borderRadius;

  final bool enabled;

  final Color? color;

  final Duration duration;

  @override
  State<ElectricBorder> createState() {
    return _ElectricBorderState();
  }
}

class _ElectricBorderState extends State<ElectricBorder>
    with SingleTickerProviderStateMixin, WidgetsBindingObserver {
  late final AnimationController _controller;

  bool _hovered = false;

  bool _pressed = false;

  bool _foreground = true;

  bool _motionAllowed = false;

  bool _visible = true;

  bool get _active {
    return widget.enabled &&
        _foreground &&
        _visible &&
        (_hovered || _pressed);
  }

  bool get _shouldAnimate {
    return _active &&
        _motionAllowed &&
        widget.duration > Duration.zero;
  }

  @override
  void initState() {
    super.initState();

    final lifecycle =
        WidgetsBinding.instance.lifecycleState;

    _foreground = lifecycle == null ||
        lifecycle == AppLifecycleState.resumed;

    _controller = AnimationController(
      vsync: this,
      duration: widget.duration,
    );

    WidgetsBinding.instance.addObserver(this);
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();

    _resolveMotion();
  }

  @override
  void didUpdateWidget(
    covariant ElectricBorder oldWidget,
  ) {
    super.didUpdateWidget(oldWidget);

    if (oldWidget.duration != widget.duration) {
      if (_controller.isAnimating) {
        _controller.stop(canceled: false);
      }

      _controller.duration = widget.duration;
    }

    if (!widget.enabled) {
      _pressed = false;
    }

    _synchronize();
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

      if (!foreground) {
        _hovered = false;
        _pressed = false;
      }

      _synchronize();
    });
  }

  void _resolveMotion() {
    final policy = MotionPolicy.of(context);

    _visible = TickerMode.of(context) &&
        ModalRoute.isCurrentOf(context) != false;

    _motionAllowed = policy.transitions;

    _synchronize();
  }

  void _synchronize() {
    if (_shouldAnimate) {
      if (!_controller.isAnimating) {
        _controller.repeat();
      }

      return;
    }

    if (_controller.isAnimating) {
      _controller.stop(canceled: false);
    }

    if (!_active && _controller.value != 0) {
      _controller.value = 0;
    }
  }

  void _setHovered(bool value) {
    if (!mounted || _hovered == value) {
      return;
    }

    setState(() {
      _hovered = value;

      _synchronize();
    });
  }

  void _setPressed(bool value) {
    if (!mounted || _pressed == value) {
      return;
    }

    if (value && !widget.enabled) {
      return;
    }

    setState(() {
      _pressed = value;

      _synchronize();
    });
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);

    _controller.dispose();

    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final dark =
        Theme.of(context).brightness == Brightness.dark;

    final reducedTransparency =
        AppearanceScope.settingsOf(context)
            .reduceTransparency;

    final color = widget.color ??
        (dark
            ? const Color(0xFFB5F58C)
            : const Color(0xFF43865A));

    return MouseRegion(
      onEnter: (_) => _setHovered(true),
      onExit: (_) => _setHovered(false),
      child: Listener(
        behavior: HitTestBehavior.deferToChild,
        onPointerDown: (_) => _setPressed(true),
        onPointerUp: (_) => _setPressed(false),
        onPointerCancel: (_) => _setPressed(false),
        child: Stack(
          fit: StackFit.passthrough,
          clipBehavior: Clip.none,
          children: [
            widget.child,

            if (_active)
              Positioned.fill(
                child: IgnorePointer(
                  child: RepaintBoundary(
                    child: CustomPaint(
                      key: const ValueKey(
                        'electric-border-painter',
                      ),
                      painter: _ElectricBorderPainter(
                        animation: _controller,
                        borderRadius: widget.borderRadius,
                        color: color,
                        dark: dark,
                        animated: _shouldAnimate,
                        reducedTransparency:
                            reducedTransparency,
                      ),
                      willChange: _shouldAnimate,
                    ),
                  ),
                ),
              ),
          ],
        ),
      ),
    );
  }
}

class _ElectricBorderPainter extends CustomPainter {
  _ElectricBorderPainter({
    required this.animation,
    required this.borderRadius,
    required this.color,
    required this.dark,
    required this.animated,
    required this.reducedTransparency,
  }) : super(
          repaint: animated ? animation : null,
        );

  final Animation<double> animation;

  final BorderRadius borderRadius;

  final Color color;

  final bool dark;

  final bool animated;

  final bool reducedTransparency;

  static const double _inset = 1.1;

  static const int _segments = 14;

  static const double _maximumTrailLength = 225;

  Size? _cachedSize;

  Path? _cachedPath;

  ui.PathMetric? _cachedMetric;

  final Paint _outlinePaint = Paint()
    ..style = PaintingStyle.stroke
    ..strokeJoin = StrokeJoin.round
    ..strokeCap = StrokeCap.round
    ..isAntiAlias = true;

  final Paint _trailPaint = Paint()
    ..style = PaintingStyle.stroke
    ..strokeJoin = StrokeJoin.round
    ..strokeCap = StrokeCap.round
    ..isAntiAlias = true;

  final Paint _glowPaint = Paint()
    ..style = PaintingStyle.stroke
    ..strokeJoin = StrokeJoin.round
    ..strokeCap = StrokeCap.round
    ..isAntiAlias = true;

  final Paint _haloPaint = Paint()
    ..style = PaintingStyle.fill
    ..isAntiAlias = true;

  final Paint _sparkPaint = Paint()
    ..style = PaintingStyle.fill
    ..isAntiAlias = true;

  bool _validSize(Size size) {
    return size.width.isFinite &&
        size.height.isFinite &&
        size.width > _inset * 2 &&
        size.height > _inset * 2;
  }

  void _preparePath(Size size) {
    if (_cachedSize == size) {
      return;
    }

    _cachedSize = size;

    _cachedPath = null;

    _cachedMetric = null;

    if (!_validSize(size)) {
      return;
    }

    final bounds = Offset.zero & size;

    final rounded = borderRadius
        .toRRect(bounds)
        .deflate(_inset)
        .scaleRadii();

    if (rounded.width <= 0 ||
        rounded.height <= 0) {
      return;
    }

    final path = Path()
      ..addRRect(rounded);

    final iterator = path
        .computeMetrics(
          forceClosed: true,
        )
        .iterator;

    if (!iterator.moveNext()) {
      return;
    }

    final metric = iterator.current;

    if (!metric.length.isFinite ||
        metric.length <= 0) {
      return;
    }

    _cachedPath = path;

    _cachedMetric = metric;
  }

  Path _extract(
    ui.PathMetric metric,
    double start,
    double length,
  ) {
    final total = metric.length;

    if (!total.isFinite ||
        total <= 0 ||
        !start.isFinite ||
        !length.isFinite ||
        length <= 0) {
      return Path();
    }

    final safeLength = math.min(
      length,
      total,
    );

    final normalized = start % total;

    final end = normalized + safeLength;

    if (end <= total) {
      return metric.extractPath(
        normalized,
        end,
      );
    }

    final path = metric.extractPath(
      normalized,
      total,
    );

    final remaining = (end - total)
        .clamp(0.0, total)
        .toDouble();

    if (remaining > 0) {
      path.addPath(
        metric.extractPath(
          0,
          remaining,
        ),
        Offset.zero,
      );
    }

    return path;
  }

  void _paintOutline(
    Canvas canvas,
    Path path,
  ) {
    _outlinePaint
      ..strokeWidth = dark ? 1.15 : 1.0
      ..color = color.withValues(
        alpha: animated
            ? (dark ? .30 : .25)
            : (dark ? .80 : .68),
      );

    canvas.drawPath(
      path,
      _outlinePaint,
    );
  }

  void _paintGlow(
    Canvas canvas,
    ui.PathMetric metric,
    double head,
    double trailLength,
  ) {
    if (reducedTransparency) {
      return;
    }

    final glowLength = trailLength * .72;

    final glowPath = _extract(
      metric,
      head - glowLength,
      glowLength,
    );

    _glowPaint
      ..strokeWidth = dark ? 4.0 : 3.0
      ..maskFilter = MaskFilter.blur(
        BlurStyle.normal,
        dark ? 3.0 : 2.2,
      )
      ..color = color.withValues(
        alpha: dark ? .52 : .32,
      );

    canvas.drawPath(
      glowPath,
      _glowPaint,
    );
  }

  void _paintTrail(
    Canvas canvas,
    ui.PathMetric metric,
    double head,
    double trailLength,
    Color coreColor,
  ) {
    final segmentLength =
        trailLength / _segments;

    if (segmentLength <= 0) {
      return;
    }

    for (var i = 0; i < _segments; i++) {
      final progress = (i + 1) / _segments;

      final strength = progress * progress;

      final start = head -
          trailLength +
          segmentLength * i;

      final segment = _extract(
        metric,
        start,
        segmentLength + .25,
      );

      final segmentColor = Color.lerp(
        color,
        coreColor,
        strength * .85,
      )!;

      final opacity = (.08 + strength * .92)
          .clamp(0.0, 1.0)
          .toDouble();

      _trailPaint
        ..strokeWidth = 1.0 + strength * .75
        ..color = segmentColor.withValues(
          alpha: opacity,
        );

      canvas.drawPath(
        segment,
        _trailPaint,
      );
    }
  }

  void _paintSpark(
    Canvas canvas,
    ui.PathMetric metric,
    double head,
    Color coreColor,
  ) {
    final perimeter = metric.length;

    if (perimeter <= 0) {
      return;
    }

    final tangent = metric.getTangentForOffset(
      head % perimeter,
    );

    if (tangent == null) {
      return;
    }

    final position = tangent.position;

    if (!position.dx.isFinite ||
        !position.dy.isFinite) {
      return;
    }

    if (!reducedTransparency) {
      _haloPaint
        ..color = color.withValues(
          alpha: dark ? .85 : .55,
        )
        ..maskFilter = const MaskFilter.blur(
          BlurStyle.normal,
          2.8,
        );

      canvas.drawCircle(
        position,
        dark ? 2.7 : 2.2,
        _haloPaint,
      );
    }

    _sparkPaint.color = coreColor;

    canvas.drawCircle(
      position,
      dark ? 1.55 : 1.25,
      _sparkPaint,
    );
  }

  @override
  void paint(Canvas canvas, Size size) {
    if (!_validSize(size)) {
      return;
    }

    _preparePath(size);

    final path = _cachedPath;

    final metric = _cachedMetric;

    if (path == null || metric == null) {
      return;
    }

    _paintOutline(
      canvas,
      path,
    );

    if (!animated) {
      return;
    }

    final perimeter = metric.length;

    if (!perimeter.isFinite ||
        perimeter <= 0) {
      return;
    }

    final phase = animation.value;

    if (!phase.isFinite) {
      return;
    }

    final head = phase * perimeter;

    final trailLength = math.min(
      perimeter * .34,
      _maximumTrailLength,
    );

    if (trailLength <= 0) {
      return;
    }

    final coreColor = dark
        ? const Color(0xFFEEFFE4)
        : const Color(0xFF338653);

    _paintGlow(
      canvas,
      metric,
      head,
      trailLength,
    );

    _paintTrail(
      canvas,
      metric,
      head,
      trailLength,
      coreColor,
    );

    _paintSpark(
      canvas,
      metric,
      head,
      coreColor,
    );
  }

  @override
  bool shouldRepaint(
    covariant _ElectricBorderPainter oldDelegate,
  ) {
    return oldDelegate.animation != animation ||
        oldDelegate.borderRadius != borderRadius ||
        oldDelegate.dark != dark ||
        oldDelegate.color != color ||
        oldDelegate.animated != animated ||
        oldDelegate.reducedTransparency !=
            reducedTransparency;
  }
}
