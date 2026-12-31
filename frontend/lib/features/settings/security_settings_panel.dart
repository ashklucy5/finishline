import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../design_system/components/controls.dart';
import '../../design_system/components/feedback.dart';
import '../../design_system/localization/localization_extension.dart';
import '../../design_system/tokens/geometry.dart';
import '../workspace/domain/workspace_record.dart';
import 'management_repository.dart';
import 'settings_components.dart';

class SecuritySettingsPanel extends ConsumerStatefulWidget {
  const SecuritySettingsPanel({super.key});

  @override
  ConsumerState<SecuritySettingsPanel> createState() =>
      _SecuritySettingsPanelState();
}

class _SecuritySettingsPanelState
    extends ConsumerState<SecuritySettingsPanel> {
  ManagementRepository? _repository;
  Future<JsonObject>? _status;

  bool _busy = false;
  bool? _backupCreated;
  Object? _error;

  Future<void> _backup(
    ManagementRepository repository,
  ) async {
    if (_busy) return;

    final l = context.l10n;

    final confirmed = await confirmSettingsAction(
      context,
      title: l.settingsCheckBackupTitle,
      message: l.settingsCheckBackupDescription,
      confirmLabel: l.settingsCheckBackup,
    );

    if (!mounted ||
        !confirmed ||
        !identical(repository, _repository)) {
      return;
    }

    setState(() {
      _busy = true;
      _backupCreated = null;
      _error = null;
    });

    try {
      final result = await repository.checkBackup();

      if (!mounted ||
          !identical(repository, _repository)) {
        return;
      }

      setState(() {
        _backupCreated = result['created'] == true;
      });
    } catch (error) {
      if (mounted &&
          identical(repository, _repository)) {
        setState(() => _error = error);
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

    final repository = ref.watch(
      managementRepositoryProvider,
    );

    if (!identical(_repository, repository)) {
      _repository = repository;

      _status = repository.supports('settings.status')
          ? repository.status()
          : null;

      _backupCreated = null;
      _error = null;
    }

    return SettingsSection(
      title: l.settingsSecurityRecovery,
      child: _status == null
          ? Text(l.settingsSecurityRuntimeRequired)
          : FutureBuilder<JsonObject>(
              future: _status,
              builder: (context, snapshot) {
                final l = context.l10n;

                if (snapshot.connectionState !=
                    ConnectionState.done) {
                  return AppLoading(
                    label: l.settingsCheckingServices,
                  );
                }

                if (snapshot.hasError ||
                    !snapshot.hasData) {
                  return AppNotice(
                    title: l.settingsSecurityUnavailable,
                    message: localizedSettingsError(
                      context,
                      snapshot.error,
                    ),
                    actionLabel: l.retry,
                    onAction: () {
                      setState(() {
                        _status = repository.status();
                      });
                    },
                  );
                }

                final status = snapshot.data!;

                final credentialsAvailable =
                    status['provider_credentials'] == true;

                final backupAvailable =
                    status['automatic_backup'] == true;

                return Column(
                  crossAxisAlignment:
                      CrossAxisAlignment.stretch,
                  children: [
                    AppStatus(
                      label: l.settingsLocalRuntimeConnected,
                      tone: StatusTone.success,
                    ),
                    const SizedBox(height: AppSpace.md),
                    AppStatus(
                      label: credentialsAvailable
                          ? l.settingsCredentialStorageAvailable
                          : l.settingsCredentialStorageUnavailable,
                      tone: credentialsAvailable
                          ? StatusTone.success
                          : StatusTone.warning,
                    ),
                    const SizedBox(height: AppSpace.sm),
                    AppStatus(
                      label: backupAvailable
                          ? l.settingsAutomaticBackupAvailable
                          : l.settingsAutomaticBackupUnavailable,
                      tone: backupAvailable
                          ? StatusTone.success
                          : StatusTone.warning,
                    ),
                    const SizedBox(height: AppSpace.md),
                    Text(
                      l.settingsRecoveryPointsDescription,
                      style: Theme.of(
                        context,
                      ).textTheme.bodySmall,
                    ),
                    const SizedBox(height: AppSpace.md),
                    AppButton(
                      label: _busy
                          ? l.settingsCheckingBackup
                          : l.settingsCheckLocalBackup,
                      icon: Icons.backup_outlined,
                      onPressed:
                          _busy ||
                              !backupAvailable ||
                              !repository.supports(
                                'settings.backup.check',
                              )
                          ? null
                          : () => _backup(repository),
                    ),
                    if (_backupCreated
                        case final created?) ...[
                      const SizedBox(height: AppSpace.sm),
                      AppStatus(
                        label: created
                            ? l.settingsBackupCreated
                            : l.settingsBackupNotRequired,
                        tone: StatusTone.success,
                      ),
                    ],
                    if (_error case final error?)
                      SettingsError(
                        message: localizedSettingsError(
                          context,
                          error,
                        ),
                      ),
                    const SizedBox(height: AppSpace.lg),
                    Text(l.settingsPortableRecovery),
                    const SizedBox(height: AppSpace.xs),
                    Text(
                      l.settingsPortableRecoveryDescription,
                      style: Theme.of(
                        context,
                      ).textTheme.bodySmall,
                    ),
                  ],
                );
              },
            ),
    );
  }
}
