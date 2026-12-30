import 'package:flutter/material.dart';

import '../../design_system/adaptive/adaptive_design.dart';
import '../../design_system/localization/localization_extension.dart';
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

        final columns = constraints.maxWidth >=
                minimumWidth * choices.length +
                    gap * (choices.length - 1)
            ? choices.length
            : 1;

        final available =
            (constraints.maxWidth - gap * (columns - 1)) / columns;
        final width = desktop && columns > 1
            ? (available * .85).clamp(minimumWidth, available).toDouble()
            : available;

        return Wrap(
          alignment: desktop ? WrapAlignment.spaceBetween : WrapAlignment.start,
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
    required this.mode,
    required this.label,
    required this.selected,
    required this.onPressed,
  });

  final ThemeMode mode;
  final String label;
  final bool selected;
  final VoidCallback onPressed;

  @override
  Widget build(BuildContext context) {
    final design = AdaptiveDesign.of(context);
    final colors = WorkspaceColors.of(context);
    final theme = Theme.of(context);

    final spacing = design.spacing;
    final radius = design.geometry.controlBorder;

    final accent = theme.brightness == Brightness.dark
        ? colors.green
        : colors.lavender;

    return Semantics(
      button: true,
      selected: selected,
      label: label,
      excludeSemantics: true,
      child: Material(
        color: Colors.transparent,
        child: InkWell(
          borderRadius: radius,
          onTap: onPressed,
          child: Padding(
            padding: EdgeInsets.all(spacing.xxs),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                DecoratedBox(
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
                    boxShadow: [
                      BoxShadow(
                        color: (selected
                                ? accent
                                : colors.navigationShadow)
                            .withValues(
                          alpha: selected ? .18 : .08,
                        ),
                        blurRadius: spacing.sm,
                        offset: Offset(0, spacing.xxs),
                      ),
                    ],
                  ),
                  child: Padding(
                    padding: EdgeInsets.all(spacing.xxs),
                    child: ClipRRect(
                      borderRadius: radius,
                      child: AspectRatio(
                        aspectRatio: 5 / 3,
                        child: CustomPaint(
                          painter: _ThemeWindowPainter(
                            mode: mode,
                            darkHost:
                                theme.brightness ==
                                    Brightness.dark,
                            colors: colors,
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

class _ThemeWindowPainter extends CustomPainter {
  const _ThemeWindowPainter({
    required this.mode,
    required this.darkHost,
    required this.colors,
  });

  final ThemeMode mode;
  final bool darkHost;
  final WorkspaceColors colors;

  @override
  void paint(Canvas canvas, Size size) {
    if (size.isEmpty) {
      return;
    }

    final width = size.width;
    final height = size.height;

    final bounds = Offset.zero & size;

    void drawWindow(bool dark) {
      final background = dark
          ? const Color(0xFF252831)
          : darkHost
              ? const Color(0xFF493443)
              : const Color(0xFFF0EDFC);

      final secondary = dark
          ? const Color(0xFF424651)
          : darkHost
              ? const Color(0xFF30252F)
              : const Color(0xFFDFDAF5);

      final ink = dark || darkHost
          ? Colors.white
          : colors.lavender;

      canvas.drawRect(
        bounds,
        Paint()
          ..shader = LinearGradient(
            begin: Alignment.topLeft,
            end: Alignment.bottomRight,
            colors: [secondary, background],
          ).createShader(bounds),
      );

      canvas.drawRect(
        Rect.fromLTWH(
          0,
          0,
          width,
          height * .25,
        ),
        Paint()
          ..color = Colors.white.withValues(alpha: .09),
      );

      canvas.drawLine(
        Offset(width * .34, height * .25),
        Offset(width * .34, height),
        Paint()
          ..strokeWidth = AppStroke.hairline
          ..color = ink.withValues(alpha: .14),
      );

      final dots = [
        colors.mint,
        colors.coral,
        colors.lavender,
      ];

      for (var index = 0; index < dots.length; index++) {
        canvas.drawCircle(
          Offset(
            width * (.09 + index * .08),
            height * .13,
          ),
          height * .034,
          Paint()
            ..color = dots[index].withValues(alpha: .82),
        );
      }

      void bar(
        double x,
        double y,
        double length,
        Color color,
      ) {
        final rect = Rect.fromLTWH(
          width * x,
          height * y,
          width * length,
          height * .065,
        );

        canvas.drawRRect(
          RRect.fromRectAndRadius(
            rect,
            Radius.circular(rect.height / 2),
          ),
          Paint()..color = color,
        );
      }

      bar(.10, .39, .15, colors.mint.withValues(alpha: .7));
      bar(.10, .55, .13, colors.amber.withValues(alpha: .7));
      bar(.10, .71, .12, colors.rose.withValues(alpha: .6));

      bar(.43, .39, .44, ink.withValues(alpha: .42));
      bar(.43, .55, .36, ink.withValues(alpha: .36));
      bar(.43, .71, .24, ink.withValues(alpha: .30));
    }

    switch (mode) {
      case ThemeMode.light:
        drawWindow(false);

      case ThemeMode.dark:
        drawWindow(true);

      case ThemeMode.system:
        drawWindow(false);

        canvas.save();

        canvas.clipPath(
          Path()
            ..moveTo(width * .77, 0)
            ..lineTo(width, 0)
            ..lineTo(width, height)
            ..lineTo(width * .37, height)
            ..close(),
        );

        drawWindow(true);

        canvas.restore();

        canvas.drawLine(
          Offset(width * .77, 0),
          Offset(width * .37, height),
          Paint()
            ..color = Colors.white.withValues(alpha: .65)
            ..strokeWidth = AppStroke.normal,
        );
    }
  }

  @override
  bool shouldRepaint(
    covariant _ThemeWindowPainter oldDelegate,
  ) {
    return oldDelegate.mode != mode ||
        oldDelegate.darkHost != darkHost ||
        oldDelegate.colors != colors;
  }
}
