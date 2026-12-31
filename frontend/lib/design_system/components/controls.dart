import 'package:flutter/material.dart';

import '../motion/motion_policy.dart';
import '../surfaces/liquid_control.dart';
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
    this.emphasized = false,
  });

  final String label;
  final VoidCallback? onPressed;
  final IconData? icon;
  final AppButtonVariant variant;
  final bool emphasized;

  @override
  Widget build(BuildContext context) {
    final colors = AppColors.of(context);
    final secondary = variant == AppButtonVariant.secondary;
    final policy = MotionPolicy.of(context);
    final style = ButtonStyle(
      animationDuration: policy.duration(AppMotion.feedback),
      backgroundColor: const WidgetStatePropertyAll(Colors.transparent),
      shadowColor: const WidgetStatePropertyAll(Colors.transparent),
      foregroundColor: WidgetStateProperty.resolveWith<Color>(
        (states) =>
            states.contains(WidgetState.disabled) ? colors.muted : colors.text,
      ),
      side: WidgetStateProperty.resolveWith<BorderSide>((states) {
        if (states.contains(WidgetState.focused)) {
          return BorderSide(color: colors.focus, width: AppStroke.focus);
        }
        return BorderSide(
          color: colors.blocked.withValues(
            alpha: secondary || onPressed == null
                ? AppGlass.rimOpacity
                : AppGlass.controlOpacity,
          ),
          width: AppStroke.hairline,
        );
      }),
    );
    final text = Text(label, textAlign: TextAlign.center);
    final glyph = icon;
    final Widget button;
    if (secondary) {
      button = glyph == null
          ? OutlinedButton(style: style, onPressed: onPressed, child: text)
          : OutlinedButton.icon(
              style: style,
              onPressed: onPressed,
              icon: Icon(glyph, size: AppSize.iconSmall),
              label: text,
            );
    } else {
      button = glyph == null
          ? FilledButton(style: style, onPressed: onPressed, child: text)
          : FilledButton.icon(
              style: style,
              onPressed: onPressed,
              icon: Icon(
                glyph,
                size: AppSize.iconSmall,
                color: onPressed == null ? colors.muted : colors.accent,
              ),

              label: text,
            );
    }
    return LiquidControl(
      enabled: onPressed != null,
      emphasized: emphasized,
      visible: !secondary,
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
    return LiquidControl(
      visible: false,
      enabled: onPressed != null,
      child: IconButton(tooltip: label, onPressed: onPressed, icon: Icon(icon)),
    );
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
          borderRadius: BorderRadius.circular(AppRadius.pill),
          child: LiquidControl(
            visible: active,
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
                borderRadius: BorderRadius.circular(AppRadius.pill),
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
      ),
    );
  }
}
