import 'package:flutter/material.dart';

import '../../design_system/components/brand.dart';
import '../../design_system/components/controls.dart';
import '../../design_system/components/glass_navigation_item.dart';
import '../../design_system/motion/motion_policy.dart';
import '../../design_system/surfaces/navigation_island.dart';
import '../../design_system/tokens/geometry.dart';
import '../../design_system/tokens/workspace_colors.dart';
import '../../design_system/tokens/workspace_geometry.dart';
import '../navigation/workspace_navigation.dart';

class WorkspaceHeader extends StatelessWidget {
  const WorkspaceHeader({
    super.key,
    required this.desktop,
    required this.selected,
    required this.onSelected,
  });

  final bool desktop;

  final WorkspaceDestination selected;

  final ValueChanged<WorkspaceDestination> onSelected;

  @override
  Widget build(BuildContext context) {
    final palette = WorkspaceColors.of(context);

    final actions = Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        _HeaderAction(
          destination: WorkspaceDestination.search,
          selected: selected == WorkspaceDestination.search,
          onPressed: () {
            onSelected(WorkspaceDestination.search);
          },
        ),

        _HeaderAction(
          destination: WorkspaceDestination.settings,
          selected: selected == WorkspaceDestination.settings,
          onPressed: () {
            onSelected(WorkspaceDestination.settings);
          },
        ),
      ],
    );

    return DecoratedBox(
      decoration: BoxDecoration(
        border: Border(
          bottom: BorderSide(
            color: palette.separator,
            width: AppStroke.hairline,
          ),
        ),
      ),
      child: Padding(
        padding: desktop
            ? WorkspaceGeometry.desktopHeaderPadding
            : WorkspaceGeometry.mobileHeaderPadding,
        child: ConstrainedBox(
          constraints: BoxConstraints(
            minHeight: desktop
                ? WorkspaceGeometry.desktopHeaderHeight
                : WorkspaceGeometry.mobileHeaderHeight,
          ),
          child: desktop
              ? _DesktopHeader(
                  selected: selected,
                  onSelected: onSelected,
                  actions: actions,
                )
              : Row(
                  children: [
                    const Expanded(child: AppBrand()),
                    actions,
                  ],
                ),
        ),
      ),
    );
  }
}

class _DesktopHeader extends StatelessWidget {
  const _DesktopHeader({
    required this.selected,
    required this.onSelected,
    required this.actions,
  });

  final WorkspaceDestination selected;

  final ValueChanged<WorkspaceDestination> onSelected;

  final Widget actions;

  @override
  Widget build(BuildContext context) {
    final scaler = MediaQuery.textScalerOf(context);

    final scale = scaler.scale(AppSize.icon) / AppSize.icon;

    return LayoutBuilder(
      builder: (context, constraints) {
        final compact = scale > WorkspaceGeometry.largeTextThreshold;

        return Row(
          children: [
            const SizedBox(
              width: WorkspaceGeometry.desktopBrandWidth,
              child: AppBrand(),
            ),

            Expanded(
              child: Center(
                child: SingleChildScrollView(
                  scrollDirection: Axis.horizontal,
                  child: Row(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      for (final destination in WorkspaceDestination.primary)
                        Padding(
                          padding: const EdgeInsets.symmetric(
                            horizontal: WorkspaceGeometry.navigationGap,
                          ),
                          child: GlassNavigationItem(
                            key: ValueKey(destination),
                            label: destination.label(context),
                            icon: destination.icon,
                            selectedIcon: destination.selectedIcon,
                            selected: destination == selected,
                            accent: destination.accent(context),
                            mobile: false,
                            showLabel: !compact,
                            onPressed: () {
                              onSelected(destination);
                            },
                          ),
                        ),
                    ],
                  ),
                ),
              ),
            ),

            SizedBox(
              width: WorkspaceGeometry.desktopActionWidth,
              child: Align(alignment: Alignment.centerRight, child: actions),
            ),
          ],
        );
      },
    );
  }
}

class _HeaderAction extends StatelessWidget {
  const _HeaderAction({
    required this.destination,
    required this.selected,
    required this.onPressed,
  });

  final WorkspaceDestination destination;

  final bool selected;

  final VoidCallback onPressed;

  @override
  Widget build(BuildContext context) {
    final motion = MotionPolicy.of(context);

    final accent = destination.accent(context);

    return Semantics(
      selected: selected,
      child: AnimatedContainer(
        duration: motion.duration(WorkspaceMotion.selection),
        curve: WorkspaceMotion.selectionCurve,
        decoration: BoxDecoration(
          shape: BoxShape.circle,
          color: selected
              ? accent.withValues(alpha: WorkspaceGeometry.accentOpacity)
              : Colors.transparent,
          border: Border.all(
            width: AppStroke.hairline,
            color: selected
                ? accent.withValues(
                    alpha: WorkspaceGeometry.selectedEdgeOpacity,
                  )
                : Colors.transparent,
          ),
        ),
        child: AppIconButton(
          label: destination.label(context),
          icon: selected ? destination.selectedIcon : destination.icon,
          onPressed: onPressed,
        ),
      ),
    );
  }
}

class WorkspaceBottomNavigation extends StatelessWidget {
  const WorkspaceBottomNavigation({
    super.key,
    required this.selected,
    required this.onSelected,
  });

  final WorkspaceDestination selected;

  final ValueChanged<WorkspaceDestination> onSelected;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: WorkspaceGeometry.mobileIslandMargin,
      child: Center(
        heightFactor: 1,
        child: ConstrainedBox(
          constraints: const BoxConstraints(
            maxWidth: WorkspaceGeometry.maximumMobileNavigationWidth,
          ),
          child: NavigationIsland(
            child: LayoutBuilder(
              builder: (context, constraints) {
                final destinations = WorkspaceDestination.primary;

                final availableWidth =
                    constraints.maxWidth / destinations.length;

                final showLabels = _labelsFit(context, availableWidth);

                return Row(
                  children: [
                    for (final destination in destinations)
                      Expanded(
                        child: GlassNavigationItem(
                          key: ValueKey(destination),
                          label: destination.label(context),
                          icon: destination.icon,
                          selectedIcon: destination.selectedIcon,
                          selected: selected == destination,
                          accent: destination.accent(context),
                          mobile: true,
                          showLabel: showLabels,
                          onPressed: () {
                            onSelected(destination);
                          },
                        ),
                      ),
                  ],
                );
              },
            ),
          ),
        ),
      ),
    );
  }

  bool _labelsFit(BuildContext context, double availableWidth) {
    final style = Theme.of(context).textTheme.labelSmall;

    final scaler = MediaQuery.textScalerOf(context);

    final direction = Directionality.of(context);

    for (final destination in WorkspaceDestination.primary) {
      final painter = TextPainter(
        text: TextSpan(
          text: destination.label(context),
          style: style?.copyWith(fontWeight: FontWeight.w600),
        ),
        textDirection: direction,
        textScaler: scaler,
        locale: Localizations.localeOf(context),
        maxLines: 1,
      );

      painter.layout();

      final requiredWidth =
          painter.width +
          WorkspaceGeometry.mobileItemPadding.horizontal +
          AppStroke.focus * 2;

      painter.dispose();

      if (requiredWidth > availableWidth) {
        return false;
      }
    }

    return true;
  }
}
