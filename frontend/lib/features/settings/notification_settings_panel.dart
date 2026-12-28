import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../design_system/components/controls.dart';
import '../../design_system/components/feedback.dart';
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
  String? _error;

  Future<void> _refresh({bool request = false}) async {
    if (_busy) return;

    setState(() {
      _busy = true;
      _error = null;
    });

    try {
      final access = ref.read(notificationAccessProvider);

      final status = request ? await access.request() : await access.status();

      if (mounted) {
        setState(() => _status = status);
      }
    } catch (_) {
      if (mounted) {
        setState(() {
          _error = 'Notification permission could not be checked.';
        });
      }
    } finally {
      if (mounted) {
        setState(() => _busy = false);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final access = ref.watch(notificationAccessProvider);

    final label = switch (_status) {
      NotificationAccessStatus.allowed => 'Notifications allowed',
      NotificationAccessStatus.denied => 'Notifications denied',
      NotificationAccessStatus.unsupported => 'Platform unsupported',
      null => 'Permission not checked',
    };

    return SettingsSection(
      title: 'Notifications',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (!access.supported)
            const Text(
              'Native notification permissions are not available '
              'through the current platform integration. '
              'Local reminders remain available in FINISHLINE.',
            )
          else ...[
            AppStatus(
              label: label,
              tone: _status == NotificationAccessStatus.allowed
                  ? StatusTone.success
                  : StatusTone.neutral,
            ),
            const SizedBox(height: AppSpace.md),
            const Text(
              'Allow Android to show reminders for scheduled '
              'commitments and tasks.',
            ),
            const SizedBox(height: AppSpace.md),
            Wrap(
              spacing: AppSpace.sm,
              runSpacing: AppSpace.sm,
              children: [
                AppButton(
                  label: 'Check permission',
                  variant: AppButtonVariant.secondary,
                  onPressed: _busy ? null : () => _refresh(),
                ),
                AppButton(
                  label: 'Allow notifications',
                  onPressed:
                      _busy || _status == NotificationAccessStatus.allowed
                      ? null
                      : () => _refresh(request: true),
                ),
              ],
            ),
            if (_error != null) SettingsError(message: _error!),
          ],
        ],
      ),
    );
  }
}
