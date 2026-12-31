import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/native/native_protocol.dart';
import '../../core/native/profile_recovery.dart';
import '../../core/native/workspace_api.dart';
import '../../design_system/components/controls.dart';
import '../../design_system/components/feedback.dart';
import '../../design_system/localization/localization_extension.dart';
import '../../design_system/tokens/geometry.dart';
import '../../l10n/generated/app_localizations.dart';
import '../runtime/runtime_controller.dart';
import 'settings_components.dart';

enum RecoveryOperation { export, restore, activate }

enum _RecoveryNotice {
  exported,
  exportCancelled,
  recoveryCancelled,
  restored,
  activated,
  generationFailed,
  clipboardFailed,
}

enum _RecoveryFailure {
  invalidExport,
  disconnectFailed,
}

class RecoveryDialog extends ConsumerStatefulWidget {
  const RecoveryDialog({
    super.key,
    required this.operation,
  });

  final RecoveryOperation operation;

  @override
  ConsumerState<RecoveryDialog> createState() =>
      _RecoveryDialogState();
}

class _RecoveryDialogState extends ConsumerState<RecoveryDialog> {
  final _form = GlobalKey<FormState>();
  final _credential = TextEditingController();
  final _confirmation = TextEditingController();

  Future<ProfileCatalog>? _profiles;

  String? _selected;
  Object? _error;
  _RecoveryNotice? _notice;

  int _credentialKind = 1;

  bool _confirmed = false;
  bool _showCredential = false;
  bool _busy = false;
  bool _mustRestart = false;
  bool _cleanupFailed = false;

  bool get _isExport =>
      widget.operation == RecoveryOperation.export;

  bool get _isRestore =>
      widget.operation == RecoveryOperation.restore;

  bool get _isActivate =>
      widget.operation == RecoveryOperation.activate;

  @override
  void initState() {
    super.initState();

    if (_isActivate) {
      _profiles = ProfileRecovery.listProfiles();
    }
  }

  @override
  void dispose() {
    _credential.clear();
    _confirmation.clear();

    _credential.dispose();
    _confirmation.dispose();

    super.dispose();
  }

  String _title(AppLocalizations l) {
    return switch (widget.operation) {
      RecoveryOperation.export => l.recExportTitle,
      RecoveryOperation.restore => l.recRestoreTitle,
      RecoveryOperation.activate => l.recSwitchProfile,
    };
  }

  String _action(AppLocalizations l) {
    return switch (widget.operation) {
      RecoveryOperation.export => l.recCreateBackup,
      RecoveryOperation.restore => l.recChooseRestore,
      RecoveryOperation.activate => l.recSwitchProfile,
    };
  }

  String _noticeText(
    AppLocalizations l,
    _RecoveryNotice notice,
  ) {
    return switch (notice) {
      _RecoveryNotice.exported => l.recExportSuccess,
      _RecoveryNotice.exportCancelled => l.recExportCancelled,
      _RecoveryNotice.recoveryCancelled => l.recCancelled,
      _RecoveryNotice.restored => l.recRestoreSuccess,
      _RecoveryNotice.activated => l.recActivationSuccess,
      _RecoveryNotice.generationFailed =>
        l.recPasswordGenerationFailed,
      _RecoveryNotice.clipboardFailed => l.recClipboardFailed,
    };
  }

  String _errorText(Object error) {
    final l = context.l10n;

    if (error is _RecoveryFailure) {
      return switch (error) {
        _RecoveryFailure.invalidExport => l.recInvalidExport,
        _RecoveryFailure.disconnectFailed => l.recDisconnectFailed,
      };
    }

    if (error is NativeFailure) {
      return switch (error.code) {
        'unsupported_platform' => l.recUnsupported,
        'destination_exists' => l.recDestinationExists,
        'recovery_unavailable' => l.recWorkspaceUnavailable,
        'restore_failed' => l.recRestoreFailed,
        'activation_failed' => l.recActivationFailed,
        'profile_change_failed' => switch (error.status) {
          -1 => l.recInvalidInput,
          -2 => l.recProfileBusy,
          -3 => l.recVerificationFailed,
          -4 => l.recActivationSaveFailed,
          _ => l.recProfileFailed,
        },
        _ => localizedSettingsError(context, error),
      };
    }

    if (error is FormatException) {
      return l.recInvalidInput;
    }

    return localizedSettingsError(context, error);
  }

  String? _validateCredential(String? value) {
    try {
      final encoded = PortableCredential.encode(
        value ?? '',
        kind: _credentialKind,
      );

      encoded.fillRange(0, encoded.length, 0);

      return null;
    } on FormatException {
      final l = context.l10n;

      return _credentialKind == 1
          ? l.recInvalidPassword
          : l.recInvalidKey;
    }
  }

  Future<void> _execute() async {
    if (_busy || !_confirmed || _mustRestart) {
      return;
    }

    if (_isActivate && _selected == null) {
      return;
    }

    if (!_isActivate &&
        !(_form.currentState?.validate() ?? false)) {
      return;
    }

    final secret = _isActivate
        ? null
        : PortableCredential.encode(
            _credential.text,
            kind: _credentialKind,
          );

    FocusScope.of(context).unfocus();

    setState(() {
      _busy = true;
      _error = null;
      _notice = null;
      _cleanupFailed = false;
      _showCredential = false;
    });

    try {
      _credential.clear();
      _confirmation.clear();

      if (_isExport) {
        await _export(secret!);
      } else {
        await _recover(secret);
      }
    } catch (error) {
      if (mounted) {
        setState(() {
          _error = error;
        });
      }
    } finally {
      if (secret != null) {
        secret.fillRange(0, secret.length, 0);
      }

      if (mounted) {
        setState(() {
          _busy = false;
          _confirmed = false;
        });
      }
    }
  }

  Future<void> _export(Uint8List secret) async {
    final api = ref.read(workspaceApiProvider);

    final raw = await api.call(
      'settings.backup.export',
      {
        'password': base64Encode(secret),
        'confirmed': true,
      },
    );

    if (raw is! Map ||
        raw['id'] is! String ||
        raw['path'] is! String) {
      throw _RecoveryFailure.invalidExport;
    }

    final exportId = raw['id'] as String;
    final archivePath = raw['path'] as String;

    var saved = false;

    try {
      if (mounted) {
        saved = await ProfileRecovery.saveArchive(archivePath);
      }
    } finally {
      try {
        await api.call(
          'settings.backup.discard',
          {'id': exportId},
        );
      } catch (_) {
        if (mounted) {
          setState(() {
            _cleanupFailed = true;
          });
        }
      }
    }

    if (!mounted) {
      return;
    }

    setState(() {
      _notice = saved
          ? _RecoveryNotice.exported
          : _RecoveryNotice.exportCancelled;
    });
  }

  Future<void> _recover(Uint8List? secret) async {
    final archive = _isRestore
        ? await ProfileRecovery.selectArchive()
        : null;

    if (_isRestore && archive == null) {
      if (mounted) {
        setState(() {
          _notice = _RecoveryNotice.recoveryCancelled;
        });
      }

      return;
    }

    if (!mounted) {
      return;
    }

    final controller = ref.read(
      runtimeControllerProvider.notifier,
    );

    final disconnected = await controller.disconnect();

    if (!mounted) {
      return;
    }

    if (!disconnected) {
      throw _RecoveryFailure.disconnectFailed;
    }

    // Never reuse the previous workspace after disconnecting
    // for a restore or profile activation.
    setState(() {
      _mustRestart = true;
    });

    if (_isRestore) {
      await ProfileRecovery.restore(
        archive: archive!,
        credentialKind: _credentialKind,
        credential: secret!,
      );
    } else {
      await ProfileRecovery.activate(_selected!);
    }

    if (!mounted) {
      return;
    }

    setState(() {
      _notice = _isRestore
          ? _RecoveryNotice.restored
          : _RecoveryNotice.activated;
    });
  }

  void _exit() {
    if (Platform.isAndroid) {
      unawaited(SystemNavigator.pop());
    } else if (Platform.isWindows) {
      exit(0);
    }
  }

  void _generatePassword() {
    if (_busy || _mustRestart) {
      return;
    }

    try {
      final password = PortableCredential.generatePassword();

      setState(() {
        _credential.text = password;
        _confirmation.text = password;
        _showCredential = true;
        _confirmed = false;
        _error = null;
        _notice = null;
      });
    } catch (_) {
      if (mounted) {
        setState(() {
          _notice = _RecoveryNotice.generationFailed;
        });
      }
    }
  }

  Future<void> _copyPassword() async {
    if (_busy || _credential.text.isEmpty) {
      return;
    }

    try {
      await Clipboard.setData(
        ClipboardData(text: _credential.text),
      );

      if (!mounted) {
        return;
      }

      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(context.l10n.recPasswordCopied),
        ),
      );
    } catch (_) {
      if (mounted) {
        setState(() {
          _notice = _RecoveryNotice.clipboardFailed;
        });
      }
    }
  }

  Widget _credentialFields() {
    final l = context.l10n;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (_isRestore) ...[
          RadioGroup<int>(
            groupValue: _credentialKind,
            onChanged: (value) {
              if (value == null || _busy) {
                return;
              }

              setState(() {
                _credentialKind = value;
                _credential.clear();
                _confirmed = false;
                _showCredential = false;
                _error = null;
                _notice = null;
              });

              _form.currentState?.reset();
            },
            child: Column(
              children: [
                RadioListTile<int>(
                  value: 1,
                  enabled: !_busy,
                  title: Text(l.recPassword),
                ),
                RadioListTile<int>(
                  value: 2,
                  enabled: !_busy,
                  title: Text(l.recKey),
                ),
              ],
            ),
          ),
          const SizedBox(height: AppSpace.sm),
        ],

        TextFormField(
          key: const ValueKey('recovery-credential'),
          controller: _credential,
          enabled: !_busy,
          obscureText: !_showCredential,
          enableSuggestions: false,
          autocorrect: false,
          autofillHints: const [],
          keyboardType: TextInputType.visiblePassword,
          validator: _validateCredential,
          decoration: InputDecoration(
            labelText: _credentialKind == 1
                ? l.recPassword
                : l.recKey,
            errorMaxLines: 5,
            suffixIcon: IconButton(
              tooltip: _showCredential
                  ? l.recHideCredential
                  : l.recShowCredential,
              icon: Icon(
                _showCredential
                    ? Icons.visibility_off_outlined
                    : Icons.visibility_outlined,
              ),
              onPressed: _busy
                  ? null
                  : () {
                      setState(() {
                        _showCredential = !_showCredential;
                      });
                    },
            ),
          ),
        ),

        if (_isExport) ...[
          Wrap(
            spacing: AppSpace.xs,
            runSpacing: AppSpace.xs,
            children: [
              TextButton.icon(
                onPressed: _busy ? null : _generatePassword,
                icon: const Icon(Icons.key_outlined),
                label: Text(l.recGeneratePassword),
              ),
              TextButton.icon(
                onPressed: _busy ? null : _copyPassword,
                icon: const Icon(Icons.copy_outlined),
                label: Text(l.recCopyPassword),
              ),
            ],
          ),

          const SizedBox(height: AppSpace.xs),

          TextFormField(
            key: const ValueKey('recovery-confirmation'),
            controller: _confirmation,
            enabled: !_busy,
            obscureText: true,
            enableSuggestions: false,
            autocorrect: false,
            autofillHints: const [],
            keyboardType: TextInputType.visiblePassword,
            validator: (value) {
              if (value != _credential.text) {
                return context.l10n.recPasswordMismatch;
              }

              return null;
            },
            decoration: InputDecoration(
              labelText: l.recConfirmPassword,
              errorMaxLines: 5,
            ),
          ),

          const SizedBox(height: AppSpace.sm),

          Text(
            l.recPasswordAdvice,
            style: Theme.of(context).textTheme.bodySmall,
          ),
        ],
      ],
    );
  }

  Widget _profileSelection() {
    return FutureBuilder<ProfileCatalog>(
      future: _profiles,
      builder: (context, snapshot) {
        final l = context.l10n;

        if (snapshot.hasError) {
          return Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Text(l.recProfileLoadFailed),
              const SizedBox(height: AppSpace.sm),
              AppButton(
                label: l.retry,
                variant: AppButtonVariant.secondary,
                onPressed: _busy
                    ? null
                    : () {
                        setState(() {
                          _selected = null;
                          _confirmed = false;
                          _profiles = ProfileRecovery.listProfiles();
                        });
                      },
              ),
            ],
          );
        }

        final data = snapshot.data;

        if (data == null) {
          return const LinearProgressIndicator();
        }

        if (data.profiles.isEmpty) {
          return Text(l.recNoProfiles);
        }

        return RadioGroup<String>(
          groupValue: _selected,
          onChanged: (value) {
            if (_busy ||
                value == null ||
                value == data.active) {
              return;
            }

            setState(() {
              _selected = value;
              _confirmed = false;
            });
          },
          child: Column(
            children: [
              for (final profile in data.profiles)
                RadioListTile<String>(
                  value: profile,
                  enabled: !_busy && profile != data.active,
                  title: Text(
                    profile == 'default'
                        ? l.recOriginalProfile
                        : l.recRecoveredProfile,
                  ),
                  subtitle: Text(
                    profile == data.active
                        ? l.recActiveProfile
                        : profile,
                  ),
                ),
            ],
          ),
        );
      },
    );
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final error = _error;
    final notice = _notice;

    return PopScope<void>(
      canPop: !_busy && !_mustRestart,
      child: Form(
        key: _form,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          mainAxisSize: MainAxisSize.min,
          children: [
            Text(
              _title(l),
              style: Theme.of(context).textTheme.titleLarge,
            ),

            const SizedBox(height: AppSpace.sm),

            if (!_mustRestart) ...[
              Text(
                _isExport
                    ? l.recExportDescription
                    : l.recRestoreDescription,
              ),

              const SizedBox(height: AppSpace.md),

              if (_isActivate)
                _profileSelection()
              else
                _credentialFields(),

              const SizedBox(height: AppSpace.md),

              CheckboxListTile(
                key: const ValueKey('recovery-consent'),
                contentPadding: EdgeInsets.zero,
                value: _confirmed,
                title: Text(
                  _isExport
                      ? l.recExportConsent
                      : l.recRestoreConsent,
                ),
                onChanged: _busy
                    ? null
                    : (value) {
                        setState(() {
                          _confirmed = value ?? false;
                        });
                      },
              ),
            ],

            if (_busy) ...[
              const SizedBox(height: AppSpace.md),
              const LinearProgressIndicator(),
              const SizedBox(height: AppSpace.sm),
              Semantics(
                liveRegion: true,
                child: Text(l.recVerifying),
              ),
            ],

            if (notice != null) ...[
              const SizedBox(height: AppSpace.md),
              AppNotice(
                title: l.recNotice,
                message: _noticeText(l, notice),
                icon: Icons.info_outline,
              ),
            ],

            if (error != null) ...[
              const SizedBox(height: AppSpace.md),
              AppNotice(
                title: l.recUnavailable,
                message: _errorText(error),
                icon: Icons.error_outline,
              ),
            ],

            if (_cleanupFailed) ...[
              const SizedBox(height: AppSpace.sm),
              AppNotice(
                title: l.recNotice,
                message: l.recCleanupFailed,
                icon: Icons.warning_amber_rounded,
              ),
            ],

            const SizedBox(height: AppSpace.md),

            if (_mustRestart && !_busy) ...[
              Text(l.recRestartRequired),
              const SizedBox(height: AppSpace.sm),
              AppButton(
                label: l.recCloseApplication,
                onPressed: _exit,
              ),
            ] else if (!_mustRestart)
              Wrap(
                alignment: WrapAlignment.end,
                spacing: AppSpace.sm,
                runSpacing: AppSpace.sm,
                children: [
                  AppButton(
                    label: l.close,
                    variant: AppButtonVariant.secondary,
                    onPressed: _busy
                        ? null
                        : () => Navigator.of(context).pop(),
                  ),
                  AppButton(
                    key: const ValueKey('recovery-submit'),
                    label: _action(l),
                    onPressed: _busy ||
                            !_confirmed ||
                            (_isActivate && _selected == null)
                        ? null
                        : _execute,
                  ),
                ],
              ),
          ],
        ),
      ),
    );
  }
}
