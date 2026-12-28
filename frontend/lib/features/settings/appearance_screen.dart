import 'dart:async';

import 'package:flutter/material.dart';

import '../../core/configuration/appearance_store.dart';
import '../../design_system/components/controls.dart';
import '../../design_system/components/feedback.dart';
import '../../design_system/components/select.dart';
import '../../design_system/components/section_navigation.dart';
import '../../design_system/motion/motion_policy.dart';
import '../../design_system/surfaces/glass_surface.dart';
import '../../design_system/theme/appearance.dart';
import '../../design_system/tokens/geometry.dart';
import '../../design_system/tokens/colors.dart';
import '../runtime/runtime_screen.dart';
import 'notification_settings_panel.dart';
import 'objective_settings_panel.dart';
import 'planning_settings_panel.dart';
import 'provider_settings_panel.dart';
import 'security_settings_panel.dart';
import 'theme_previews.dart';
import 'time_zone_settings_panel.dart';
import 'objective_followup_panel.dart';
import 'recovery_settings_panel.dart';

enum _SettingsSection { appearance, planning, intelligence, recovery, advanced }

class AppearanceScreen extends StatefulWidget {
  const AppearanceScreen({super.key, required this.persistence});

  final AppearancePersistence persistence;

  @override
  State<AppearanceScreen> createState() => _AppearanceScreenState();
}

class _AppearanceScreenState extends State<AppearanceScreen> {
  _SettingsSection _section = _SettingsSection.appearance;

  @override
  Widget build(BuildContext context) {
    final controller = AppearanceScope.of(context);
    final settings = controller.value;

    final appearance = GlassSurface(
      role: GlassRole.elevated,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text('Appearance', style: Theme.of(context).textTheme.titleMedium),

          const SizedBox(height: AppSpace.md),

          Wrap(
            spacing: AppSpace.md,
            runSpacing: AppSpace.md,
            children: [
              SizedBox(
                width: AppSize.preferenceWidth,
                child: AppSelect<ThemeFamily>(
                  key: const ValueKey('appearance-family'),
                  label: 'Theme',
                  value: settings.family,
                  options: const {
                    ThemeFamily.champagneGold: 'Champagne Gold',
                    ThemeFamily.sunriseCoral: 'Sunrise Coral',
                  },
                  onChanged: controller.setFamily,
                ),
              ),

              SizedBox(
                width: AppSize.preferenceWidth,
                child: AppSelect<ThemeMode>(
                  key: const ValueKey('appearance-mode'),
                  label: 'Appearance',
                  value: settings.mode,
                  options: const {
                    ThemeMode.light: 'Light',
                    ThemeMode.dark: 'Dark',
                    ThemeMode.system: 'System',
                  },
                  onChanged: controller.setMode,
                ),
              ),

              SizedBox(
                width: AppSize.preferenceWidth,
                child: AppSelect<MotionPreference>(
                  key: const ValueKey('appearance-motion'),
                  label: 'Motion',
                  value: settings.motion,
                  options: const {
                    MotionPreference.system: 'System',
                    MotionPreference.reduced: 'Reduced',
                    MotionPreference.off: 'Off',
                  },
                  onChanged: controller.setMotion,
                ),
              ),
            ],
          ),

          const SizedBox(height: AppSpace.md),

          SwitchListTile(
            key: const ValueKey('appearance-ambient'),
            contentPadding: EdgeInsets.zero,
            title: const Text('Ambient reflections'),
            subtitle: const Text(
              'Subtle moving light when '
              'the workspace is active.',
            ),
            value: settings.ambientMotion,
            onChanged: controller.setAmbientMotion,
          ),

          SwitchListTile(
            key: const ValueKey('appearance-transparency'),
            contentPadding: EdgeInsets.zero,
            title: const Text('Reduce transparency'),
            subtitle: const Text(
              'Use more opaque surfaces '
              'for improved readability.',
            ),
            value: settings.reduceTransparency,
            onChanged: controller.setReducedTransparency,
          ),

          const SizedBox(height: AppSpace.sm),

          AppButton(
            label: 'Restore default appearance',
            variant: AppButtonVariant.secondary,
            onPressed: () {
              controller.value = const AppearanceSettings();
            },
          ),

          _PersistenceFeedback(persistence: widget.persistence),
        ],
      ),
    );

    final Widget content = switch (_section) {
      _SettingsSection.appearance => Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          appearance,
          const SizedBox(height: AppSpace.md),
          const ThemePreviews(),
        ],
      ),

      _SettingsSection.planning => const Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          TimeZoneSettingsPanel(),
          SizedBox(height: AppSpace.md),
          PlanningSettingsPanel(),
          SizedBox(height: AppSpace.md),
          NotificationSettingsPanel(),
        ],
      ),

      _SettingsSection.intelligence => const Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ProviderSettingsPanel(),
          SizedBox(height: AppSpace.md),
          ObjectiveSettingsPanel(),
          SizedBox(height: AppSpace.md),
          ObjectiveFollowupPanel(),
        ],
      ),

      _SettingsSection.recovery => const Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          RecoverySettingsPanel(),
          SizedBox(height: AppSpace.md),
          SecuritySettingsPanel(),
        ],
      ),

      _SettingsSection.advanced => const RuntimeScreen(),
    };

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text('Settings', style: Theme.of(context).textTheme.headlineMedium),

        const SizedBox(height: AppSpace.xs),

        AppSectionTabs<_SettingsSection>(
          options: const {
            _SettingsSection.appearance: 'Appearance',
            _SettingsSection.planning: 'Planning & notifications',
            _SettingsSection.intelligence: 'AI providers',
            _SettingsSection.recovery: 'Backup & security',
            _SettingsSection.advanced: 'Runtime',
          },
          selected: _section,
          onSelected: (section) {
            setState(() => _section = section);
          },
        ),

        const SizedBox(height: AppSpace.sm),

        Expanded(
          child: SingleChildScrollView(
            key: PageStorageKey('settings-section-${_section.name}'),
            keyboardDismissBehavior: ScrollViewKeyboardDismissBehavior.onDrag,
            child: Align(
              alignment: Alignment.topCenter,
              child: ConstrainedBox(
                constraints: const BoxConstraints(
                  maxWidth: AppSize.readingWidth,
                ),
                child: SizedBox(
                  width: double.infinity,
                  child: AppContentTransition(
                    child: KeyedSubtree(
                      key: ValueKey(_section),
                      child: content,
                    ),
                  ),
                ),
              ),
            ),
          ),
        ),
      ],
    );
  }
}

class _PersistenceFeedback extends StatelessWidget {
  const _PersistenceFeedback({required this.persistence});

  final AppearancePersistence persistence;

  @override
  Widget build(BuildContext context) {
    return ValueListenableBuilder<AppearanceSaveStatus>(
      valueListenable: persistence,
      builder: (context, status, _) {
        return switch (status) {
          AppearanceSaveStatus.idle => const SizedBox.shrink(),

          AppearanceSaveStatus.saving => const Padding(
            padding: EdgeInsets.only(top: AppSpace.sm),
            child: Text('Saving appearance…'),
          ),

          AppearanceSaveStatus.saved => const Padding(
            padding: EdgeInsets.only(top: AppSpace.sm),
            child: Align(
              alignment: Alignment.centerLeft,
              child: AppStatus(
                label: 'Appearance saved',
                tone: StatusTone.success,
              ),
            ),
          ),

          AppearanceSaveStatus.readFailed => _failure(
            context,
            'Saved appearance could not be loaded. '
            'The default appearance is being used.',
          ),

          AppearanceSaveStatus.writeFailed => _failure(
            context,
            'Appearance changed for this session, '
            'but could not be saved.',
          ),
        };
      },
    );
  }

  Widget _failure(BuildContext context, String message) {
    final settings = AppearanceScope.settingsOf(context);

    return AppNotice(
      title: 'Appearance storage unavailable',
      message: message,
      icon: Icons.warning_amber_rounded,
      actionLabel: 'Save current appearance',
      onAction: () {
        unawaited(persistence.save(settings));
      },
    );
  }
}
