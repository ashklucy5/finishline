import 'package:flutter/material.dart';

import '../../design_system/adaptive/adaptive_design.dart';
import '../../design_system/localization/localization_extension.dart';
import '../../design_system/surfaces/electric_border.dart';
import '../../design_system/surfaces/glass_surface.dart';
import '../../design_system/theme/appearance.dart';
import '../../design_system/tokens/colors.dart';
import '../../design_system/tokens/geometry.dart';

extension ThemeFamilyLocalization on ThemeFamily {
  String localizedLabel(BuildContext context) {
    final strings = context.l10n;

    return switch (this) {
      ThemeFamily.glacierLime => strings.paletteGlacierLime,
      ThemeFamily.arcticBlue => strings.paletteArcticBlue,
      ThemeFamily.irisViolet => strings.paletteIrisViolet,
      ThemeFamily.titanium => strings.paletteTitanium,
    };
  }
}

class PalettePicker extends StatelessWidget {
  const PalettePicker({
    super.key,
  });

  @override
  Widget build(BuildContext context) {
    final controller = AppearanceScope.of(context);

    final settings = controller.value;

    final strings = context.l10n;

    final design = AdaptiveDesign.of(context);

    final spacing = design.spacing;

    final theme = Theme.of(context);

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SizedBox(height: spacing.md),

        Semantics(
          header: true,
          child: Text(
            strings.settingsPalette,
            style: theme.textTheme.titleSmall,
          ),
        ),

        SizedBox(height: spacing.sm),

        LayoutBuilder(
          builder: (context, constraints) {
            final style = theme.textTheme.labelLarge ??
                DefaultTextStyle.of(context).style;

            final scaler = MediaQuery.textScalerOf(context);

            final direction = Directionality.of(context);

            final locale = Localizations.localeOf(context);

            double longest = 0;

            for (final family in ThemeFamily.values) {
              final painter = TextPainter(
                text: TextSpan(
                  text: family.localizedLabel(context),
                  style: style,
                ),
                textScaler: scaler,
                textDirection: direction,
                locale: locale,
                maxLines: 1,
              )..layout();

              if (painter.width > longest) {
                longest = painter.width;
              }

              painter.dispose();
            }

            final minimumWidth =
                longest +
                design.icons.normal * 2 +
                spacing.md * 2 +
                spacing.sm * 2 +
                AppStroke.focus * 2;

            final gap = spacing.sm;

            final available = constraints.hasBoundedWidth
                ? constraints.maxWidth
                : minimumWidth;

            final count = ThemeFamily.values.length;

            final columns = available >=
                    minimumWidth * count + gap * (count - 1)
                ? count
                : available >= minimumWidth * 2 + gap
                    ? 2
                    : 1;

            final width =
                (available - gap * (columns - 1)) / columns;

            return Wrap(
              spacing: gap,
              runSpacing: gap,
              children: [
                for (final family in ThemeFamily.values)
                  SizedBox(
                    width: width,
                    child: _PaletteOption(
                      key: ValueKey('palette-${family.name}'),
                      family: family,
                      selected: settings.family == family,
                      onPressed: () {
                        if (controller.value.family != family) {
                          controller.setFamily(family);
                        }
                      },
                    ),
                  ),
              ],
            );
          },
        ),

        SizedBox(height: spacing.md),
      ],
    );
  }
}

class _PaletteOption extends StatefulWidget {
  const _PaletteOption({
    super.key,
    required this.family,
    required this.selected,
    required this.onPressed,
  });

  final ThemeFamily family;

  final bool selected;

  final VoidCallback onPressed;

  @override
  State<_PaletteOption> createState() =>
      _PaletteOptionState();
}

class _PaletteOptionState extends State<_PaletteOption> {
  bool _hovered = false;

  bool _focused = false;

  bool _pressed = false;

  void _setHover(bool value) {
    if (!mounted || value == _hovered) {
      return;
    }

    setState(() => _hovered = value);
  }

  void _setFocus(bool value) {
    if (!mounted || value == _focused) {
      return;
    }

    setState(() => _focused = value);
  }

  void _setPressed(bool value) {
    if (!mounted || value == _pressed) {
      return;
    }

    setState(() => _pressed = value);
  }

  @override
  Widget build(BuildContext context) {
    final settings = AppearanceScope.settingsOf(context);

    final theme = Theme.of(context);

    final design = AdaptiveDesign.of(context);

    final colors = AppColors.of(context);

    final spacing = design.spacing;

    final radius = design.geometry.controlBorder;

    final brightness = theme.brightness;

    final dark = brightness == Brightness.dark;

    final accent = widget.family.accent(brightness);

    final label = widget.family.localizedLabel(context);

    final selected = widget.selected;

    final active = selected || _hovered || _focused;

    final reduced = settings.reduceTransparency;

    final fill = active
        ? widget.family.selection(
            brightness,
            colors.panel,
          )
        : colors.panel;

    final edge = _focused
        ? accent
        : selected
            ? accent.withValues(alpha: .74)
            : _hovered
                ? accent.withValues(alpha: .50)
                : colors.muted.withValues(
                    alpha: dark ? .23 : .20,
                  );

    final labelStyle = theme.textTheme.labelLarge ??
        DefaultTextStyle.of(context).style;

    return Semantics(
      button: true,
      selected: selected,
      inMutuallyExclusiveGroup: true,
      label: label,
      excludeSemantics: true,
      onTap: widget.onPressed,
      child: ElectricBorder(
        key: ValueKey(
          'palette-electric-${widget.family.name}',
        ),
        borderRadius: radius,
        color: accent,
        child: DecoratedBox(
          decoration: BoxDecoration(
            borderRadius: radius,
            boxShadow: reduced
                ? const []
                : [
                    if (active)
                      BoxShadow(
                        color: accent.withValues(
                          alpha: selected ? .105 : .065,
                        ),
                        blurRadius: spacing.md,
                        offset: Offset(0, spacing.xxs),
                      ),

                    BoxShadow(
                      color: Colors.black.withValues(
                        alpha: dark ? .12 : .045,
                      ),
                      blurRadius: spacing.xs,
                      offset: Offset(0, spacing.xxs),
                    ),
                  ],
          ),
          child: ClipRRect(
            borderRadius: radius,
            child: GlassSurface(
              role: GlassRole.surface,
              blur: !reduced,
              padding: EdgeInsets.zero,
              child: CustomPaint(
                foregroundPainter: PaletteGlassPainter(
                  accent: accent,
                  edge: edge,
                  radius: radius,
                  dark: dark,
                  focused: _focused,
                  selected: selected,
                  hovered: _hovered,
                  pressed: _pressed,
                  reducedTransparency: reduced,
                ),
                child: Material(
                  type: MaterialType.transparency,
                  child: Ink(
                    decoration: BoxDecoration(
                      borderRadius: radius,
                      color: reduced ? fill : null,
                      gradient: reduced
                          ? null
                          : LinearGradient(
                              begin: Alignment.topLeft,
                              end: Alignment.bottomRight,
                              colors: [
                                Color.lerp(
                                  fill,
                                  accent,
                                  active ? .105 : .025,
                                )!.withValues(alpha: .89),

                                fill.withValues(alpha: .68),

                                Color.lerp(
                                  fill,
                                  accent,
                                  active ? .075 : .018,
                                )!.withValues(alpha: .79),
                              ],
                            ),
                    ),
                    child: InkWell(
                      key: ValueKey(
                        'palette-action-${widget.family.name}',
                      ),
                      onTap: widget.onPressed,
                      onHover: _setHover,
                      onFocusChange: _setFocus,
                      onHighlightChanged: _setPressed,
                      borderRadius: radius,
                      hoverColor: accent.withValues(
                        alpha: .055,
                      ),
                      focusColor: accent.withValues(
                        alpha: .11,
                      ),
                      highlightColor: accent.withValues(
                        alpha: .09,
                      ),
                      splashColor: accent.withValues(
                        alpha: .13,
                      ),
                      child: ConstrainedBox(
                        constraints: BoxConstraints(
                          minHeight: design.geometry.touchTarget,
                        ),
                        child: Padding(
                          padding: EdgeInsets.symmetric(
                            horizontal: spacing.md,
                            vertical: spacing.sm,
                          ),
                          child: Row(
                            children: [
                              _PaletteSwatch(
                                family: widget.family,
                                selected: selected,
                                reduced: reduced,
                              ),

                              SizedBox(width: spacing.sm),

                              Expanded(
                                child: Text(
                                  label,
                                  softWrap: true,
                                  style: labelStyle.copyWith(
                                    color: colors.text,
                                  ),
                                ),
                              ),

                              SizedBox(width: spacing.sm),

                              Icon(
                                selected
                                    ? Icons.check_circle_rounded
                                    : Icons.circle_outlined,
                                size: design.icons.normal,
                                color: selected
                                    ? accent
                                    : colors.muted,
                              ),
                            ],
                          ),
                        ),
                      ),
                    ),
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

class _PaletteSwatch extends StatelessWidget {
  const _PaletteSwatch({
    required this.family,
    required this.selected,
    required this.reduced,
  });

  final ThemeFamily family;

  final bool selected;

  final bool reduced;

  @override
  Widget build(BuildContext context) {
    final design = AdaptiveDesign.of(context);

    final brightness = Theme.of(context).brightness;

    final accent = family.accent(brightness);

    return ExcludeSemantics(
      child: SizedBox.square(
        dimension: design.icons.normal,
        child: DecoratedBox(
          decoration: BoxDecoration(
            shape: BoxShape.circle,
            color: reduced ? accent : null,
            gradient: reduced
                ? null
                : LinearGradient(
                    begin: Alignment.topLeft,
                    end: Alignment.bottomRight,
                    colors: [
                      Color.lerp(
                        accent,
                        Colors.white,
                        .28,
                      )!,
                      accent,
                      Color.lerp(
                        accent,
                        Colors.black,
                        .12,
                      )!,
                    ],
                  ),
            boxShadow: selected && !reduced
                ? [
                    BoxShadow(
                      color: accent.withValues(alpha: .24),
                      blurRadius: design.spacing.xs,
                    ),
                  ]
                : const [],
            border: Border.all(
              width: AppStroke.hairline,
              color: accent.withValues(alpha: .82),
            ),
          ),
        ),
      ),
    );
  }
}

class PaletteGlassPainter extends CustomPainter {
  const PaletteGlassPainter({
    required this.accent,
    required this.edge,
    required this.radius,
    required this.dark,
    required this.focused,
    required this.selected,
    required this.hovered,
    required this.pressed,
    required this.reducedTransparency,
  });

  final Color accent;
  final Color edge;

  final BorderRadius radius;

  final bool dark;
  final bool focused;
  final bool selected;
  final bool hovered;
  final bool pressed;
  final bool reducedTransparency;

  @override
  void paint(Canvas canvas, Size size) {
    if (size.isEmpty ||
        !size.width.isFinite ||
        !size.height.isFinite) {
      return;
    }

    final width = focused
        ? AppStroke.focus
        : AppStroke.hairline;

    final bounds = Offset.zero & size;

    final outline = radius.toRRect(bounds).deflate(
      width / 2,
    );

    if (!reducedTransparency) {
      canvas.save();

      canvas.clipRRect(outline);

      final highlight = Colors.white.withValues(
        alpha: dark
            ? hovered
                ? .105
                : .064
            : hovered
                ? .48
                : .32,
      );

      final reflection = LinearGradient(
        begin: Alignment.topLeft,
        end: Alignment.bottomRight,
        colors: [
          highlight,
          Colors.transparent,
          Colors.transparent,
          accent.withValues(
            alpha: selected ? .065 : .025,
          ),
        ],
        stops: const [
          0,
          .34,
          .72,
          1,
        ],
      );

      canvas.drawRect(
        bounds,
        Paint()
          ..shader = reflection.createShader(bounds),
      );

      if (pressed) {
        canvas.drawRect(
          bounds,
          Paint()
            ..color = accent.withValues(alpha: .055),
        );
      }

      canvas.restore();
    }

    final border = Paint()
      ..style = PaintingStyle.stroke
      ..strokeWidth = width
      ..isAntiAlias = true;

    if (reducedTransparency || focused) {
      border.color = edge;
    } else {
      border.shader = LinearGradient(
        begin: Alignment.topLeft,
        end: Alignment.bottomRight,
        colors: [
          Color.lerp(
            edge,
            Colors.white,
            dark ? .18 : .10,
          )!,
          edge,
          edge.withValues(
            alpha: selected ? .42 : .14,
          ),
          edge,
        ],
      ).createShader(bounds);
    }

    canvas.drawRRect(outline, border);
  }

  @override
  bool shouldRepaint(
    covariant PaletteGlassPainter oldDelegate,
  ) {
    return oldDelegate.accent != accent ||
        oldDelegate.edge != edge ||
        oldDelegate.radius != radius ||
        oldDelegate.dark != dark ||
        oldDelegate.focused != focused ||
        oldDelegate.selected != selected ||
        oldDelegate.hovered != hovered ||
        oldDelegate.pressed != pressed ||
        oldDelegate.reducedTransparency !=
            reducedTransparency;
  }
}
