import 'package:flutter/material.dart';

import '../../design_system/components/controls.dart';
import '../../design_system/localization/localization_extension.dart';
import '../../design_system/tokens/geometry.dart';
import '../workspace/domain/workspace_record.dart';
import 'management_repository.dart';
import 'settings_components.dart';

class ObjectiveCreateDialog extends StatefulWidget {
  const ObjectiveCreateDialog({
    super.key,
    required this.timezone,
  });

  final String timezone;

  @override
  State<ObjectiveCreateDialog> createState() =>
      _ObjectiveCreateDialogState();
}

class _ObjectiveCreateDialogState
    extends State<ObjectiveCreateDialog> {
  final _title = TextEditingController();
  final _context = TextEditingController();

  bool _shareContext = false;
  bool _invalidTitle = false;

  @override
  void dispose() {
    _title.dispose();
    _context.dispose();

    super.dispose();
  }

  void _submit() {
    final title = _title.text.trim();

    if (title.isEmpty) {
      setState(() {
        _invalidTitle = true;
      });

      return;
    }

    Navigator.of(context).pop<JsonObject>({
      'title': title,
      'context': _context.text.trim(),
      'share_context': _shareContext,
      'timezone': widget.timezone,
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
          l.objCreate,
          style: Theme.of(context).textTheme.titleLarge,
        ),

        const SizedBox(height: AppSpace.md),

        TextField(
          key: const ValueKey('objective-outcome'),
          controller: _title,
          decoration: InputDecoration(
            labelText: l.objOutcome,
          ),
          onChanged: (value) {
            if (_invalidTitle && value.trim().isNotEmpty) {
              setState(() {
                _invalidTitle = false;
              });
            }
          },
        ),

        const SizedBox(height: AppSpace.md),

        TextField(
          key: const ValueKey('objective-context'),
          controller: _context,
          minLines: 3,
          maxLines: 6,
          decoration: InputDecoration(
            labelText: l.objContext,
          ),
        ),

        const SizedBox(height: AppSpace.sm),

        SwitchListTile(
          key: const ValueKey('objective-share-context'),
          contentPadding: EdgeInsets.zero,
          title: Text(l.objShareContext),
          subtitle: Text(l.objShareContextDescription),
          value: _shareContext,
          onChanged: (value) {
            setState(() {
              _shareContext = value;
            });
          },
        ),

        const SizedBox(height: AppSpace.sm),

        Text(l.objTimeZone(widget.timezone)),

        if (_invalidTitle)
          SettingsError(
            message: l.objOutcomeRequired,
          ),

        const SizedBox(height: AppSpace.md),

        AppButton(
          key: const ValueKey('objective-save-draft'),
          label: l.objSaveDraft,
          onPressed: _submit,
        ),
      ],
    );
  }
}

enum _GrantError {
  allocation,
  openRouter,
}

class ObjectiveGrantDialog extends StatefulWidget {
  const ObjectiveGrantDialog({
    super.key,
    required this.providers,
  });

  final List<String> providers;

  @override
  State<ObjectiveGrantDialog> createState() =>
      _ObjectiveGrantDialogState();
}

class _ObjectiveGrantDialogState
    extends State<ObjectiveGrantDialog> {
  final _model = TextEditingController();
  final _remaining = TextEditingController();
  final _validMinutes = TextEditingController();

  String? _provider;

  bool _confirmed = false;
  _GrantError? _error;

  @override
  void initState() {
    super.initState();

    if (widget.providers.isNotEmpty) {
      _provider = widget.providers.first;
    }
  }

  @override
  void dispose() {
    _model.dispose();
    _remaining.dispose();
    _validMinutes.dispose();

    super.dispose();
  }

  void _invalidateConsent(String _) {
    if (!_confirmed && _error == null) {
      return;
    }

    setState(() {
      _confirmed = false;
      _error = null;
    });
  }

  void _submit() {
    final provider = _provider;
    final model = _model.text.trim();
    final remaining = int.tryParse(_remaining.text.trim());
    final minutes = int.tryParse(_validMinutes.text.trim());

    if (!_confirmed ||
        provider == null ||
        !widget.providers.contains(provider) ||
        model.isEmpty ||
        remaining == null ||
        remaining < 1 ||
        minutes == null ||
        minutes < 1 ||
        minutes > 15) {
      setState(() {
        _error = _GrantError.allocation;
      });

      return;
    }

    if (provider == 'openrouter' &&
        !model.endsWith(':free')) {
      setState(() {
        _error = _GrantError.openRouter;
      });

      return;
    }

    final checked = DateTime.now().toUtc();

    Navigator.of(context).pop<JsonObject>({
      'provider': provider,
      'model': model,
      'verified_free': true,
      'checked_at': checked.toIso8601String(),
      'valid_until': checked
          .add(Duration(minutes: minutes))
          .toIso8601String(),
      'remaining_requests': remaining,
    });
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final error = _error;

    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          l.objConfirmApi,
          style: Theme.of(context).textTheme.titleLarge,
        ),

        const SizedBox(height: AppSpace.md),

        Text(l.objApiDescription),

        const SizedBox(height: AppSpace.md),

        if (widget.providers.isEmpty)
          SettingsError(message: l.objProviderRequired)
        else ...[
          DropdownButtonFormField<String>(
            key: const ValueKey('objective-provider'),
            initialValue: _provider,
            isExpanded: true,
            decoration: InputDecoration(
              labelText: l.objProvider,
            ),
            items: [
              for (final provider in widget.providers)
                DropdownMenuItem<String>(
                  value: provider,
                  child: Text(providerName(provider)),
                ),
            ],
            onChanged: (value) {
              if (value == null) {
                return;
              }

              setState(() {
                _provider = value;
                _confirmed = false;
                _error = null;
              });
            },
          ),

          const SizedBox(height: AppSpace.md),

          TextField(
            key: const ValueKey('objective-model'),
            controller: _model,
            decoration: InputDecoration(
              labelText: l.objModel,
            ),
            onChanged: _invalidateConsent,
          ),

          const SizedBox(height: AppSpace.md),

          TextField(
            key: const ValueKey('objective-remaining'),
            controller: _remaining,
            keyboardType: TextInputType.number,
            decoration: InputDecoration(
              labelText: l.objRequests,
            ),
            onChanged: _invalidateConsent,
          ),

          const SizedBox(height: AppSpace.md),

          TextField(
            key: const ValueKey('objective-validity'),
            controller: _validMinutes,
            keyboardType: TextInputType.number,
            decoration: InputDecoration(
              labelText: l.objValidity,
              suffixText: l.settingsMinuteUnit,
              helperText: l.objMaximumValidity,
              helperMaxLines: 3,
            ),
            onChanged: _invalidateConsent,
          ),

          const SizedBox(height: AppSpace.md),

          CheckboxListTile(
            key: const ValueKey('objective-api-consent'),
            contentPadding: EdgeInsets.zero,
            value: _confirmed,
            title: Text(l.objConsent),
            onChanged: (value) {
              setState(() {
                _confirmed = value == true;
                _error = null;
              });
            },
          ),

          if (error != null)
            SettingsError(
              message: switch (error) {
                _GrantError.allocation => l.objInvalidAllocation,
                _GrantError.openRouter => l.objInvalidOpenRouter,
              },
            ),

          const SizedBox(height: AppSpace.md),

          AppButton(
            key: const ValueKey('objective-evaluate'),
            label: l.objEvaluate,
            onPressed: _confirmed ? _submit : null,
          ),
        ],
      ],
    );
  }
}

class ObjectiveRejectDialog extends StatefulWidget {
  const ObjectiveRejectDialog({super.key});

  @override
  State<ObjectiveRejectDialog> createState() =>
      _ObjectiveRejectDialogState();
}

class _ObjectiveRejectDialogState
    extends State<ObjectiveRejectDialog> {
  final _reason = TextEditingController();

  @override
  void dispose() {
    _reason.dispose();

    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;

    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          l.objRejectTitle,
          style: Theme.of(context).textTheme.titleLarge,
        ),

        const SizedBox(height: AppSpace.md),

        Text(l.objRejectDescription),

        const SizedBox(height: AppSpace.md),

        TextField(
          key: const ValueKey('objective-rejection-reason'),
          controller: _reason,
          decoration: InputDecoration(
            labelText: l.objReason,
          ),
          onChanged: (_) => setState(() {}),
        ),

        const SizedBox(height: AppSpace.md),

        AppButton(
          key: const ValueKey('objective-confirm-rejection'),
          label: l.objConfirmRejection,
          onPressed: _reason.text.trim().isEmpty
              ? null
              : () {
                  Navigator.of(context).pop(
                    _reason.text.trim(),
                  );
                },
        ),
      ],
    );
  }
}
