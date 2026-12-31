import 'package:finishline/design_system/localization/deep_localization.dart';
import 'package:flutter/material.dart';

import '../../core/configuration/time_zone_preferences.dart';
import '../../core/time/calendar_time.dart';

export '../../core/time/calendar_time.dart';
export 'time_zone_input.dart';

class AppDateInput extends StatefulWidget {
  const AppDateInput({
    super.key,
    required this.label,
    required this.initialValue,
    required this.onChanged,
    this.enabled = true,
    this.required = false,
    this.timeZone,
    this.calendarZone,
    this.endOfDay = false,
    this.allowDateOnly = true,
  });

  final String label;
  final String initialValue;
  final ValueChanged<String> onChanged;

  final bool enabled;
  final bool required;

  /// Null represents a calendar date rather than an exact instant.
  final String? timeZone;

  /// Determines today's date in the selected calendar time zone.
  final String? calendarZone;

  final bool endOfDay;
  final bool allowDateOnly;

  @override
  State<AppDateInput> createState() => _AppDateInputState();
}

class _AppDateInputState extends State<AppDateInput> {
  late final TextEditingController _text;
  late final FocusNode _focus;

  late String _raw;

  bool get _includesTime => widget.timeZone != null;

  @override
  void initState() {
    super.initState();

    _raw = widget.initialValue;

    _text = TextEditingController(text: _display(_raw));

    _focus = FocusNode()..addListener(_focusChanged);
  }

  @override
  void dispose() {
    _focus.removeListener(_focusChanged);
    _focus.dispose();
    _text.dispose();

    super.dispose();
  }

  String _display(String value) {
    if (value.trim().isEmpty) return '';

    if (_includesTime) {
      return projectDateDisplay(value, widget.timeZone!);
    }

    try {
      return calendarDateText(parseCalendarDate(value));
    } on FormatException {
      return value;
    }
  }

  void _focusChanged() {
    if (!_focus.hasFocus) {
      final normalized = _display(_raw);

      if (_text.text != normalized) {
        _text.value = TextEditingValue(
          text: normalized,
          selection: TextSelection.collapsed(offset: normalized.length),
        );
      }
    }
  }

  void _update(String value) {
    _raw = value;

    _text.value = TextEditingValue(
      text: value,
      selection: TextSelection.collapsed(offset: value.length),
    );

    widget.onChanged(value);
  }

  DateTime? _currentDate() {
    try {
      final value = _display(_raw).trim().split(RegExp(r'[ T]')).first;

      return parseCalendarDate(value);
    } on FormatException {
      return null;
    }
  }

  String? _currentClock() {
    if (!_includesTime) return null;

    try {
      final value = normalizeDateTimeText(_display(_raw));

      return RegExp(
        r'[ T](\d{2}:\d{2}(?::\d{2}(?:\.\d+)?)?)',
      ).firstMatch(value)?.group(1);
    } on FormatException {
      return null;
    }
  }

  Future<DateTime?> _pickDate() async {
    _focus.unfocus();

    final zone =
        supportedTimeZone(widget.timeZone ?? widget.calendarZone) ??
        TimeZoneScope.defaultOf(context);

    final today = calendarToday(zone);
    final current = _currentDate() ?? today;

    final selected = await showDatePicker(
      context: context,
      initialDate: DateTime(current.year, current.month, current.day),
      currentDate: DateTime(today.year, today.month, today.day),
      firstDate: DateTime(1),
      lastDate: DateTime(9999, 12, 31),
      helpText: widget.label,
    );

    if (!mounted || selected == null || !widget.enabled) {
      return null;
    }

    final clock = _currentClock();
    final date = calendarDateText(selected);

    _update(clock == null ? date : '$date $clock');

    return selected;
  }

  Future<void> _pickTime() async {
    _focus.unfocus();

    final date = _currentDate() ?? await _pickDate();

    if (!mounted || date == null || !widget.enabled) {
      return;
    }

    final clock = _currentClock();

    final initial = clock == null
        ? TimeOfDay(
            hour: widget.endOfDay ? 23 : 0,
            minute: widget.endOfDay ? 59 : 0,
          )
        : TimeOfDay(
            hour: int.parse(clock.substring(0, 2)),
            minute: int.parse(clock.substring(3, 5)),
          );

    final selected = await showTimePicker(
      context: context,
      initialTime: initial,
      helpText: context.l10n.deepChooseTime,
      builder: (context, child) {
        return MediaQuery(
          data: MediaQuery.of(context).copyWith(alwaysUse24HourFormat: true),
          child: child!,
        );
      },
    );

    if (!mounted || selected == null || !widget.enabled) {
      return;
    }

    final hour = selected.hour.toString().padLeft(2, '0');
    final minute = selected.minute.toString().padLeft(2, '0');

    _update('${calendarDateText(date)} $hour:$minute');
  }

  String? _validate() {
    final text = _raw.trim();

    if (text.isEmpty) {
      return widget.required ? context.l10n.deepFieldRequired(widget.label) : null;
    }

    try {
      if (_includesTime) {
        parseProjectTimestamp(
          text,
          timeZone: widget.timeZone!,
          endOfDay: widget.endOfDay,
          allowDateOnly: widget.allowDateOnly,
        );
      } else {
        parseCalendarDate(text);
      }

      return null;
    } on FormatException catch (error) {
      return context.l10n.deepTerm(error.message);
    }
  }

  String? get _helper {
    if (!_includesTime) return null;

    if (!widget.allowDateOnly) {
      return context.l10n.deepChooseADateAndTime;
    }

    return widget.endOfDay
        ? context.l10n.deepDateOnlyMeansEndOfDay
        : context.l10n.deepDateOnlyMeansStartOfDay;
  }

  @override
  Widget build(BuildContext context) {
    return TextFormField(
      controller: _text,
      focusNode: _focus,
      enabled: widget.enabled,
      keyboardType: _includesTime ? TextInputType.text : TextInputType.datetime,
      decoration: InputDecoration(
        labelText: widget.label,
        hintText: _includesTime ? 'YYYY-MM-DD HH:mm' : 'YYYY-MM-DD',
        helperText: _helper,
        suffixIcon: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            IconButton(
              tooltip: context.l10n.deepChooseDate,
              icon: const Icon(Icons.calendar_month_outlined),
              onPressed: widget.enabled ? _pickDate : null,
            ),

            if (_includesTime)
              IconButton(
                tooltip: context.l10n.deepChooseTime,
                icon: const Icon(Icons.schedule_outlined),
                onPressed: widget.enabled ? _pickTime : null,
              ),
          ],
        ),
      ),
      onChanged: (value) {
        _raw = value;
        widget.onChanged(value);
      },
      validator: (_) => _validate(),
    );
  }
}
