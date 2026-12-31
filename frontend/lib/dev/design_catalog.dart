import 'package:flutter/material.dart';

import '../design_system/components/controls.dart';
import '../design_system/components/feedback.dart';
import '../design_system/components/overlays.dart';
import '../design_system/layout/adaptive_layout.dart';
import '../design_system/motion/motion_policy.dart';
import '../design_system/surfaces/ambient_backdrop.dart';
import '../design_system/surfaces/glass_surface.dart';
import '../design_system/theme/app_theme.dart';
import '../design_system/theme/appearance.dart';
import '../design_system/tokens/colors.dart';
import '../design_system/tokens/geometry.dart';
import '../design_system/tokens/icons.dart';
import '../design_system/tokens/motion.dart';
import '../design_system/tokens/typography.dart';
import '../design_system/localization/localization_extension.dart';
import '../features/settings/palette_picker.dart';
import '../l10n/generated/app_localizations.dart';

import 'graph_specimen.dart';

void main() {
  WidgetsFlutterBinding.ensureInitialized();

  runApp(const DesignCatalogApp());
}

class DesignCatalogApp extends StatelessWidget {
  const DesignCatalogApp({
    super.key,
    this.initial = const AppearanceSettings(),
  });

  final AppearanceSettings initial;

  @override
  Widget build(BuildContext context) {
    return AppearanceHost(
      initial: initial,
      builder: (context, settings) {
        final systemReduced =
            MediaQuery.maybeOf(context)?.disableAnimations ??
            WidgetsBinding
                .instance
                .platformDispatcher
                .accessibilityFeatures
                .disableAnimations;

        final motion = MotionPolicy.resolve(
          settings: settings,
          systemReduced: systemReduced,
        );

        return MaterialApp(
          supportedLocales: AppLocalizations.supportedLocales,
          localizationsDelegates: AppLocalizations.localizationsDelegates,

          title: 'FINISHLINE Design Catalog',
          debugShowCheckedModeBanner: false,
          theme: AppTheme.light(settings.family),
          darkTheme: AppTheme.dark(settings.family),
          themeMode: settings.mode,
          themeAnimationDuration: motion.duration(AppMotion.content),
          themeAnimationCurve: AppMotion.standard,
          home: const _DesignCatalogPage(),
        );
      },
    );
  }
}

class _DesignCatalogPage extends StatelessWidget {
  const _DesignCatalogPage();

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: RepaintBoundary(
        key: const ValueKey('catalog-scene'),
        child: AmbientBackdrop(
          child: AppSafeContent(
            scrollable: true,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                const _WorkspaceSpecimen(),

                const SizedBox(height: AppSpace.xl),

                Text(
                  'Design catalog',
                  style: Theme.of(context).textTheme.titleLarge,
                ),

                const SizedBox(height: AppSpace.xs),

                Text(
                  'Local visual fixtures. No database writes '
                  'or native operations.',
                  style: Theme.of(context).textTheme.bodySmall,
                ),

                const SizedBox(height: AppSpace.md),

                const _AppearanceControls(),

                const SizedBox(height: AppSpace.md),

                const _ControlSpecimen(),

                const SizedBox(height: AppSpace.xl),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class _WorkspaceSpecimen extends StatefulWidget {
  const _WorkspaceSpecimen();

  @override
  State<_WorkspaceSpecimen> createState() => _WorkspaceSpecimenState();
}

class _WorkspaceSpecimenState extends State<_WorkspaceSpecimen> {
  String _selected = 'Map';

  void _select(String label) {
    setState(() {
      _selected = label;
    });
  }

  void _showPreviewNotice(String action) {
    AppOverlays.dialog<void>(
      context: context,
      child: AppNotice(
        title: action,
        message:
            'This is a visual component preview. '
            'No backend operation was performed.',
        actionLabel: 'Close',
        onAction: () => Navigator.of(context).pop(),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final colors = AppColors.of(context);
    final textTheme = Theme.of(context).textTheme;

    return GlassSurface(
      role: GlassRole.frame,
      padding: AppSpace.content,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Wrap(
            alignment: WrapAlignment.spaceBetween,
            crossAxisAlignment: WrapCrossAlignment.center,
            spacing: AppSpace.md,
            runSpacing: AppSpace.xs,
            children: [
              Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Icon(
                    Icons.flag_rounded,
                    size: AppSize.iconLarge,
                    color: colors.focus,
                  ),

                  const SizedBox(width: AppSpace.xs),

                  Text(
                    'FINISHLINE',
                    style: textTheme.labelLarge?.copyWith(
                      letterSpacing: AppTypography.brandTracking,
                    ),
                  ),
                ],
              ),

              Wrap(
                spacing: AppSpace.xxs,
                runSpacing: AppSpace.xxs,
                children: [
                  _navigation('Today', Icons.calendar_today_outlined),
                  _navigation('Map', Icons.account_tree_outlined),
                  _navigation('Tasks', Icons.checklist_rounded),
                  _navigation('Focus', Icons.center_focus_strong_outlined),
                ],
              ),

              Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  AppIconButton(
                    icon: Icons.search_rounded,
                    label: 'Search preview',
                    onPressed: () {
                      _showPreviewNotice('Search');
                    },
                  ),
                  AppIconButton(
                    icon: Icons.settings_outlined,
                    label: 'Settings preview',
                    onPressed: () {
                      _showPreviewNotice('Settings');
                    },
                  ),
                ],
              ),
            ],
          ),

          const Divider(),

          Row(
            children: [
              Icon(
                Icons.outlined_flag_rounded,
                color: colors.focus,
                size: AppSize.icon,
              ),

              const SizedBox(width: AppSpace.xs),

              Expanded(
                child: Text('Product launch', style: textTheme.titleLarge),
              ),
            ],
          ),

          const SizedBox(height: AppSpace.md),

          AdaptiveInspectorLayout(
            workspace: const GlassSurface(
              padding: EdgeInsets.all(AppSpace.xs),
              child: GraphSpecimen(),
            ),
            inspector: GlassSurface(
              role: GlassRole.elevated,
              padding: AppSpace.panel,
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Row(
                    children: [
                      DecoratedBox(
                        decoration: BoxDecoration(
                          color: colors.tint,
                          shape: BoxShape.circle,
                          border: Border.all(
                            color: colors.accent,
                            width: AppStroke.hairline,
                          ),
                        ),
                        child: Padding(
                          padding: const EdgeInsets.all(AppSpace.xs),
                          child: Icon(
                            Icons.draw_outlined,
                            color: colors.focus,
                            size: AppSize.icon,
                          ),
                        ),
                      ),

                      const SizedBox(width: AppSpace.sm),

                      Expanded(
                        child: Text('Design', style: textTheme.titleMedium),
                      ),
                    ],
                  ),

                  const SizedBox(height: AppSpace.md),

                  const Divider(),

                  const SizedBox(height: AppSpace.sm),

                  const Align(
                    alignment: Alignment.centerLeft,
                    child: AppStatus(
                      label: 'Ready to start',
                      tone: StatusTone.active,
                    ),
                  ),

                  const SizedBox(height: AppSpace.sm),

                  Row(
                    children: [
                      Icon(
                        Icons.schedule_rounded,
                        size: AppSize.iconSmall,
                        color: colors.muted,
                      ),

                      const SizedBox(width: AppSpace.xs),

                      Expanded(
                        child: Text('25 min', style: textTheme.bodyMedium),
                      ),
                    ],
                  ),

                  const SizedBox(height: AppSpace.xl),

                  AppButton(
                    label: 'Start focus',
                    emphasized: true,
                    icon: AppIcons.play,
                    onPressed: () {
                      _showPreviewNotice('Focus preview');
                    },
                  ),
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }

  Widget _navigation(String label, IconData icon) {
    return AppNavigationItem(
      label: label,
      icon: icon,
      selected: _selected == label,
      onPressed: () => _select(label),
    );
  }
}

class _AppearanceControls extends StatelessWidget {
  const _AppearanceControls();

  @override
  Widget build(BuildContext context) {
    final appearance = AppearanceScope.of(context);
    final settings = appearance.value;

    return GlassSurface(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Wrap(
            spacing: AppSpace.xl,
            runSpacing: AppSpace.md,
            children: [
              _Preference<ThemeFamily>(
                controlKey: const ValueKey('theme-family'),
                label: context.l10n.settingsPalette,
                value: settings.family,
                options: {
                  for (final family in ThemeFamily.values)
                    family: family.localizedLabel(context),
                },

                onChanged: appearance.setFamily,
              ),

              _Preference<ThemeMode>(
                controlKey: const ValueKey('appearance-mode'),
                label: 'Appearance',
                value: settings.mode,
                options: const {
                  ThemeMode.light: 'Light',
                  ThemeMode.dark: 'Dark',
                  ThemeMode.system: 'System',
                },
                onChanged: appearance.setMode,
              ),

              _Preference<MotionPreference>(
                controlKey: const ValueKey('motion-preference'),
                label: 'Motion',
                value: settings.motion,
                options: const {
                  MotionPreference.system: 'System',
                  MotionPreference.reduced: 'Reduced',
                  MotionPreference.off: 'Off',
                },
                onChanged: appearance.setMotion,
              ),
            ],
          ),

          const SizedBox(height: AppSpace.md),

          SwitchListTile(
            key: const ValueKey('ambient-motion'),
            contentPadding: EdgeInsets.zero,
            title: const Text('Ambient reflections'),
            value: settings.ambientMotion,
            onChanged: appearance.setAmbientMotion,
          ),

          SwitchListTile(
            key: const ValueKey('reduced-transparency'),
            contentPadding: EdgeInsets.zero,
            title: const Text('Reduce transparency'),
            value: settings.reduceTransparency,
            onChanged: appearance.setReducedTransparency,
          ),
        ],
      ),
    );
  }
}

class _Preference<T> extends StatelessWidget {
  const _Preference({
    required this.controlKey,
    required this.label,
    required this.value,
    required this.options,
    required this.onChanged,
  });

  final Key controlKey;
  final String label;
  final T value;
  final Map<T, String> options;
  final ValueChanged<T> onChanged;

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      width: AppSize.preferenceWidth,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(label, style: Theme.of(context).textTheme.labelMedium),

          DropdownButton<T>(
            key: controlKey,
            value: value,
            isExpanded: true,
            items: options.entries.map((entry) {
              return DropdownMenuItem<T>(
                value: entry.key,
                child: Text(entry.value, overflow: TextOverflow.ellipsis),
              );
            }).toList(),
            onChanged: (selected) {
              if (selected != null) {
                onChanged(selected);
              }
            },
          ),
        ],
      ),
    );
  }
}

class _ControlSpecimen extends StatelessWidget {
  const _ControlSpecimen();

  @override
  Widget build(BuildContext context) {
    return GlassSurface(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          const AppTextField(
            label: 'Quick capture',
            hint: 'Enter a task or idea',
            prefixIcon: Icons.add_rounded,
          ),

          const SizedBox(height: AppSpace.md),

          const Wrap(
            spacing: AppSpace.xs,
            runSpacing: AppSpace.xs,
            children: [
              AppStatus(label: 'Completed', tone: StatusTone.success),
              AppStatus(label: 'At risk', tone: StatusTone.warning),
              AppStatus(label: 'Blocked', tone: StatusTone.blocked),
              AppStatus(label: 'Error', tone: StatusTone.error),
            ],
          ),

          const SizedBox(height: AppSpace.md),

          Wrap(
            spacing: AppSpace.sm,
            runSpacing: AppSpace.sm,
            children: [
              AppButton(
                label: 'Open dialog',
                onPressed: () {
                  AppOverlays.dialog<void>(
                    context: context,
                    child: const AppNotice(
                      title: 'Confirmation preview',
                      message: 'Reusable glass dialog.',
                    ),
                  );
                },
              ),

              AppButton(
                label: 'Open sheet',
                variant: AppButtonVariant.secondary,
                onPressed: () {
                  AppOverlays.sheet<void>(
                    context: context,
                    child: const AppNotice(
                      title: 'Task inspector',
                      message: 'Reusable mobile detail sheet.',
                      icon: Icons.assignment_outlined,
                    ),
                  );
                },
              ),

              const AppButton(label: 'Unavailable', onPressed: null),
            ],
          ),
        ],
      ),
    );
  }
}
