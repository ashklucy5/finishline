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
            final labelStyle =
                theme.textTheme.labelLarge ??
                DefaultTextStyle.of(context).style;

            final scaler = MediaQuery.textScalerOf(context);

            final direction = Directionality.of(context);

            final locale = Localizations.localeOf(context);

            double longestLabel = 0;

            for (final family in ThemeFamily.values) {
              final painter = TextPainter(
                text: TextSpan(
                  text: family.localizedLabel(context),
                  style: labelStyle,
                ),
                textDirection: direction,
                textScaler: scaler,
                locale: locale,
                maxLines: 1,
              )..layout();

              if (painter.width > longestLabel) {
                longestLabel = painter.width;
              }

              painter.dispose();
            }

            final iconExtent = design.icons.normal;

            final gap = spacing.sm;

            final minimumWidth =
                longestLabel +
                iconExtent * 2 +
                spacing.md * 2 +
                spacing.sm * 2 +
                AppStroke.hairline * 2;

            final available = constraints.hasBoundedWidth
                ? constraints.maxWidth
                : minimumWidth;

            final columns = available >=
                    minimumWidth * ThemeFamily.values.length +
                        gap * (ThemeFamily.values.length - 1)
                ? ThemeFamily.values.length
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
                      key: ValueKey(
                        'palette-${family.name}',
                      ),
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

  void _hoverChanged(bool value) {
    if (!mounted || value == _hovered) {
      return;
    }

    setState(() {
      _hovered = value;
    });
  }

  void _focusChanged(bool value) {
    if (!mounted || value == _focused) {
      return;
    }

    setState(() {
      _focused = value;
    });
  }

  @override
  Widget build(BuildContext context) {
    final settings = AppearanceScope.settingsOf(context);

    final theme = Theme.of(context);

    final brightness = theme.brightness;

    final colors = AppColors.of(context);

    final design = AdaptiveDesign.of(context);

    final spacing = design.spacing;

    final radius = design.geometry.controlBorder;

    final accent = widget.family.accent(brightness);

    final label = widget.family.localizedLabel(context);

    final active = widget.selected || _hovered || _focused;

    final reduced = settings.reduceTransparency;

    final borderColor = active
        ? accent.withValues(
            alpha: widget.selected ? .85 : .55,
          )
        : colors.muted.withValues(alpha: .20);

    final fill = active
        ? widget.family.selection(
            brightness,
            colors.panel,
          )
        : colors.panel;

    final labelStyle =
        theme.textTheme.labelLarge ??
        DefaultTextStyle.of(context).style;

    return Semantics(
      button: true,
      selected: widget.selected,
      inMutuallyExclusiveGroup: true,
      label: label,
      onTap: widget.onPressed,
      excludeSemantics: true,
      child: ElectricBorder(
        key: ValueKey(
          'palette-electric-${widget.family.name}',
        ),
        borderRadius: radius,
        color: accent,
        child: ClipRRect(
          borderRadius: radius,
          child: GlassSurface(
            role: GlassRole.surface,
            blur: !reduced,
            padding: EdgeInsets.zero,
            child: Material(
              type: MaterialType.transparency,
              child: InkWell(
                key: ValueKey(
                  'palette-action-${widget.family.name}',
                ),
                borderRadius: radius,
                onTap: widget.onPressed,
                onHover: _hoverChanged,
                onFocusChange: _focusChanged,
                hoverColor: accent.withValues(alpha: .07),
                focusColor: accent.withValues(alpha: .12),
                highlightColor: accent.withValues(alpha: .10),
                splashColor: accent.withValues(alpha: .14),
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
                              widget.family.reflection(
                                brightness,
                                fill,
                              ).withValues(alpha: .88),
                              fill.withValues(alpha: .68),
                              fill.withValues(alpha: .80),
                            ],
                          ),
                    border: Border.all(
                      color: borderColor,
                      width: _focused
                          ? AppStroke.focus
                          : AppStroke.hairline,
                    ),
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

                          SizedBox.square(
                            dimension: design.icons.normal,
                            child: widget.selected
                                ? Icon(
                                    Icons.check_circle_rounded,
                                    size: design.icons.normal,
                                    color: accent,
                                  )
                                : Icon(
                                    Icons.circle_outlined,
                                    size: design.icons.normal,
                                    color: colors.muted,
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
        ),
      ),
    );
  }
}

class _PaletteSwatch extends StatelessWidget {
  const _PaletteSwatch({
    required this.family,
  });

  final ThemeFamily family;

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
            gradient: LinearGradient(
              begin: Alignment.topLeft,
              end: Alignment.bottomRight,
              colors: [
                Color.lerp(
                  accent,
                  Colors.white,
                  .20,
                )!,
                accent,
                Color.lerp(
                  accent,
                  Colors.black,
                  .10,
                )!,
              ],
            ),
            border: Border.all(
              width: AppStroke.hairline,
              color: accent.withValues(alpha: .85),
            ),
          ),
        ),
      ),
    );
  }
}
