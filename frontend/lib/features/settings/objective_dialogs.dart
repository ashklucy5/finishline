import 'package:flutter/material.dart';

import '../../design_system/components/controls.dart';
import '../../design_system/tokens/geometry.dart';
import '../workspace/domain/workspace_record.dart';
import 'management_repository.dart';
import 'settings_components.dart';

class ObjectiveCreateDialog extends StatefulWidget {
  const ObjectiveCreateDialog({super.key, required this.timezone});

  final String timezone;

  @override
  State<ObjectiveCreateDialog> createState() => _ObjectiveCreateDialogState();
}

class _ObjectiveCreateDialogState extends State<ObjectiveCreateDialog> {
  final _title = TextEditingController();
  final _context = TextEditingController();

  bool _shareContext = false;
  String? _error;

  @override
  void dispose() {
    _title.dispose();
    _context.dispose();

    super.dispose();
  }

  void _submit() {
    final title = _title.text.trim();

    if (title.isEmpty) {
      setState(() => _error = 'Enter the intended outcome.');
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
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          'Create objective draft',
          style: Theme.of(context).textTheme.titleLarge,
        ),
        const SizedBox(height: AppSpace.md),
        TextField(
          controller: _title,
          decoration: const InputDecoration(labelText: 'Intended outcome'),
        ),
        const SizedBox(height: AppSpace.md),
        TextField(
          controller: _context,
          minLines: 3,
          maxLines: 6,
          decoration: const InputDecoration(labelText: 'Additional context'),
        ),
        const SizedBox(height: AppSpace.sm),
        SwitchListTile(
          contentPadding: EdgeInsets.zero,
          title: const Text('Allow sharing additional context'),
          subtitle: const Text(
            'Off keeps the additional context local. '
            'The objective title is included if you later request AI.',
          ),
          value: _shareContext,
          onChanged: (value) {
            setState(() => _shareContext = value);
          },
        ),
        const SizedBox(height: AppSpace.sm),
        Text('Time zone: ${widget.timezone}'),
        if (_error != null) SettingsError(message: _error!),
        const SizedBox(height: AppSpace.md),
        AppButton(label: 'Save local draft', onPressed: _submit),
      ],
    );
  }
}

class ObjectiveGrantDialog extends StatefulWidget {
  const ObjectiveGrantDialog({super.key, required this.providers});

  final List<String> providers;

  @override
  State<ObjectiveGrantDialog> createState() => _ObjectiveGrantDialogState();
}

class _ObjectiveGrantDialogState extends State<ObjectiveGrantDialog> {
  final _model = TextEditingController();
  final _remaining = TextEditingController();
  final _validMinutes = TextEditingController();

  late String _provider;

  bool _confirmed = false;
  String? _error;

  @override
  void initState() {
    super.initState();

    _provider = widget.providers.first;
  }

  @override
  void dispose() {
    _model.dispose();
    _remaining.dispose();
    _validMinutes.dispose();

    super.dispose();
  }

  void _submit() {
    final model = _model.text.trim();
    final remaining = int.tryParse(_remaining.text.trim());
    final minutes = int.tryParse(_validMinutes.text.trim());

    if (!_confirmed ||
        model.isEmpty ||
        remaining == null ||
        remaining < 1 ||
        minutes == null ||
        minutes < 1 ||
        minutes > 15) {
      setState(() {
        _error = 'Enter a current, verified free allocation.';
      });
      return;
    }

    if (_provider == 'openrouter' && !model.endsWith(':free')) {
      setState(() {
        _error = 'Select a verified OpenRouter :free model.';
      });
      return;
    }

    final checked = DateTime.now().toUtc();

    Navigator.of(context).pop<JsonObject>({
      'provider': _provider,
      'model': model,
      'verified_free': true,
      'checked_at': checked.toIso8601String(),
      'valid_until': checked.add(Duration(minutes: minutes)).toIso8601String(),
      'remaining_requests': remaining,
    });
  }

  @override
  Widget build(BuildContext context) {
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          'Confirm API request',
          style: Theme.of(context).textTheme.titleLarge,
        ),
        const SizedBox(height: AppSpace.md),
        const Text(
          'Check your actual provider account before continuing. '
          'An API key alone does not establish free inference eligibility.',
        ),
        const SizedBox(height: AppSpace.md),
        DropdownButtonFormField<String>(
          initialValue: _provider,
          isExpanded: true,
          decoration: const InputDecoration(labelText: 'Provider'),
          items: [
            for (final provider in widget.providers)
              DropdownMenuItem(
                value: provider,
                child: Text(providerName(provider)),
              ),
          ],
          onChanged: (value) {
            if (value == null) return;

            setState(() {
              _provider = value;
              _confirmed = false;
            });
          },
        ),
        const SizedBox(height: AppSpace.md),
        TextField(
          controller: _model,
          decoration: const InputDecoration(
            labelText: 'Verified free model identifier',
          ),
          onChanged: (_) {
            setState(() => _confirmed = false);
          },
        ),
        const SizedBox(height: AppSpace.md),
        TextField(
          controller: _remaining,
          keyboardType: TextInputType.number,
          decoration: const InputDecoration(
            labelText: 'Confirmed remaining free requests',
          ),
          onChanged: (_) {
            setState(() => _confirmed = false);
          },
        ),
        const SizedBox(height: AppSpace.md),
        TextField(
          controller: _validMinutes,
          keyboardType: TextInputType.number,
          decoration: const InputDecoration(
            labelText: 'Confirmed remaining validity',
            suffixText: 'min',
            helperText: 'Maximum 15 minutes',
          ),
          onChanged: (_) {
            setState(() => _confirmed = false);
          },
        ),
        const SizedBox(height: AppSpace.md),
        CheckboxListTile(
          contentPadding: EdgeInsets.zero,
          value: _confirmed,
          title: const Text(
            'I checked the current free allowance and model '
            'eligibility just now, confirmed there is no paid '
            'overage, and consent to sending the reviewed '
            'objective data.',
          ),
          onChanged: (value) {
            setState(() => _confirmed = value == true);
          },
        ),
        if (_error != null) SettingsError(message: _error!),
        const SizedBox(height: AppSpace.md),
        AppButton(
          label: 'Confirm and evaluate',
          onPressed: _confirmed ? _submit : null,
        ),
      ],
    );
  }
}

class ObjectiveRejectDialog extends StatefulWidget {
  const ObjectiveRejectDialog({super.key});

  @override
  State<ObjectiveRejectDialog> createState() => _ObjectiveRejectDialogState();
}

class _ObjectiveRejectDialogState extends State<ObjectiveRejectDialog> {
  final _reason = TextEditingController();

  @override
  void dispose() {
    _reason.dispose();

    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          'Reject objective draft',
          style: Theme.of(context).textTheme.titleLarge,
        ),
        const SizedBox(height: AppSpace.md),
        const Text(
          'The draft will be rejected. '
          'No new canonical project or tasks will be created.',
        ),
        const SizedBox(height: AppSpace.md),
        TextField(
          controller: _reason,
          decoration: const InputDecoration(labelText: 'Reason'),
          onChanged: (_) => setState(() {}),
        ),
        const SizedBox(height: AppSpace.md),
        AppButton(
          label: 'Confirm rejection',
          onPressed: _reason.text.trim().isEmpty
              ? null
              : () {
                  Navigator.of(context).pop(_reason.text.trim());
                },
        ),
      ],
    );
  }
}
