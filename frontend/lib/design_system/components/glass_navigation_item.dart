import 'package:flutter/material.dart';

import '../adaptive/adaptive_design.dart';
import '../motion/motion_policy.dart';
import '../theme/appearance.dart';
import '../tokens/colors.dart';
import '../tokens/geometry.dart';
import '../tokens/workspace_colors.dart';
import '../tokens/workspace_geometry.dart';

class GlassNavigationItem extends StatefulWidget {
  const GlassNavigationItem({
    super.key,
    required this.label,
    required this.icon,
    required this.selectedIcon,
    required this.selected,
    required this.accent,
    required this.onPressed,
    required this.mobile,
    this.showLabel = true,
  });

  final String label;

  final IconData icon;

  final IconData selectedIcon;

  final bool selected;

  final Color accent;

  final VoidCallback onPressed;

  final bool mobile;

  final bool showLabel;

  @override
  State<GlassNavigationItem> createState() {
    return _GlassNavigationItemState();
  }
}

class _GlassNavigationItemState
    extends State<GlassNavigationItem> {
  bool _hovered = false;

  bool _pressed = false;

  bool _focused = false;

  void _setPressed(bool value) {
    if (_pressed == value || !mounted) {
      return;
    }

    setState(() => _pressed = value);
  }

  void _setHovered(bool value) {
    if (_hovered == value || !mounted) {
      return;
    }

    setState(() => _hovered = value);
  }

  void _setFocused(bool value) {
    if (_focused == value || !mounted) {
      return;
    }

    setState(() => _focused = value);
  }

  @override
  Widget build(BuildContext context) {
    final design = AdaptiveDesign.of(context);

    final colors = AppColors.of(context);

    final palette = WorkspaceColors.of(context);

    final motion = MotionPolicy.of(context);

    final appearance = AppearanceScope.settingsOf(context);

    final reduced = appearance.reduceTransparency;

    final selected = widget.selected;

    final foreground = selected
        ? colors.text
        : colors.muted;

    final iconColor = selected
        ? widget.accent
        : colors.muted;

    final radius = widget.mobile
        ? WorkspaceGeometry.selectionBorder
        : WorkspaceGeometry.islandBorder;

    final background = selected
        ? Color.alphaBlend(
            widget.accent.withValues(
              alpha: WorkspaceGeometry.accentOpacity,
            ),
            palette.navigationSelected,
          )
        : _hovered || _focused
            ? Color.alphaBlend(
                widget.accent.withValues(
                  alpha: WorkspaceGeometry.hoverOpacity,
                ),
                palette.navigation,
              )
            : Colors.transparent;

    final edge = _focused
        ? colors.focus
        : selected
            ? widget.accent.withValues(
                alpha: WorkspaceGeometry.selectedEdgeOpacity,
              )
            : Colors.transparent;

    final labelStyle = widget.mobile
        ? Theme.of(context).textTheme.labelSmall
        : Theme.of(context).textTheme.labelLarge;

    final icon = Icon(
      selected ? widget.selectedIcon : widget.icon,
      color: iconColor,
      size: design.icons.navigation,
    );

    final label = Text(
      widget.label,
      textAlign: TextAlign.center,
      maxLines: 1,
      overflow: TextOverflow.ellipsis,
      style: labelStyle?.copyWith(
        color: foreground,
        fontWeight: selected
            ? FontWeight.w600
            : FontWeight.w400,
      ),
    );

    final content = widget.mobile
        ? Column(
            mainAxisSize: MainAxisSize.min,
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              icon,
              if (widget.showLabel) ...[
                SizedBox(
                  height: design.space(3, 4),
                ),
                label,
              ],
            ],
          )
        : Row(
            mainAxisSize: MainAxisSize.min,
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              icon,
              if (widget.showLabel) ...[
                SizedBox(
                  width: design.spacing.xs,
                ),
                label,
              ],
            ],
          );

    return Semantics(
      button: true,
      selected: selected,
      label: widget.label,
      child: Tooltip(
        message: widget.label,
        excludeFromSemantics: true,
        child: Material(
          color: Colors.transparent,
          child: InkWell(
            onTap: widget.onPressed,
            onHover: _setHovered,
            onFocusChange: _setFocused,
            onHighlightChanged: _setPressed,
            borderRadius: radius,
            splashFactory: NoSplash.splashFactory,
            highlightColor: Colors.transparent,
            hoverColor: Colors.transparent,
            focusColor: Colors.transparent,
            child: AnimatedScale(
              scale: _pressed && motion.transitions
                  ? WorkspaceGeometry.pressedScale
                  : 1,
              duration: motion.duration(
                WorkspaceMotion.feedback,
              ),
              curve: WorkspaceMotion.feedbackCurve,
              child: AnimatedContainer(
                duration: motion.duration(
                  WorkspaceMotion.selection,
                ),
                curve: WorkspaceMotion.selectionCurve,
                alignment: Alignment.center,
                constraints: BoxConstraints(
                  minHeight: widget.mobile
                      ? design.geometry.mobileNavigationHeight
                      : design.geometry.desktopNavigationHeight,
                  minWidth: AppSize.minimumTouchTarget,
                ),
                padding: widget.mobile
                    ? WorkspaceGeometry.mobileItemPadding
                    : EdgeInsets.symmetric(
                        horizontal: design.spacing.sm,
                        vertical: design.spacing.xs,
                      ),
                decoration: BoxDecoration(
                  color: background,
                  borderRadius: radius,
                  border: Border.all(
                    color: edge,
                    width: _focused
                        ? AppStroke.focus
                        : AppStroke.hairline,
                  ),
                  gradient: selected && !reduced
                      ? LinearGradient(
                          begin: Alignment.topLeft,
                          end: Alignment.bottomRight,
                          colors: [
                            palette.reflection.withValues(
                              alpha: WorkspaceGeometry
                                  .reflectionOpacity,
                            ),
                            Colors.transparent,
                            widget.accent.withValues(
                              alpha: WorkspaceGeometry
                                  .inactiveEdgeOpacity,
                            ),
                            palette.reflection.withValues(
                              alpha: WorkspaceGeometry
                                  .inactiveEdgeOpacity,
                            ),
                          ],
                          stops: const [
                            0,
                            .40,
                            .84,
                            1,
                          ],
                        )
                      : null,
                ),
                child: ExcludeSemantics(
                  child: content,
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}
