import 'dart:math' as math;

import 'package:flutter/material.dart';

import '../../../design_system/localization/localization_extension.dart';
import '../../../design_system/theme/appearance.dart';
import '../../../design_system/tokens/workspace_colors.dart';

import 'focus_strings.dart';

class FocusControls extends StatelessWidget {
  const FocusControls({
    super.key,
    required this.timerDiameter,
    required this.active,
    required this.paused,
    required this.onPrimary,
    required this.onStop,
    required this.onMore,
    required this.onDuration,
  });

  final double timerDiameter;

  final bool active;
  final bool paused;

  final VoidCallback? onPrimary;
  final VoidCallback? onStop;
  final VoidCallback? onMore;
  final VoidCallback? onDuration;

  @override
  Widget build(BuildContext context) {
    final l10n = context.l10n;
    final strings = FocusStrings.of(context);

    final primaryLabel = !active
        ? l10n.startFocus
        : paused
            ? l10n.resumeFocus
            : l10n.pauseFocus;

    return LayoutBuilder(
      builder: (context, constraints) {
        final width = constraints.maxWidth;

        final primary = math.min(
          width * .29,
          (timerDiameter * .285)
              .clamp(66.0, 106.0)
              .toDouble(),
        );

        final secondary = math.min(
          width * .20,
          (primary * .65)
              .clamp(42.0, 68.0)
              .toDouble(),
        );

        final availableGap = math.max(
          0.0,
          (width -
                  math.max(48.0, primary) -
                  math.max(48.0, secondary) * 2) /
              2,
        );

        final gap = math.min(
          availableGap,
          timerDiameter * .096,
        );

        return Row(
          key: const ValueKey('focus-controls'),
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            _FocusButton(
              key: ValueKey(
                active
                    ? 'focus-stop'
                    : 'focus-duration',
              ),
              label: active
                  ? l10n.endFocus
                  : strings.duration,
              diameter: secondary,
              icon: active
                  ? Icons.stop_outlined
                  : Icons.timer_outlined,
              onPressed: active
                  ? onStop
                  : onDuration,
            ),
            SizedBox(width: gap),
            _FocusButton(
              key: const ValueKey('focus-primary'),
              label: primaryLabel,
              diameter: primary,
              prominent: true,
              icon: active && !paused
                  ? Icons.pause_rounded
                  : Icons.play_arrow_rounded,
              onPressed: onPrimary,
            ),
            SizedBox(width: gap),
            _FocusButton(
              key: const ValueKey('focus-more'),
              label: strings.more,
              diameter: secondary,
              icon: Icons.more_horiz_rounded,
              onPressed: onMore,
            ),
          ],
        );
      },
    );
  }
}

class _FocusButton extends StatelessWidget {
  const _FocusButton({
    super.key,
    required this.label,
    required this.diameter,
    required this.icon,
    required this.onPressed,
    this.prominent = false,
  });

  final String label;
  final double diameter;
  final IconData icon;
  final VoidCallback? onPressed;
  final bool prominent;

  @override
  Widget build(BuildContext context) {
    final dark = Theme.of(context).brightness ==
        Brightness.dark;

    final solid = AppearanceScope.settingsOf(
      context,
    ).reduceTransparency;

    final palette = WorkspaceColors.of(context);

    final foreground = dark
        ? const Color(0xFFF5F6F7)
        : const Color(0xFF242428);

    final edge = dark
        ? Colors.white.withValues(
            alpha: prominent ? .32 : .17,
          )
        : const Color(0xFFDCE0E5);

    final gradient = dark
        ? prominent
            ? const [
                Color(0xFF484C50),
                Color(0xFF2B2E32),
                Color(0xFF24272A),
              ]
            : const [
                Color(0xFF34373B),
                Color(0xFF26282B),
                Color(0xFF222428),
              ]
        : const [
            Color(0xFFFFFFFF),
            Color(0xFFFDFDFE),
            Color(0xFFF1F3F5),
          ];

    final target = math.max(48.0, diameter);

    return Semantics(
      button: true,
      enabled: onPressed != null,
      label: label,
      excludeSemantics: true,
      onTap: onPressed,
      child: Tooltip(
        message: label,
        child: SizedBox.square(
          dimension: target,
          child: Material(
            type: MaterialType.transparency,
            child: InkWell(
              customBorder: const CircleBorder(),
              onTap: onPressed,
              child: Center(
                child: Opacity(
                  opacity: onPressed == null ? .42 : 1,
                  child: Container(
                    width: diameter,
                    height: diameter,
                    decoration: BoxDecoration(
                      shape: BoxShape.circle,
                      color: solid
                          ? palette.navigation
                          : null,
                      gradient: solid
                          ? null
                          : LinearGradient(
                              begin: Alignment.topLeft,
                              end: Alignment.bottomRight,
                              colors: gradient,
                            ),
                      border: Border.all(
                        color: edge,
                        width: .9,
                      ),
                      boxShadow: solid
                          ? const []
                          : [
                              BoxShadow(
                                color: Colors.black.withValues(
                                  alpha: dark ? .20 : .09,
                                ),
                                blurRadius:
                                    diameter * .18,
                                offset: Offset(
                                  0,
                                  diameter * .075,
                                ),
                              ),
                              if (!dark)
                                BoxShadow(
                                  color: Colors.white
                                      .withValues(alpha: .9),
                                  blurRadius: diameter * .10,
                                  offset: Offset(
                                    0,
                                    -diameter * .03,
                                  ),
                                ),
                            ],
                    ),
                    child: Icon(
                      icon,
                      size: diameter *
                          (prominent ? .44 : .45),
                      color: foreground,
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

class FocusProjectSelector extends StatelessWidget {
  const FocusProjectSelector({
    super.key,
    required this.title,
    required this.onPressed,
    required this.fontSize,
  });

  final String title;
  final VoidCallback? onPressed;
  final double fontSize;

  @override
  Widget build(BuildContext context) {
    final palette = WorkspaceColors.of(context);

    return Semantics(
      button: true,
      label: title,
      child: Material(
        type: MaterialType.transparency,
        child: InkWell(
          key: const ValueKey('focus-project'),
          borderRadius: BorderRadius.circular(24),
          onTap: onPressed,
          child: Padding(
            padding: EdgeInsets.symmetric(
              horizontal: fontSize,
              vertical: fontSize * .65,
            ),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                Container(
                  width: fontSize * .57,
                  height: fontSize * .57,
                  decoration: BoxDecoration(
                    color: palette.projectOne,
                    shape: BoxShape.circle,
                  ),
                ),
                SizedBox(width: fontSize * .57),
                Flexible(
                  child: Text(
                    title,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: TextStyle(
                      fontSize: fontSize,
                      fontWeight: FontWeight.w500,
                    ),
                  ),
                ),
                if (onPressed != null) ...[
                  SizedBox(width: fontSize * .35),
                  Icon(
                    Icons.keyboard_arrow_down_rounded,
                    size: fontSize * 1.25,
                  ),
                ],
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class FocusUpcoming extends StatelessWidget {
  const FocusUpcoming({
    super.key,
    required this.title,
    required this.onPressed,
    required this.fontSize,
  });

  final String? title;
  final VoidCallback? onPressed;
  final double fontSize;

  @override
  Widget build(BuildContext context) {
    final strings = FocusStrings.of(context);

    final label = title == null
        ? strings.noUpcoming
        : strings.upcoming(title!);

    return Material(
      type: MaterialType.transparency,
      child: InkWell(
        key: const ValueKey('focus-upcoming'),
        onTap: onPressed,
        borderRadius: BorderRadius.circular(20),
        child: ConstrainedBox(
          constraints: const BoxConstraints(
            minHeight: 48,
          ),
          child: Padding(
            padding: const EdgeInsets.symmetric(
              horizontal: 12,
              vertical: 8,
            ),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                if (onPressed != null) ...[
                  Icon(
                    Icons.keyboard_arrow_down_rounded,
                    size: fontSize * 1.25,
                  ),
                  const SizedBox(width: 6),
                ],
                Flexible(
                  child: Text(
                    label,
                    maxLines: 2,
                    overflow: TextOverflow.ellipsis,
                    textAlign: TextAlign.center,
                    style: TextStyle(
                      fontSize: fontSize,
                      fontWeight: FontWeight.w400,
                      height: 1.25,
                      color: Theme.of(context)
                          .colorScheme
                          .onSurface
                          .withValues(
                            alpha: title == null ? .60 : .90,
                          ),
                    ),
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
