import 'package:flutter/material.dart';

import '../../design_system/components/controls.dart';
import '../../design_system/surfaces/glass_surface.dart';
import '../../design_system/theme/app_theme.dart';
import '../../design_system/theme/appearance.dart';
import '../../design_system/tokens/colors.dart';
import '../../design_system/tokens/geometry.dart';
import 'settings_components.dart';

class ThemePreviews extends StatelessWidget {
  const ThemePreviews({super.key});

  @override
  Widget build(BuildContext context) {
    final controller = AppearanceScope.of(context);

    return SettingsSection(
      title: 'Theme previews',
      child: LayoutBuilder(
        builder: (context, constraints) {
          final width = constraints.maxWidth < AppSize.preferenceWidth
              ? constraints.maxWidth
              : AppSize.preferenceWidth;

          return Wrap(
            spacing: AppSpace.md,
            runSpacing: AppSpace.md,
            children: [
              for (final family in ThemeFamily.values)
                for (final brightness in Brightness.values)
                  SizedBox(
                    width: width,
                    child: _ThemePreview(
                      family: family,
                      brightness: brightness,
                      selected:
                          controller.value.family == family &&
                          controller.value.mode ==
                              (brightness == Brightness.dark
                                  ? ThemeMode.dark
                                  : ThemeMode.light),
                      onSelected: () {
                        controller.value = controller.value.copyWith(
                          family: family,
                          mode: brightness == Brightness.dark
                              ? ThemeMode.dark
                              : ThemeMode.light,
                        );
                      },
                    ),
                  ),
            ],
          );
        },
      ),
    );
  }
}

class _ThemePreview extends StatelessWidget {
  const _ThemePreview({
    required this.family,
    required this.brightness,
    required this.selected,
    required this.onSelected,
  });

  final ThemeFamily family;
  final Brightness brightness;
  final bool selected;
  final VoidCallback onSelected;

  @override
  Widget build(BuildContext context) {
    final familyName = switch (family) {
      ThemeFamily.champagneGold => 'Champagne Gold',
      ThemeFamily.sunriseCoral => 'Sunrise Coral',
    };

    final mode = brightness == Brightness.dark ? 'Dark' : 'Light';

    return Theme(
      data: AppTheme.build(family, brightness),
      child: Builder(
        builder: (context) {
          final colors = AppColors.of(context);

          return Material(
            color: colors.canvas,
            borderRadius: AppRadius.panelBorder,
            child: GlassSurface(
              role: GlassRole.frame,
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Row(
                    children: [
                      Icon(Icons.flag_outlined, color: colors.action),
                      const SizedBox(width: AppSpace.xs),
                      Expanded(
                        child: Text(
                          'FINISHLINE',
                          style: Theme.of(context).textTheme.labelLarge,
                        ),
                      ),
                      if (selected)
                        Icon(Icons.check_circle_outline, color: colors.success),
                    ],
                  ),
                  const SizedBox(height: AppSpace.md),
                  GlassSurface(
                    child: Row(
                      children: [
                        Icon(Icons.check_circle_outline, color: colors.success),
                        Expanded(child: Divider(color: colors.accent)),
                        Icon(Icons.play_circle_outline, color: colors.action),
                        Expanded(child: Divider(color: colors.blocked)),
                        Icon(Icons.lock_outline, color: colors.blocked),
                      ],
                    ),
                  ),
                  const SizedBox(height: AppSpace.md),
                  Text(
                    familyName,
                    style: Theme.of(context).textTheme.titleSmall,
                  ),
                  Text(mode),
                  const SizedBox(height: AppSpace.sm),
                  AppButton(
                    label: selected ? 'Selected' : 'Use theme',
                    onPressed: selected ? null : onSelected,
                  ),
                ],
              ),
            ),
          );
        },
      ),
    );
  }
}
