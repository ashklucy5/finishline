import 'package:flutter/material.dart';

import '../../../design_system/surfaces/electric_border.dart';
import '../../../design_system/theme/appearance.dart';
import '../../../design_system/tokens/map_tokens.dart';

class MapGlass extends StatelessWidget {
  const MapGlass({
    super.key,
    required this.child,
    this.padding = EdgeInsets.zero,
    this.onTap,
    this.highlight,
    this.radius = 28,
    this.emphasized = false,
  });

  final Widget child;

  final EdgeInsetsGeometry padding;

  final VoidCallback? onTap;

  final Color? highlight;

  final double radius;

  final bool emphasized;

  @override
  Widget build(BuildContext context) {
    final palette = MapPalette.of(context);

    final dark =
        Theme.of(context).brightness == Brightness.dark;

    final reduced = AppearanceScope.settingsOf(
      context,
    ).reduceTransparency;

    final border = BorderRadius.circular(radius);

    final content = DecoratedBox(
      decoration: BoxDecoration(
        borderRadius: border,
        color: reduced ? palette.surface : null,
        gradient: reduced
            ? null
            : LinearGradient(
                begin: Alignment.topLeft,
                end: Alignment.bottomRight,
                colors: [
                  palette.surfaceHighlight,
                  palette.surface,
                  palette.surfaceShadow,
                  palette.surface,
                ],
                stops: const [
                  0,
                  .35,
                  .82,
                  1,
                ],
              ),
        border: Border.all(
          color: palette.edge.withValues(
            alpha: dark ? .78 : .82,
          ),
          width: emphasized ? 1.15 : .85,
        ),
        boxShadow: reduced
            ? null
            : [
                BoxShadow(
                  color: palette.shadow,
                  offset: const Offset(0, 3),
                  blurRadius: emphasized ? 12 : 8,
                  spreadRadius: -2,
                ),
              ],
      ),
      child: Material(
        type: MaterialType.transparency,
        child: InkWell(
          onTap: onTap,
          borderRadius: border,
          child: Padding(
            padding: padding,
            child: child,
          ),
        ),
      ),
    );

    if (onTap == null) {
      return content;
    }

    return ElectricBorder(
      enabled: true,
      borderRadius: border,
      color: highlight,
      child: content,
    );
  }
}

class MapIconControl extends StatelessWidget {
  const MapIconControl({
    super.key,
    required this.icon,
    required this.label,
    required this.onPressed,
    this.size = 42,
  });

  final IconData icon;

  final String label;

  final VoidCallback? onPressed;

  final double size;

  @override
  Widget build(BuildContext context) {
    final palette = MapPalette.of(context);

    return Tooltip(
      message: label,
      child: ElectricBorder(
        enabled: onPressed != null,
        borderRadius: BorderRadius.circular(size / 2),
        child: SizedBox.square(
          dimension: size,
          child: IconButton(
            onPressed: onPressed,
            padding: EdgeInsets.zero,
            constraints: BoxConstraints.tightFor(
              width: size,
              height: size,
            ),
            style: IconButton.styleFrom(
              minimumSize: Size.square(size),
              maximumSize: Size.square(size),
              tapTargetSize: MaterialTapTargetSize.shrinkWrap,
              padding: EdgeInsets.zero,
            ),
            icon: Icon(
              icon,
              color: onPressed == null
                  ? palette.muted.withValues(alpha: .4)
                  : palette.text,
              size: MapGeometry.iconSize(context),
            ),
          ),
        ),
      ),
    );
  }
}

class MapSeparator extends StatelessWidget {
  const MapSeparator({super.key});

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      width: 1,
      height: 20,
      child: ColoredBox(
        color: MapPalette.of(context)
            .edge
            .withValues(alpha: .48),
      ),
    );
  }
}

class MapTextControl extends StatelessWidget {
  const MapTextControl({
    super.key,
    required this.label,
    required this.onPressed,
    this.icon,
    this.emphasized = false,
  });

  final String label;

  final VoidCallback? onPressed;

  final IconData? icon;

  final bool emphasized;

  @override
  Widget build(BuildContext context) {
    final palette = MapPalette.of(context);

    return MapGlass(
      onTap: onPressed,
      emphasized: emphasized,
      padding: const EdgeInsets.symmetric(
        horizontal: 16,
      ),
      child: ConstrainedBox(
        constraints: BoxConstraints(
          minHeight: MapGeometry.controlHeight(context) - 4,
        ),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            if (icon != null) ...[
              Icon(
                icon,
                size: MapGeometry.iconSize(context),
                color: palette.text,
              ),
              const SizedBox(width: 7),
            ],
            Flexible(
              child: Text(
                label,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: MapGeometry.bodyStyle(context).copyWith(
                  fontWeight: emphasized
                      ? FontWeight.w600
                      : FontWeight.w500,
                  color: onPressed == null
                      ? palette.muted
                      : palette.text,
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}
