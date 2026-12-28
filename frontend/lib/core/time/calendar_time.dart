import 'package:timezone/data/latest_all.dart' as data;
import 'package:timezone/timezone.dart' as tz;

bool _initialized = false;

void initializeCalendarTime() {
  if (_initialized) return;

  data.initializeTimeZones();
  _initialized = true;
}

tz.Location projectLocation(String value) {
  initializeCalendarTime();

  final name = value.trim();

  if (name.isEmpty || name == 'Local') {
    throw const FormatException('Select a time zone.');
  }

  try {
    return tz.getLocation(name == 'UTC' ? 'Etc/UTC' : name);
  } on tz.LocationNotFoundException {
    throw const FormatException('Select a supported time zone.');
  }
}

List<String> availableTimeZones() {
  initializeCalendarTime();

  final names =
      tz.timeZoneDatabase.locations.keys
          .where((name) => name != 'UTC' && name != 'Local')
          .toList()
        ..sort();

  return List.unmodifiable(['UTC', ...names]);
}

String _two(int value) => value.toString().padLeft(2, '0');

String calendarDateText(DateTime value) {
  final year = value.year.toString().padLeft(4, '0');

  return '$year-${_two(value.month)}-${_two(value.day)}';
}

DateTime parseCalendarDate(String value) {
  final match = RegExp(
    r'^(\d{4})[-/](\d{1,2})[-/](\d{1,2})$',
  ).firstMatch(value.trim());

  if (match == null) {
    throw const FormatException('Enter a date in year-month-day order.');
  }

  final year = int.parse(match.group(1)!);
  final month = int.parse(match.group(2)!);
  final day = int.parse(match.group(3)!);

  if (year < 1 ||
      year > 9999 ||
      month < 1 ||
      month > 12 ||
      day < 1 ||
      day > 31) {
    throw const FormatException('Enter a valid calendar date.');
  }

  final parsed = DateTime.utc(year, month, day);

  if (parsed.year != year || parsed.month != month || parsed.day != day) {
    throw const FormatException('This calendar date does not exist.');
  }

  return parsed;
}

String calendarInstantDate(String value) {
  final text = value.trim();

  final match = RegExp(
    r'^(\d{4}-\d{2}-\d{2})T00:00:00(?:\.0+)?Z$',
  ).firstMatch(text);

  final date = match?.group(1) ?? text;

  try {
    return calendarDateText(parseCalendarDate(date));
  } on FormatException {
    return value;
  }
}

/// Go stores project and goal calendar dates at UTC midnight.
/// Do not shift these dates according to the selected time zone.
String parseCalendarInstant(String value) {
  final date = parseCalendarDate(calendarInstantDate(value));

  return '${calendarDateText(date)}T00:00:00Z';
}

String formatUtcOffset(Duration offset) {
  final sign = offset.isNegative ? '-' : '+';
  final minutes = offset.inMinutes.abs();

  return 'UTC$sign${_two(minutes ~/ 60)}:${_two(minutes % 60)}';
}

String timeZoneOffsetLabel(String name) {
  final location = projectLocation(name);
  final now = tz.TZDateTime.now(location);

  return formatUtcOffset(now.timeZoneOffset);
}

typedef _DateTimeParts = ({String date, String? clock, String? offset});

_DateTimeParts _parseDateTimeParts(String value) {
  final match = RegExp(
    r'^(\d{4}[-/]\d{1,2}[-/]\d{1,2})'
    r'(?:[ T]+(\d{1,2}):(\d{1,2})'
    r'(?::(\d{1,2})(\.\d{1,9})?)?'
    r'(Z|[+-]\d{2}:\d{2})?)?$',
  ).firstMatch(value.trim());

  if (match == null) {
    throw const FormatException(
      'Enter a date, optionally followed by a time such as 09:30.',
    );
  }

  final date = calendarDateText(parseCalendarDate(match.group(1)!));

  if (match.group(2) == null) {
    return (date: date, clock: null, offset: null);
  }

  final hour = int.parse(match.group(2)!);
  final minute = int.parse(match.group(3)!);
  final second = int.parse(match.group(4) ?? '0');
  final fraction = match.group(5) ?? '';
  final offset = match.group(6);

  if (hour > 23 || minute > 59 || second > 59) {
    throw const FormatException('Enter a valid time.');
  }

  if (offset != null && offset != 'Z') {
    final offsetHour = int.parse(offset.substring(1, 3));
    final offsetMinute = int.parse(offset.substring(4, 6));

    if (offsetHour > 23 || offsetMinute > 59) {
      throw const FormatException('The time offset is invalid.');
    }
  }

  return (
    date: date,
    clock: '${_two(hour)}:${_two(minute)}:${_two(second)}$fraction',
    offset: offset,
  );
}

String _friendlyClock(String value) {
  if (value.length == 8 && value.endsWith(':00')) {
    return value.substring(0, 5);
  }

  return value;
}

String normalizeDateTimeText(String value) {
  final parts = _parseDateTimeParts(value);

  if (parts.clock == null) {
    return parts.date;
  }

  return '${parts.date} '
      '${_friendlyClock(parts.clock!)}'
      '${parts.offset ?? ''}';
}

String parseProjectTimestamp(
  String value, {
  required String timeZone,
  bool endOfDay = false,
  bool allowDateOnly = true,
}) {
  final location = projectLocation(timeZone);
  final parts = _parseDateTimeParts(value);

  if (parts.clock == null && !allowDateOnly) {
    throw const FormatException('Choose a specific time.');
  }

  final clock = parts.clock ?? (endOfDay ? '23:59:59' : '00:00:00');

  if (parts.offset != null) {
    final result = '${parts.date}T$clock${parts.offset}';
    final parsed = DateTime.tryParse(result);

    if (parsed == null || parsed.year < 1 || parsed.year > 9999) {
      throw const FormatException('The selected date and time are invalid.');
    }

    return _utcInstantText(
      parsed.toUtc(),
      clock.length > 8 ? clock.substring(8) : '',
    );
  }

  // Find UTC instants that represent this exact local wall-clock time.
  // A daylight-saving transition can produce zero or two valid instants.
  final wall = DateTime.parse('${parts.date}T${clock.substring(0, 8)}Z');

  final offsets = {for (final zone in location.zones) zone.offset};

  final candidates = <DateTime>{};

  for (final offset in offsets) {
    final candidate = wall.subtract(offset);

    if (location.timeZone(candidate.millisecondsSinceEpoch).offset == offset) {
      candidates.add(candidate);
    }
  }

  if (candidates.isEmpty) {
    throw const FormatException(
      'This time does not exist because the clocks change. '
      'Choose another time.',
    );
  }

  if (candidates.length != 1) {
    throw const FormatException(
      'This time occurs twice because the clocks change. '
      'Choose another time or provide an explicit offset.',
    );
  }

  final instant = candidates.single;

  if (instant.year < 1 || instant.year > 9999) {
    throw const FormatException(
      'The selected time is outside the supported range.',
    );
  }

  final fraction = clock.length > 8 ? clock.substring(8) : '';

  return _utcInstantText(instant, fraction);
}

String projectDateDisplay(String value, String timeZone) {
  if (value.trim().isEmpty) return '';

  try {
    final parts = _parseDateTimeParts(value);

    if (parts.offset == null || parts.clock == null) {
      return normalizeDateTimeText(value);
    }

    final instant = DateTime.parse(
      '${parts.date}T${parts.clock}${parts.offset}',
    );

    final local = tz.TZDateTime.from(instant, projectLocation(timeZone));

    final micros = local.millisecond * 1000 + local.microsecond;

    final fraction = micros == 0
        ? ''
        : '.${micros.toString().padLeft(6, '0').replaceFirst(RegExp(r'0+$'), '')}';

    final clock =
        '${_two(local.hour)}:'
        '${_two(local.minute)}:'
        '${_two(local.second)}$fraction';

    return '${calendarDateText(local)} ${_friendlyClock(clock)}';
  } on FormatException {
    return value;
  }
}

String _utcInstantText(DateTime instant, String fraction) {
  return instant.toUtc().toIso8601String().replaceFirst(
    RegExp(r'\.\d+Z$'),
    '${fraction}Z',
  );
}

/// A calendar date, not an instant to be converted again by the caller.
DateTime calendarToday(String zone) {
  final now = tz.TZDateTime.now(projectLocation(zone));
  return DateTime.utc(now.year, now.month, now.day);
}
