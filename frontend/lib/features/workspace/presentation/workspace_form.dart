import 'package:flutter/material.dart';

import '../../../core/native/workspace_api.dart';
import '../../../design_system/components/controls.dart';
import '../../../design_system/components/feedback.dart';
import '../../../design_system/components/overlays.dart';
import '../../../design_system/tokens/geometry.dart';
import '../application/workspace_repository.dart';
import '../domain/workspace_record.dart';
import 'workspace_fields.dart';

Future<T?> workspaceOverlay<T>(BuildContext context, Widget child) {
  final compact = MediaQuery.sizeOf(context).width < AppBreakpoint.medium;

  return compact
      ? AppOverlays.sheet<T>(context: context, child: child)
      : AppOverlays.dialog<T>(context: context, child: child);
}

class WorkspaceForm extends StatefulWidget {
  const WorkspaceForm({
    super.key,
    required this.title,
    required this.repository,
    required this.fields,
    required this.onSave,
    this.initial = const {},
    this.projectId,
    this.submitLabel = 'Save',
  });

  final String title;
  final WorkspaceRepository repository;
  final List<WorkspaceField> fields;
  final JsonObject initial;
  final String? projectId;
  final String submitLabel;

  final Future<void> Function(JsonObject) onSave;

  @override
  State<WorkspaceForm> createState() => _WorkspaceFormState();
}

class _WorkspaceFormState extends State<WorkspaceForm> {
  final _form = GlobalKey<FormState>();

  late final JsonObject _values;

  final Map<String, String> _relationNames = {};

  bool _busy = false;
  String? _error;

  @override
  void initState() {
    super.initState();

    _values = {
      for (final field in widget.fields)
        field.key: widget.initial.containsKey(field.key)
            ? widget.initial[field.key]
            : valueAt(widget.initial, field.key) ?? field.initial,
    };

    for (final field in widget.fields) {
      if (field.type != WorkspaceFieldType.choice) {
        continue;
      }

      final value = _values[field.key];

      if (value != null && !field.choices.contains(value.toString())) {
        _values[field.key] = null;
      }
    }
  }

  String _display(Object? value) {
    if (value == null) {
      return '';
    }

    if (value is List) {
      return value.join(', ');
    }

    return '$value';
  }

  Object? _parse(WorkspaceField field, Object? value) {
    if (field.type == WorkspaceFieldType.boolean) {
      return value == true;
    }

    final raw = _display(value);
    final text = raw.trim();

    if (text.isEmpty) {
      if (field.required) {
        throw FormatException('${field.label} is required.');
      }

      return switch (field.type) {
        WorkspaceFieldType.text || WorkspaceFieldType.multiline => '',
        _ => null,
      };
    }

    return switch (field.type) {
      WorkspaceFieldType.integer =>
        int.tryParse(text) ??
            (throw const FormatException('Enter a whole number.')),

      WorkspaceFieldType.decimal => _parseDecimal(text),

      WorkspaceFieldType.instant => _parseInstant(text),

      WorkspaceFieldType.date => _parseDate(text),

      WorkspaceFieldType.weekdays => _parseWeekdays(text),

      WorkspaceFieldType.multiline when field.key == 'raw_text' => raw,

      _ => text,
    };
  }

  double _parseDecimal(String value) {
    final parsed = double.tryParse(value);

    if (parsed == null || !parsed.isFinite) {
      throw const FormatException('Enter a finite number.');
    }

    return parsed;
  }

  String _parseInstant(String value) {
    final pattern = RegExp(
      r'^\d{4}-\d{2}-\d{2}T'
      r'(?:[01]\d|2[0-3]):[0-5]\d:[0-5]\d'
      r'(?:\.\d{1,9})?'
      r'(?:Z|[+-](?:[01]\d|2[0-3]):[0-5]\d)$',
    );

    if (!pattern.hasMatch(value)) {
      throw const FormatException(
        'Use an RFC3339 timestamp with an explicit offset.',
      );
    }

    _parseDate(value.substring(0, 10));

    final parsed = DateTime.tryParse(value);

    if (parsed == null) {
      throw const FormatException('Invalid timestamp.');
    }

    return value;
  }

  String _parseDate(String value) {
    final parsed = DateTime.tryParse(value);

    if (!RegExp(r'^\d{4}-\d{2}-\d{2}$').hasMatch(value) ||
        parsed == null ||
        parsed.year < 1 ||
        parsed.toIso8601String().substring(0, 10) != value) {
      throw const FormatException('Use a valid YYYY-MM-DD date.');
    }

    return value;
  }

  List<int> _parseWeekdays(String value) {
    final result = value.split(',').map((part) {
      final day = int.tryParse(part.trim());

      if (day == null || day < 0 || day > 6) {
        throw const FormatException('Weekdays must be numbers from 0 to 6.');
      }

      return day;
    }).toList();

    if (result.toSet().length != result.length) {
      throw const FormatException('Each weekday may be selected only once.');
    }

    return result;
  }

  Future<void> _chooseRelation(WorkspaceField field) async {
    final kind = field.relation!;

    String? scope;

    if (kind == WorkspaceKind.milestone) {
      scope = _values.containsKey('project_id')
          ? _values['project_id'] as String?
          : widget.projectId;

      if (scope == null) {
        setState(() {
          _error = 'Select a project before selecting a milestone.';
        });

        return;
      }
    }

    final selected = await workspaceOverlay<WorkspaceRecord>(
      context,
      WorkspaceRecordPicker(
        repository: widget.repository,
        location: WorkspaceLocation(kind, parentId: scope),
      ),
    );

    if (!mounted || selected == null) {
      return;
    }

    setState(() {
      _values[field.key] = selected.id;
      _relationNames[field.key] = selected.title;
      _error = null;
    });
  }

  Future<void> _submit() async {
    if (_busy || !_form.currentState!.validate()) {
      return;
    }

    final input = <String, Object?>{};

    try {
      for (final field in widget.fields) {
        input[field.key] = _parse(field, _values[field.key]);
      }
    } on FormatException catch (error) {
      setState(() {
        _error = error.message;
      });

      return;
    }

    setState(() {
      _busy = true;
      _error = null;
    });

    try {
      await widget.onSave(input);

      if (mounted) {
        Navigator.of(context).pop(true);
      }
    } catch (error) {
      if (!mounted) return;

      setState(() {
        _busy = false;
        _error = workspaceErrorMessage(error);
      });
    }
  }

  Widget _relationField(WorkspaceField field, Object? value) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(field.label, style: Theme.of(context).textTheme.labelLarge),
        const SizedBox(height: AppSpace.xs),
        Wrap(
          spacing: AppSpace.xs,
          runSpacing: AppSpace.xs,
          children: [
            AppButton(
              label:
                  _relationNames[field.key] ??
                  (value == null ? 'Select' : 'Change selection'),
              variant: AppButtonVariant.secondary,
              onPressed: _busy ? null : () => _chooseRelation(field),
            ),
            if (value != null && !field.required)
              AppIconButton(
                icon: Icons.close,
                label: 'Clear ${field.label}',
                onPressed: _busy
                    ? null
                    : () {
                        setState(() {
                          _values[field.key] = null;

                          _relationNames.remove(field.key);
                        });
                      },
              ),
          ],
        ),
        if (value != null)
          _RelationName(
            repository: widget.repository,
            kind: field.relation!,
            id: value as String,
          ),
      ],
    );
  }

  Widget _choiceField(WorkspaceField field, Object? value) {
    return DropdownButtonFormField<String>(
      key: ValueKey('${field.key}:${value ?? ''}'),
      initialValue: value?.toString(),
      isExpanded: true,
      decoration: InputDecoration(labelText: field.label),
      items: [
        for (final choice in field.choices)
          DropdownMenuItem(
            value: choice,
            child: Text(humanize(choice), overflow: TextOverflow.ellipsis),
          ),
      ],
      onChanged: _busy
          ? null
          : (selected) {
              setState(() {
                _values[field.key] = selected;
              });
            },
      validator: (value) {
        if (field.required && value == null) {
          return 'Select a value.';
        }

        return null;
      },
    );
  }

  Widget _textField(WorkspaceField field, Object? value) {
    final numeric =
        field.type == WorkspaceFieldType.integer ||
        field.type == WorkspaceFieldType.decimal;

    final multiline = field.type == WorkspaceFieldType.multiline;

    return TextFormField(
      key: ValueKey(field.key),
      initialValue: _display(value),
      enabled: !_busy,
      minLines: multiline ? 3 : 1,
      maxLines: multiline ? 6 : 1,
      keyboardType: numeric
          ? TextInputType.numberWithOptions(
              decimal: field.type == WorkspaceFieldType.decimal,
              signed: true,
            )
          : multiline
          ? TextInputType.multiline
          : TextInputType.text,
      decoration: InputDecoration(
        labelText: field.label,
        hintText:
            field.hint ??
            switch (field.type) {
              WorkspaceFieldType.instant => 'YYYY-MM-DDTHH:mm:ss+09:00',

              WorkspaceFieldType.date => 'YYYY-MM-DD',

              _ => null,
            },
      ),
      onChanged: (value) {
        _values[field.key] = value;
      },
      validator: (value) {
        try {
          _parse(field, value);

          return null;
        } on FormatException catch (error) {
          return error.message;
        }
      },
    );
  }

  Widget _field(WorkspaceField field) {
    final value = _values[field.key];

    return switch (field.type) {
      WorkspaceFieldType.relation => _relationField(field, value),

      WorkspaceFieldType.choice => _choiceField(field, value),

      WorkspaceFieldType.boolean => SwitchListTile(
        contentPadding: EdgeInsets.zero,
        title: Text(field.label),
        value: value == true,
        onChanged: _busy
            ? null
            : (selected) {
                setState(() {
                  _values[field.key] = selected;
                });
              },
      ),

      _ => _textField(field, value),
    };
  }

  Widget _optionalChoiceReset(WorkspaceField field) {
    return Align(
      alignment: Alignment.centerRight,
      child: TextButton(
        onPressed: _busy
            ? null
            : () {
                setState(() {
                  _values[field.key] = null;
                });
              },
        child: const Text('Clear selection'),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return PopScope(
      canPop: !_busy,
      child: Form(
        key: _form,
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(widget.title, style: Theme.of(context).textTheme.titleLarge),
            const SizedBox(height: AppSpace.lg),
            for (final field in widget.fields) ...[
              _field(field),
              if (field.type == WorkspaceFieldType.choice &&
                  !field.required &&
                  _values[field.key] != null)
                _optionalChoiceReset(field),
              const SizedBox(height: AppSpace.md),
            ],
            if (_error != null)
              AppNotice(
                title: 'Review the submitted values',
                message: _error!,
                icon: Icons.error_outline,
              ),
            if (_busy)
              const AppLoading(label: 'Saving to the local workspace')
            else
              Wrap(
                alignment: WrapAlignment.end,
                spacing: AppSpace.sm,
                runSpacing: AppSpace.sm,
                children: [
                  AppButton(
                    label: 'Cancel',
                    variant: AppButtonVariant.secondary,
                    onPressed: () {
                      Navigator.of(context).pop(false);
                    },
                  ),
                  AppButton(label: widget.submitLabel, onPressed: _submit),
                ],
              ),
          ],
        ),
      ),
    );
  }
}

class _RelationName extends StatefulWidget {
  const _RelationName({
    required this.repository,
    required this.kind,
    required this.id,
  });

  final WorkspaceRepository repository;
  final WorkspaceKind kind;
  final String id;

  @override
  State<_RelationName> createState() => _RelationNameState();
}

class _RelationNameState extends State<_RelationName> {
  late Future<WorkspaceRecord> _record;

  @override
  void initState() {
    super.initState();

    _load();
  }

  @override
  void didUpdateWidget(covariant _RelationName oldWidget) {
    super.didUpdateWidget(oldWidget);

    if (widget.id != oldWidget.id ||
        widget.kind != oldWidget.kind ||
        !identical(widget.repository, oldWidget.repository)) {
      _load();
    }
  }

  void _load() {
    _record = widget.repository.get(widget.kind, widget.id);
  }

  @override
  Widget build(BuildContext context) {
    return FutureBuilder<WorkspaceRecord>(
      future: _record,
      builder: (context, snapshot) {
        final String label;

        if (snapshot.connectionState != ConnectionState.done) {
          label = 'Loading…';
        } else if (snapshot.hasError) {
          label = 'Selected record unavailable';
        } else {
          label = snapshot.data?.title ?? 'Selected record unavailable';
        }

        return Text(
          label,
          style: Theme.of(context).textTheme.bodySmall,
          maxLines: 2,
          overflow: TextOverflow.ellipsis,
        );
      },
    );
  }
}

class WorkspaceRecordPicker extends StatefulWidget {
  const WorkspaceRecordPicker({
    super.key,
    required this.repository,
    required this.location,
  });

  final WorkspaceRepository repository;
  final WorkspaceLocation location;

  @override
  State<WorkspaceRecordPicker> createState() => _WorkspaceRecordPickerState();
}

class _WorkspaceRecordPickerState extends State<WorkspaceRecordPicker> {
  late Future<WorkspacePage> _records;

  int _page = 0;

  @override
  void initState() {
    super.initState();

    _load();
  }

  void _load() {
    _records = widget.repository.list(widget.location, page: _page);
  }

  void _move(int page) {
    setState(() {
      _page = page;
      _load();
    });
  }

  @override
  Widget build(BuildContext context) {
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          'Select from '
          '${widget.location.kind.label.toLowerCase()}',
          style: Theme.of(context).textTheme.titleLarge,
        ),
        const SizedBox(height: AppSpace.md),
        FutureBuilder<WorkspacePage>(
          future: _records,
          builder: (context, snapshot) {
            if (snapshot.connectionState != ConnectionState.done) {
              return const AppLoading(label: 'Loading records');
            }

            if (snapshot.hasError) {
              return AppNotice(
                title: 'Could not load records',
                message: workspaceErrorMessage(snapshot.error),
                actionLabel: 'Retry',
                onAction: () => _move(_page),
              );
            }

            final page = snapshot.data!;

            return Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                if (page.records.isEmpty)
                  const AppNotice(
                    title: 'No records available',
                    message: 'Create the necessary record first.',
                  ),
                for (final record in page.records)
                  ListTile(
                    title: Text(record.title),
                    subtitle: record.status == null
                        ? null
                        : Text(humanize(record.status!)),
                    onTap: () {
                      Navigator.of(context).pop(record);
                    },
                  ),
                Wrap(
                  alignment: WrapAlignment.center,
                  crossAxisAlignment: WrapCrossAlignment.center,
                  spacing: AppSpace.sm,
                  children: [
                    AppIconButton(
                      icon: Icons.chevron_left,
                      label: 'Previous page',
                      onPressed: _page > 0 ? () => _move(_page - 1) : null,
                    ),
                    Text('Page ${_page + 1}'),
                    AppIconButton(
                      icon: Icons.chevron_right,
                      label: 'Next page',
                      onPressed: page.hasMore ? () => _move(_page + 1) : null,
                    ),
                  ],
                ),
              ],
            );
          },
        ),
      ],
    );
  }
}
