import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/native/workspace_api.dart';
import '../../design_system/components/controls.dart';
import '../../design_system/components/feedback.dart';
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

class _SecuritySettingsPanelState extends ConsumerState<SecuritySettingsPanel> {
  ManagementRepository? _repository;
  Future<JsonObject>? _status;

  bool _busy = false;
  String? _message;
  String? _error;

  Future<void> _backup(ManagementRepository repository) async {
    if (_busy) return;

    final confirmed = await confirmSettingsAction(
      context,
      title: 'Check local backup?',
      message:
          'FINISHLINE will use its existing automatic backup policy. '
          'If a new recovery point is needed, it will create and verify '
          'one before applying the configured retention policy.',
      confirmLabel: 'Check backup',
    );

    if (!mounted || !confirmed) return;

    setState(() {
      _busy = true;
      _message = null;
      _error = null;
    });

    try {
      final result = await repository.checkBackup();

      if (!mounted) return;

      setState(() {
        _message = result['created'] == true
            ? 'A new verified local backup was created.'
            : 'No new daily backup was required.';
      });
    } catch (error) {
      if (mounted) {
        setState(() {
          _error = workspaceErrorMessage(error);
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
    final repository = ref.watch(managementRepositoryProvider);

    if (!identical(_repository, repository)) {
      _repository = repository;
      _status = repository.supports('settings.status')
          ? repository.status()
          : null;
      _message = null;
      _error = null;
    }

    return SettingsSection(
      title: 'Security and recovery',
      child: _status == null
          ? const Text(
              'Connect the updated native runtime '
              'to access local security management.',
            )
          : FutureBuilder<JsonObject>(
              future: _status,
              builder: (context, snapshot) {
                if (snapshot.connectionState != ConnectionState.done) {
                  return const AppLoading(label: 'Checking local services');
                }

                if (snapshot.hasError) {
                  return AppNotice(
                    title: 'Security status unavailable',
                    message: workspaceErrorMessage(snapshot.error),
                    actionLabel: 'Retry',
                    onAction: () {
                      setState(() {
                        _status = repository.status();
                      });
                    },
                  );
                }

                final status = snapshot.data!;

                return Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    const AppStatus(
                      label: 'Local runtime connected',
                      tone: StatusTone.success,
                    ),
                    const SizedBox(height: AppSpace.md),
                    AppStatus(
                      label: status['provider_credentials'] == true
                          ? 'Provider credential storage available'
                          : 'Provider credential storage unavailable',
                      tone: status['provider_credentials'] == true
                          ? StatusTone.success
                          : StatusTone.warning,
                    ),
                    const SizedBox(height: AppSpace.sm),
                    AppStatus(
                      label: status['automatic_backup'] == true
                          ? 'Automatic backup available'
                          : 'Automatic backup unavailable',
                      tone: status['automatic_backup'] == true
                          ? StatusTone.success
                          : StatusTone.warning,
                    ),
                    const SizedBox(height: AppSpace.md),
                    Text(
                      'Local recovery points are managed by the '
                      'native backup engine.',
                      style: Theme.of(context).textTheme.bodySmall,
                    ),
                    const SizedBox(height: AppSpace.md),
                    AppButton(
                      label: _busy ? 'Checking backup…' : 'Check local backup',
                      icon: Icons.backup_outlined,
                      onPressed:
                          _busy ||
                              status['automatic_backup'] != true ||
                              !repository.supports('settings.backup.check')
                          ? null
                          : () => _backup(repository),
                    ),
                    if (_message != null) ...[
                      const SizedBox(height: AppSpace.sm),
                      AppStatus(label: _message!, tone: StatusTone.success),
                    ],
                    if (_error != null) SettingsError(message: _error!),
                    const SizedBox(height: AppSpace.lg),
                    const Text('Portable recovery'),
                    const SizedBox(height: AppSpace.xs),
                    Text(
                      'Portable archive import and profile activation '
                      'require a dedicated protected recovery flow. '
                      'They are not yet available from this screen.',
                      style: Theme.of(context).textTheme.bodySmall,
                    ),
                  ],
                );
              },
            ),
    );
  }
}
