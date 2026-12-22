import 'package:flutter/material.dart';

import '../motion/motion_policy.dart';
import '../tokens/colors.dart';
import '../tokens/geometry.dart';
import '../tokens/glass.dart';
import '../tokens/motion.dart';

enum AppButtonVariant { primary, secondary }

class AppButton extends StatelessWidget {
  const AppButton({
    super.key,
    required this.label,
    required this.onPressed,
    this.icon,
    this.variant = AppButtonVariant.primary,
  });

  final String label;
  final VoidCallback? onPressed;
  final IconData? icon;
  final AppButtonVariant variant;

  @override
  Widget build(BuildContext context) {
    final text = Text(label);

    if (variant == AppButtonVariant.secondary) {
      if (icon != null) {
        return OutlinedButton.icon(
          onPressed: onPressed,
          icon: Icon(icon),
          label: text,
        );
      }

      return OutlinedButton(onPressed: onPressed, child: text);
    }

    final colors = AppColors.of(context);

    final dark = Theme.of(context).brightness == Brightness.dark;

    final gradientEnabled = dark && onPressed != null;

    final style = gradientEnabled
        ? FilledButton.styleFrom(
            backgroundColor: Colors.transparent,
            shadowColor: Colors.transparent,
          )
        : null;

    final button = icon != null
        ? FilledButton.icon(
            onPressed: onPressed,
            style: style,
            icon: Icon(icon),
            label: text,
          )
        : FilledButton(onPressed: onPressed, style: style, child: text);

    if (!gradientEnabled) {
      return button;
    }

    return DecoratedBox(
      decoration: BoxDecoration(
        borderRadius: AppRadius.controlBorder,
        gradient: LinearGradient(
          begin: Alignment.topCenter,
          end: Alignment.bottomCenter,
          colors: [
            Color.lerp(
              colors.action,
              colors.highlight,
              AppGlass.buttonHighlightMix,
            )!,
            colors.action,
          ],
        ),
      ),
      child: button,
    );
  }
}

class AppIconButton extends StatelessWidget {
  const AppIconButton({
    super.key,
    required this.icon,
    required this.label,
    required this.onPressed,
  });

  final IconData icon;
  final String label;
  final VoidCallback? onPressed;

  @override
  Widget build(BuildContext context) {
    return IconButton(tooltip: label, onPressed: onPressed, icon: Icon(icon));
  }
}

class AppTextField extends StatelessWidget {
  const AppTextField({
    super.key,
    required this.label,
    this.controller,
    this.hint,
    this.error,
    this.onChanged,
    this.prefixIcon,
    this.obscureText = false,
    this.enabled = true,
  });

  final String label;
  final TextEditingController? controller;
  final String? hint;
  final String? error;
  final ValueChanged<String>? onChanged;
  final IconData? prefixIcon;
  final bool obscureText;
  final bool enabled;

  @override
  Widget build(BuildContext context) {
    return TextField(
      controller: controller,
      enabled: enabled,
      obscureText: obscureText,
      onChanged: onChanged,
      decoration: InputDecoration(
        labelText: label,
        hintText: hint,
        errorText: error,
        prefixIcon: prefixIcon == null ? null : Icon(prefixIcon),
      ),
    );
  }
}

class AppNavigationItem extends StatefulWidget {
  const AppNavigationItem({
    super.key,
    required this.label,
    required this.icon,
    required this.selected,
    required this.onPressed,
  });

  final String label;
  final IconData icon;
  final bool selected;
  final VoidCallback onPressed;

  @override
  State<AppNavigationItem> createState() => _AppNavigationItemState();
}

class _AppNavigationItemState extends State<AppNavigationItem> {
  bool _focused = false;
  bool _hovered = false;

  @override
  Widget build(BuildContext context) {
    final colors = AppColors.of(context);
    final textTheme = Theme.of(context).textTheme;

    final policy = MotionPolicy.of(context);

    final active = widget.selected || _hovered;

    final foreground = widget.selected ? colors.text : colors.muted;

    final borderColor = _focused
        ? colors.focus
        : widget.selected
        ? colors.accent.withValues(alpha: AppGlass.strongRimOpacity)
        : Colors.transparent;

    return Semantics(
      selected: widget.selected,
      button: true,
      child: Material(
        color: Colors.transparent,
        child: InkWell(
          onTap: widget.onPressed,
          onFocusChange: (focused) {
            setState(() => _focused = focused);
          },
          onHover: (hovered) {
            setState(() => _hovered = hovered);
          },
          borderRadius: AppRadius.controlBorder,
          child: AnimatedContainer(
            duration: policy.duration(AppMotion.control),
            curve: AppMotion.standard,
            constraints: const BoxConstraints(
              minHeight: AppSize.minimumTouchTarget,
            ),
            padding: const EdgeInsets.symmetric(
              horizontal: AppSpace.sm,
              vertical: AppSpace.xs,
            ),
            decoration: BoxDecoration(
              borderRadius: AppRadius.controlBorder,
              color: active
                  ? colors.accent.withValues(
                      alpha: AppGlass.selectedTintOpacity,
                    )
                  : Colors.transparent,
              border: Border.all(
                color: borderColor,
                width: _focused ? AppStroke.focus : AppStroke.hairline,
              ),
            ),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                Icon(widget.icon, size: AppSize.iconSmall, color: foreground),

                const SizedBox(width: AppSpace.xs),

                Text(
                  widget.label,
                  style: textTheme.labelMedium?.copyWith(color: foreground),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
