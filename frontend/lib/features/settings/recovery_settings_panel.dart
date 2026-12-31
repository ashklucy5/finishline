import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/native/profile_recovery.dart';
import '../../core/native/workspace_api.dart';
import '../../design_system/components/controls.dart';
import '../../design_system/components/overlays.dart';
import '../../design_system/localization/localization_extension.dart';
import '../../design_system/surfaces/glass_surface.dart';
import '../../design_system/tokens/geometry.dart';
import '../runtime/runtime_controller.dart';
import 'recovery_dialog.dart';

class RecoverySettingsPanel extends ConsumerWidget {
  const RecoverySettingsPanel({super.key});

  Future<void> _open(
    BuildContext context,
    RecoveryOperation operation,
  ) {
    return AppOverlays.dialog<void>(
      context: context,
      dismissible: false,
      child: RecoveryDialog(operation: operation),
    );
  }

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l = context.l10n;

    final runtime = ref.watch(runtimeControllerProvider);

    final api = ref.watch(workspaceApiProvider);

    final available =
        ProfileRecovery.supported && !runtime.busy;

    final canExport =
        available &&
        runtime.ready &&
        api.supports('settings.backup.export');

    return GlassSurface(
      role: GlassRole.elevated,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            l.settingsBackupRecovery,
            style: Theme.of(context).textTheme.titleMedium,
          ),
          const SizedBox(height: AppSpace.sm),
          Text(l.settingsBackupDescription),
          const SizedBox(height: AppSpace.md),
          Wrap(
            spacing: AppSpace.sm,
            runSpacing: AppSpace.sm,
            children: [
              AppButton(
                label: l.settingsExportBackup,
                icon: Icons.file_upload_outlined,
                onPressed: canExport
                    ? () => _open(
                        context,
                        RecoveryOperation.export,
                      )
                    : null,
              ),
              AppButton(
                label: l.settingsRestoreBackup,
                icon: Icons.restore_outlined,
                variant: AppButtonVariant.secondary,
                onPressed: available
                    ? () => _open(
                        context,
                        RecoveryOperation.restore,
                      )
                    : null,
              ),
              AppButton(
                label: l.settingsManageProfiles,
                icon: Icons.folder_shared_outlined,
                variant: AppButtonVariant.secondary,
                onPressed: available
                    ? () => _open(
                        context,
                        RecoveryOperation.activate,
                      )
                    : null,
              ),
            ],
          ),
          if (!runtime.ready)
            Padding(
              padding: const EdgeInsets.only(
                top: AppSpace.sm,
              ),
              child: Text(
                l.settingsBackupDisconnected,
                style: Theme.of(context).textTheme.bodySmall,
              ),
            ),
        ],
      ),
    );
  }
}
