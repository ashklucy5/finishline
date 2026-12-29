import 'package:flutter/material.dart';
import 'package:intl/intl.dart';

import '../../../core/configuration/time_zone_preferences.dart';
import '../../../design_system/components/controls.dart';
import '../../../design_system/components/date_input.dart';
import '../../../design_system/localization/localization_extension.dart';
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

  bool get isTimeZone {
    return key == 'timezone' || key == 'time_zone';
  }

  bool get isDateTime {
    return key == 'start' || key == 'end';
  }

  bool get isClock {
    return key == 'start_time' || key == 'end_time';
  }

  bool get isDate {
    return key == 'effective_from' ||
        key == 'effective_until';
  }

  bool get isPicker {
    return isDateTime || isClock || isDate;
  }
}

Future<Map<String, String>?> showPlanningDialog(
  BuildContext context, {
  required String title,
  required String message,
  required List<PlanningField> fields,
  required String confirmLabel,
  String? timeZone,
  bool suggestCurrentTime = false,
}) {
  final zone = timeZone ?? TimeZoneScope.defaultOf(context);

  return showDialog<Map<String, String>>(
    context: context,
    builder: (context) {
      return _PlanningDialog(
        title: title,
        message: message,
        fields: fields,
        confirmLabel: confirmLabel,
        defaultZone: zone,
        suggestCurrentTime: suggestCurrentTime,
      );
    },
  );
}

class _PlanningDialog extends StatefulWidget {
  const _PlanningDialog({
    required this.title,
    required this.message,
    required this.fields,
    required this.confirmLabel,
    required this.defaultZone,
    required this.suggestCurrentTime,
  });

  final String title;
  final String message;
  final List<PlanningField> fields;
  final String confirmLabel;
  final String defaultZone;
  final bool suggestCurrentTime;

  @override
  State<_PlanningDialog> createState() {
    return _PlanningDialogState();
  }
}

class _PlanningDialogState extends State<_PlanningDialog> {
  final Map<String, TextEditingController> _controllers = {};

  final Map<String, String> _selections = {};

  final Map<String, String> _errors = {};

  final Map<String, DateTime> _dates = {};

  final Map<String, TimeOfDay> _times = {};

  final Set<String> _changed = {};

  String get _zone {
    final selected =
        _selections['timezone'] ?? _selections['time_zone'];

    if (selected != null &&
        supportedTimeZone(selected) != null) {
      return selected;
    }

    return widget.defaultZone;
  }

  @override
  void initState() {
    super.initState();

    for (final field in widget.fields) {
      if (field.isTimeZone || field.options != null) {
        _selections[field.key] =
            field.isTimeZone && field.initial.trim().isEmpty
                ? widget.defaultZone
                : field.initial;
      } else if (!field.isPicker) {
        _controllers[field.key] = TextEditingController(
          text: field.initial,
        );
      }
    }

    for (final field in widget.fields) {
      if (field.isPicker) {
        _readInitial(field);
      }
    }

    if (widget.suggestCurrentTime) {
      _suggestTime();
    }
  }

  @override
  void dispose() {
    for (final controller in _controllers.values) {
      controller.dispose();
    }

    super.dispose();
  }

  void _readInitial(PlanningField field) {
    final raw = field.initial.trim();

    if (raw.isEmpty) {
      return;
    }

    final value = field.isDateTime
        ? projectDateDisplay(raw, _zone)
        : raw;

    if (field.isDateTime || field.isDate) {
      final match = RegExp(
        r'^(\d{4})-(\d{2})-(\d{2})',
      ).firstMatch(value);

      if (match != null) {
        final year = int.parse(match.group(1)!);
        final month = int.parse(match.group(2)!);
        final day = int.parse(match.group(3)!);

        final date = DateTime.utc(year, month, day);

        if (date.year == year &&
            date.month == month &&
            date.day == day) {
          _dates[field.key] = date;
        }
      }
    }

    if (field.isDateTime || field.isClock) {
      final match = RegExp(
        r'(?:^|[ T])(\d{1,2}):(\d{2})',
      ).firstMatch(value);

      if (match != null) {
        final hour = int.parse(match.group(1)!);
        final minute = int.parse(match.group(2)!);

        if (hour < 24 && minute < 60) {
          _times[field.key] = TimeOfDay(
            hour: hour,
            minute: minute,
          );
        }
      }
    }
  }

  String _two(int value) {
    return value.toString().padLeft(2, '0');
  }

  String _clockText(TimeOfDay time) {
    return '${_two(time.hour)}:${_two(time.minute)}';
  }

  DateTime? _wallTime(String key) {
    final date = _dates[key];
    final time = _times[key];

    if (date == null || time == null) {
      return null;
    }

    return DateTime.utc(
      date.year,
      date.month,
      date.day,
      time.hour,
      time.minute,
    );
  }

  void _setWallTime(
    String key,
    DateTime value,
  ) {
    _dates[key] = DateTime.utc(
      value.year,
      value.month,
      value.day,
    );

    _times[key] = TimeOfDay(
      hour: value.hour,
      minute: value.minute,
    );

    _changed.add(key);
    _errors.remove(key);
  }

  void _suggestTime() {
    final start = _wallTime('start');
    final end = _wallTime('end');

    if (start == null || end == null) {
      return;
    }

    final duration = end.difference(start);

    if (duration.inMinutes <= 0) {
      return;
    }

    final now = DateTime.now().toUtc();

    final local = projectDateDisplay(
      now.toIso8601String(),
      _zone,
    );

    final match = RegExp(
      r'[ T](\d{2}):(\d{2})',
    ).firstMatch(local);

    if (match == null) {
      return;
    }

    final proposed = DateTime.utc(
      start.year,
      start.month,
      start.day,
      int.parse(match.group(1)!),
      int.parse(match.group(2)!),
    );

    _setWallTime('start', proposed);
    _setWallTime('end', proposed.add(duration));
  }

  void _preserveDuration(
    String key,
    DateTime? previousStart,
    DateTime? previousEnd,
  ) {
    if (key != 'start' ||
        previousStart == null ||
        previousEnd == null) {
      return;
    }

    final start = _wallTime('start');

    if (start == null) {
      return;
    }

    final duration = previousEnd.difference(previousStart);

    if (duration.inMinutes <= 0) {
      return;
    }

    _setWallTime('end', start.add(duration));
  }

  Future<void> _pickDate(PlanningField field) async {
    FocusScope.of(context).unfocus();

    final today = calendarToday(_zone);

    final current = _dates[field.key] ??
        _dates['start'] ??
        today;

    final result = await showDatePicker(
      context: context,
      initialDate: DateTime(
        current.year,
        current.month,
        current.day,
      ),
      currentDate: DateTime(
        today.year,
        today.month,
        today.day,
      ),
      firstDate: DateTime(1),
      lastDate: DateTime(9999, 12, 31),
      initialEntryMode: DatePickerEntryMode.calendarOnly,
      helpText: field.label,
    );

    if (!mounted || result == null) {
      return;
    }

    final previousStart = _wallTime('start');
    final previousEnd = _wallTime('end');

    setState(() {
      _dates[field.key] = DateTime.utc(
        result.year,
        result.month,
        result.day,
      );

      _changed.add(field.key);
      _errors.remove(field.key);

      _preserveDuration(
        field.key,
        previousStart,
        previousEnd,
      );
    });
  }

  Future<void> _pickTime(PlanningField field) async {
    FocusScope.of(context).unfocus();

    final result = await showTimePicker(
      context: context,
      initialTime: _times[field.key] ??
          const TimeOfDay(hour: 0, minute: 0),
      initialEntryMode: TimePickerEntryMode.dial,
      helpText: field.label,
      builder: (context, child) {
        return MediaQuery(
          data: MediaQuery.of(context).copyWith(
            alwaysUse24HourFormat: true,
          ),
          child: child ?? const SizedBox.shrink(),
        );
      },
    );

    if (!mounted || result == null) {
      return;
    }

    final previousStart = _wallTime('start');
    final previousEnd = _wallTime('end');

    setState(() {
      _times[field.key] = result;
      _changed.add(field.key);
      _errors.remove(field.key);

      _preserveDuration(
        field.key,
        previousStart,
        previousEnd,
      );
    });
  }

  void _clear(PlanningField field) {
    setState(() {
      _dates.remove(field.key);
      _times.remove(field.key);
      _changed.add(field.key);
      _errors.remove(field.key);
    });
  }

  String _value(PlanningField field) {
    final date = _dates[field.key];
    final time = _times[field.key];

    if (field.isDateTime) {
      if (date == null || time == null) {
        return '';
      }

      if (!_changed.contains(field.key) &&
          field.initial.trim().isNotEmpty) {
        return field.initial.trim();
      }

      return '${calendarDateText(date)} ${_clockText(time)}';
    }

    if (field.isDate) {
      return date == null ? '' : calendarDateText(date);
    }

    if (field.isClock) {
      return time == null ? '' : _clockText(time);
    }

    return _controllers[field.key]?.text.trim() ??
        _selections[field.key] ??
        '';
  }

  void _submit() {
    final l10n = context.l10n;

    final result = <String, String>{};
    final errors = <String, String>{};

    for (final field in widget.fields) {
      final value = _value(field);

      result[field.key] = value;

      if (field.isDateTime) {
        final hasDate = _dates.containsKey(field.key);
        final hasTime = _times.containsKey(field.key);

        if (hasDate != hasTime) {
          errors[field.key] = l10n.planChooseBoth;
          continue;
        }
      }

      if (field.required && value.isEmpty) {
        errors[field.key] = l10n.planRequired;
        continue;
      }

      if (field.isTimeZone &&
          value.isNotEmpty &&
          supportedTimeZone(value) == null) {
        errors[field.key] = l10n.planInvalidTimeZone;
      }
    }

    DateTime? start;
    DateTime? end;

    for (final key in ['start', 'end']) {
      final value = result[key];

      if (value == null ||
          value.isEmpty ||
          errors.containsKey(key)) {
        continue;
      }

      try {
        final timestamp = parseProjectTimestamp(
          value,
          timeZone: _zone,
          allowDateOnly: false,
        );

        final instant = DateTime.parse(timestamp);

        if (key == 'start') {
          start = instant;
        } else {
          end = instant;
        }
      } on FormatException {
        errors[key] = l10n.planInvalidTime;
      }
    }

    if (start != null &&
        end != null &&
        !end.isAfter(start)) {
      errors['end'] = l10n.planEndAfterStart;
    }

    final from = _dates['effective_from'];
    final until = _dates['effective_until'];

    if (from != null &&
        until != null &&
        until.isBefore(from)) {
      errors['effective_until'] =
          l10n.planEndDateAfterStart;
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

  Widget _error(String key) {
    final error = _errors[key];

    if (error == null) {
      return const SizedBox.shrink();
    }

    return Padding(
      padding: const EdgeInsets.only(top: 6),
      child: Text(
        error,
        style: Theme.of(context).textTheme.bodySmall?.copyWith(
              color: Theme.of(context).colorScheme.error,
            ),
      ),
    );
  }

  Widget _zoneField(PlanningField field) {
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        AppTimeZoneInput(
          value: _selections[field.key] ?? widget.defaultZone,
          label: context.l10n.timeZone,
          required: field.required,
          onChanged: (value) {
            setState(() {
              _selections[field.key] = value;
              _errors.remove(field.key);
            });
          },
        ),
        _error(field.key),
      ],
    );
  }

  Widget _picker({
    required String keyName,
    required IconData icon,
    required String value,
    required String description,
    required VoidCallback onTap,
    required bool empty,
  }) {
    final theme = Theme.of(context);

    final night = theme.brightness == Brightness.dark;

    final background = night
        ? const Color(0xFF1B1D21)
        : const Color(0xFFFAFBFC);

    final border = night
        ? const Color(0xFF3A3D42)
        : const Color(0xFFDFE2E5);

    return Semantics(
      button: true,
      label: description,
      child: Material(
        color: background,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(14),
          side: BorderSide(color: border),
        ),
        clipBehavior: Clip.antiAlias,
        child: InkWell(
          key: ValueKey(keyName),
          onTap: onTap,
          child: ConstrainedBox(
            constraints: const BoxConstraints(
              minHeight: 50,
            ),
            child: Padding(
              padding: const EdgeInsets.symmetric(
                horizontal: 10,
                vertical: 10,
              ),
              child: Row(
                children: [
                  Icon(
                    icon,
                    size: 18,
                    color: theme.colorScheme.onSurfaceVariant,
                  ),
                  const SizedBox(width: 7),
                  Expanded(
                    child: Text(
                      value,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: TextStyle(
                        fontSize: 13,
                        fontWeight: FontWeight.w500,
                        color: empty
                            ? theme.colorScheme.onSurfaceVariant
                            : theme.colorScheme.onSurface,
                      ),
                    ),
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }

  Widget _datePicker(PlanningField field) {
    final l10n = context.l10n;

    final date = _dates[field.key];

    final value = date == null
        ? l10n.planChooseDate
        : DateFormat(
            l10n.planDatePattern,
            l10n.localeName,
          ).format(date);

    return _picker(
      keyName: 'plan-${field.key}-date',
      icon: Icons.calendar_today_outlined,
      value: value,
      description: '${field.label} ${l10n.planDate}',
      empty: date == null,
      onTap: () => _pickDate(field),
    );
  }

  Widget _timePicker(PlanningField field) {
    final l10n = context.l10n;

    final time = _times[field.key];

    return _picker(
      keyName: 'plan-${field.key}-time',
      icon: Icons.schedule_rounded,
      value: time == null
          ? l10n.planChooseTime
          : _clockText(time),
      description: '${field.label} ${l10n.planTime}',
      empty: time == null,
      onTap: () => _pickTime(field),
    );
  }

  Widget _dateTimeField(PlanningField field) {
    final hasValue = _dates.containsKey(field.key) ||
        _times.containsKey(field.key);

    final screenWidth = MediaQuery.sizeOf(context).width;

    final textScale =
        MediaQuery.textScalerOf(context).scale(13) / 13;

    final stackInputs = screenWidth < 360 || textScale > 1.25;

    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Row(
          children: [
            Expanded(
              child: Text(
                field.label,
                style: Theme.of(context)
                    .textTheme
                    .labelLarge
                    ?.copyWith(
                      fontWeight: FontWeight.w600,
                    ),
              ),
            ),
            if (!field.required && hasValue)
              TextButton(
                onPressed: () => _clear(field),
                child: Text(context.l10n.planClear),
              ),
          ],
        ),
        const SizedBox(height: 8),
        if (field.isDateTime && stackInputs)
          Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              _datePicker(field),
              const SizedBox(height: 8),
              _timePicker(field),
            ],
          )
        else if (field.isDateTime)
          Row(
            children: [
              Expanded(
                flex: 3,
                child: _datePicker(field),
              ),
              const SizedBox(width: 10),
              Expanded(
                flex: 2,
                child: _timePicker(field),
              ),
            ],
          )
        else if (field.isDate)
          _datePicker(field)
        else
          _timePicker(field),
        _error(field.key),
      ],
    );
  }

  Widget _field(PlanningField field) {
    if (field.isTimeZone) {
      return _zoneField(field);
    }

    if (field.isPicker) {
      return _dateTimeField(field);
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
            DropdownMenuItem<String>(
              value: option.key,
              child: Text(
                option.value,
                overflow: TextOverflow.ellipsis,
              ),
            ),
        ],
        onChanged: (value) {
          if (value == null) {
            return;
          }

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
    final screen = MediaQuery.sizeOf(context);

    final dialogWidth = screen.width < 520
        ? screen.width - 32
        : AppSize.dialogWidth;

    return Dialog(
      insetPadding: const EdgeInsets.symmetric(
        horizontal: 16,
        vertical: 24,
      ),
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(24),
      ),
      clipBehavior: Clip.antiAlias,
      child: SizedBox(
        width: dialogWidth,
        child: ConstrainedBox(
          constraints: BoxConstraints(
            maxHeight: screen.height * .9,
          ),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Padding(
                padding: const EdgeInsets.fromLTRB(
                  22,
                  22,
                  22,
                  14,
                ),
                child: Text(
                  widget.title,
                  style: Theme.of(context)
                      .textTheme
                      .titleLarge
                      ?.copyWith(
                        fontWeight: FontWeight.w700,
                      ),
                ),
              ),
              Flexible(
                child: SingleChildScrollView(
                  padding: const EdgeInsets.fromLTRB(
                    22,
                    0,
                    22,
                    8,
                  ),
                  child: Column(
                    mainAxisSize: MainAxisSize.min,
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      if (widget.message.trim().isNotEmpty) ...[
                        Text(widget.message),
                        const SizedBox(height: AppSpace.lg),
                      ],
                      for (final field in widget.fields) ...[
                        _field(field),
                        const SizedBox(height: AppSpace.md),
                      ],
                    ],
                  ),
                ),
              ),
              Padding(
                padding: const EdgeInsets.fromLTRB(
                  18,
                  12,
                  18,
                  18,
                ),
                child: Wrap(
                  alignment: WrapAlignment.end,
                  spacing: 10,
                  runSpacing: 8,
                  children: [
                    AppButton(
                      label: context.l10n.cancel,
                      variant: AppButtonVariant.secondary,
                      onPressed: () {
                        Navigator.of(context).pop();
                      },
                    ),
                    AppButton(
                      label: widget.confirmLabel,
                      onPressed: _submit,
                    ),
                  ],
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
