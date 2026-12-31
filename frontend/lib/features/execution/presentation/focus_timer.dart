import 'dart:async';
import 'dart:math' as math;

import 'package:flutter/material.dart';

import '../../../design_system/theme/appearance.dart';
import '../../../design_system/tokens/colors.dart';
import '../../../design_system/tokens/geometry.dart';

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

    final theme = Theme.of(context);

    final dark = theme.brightness == Brightness.dark;

    final colors = theme.extension<AppColors>();

    final strings = FocusStrings.of(context);

    final settings = AppearanceScope.settingsOf(context);

    final solid = settings.reduceTransparency;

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

    final textColor =
        colors?.text ?? theme.colorScheme.onSurface;

    final accent = colors?.accent ??
        settings.family.accent(theme.brightness);

    final warning = colors?.warning ??
        AppPalettes.resolve(
          settings.family,
          theme.brightness,
        ).warning;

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
                        color: theme.shadowColor.withValues(
                          alpha: .085,
                        ),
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
                accent: accent,
                warning: warning,
                dark: dark,
                paused: paused,
                overtime: value.overtime,
                untimed: value.untimed,
                solid: solid,
                surface: theme.scaffoldBackgroundColor,
              ),
              child: Material(
                type: MaterialType.transparency,
                shape: const CircleBorder(),
                child: InkWell(
                  customBorder: const CircleBorder(),
                  onTap: widget.onConfigure,
                  hoverColor: accent.withValues(alpha: .045),
                  focusColor: accent.withValues(alpha: .09),
                  splashColor: accent.withValues(alpha: .12),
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
                            style: theme.textTheme.displayLarge
                                ?.copyWith(
                              fontSize: diameter * .232,
                              fontWeight: FontWeight.w300,
                              height: 1.08,
                              letterSpacing: -diameter * .007,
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
                                style: theme.textTheme.bodyMedium
                                    ?.copyWith(
                                  fontWeight: FontWeight.w500,
                                  color: value.overtime
                                      ? warning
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
    this.accent,
    this.warning,
  });

  final double progress;

  final bool dark;
  final bool paused;
  final bool overtime;
  final bool untimed;
  final bool solid;

  final Color surface;

  final Color? accent;
  final Color? warning;

  Brightness get brightness {
    return dark ? Brightness.dark : Brightness.light;
  }

  Color get resolvedAccent {
    return accent ??
        ThemeFamily.glacierLime.accent(brightness);
  }

  Color get resolvedWarning {
    return warning ??
        AppPalettes.resolve(
          ThemeFamily.glacierLime,
          brightness,
        ).warning;
  }

  Color get ringColor {
    if (overtime) {
      return resolvedWarning;
    }

    if (paused) {
      return Color.lerp(
        resolvedAccent,
        surface,
        .35,
      )!;
    }

    return resolvedAccent;
  }

  List<Color> get ringGradient {
    final base = ringColor;

    if (solid || overtime) {
      return [base, base];
    }

    final bright = Color.lerp(
      base,
      Colors.white,
      dark ? .20 : .13,
    )!;

    final deep = Color.lerp(
      base,
      Colors.black,
      dark ? .12 : .16,
    )!;

    return [
      base,
      bright,
      base,
      deep,
      base,
    ];
  }

  @override
  void paint(Canvas canvas, Size size) {
    final diameter = size.shortestSide;

    if (diameter <= 0 || !diameter.isFinite) {
      return;
    }

    final center = size.center(Offset.zero);

    final stroke = math.max(
      AppStroke.focus,
      diameter * (dark ? .017 : .023),
    );

    final radius = diameter / 2 - stroke * .85;

    if (radius <= 0) {
      return;
    }

    final bounds = Rect.fromCircle(
      center: center,
      radius: radius,
    );

    canvas.drawCircle(
      center,
      radius,
      Paint()..color = surface,
    );

    final trackColor = Color.lerp(
      surface,
      dark ? Colors.white : Colors.black,
      dark ? .18 : .075,
    )!;

    final track = Paint()
      ..style = PaintingStyle.stroke
      ..strokeWidth = stroke
      ..strokeCap = StrokeCap.round
      ..isAntiAlias = true
      ..color = trackColor;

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

    if (untimed ||
        !progress.isFinite ||
        progress <= 0) {
      return;
    }

    final sweep =
        math.pi * 2 * progress.clamp(0.0, 1.0);

    final active = Paint()
      ..style = PaintingStyle.stroke
      ..strokeWidth = stroke
      ..strokeCap = StrokeCap.round
      ..isAntiAlias = true
      ..color = ringColor;

    if (!solid && !overtime) {
      active.shader = SweepGradient(
        startAngle: 0,
        endAngle: math.pi * 2,
        transform: const GradientRotation(
          -math.pi / 2,
        ),
        colors: ringGradient,
      ).createShader(bounds);
    }

    if (dark && !solid && !paused) {
      final glow = Paint()
        ..style = PaintingStyle.stroke
        ..strokeWidth = stroke * 1.25
        ..strokeCap = StrokeCap.round
        ..color = ringColor.withValues(alpha: .14)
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
        oldDelegate.accent != accent ||
        oldDelegate.warning != warning ||
        oldDelegate.dark != dark ||
        oldDelegate.paused != paused ||
        oldDelegate.overtime != overtime ||
        oldDelegate.untimed != untimed ||
        oldDelegate.solid != solid ||
        oldDelegate.surface != surface;
  }
}
