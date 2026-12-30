import 'dart:async';
import 'dart:math' as math;

import 'package:flutter/material.dart';

import '../../../design_system/theme/appearance.dart';
import '../../../design_system/tokens/workspace_colors.dart';

import '../application/focus_controller.dart';
import '../domain/execution_data.dart';

import 'focus_strings.dart';

@immutable
class FocusTimerValue {
  const FocusTimerValue({
    required this.text,
    required this.progress,
    required this.overtime,
    required this.untimed,
  });

  final String text;
  final double progress;
  final bool overtime;
  final bool untimed;

  factory FocusTimerValue.calculate({
    required Duration effort,
    required int? plannedMinutes,
    required bool active,
  }) {
    final elapsed = effort.isNegative
        ? Duration.zero
        : effort;

    if (plannedMinutes == null || plannedMinutes <= 0) {
      return FocusTimerValue(
        text: executionClock(elapsed),
        progress: 0,
        overtime: false,
        untimed: true,
      );
    }

    final planned = Duration(
      minutes: plannedMinutes,
    );

    final difference =
        planned.inMilliseconds - elapsed.inMilliseconds;

    final overtime = active && difference < 0;

    final displayed = difference > 0
        ? Duration(
            seconds: (difference / 1000).ceil(),
          )
        : Duration(
            milliseconds: difference.abs(),
          );

    final remainingFraction = (
      difference / planned.inMilliseconds
    ).clamp(0.0, 1.0).toDouble();

    return FocusTimerValue(
      text: overtime
          ? '+${executionClock(displayed)}'
          : executionClock(displayed),
      progress: overtime ? 1 : remainingFraction,
      overtime: overtime,
      untimed: false,
    );
  }
}

class FocusTimer extends StatefulWidget {
  const FocusTimer({
    super.key,
    required this.controller,
    required this.diameter,
    required this.plannedMinutes,
    this.onConfigure,
  });

  final FocusController controller;
  final double diameter;
  final int? plannedMinutes;
  final VoidCallback? onConfigure;

  @override
  State<FocusTimer> createState() => _FocusTimerState();
}

class _FocusTimerState extends State<FocusTimer> {
  Timer? _timer;

  bool _visible = false;

  @override
  void initState() {
    super.initState();

    widget.controller.addListener(_controllerChanged);
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();

    _visible = TickerMode.of(context) &&
        ModalRoute.isCurrentOf(context) != false;

    _synchronize();
  }

  @override
  void didUpdateWidget(covariant FocusTimer oldWidget) {
    super.didUpdateWidget(oldWidget);

    if (oldWidget.controller != widget.controller) {
      oldWidget.controller.removeListener(_controllerChanged);

      widget.controller.addListener(_controllerChanged);
    }

    _synchronize();
  }

  bool get _running {
    final controller = widget.controller;

    return _visible &&
        controller.foreground &&
        controller.ownsLease &&
        controller.session?.status ==
            FocusSessionStatus.running;
  }

  void _controllerChanged() {
    if (!mounted) {
      return;
    }

    _synchronize();

    setState(() {});
  }

  void _synchronize() {
    if (!_running) {
      _timer?.cancel();
      _timer = null;

      return;
    }

    _timer ??= Timer.periodic(
      ExecutionLimits.displayRefresh,
      (_) {
        if (!mounted) {
          return;
        }

        if (!_running) {
          _timer?.cancel();
          _timer = null;
        }

        setState(() {});
      },
    );
  }

  @override
  void dispose() {
    _timer?.cancel();

    widget.controller.removeListener(_controllerChanged);

    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final controller = widget.controller;
    final session = controller.session;

    final dark = Theme.of(context).brightness ==
        Brightness.dark;

    final colors = WorkspaceColors.of(context);

    final strings = FocusStrings.of(context);

    final solid = AppearanceScope.settingsOf(
      context,
    ).reduceTransparency;

    final diameter = widget.diameter;

    final value = FocusTimerValue.calculate(
      effort: controller.displayedEffort,
      plannedMinutes: session == null
          ? widget.plannedMinutes
          : session.plannedMinutes,
      active: session != null,
    );

    final paused =
        session?.status == FocusSessionStatus.paused;

    final status = paused
        ? strings.paused
        : value.overtime
            ? strings.overtime
            : value.untimed
                ? strings.elapsed
                : strings.remaining;

    final textColor = dark
        ? const Color(0xFFF3F4F6)
        : const Color(0xFF242326);

    return RepaintBoundary(
      key: const ValueKey('focus-timer-boundary'),
      child: Semantics(
        container: true,
        label: status,
        value: value.text,
        button: widget.onConfigure != null,
        onTap: widget.onConfigure,
        excludeSemantics: true,
        child: SizedBox.square(
          key: const ValueKey('focus-timer'),
          dimension: diameter,
          child: DecoratedBox(
            decoration: BoxDecoration(
              shape: BoxShape.circle,
              boxShadow: dark || solid
                  ? const []
                  : [
                      BoxShadow(
                        color: const Color(0xFF263448)
                            .withValues(alpha: .085),
                        blurRadius: diameter * .045,
                        offset: Offset(
                          0,
                          diameter * .022,
                        ),
                      ),
                    ],
            ),
            child: CustomPaint(
              painter: FocusRingPainter(
                progress: value.progress,
                dark: dark,
                paused: paused,
                overtime: value.overtime,
                untimed: value.untimed,
                solid: solid,
                surface: Theme.of(context)
                    .scaffoldBackgroundColor,
              ),
              child: Material(
                type: MaterialType.transparency,
                shape: const CircleBorder(),
                child: InkWell(
                  customBorder: const CircleBorder(),
                  onTap: widget.onConfigure,
                  child: Stack(
                    alignment: Alignment.center,
                    children: [
                      FractionallySizedBox(
                        widthFactor: .77,
                        child: FittedBox(
                          fit: BoxFit.scaleDown,
                          child: Text(
                            value.text,
                            key: const ValueKey(
                              'focus-timer-value',
                            ),
                            maxLines: 1,
                            textAlign: TextAlign.center,
                            style: TextStyle(
                              fontSize: diameter * .232,
                              fontWeight: FontWeight.w300,
                              height: 1.08,
                              letterSpacing:
                                  -diameter * .007,
                              color: textColor,
                              fontFeatures: const [
                                FontFeature.tabularFigures(),
                              ],
                            ),
                          ),
                        ),
                      ),
                      if (paused ||
                          value.overtime ||
                          value.untimed)
                        Positioned(
                          left: diameter * .15,
                          right: diameter * .15,
                          top: diameter * .65,
                          child: Center(
                            child: FittedBox(
                              fit: BoxFit.scaleDown,
                              child: Text(
                                status,
                                key: const ValueKey(
                                  'focus-timer-status',
                                ),
                                maxLines: 1,
                                style: TextStyle(
                                  fontSize: (diameter * .046)
                                      .clamp(11.0, 17.0)
                                      .toDouble(),
                                  fontWeight:
                                      FontWeight.w500,
                                  color: value.overtime
                                      ? colors.amber
                                      : textColor.withValues(
                                          alpha: .68,
                                        ),
                                ),
                              ),
                            ),
                          ),
                        ),
                    ],
                  ),
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}

class FocusRingPainter extends CustomPainter {
  const FocusRingPainter({
    required this.progress,
    required this.dark,
    required this.paused,
    required this.overtime,
    required this.untimed,
    required this.solid,
    required this.surface,
  });

  final double progress;
  final bool dark;
  final bool paused;
  final bool overtime;
  final bool untimed;
  final bool solid;
  final Color surface;

  @override
  void paint(Canvas canvas, Size size) {
    final diameter = size.shortestSide;

    if (diameter <= 0) {
      return;
    }

    final center = size.center(Offset.zero);

    final stroke = (diameter * (dark ? .017 : .023))
        .clamp(3.0, 10.0)
        .toDouble();

    final radius = diameter / 2 - stroke * .85;

    if (radius <= 0) {
      return;
    }

    final bounds = Rect.fromCircle(
      center: center,
      radius: radius,
    );

    final interior = Paint()
      ..color = surface;

    canvas.drawCircle(
      center,
      radius,
      interior,
    );

    final track = Paint()
      ..style = PaintingStyle.stroke
      ..strokeWidth = stroke
      ..strokeCap = StrokeCap.round
      ..isAntiAlias = true
      ..color = dark
          ? const Color(0xFF45474A)
          : const Color(0xFFECEEF1);

    canvas.drawCircle(
      center,
      radius,
      track,
    );

    if (!dark && !solid) {
      final edge = Paint()
        ..style = PaintingStyle.stroke
        ..strokeWidth = stroke * .24
        ..color = Colors.white.withValues(alpha: .95);

      canvas.drawCircle(
        center,
        radius - stroke * .33,
        edge,
      );
    }

    if (untimed || progress <= 0) {
      return;
    }

    final sweep = math.pi *
        2 *
        progress.clamp(0.0, 1.0);

    final active = Paint()
      ..style = PaintingStyle.stroke
      ..strokeWidth = stroke
      ..strokeCap = StrokeCap.round
      ..isAntiAlias = true;

    if (overtime) {
      active.color = dark
          ? const Color(0xFFF3C879)
          : const Color(0xFFD3A252);
    } else if (dark) {
      active.color = paused
          ? const Color(0xFF88BA82)
          : const Color(0xFFACFFA7);
    } else {
      final gradient = SweepGradient(
        startAngle: 0,
        endAngle: math.max(.001, sweep),
        transform: const GradientRotation(
          -math.pi / 2,
        ),
        colors: paused
            ? const [
                Color(0xFFB7C4AF),
                Color(0xFFC9C0D1),
                Color(0xFFE2D4BA),
              ]
            : const [
                Color(0xFFA3BB94),
                Color(0xFFA7BD9C),
                Color(0xFFCAB2DB),
                Color(0xFFE6CED5),
                Color(0xFFF4DDAA),
              ],
      );

      active.shader = gradient.createShader(bounds);
    }

    if (dark && !solid && !paused) {
      final glow = Paint()
        ..style = PaintingStyle.stroke
        ..strokeWidth = stroke * 1.25
        ..strokeCap = StrokeCap.round
        ..color = active.color.withValues(alpha: .12)
        ..maskFilter = MaskFilter.blur(
          BlurStyle.normal,
          stroke * .8,
        );

      canvas.drawArc(
        bounds,
        -math.pi / 2,
        sweep,
        false,
        glow,
      );
    }

    canvas.drawArc(
      bounds,
      -math.pi / 2,
      sweep,
      false,
      active,
    );
  }

  @override
  bool shouldRepaint(
    covariant FocusRingPainter oldDelegate,
  ) {
    return oldDelegate.progress != progress ||
        oldDelegate.dark != dark ||
        oldDelegate.paused != paused ||
        oldDelegate.overtime != overtime ||
        oldDelegate.untimed != untimed ||
        oldDelegate.solid != solid ||
        oldDelegate.surface != surface;
  }
}
