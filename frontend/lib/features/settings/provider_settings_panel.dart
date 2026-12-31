import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../design_system/components/controls.dart';
import '../../design_system/components/feedback.dart';
import '../../design_system/localization/localization_extension.dart';
import '../../design_system/tokens/geometry.dart';
import '../workspace/domain/workspace_record.dart';
import 'management_repository.dart';
import 'settings_components.dart';

enum _ProviderNotice {
  verified,
  removed,
  orderSaved,
}

class ProviderSettingsPanel extends ConsumerStatefulWidget {
  const ProviderSettingsPanel({super.key});

  @override
  ConsumerState<ProviderSettingsPanel> createState() =>
      _ProviderSettingsPanelState();
}

class _ProviderSettingsPanelState
    extends ConsumerState<ProviderSettingsPanel> {
  ManagementRepository? _repository;
  Future<JsonObject>? _future;

  bool _busy = false;
  bool _verificationFailed = false;

  _ProviderNotice? _notice;
  String? _verifiedProvider;
  Object? _error;

  void _reload(ManagementRepository repository) {
    setState(() {
      _future = repository.providers();
      _error = null;
      _notice = null;
      _verificationFailed = false;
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

    if (!mounted ||
        saved != true ||
        !identical(_repository, repository)) {
      return;
    }

    _reload(repository);
  }

  Future<void> _run(
    ManagementRepository repository,
    Future<JsonObject> Function() operation, {
    required _ProviderNotice success,
    String? verificationProvider,
  }) async {
    if (_busy) return;

    setState(() {
      _busy = true;
      _notice = null;
      _error = null;
      _verificationFailed = false;
    });

    try {
      final result = await operation();

      if (!mounted ||
          !identical(_repository, repository)) {
        return;
      }

      setState(() {
        if (verificationProvider != null) {
          if (result['authenticated'] == true) {
            _notice = success;
            _verifiedProvider = verificationProvider;
          } else {
            _verificationFailed = true;
          }
        } else {
          _future = Future.value(result);
          _notice = success;
        }
      });
    } catch (error) {
      if (mounted &&
          identical(_repository, repository)) {
        setState(() => _error = error);
      }
    } finally {
      if (mounted) {
        setState(() => _busy = false);
      }
    }
  }

  Future<void> _verify(
    ManagementRepository repository,
    String provider,
  ) async {
    final l = context.l10n;

    final confirmed = await confirmSettingsAction(
      context,
      title: l.settingsVerifyProvider(
        providerName(provider),
      ),
      message: l.settingsVerifyProviderDescription,
      confirmLabel: l.settingsVerifyCredential,
    );

    if (!mounted ||
        !confirmed ||
        !identical(_repository, repository)) {
      return;
    }

    await _run(
      repository,
      () => repository.verifyCredential(provider),
      success: _ProviderNotice.verified,
      verificationProvider: provider,
    );
  }

  Future<void> _delete(
    ManagementRepository repository,
    String provider,
  ) async {
    final l = context.l10n;

    final confirmed = await confirmSettingsAction(
      context,
      title: l.settingsRemoveProviderKey(
        providerName(provider),
      ),
      message: l.settingsRemoveProviderDescription,
      confirmLabel: l.settingsRemoveKey,
    );

    if (!mounted ||
        !confirmed ||
        !identical(_repository, repository)) {
      return;
    }

    await _run(
      repository,
      () => repository.deleteCredential(provider),
      success: _ProviderNotice.removed,
    );
  }

  Future<void> _order(
    ManagementRepository repository,
    JsonObject configuration,
  ) async {
    final entries = managementRecords(
      configuration['providers'],
    );

    final available = [
      for (final entry in entries)
        entry['provider'] as String,
    ];

    final current = (configuration['order'] as List)
        .cast<String>()
        .toList();

    final order = await settingsOverlay<List<String>>(
      context,
      _ProviderOrderDialog(
        available: available,
        initial: current,
      ),
    );

    if (!mounted ||
        order == null ||
        !identical(_repository, repository)) {
      return;
    }

    await _run(
      repository,
      () => repository.setProviderOrder(order),
      success: _ProviderNotice.orderSaved,
    );
  }

  Widget _provider(
    ManagementRepository repository,
    JsonObject entry,
  ) {
    final l = context.l10n;

    final provider = entry['provider'] as String;
    final configured = entry['configured'] == true;

    return Padding(
      padding: const EdgeInsets.only(
        bottom: AppSpace.md,
      ),
      child: SettingsSection(
        title: providerName(provider),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            AppStatus(
              label: configured
                  ? l.settingsCredentialSaved
                  : l.settingsNotConfigured,
              tone: configured
                  ? StatusTone.success
                  : StatusTone.neutral,
            ),
            const SizedBox(height: AppSpace.sm),
            Wrap(
              spacing: AppSpace.sm,
              runSpacing: AppSpace.sm,
              children: [
                AppButton(
                  label: configured
                      ? l.settingsReplaceKey
                      : l.settingsAddApiKey,
                  icon: Icons.key_outlined,
                  onPressed:
                      _busy ||
                          !repository.supports(
                            'settings.provider.save',
                          )
                      ? null
                      : () => _key(
                          repository,
                          provider,
                          configured,
                        ),
                ),
                if (configured) ...[
                  AppButton(
                    label: l.settingsVerify,
                    variant: AppButtonVariant.secondary,
                    onPressed:
                        _busy ||
                            !repository.supports(
                              'settings.provider.verify',
                            )
                        ? null
                        : () => _verify(
                            repository,
                            provider,
                          ),
                  ),
                  AppButton(
                    label: l.settingsRemoveKey,
                    variant: AppButtonVariant.secondary,
                    onPressed:
                        _busy ||
                            !repository.supports(
                              'settings.provider.delete',
                            )
                        ? null
                        : () => _delete(
                            repository,
                            provider,
                          ),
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
    final l = context.l10n;

    final repository = ref.watch(
      managementRepositoryProvider,
    );

    if (!identical(repository, _repository)) {
      _repository = repository;

      _future = repository.supports(
        'settings.provider.list',
      )
          ? repository.providers()
          : null;

      _notice = null;
      _error = null;
      _verifiedProvider = null;
      _verificationFailed = false;
    }

    final notice = switch (_notice) {
      _ProviderNotice.verified =>
        l.settingsProviderVerified(
          providerName(_verifiedProvider!),
        ),
      _ProviderNotice.removed =>
        l.settingsProviderRemoved,
      _ProviderNotice.orderSaved =>
        l.settingsProviderOrderSaved,
      null => null,
    };

    return SettingsSection(
      title: l.settingsOptionalProviders,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            l.settingsProvidersDescription,
            style: Theme.of(context).textTheme.bodySmall,
          ),
          const SizedBox(height: AppSpace.md),
          if (_future == null)
            Text(l.settingsProviderRuntimeRequired)
          else
            FutureBuilder<JsonObject>(
              future: _future,
              builder: (context, snapshot) {
                final l = context.l10n;

                if (snapshot.connectionState !=
                    ConnectionState.done) {
                  return AppLoading(
                    label: l.settingsProvidersLoading,
                  );
                }

                if (snapshot.hasError ||
                    !snapshot.hasData) {
                  return AppNotice(
                    title: l.settingsProvidersUnavailable,
                    message: localizedSettingsError(
                      context,
                      snapshot.error,
                    ),
                    actionLabel: l.retry,
                    onAction: () => _reload(repository),
                  );
                }

                final configuration = snapshot.data!;

                final providers = managementRecords(
                  configuration['providers'],
                );

                final order =
                    (configuration['order'] as List)
                        .cast<String>();

                return Column(
                  crossAxisAlignment:
                      CrossAxisAlignment.stretch,
                  children: [
                    for (final provider in providers)
                      _provider(repository, provider),
                    Text(
                      l.settingsProviderFallbackOrder,
                      style: Theme.of(
                        context,
                      ).textTheme.titleSmall,
                    ),
                    const SizedBox(height: AppSpace.xs),
                    Text(
                      order.map(providerName).join(' → '),
                    ),
                    const SizedBox(height: AppSpace.sm),
                    Text(
                      l.settingsProviderFallbackDescription,
                      style: Theme.of(
                        context,
                      ).textTheme.bodySmall,
                    ),
                    const SizedBox(height: AppSpace.md),
                    AppButton(
                      label: l.settingsManageProviderOrder,
                      variant: AppButtonVariant.secondary,
                      onPressed:
                          _busy ||
                              !repository.supports(
                                'settings.provider.order',
                              )
                          ? null
                          : () => _order(
                              repository,
                              configuration,
                            ),
                    ),
                  ],
                );
              },
            ),
          if (notice != null) ...[
            const SizedBox(height: AppSpace.sm),
            AppStatus(
              label: notice,
              tone: StatusTone.success,
            ),
          ],
          if (_verificationFailed)
            SettingsError(
              message: l.settingsProviderAuthenticationFailed,
            ),
          if (_error case final error?)
            SettingsError(
              message: localizedSettingsError(
                context,
                error,
              ),
            ),
          if (_busy) ...[
            const SizedBox(height: AppSpace.sm),
            AppLoading(
              label: l.settingsProviderOperation,
            ),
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
  State<_CredentialDialog> createState() =>
      _CredentialDialogState();
}

class _CredentialDialogState extends State<_CredentialDialog> {
  final _key = TextEditingController();

  bool _busy = false;
  bool _empty = false;
  Object? _error;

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
      setState(() {
        _empty = true;
        _error = null;
      });

      return;
    }

    FocusScope.of(context).unfocus();

    _key.clear();

    setState(() {
      _busy = true;
      _empty = false;
      _error = null;
    });

    try {
      await widget.repository.saveCredential(
        widget.provider,
        value,
      );

      if (mounted) {
        Navigator.of(context).pop(true);
      }
    } catch (error) {
      if (mounted) {
        setState(() {
          _error = error;
          _busy = false;
        });
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;

    final provider = providerName(widget.provider);

    return PopScope(
      canPop: !_busy,
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            widget.replacing
                ? l.settingsReplaceProviderKey(provider)
                : l.settingsAddProviderKey(provider),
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
            decoration: InputDecoration(
              labelText: l.settingsApiKey,
              prefixIcon: const Icon(Icons.key_outlined),
            ),
          ),
          const SizedBox(height: AppSpace.md),
          Text(l.settingsCredentialDescription),
          if (_empty)
            SettingsError(
              message: l.settingsEnterApiKey,
            ),
          if (_error case final error?)
            SettingsError(
              message: error is FormatException
                  ? l.settingsInvalidApiKey
                  : localizedSettingsError(context, error),
            ),
          const SizedBox(height: AppSpace.lg),
          Wrap(
            alignment: WrapAlignment.end,
            spacing: AppSpace.sm,
            runSpacing: AppSpace.sm,
            children: [
              AppButton(
                label: l.cancel,
                variant: AppButtonVariant.secondary,
                onPressed: _busy
                    ? null
                    : () => Navigator.of(context).pop(false),
              ),
              AppButton(
                label: _busy
                    ? l.settingsSaving
                    : l.settingsSaveEncryptedKey,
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
  const _ProviderOrderDialog({
    required this.available,
    required this.initial,
  });

  final List<String> available;
  final List<String> initial;

  @override
  State<_ProviderOrderDialog> createState() =>
      _ProviderOrderDialogState();
}

class _ProviderOrderDialogState
    extends State<_ProviderOrderDialog> {
  late final List<String> _order;

  @override
  void initState() {
    super.initState();

    _order = [...widget.initial];
  }

  void _move(int index, int delta) {
    final target = index + delta;

    if (target < 0 || target >= _order.length) {
      return;
    }

    setState(() {
      final provider = _order.removeAt(index);
      _order.insert(target, provider);
    });
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;

    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          l.settingsProviderOrder,
          style: Theme.of(context).textTheme.titleLarge,
        ),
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
                    label: l.settingsMoveUp,
                    icon: Icons.arrow_upward,
                    onPressed: index == 0
                        ? null
                        : () => _move(index, -1),
                  ),
                  AppIconButton(
                    label: l.settingsMoveDown,
                    icon: Icons.arrow_downward,
                    onPressed: index == _order.length - 1
                        ? null
                        : () => _move(index, 1),
                  ),
                  AppIconButton(
                    label: l.settingsExcludeProvider,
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
          l.settingsProviderOrderDescription,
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
          child: Text(l.settingsRestoreProviderOrder),
        ),
        AppButton(
          label: l.settingsSaveProviderOrder,
          onPressed: _order.isEmpty
              ? null
              : () {
                  Navigator.of(context).pop(
                    List<String>.of(_order),
                  );
                },
        ),
      ],
    );
  }
}
