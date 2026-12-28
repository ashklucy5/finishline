import 'package:flutter/material.dart';

import '../../../core/configuration/time_zone_preferences.dart';
import '../../../design_system/components/controls.dart';
import '../../../design_system/components/date_input.dart';
import '../../../design_system/tokens/geometry.dart';

class PlanningField {
  const PlanningField({
    required this.key,
    required this.label,
    this.initial = '',
    this.hint,
    this.options,
    this.required = true,
  });

  final String key;
  final String label;
  final String initial;
  final String? hint;
  final Map<String, String>? options;
  final bool required;

  bool get isTimeZone => key == 'timezone' || key == 'time_zone';
}

Future<Map<String, String>?> showPlanningDialog(
  BuildContext context, {
  required String title,
  required String message,
  required List<PlanningField> fields,
  required String confirmLabel,
}) {
  final defaultZone = TimeZoneScope.defaultOf(context);

  return showDialog<Map<String, String>>(
    context: context,
    builder: (context) => _PlanningDialog(
      title: title,
      message: message,
      fields: fields,
      confirmLabel: confirmLabel,
      defaultZone: defaultZone,
    ),
  );
}

class _PlanningDialog extends StatefulWidget {
  const _PlanningDialog({
    required this.title,
    required this.message,
    required this.fields,
    required this.confirmLabel,
    required this.defaultZone,
  });

  final String title;
  final String message;
  final List<PlanningField> fields;
  final String confirmLabel;
  final String defaultZone;

  @override
  State<_PlanningDialog> createState() => _PlanningDialogState();
}

class _PlanningDialogState extends State<_PlanningDialog> {
  late final Map<String, TextEditingController> _controllers;
  late final Map<String, String> _selections;

  final Map<String, String> _errors = {};

  @override
  void initState() {
    super.initState();

    _controllers = {
      for (final field in widget.fields)
        if (field.options == null && !field.isTimeZone)
          field.key: TextEditingController(text: field.initial),
    };

    _selections = {
      for (final field in widget.fields)
        if (field.options != null || field.isTimeZone)
          field.key: field.isTimeZone && field.initial.trim().isEmpty
              ? widget.defaultZone
              : field.initial,
    };
  }

  @override
  void dispose() {
    for (final controller in _controllers.values) {
      controller.dispose();
    }

    super.dispose();
  }

  void _submit() {
    final result = <String, String>{
      for (final entry in _controllers.entries)
        entry.key: entry.value.text.trim(),
      ..._selections,
    };

    final errors = <String, String>{};

    for (final field in widget.fields) {
      final value = result[field.key] ?? '';

      if (field.required && value.isEmpty) {
        errors[field.key] = 'Required';
        continue;
      }

      if (field.isTimeZone &&
          value.isNotEmpty &&
          supportedTimeZone(value) == null) {
        errors[field.key] = 'Select a supported time zone.';
      }
    }

    if (errors.isNotEmpty) {
      setState(() {
        _errors
          ..clear()
          ..addAll(errors);
      });

      return;
    }

    Navigator.of(context).pop(result);
  }

  Widget _zoneField(PlanningField field) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        AppTimeZoneInput(
          value: _selections[field.key] ?? widget.defaultZone,
          label: 'Time zone',
          required: field.required,
          onChanged: (zone) {
            setState(() {
              _selections[field.key] = zone;
              _errors.remove(field.key);
            });
          },
        ),

        if (_errors.containsKey(field.key)) ...[
          const SizedBox(height: AppSpace.xs),

          Text(
            _errors[field.key]!,
            style: Theme.of(context).textTheme.bodySmall?.copyWith(
              color: Theme.of(context).colorScheme.error,
            ),
          ),
        ],
      ],
    );
  }

  Widget _field(PlanningField field) {
    if (field.isTimeZone) {
      return _zoneField(field);
    }

    final options = field.options;

    if (options != null) {
      return DropdownButtonFormField<String>(
        initialValue: options.containsKey(_selections[field.key])
            ? _selections[field.key]
            : null,
        isExpanded: true,
        decoration: InputDecoration(
          labelText: field.label,
          errorText: _errors[field.key],
        ),
        items: [
          for (final option in options.entries)
            DropdownMenuItem(
              value: option.key,
              child: Text(option.value, overflow: TextOverflow.ellipsis),
            ),
        ],
        onChanged: (value) {
          if (value == null) return;

          setState(() {
            _selections[field.key] = value;
            _errors.remove(field.key);
          });
        },
      );
    }

    return AppTextField(
      label: field.label,
      controller: _controllers[field.key],
      hint: field.hint,
      error: _errors[field.key],
      onChanged: (_) {
        if (_errors.containsKey(field.key)) {
          setState(() {
            _errors.remove(field.key);
          });
        }
      },
    );
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      scrollable: true,
      title: Text(widget.title),
      content: SizedBox(
        width: AppSize.dialogWidth,
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(widget.message),

            const SizedBox(height: AppSpace.lg),

            for (final field in widget.fields) ...[
              _field(field),

              const SizedBox(height: AppSpace.md),
            ],
          ],
        ),
      ),
      actions: [
        AppButton(
          label: 'Cancel',
          variant: AppButtonVariant.secondary,
          onPressed: () => Navigator.of(context).pop(),
        ),

        AppButton(label: widget.confirmLabel, onPressed: _submit),
      ],
    );
  }
}
