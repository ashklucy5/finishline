import 'dart:async';
import 'dart:math' as math;

import 'package:flutter/material.dart';

import '../../core/configuration/appearance_store.dart';
import '../../design_system/adaptive/adaptive_design.dart';
import '../../design_system/components/feedback.dart';
import '../../design_system/components/select.dart';
import '../../design_system/localization/localization_extension.dart';
import '../../design_system/theme/appearance.dart';
import '../../design_system/tokens/geometry.dart';
import '../../design_system/tokens/workspace_colors.dart';
import '../runtime/runtime_screen.dart';
import '../search/search_glass.dart';
import 'language_settings_panel.dart';
import 'notification_settings_panel.dart';
import 'objective_followup_panel.dart';
import 'objective_settings_panel.dart';
import 'planning_settings_panel.dart';
import 'provider_settings_panel.dart';
import 'recovery_settings_panel.dart';
import 'security_settings_panel.dart';
import 'settings_theme_preview.dart';
import 'time_zone_settings_panel.dart';

enum _SettingsSection {
  appearance,
  preferences,
  workspace,
  notifications,
  intelligence,
  security,
  backup,
  help,
}

extension on _SettingsSection {
  String label(BuildContext context) {
    final strings = context.l10n;

    return switch (this) {
      _SettingsSection.appearance => strings.appearance,
      _SettingsSection.preferences => strings.preferences,
      _SettingsSection.workspace => strings.workspace,
      _SettingsSection.notifications => strings.notifications,
      _SettingsSection.intelligence => strings.intelligence,
      _SettingsSection.security => strings.security,
      _SettingsSection.backup => strings.backup,
      _SettingsSection.help => strings.help,
    };
  }

  IconData get icon {
    return switch (this) {
      _SettingsSection.appearance =>
        Icons.desktop_windows_outlined,
      _SettingsSection.preferences =>
        Icons.tune_rounded,
      _SettingsSection.workspace =>
        Icons.layers_outlined,
      _SettingsSection.notifications =>
        Icons.notifications_none_rounded,
      _SettingsSection.intelligence =>
        Icons.auto_awesome_outlined,
      _SettingsSection.security =>
        Icons.shield_outlined,
      _SettingsSection.backup =>
        Icons.sync_rounded,
      _SettingsSection.help =>
        Icons.help_outline_rounded,
    };
  }
}

class AppearanceScreen extends StatefulWidget {
  const AppearanceScreen({
    super.key,
    required this.persistence,
  });

  final AppearancePersistence persistence;

  @override
  State<AppearanceScreen> createState() =>
      _AppearanceScreenState();
}

class _AppearanceScreenState extends State<AppearanceScreen> {
  _SettingsSection _section = _SettingsSection.appearance;

  void _select(_SettingsSection section) {
    if (_section == section) {
      return;
    }

    setState(() => _section = section);
  }

  Future<void> _openSections() async {
    final selected = await _settingsSheet<_SettingsSection>(
      context,
      title: context.l10n.settingsSections,
      child: Builder(
        builder: (sheetContext) {
          return _SettingsNavigation(
            selected: _section,
            onSelected: (section) {
              Navigator.of(sheetContext).pop(section);
            },
          );
        },
      ),
    );

    if (!mounted || selected == null) {
      return;
    }

    _select(selected);
  }

  @override
  Widget build(BuildContext context) {
    final design = AdaptiveDesign.of(context);
    final spacing = design.spacing;
    final colors = WorkspaceColors.of(context);
    final strings = context.l10n;

    return LayoutBuilder(
      builder: (context, constraints) {
        final bodySize = MediaQuery.textScalerOf(
          context,
        ).scale(design.typography.navigation);

        final sidebarWidth = math.max(
          AppSize.preferenceWidth * design.scale * .85,
          bodySize * 12 + spacing.md,
        );

        final wide = constraints.maxWidth >=
                AppBreakpoint.expanded &&
            constraints.maxWidth - sidebarWidth >=
                AppSize.dialogWidth;

        final content = SingleChildScrollView(
          key: PageStorageKey(
            'settings-section-${_section.name}',
          ),
          keyboardDismissBehavior:
              ScrollViewKeyboardDismissBehavior.onDrag,
          padding: EdgeInsetsDirectional.only(
            start: wide ? spacing.xxl : spacing.xs,
            end: wide ? spacing.xxl : spacing.xs,
            top: wide ? spacing.xl : spacing.sm,
            bottom: spacing.section,
          ),
          child: Align(
            alignment: AlignmentDirectional.topStart,
            child: ConstrainedBox(
              constraints: BoxConstraints(
                maxWidth: AppSize.readingWidth *
                    math.max(1.0, design.scale),
              ),
              child: SizedBox(
                width: double.infinity,
                child: _SettingsContent(
                  section: _section,
                  wide: wide,
                  persistence: widget.persistence,
                ),
              ),
            ),
          ),
        );

        if (wide) {
          return Row(
            key: const ValueKey('settings-desktop'),
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              SizedBox(
                width: sidebarWidth,
                child: SingleChildScrollView(
                  padding: EdgeInsets.symmetric(
                    horizontal: spacing.sm,
                    vertical: spacing.xl,
                  ),
                  child: _SettingsNavigation(
                    sidebar: true,
                    selected: _section,
                    onSelected: _select,
                  ),
                ),
              ),
              VerticalDivider(
                width: AppStroke.normal,
                thickness: AppStroke.hairline,
                color: colors.separator,
              ),
              Expanded(child: content),
            ],
          );
        }

        return Column(
          key: const ValueKey('settings-mobile'),
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              children: [
                IconButton(
                  key: const ValueKey('settings-back'),
                  tooltip: strings.back,
                  icon: const Icon(Icons.arrow_back_rounded),
                  onPressed: () {
                    if (_section !=
                        _SettingsSection.appearance) {
                      _select(_SettingsSection.appearance);
                      return;
                    }

                    unawaited(
                      Navigator.of(context).maybePop(),
                    );
                  },
                ),
                Expanded(
                  child: Text(
                    strings.settings,
                    style: Theme.of(context)
                        .textTheme
                        .titleLarge,
                  ),
                ),
                IconButton(
                  key: const ValueKey('settings-menu'),
                  tooltip: strings.settingsSections,
                  onPressed: _openSections,
                  icon: const Icon(Icons.tune_rounded),
                ),
              ],
            ),
            Expanded(child: content),
          ],
        );
      },
    );
  }
}

class _SettingsNavigation extends StatelessWidget {
  const _SettingsNavigation({
    this.sidebar = false,
    required this.selected,
    required this.onSelected,
  });

  final bool sidebar;
  final _SettingsSection selected;
  final ValueChanged<_SettingsSection> onSelected;

  @override
  Widget build(BuildContext context) {
    final design = AdaptiveDesign.of(context);
    final spacing = design.spacing;

    final compact = AppearanceScope.settingsOf(
      context,
    ).compactDensity;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final section in _SettingsSection.values)
          Padding(
            padding: EdgeInsets.only(
              bottom: (compact ? spacing.xxs : spacing.xs) *
                  (sidebar ? .75 : 1.0),
            ),
            child: _NavigationItem(
              key: ValueKey(
                'settings-nav-${section.name}',
              ),
              sidebar: sidebar,
              section: section,
              selected: section == selected,
              onPressed: () => onSelected(section),
            ),
          ),
      ],
    );
  }
}

class _NavigationItem extends StatelessWidget {
  const _NavigationItem({
    super.key,
    required this.sidebar,
    required this.section,
    required this.selected,
    required this.onPressed,
  });

  final bool sidebar;
  final _SettingsSection section;
  final bool selected;
  final VoidCallback onPressed;

  @override
  Widget build(BuildContext context) {
    final design = AdaptiveDesign.of(context);
    final spacing = design.spacing;
    final theme = Theme.of(context);

    final labelStyle = sidebar
        ? theme.textTheme.labelLarge
        : theme.textTheme.bodyLarge;

    final item = Material(
      color: Colors.transparent,
      child: InkWell(
        borderRadius: BorderRadius.circular(AppRadius.pill),
        onTap: onPressed,
        child: ConstrainedBox(
          constraints: BoxConstraints(
            minHeight: sidebar
                ? design.geometry.buttonHeight
                : design.geometry.touchTarget,
          ),
          child: Padding(
            padding: EdgeInsets.symmetric(
              horizontal: sidebar ? spacing.sm : spacing.md,
              vertical: sidebar ? spacing.xxs : spacing.xs,
            ),
            child: Row(
              children: [
                Icon(
                  section.icon,
                  size: sidebar ? design.icons.navigation : design.icons.large,
                ),
                SizedBox(width: sidebar ? spacing.xs : spacing.sm),
                Expanded(
                  child: Text(
                    section.label(context),
                    style: labelStyle?.copyWith(
                      fontWeight: selected
                          ? (sidebar ? FontWeight.w500 : FontWeight.w600)
                          : FontWeight.w400,
                    ),
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );

    return Semantics(
      selected: selected,
      button: true,
      child: selected
          ? SearchGlass(
              role: SearchGlassRole.input,
              child: item,
            )
          : item,
    );
  }
}

class _SettingsContent extends StatelessWidget {
  const _SettingsContent({
    required this.section,
    required this.wide,
    required this.persistence,
  });

  final _SettingsSection section;
  final bool wide;
  final AppearancePersistence persistence;

  @override
  Widget build(BuildContext context) {
    final design = AdaptiveDesign.of(context);
    final spacing = design.spacing;
    final theme = Theme.of(context);
    final strings = context.l10n;

    final content = switch (section) {
      _SettingsSection.appearance => _AppearancePanel(
          wide: wide,
        ),
      _SettingsSection.preferences =>
        const _PreferencesPanel(),
      _SettingsSection.workspace => const _PanelGroup(
          children: [
            TimeZoneSettingsPanel(),
            PlanningSettingsPanel(),
          ],
        ),
      _SettingsSection.notifications =>
        const NotificationSettingsPanel(),
      _SettingsSection.intelligence => const _PanelGroup(
          children: [
            ProviderSettingsPanel(),
            ObjectiveSettingsPanel(),
            ObjectiveFollowupPanel(),
          ],
        ),
      _SettingsSection.security =>
        const SecuritySettingsPanel(),
      _SettingsSection.backup =>
        const RecoverySettingsPanel(),
      _SettingsSection.help => const _HelpPanel(),
    };

    final text = theme.textTheme;
    final desktopAppearance = wide && section == _SettingsSection.appearance;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Semantics(
          header: true,
          child: Text(
            section.label(context),
            style: text.headlineMedium,
          ),
        ),
        if (section == _SettingsSection.appearance) ...[
          SizedBox(height: spacing.xs),
          Text(
            strings.settingsIntro,
            style: (wide ? text.bodySmall : text.bodyMedium)?.copyWith(
              color: theme.colorScheme.onSurfaceVariant,
            ),
          ),
        ],
        SizedBox(height: wide ? spacing.xxl : spacing.md),
        if (desktopAppearance)
          Theme(
            data: theme.copyWith(
              textTheme: text.copyWith(
                titleMedium: text.titleMedium?.copyWith(
                  fontSize: design.typography.navigation,
                ),
                bodyLarge: text.bodyMedium,
                bodySmall: text.bodySmall?.copyWith(
                  fontSize: design.typography.caption * .92,
                ),
              ),
            ),
            child: content,
          )
        else
          content,
        if (section == _SettingsSection.appearance ||
            section == _SettingsSection.preferences)
          _PersistenceFeedback(
            persistence: persistence,
          ),
      ],
    );
  }
}

class _PanelGroup extends StatelessWidget {
  const _PanelGroup({
    required this.children,
  });

  final List<Widget> children;

  @override
  Widget build(BuildContext context) {
    final spacing = AdaptiveDesign.of(context).spacing;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (var index = 0;
            index < children.length;
            index++) ...[
          if (index > 0) SizedBox(height: spacing.md),
          children[index],
        ],
      ],
    );
  }
}

class _AppearancePanel extends StatelessWidget {
  const _AppearancePanel({
    required this.wide,
  });

  final bool wide;

  Future<void> _chooseTheme(BuildContext context) async {
    final controller = AppearanceScope.of(context);

    final selected = await _settingsSheet<ThemeMode>(
      context,
      title: context.l10n.theme,
      child: Builder(
        builder: (sheetContext) {
          return SettingsThemePreview(
            value: controller.value.mode,
            onChanged: (mode) {
              Navigator.of(sheetContext).pop(mode);
            },
          );
        },
      ),
    );

    if (!context.mounted || selected == null) {
      return;
    }

    controller.setMode(selected);
  }

  @override
  Widget build(BuildContext context) {
    final controller = AppearanceScope.of(context);
    final settings = controller.value;

    final design = AdaptiveDesign.of(context);
    final spacing = design.spacing;
    final strings = context.l10n;

    final themeLabel = switch (settings.mode) {
      ThemeMode.light => strings.light,
      ThemeMode.dark => strings.dark,
      ThemeMode.system => strings.system,
    };

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (wide)
          Padding(
            padding: EdgeInsets.only(bottom: spacing.xxl),
            child: LayoutBuilder(
              builder: (context, constraints) {
                final heading = Text(
                  strings.theme,
                  style: Theme.of(context)
                      .textTheme
                      .titleMedium,
                );

                final preview = SettingsThemePreview(
                  key: const ValueKey('appearance-mode'),
                  desktop: true,
                  value: settings.mode,
                  onChanged: controller.setMode,
                );

                final body = MediaQuery.textScalerOf(
                  context,
                ).scale(design.typography.body);

                if (constraints.maxWidth < body * 36) {
                  return Column(
                    crossAxisAlignment:
                        CrossAxisAlignment.stretch,
                    children: [
                      heading,
                      SizedBox(height: spacing.md),
                      preview,
                    ],
                  );
                }

                return Row(
                  crossAxisAlignment:
                      CrossAxisAlignment.start,
                  children: [
                    Expanded(
                      flex: 1,
                      child: heading,
                    ),
                    SizedBox(width: spacing.md),
                    Expanded(
                      flex: 4,
                      child: preview,
                    ),
                  ],
                );
              },
            ),
          )
        else
          _SettingRow(
            key: const ValueKey('appearance-mode'),
            icon: Icons.desktop_windows_outlined,
            title: strings.theme,
            trailing: _RowValue(value: themeLabel),
            onTap: () => _chooseTheme(context),
          ),

        const _SettingsDivider(),

        _SettingToggle(
          key: const ValueKey('appearance-transparency'),
          icon: wide ? null : Icons.layers_outlined,
          title: strings.settingsGlass,
          description: strings.settingsGlassHint,
          value: settings.glassEnabled,
          onChanged: controller.setGlassEnabled,
        ),

        const _SettingsDivider(),

        _SettingToggle(
          key: const ValueKey('appearance-motion-toggle'),
          icon: wide ? null : Icons.auto_awesome_outlined,
          title: strings.motion,
          description: strings.settingsMotionHint,
          value: settings.motionEnabled,
          onChanged: controller.setMotionEnabled,
        ),

        const _SettingsDivider(),

        if (wide)
          const _DensitySetting()
        else
          const _FontScaleSetting(),

        SizedBox(height: spacing.xl),

        _AppearanceOptions(wide: wide),
      ],
    );
  }
}

class _AppearanceOptions extends StatelessWidget {
  const _AppearanceOptions({
    required this.wide,
  });

  final bool wide;

  @override
  Widget build(BuildContext context) {
    final design = AdaptiveDesign.of(context);
    final spacing = design.spacing;

    final controller = AppearanceScope.of(context);
    final strings = context.l10n;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (wide) ...[
          const _SettingsDivider(),
          const _FontScaleSetting(),
        ],

        SizedBox(height: spacing.sm),

        Align(
          alignment: AlignmentDirectional.centerStart,
          child: TextButton.icon(
            key: const ValueKey('settings-reset'),
            onPressed: controller.restoreDefaults,
            icon: const Icon(Icons.restore_rounded),
            label: Text(strings.restoreDefaultAppearance),
          ),
        ),
      ],
    );
  }
}

class _PreferencesPanel extends StatelessWidget {
  const _PreferencesPanel();

  @override
  Widget build(BuildContext context) {
    final controller = AppearanceScope.of(context);
    final settings = controller.value;
    final strings = context.l10n;

    final spacing = AdaptiveDesign.of(context).spacing;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const LanguageSettingsPanel(),

        SizedBox(height: spacing.lg),

        const _FontScaleSetting(),

        const _SettingsDivider(),

        const _DensitySetting(),

        const _SettingsDivider(),

        SizedBox(height: spacing.lg),

        AppSelect<MotionPreference>(
          key: const ValueKey('appearance-motion'),
          label: strings.motion,
          value: settings.motion,
          options: {
            MotionPreference.system: strings.system,
            MotionPreference.reduced: strings.reduced,
            MotionPreference.off: strings.off,
          },
          onChanged: controller.setMotion,
        ),

        SizedBox(height: spacing.md),

        _SettingToggle(
          key: const ValueKey('appearance-ambient'),
          icon: Icons.flare_outlined,
          title: strings.ambientReflections,
          description: strings.ambientReflectionsDescription,
          value: settings.ambientMotion,
          onChanged: settings.motionEnabled
              ? controller.setAmbientMotion
              : null,
        ),
      ],
    );
  }
}

class _DensitySetting extends StatelessWidget {
  const _DensitySetting();

  @override
  Widget build(BuildContext context) {
    final controller = AppearanceScope.of(context);
    final strings = context.l10n;

    return _SettingToggle(
      key: const ValueKey('settings-density'),
      title: strings.settingsCompact,
      description: strings.settingsCompactHint,
      value: controller.value.compactDensity,
      onChanged: controller.setCompactDensity,
    );
  }
}

class _FontScaleSetting extends StatelessWidget {
  const _FontScaleSetting();

  Future<void> _chooseScale(BuildContext context) async {
    final controller = AppearanceScope.of(context);
    final strings = context.l10n;

    final selected = await _settingsSheet<int>(
      context,
      title: strings.settingsScale,
      child: Builder(
        builder: (sheetContext) {
          final colors = WorkspaceColors.of(sheetContext);

          return Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              for (final percent
                  in AppearanceSettings.supportedFontPercentages)
                ListTile(
                  key: ValueKey('settings-scale-$percent'),
                  selected:
                      percent == controller.value.fontPercent,
                  selectedColor: colors.green,
                  title: Text(
                    strings.settingsPercent(percent),
                  ),
                  trailing:
                      percent == controller.value.fontPercent
                          ? Icon(
                              Icons.check_rounded,
                              color: colors.green,
                            )
                          : null,
                  onTap: () {
                    Navigator.of(sheetContext).pop(percent);
                  },
                ),
            ],
          );
        },
      ),
    );

    if (!context.mounted || selected == null) {
      return;
    }

    controller.setFontPercent(selected);
  }

  @override
  Widget build(BuildContext context) {
    final strings = context.l10n;
    final settings = AppearanceScope.settingsOf(context);

    return _SettingRow(
      key: const ValueKey('settings-font-scale'),
      icon: Icons.text_fields_rounded,
      title: strings.settingsScale,
      description: strings.settingsScaleHint,
      trailing: _RowValue(
        value: strings.settingsPercent(settings.fontPercent),
      ),
      onTap: () => _chooseScale(context),
    );
  }
}

class _RowValue extends StatelessWidget {
  const _RowValue({
    required this.value,
  });

  final String value;

  @override
  Widget build(BuildContext context) {
    final design = AdaptiveDesign.of(context);

    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        Flexible(
          child: Text(
            value,
            overflow: TextOverflow.ellipsis,
          ),
        ),
        SizedBox(width: design.spacing.xxs),
        Icon(
          Icons.chevron_right_rounded,
          size: design.icons.normal,
        ),
      ],
    );
  }
}

class _SettingToggle extends StatelessWidget {
  const _SettingToggle({
    super.key,
    this.icon,
    required this.title,
    required this.description,
    required this.value,
    required this.onChanged,
  });

  final IconData? icon;
  final String title;
  final String description;
  final bool value;
  final ValueChanged<bool>? onChanged;

  @override
  Widget build(BuildContext context) {
    final colors = WorkspaceColors.of(context);

    return MergeSemantics(
      child: _SettingRow(
        icon: icon,
        title: title,
        description: description,
        onTap: onChanged == null
            ? null
            : () => onChanged!(!value),
        trailing: Switch(
          value: value,
          activeTrackColor: colors.green,
          activeThumbColor: Colors.white,
          onChanged: onChanged,
        ),
      ),
    );
  }
}

class _SettingRow extends StatelessWidget {
  const _SettingRow({
    super.key,
    this.icon,
    required this.title,
    this.description,
    required this.trailing,
    this.onTap,
  });

  final IconData? icon;
  final String title;
  final String? description;
  final Widget trailing;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final design = AdaptiveDesign.of(context);
    final spacing = design.spacing;
    final theme = Theme.of(context);

    final compact = AppearanceScope.settingsOf(
      context,
    ).compactDensity;

    final copy = Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      mainAxisSize: MainAxisSize.min,
      children: [
        Text(
          title,
          style: theme.textTheme.titleMedium,
        ),
        if (description != null) ...[
          SizedBox(height: spacing.xxs),
          Text(
            description!,
            style: theme.textTheme.bodySmall?.copyWith(
              color: theme.colorScheme.onSurfaceVariant,
            ),
          ),
        ],
      ],
    );

    return Material(
      color: Colors.transparent,
      child: InkWell(
        onTap: onTap,
        borderRadius: design.geometry.controlBorder,
        child: ConstrainedBox(
          constraints: BoxConstraints(
            minHeight: design.geometry.touchTarget,
          ),
          child: Padding(
            padding: EdgeInsets.symmetric(
              vertical: compact ? spacing.xs : spacing.md,
              horizontal: spacing.xxs,
            ),
            child: LayoutBuilder(
              builder: (context, constraints) {
                final scaledBody = MediaQuery.textScalerOf(
                  context,
                ).scale(design.typography.body);

                final stacked =
                    constraints.maxWidth < scaledBody * 16;

                final label = Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    if (icon != null) ...[
                      Icon(
                        icon,
                        size: design.icons.large,
                      ),
                      SizedBox(width: spacing.sm),
                    ],
                    Expanded(child: copy),
                  ],
                );

                if (stacked) {
                  return Column(
                    crossAxisAlignment:
                        CrossAxisAlignment.stretch,
                    children: [
                      label,
                      SizedBox(height: spacing.xs),
                      Align(
                        alignment:
                            AlignmentDirectional.centerEnd,
                        child: trailing,
                      ),
                    ],
                  );
                }

                return Row(
                  children: [
                    Expanded(child: label),
                    SizedBox(width: spacing.sm),
                    ConstrainedBox(
                      constraints: BoxConstraints(
                        maxWidth: constraints.maxWidth * .38,
                      ),
                      child: trailing,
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
}

class _SettingsDivider extends StatelessWidget {
  const _SettingsDivider();

  @override
  Widget build(BuildContext context) {
    return Divider(
      color: WorkspaceColors.of(context).separator,
      thickness: AppStroke.hairline,
      height: AppStroke.normal,
    );
  }
}

class _HelpPanel extends StatelessWidget {
  const _HelpPanel();

  @override
  Widget build(BuildContext context) {
    final strings = context.l10n;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ExpansionTile(
          title: Text(strings.settingsHelpSearch),
          children: [
            ListTile(
              title: Text(strings.settingsHelpSearchHint),
            ),
          ],
        ),
        ExpansionTile(
          title: Text(strings.settingsHelpBackup),
          children: [
            ListTile(
              title: Text(strings.settingsHelpBackupHint),
            ),
          ],
        ),
        ExpansionTile(
          key: const ValueKey('settings-runtime'),
          title: Text(strings.runtime),
          children: const [
            RuntimeScreen(),
          ],
        ),
      ],
    );
  }
}

Future<T?> _settingsSheet<T>(
  BuildContext context, {
  required String title,
  required Widget child,
}) {
  final design = AdaptiveDesign.of(context);

  final desktop = MediaQuery.sizeOf(context).width >=
      AppBreakpoint.expanded;

  Widget surface(BuildContext sheetContext) {
    final spacing = design.spacing;

    return SearchGlass(
      role: SearchGlassRole.palette,
      mobile: !desktop,
      padding: EdgeInsets.all(spacing.md),
      child: Material(
        color: Colors.transparent,
        child: SafeArea(
          top: false,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Row(
                children: [
                  Expanded(
                    child: Text(
                      title,
                      style: Theme.of(sheetContext)
                          .textTheme
                          .titleLarge,
                    ),
                  ),
                  IconButton(
                    tooltip: MaterialLocalizations.of(
                      sheetContext,
                    ).closeButtonTooltip,
                    onPressed: () {
                      Navigator.of(sheetContext).pop();
                    },
                    icon: const Icon(Icons.close_rounded),
                  ),
                ],
              ),
              SizedBox(height: spacing.sm),
              Flexible(
                child: SingleChildScrollView(
                  child: child,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }

  if (desktop) {
    return showDialog<T>(
      context: context,
      useSafeArea: true,
      barrierColor: Colors.black.withValues(
        alpha: SearchGlassTokens.barrierOpacity(context),
      ),
      builder: (dialogContext) {
        return Dialog(
          backgroundColor: Colors.transparent,
          shadowColor: Colors.transparent,
          surfaceTintColor: Colors.transparent,
          elevation: 0,
          insetPadding: EdgeInsets.all(
            design.spacing.lg,
          ),
          child: ConstrainedBox(
            constraints: BoxConstraints(
              maxWidth: AppSize.dialogWidth * design.scale,
              maxHeight:
                  MediaQuery.sizeOf(dialogContext).height * .8,
            ),
            child: surface(dialogContext),
          ),
        );
      },
    );
  }

  return showModalBottomSheet<T>(
    context: context,
    isScrollControlled: true,
    useSafeArea: true,
    backgroundColor: Colors.transparent,
    barrierColor: Colors.black.withValues(
      alpha: SearchGlassTokens.barrierOpacity(context),
    ),
    builder: (sheetContext) {
      return ConstrainedBox(
        constraints: BoxConstraints(
          maxHeight: MediaQuery.sizeOf(sheetContext).height * .85,
        ),
        child: surface(sheetContext),
      );
    },
  );
}

class _PersistenceFeedback extends StatelessWidget {
  const _PersistenceFeedback({
    required this.persistence,
  });

  final AppearancePersistence persistence;

  @override
  Widget build(BuildContext context) {
    final strings = context.l10n;
    final spacing = AdaptiveDesign.of(context).spacing;

    return ValueListenableBuilder<AppearanceSaveStatus>(
      valueListenable: persistence,
      builder: (context, status, _) {
        if (status == AppearanceSaveStatus.idle) {
          return const SizedBox.shrink();
        }

        final Widget feedback = switch (status) {
          AppearanceSaveStatus.idle =>
            const SizedBox.shrink(),
          AppearanceSaveStatus.saving =>
            Text(strings.savingAppearance),
          AppearanceSaveStatus.saved => Align(
              alignment: AlignmentDirectional.centerStart,
              child: AppStatus(
                label: strings.appearanceSaved,
                tone: StatusTone.success,
              ),
            ),
          AppearanceSaveStatus.readFailed => _failure(
              context,
              strings.appearanceReadFailed,
            ),
          AppearanceSaveStatus.writeFailed => _failure(
              context,
              strings.appearanceWriteFailed,
            ),
        };

        return Padding(
          padding: EdgeInsets.only(top: spacing.sm),
          child: Semantics(
            liveRegion: true,
            child: feedback,
          ),
        );
      },
    );
  }

  Widget _failure(BuildContext context, String message) {
    final strings = context.l10n;

    return AppNotice(
      title: strings.appearanceStorageUnavailable,
      message: message,
      icon: Icons.warning_amber_rounded,
      actionLabel: strings.saveCurrentAppearance,
      onAction: () {
        unawaited(
          persistence.save(
            AppearanceScope.settingsOf(context),
          ),
        );
      },
    );
  }
}
