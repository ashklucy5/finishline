import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../design_system/components/controls.dart';
import '../../design_system/components/feedback.dart';
import '../../design_system/localization/localization_extension.dart';
import '../../design_system/tokens/geometry.dart';
import '../execution/application/notification_access.dart';
import 'settings_components.dart';

class NotificationSettingsPanel extends ConsumerStatefulWidget {
  const NotificationSettingsPanel({super.key});

  @override
  ConsumerState<NotificationSettingsPanel> createState() =>
      _NotificationSettingsPanelState();
}

class _NotificationSettingsPanelState
    extends ConsumerState<NotificationSettingsPanel> {
  NotificationAccessStatus? _status;

  bool _busy = false;
  bool _failed = false;

  Future<void> _refresh({
    bool request = false,
  }) async {
    if (_busy) return;

    setState(() {
      _busy = true;
      _failed = false;
    });

    try {
      final access = ref.read(notificationAccessProvider);

      final status = request
          ? await access.request()
          : await access.status();

      if (mounted) {
        setState(() => _status = status);
      }
    } catch (_) {
      if (mounted) {
        setState(() => _failed = true);
      }
    } finally {
      if (mounted) {
        setState(() => _busy = false);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;

    final access = ref.watch(notificationAccessProvider);

    final label = switch (_status) {
      NotificationAccessStatus.allowed =>
        l.settingsNotificationsAllowed,
      NotificationAccessStatus.denied =>
        l.settingsNotificationsDenied,
      NotificationAccessStatus.unsupported =>
        l.settingsPlatformUnsupported,
      null => l.settingsPermissionUnchecked,
    };

    return SettingsSection(
      title: l.notifications,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (!access.supported)
            Text(l.settingsNotificationUnsupported)
          else ...[
            AppStatus(
              label: label,
              tone: _status == NotificationAccessStatus.allowed
                  ? StatusTone.success
                  : StatusTone.neutral,
            ),
            const SizedBox(height: AppSpace.md),
            Text(l.settingsNotificationDescription),
            const SizedBox(height: AppSpace.md),
            Wrap(
              spacing: AppSpace.sm,
              runSpacing: AppSpace.sm,
              children: [
                AppButton(
                  label: l.settingsCheckPermission,
                  variant: AppButtonVariant.secondary,
                  onPressed: _busy
                      ? null
                      : () => _refresh(),
                ),
                AppButton(
                  label: l.settingsAllowNotifications,
                  onPressed:
                      _busy ||
                          _status ==
                              NotificationAccessStatus.allowed
                      ? null
                      : () => _refresh(request: true),
                ),
              ],
            ),
            if (_failed)
              SettingsError(
                message: l.settingsNotificationCheckFailed,
              ),
          ],
        ],
      ),
    );
  }
}
