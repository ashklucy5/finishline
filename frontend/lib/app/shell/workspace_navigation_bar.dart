import 'package:flutter/material.dart';

import '../../design_system/components/brand.dart';
import '../../design_system/components/controls.dart';
import '../../design_system/motion/motion_policy.dart';
import '../../design_system/tokens/colors.dart';
import '../../design_system/tokens/geometry.dart';
import '../../design_system/tokens/glass.dart';
import '../../design_system/tokens/motion.dart';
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
    final actions = Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        _action(WorkspaceDestination.search, 'Search'),

        _action(WorkspaceDestination.settings, 'Settings'),
      ],
    );

    if (!desktop) {
      return Row(
        children: [
          const Expanded(child: AppBrand()),

          actions,
        ],
      );
    }

    return Wrap(
      alignment: WrapAlignment.spaceBetween,
      crossAxisAlignment: WrapCrossAlignment.center,
      spacing: AppSpace.md,
      runSpacing: AppSpace.xs,
      children: [
        const AppBrand(),

        Wrap(
          spacing: AppSpace.xxs,
          runSpacing: AppSpace.xxs,
          children: [
            for (final destination in WorkspaceDestination.primary)
              AppNavigationItem(
                key: ValueKey(destination),
                label: destination.label,
                icon: destination.icon,
                selected: selected == destination,
                onPressed: () {
                  onSelected(destination);
                },
              ),
          ],
        ),

        actions,
      ],
    );
  }

  Widget _action(WorkspaceDestination destination, String label) {
    return _HeaderAction(
      destination: destination,
      selected: selected == destination,
      label: label,
      onPressed: () {
        onSelected(destination);
      },
    );
  }
}

class _HeaderAction extends StatelessWidget {
  const _HeaderAction({
    required this.destination,
    required this.selected,
    required this.label,
    required this.onPressed,
  });

  final WorkspaceDestination destination;
  final bool selected;
  final String label;
  final VoidCallback onPressed;

  @override
  Widget build(BuildContext context) {
    final colors = AppColors.of(context);
    final motion = MotionPolicy.of(context);

    return Semantics(
      selected: selected,
      child: AnimatedContainer(
        duration: motion.duration(AppMotion.control),
        curve: AppMotion.standard,
        decoration: BoxDecoration(
          borderRadius: AppRadius.controlBorder,
          color: selected
              ? colors.accent.withValues(alpha: AppGlass.selectedTintOpacity)
              : Colors.transparent,
          border: Border.all(
            color: selected
                ? colors.accent.withValues(alpha: AppGlass.strongRimOpacity)
                : Colors.transparent,
            width: AppStroke.hairline,
          ),
        ),
        child: AppIconButton(
          icon: destination.icon,
          label: label,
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
    return Row(
      crossAxisAlignment: CrossAxisAlignment.center,
      children: [
        for (final destination in WorkspaceDestination.primary)
          Expanded(
            child: _MobileDestination(
              key: ValueKey(destination),
              destination: destination,
              selected: selected == destination,
              onPressed: () {
                onSelected(destination);
              },
            ),
          ),
      ],
    );
  }
}

class _MobileDestination extends StatelessWidget {
  const _MobileDestination({
    super.key,
    required this.destination,
    required this.selected,
    required this.onPressed,
  });

  final WorkspaceDestination destination;
  final bool selected;
  final VoidCallback onPressed;

  @override
  Widget build(BuildContext context) {
    final colors = AppColors.of(context);
    final motion = MotionPolicy.of(context);

    final foreground = selected ? colors.focus : colors.muted;

    return Semantics(
      button: true,
      selected: selected,
      label: destination.label,
      child: Material(
        color: Colors.transparent,
        child: InkWell(
          onTap: onPressed,
          borderRadius: AppRadius.controlBorder,
          child: AnimatedContainer(
            duration: motion.duration(AppMotion.control),
            curve: AppMotion.standard,
            constraints: const BoxConstraints(
              minHeight: AppSize.minimumTouchTarget,
            ),
            padding: const EdgeInsets.symmetric(
              horizontal: AppSpace.xxs,
              vertical: AppSpace.xs,
            ),
            decoration: BoxDecoration(
              borderRadius: AppRadius.controlBorder,
              color: selected
                  ? colors.accent.withValues(
                      alpha: AppGlass.selectedTintOpacity,
                    )
                  : Colors.transparent,
              border: Border.all(
                color: selected
                    ? colors.accent.withValues(alpha: AppGlass.strongRimOpacity)
                    : Colors.transparent,
                width: AppStroke.hairline,
              ),
            ),
            child: ExcludeSemantics(
              child: Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Icon(destination.icon, size: AppSize.icon, color: foreground),

                  const SizedBox(height: AppSpace.xxs),

                  Text(
                    destination.label,
                    textAlign: TextAlign.center,
                    maxLines: 2,
                    overflow: TextOverflow.ellipsis,
                    style: Theme.of(
                      context,
                    ).textTheme.labelSmall?.copyWith(color: foreground),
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
