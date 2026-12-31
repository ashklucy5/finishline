import 'dart:async';

import 'package:flutter/material.dart';

import '../../core/configuration/time_zone_preferences.dart';
import '../../design_system/components/controls.dart';
import '../../design_system/components/date_input.dart';
import '../../design_system/components/feedback.dart';
import '../../design_system/components/select.dart';
import '../../design_system/localization/localization_extension.dart';
import '../../design_system/surfaces/glass_surface.dart';
import '../../design_system/tokens/geometry.dart';

class TimeZoneSettingsPanel extends StatelessWidget {
  const TimeZoneSettingsPanel({super.key});

  @override
  Widget build(BuildContext context) {
    final controller = TimeZoneScope.maybeOf(context);

    if (controller == null) {
      return const SizedBox.shrink();
    }

    final l = context.l10n;
    final theme = Theme.of(context);
    final zone = controller.effectiveZone;

    return GlassSurface(
      role: GlassRole.elevated,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            l.settingsDateTime,
            style: theme.textTheme.titleMedium,
          ),
          const SizedBox(height: AppSpace.md),
          AppSelect<TimeZoneMode>(
            label: l.settingsDefaultTimeZone,
            value: controller.preferences.mode,
            options: {
              TimeZoneMode.automatic: l.settingsDeviceTimeZone,
              TimeZoneMode.manual: l.settingsManualTimeZone,
            },
            onChanged: (mode) {
              if (mode == TimeZoneMode.automatic) {
                unawaited(controller.useDeviceTimeZone());
              } else {
                unawaited(
                  controller.setManualTimeZone(
                    controller.preferences.manualZone ??
                        controller.effectiveZone,
                  ),
                );
              }
            },
          ),
          const SizedBox(height: AppSpace.md),
          if (controller.automatic) ...[
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                const Icon(Icons.public_outlined),
                const SizedBox(width: AppSpace.sm),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        zone,
                        style: theme.textTheme.titleSmall,
                      ),
                      Text(
                        l.settingsCurrentOffset(
                          timeZoneOffsetLabel(zone),
                        ),
                        style: theme.textTheme.bodySmall,
                      ),
                    ],
                  ),
                ),
                AppIconButton(
                  icon: Icons.refresh,
                  label: l.settingsRefreshTimeZone,
                  onPressed: controller.refreshing
                      ? null
                      : () {
                          unawaited(
                            controller.refreshDeviceZone(),
                          );
                        },
                ),
              ],
            ),
            if (controller.refreshing)
              AppLoading(
                label: l.settingsCheckingTimeZone,
              )
            else if (controller.usingFallback)
              AppNotice(
                title: l.settingsTimeZoneUnavailable,
                message: l.settingsTimeZoneFallback,
                icon: Icons.info_outline,
              ),
          ] else
            AppTimeZoneInput(
              value: zone,
              label: l.settingsPreferredTimeZone,
              onChanged: (selected) {
                unawaited(
                  controller.setManualTimeZone(selected),
                );
              },
            ),
          const SizedBox(height: AppSpace.md),
          Text(
            l.settingsTimeZoneDescription,
            style: theme.textTheme.bodySmall,
          ),
          _TimeZoneSaveFeedback(
            controller: controller,
          ),
        ],
      ),
    );
  }
}

class _TimeZoneSaveFeedback extends StatelessWidget {
  const _TimeZoneSaveFeedback({
    required this.controller,
  });

  final TimeZoneController controller;

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final status = controller.saveStatus;

    if (status == TimeZoneSaveStatus.idle) {
      return const SizedBox.shrink();
    }

    if (status == TimeZoneSaveStatus.saving) {
      return Padding(
        padding: const EdgeInsets.only(top: AppSpace.sm),
        child: Text(l.settingsTimeZoneSaving),
      );
    }

    if (status == TimeZoneSaveStatus.saved) {
      return Padding(
        padding: const EdgeInsets.only(top: AppSpace.sm),
        child: Text(
          l.settingsTimeZoneSaved,
          style: Theme.of(context).textTheme.bodySmall,
        ),
      );
    }

    return Padding(
      padding: const EdgeInsets.only(top: AppSpace.sm),
      child: AppNotice(
        title: l.settingsTimeZoneStorageUnavailable,
        message: status == TimeZoneSaveStatus.readFailed
            ? l.settingsTimeZoneReadFailed
            : l.settingsTimeZoneWriteFailed,
        icon: Icons.warning_amber_rounded,
        actionLabel: l.settingsSaveCurrentTimeZone,
        onAction: () {
          unawaited(controller.saveCurrent());
        },
      ),
    );
  }
}
