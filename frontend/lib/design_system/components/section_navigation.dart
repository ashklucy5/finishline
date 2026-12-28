import 'package:flutter/material.dart';

import '../tokens/geometry.dart';
import '../tokens/colors.dart';
import '../tokens/glass.dart';

/// Responsive section navigation: a compact menu on narrow screens
/// when several choices are available; otherwise a scrollable chip row.
class AppSectionTabs<T extends Object> extends StatelessWidget {
  const AppSectionTabs({
    super.key,
    required this.options,
    required this.selected,
    required this.onSelected,
  });

  final Map<T, String> options;
  final T selected;
  final ValueChanged<T>? onSelected;

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (context, constraints) {
        if (constraints.maxWidth < AppBreakpoint.medium && options.length > 3) {
          final colors = AppColors.of(context);

          return DecoratedBox(
            decoration: BoxDecoration(
              color: colors.panel.withValues(alpha: AppGlass.surfaceOpacity),
              borderRadius: AppRadius.controlBorder,
              border: Border.all(
                color: colors.blocked.withValues(alpha: AppGlass.rimOpacity),
              ),
            ),
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: AppSpace.sm),
              child: DropdownButtonHideUnderline(
                child: DropdownButton<T>(
                  isExpanded: true,
                  value: selected,
                  items: [
                    for (final entry in options.entries)
                      DropdownMenuItem<T>(
                        value: entry.key,
                        child: Text(
                          entry.value,
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                  ],
                  onChanged: onSelected == null
                      ? null
                      : (value) {
                          if (value != null) {
                            onSelected!(value);
                          }
                        },
                ),
              ),
            ),
          );
        }

        return SingleChildScrollView(
          scrollDirection: Axis.horizontal,
          child: Row(
            children: [
              for (final entry in options.entries)
                Padding(
                  padding: const EdgeInsets.only(right: AppSpace.xs),
                  child: ChoiceChip(
                    label: Text(entry.value),
                    selected: entry.key == selected,
                    onSelected: onSelected == null
                        ? null
                        : (_) => onSelected!(entry.key),
                  ),
                ),
            ],
          ),
        );
      },
    );
  }
}

/// Secondary evidence and controls are reachable without occupying
/// primary workspace space. Use a stable, record-specific key.
class AppDisclosure extends StatelessWidget {
  const AppDisclosure({
    super.key,
    required this.title,
    required this.child,
    this.icon,
  });

  final String title;
  final Widget child;
  final IconData? icon;

  @override
  Widget build(BuildContext context) {
    return ExpansionTile(
      tilePadding: const EdgeInsets.symmetric(horizontal: AppSpace.sm),
      childrenPadding: const EdgeInsets.only(bottom: AppSpace.xs),
      leading: icon == null ? null : Icon(icon),
      title: Text(title, style: Theme.of(context).textTheme.titleSmall),
      children: [child],
    );
  }
}
