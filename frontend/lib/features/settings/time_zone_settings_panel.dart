import 'dart:async';

import 'package:flutter/material.dart';

import '../../core/configuration/time_zone_preferences.dart';
import '../../design_system/components/controls.dart';
import '../../design_system/components/date_input.dart';
import '../../design_system/components/feedback.dart';
import '../../design_system/components/select.dart';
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

    final theme = Theme.of(context);

    final zone = controller.effectiveZone;

    return GlassSurface(
      role: GlassRole.elevated,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text('Date & time', style: theme.textTheme.titleMedium),

          const SizedBox(height: AppSpace.md),

          AppSelect<TimeZoneMode>(
            label: 'Default time zone',
            value: controller.preferences.mode,
            options: const {
              TimeZoneMode.automatic: 'Use device time zone',
              TimeZoneMode.manual: 'Choose manually',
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
                      Text(zone, style: theme.textTheme.titleSmall),
                      Text(
                        '${timeZoneOffsetLabel(zone)} now',
                        style: theme.textTheme.bodySmall,
                      ),
                    ],
                  ),
                ),

                AppIconButton(
                  icon: Icons.refresh,
                  label: 'Refresh device time zone',
                  onPressed: controller.refreshing
                      ? null
                      : () {
                          unawaited(controller.refreshDeviceZone());
                        },
                ),
              ],
            ),

            if (controller.refreshing)
              const AppLoading(label: 'Checking device time zone')
            else if (controller.usingFallback)
              const AppNotice(
                title: 'Device time zone unavailable',
                message:
                    'UTC is being used. Select your '
                    'preferred time zone manually if needed.',
                icon: Icons.info_outline,
              ),
          ] else
            AppTimeZoneInput(
              value: zone,
              label: 'Preferred time zone',
              onChanged: (selected) {
                unawaited(controller.setManualTimeZone(selected));
              },
            ),

          const SizedBox(height: AppSpace.md),

          Text(
            'New projects inherit this setting. '
            'Existing project times and deadlines are preserved.',
            style: theme.textTheme.bodySmall,
          ),

          _TimeZoneSaveFeedback(controller: controller),
        ],
      ),
    );
  }
}

class _TimeZoneSaveFeedback extends StatelessWidget {
  const _TimeZoneSaveFeedback({required this.controller});

  final TimeZoneController controller;

  @override
  Widget build(BuildContext context) {
    final status = controller.saveStatus;

    if (status == TimeZoneSaveStatus.idle) {
      return const SizedBox.shrink();
    }

    if (status == TimeZoneSaveStatus.saving) {
      return const Padding(
        padding: EdgeInsets.only(top: AppSpace.sm),
        child: Text('Saving time zone preference…'),
      );
    }

    if (status == TimeZoneSaveStatus.saved) {
      return Padding(
        padding: const EdgeInsets.only(top: AppSpace.sm),
        child: Text(
          'Time zone preference saved',
          style: Theme.of(context).textTheme.bodySmall,
        ),
      );
    }

    return Padding(
      padding: const EdgeInsets.only(top: AppSpace.sm),
      child: AppNotice(
        title: 'Time zone storage unavailable',
        message: status == TimeZoneSaveStatus.readFailed
            ? 'The saved preference could not be loaded. '
                  'Automatic detection is being used.'
            : 'The preference changed for this session '
                  'but could not be saved.',
        icon: Icons.warning_amber_rounded,
        actionLabel: 'Save current preference',
        onAction: () {
          unawaited(controller.saveCurrent());
        },
      ),
    );
  }
}
