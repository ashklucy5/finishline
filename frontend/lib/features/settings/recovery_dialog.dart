import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/native/profile_recovery.dart';
import '../../core/native/workspace_api.dart';
import '../../design_system/components/controls.dart';
import '../../design_system/components/feedback.dart';
import '../../design_system/tokens/geometry.dart';
import '../runtime/runtime_controller.dart';

enum RecoveryOperation { export, restore, activate }

class RecoveryDialog extends ConsumerStatefulWidget {
  const RecoveryDialog({super.key, required this.operation});

  final RecoveryOperation operation;

  @override
  ConsumerState<RecoveryDialog> createState() => _RecoveryDialogState();
}

class _RecoveryDialogState extends ConsumerState<RecoveryDialog> {
  final _form = GlobalKey<FormState>();

  final _credential = TextEditingController();

  final _confirmation = TextEditingController();

  Future<ProfileCatalog>? _profiles;

  String? _selected;

  String? _message;

  int _credentialKind = 1;

  bool _confirmed = false;

  bool _showCredential = false;

  bool _busy = false;

  bool _failed = false;

  bool _mustRestart = false;

  bool get _isExport => widget.operation == RecoveryOperation.export;

  bool get _isRestore => widget.operation == RecoveryOperation.restore;

  bool get _isActivate => widget.operation == RecoveryOperation.activate;

  String get _title => switch (widget.operation) {
    RecoveryOperation.export => 'Export encrypted backup',
    RecoveryOperation.restore => 'Restore portable backup',
    RecoveryOperation.activate => 'Switch profile',
  };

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

  String? _validateCredential(String? value) {
    try {
      final encoded = PortableCredential.encode(
        value ?? '',
        kind: _credentialKind,
      );

      encoded.fillRange(0, encoded.length, 0);

      return null;
    } on FormatException catch (error) {
      return error.message;
    }
  }

  Future<void> _execute() async {
    if (_busy || !_confirmed || _mustRestart) {
      return;
    }

    if (_isActivate && _selected == null) {
      return;
    }

    if (!_isActivate && !(_form.currentState?.validate() ?? false)) {
      return;
    }

    final secret = _isActivate
        ? null
        : PortableCredential.encode(_credential.text, kind: _credentialKind);

    FocusScope.of(context).unfocus();

    setState(() {
      _busy = true;
      _failed = false;
      _message = null;
    });

    try {
      _credential.clear();
      _confirmation.clear();

      if (mounted) {
        setState(() => _showCredential = false);
      }

      if (_isExport) {
        await _export(secret!);
      } else {
        await _recover(secret);
      }
    } catch (error) {
      if (mounted) {
        setState(() {
          _failed = true;
          _message = workspaceErrorMessage(error);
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

    final raw = await api.call('settings.backup.export', {
      'password': base64Encode(secret),
      'confirmed': true,
    });

    if (raw is! Map || raw['id'] is! String || raw['path'] is! String) {
      throw const FormatException(
        'The backup service returned an invalid export.',
      );
    }

    final exportId = raw['id'] as String;
    final archivePath = raw['path'] as String;

    var saved = false;
    var cleanupFailed = false;

    try {
      if (mounted) {
        saved = await ProfileRecovery.saveArchive(archivePath);
      }
    } finally {
      try {
        await api.call('settings.backup.discard', {'id': exportId});
      } catch (_) {
        cleanupFailed = true;
      }
    }

    if (!mounted) {
      return;
    }

    setState(() {
      _message = saved
          ? 'The encrypted backup was exported and verified.'
          : 'Export cancelled. The current profile was unchanged.';

      if (cleanupFailed) {
        _message =
            '$_message A private encrypted staging copy '
            'could not be removed.';
      }
    });
  }

  Future<void> _recover(Uint8List? secret) async {
    final archive = _isRestore ? await ProfileRecovery.selectArchive() : null;

    if (_isRestore && archive == null) {
      if (mounted) {
        setState(() {
          _message = 'Recovery cancelled.';
        });
      }

      return;
    }

    if (!mounted) {
      return;
    }

    final controller = ref.read(runtimeControllerProvider.notifier);

    final disconnected = await controller.disconnect();

    if (!mounted) {
      return;
    }

    if (!disconnected) {
      throw const FormatException(
        'The local runtime could not be stopped safely. '
        'Close FINISHLINE and try again.',
      );
    }

    // From this point forward, require a full restart regardless
    // of the outcome. Never reuse the previous workspace state.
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
      _message = _isRestore
          ? 'Backup restored and verified. '
                'The previous profile has been preserved.'
          : 'The selected profile was verified and activated.';
    });
  }

  void _exit() {
    if (Platform.isAndroid) {
      unawaited(SystemNavigator.pop());
    } else if (Platform.isWindows) {
      // The runtime has already been safely disconnected.
      exit(0);
    }
  }

  void _generatePassword() {
    try {
      final password = PortableCredential.generatePassword();

      setState(() {
        _credential.text = password;
        _confirmation.text = password;
        _showCredential = true;
        _confirmed = false;
      });
    } catch (_) {
      if (mounted) {
        setState(() {
          _message =
              'Password generation unavailable. '
              'Enter your own backup password.';
        });
      }
    }
  }

  Future<void> _copyPassword() async {
    if (_credential.text.isEmpty) {
      return;
    }

    try {
      await Clipboard.setData(ClipboardData(text: _credential.text));

      if (!mounted) {
        return;
      }

      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(
          content: Text(
            'Password copied. '
            'Save it securely and clear your clipboard.',
          ),
        ),
      );
    } catch (_) {
      if (mounted) {
        setState(() {
          _message =
              'Clipboard unavailable. '
              'Save the password manually.';
        });
      }
    }
  }

  Widget _credentialFields() {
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
              });
            },
            child: const Column(
              children: [
                RadioListTile<int>(value: 1, title: Text('Backup password')),
                RadioListTile<int>(value: 2, title: Text('Recovery key')),
              ],
            ),
          ),

          const SizedBox(height: AppSpace.sm),
        ],

        TextFormField(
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
                ? 'Backup password'
                : 'Recovery key',
            suffixIcon: IconButton(
              tooltip: _showCredential ? 'Hide credential' : 'Show credential',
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
            children: [
              TextButton.icon(
                onPressed: _busy ? null : _generatePassword,
                icon: const Icon(Icons.key_outlined),
                label: const Text('Generate password'),
              ),

              TextButton.icon(
                onPressed: _busy ? null : _copyPassword,
                icon: const Icon(Icons.copy_outlined),
                label: const Text('Copy password'),
              ),
            ],
          ),

          const SizedBox(height: AppSpace.xs),

          TextFormField(
            controller: _confirmation,
            enabled: !_busy,
            obscureText: true,
            enableSuggestions: false,
            autocorrect: false,
            autofillHints: const [],
            keyboardType: TextInputType.visiblePassword,
            validator: (value) {
              if (value != _credential.text) {
                return 'The passwords do not match.';
              }

              return null;
            },
            decoration: const InputDecoration(
              labelText: 'Confirm backup password',
            ),
          ),

          const SizedBox(height: AppSpace.sm),

          Text(
            'Use an independent backup password. '
            'Keep it separately from the archive. '
            'FINISHLINE cannot recover a forgotten backup password.',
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
        if (snapshot.hasError) {
          return Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              const Text('The profile catalogue could not be opened.'),

              AppButton(
                label: 'Retry',
                variant: AppButtonVariant.secondary,
                onPressed: _busy
                    ? null
                    : () {
                        setState(() {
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
          return const Text('No existing profiles were found.');
        }

        return RadioGroup<String>(
          groupValue: _selected,
          onChanged: (value) {
            if (_busy) {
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
                        ? 'Original profile'
                        : 'Recovered profile',
                  ),
                  subtitle: Text(
                    profile == data.active ? 'Currently active' : profile,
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
    return PopScope<void>(
      canPop: !_busy && !_mustRestart,
      child: Form(
        key: _form,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          mainAxisSize: MainAxisSize.min,
          children: [
            Text(_title, style: Theme.of(context).textTheme.titleLarge),

            const SizedBox(height: AppSpace.sm),

            if (!_mustRestart) ...[
              Text(
                _isExport
                    ? 'Create a portable encrypted archive of '
                          'the current database and attachments.'
                    : 'The current profile will be retained. '
                          'FINISHLINE must restart after this operation.',
              ),

              const SizedBox(height: AppSpace.md),

              if (_isActivate) _profileSelection() else _credentialFields(),

              const SizedBox(height: AppSpace.md),

              CheckboxListTile(
                contentPadding: EdgeInsets.zero,
                value: _confirmed,
                title: Text(
                  _isExport
                      ? 'I understand the backup password is required for recovery.'
                      : 'I understand that FINISHLINE will open the selected profile after restarting.',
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

              const Text(
                'Verifying local data. '
                'Do not close the application.',
              ),
            ],

            if (_message != null) ...[
              const SizedBox(height: AppSpace.md),

              AppNotice(
                title: _failed
                    ? 'Operation unavailable'
                    : 'Recovery and backup',
                message: _message!,
                icon: _failed ? Icons.error_outline : Icons.info_outline,
              ),
            ],

            const SizedBox(height: AppSpace.md),

            if (_mustRestart && !_busy) ...[
              const Text(
                'Close FINISHLINE completely and launch it again. '
                'Do not use hot restart to change profiles.',
              ),

              const SizedBox(height: AppSpace.sm),

              AppButton(label: 'Close FINISHLINE', onPressed: _exit),
            ] else if (!_mustRestart)
              Wrap(
                alignment: WrapAlignment.end,
                spacing: AppSpace.sm,
                runSpacing: AppSpace.sm,
                children: [
                  AppButton(
                    label: 'Close',
                    variant: AppButtonVariant.secondary,
                    onPressed: _busy ? null : () => Navigator.of(context).pop(),
                  ),

                  AppButton(
                    label: switch (widget.operation) {
                      RecoveryOperation.export => 'Create backup',
                      RecoveryOperation.restore => 'Choose backup and restore',
                      RecoveryOperation.activate => 'Switch profile',
                    },
                    onPressed:
                        _busy ||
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
