import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/native/workspace_api.dart';
import '../../design_system/components/controls.dart';
import '../../design_system/components/feedback.dart';
import '../../design_system/tokens/geometry.dart';
import '../workspace/domain/workspace_record.dart';
import 'management_repository.dart';
import 'settings_components.dart';

class ProviderSettingsPanel extends ConsumerStatefulWidget {
  const ProviderSettingsPanel({super.key});

  @override
  ConsumerState<ProviderSettingsPanel> createState() =>
      _ProviderSettingsPanelState();
}

class _ProviderSettingsPanelState extends ConsumerState<ProviderSettingsPanel> {
  ManagementRepository? _repository;
  Future<JsonObject>? _future;

  bool _busy = false;

  String? _notice;
  String? _error;

  void _reload(ManagementRepository repository) {
    setState(() {
      _future = repository.providers();
      _error = null;
      _notice = null;
    });
  }

  Future<void> _key(
    ManagementRepository repository,
    String provider,
    bool configured,
  ) async {
    if (_busy) return;

    final saved = await settingsOverlay<bool>(
      context,
      _CredentialDialog(
        repository: repository,
        provider: provider,
        replacing: configured,
      ),
    );

    if (!mounted || saved != true || !identical(_repository, repository)) {
      return;
    }

    _reload(repository);
  }

  Future<void> _run(
    ManagementRepository repository,
    Future<JsonObject> Function() operation, {
    required String success,
    bool verification = false,
  }) async {
    if (_busy) return;

    setState(() {
      _busy = true;
      _notice = null;
      _error = null;
    });

    try {
      final result = await operation();

      if (!mounted || !identical(_repository, repository)) {
        return;
      }

      setState(() {
        if (verification) {
          if (result['authenticated'] == true) {
            _notice = success;
          } else {
            _error = 'The provider did not confirm authentication.';
          }
        } else {
          _future = Future.value(result);
          _notice = success;
        }
      });
    } catch (error) {
      if (mounted && identical(_repository, repository)) {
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

  Future<void> _verify(ManagementRepository repository, String provider) async {
    final confirmed = await confirmSettingsAction(
      context,
      title: 'Verify ${providerName(provider)}?',
      message:
          'FINISHLINE will contact this provider using the saved '
          'credential to check authentication. '
          'No objective or task content will be submitted, '
          'and no inference request will be made.',
      confirmLabel: 'Verify credential',
    );

    if (!mounted || !confirmed) return;

    await _run(
      repository,
      () => repository.verifyCredential(provider),
      success: '${providerName(provider)} authentication verified.',
      verification: true,
    );
  }

  Future<void> _delete(ManagementRepository repository, String provider) async {
    final confirmed = await confirmSettingsAction(
      context,
      title: 'Remove ${providerName(provider)} key?',
      message:
          'The locally saved credential will be removed. '
          'Existing projects and tasks will not be affected.',
      confirmLabel: 'Remove key',
    );

    if (!mounted || !confirmed) return;

    await _run(
      repository,
      () => repository.deleteCredential(provider),
      success: 'Provider credential removed.',
    );
  }

  Future<void> _order(
    ManagementRepository repository,
    JsonObject configuration,
  ) async {
    final entries = managementRecords(configuration['providers']);

    final available = [
      for (final entry in entries) entry['provider'] as String,
    ];

    final current = (configuration['order'] as List).cast<String>().toList();

    final order = await settingsOverlay<List<String>>(
      context,
      _ProviderOrderDialog(available: available, initial: current),
    );

    if (!mounted || order == null) return;

    await _run(
      repository,
      () => repository.setProviderOrder(order),
      success: 'Provider order saved.',
    );
  }

  Widget _provider(ManagementRepository repository, JsonObject entry) {
    final provider = entry['provider'] as String;
    final configured = entry['configured'] == true;

    return Padding(
      padding: const EdgeInsets.only(bottom: AppSpace.md),
      child: SettingsSection(
        title: providerName(provider),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            AppStatus(
              label: configured ? 'Credential saved' : 'Not configured',
              tone: configured ? StatusTone.success : StatusTone.neutral,
            ),
            const SizedBox(height: AppSpace.sm),
            Wrap(
              spacing: AppSpace.sm,
              runSpacing: AppSpace.sm,
              children: [
                AppButton(
                  label: configured ? 'Replace key' : 'Add API key',
                  icon: Icons.key_outlined,
                  onPressed:
                      _busy || !repository.supports('settings.provider.save')
                      ? null
                      : () => _key(repository, provider, configured),
                ),
                if (configured) ...[
                  AppButton(
                    label: 'Verify',
                    variant: AppButtonVariant.secondary,
                    onPressed:
                        _busy ||
                            !repository.supports('settings.provider.verify')
                        ? null
                        : () => _verify(repository, provider),
                  ),
                  AppButton(
                    label: 'Remove key',
                    variant: AppButtonVariant.secondary,
                    onPressed:
                        _busy ||
                            !repository.supports('settings.provider.delete')
                        ? null
                        : () => _delete(repository, provider),
                  ),
                ],
              ],
            ),
          ],
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final repository = ref.watch(managementRepositoryProvider);

    if (!identical(repository, _repository)) {
      _repository = repository;
      _future = repository.supports('settings.provider.list')
          ? repository.providers()
          : null;
      _notice = null;
      _error = null;
    }

    return SettingsSection(
      title: 'Optional AI providers',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            'FINISHLINE works without an AI provider. '
            'Credentials are entered manually and saved by '
            'the native encrypted credential store.',
            style: Theme.of(context).textTheme.bodySmall,
          ),
          const SizedBox(height: AppSpace.md),
          if (_future == null)
            const Text(
              'Connect the updated native runtime '
              'to configure providers.',
            )
          else
            FutureBuilder<JsonObject>(
              future: _future,
              builder: (context, snapshot) {
                if (snapshot.connectionState != ConnectionState.done) {
                  return const AppLoading(label: 'Loading provider settings');
                }

                if (snapshot.hasError) {
                  return AppNotice(
                    title: 'Provider settings unavailable',
                    message: workspaceErrorMessage(snapshot.error),
                    actionLabel: 'Retry',
                    onAction: () => _reload(repository),
                  );
                }

                final configuration = snapshot.data!;

                final providers = managementRecords(configuration['providers']);

                final order = (configuration['order'] as List).cast<String>();

                return Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    for (final provider in providers)
                      _provider(repository, provider),
                    Text(
                      'Provider fallback order',
                      style: Theme.of(context).textTheme.titleSmall,
                    ),
                    const SizedBox(height: AppSpace.xs),
                    Text(order.map(providerName).join(' → ')),
                    const SizedBox(height: AppSpace.sm),
                    Text(
                      'A provider must have a saved key and a valid '
                      'free-account allocation before evaluation. '
                      'The native engine retains its existing '
                      'operation-specific provider policy.',
                      style: Theme.of(context).textTheme.bodySmall,
                    ),
                    const SizedBox(height: AppSpace.md),
                    AppButton(
                      label: 'Manage provider order',
                      variant: AppButtonVariant.secondary,
                      onPressed:
                          _busy ||
                              !repository.supports('settings.provider.order')
                          ? null
                          : () => _order(repository, configuration),
                    ),
                  ],
                );
              },
            ),
          if (_notice != null) ...[
            const SizedBox(height: AppSpace.sm),
            AppStatus(label: _notice!, tone: StatusTone.success),
          ],
          if (_error != null) SettingsError(message: _error!),
          if (_busy) ...[
            const SizedBox(height: AppSpace.sm),
            const AppLoading(label: 'Completing provider operation'),
          ],
        ],
      ),
    );
  }
}

class _CredentialDialog extends StatefulWidget {
  const _CredentialDialog({
    required this.repository,
    required this.provider,
    required this.replacing,
  });

  final ManagementRepository repository;
  final String provider;
  final bool replacing;

  @override
  State<_CredentialDialog> createState() => _CredentialDialogState();
}

class _CredentialDialogState extends State<_CredentialDialog> {
  final _key = TextEditingController();

  bool _busy = false;
  String? _error;

  @override
  void dispose() {
    _key.clear();
    _key.dispose();

    super.dispose();
  }

  Future<void> _save() async {
    if (_busy) return;

    final value = _key.text.trim();

    if (value.isEmpty) {
      setState(() => _error = 'Enter your API key.');
      return;
    }

    FocusScope.of(context).unfocus();
    _key.clear();

    setState(() {
      _busy = true;
      _error = null;
    });

    try {
      await widget.repository.saveCredential(widget.provider, value);

      if (mounted) {
        Navigator.of(context).pop(true);
      }
    } catch (error) {
      if (mounted) {
        setState(() {
          _error = workspaceErrorMessage(error);
          _busy = false;
        });
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    return PopScope(
      canPop: !_busy,
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            '${widget.replacing ? 'Replace' : 'Add'} '
            '${providerName(widget.provider)} key',
            style: Theme.of(context).textTheme.titleLarge,
          ),
          const SizedBox(height: AppSpace.md),
          TextField(
            key: const ValueKey('provider-secret-input'),
            controller: _key,
            enabled: !_busy,
            obscureText: true,
            autocorrect: false,
            enableSuggestions: false,
            decoration: const InputDecoration(
              labelText: 'API key',
              prefixIcon: Icon(Icons.key_outlined),
            ),
          ),
          const SizedBox(height: AppSpace.md),
          const Text(
            'Saving a key does not contact the provider. '
            'The key will not be displayed again by this interface.',
          ),
          if (_error != null) SettingsError(message: _error!),
          const SizedBox(height: AppSpace.lg),
          Wrap(
            alignment: WrapAlignment.end,
            spacing: AppSpace.sm,
            runSpacing: AppSpace.sm,
            children: [
              AppButton(
                label: 'Cancel',
                variant: AppButtonVariant.secondary,
                onPressed: _busy
                    ? null
                    : () => Navigator.of(context).pop(false),
              ),
              AppButton(
                label: _busy ? 'Saving…' : 'Save encrypted key',
                onPressed: _busy ? null : _save,
              ),
            ],
          ),
        ],
      ),
    );
  }
}

class _ProviderOrderDialog extends StatefulWidget {
  const _ProviderOrderDialog({required this.available, required this.initial});

  final List<String> available;
  final List<String> initial;

  @override
  State<_ProviderOrderDialog> createState() => _ProviderOrderDialogState();
}

class _ProviderOrderDialogState extends State<_ProviderOrderDialog> {
  late final List<String> _order;

  @override
  void initState() {
    super.initState();

    _order = [...widget.initial];
  }

  void _move(int index, int delta) {
    final target = index + delta;

    if (target < 0 || target >= _order.length) return;

    setState(() {
      final provider = _order.removeAt(index);
      _order.insert(target, provider);
    });
  }

  @override
  Widget build(BuildContext context) {
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text('Provider order', style: Theme.of(context).textTheme.titleLarge),
        const SizedBox(height: AppSpace.md),
        for (var index = 0; index < _order.length; index++)
          Wrap(
            alignment: WrapAlignment.spaceBetween,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Text(providerName(_order[index])),
              Wrap(
                children: [
                  AppIconButton(
                    label: 'Move up',
                    icon: Icons.arrow_upward,
                    onPressed: index == 0 ? null : () => _move(index, -1),
                  ),
                  AppIconButton(
                    label: 'Move down',
                    icon: Icons.arrow_downward,
                    onPressed: index == _order.length - 1
                        ? null
                        : () => _move(index, 1),
                  ),
                  AppIconButton(
                    label: 'Exclude provider',
                    icon: Icons.close,
                    onPressed: () {
                      setState(() => _order.removeAt(index));
                    },
                  ),
                ],
              ),
            ],
          ),
        for (final provider in widget.available)
          if (!_order.contains(provider))
            ListTile(
              contentPadding: EdgeInsets.zero,
              title: Text(providerName(provider)),
              trailing: const Icon(Icons.add),
              onTap: () {
                setState(() => _order.add(provider));
              },
            ),
        const SizedBox(height: AppSpace.md),
        Text(
          'Removing a provider from this order does not delete its key. '
          'To keep FINISHLINE offline, simply decline evaluation '
          'requests or remove the saved credentials.',
          style: Theme.of(context).textTheme.bodySmall,
        ),
        const SizedBox(height: AppSpace.md),
        TextButton(
          onPressed: () {
            setState(() {
              _order
                ..clear()
                ..addAll(widget.available);
            });
          },
          child: const Text('Restore default order'),
        ),
        AppButton(
          label: 'Save provider order',
          onPressed: _order.isEmpty
              ? null
              : () => Navigator.of(context).pop(List<String>.of(_order)),
        ),
      ],
    );
  }
}
