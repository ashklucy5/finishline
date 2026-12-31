import 'package:flutter/material.dart';

import '../motion/motion_policy.dart';
import '../surfaces/liquid_control.dart';
import '../theme/appearance.dart';
import '../tokens/colors.dart';
import '../tokens/geometry.dart';
import '../tokens/motion.dart';
import '../tokens/overview_tokens.dart';

class OverviewSurface extends StatelessWidget {
  const OverviewSurface({
    super.key,
    required this.child,
    this.padding,
    this.minimumHeight,
    this.hero = false,
  });

  final Widget child;

  final EdgeInsetsGeometry? padding;

  final double? minimumHeight;

  final bool hero;

  @override
  Widget build(BuildContext context) {
    final colors = OverviewColors.of(context);

    final dark = Theme.of(context).brightness == Brightness.dark;

    final reduced = AppearanceScope.settingsOf(context).reduceTransparency;

    final radius = hero
        ? OverviewGeometry.heroBorder(context)
        : OverviewGeometry.surfaceBorder(context);

    final shadowColor = hero ? colors.heroShadow : colors.panelShadow;

    final blur = hero
        ? OverviewGeometry.heroShadowBlur
        : OverviewGeometry.shadowBlur;

    final drop = hero
        ? OverviewGeometry.heroShadowOffset
        : OverviewGeometry.shadowOffset;

    final spread = hero
        ? OverviewGeometry.heroShadowSpread
        : OverviewGeometry.shadowSpread;

    return DecoratedBox(
      decoration: BoxDecoration(
        borderRadius: radius,
        boxShadow: reduced
            ? null
            : [
                BoxShadow(
                  color: shadowColor,
                  blurRadius: blur,
                  spreadRadius: spread,
                  offset: Offset(0, drop),
                ),
              ],
      ),
      child: ClipRRect(
        borderRadius: radius,
        child: DecoratedBox(
          decoration: BoxDecoration(
            color: hero ? null : colors.panel,
            gradient: hero
                ? LinearGradient(
                    begin: Alignment.topLeft,
                    end: Alignment.bottomRight,
                    colors: [
                      colors.heroStart,
                      reduced
                          ? colors.heroEnd
                          : Color.lerp(
                              colors.heroEnd,
                              AppColors.of(context).accent,
                              dark ? .08 : .045,
                            )!,
                    ],
                  )
                : null,
          ),
          child: Stack(
            children: [
              if (hero && !reduced)
                Positioned.fill(
                  child: IgnorePointer(
                    child: RepaintBoundary(
                      child: CustomPaint(
                        painter: _OverviewWavePainter(
                          colors: colors,
                          dark: dark,
                        ),
                      ),
                    ),
                  ),
                ),
              ConstrainedBox(
                constraints: BoxConstraints(minHeight: minimumHeight ?? 0),
                child: SizedBox(
                  width: double.infinity,
                  child: Padding(
                    padding: padding ?? OverviewGeometry.panelPadding(context),
                    child: child,
                  ),
                ),
              ),
              Positioned.fill(
                child: IgnorePointer(
                  child: DecoratedBox(
                    decoration: BoxDecoration(
                      borderRadius: radius,
                      border: Border.all(
                        color: hero ? colors.heroEdge : colors.panelEdge,
                        width: hero && dark
                            ? OverviewGeometry.brightEdgeWidth
                            : OverviewGeometry.edgeWidth,
                      ),
                    ),
                  ),
                ),
              ),
              if (hero && !reduced)
                Positioned.fill(
                  child: IgnorePointer(
                    child: CustomPaint(
                      painter: _OverviewRimPainter(
                        colors: colors,
                        dark: dark,
                        radius: radius.topLeft.x,
                      ),
                    ),
                  ),
                ),
            ],
          ),
        ),
      ),
    );
  }
}

class OverviewGlassButton extends StatelessWidget {
  const OverviewGlassButton({
    super.key,
    required this.label,
    required this.icon,
    required this.onPressed,
    this.emphasized = false,
  });

  final String label;

  final IconData icon;

  final VoidCallback? onPressed;

  final bool emphasized;

  @override
  Widget build(BuildContext context) {
    final colors = OverviewColors.of(context);

    final appColors = AppColors.of(context);

    final motion = MotionPolicy.of(context);

    final reduced = AppearanceScope.settingsOf(context).reduceTransparency;

    final radius = OverviewGeometry.buttonRadius(context);

    final border = BorderRadius.circular(radius);

    final width = OverviewGeometry.buttonWidth(context, emphasized: emphasized);

    final height = OverviewGeometry.buttonHeight(context);

    final enabled = onPressed != null;

    final style =
        FilledButton.styleFrom(
          minimumSize: Size(0, height),
          padding: OverviewGeometry.buttonPadding(context),
          backgroundColor: Colors.transparent,
          disabledBackgroundColor: Colors.transparent,
          shadowColor: Colors.transparent,
          surfaceTintColor: Colors.transparent,
          foregroundColor: appColors.text,
          disabledForegroundColor: appColors.muted,
          elevation: 0,
          animationDuration: motion.duration(AppMotion.feedback),
          tapTargetSize: MaterialTapTargetSize.shrinkWrap,
          visualDensity: VisualDensity.standard,
          textStyle: OverviewTypography.button(context),
          shape: RoundedRectangleBorder(borderRadius: border),
        ).copyWith(
          side: WidgetStateProperty.resolveWith<BorderSide>((states) {
            if (states.contains(WidgetState.focused)) {
              return BorderSide(color: appColors.focus, width: AppStroke.focus);
            }

            return BorderSide(
              color: colors.controlEdge,
              width: AppStroke.hairline,
            );
          }),
        );

    return ConstrainedBox(
      constraints: BoxConstraints(maxWidth: width),
      child: SizedBox(
        width: width,
        child: DecoratedBox(
          decoration: BoxDecoration(
            borderRadius: border,
            boxShadow: !enabled || reduced
                ? null
                : [
                    BoxShadow(
                      color: colors.controlShadow,
                      blurRadius: emphasized ? 13 : 10,
                      spreadRadius: -3,
                      offset: const Offset(0, 5),
                    ),
                  ],
          ),
          child: LiquidControl(
            enabled: enabled,
            emphasized: emphasized,
            visible: false,
            radius: radius,
            child: DecoratedBox(
              decoration: BoxDecoration(
                borderRadius: border,
                color: reduced ? colors.controlMiddle : null,
                gradient: reduced
                    ? null
                    : LinearGradient(
                        begin: Alignment.topLeft,
                        end: Alignment.bottomRight,
                        colors: [
                          colors.controlTop,
                          colors.controlMiddle,
                          colors.controlBottom,
                          colors.controlMiddle,
                        ],
                        stops: const [0, .38, .80, 1],
                      ),
              ),
              child: ClipRRect(
                borderRadius: border,
                child: Stack(
                  children: [
                    if (!reduced)
                      Positioned.fill(
                        child: IgnorePointer(
                          child: DecoratedBox(
                            decoration: BoxDecoration(
                              gradient: LinearGradient(
                                begin: Alignment.topCenter,
                                end: Alignment.bottomCenter,
                                colors: [
                                  colors.reflection.withValues(
                                    alpha: emphasized ? .22 : .16,
                                  ),
                                  colors.reflection.withValues(alpha: 0),
                                ],
                                stops: const [0, .58],
                              ),
                            ),
                          ),
                        ),
                      ),
                    SizedBox(
                      width: double.infinity,
                      child: FilledButton(
                        style: style,
                        onPressed: onPressed,
                        child: Row(
                          mainAxisAlignment: MainAxisAlignment.center,
                          mainAxisSize: MainAxisSize.min,
                          children: [
                            Icon(
                              icon,
                              color: enabled
                                  ? appColors.accent
                                  : appColors.muted,

                              size: OverviewGeometry.buttonIcon(context),
                            ),
                            const SizedBox(width: AppSpace.xs),
                            Flexible(
                              child: Text(
                                label,
                                textAlign: TextAlign.center,
                                maxLines: 2,
                                overflow: TextOverflow.ellipsis,
                              ),
                            ),
                          ],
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
    );
  }
}

class _OverviewRimPainter extends CustomPainter {
  const _OverviewRimPainter({
    required this.colors,
    required this.dark,
    required this.radius,
  });

  final OverviewColors colors;

  final bool dark;

  final double radius;

  @override
  void paint(Canvas canvas, Size size) {
    if (size.isEmpty) {
      return;
    }

    final bounds = (Offset.zero & size).deflate(1);

    final rim = RRect.fromRectAndRadius(bounds, Radius.circular(radius));

    final paint = Paint()
      ..isAntiAlias = true
      ..style = PaintingStyle.stroke
      ..strokeWidth = 1
      ..shader = LinearGradient(
        begin: Alignment.topLeft,
        end: Alignment.bottomRight,
        colors: [
          colors.reflection.withValues(alpha: dark ? .44 : .85),
          colors.reflection.withValues(alpha: .04),
          colors.reflection.withValues(alpha: .02),
          colors.reflection.withValues(alpha: dark ? .30 : .80),
        ],
        stops: const [0, .35, .72, 1],
      ).createShader(bounds);

    canvas.drawRRect(rim, paint);
  }

  @override
  bool shouldRepaint(covariant _OverviewRimPainter oldDelegate) {
    return oldDelegate.colors != colors ||
        oldDelegate.dark != dark ||
        oldDelegate.radius != radius;
  }
}

class _OverviewWavePainter extends CustomPainter {
  const _OverviewWavePainter({required this.colors, required this.dark});

  final OverviewColors colors;

  final bool dark;

  @override
  void paint(Canvas canvas, Size size) {
    if (size.isEmpty) {
      return;
    }

    canvas.save();

    canvas.clipRect(Offset.zero & size);

    if (dark) {
      _paintDark(canvas, size);
    } else {
      _paintPearl(canvas, size);
    }

    canvas.restore();
  }

  Path _curve(Size size, List<double> points) {
    final width = size.width;
    final height = size.height;

    return Path()
      ..moveTo(width * points[0], height * points[1])
      ..cubicTo(
        width * points[2],
        height * points[3],
        width * points[4],
        height * points[5],
        width * points[6],
        height * points[7],
      )
      ..cubicTo(
        width * points[8],
        height * points[9],
        width * points[10],
        height * points[11],
        width * points[12],
        height * points[13],
      );
  }

  void _paintPearl(Canvas canvas, Size size) {
    final width = size.width;
    final height = size.height;

    final bounds = Offset.zero & size;

    final mobile = width < 600;

    final ambient = Paint()
      ..shader = RadialGradient(
        center: const Alignment(.82, -.40),
        radius: .90,
        colors: [
          colors.waveMiddle.withValues(alpha: .40),
          colors.waveLight.withValues(alpha: 0),
        ],
      ).createShader(bounds);

    canvas.drawRect(bounds, ambient);

    final back = _curve(
      size,
      mobile
          ? const [
              .20,
              1.08,
              .40,
              .98,
              .50,
              .79,
              .65,
              .76,
              .86,
              .70,
              .96,
              .52,
              1.04,
              .10,
            ]
          : const [
              .29,
              1.08,
              .43,
              .98,
              .50,
              .70,
              .62,
              .74,
              .80,
              .78,
              .96,
              .35,
              1.04,
              .10,
            ],
    );

    final middle = _curve(
      size,
      mobile
          ? const [
              .36,
              1.08,
              .55,
              .99,
              .61,
              .69,
              .76,
              .60,
              .91,
              .50,
              .98,
              .36,
              1.04,
              .03,
            ]
          : const [
              .47,
              1.08,
              .64,
              .95,
              .67,
              .53,
              .79,
              .45,
              .90,
              .37,
              .97,
              .56,
              1.03,
              -.04,
            ],
    );

    final front = _curve(
      size,
      mobile
          ? const [
              .54,
              1.08,
              .70,
              .91,
              .73,
              .68,
              .85,
              .60,
              .96,
              .52,
              .98,
              .32,
              1.04,
              .13,
            ]
          : const [
              .61,
              1.08,
              .71,
              .88,
              .74,
              .52,
              .86,
              .44,
              .94,
              .39,
              .99,
              .31,
              1.03,
              .05,
            ],
    );

    final foreground = _curve(
      size,
      mobile
          ? const [
              .68,
              1.08,
              .78,
              .88,
              .84,
              .77,
              .92,
              .66,
              .98,
              .57,
              1.01,
              .42,
              1.04,
              .33,
            ]
          : const [
              .72,
              1.08,
              .82,
              .75,
              .89,
              .67,
              .95,
              .54,
              .99,
              .46,
              1.01,
              .35,
              1.04,
              .24,
            ],
    );

    _paintRibbon(
      canvas,
      size,
      back,
      shadow: colors.waveShadow.withValues(alpha: .20),
      palette: [
        colors.waveMiddle.withValues(alpha: .55),
        colors.waveLight,
        colors.waveMiddle.withValues(alpha: .28),
      ],
      blur: 12,
    );

    _paintRibbon(
      canvas,
      size,
      middle,
      shadow: colors.waveDeep.withValues(alpha: .26),
      palette: [
        colors.waveShadow.withValues(alpha: .65),
        colors.waveMiddle,
        colors.waveLight,
      ],
      blur: 10,
    );

    _paintRibbon(
      canvas,
      size,
      front,
      shadow: colors.waveDeep.withValues(alpha: .35),
      palette: [colors.waveShadow, colors.waveMiddle, colors.waveLight],
      blur: 9,
    );

    _paintRibbon(
      canvas,
      size,
      foreground,
      shadow: colors.waveDeep.withValues(alpha: .22),
      palette: [colors.waveMiddle, colors.waveLight, colors.waveLight],
      blur: 8,
    );

    final leftFade = Paint()
      ..shader = LinearGradient(
        begin: Alignment.centerLeft,
        end: Alignment.centerRight,
        colors: [
          colors.waveLight,
          colors.waveLight.withValues(alpha: .90),
          colors.waveLight.withValues(alpha: .22),
          colors.waveLight.withValues(alpha: 0),
        ],
        stops: mobile ? const [0, .28, .62, .85] : const [0, .32, .64, .86],
      ).createShader(bounds);

    canvas.drawRect(bounds, leftFade);

    final bottomGlow = Paint()
      ..shader = LinearGradient(
        begin: Alignment.bottomCenter,
        end: Alignment.topCenter,
        colors: [
          colors.waveLight.withValues(alpha: .28),
          colors.waveLight.withValues(alpha: 0),
        ],
      ).createShader(Rect.fromLTWH(0, height * .79, width, height * .21));

    canvas.drawRect(bounds, bottomGlow);
  }

  void _paintRibbon(
    Canvas canvas,
    Size size,
    Path curve, {
    required Color shadow,
    required List<Color> palette,
    required double blur,
  }) {
    final width = size.width;
    final height = size.height;

    final shadowPaint = Paint()
      ..isAntiAlias = true
      ..style = PaintingStyle.stroke
      ..strokeWidth = blur * 1.5
      ..maskFilter = MaskFilter.blur(BlurStyle.normal, blur)
      ..color = shadow;

    canvas.save();

    canvas.translate(0, -2);

    canvas.drawPath(curve, shadowPaint);

    canvas.restore();

    final ribbon = Path.from(curve)
      ..lineTo(width * 1.08, height * 1.20)
      ..lineTo(-width * .10, height * 1.20)
      ..close();

    final bounds = curve.getBounds();

    final fill = Paint()
      ..isAntiAlias = true
      ..shader = LinearGradient(
        begin: Alignment.topLeft,
        end: Alignment.bottomRight,
        colors: palette,
        stops: const [0, .50, 1],
      ).createShader(bounds);

    canvas.drawPath(ribbon, fill);

    canvas.save();

    canvas.clipPath(ribbon);

    final innerShade = Paint()
      ..isAntiAlias = true
      ..style = PaintingStyle.stroke
      ..strokeWidth = blur * 1.4
      ..maskFilter = MaskFilter.blur(BlurStyle.normal, blur * .85)
      ..color = colors.waveDeep.withValues(alpha: .16);

    canvas.translate(0, 5);

    canvas.drawPath(curve, innerShade);

    canvas.restore();

    final highlight = Paint()
      ..isAntiAlias = true
      ..style = PaintingStyle.stroke
      ..strokeWidth = 1.4
      ..color = colors.waveLight.withValues(alpha: .95);

    canvas.drawPath(curve, highlight);
  }

  void _paintDark(Canvas canvas, Size size) {
    final width = size.width;
    final height = size.height;

    final bounds = Offset.zero & size;

    final mobile = width < 600;

    final base = Paint()
      ..shader = LinearGradient(
        begin: Alignment.topLeft,
        end: Alignment.bottomRight,
        colors: [colors.heroStart, colors.heroEnd, colors.waveDeep],
        stops: const [0, .65, 1],
      ).createShader(bounds);

    canvas.drawRect(bounds, base);

    final upperReflection = Paint()
      ..shader = RadialGradient(
        center: const Alignment(.72, -.98),
        radius: .92,
        colors: [
          colors.waveLight.withValues(alpha: .16),
          colors.waveMiddle.withValues(alpha: .08),
          colors.waveMiddle.withValues(alpha: 0),
        ],
        stops: const [0, .43, 1],
      ).createShader(Rect.fromLTWH(width * .15, 0, width * .85, height * .72));

    canvas.drawRect(bounds, upperReflection);

    final leftReflection = Paint()
      ..shader = RadialGradient(
        center: const Alignment(-1, -1),
        radius: .95,
        colors: [
          colors.waveLight.withValues(alpha: .15),
          colors.waveMiddle.withValues(alpha: .045),
          colors.waveMiddle.withValues(alpha: 0),
        ],
      ).createShader(Rect.fromLTWH(0, 0, height, height));

    canvas.drawRect(bounds, leftReflection);

    final cornerBounds = Rect.fromLTWH(
      width - height * 1.45,
      -height * .12,
      height * 1.45,
      height * 1.12,
    );

    final corner = Paint()
      ..shader = RadialGradient(
        center: const Alignment(1, .68),
        radius: .76,
        colors: [
          colors.waveLight.withValues(alpha: .28),
          colors.waveMiddle.withValues(alpha: .17),
          colors.waveShadow.withValues(alpha: .08),
          colors.waveDeep.withValues(alpha: 0),
        ],
        stops: const [0, .25, .58, 1],
      ).createShader(cornerBounds);

    canvas.drawRect(bounds, corner);

    final curve = _curve(
      size,
      mobile
          ? const [
              .62,
              1.10,
              .77,
              .98,
              .89,
              .82,
              .96,
              .63,
              1.01,
              .48,
              1.02,
              .33,
              1.04,
              .16,
            ]
          : const [
              .73,
              1.10,
              .84,
              .91,
              .93,
              .75,
              .97,
              .57,
              1.01,
              .42,
              1.02,
              .24,
              1.04,
              .12,
            ],
    );

    final lower = Path.from(curve)
      ..lineTo(width * 1.10, height * 1.15)
      ..lineTo(0, height * 1.15)
      ..close();

    canvas.drawPath(
      lower,
      Paint()
        ..isAntiAlias = true
        ..shader = LinearGradient(
          begin: Alignment.topRight,
          end: Alignment.bottomLeft,
          colors: [
            colors.waveMiddle.withValues(alpha: .26),
            colors.waveDeep.withValues(alpha: .78),
            colors.heroEnd,
          ],
        ).createShader(curve.getBounds()),
    );

    _paintDarkEdge(canvas, curve, width: 42, blur: 24, opacity: .095);

    _paintDarkEdge(canvas, curve, width: 18, blur: 12, opacity: .14);

    _paintDarkEdge(canvas, curve, width: 5, blur: 4, opacity: .22);

    final reflection = Paint()
      ..isAntiAlias = true
      ..style = PaintingStyle.stroke
      ..strokeWidth = 1.1
      ..shader = LinearGradient(
        begin: Alignment.bottomLeft,
        end: Alignment.topRight,
        colors: [
          colors.waveLight.withValues(alpha: 0),
          colors.waveLight.withValues(alpha: .18),
          colors.waveLight.withValues(alpha: .66),
          colors.waveLight.withValues(alpha: .12),
          colors.waveLight.withValues(alpha: 0),
        ],
        stops: const [0, .25, .63, .89, 1],
      ).createShader(curve.getBounds());

    canvas.drawPath(curve, reflection);

    final upperEdge = Paint()
      ..shader = LinearGradient(
        begin: Alignment.topCenter,
        end: Alignment.bottomCenter,
        colors: [
          colors.waveLight.withValues(alpha: .12),
          colors.waveLight.withValues(alpha: .035),
          colors.waveLight.withValues(alpha: 0),
        ],
        stops: const [0, .32, 1],
      ).createShader(Rect.fromLTWH(0, 0, width, height * .18));

    canvas.drawRect(bounds, upperEdge);
  }

  void _paintDarkEdge(
    Canvas canvas,
    Path curve, {
    required double width,
    required double blur,
    required double opacity,
  }) {
    final paint = Paint()
      ..style = PaintingStyle.stroke
      ..strokeWidth = width
      ..isAntiAlias = true
      ..maskFilter = MaskFilter.blur(BlurStyle.normal, blur)
      ..color = colors.waveLight.withValues(alpha: opacity);

    canvas.drawPath(curve, paint);
  }

  @override
  bool shouldRepaint(covariant _OverviewWavePainter oldDelegate) {
    return oldDelegate.dark != dark || oldDelegate.colors != colors;
  }
}
