import 'dart:async';

import 'package:finishline/design_system/localization/deep_localization.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/configuration/time_zone_preferences.dart';

import '../../../design_system/adaptive/adaptive_design.dart';
import '../../../design_system/components/controls.dart';
import '../../../design_system/components/date_input.dart';
import '../../../design_system/components/effort_input.dart';
import '../../../design_system/components/feedback.dart';
import '../../../design_system/components/overlays.dart';

import '../../tasks/presentation/task_editor_components.dart';

import '../application/workspace_changes.dart';
import '../application/workspace_repository.dart';
import '../domain/task_form_validation.dart';
import '../domain/workspace_record.dart';

import 'workspace_fields.dart';

part 'workspace_task_editor.dart';

Future<T?> workspaceOverlay<T>(
  BuildContext context,
  Widget child,
) {
  final compact = AdaptiveDesign.of(context).compact;

  final dismissible = child is! WorkspaceForm;

  return compact
      ? AppOverlays.sheet<T>(
          context: context,
          child: child,
          dismissible: dismissible,
        )
      : AppOverlays.dialog<T>(
          context: context,
          child: child,
          dismissible: dismissible,
        );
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
    this.submitLabel,
  });

  final String title;

  final WorkspaceRepository repository;

  final List<WorkspaceField> fields;

  final JsonObject initial;

  final String? projectId;

  final String? submitLabel;

  final Future<void> Function(JsonObject) onSave;

  @override
  State<WorkspaceForm> createState() {
    return _WorkspaceFormState();
  }
}

class _WorkspaceFormState extends State<WorkspaceForm> {
  final _form = GlobalKey<FormState>();

  late final JsonObject _values;

  final Map<String, String> _relationNames = {};

  String? _relationNote;

  bool _busy = false;

  String? _error;

  bool _taskDraftChanged = false;

  bool _taskDiscardAllowed = false;

  bool _taskDiscardDialogOpen = false;

  int _taskDeadlineGeneration = 0;

  bool _zoneInitialized = false;

  late String _applicationZone;

  String? _inheritedZone;

  bool _manualZone = false;

  bool _zoneLoading = false;

  bool _zoneUnavailable = false;

  int _zoneRequest = 0;

  bool get _fullTaskEditor {
    return _taskForm &&
        _values.containsKey('title') &&
        _values.containsKey('type') &&
        _values.containsKey('priority') &&
        _values.containsKey('project_id') &&
        _values.containsKey('description') &&
        _values.containsKey(
          'estimate.minimum_minutes',
        ) &&
        _values.containsKey(
          'estimate.maximum_minutes',
        ) &&
        _values.containsKey(
          'deadline.kind',
        ) &&
        _values.containsKey(
          'deadline.due_date',
        ) &&
        _values.containsKey(
          'deadline.due_at',
        ) &&
        _values.containsKey(
          'deadline.flexible_until',
        );
  }

  bool get _taskForm {
    return widget.fields.any(
      (field) =>
          field.key == 'estimate.likely_minutes',
    );
  }

  String? get _selectedProject {
    if (_values.containsKey('project_id')) {
      return _values['project_id'] as String?;
    }

    return widget.projectId ??
        widget.initial['project_id'] as String?;
  }

  String get _zoneKey {
    if (_values.containsKey('timezone')) {
      return 'timezone';
    }

    if (_values.containsKey('schedule.time_zone')) {
      return 'schedule.time_zone';
    }

    return '@time_zone';
  }

  bool get _inheritsProjectZone {
    return !_values.containsKey('timezone') &&
        (widget.fields.any(
              (field) =>
                  field.type ==
                  WorkspaceFieldType.instant,
            ) ||
            _values.containsKey(
              'schedule.time_zone',
            ));
  }

  bool get _hasLocalTimeDraft {
    return widget.fields.any((field) {
      if (field.type != WorkspaceFieldType.instant &&
          field.key != 'schedule.local_time') {
        return false;
      }

      final value = _display(
        _values[field.key],
      ).trim();

      return value.isNotEmpty &&
          !RegExp(
            r'(Z|[+-]\d{2}:\d{2})$',
          ).hasMatch(value);
    });
  }

  bool get _hasScheduledValues {
    return widget.fields.any((field) {
      return (field.type ==
                  WorkspaceFieldType.instant ||
              field.key == 'schedule.time_zone') &&
          _display(
            _values[field.key],
          ).trim().isNotEmpty;
    });
  }

  String get _timeZone {
    final stored = _display(
      _values[_zoneKey],
    ).trim();

    return supportedTimeZone(stored) == null
        ? _applicationZone
        : stored;
  }

  bool get _combinedDeadline {
    return _values.containsKey(
          'deadline.due_date',
        ) &&
        _values.containsKey(
          'deadline.due_at',
        );
  }

  bool get _specificDeadline {
    return _values['deadline.due_at'] != null;
  }

  @override
  void initState() {
    super.initState();

    _values = {
      for (final field in widget.fields)
        field.key: widget.initial.containsKey(field.key)
            ? widget.initial[field.key]
            : valueAt(
                  widget.initial,
                  field.key,
                ) ??
                field.initial,
    };

    for (final field in widget.fields) {
      if (field.type != WorkspaceFieldType.choice) {
        continue;
      }

      final value = _values[field.key];

      if (value != null &&
          !field.choices.contains(
            value.toString(),
          )) {
        _values[field.key] = null;
      }
    }
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();

    if (_zoneInitialized) {
      return;
    }

    _zoneInitialized = true;

    _applicationZone = TimeZoneScope.defaultOf(
      context,
    );

    final key = _zoneKey;

    final explicit = _display(
      _values[key],
    ).trim();

    if (explicit.isNotEmpty) {
      _manualZone = true;
    } else {
      _values[key] = _applicationZone;
    }

    _inheritedZone = _applicationZone;

    if (_inheritsProjectZone &&
        _selectedProject != null) {
      _zoneLoading = true;

      final projectId = _selectedProject!;

      WidgetsBinding.instance.addPostFrameCallback(
        (_) {
          if (mounted &&
              _selectedProject == projectId &&
              _zoneRequest == 0) {
            unawaited(
              _resolveProjectZone(
                projectId,
                preserveDraft: true,
              ),
            );
          }
        },
      );
    }
  }

  @override
  void dispose() {
    _zoneRequest++;

    super.dispose();
  }

  void _changeTaskDraft(VoidCallback change) {
    if (!mounted || _busy) {
      return;
    }

    setState(() {
      change();

      _taskDraftChanged = true;

      _error = null;
    });
  }

  void _allowTaskDiscard() {
    if (!mounted) {
      return;
    }

    setState(() {
      _taskDiscardAllowed = true;
    });
  }

  Future<void> _resolveProjectZone(
    String? projectId, {
    WorkspaceRecord? record,
    bool preserveDraft = false,
  }) async {
    if (!mounted) {
      return;
    }

    final request = ++_zoneRequest;

    final priorZone = _timeZone;

    if (projectId == null) {
      setState(() {
        _zoneLoading = false;

        _zoneUnavailable = false;

        _applyInheritedZone(
          _applicationZone,
          priorZone,
          preserveDraft,
        );
      });

      return;
    }

    setState(() {
      _zoneLoading = true;

      _zoneUnavailable = false;
    });

    String? zone;

    try {
      final listedZone = record?.value('timezone');

      final stored = listedZone is String &&
              supportedTimeZone(listedZone) != null
          ? listedZone
          : (await widget.repository.get(
              WorkspaceKind.project,
              projectId,
            ))
              .value('timezone');

      if (stored is String &&
          supportedTimeZone(stored) != null) {
        zone = stored;
      }
    } catch (_) {
      // A failed lookup must never reinterpret a draft.
    }

    if (!mounted ||
        request != _zoneRequest ||
        _selectedProject != projectId) {
      return;
    }

    setState(() {
      _zoneLoading = false;

      _zoneUnavailable = zone == null;

      if (zone == null) {
        _inheritedZone = null;
      } else {
        _applyInheritedZone(
          zone,
          priorZone,
          preserveDraft,
        );
      }
    });
  }

  void _applyInheritedZone(
    String zone,
    String previousZone,
    bool preserveDraft,
  ) {
    _inheritedZone = zone;

    if (_manualZone) {
      return;
    }

    if (preserveDraft &&
        _hasLocalTimeDraft &&
        previousZone != zone) {
      _manualZone = true;

      return;
    }

    _values[_zoneKey] = zone;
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

  bool _isTimeZone(WorkspaceField field) {
    return field.key == 'timezone' ||
        field.key == 'schedule.time_zone';
  }

  bool _endOfDay(WorkspaceField field) {
    return field.key == 'target_at' ||
        field.key == 'deadline.flexible_until';
  }

  Object? _parse(
    WorkspaceField field,
    Object? value,
  ) {
    if (field.type == WorkspaceFieldType.boolean) {
      return value == true;
    }

    final raw = _display(value);

    final text = raw.trim();

    if (text.isEmpty) {
      if (field.required) {
        throw FormatException(
          context.l10n.deepFieldRequired(displayValue(context.l10n.deepTerm(field.label))),
        );
      }

      return switch (field.type) {
        WorkspaceFieldType.text ||
        WorkspaceFieldType.multiline =>
          '',
        _ => null,
      };
    }

    if (_isTimeZone(field)) {
      projectLocation(text);

      return text;
    }

    return switch (field.type) {
      WorkspaceFieldType.integer =>
        int.tryParse(text) ??
            (throw FormatException(
              context.l10n.deepEnterAWholeNumber,
            )),

      WorkspaceFieldType.decimal =>
        _parseDecimal(text),

      WorkspaceFieldType.calendarInstant =>
        parseCalendarInstant(text),

      WorkspaceFieldType.instant =>
        parseProjectTimestamp(
          text,
          timeZone: _timeZone,
          endOfDay: _endOfDay(field),
          allowDateOnly:
              field.key != 'deadline.due_at',
        ),

      WorkspaceFieldType.date =>
        calendarDateText(
          parseCalendarDate(text),
        ),

      WorkspaceFieldType.weekdays =>
        _parseWeekdays(text),

      WorkspaceFieldType.multiline
          when field.key == 'raw_text' =>
        raw,

      _ => text,
    };
  }

  double _parseDecimal(String value) {
    final parsed = double.tryParse(value);

    if (parsed == null || !parsed.isFinite) {
      throw FormatException(
        context.l10n.deepEnterAFiniteNumber,
      );
    }

    return parsed;
  }

  List<int> _parseWeekdays(String value) {
    final result = value.split(',').map((part) {
      final day = int.tryParse(
        part.trim(),
      );

      if (day == null || day < 0 || day > 6) {
        throw FormatException(
          context.l10n.deepWeekdaysMustBeNumbersFrom0,
        );
      }

      return day;
    }).toList();

    if (result.toSet().length != result.length) {
      throw FormatException(
        context.l10n.deepEachWeekdayMayBeSelectedOnly,
      );
    }

    return result;
  }

  void _setRelation(
    WorkspaceField field,
    WorkspaceRecord? record,
  ) {
    if (!mounted || _busy) {
      return;
    }

    final projectChanged =
        field.key == 'project_id' &&
            _values[field.key] != record?.id;

    setState(() {
      final previous = _values[field.key];

      if (_fullTaskEditor &&
          previous != record?.id) {
        _taskDraftChanged = true;
      }

      _values[field.key] = record?.id;

      _relationNames.remove(field.key);

      if (record != null) {
        _relationNames[field.key] = record.title;
      }

      _error = null;

      if (projectChanged) {
        final cleared = <String>[];

        for (final key in [
          'milestone_id',
          'parent_task_id',
        ]) {
          if (_values[key] != null) {
            _values[key] = null;

            _relationNames.remove(key);

            cleared.add(
              key == 'milestone_id'
                  ? 'milestone'
                  : 'parent task',
            );
          }
        }

        _relationNote = cleared.isEmpty
            ? null
            : context.l10n.taskEditorProjectChanged;
      }
    });

    if (projectChanged && _inheritsProjectZone) {
      unawaited(
        _resolveProjectZone(
          record?.id,
          record: record,
          preserveDraft: true,
        ),
      );
    }
  }

  Future<void> _chooseRelation(
    WorkspaceField field,
  ) async {
    if (!mounted || _busy) {
      return;
    }

    final kind = field.relation!;

    final scopedParent =
        field.key == 'parent_task_id';

    final scope = kind == WorkspaceKind.milestone ||
            scopedParent
        ? _selectedProject
        : null;

    if (kind == WorkspaceKind.milestone &&
        scope == null) {
      return;
    }

    FocusScope.of(context).unfocus();

    final selected =
        await workspaceOverlay<WorkspaceRecord>(
      context,
      WorkspaceRecordPicker(
        repository: widget.repository,
        location: WorkspaceLocation(
          kind,
          parentId: scope,
        ),
        excludeId: scopedParent
            ? widget.initial['id'] as String?
            : null,
        filterParentProject: scopedParent,
      ),
    );

    if (!mounted || selected == null) {
      return;
    }

    _setRelation(
      field,
      selected,
    );
  }

  Future<void> _submit() async {
    final form = _form.currentState;

    if (!mounted || _busy || form == null) {
      return;
    }

    FocusScope.of(context).unfocus();

    final invalid = form.validateGranularly();

    if (invalid.isNotEmpty) {
      final firstInvalid = invalid.first;

      WidgetsBinding.instance.addPostFrameCallback(
        (_) {
          if (!mounted ||
              !firstInvalid.mounted) {
            return;
          }

          unawaited(
            Scrollable.ensureVisible(
              firstInvalid.context,
              duration: Duration.zero,
            ),
          );
        },
      );

      return;
    }

    if (_inheritsProjectZone &&
        _hasScheduledValues &&
        !_manualZone &&
        (_zoneLoading || _zoneUnavailable)) {
      setState(() {
        _error = _zoneLoading
            ? context.l10n.taskEditorZoneLoading
            : context.l10n.taskEditorZoneUnavailable;
      });

      return;
    }

    final input = <String, Object?>{};

    try {
      for (final field in widget.fields) {
        input[field.key] = _parse(
          field,
          _values[field.key],
        );
      }

      final priority = input['priority'];

      if (priority is int &&
          (priority < 1 || priority > 5)) {
        throw FormatException(
          context.l10n.taskEditorInvalidPriority,
        );
      }

      if (_taskForm) {
        validateTaskForm(input);
      }
    } on FormatException catch (error) {
      setState(() {
        _error = context.l10n.deepTerm(error.message);
      });

      return;
    }

    setState(() {
      _busy = true;

      _error = null;
    });

    try {
      await widget.onSave(input);

      if (!mounted) {
        return;
      }

      if (_fullTaskEditor) {
        _allowTaskDiscard();

        WidgetsBinding.instance.addPostFrameCallback(
          (_) {
            if (mounted) {
              Navigator.of(context).pop(true);
            }
          },
        );
      } else {
        Navigator.of(context).pop(true);
      }
    } catch (error) {
      if (!mounted) {
        return;
      }

      setState(() {
        _busy = false;

        _error = context.l10n.deepError(error);
      });
    }
  }

  Widget _relationField(
    WorkspaceField field,
    Object? value,
  ) {
    final design = AdaptiveDesign.of(context);

    final spacing = design.spacing;

    final strings = context.l10n;

    final blocked =
        field.relation == WorkspaceKind.milestone &&
            _selectedProject == null;

    final knownName = _relationNames[field.key];

    final canCreate = [
          WorkspaceKind.project,
          WorkspaceKind.lifeArea,
          WorkspaceKind.milestone,
        ].contains(field.relation) &&
        widget.repository.supports(
          '${field.relation!.action}.create',
        );

    final label = knownName ??
        (value == null
            ? context.l10n.deepRelationAction(canCreate ? strings.deepSelectOrCreate : strings.deepSelect, displayValue(context.l10n.deepTerm(field.label).toLowerCase()))
            : context.l10n.deepChangeRelation(displayValue(context.l10n.deepTerm(field.label).toLowerCase())));

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          context.l10n.deepTerm(field.label),
          style: Theme.of(context)
              .textTheme
              .labelLarge,
        ),

        SizedBox(height: spacing.xs),

        Row(
          children: [
            Expanded(
              child: OutlinedButton(
                onPressed: _busy || blocked
                    ? null
                    : () => _chooseRelation(field),
                child: Row(
                  children: [
                    Expanded(
                      child: Text(
                        label,
                        overflow: TextOverflow.ellipsis,
                      ),
                    ),
                    const Icon(Icons.expand_more),
                  ],
                ),
              ),
            ),

            if (value != null && !field.required)
              AppIconButton(
                icon: Icons.close,
                label: strings.taskEditorClearRelation(
                  context.l10n.deepTerm(field.label),
                ),
                onPressed: _busy
                    ? null
                    : () => _setRelation(
                          field,
                          null,
                        ),
              ),
          ],
        ),

        if (value != null && knownName == null)
          WorkspaceRelationName(
            repository: widget.repository,
            kind: field.relation!,
            id: value as String,
          ),

        if (blocked)
          Text(
            strings.taskEditorProjectRequired,
            style: Theme.of(context)
                .textTheme
                .bodySmall,
          ),

        if (_taskForm &&
            field.key == 'project_id') ...[
          SizedBox(height: spacing.xxs),

          Text(
            strings.taskEditorProjectHint,
            style: Theme.of(context)
                .textTheme
                .bodySmall,
          ),

          if (_relationNote != null)
            Text(
              _relationNote!,
              style: Theme.of(context)
                  .textTheme
                  .bodySmall,
            ),
        ],
      ],
    );
  }

  Widget _choiceField(
    WorkspaceField field,
    Object? value,
  ) {
    return DropdownButtonFormField<String>(
      key: ValueKey(
        '${field.key}:${value ?? ''}',
      ),
      initialValue: value?.toString(),
      isExpanded: true,
      decoration: InputDecoration(
        labelText: context.l10n.deepTerm(field.label),
      ),
      items: [
        for (final choice in field.choices)
          DropdownMenuItem(
            value: choice,
            child: Text(
              context.l10n.deepCode(choice),
              overflow: TextOverflow.ellipsis,
            ),
          ),
      ],
      onChanged: _busy
          ? null
          : (selected) {
              setState(() {
                _values[field.key] = selected;

                if (field.key == 'deadline.kind' &&
                    selected == 'hard') {
                  _values[
                    'deadline.flexible_until'
                  ] = null;
                }
              });
            },
      validator: (value) {
        if (field.required && value == null) {
          return context.l10n.planRequired;
        }

        return null;
      },
    );
  }

  Widget _textField(
    WorkspaceField field,
    Object? value,
  ) {
    final numeric =
        field.type == WorkspaceFieldType.integer ||
            field.type ==
                WorkspaceFieldType.decimal;

    final multiline =
        field.type == WorkspaceFieldType.multiline;

    return TextFormField(
      key: ValueKey(field.key),
      initialValue: _display(value),
      enabled: !_busy,
      minLines: multiline ? 3 : 1,
      maxLines: multiline ? 6 : 1,
      keyboardType: numeric
          ? TextInputType.numberWithOptions(
              decimal:
                  field.type == WorkspaceFieldType.decimal,
              signed: true,
            )
          : multiline
              ? TextInputType.multiline
              : TextInputType.text,
      decoration: InputDecoration(
        labelText: context.l10n.deepTerm(field.label),
        hintText: field.hint == null ? null : context.l10n.deepTerm(field.hint!),
      ),
      onChanged: (value) {
        _values[field.key] = value;
      },
      validator: (value) {
        try {
          _parse(field, value);

          return null;
        } on FormatException catch (error) {
          return context.l10n.deepTerm(error.message);
        }
      },
    );
  }

  Widget _zonePicker(
    String key, {
    String? label,
    bool required = true,
  }) {
    return AppTimeZoneInput(
      value: _display(_values[key]),
      label: label ?? context.l10n.timeZone,
      required: required,
      enabled: !_busy,
      onChanged: (zone) {
        setState(() {
          _values[key] = zone;

          _manualZone = true;

          _error = null;
        });
      },
    );
  }

  Widget _zoneContext() {
    if (!_inheritsProjectZone) {
      return const SizedBox.shrink();
    }

    final inherited = _inheritedZone;

    final project = _selectedProject != null;

    final strings = context.l10n;

    final retainedDraftZone = _manualZone &&
        _hasLocalTimeDraft &&
        inherited != null &&
        _timeZone != inherited;

    final String message;

    if (_zoneLoading) {
      message = strings.taskEditorZoneLoading;
    } else if (retainedDraftZone) {
      message = strings.taskEditorZoneRetained;
    } else if (_manualZone) {
      message = strings.taskEditorZoneManual;
    } else if (_zoneUnavailable) {
      message = strings.taskEditorZoneUnavailable;
    } else if (project) {
      message = strings.taskEditorZoneInherited;
    } else {
      message = strings.taskEditorZoneDefault;
    }

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          message,
          style: Theme.of(context)
              .textTheme
              .bodySmall,
        ),

        if (_manualZone &&
            inherited != null &&
            !_zoneLoading)
          TextButton(
            onPressed: _busy
                ? null
                : () {
                    setState(() {
                      _manualZone = false;

                      _values[_zoneKey] = inherited;

                      _error = null;
                    });
                  },
            child: Text(
              project
                  ? strings.taskEditorUseProjectZone
                  : strings.taskEditorUseDefaultZone,
            ),
          ),
      ],
    );
  }

  Widget _calendarField(WorkspaceField field) {
    final value = _display(
      _values[field.key],
    );

    final instant =
        field.type == WorkspaceFieldType.instant;

    final calendarInstant =
        field.type ==
            WorkspaceFieldType.calendarInstant;

    return AppDateInput(
      key: ValueKey(
        instant
            ? '${field.key}:$_timeZone'
            : field.key,
      ),
      label: context.l10n.deepTerm(field.label),
      initialValue: calendarInstant
          ? calendarInstantDate(value)
          : value,
      timeZone: instant ? _timeZone : null,
      calendarZone: _timeZone,
      endOfDay: _endOfDay(field),
      allowDateOnly:
          field.key != 'deadline.due_at',
      enabled: !_busy,
      required: field.required,
      onChanged: (date) {
        _values[field.key] = date;
      },
    );
  }

  void _changeDeadlineMode(bool specific) {
    if (!mounted || _busy) {
      return;
    }

    setState(() {
      if (specific) {
        _values['deadline.due_at'] = _display(
          _values['deadline.due_date'],
        );

        _values['deadline.due_date'] = null;
      } else {
        final raw = _display(
          _values['deadline.due_at'],
        );

        String date = raw;

        if (raw.trim().isNotEmpty) {
          try {
            final displayed = projectDateDisplay(
              raw,
              _timeZone,
            );

            date = calendarDateText(
              parseCalendarDate(
                displayed.trim().split(
                  RegExp(r'[ T]'),
                ).first,
              ),
            );
          } on FormatException {
            // Preserve the invalid draft for correction.
          }
        }

        _values['deadline.due_date'] =
            date.isEmpty ? null : date;

        _values['deadline.due_at'] = null;
      }

      if (_fullTaskEditor) {
        _taskDraftChanged = true;
      }

      _error = null;
    });
  }

  Widget _deadlineInput(
    WorkspaceField field,
  ) {
    final design = AdaptiveDesign.of(context);

    final actual = _specificDeadline
        ? widget.fields.firstWhere(
            (item) => item.key == 'deadline.due_at',
          )
        : field;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SwitchListTile(
          contentPadding: EdgeInsets.zero,
          title: Text(
            context.l10n.taskEditorSpecificTime,
          ),
          value: _specificDeadline,
          onChanged: _busy
              ? null
              : _changeDeadlineMode,
        ),

        SizedBox(height: design.spacing.xs),

        _calendarField(actual),
      ],
    );
  }

  Widget _field(WorkspaceField field) {
    final value = _values[field.key];

    if (_isTimeZone(field)) {
      return Column(
        crossAxisAlignment:
            CrossAxisAlignment.stretch,
        children: [
          _zonePicker(
            field.key,
            label: context.l10n.deepTerm(field.label),
            required: field.required,
          ),

          _zoneContext(),
        ],
      );
    }

    if (_combinedDeadline &&
        field.key == 'deadline.due_date') {
      return _deadlineInput(field);
    }

    if (field.key.startsWith('estimate.') &&
        field.type == WorkspaceFieldType.integer) {
      return AppEffortInput(
        key: ValueKey(field.key),
        label: context.l10n.deepTerm(field.label.replaceFirst(' (minutes)', '')),
        initialMinutes: value as int?,
        enabled: !_busy,
        onChanged: (minutes) {
          _values[field.key] = minutes;
        },
      );
    }

    return switch (field.type) {
      WorkspaceFieldType.date ||
      WorkspaceFieldType.calendarInstant ||
      WorkspaceFieldType.instant =>
        _calendarField(field),

      WorkspaceFieldType.relation =>
        _relationField(field, value),

      WorkspaceFieldType.choice =>
        _choiceField(field, value),

      WorkspaceFieldType.boolean =>
        SwitchListTile(
          contentPadding: EdgeInsets.zero,
          title: Text(context.l10n.deepTerm(field.label)),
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

  Widget _optionalChoiceReset(
    WorkspaceField field,
  ) {
    return Align(
      alignment: AlignmentDirectional.centerEnd,
      child: TextButton(
        onPressed: _busy
            ? null
            : () {
                setState(() {
                  _values[field.key] = null;
                });
              },
        child: Text(
          field.key == 'deadline.kind'
              ? context.l10n.taskEditorClearDeadline
              : context.l10n.clearSelection,
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    if (_fullTaskEditor) {
      return _WorkspaceTaskEditor(
        this,
      )._buildTaskEditor();
    }

    final design = AdaptiveDesign.of(context);

    final spacing = design.spacing;

    final strings = context.l10n;

    final visibleFields = widget.fields.where(
      (field) {
        if (_combinedDeadline &&
            field.key == 'deadline.due_at') {
          return false;
        }

        if (field.key ==
                'deadline.flexible_until' &&
            _values['deadline.kind'] == 'hard' &&
            _values[field.key] == null) {
          return false;
        }

        return true;
      },
    ).toList(growable: false);

    WorkspaceField? zoneAnchor;

    if (!_values.containsKey('timezone') &&
        !_values.containsKey(
          'schedule.time_zone',
        )) {
      for (final field in visibleFields) {
        final deadlineAnchor = _combinedDeadline &&
            field.key == 'deadline.due_date' &&
            (_specificDeadline ||
                _values['deadline.kind'] != 'hard');

        if (deadlineAnchor ||
            field.type == WorkspaceFieldType.instant) {
          zoneAnchor = field;

          break;
        }
      }
    }

    return PopScope(
      canPop: !_busy,
      child: Form(
        key: _form,
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment:
              CrossAxisAlignment.stretch,
          children: [
            Text(
              widget.title,
              style: Theme.of(context)
                  .textTheme
                  .titleLarge,
            ),

            SizedBox(height: spacing.lg),

            for (final field in visibleFields) ...[
              if (identical(field, zoneAnchor)) ...[
                _zonePicker(
                  '@time_zone',
                  label: strings.taskEditorScheduledZone,
                ),

                _zoneContext(),

                SizedBox(height: spacing.md),
              ],

              _field(field),

              if (field.type ==
                      WorkspaceFieldType.choice &&
                  !field.required &&
                  _values[field.key] != null)
                _optionalChoiceReset(field),

              SizedBox(height: spacing.md),
            ],

            if (_error != null)
              AppNotice(
                title: strings.planSaveFailed,
                message: _error!,
                icon: Icons.error_outline,
              ),

            if (_busy)
              AppLoading(
                label: strings.loading,
              )
            else
              Wrap(
                alignment: WrapAlignment.end,
                spacing: spacing.sm,
                runSpacing: spacing.sm,
                children: [
                  AppButton(
                    label: strings.cancel,
                    variant: AppButtonVariant.secondary,
                    onPressed: () {
                      Navigator.of(context).pop(false);
                    },
                  ),

                  AppButton(
                    label: widget.submitLabel ?? strings.save,
                    onPressed: _submit,
                  ),
                ],
              ),
          ],
        ),
      ),
    );
  }
}

class WorkspaceRelationName extends StatefulWidget {
  const WorkspaceRelationName({
    super.key,
    required this.repository,
    required this.kind,
    required this.id,
    this.style,
  });

  final WorkspaceRepository repository;

  final WorkspaceKind kind;

  final String id;

  final TextStyle? style;

  @override
  State<WorkspaceRelationName> createState() {
    return _RelationNameState();
  }
}

class _RelationNameState
    extends State<WorkspaceRelationName> {
  late Future<WorkspaceRecord> _record;

  @override
  void initState() {
    super.initState();

    _load();
  }

  @override
  void didUpdateWidget(
    covariant WorkspaceRelationName oldWidget,
  ) {
    super.didUpdateWidget(oldWidget);

    if (widget.id != oldWidget.id ||
        widget.kind != oldWidget.kind ||
        !identical(
          widget.repository,
          oldWidget.repository,
        )) {
      _load();
    }
  }

  void _load() {
    _record = widget.repository.get(
      widget.kind,
      widget.id,
    );
  }

  @override
  Widget build(BuildContext context) {
    return FutureBuilder<WorkspaceRecord>(
      future: _record,
      builder: (context, snapshot) {
        final String label;

        if (snapshot.connectionState !=
            ConnectionState.done) {
          label = context.l10n.loading;
        } else if (snapshot.hasError) {
          label = context.l10n.planUnavailable;
        } else {
          label = snapshot.data?.title ??
              context.l10n.planUnavailable;
        }

        return Text(
          label,
          style: widget.style ??
              Theme.of(context).textTheme.bodySmall,
          maxLines: 2,
          overflow: TextOverflow.ellipsis,
        );
      },
    );
  }
}

Future<WorkspaceRecord?> createWorkspaceRecord(
  BuildContext context, {
  required WorkspaceRepository repository,
  required WorkspaceLocation location,
  required VoidCallback onCreated,
}) async {
  final strings = context.l10n;

  WorkspaceRecord? created;

  final task = location.kind == WorkspaceKind.task;

  final title = task
      ? strings.newTask
      : context.l10n.deepCreateRecord(context.l10n.deepTerm(recordKindName(location.kind)));

  final submitLabel = task
      ? strings.createTask
      : context.l10n.deepCreateRecord(context.l10n.deepTerm(recordKindName(location.kind)));

  final saved = await workspaceOverlay<bool>(
    context,
    WorkspaceForm(
      title: title,
      repository: repository,
      fields: fieldsFor(location.kind),
      initial: initialFields(location, null),
      projectId:
          location.kind == WorkspaceKind.task ||
                  location.kind == WorkspaceKind.milestone
              ? location.projectId ?? location.parentId
              : location.projectId,
      submitLabel: submitLabel,
      onSave: (values) async {
        created = await repository.create(
          location.kind,
          buildWorkspacePayload(
            location,
            null,
            values,
          ),
        );

        onCreated();
      },
    ),
  );

  return saved == true ? created : null;
}

String recordKindName(WorkspaceKind kind) {
  return switch (kind) {
    WorkspaceKind.project => 'project',
    WorkspaceKind.lifeArea => 'life area',
    WorkspaceKind.milestone => 'milestone',
    WorkspaceKind.task => 'task',
    WorkspaceKind.tag => 'tag',
    _ => kind.label.toLowerCase(),
  };
}

class WorkspaceRecordPicker
    extends ConsumerStatefulWidget {
  const WorkspaceRecordPicker({
    super.key,
    required this.repository,
    required this.location,
    this.excludeId,
    this.filterParentProject = false,
  });

  final WorkspaceRepository repository;

  final WorkspaceLocation location;

  final String? excludeId;

  final bool filterParentProject;

  @override
  ConsumerState<WorkspaceRecordPicker> createState() {
    return _WorkspaceRecordPickerState();
  }
}

class _WorkspaceRecordPickerState
    extends ConsumerState<WorkspaceRecordPicker> {
  late Future<WorkspacePage> _records;

  int _page = 0;

  bool _creating = false;

  bool get _canCreate {
    return [
          WorkspaceKind.project,
          WorkspaceKind.lifeArea,
          WorkspaceKind.milestone,
        ].contains(widget.location.kind) &&
        (widget.location.kind !=
                WorkspaceKind.milestone ||
            widget.location.parentId != null) &&
        widget.repository.supports(
          '${widget.location.kind.action}.create',
        );
  }

  @override
  void initState() {
    super.initState();

    _load();
  }

  void _load() {
    _records = widget.repository.list(
      widget.location,
      page: _page,
    );
  }

  void _move(int page) {
    if (!mounted || page < 0) {
      return;
    }

    setState(() {
      _page = page;

      _load();
    });
  }

  Future<void> _create() async {
    if (_creating || !_canCreate) {
      return;
    }

    setState(() {
      _creating = true;
    });

    final changes = ref.read(
      workspaceChangesProvider.notifier,
    );

    try {
      final created = await createWorkspaceRecord(
        context,
        repository: widget.repository,
        location: widget.location,
        onCreated: changes.changed,
      );

      if (!mounted) {
        return;
      }

      if (created != null) {
        Navigator.of(context).pop(created);
      } else {
        _move(0);
      }
    } finally {
      if (mounted) {
        setState(() {
          _creating = false;
        });
      }
    }
  }

  String _localizedKind(BuildContext context) {
    final strings = context.l10n;

    return switch (widget.location.kind) {
      WorkspaceKind.project => strings.project,
      WorkspaceKind.task => strings.taskEditorStandard,
      WorkspaceKind.lifeArea => strings.taskEditorLifeArea,
      WorkspaceKind.milestone =>
        strings.taskEditorMilestone,
      _ => strings.deepTerm(recordKindName(widget.location.kind)),
    };
  }

  String _statusLabel(
    BuildContext context,
    String status,
  ) {
    final strings = context.l10n;

    return switch (status) {
      'ready' => strings.ready,
      'in_progress' => strings.inProgress,
      'on_hold' => strings.onHold,
      'completed' => strings.completed,
      'cancelled' => strings.taskEditorCancelled,
      'archived' => strings.taskEditorArchived,
      'active' => strings.globalSearchActive,
      'inbox' => strings.inbox,
      _ => context.l10n.deepCode(status),
    };
  }

  @override
  Widget build(BuildContext context) {
    final strings = context.l10n;

    final design = AdaptiveDesign.of(context);

    final spacing = design.spacing;

    final kind = _localizedKind(context);

    final createLabel =
        widget.location.kind == WorkspaceKind.project
            ? strings.createProject
            : context.l10n.deepRelationAction(displayValue(strings.create), displayValue(kind));

    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment:
          CrossAxisAlignment.stretch,
      children: [
        Row(
          children: [
            Expanded(
              child: Text(
                strings.taskEditorSelectRelation(
                  kind,
                ),
                style: Theme.of(context)
                    .textTheme
                    .titleLarge,
              ),
            ),

            AppIconButton(
              icon: Icons.close,
              label: strings.close,
              onPressed: _creating
                  ? null
                  : () {
                      Navigator.of(context).pop();
                    },
            ),
          ],
        ),

        if (_canCreate) ...[
          SizedBox(height: spacing.sm),

          AppButton(
            label: createLabel,
            icon: Icons.add,
            onPressed: _creating
                ? null
                : _create,
          ),
        ],

        SizedBox(height: spacing.md),

        FutureBuilder<WorkspacePage>(
          future: _records,
          builder: (context, snapshot) {
            if (snapshot.connectionState !=
                ConnectionState.done) {
              return AppLoading(
                label: strings.loading,
              );
            }

            if (snapshot.hasError) {
              return AppNotice(
                title: strings.planUnavailable,
                message: context.l10n.deepError(snapshot.error),
                actionLabel: strings.retry,
                onAction: () => _move(_page),
              );
            }

            final page = snapshot.data!;

            final records = page.records.where(
              (record) {
                if (record.id == widget.excludeId ||
                    record.archived) {
                  return false;
                }

                return !widget.filterParentProject ||
                    record.value('project_id') ==
                        widget.location.parentId;
              },
            ).toList(growable: false);

            return Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment:
                  CrossAxisAlignment.stretch,
              children: [
                if (records.isEmpty)
                  AppNotice(
                    title: strings.globalSearchNoResults,
                    message: _canCreate
                        ? context.l10n.workspacePickerEmptyCreateHint
                        : strings.planUnavailable,
                  ),

                for (final record in records)
                  ListTile(
                    title: Text(context.l10n.recordTitle(record)),
                    subtitle: record.status == null
                        ? null
                        : Text(
                            _statusLabel(
                              context,
                              record.status!,
                            ),
                          ),
                    onTap: _creating
                        ? null
                        : () {
                            Navigator.of(context).pop(
                              record,
                            );
                          },
                  ),

                if (_page > 0 || page.hasMore)
                  Wrap(
                    alignment: WrapAlignment.center,
                    crossAxisAlignment:
                        WrapCrossAlignment.center,
                    spacing: spacing.sm,
                    runSpacing: spacing.xs,
                    children: [
                      AppIconButton(
                        icon: Icons.chevron_left,
                        label: strings.planPrevious,
                        onPressed: _page > 0
                            ? () => _move(_page - 1)
                            : null,
                      ),

                      Text(
                        MaterialLocalizations.of(context)
                            .formatDecimal(_page + 1),
                      ),

                      AppIconButton(
                        icon: Icons.chevron_right,
                        label: strings.planNext,
                        onPressed: page.hasMore
                            ? () => _move(_page + 1)
                            : null,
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
