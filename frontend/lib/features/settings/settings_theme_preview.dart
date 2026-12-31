import 'package:flutter/material.dart';

import '../../design_system/adaptive/adaptive_design.dart';
import '../../design_system/localization/localization_extension.dart';
import '../../design_system/surfaces/electric_border.dart';
import '../../design_system/theme/appearance.dart';
import '../../design_system/tokens/colors.dart';
import '../../design_system/tokens/geometry.dart';
import '../../design_system/tokens/workspace_colors.dart';

class SettingsThemePreview extends StatelessWidget {
  const SettingsThemePreview({
    super.key,
    this.desktop = false,
    required this.value,
    required this.onChanged,
  });

  final bool desktop;
  final ThemeMode value;
  final ValueChanged<ThemeMode> onChanged;

  @override
  Widget build(BuildContext context) {
    final design = AdaptiveDesign.of(context);
    final strings = context.l10n;
    final spacing = design.spacing;

    final family = AppearanceScope.settingsOf(
      context,
    ).family;

    final choices = <ThemeMode, String>{
      ThemeMode.light: strings.light,
      ThemeMode.dark: strings.dark,
      ThemeMode.system: strings.system,
    };

    return LayoutBuilder(
      builder: (context, constraints) {
        final scaledBody = MediaQuery.textScalerOf(
          context,
        ).scale(design.typography.body);

        final minimumWidth =
            scaledBody * 6 + design.icons.normal;

        final gap = spacing.md;

        final columns =
            constraints.maxWidth >=
                minimumWidth * choices.length +
                    gap * (choices.length - 1)
                ? choices.length
                : 1;

        final available =
            (constraints.maxWidth -
                    gap * (columns - 1)) /
                columns;

        final width = desktop && columns > 1
            ? (available * .85)
                .clamp(minimumWidth, available)
                .toDouble()
            : available;

        return Wrap(
          alignment: desktop
              ? WrapAlignment.spaceBetween
              : WrapAlignment.start,
          spacing: gap,
          runSpacing: spacing.lg,
          children: [
            for (final entry in choices.entries)
              SizedBox(
                width: width,
                child: _ThemeChoice(
                  key: ValueKey(
                    'settings-theme-${entry.key.name}',
                  ),
                  family: family,
                  mode: entry.key,
                  label: entry.value,
                  selected: entry.key == value,
                  onPressed: () => onChanged(entry.key),
                ),
              ),
          ],
        );
      },
    );
  }
}

class _ThemeChoice extends StatelessWidget {
  const _ThemeChoice({
    super.key,
    required this.family,
    required this.mode,
    required this.label,
    required this.selected,
    required this.onPressed,
  });

  final ThemeFamily family;
  final ThemeMode mode;
  final String label;
  final bool selected;
  final VoidCallback onPressed;

  @override
  Widget build(BuildContext context) {
    final design = AdaptiveDesign.of(context);

    final theme = Theme.of(context);

    final colors = WorkspaceColors.of(context);

    final spacing = design.spacing;

    final radius = design.geometry.controlBorder;

    final accent = family.accent(theme.brightness);

    final reduced = AppearanceScope.settingsOf(
      context,
    ).reduceTransparency;

    return Semantics(
      button: true,
      selected: selected,
      inMutuallyExclusiveGroup: true,
      label: label,
      onTap: onPressed,
      excludeSemantics: true,
      child: Material(
        type: MaterialType.transparency,
        child: InkWell(
          borderRadius: radius,
          onTap: onPressed,
          hoverColor: accent.withValues(alpha: .045),
          focusColor: accent.withValues(alpha: .10),
          highlightColor: accent.withValues(alpha: .08),
          splashColor: accent.withValues(alpha: .12),
          child: Padding(
            padding: EdgeInsets.all(spacing.xxs),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                ElectricBorder(
                  key: ValueKey(
                    'theme-preview-electric-${mode.name}',
                  ),
                  borderRadius: radius,
                  color: accent,
                  child: DecoratedBox(
                    decoration: BoxDecoration(
                      borderRadius: radius,
                      border: Border.all(
                        color: selected
                            ? accent
                            : colors.navigationEdge,
                        width: selected
                            ? AppStroke.focus
                            : AppStroke.normal,
                      ),
                      boxShadow: reduced
                          ? const []
                          : [
                              BoxShadow(
                                color: (
                                  selected
                                      ? accent
                                      : colors.navigationShadow
                                ).withValues(
                                  alpha: selected ? .16 : .07,
                                ),
                                blurRadius: spacing.sm,
                                offset: Offset(
                                  0,
                                  spacing.xxs,
                                ),
                              ),
                            ],
                    ),
                    child: Padding(
                      padding: EdgeInsets.all(spacing.xxs),
                      child: ClipRRect(
                        borderRadius: radius,
                        child: AspectRatio(
                          aspectRatio: 5 / 3,
                          child: RepaintBoundary(
                            key: ValueKey(
                              'theme-preview-window-${mode.name}',
                            ),
                            child: CustomPaint(
                              painter: ThemeWindowPainter(
                                family: family,
                                mode: mode,
                                reducedTransparency: reduced,
                              ),
                            ),
                          ),
                        ),
                      ),
                    ),
                  ),
                ),

                SizedBox(height: spacing.xs),

                Row(
                  children: [
                    Icon(
                      selected
                          ? Icons.radio_button_checked_rounded
                          : Icons.radio_button_unchecked_rounded,
                      size: design.icons.normal,
                      color: selected
                          ? accent
                          : theme.colorScheme.onSurfaceVariant,
                    ),

                    SizedBox(width: spacing.xs),

                    Expanded(
                      child: Text(
                        label,
                        style: theme.textTheme.bodyLarge,
                        softWrap: true,
                      ),
                    ),
                  ],
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class ThemeWindowPainter extends CustomPainter {
  const ThemeWindowPainter({
    required this.family,
    required this.mode,
    required this.reducedTransparency,
  });

  final ThemeFamily family;
  final ThemeMode mode;
  final bool reducedTransparency;

  @override
  void paint(Canvas canvas, Size size) {
    if (size.isEmpty ||
        !size.width.isFinite ||
        !size.height.isFinite) {
      return;
    }

    switch (mode) {
      case ThemeMode.light:
        _paintWindow(
          canvas,
          size,
          Brightness.light,
        );

      case ThemeMode.dark:
        _paintWindow(
          canvas,
          size,
          Brightness.dark,
        );

      case ThemeMode.system:
        _paintSystemWindow(canvas, size);
    }
  }

  void _paintSystemWindow(
    Canvas canvas,
    Size size,
  ) {
    _paintWindow(
      canvas,
      size,
      Brightness.light,
    );

    final start = Offset(
      size.width * .64,
      0,
    );

    final end = Offset(
      size.width * .36,
      size.height,
    );

    final right = Path()
      ..moveTo(start.dx, start.dy)
      ..lineTo(size.width, 0)
      ..lineTo(size.width, size.height)
      ..lineTo(end.dx, end.dy)
      ..close();

    canvas.save();

    canvas.clipPath(right);

    _paintWindow(
      canvas,
      size,
      Brightness.dark,
    );

    canvas.restore();

    canvas.drawLine(
      start,
      end,
      Paint()
        ..strokeWidth = size.shortestSide * .012
        ..color = Colors.white.withValues(alpha: .72)
        ..isAntiAlias = true,
    );
  }

  void _paintWindow(
    Canvas canvas,
    Size size,
    Brightness brightness,
  ) {
    final colors = AppPalettes.resolve(
      family,
      brightness,
    );

    final dark = brightness == Brightness.dark;

    final accent = family.accent(brightness);

    final bounds = Offset.zero & size;

    final width = size.width;
    final height = size.height;

    final background = colors.canvas;

    final sidebar = Color.lerp(
      colors.surface,
      accent,
      dark ? .045 : .035,
    )!;

    final header = Color.lerp(
      colors.panel,
      accent,
      dark ? .075 : .055,
    )!;

    final divider = colors.muted.withValues(
      alpha: dark ? .20 : .16,
    );

    canvas.drawRect(
      bounds,
      Paint()..color = background,
    );

    canvas.drawRect(
      Rect.fromLTWH(
        0,
        0,
        width * .32,
        height,
      ),
      Paint()..color = sidebar,
    );

    canvas.drawRect(
      Rect.fromLTWH(
        0,
        0,
        width,
        height * .23,
      ),
      Paint()..color = header,
    );

    if (!reducedTransparency) {
      final reflection = LinearGradient(
        begin: Alignment.topLeft,
        end: Alignment.bottomRight,
        colors: [
          Colors.white.withValues(
            alpha: dark ? .065 : .34,
          ),
          Colors.transparent,
          accent.withValues(alpha: .055),
        ],
      );

      canvas.drawRect(
        bounds,
        Paint()
          ..shader = reflection.createShader(bounds),
      );
    }

    final dividerPaint = Paint()
      ..color = divider
      ..strokeWidth = height * .009
      ..isAntiAlias = true;

    canvas.drawLine(
      Offset(width * .32, height * .23),
      Offset(width * .32, height),
      dividerPaint,
    );

    canvas.drawLine(
      Offset(0, height * .23),
      Offset(width, height * .23),
      dividerPaint,
    );

    final dots = [
      colors.success,
      colors.warning,
      accent,
    ];

    for (var index = 0; index < dots.length; index++) {
      canvas.drawCircle(
        Offset(
          width * (.075 + index * .075),
          height * .115,
        ),
        height * .032,
        Paint()
          ..color = dots[index]
          ..isAntiAlias = true,
      );
    }

    void bar({
      required double x,
      required double y,
      required double length,
      required double thickness,
      required Color color,
    }) {
      final rect = Rect.fromLTWH(
        width * x,
        height * y,
        width * length,
        height * thickness,
      );

      canvas.drawRRect(
        RRect.fromRectAndRadius(
          rect,
          Radius.circular(rect.height / 2),
        ),
        Paint()
          ..color = color
          ..isAntiAlias = true,
      );
    }

    bar(
      x: .075,
      y: .37,
      length: .17,
      thickness: .065,
      color: accent,
    );

    bar(
      x: .075,
      y: .54,
      length: .145,
      thickness: .06,
      color: colors.muted.withValues(alpha: .65),
    );

    bar(
      x: .075,
      y: .705,
      length: .12,
      thickness: .06,
      color: colors.muted.withValues(alpha: .45),
    );

    bar(
      x: .415,
      y: .37,
      length: .445,
      thickness: .065,
      color: colors.text.withValues(
        alpha: dark ? .74 : .76,
      ),
    );

    bar(
      x: .415,
      y: .54,
      length: .355,
      thickness: .06,
      color: colors.muted.withValues(alpha: .70),
    );

    bar(
      x: .415,
      y: .705,
      length: .245,
      thickness: .06,
      color: accent.withValues(alpha: .76),
    );
  }

  @override
  bool shouldRepaint(
    covariant ThemeWindowPainter oldDelegate,
  ) {
    return oldDelegate.family != family ||
        oldDelegate.mode != mode ||
        oldDelegate.reducedTransparency !=
            reducedTransparency;
  }
}
