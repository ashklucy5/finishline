import 'package:flutter/material.dart';

import '../../core/configuration/language_preferences.dart';
import '../../design_system/components/feedback.dart';
import '../../design_system/components/select.dart';
import '../../design_system/localization/localization_extension.dart';
import '../../design_system/surfaces/glass_surface.dart';
import '../../design_system/tokens/geometry.dart';

class LanguageSettingsPanel extends StatelessWidget {
  const LanguageSettingsPanel({super.key});

  @override
  Widget build(BuildContext context) {
    final controller = LanguageScope.maybeOf(context);

    if (controller == null) {
      return const SizedBox.shrink();
    }

    final strings = context.l10n;

    final theme = Theme.of(context).textTheme;

    return GlassSurface(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(strings.language, style: theme.titleMedium),

          const SizedBox(height: AppSpace.xs),

          Text(strings.languageDescription, style: theme.bodySmall),

          const SizedBox(height: AppSpace.md),

          Align(
            alignment: Alignment.centerLeft,
            child: ConstrainedBox(
              constraints: const BoxConstraints(
                maxWidth: AppSize.desktopInspector,
              ),
              child: AppSelect<AppLanguage>(
                key: const ValueKey('language-selector'),
                label: strings.language,
                value: controller.language,
                options: {
                  AppLanguage.system: strings.followSystem,
                  AppLanguage.english: strings.english,
                  AppLanguage.simplifiedChinese: strings.simplifiedChinese,
                },
                onChanged: controller.setLanguage,
              ),
            ),
          ),

          _LanguageFeedback(controller: controller),
        ],
      ),
    );
  }
}

class _LanguageFeedback extends StatelessWidget {
  const _LanguageFeedback({required this.controller});

  final LanguageController controller;

  @override
  Widget build(BuildContext context) {
    final strings = context.l10n;

    final status = controller.status;

    if (status == LanguageSaveStatus.idle) {
      return const SizedBox.shrink();
    }

    return Padding(
      padding: const EdgeInsets.only(top: AppSpace.sm),
      child: switch (status) {
        LanguageSaveStatus.idle => const SizedBox.shrink(),

        LanguageSaveStatus.saving => Text(
          strings.languageSaving,
          style: Theme.of(context).textTheme.bodySmall,
        ),

        LanguageSaveStatus.saved => Align(
          alignment: Alignment.centerLeft,
          child: AppStatus(
            label: strings.languageSaved,
            tone: StatusTone.success,
          ),
        ),

        LanguageSaveStatus.readFailed => AppNotice(
          title: strings.languageStorageUnavailable,
          message: strings.languageReadFailed,
          icon: Icons.warning_amber_rounded,
          actionLabel: strings.retrySave,
          onAction: controller.retrySave,
        ),

        LanguageSaveStatus.writeFailed => AppNotice(
          title: strings.languageStorageUnavailable,
          message: strings.languageWriteFailed,
          icon: Icons.warning_amber_rounded,
          actionLabel: strings.retrySave,
          onAction: controller.retrySave,
        ),
      },
    );
  }
}
