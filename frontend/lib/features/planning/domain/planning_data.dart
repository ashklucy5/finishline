typedef PlanningMap = Map<String, Object?>;

PlanningMap readPlanningMap(Object? value) {
  if (value is! Map) {
    throw const FormatException('Expected a planning object');
  }

  return Map<String, Object?>.from(value);
}

extension PlanningFields on PlanningMap {
  String text(String key) {
    final value = this[key];

    if (value is! String) {
      throw FormatException('Invalid planning field: $key');
    }

    return value;
  }

  String? optionalText(String key) {
    final value = this[key];

    if (value == null) {
      return null;
    }

    return text(key);
  }

  int number(String key) {
    final value = this[key];

    if (value is! int) {
      throw FormatException('Invalid planning number: $key');
    }

    return value;
  }

  bool flag(String key) {
    final value = this[key];

    if (value is! bool) {
      throw FormatException('Invalid planning flag: $key');
    }

    return value;
  }

  PlanningMap object(String key) {
    return readPlanningMap(this[key]);
  }

  PlanningMap? optionalObject(String key) {
    final value = this[key];

    return value == null ? null : readPlanningMap(value);
  }

  List<PlanningMap> rows(String key) {
    final value = this[key];

    if (value is! List) {
      throw FormatException('Invalid planning collection: $key');
    }

    return List.unmodifiable(value.map(readPlanningMap));
  }
}

String planningDuration(int milliseconds) {
  final negative = milliseconds < 0;
  final minutes = milliseconds.abs() ~/ Duration.millisecondsPerMinute;

  final hours = minutes ~/ Duration.minutesPerHour;
  final remainder = minutes % Duration.minutesPerHour;

  final value = switch ((hours, remainder)) {
    (0, _) => '$remainder min',
    (_, 0) => '$hours h',
    _ => '$hours h $remainder min',
  };

  return negative ? '−$value' : value;
}

String planningIntervalLabel(PlanningMap? interval) {
  if (interval == null) {
    return 'Not allocated';
  }

  return '${interval.text('start_label')} – '
      '${interval.text('end_label')}';
}

String planningReason(String value) {
  return switch (value) {
    'scheduled' => 'Allocated',
    'explicit_commitment' => 'Already committed',
    'task_completed' => 'Completed',
    'task_cancelled' => 'Cancelled',
    'task_on_hold' => 'On hold',
    'remaining_effort_unknown' => 'Remaining effort unknown',
    'required_preparation_pending' => 'Preparation required',
    'missing_estimate' => 'Estimate required',
    'dependency_blocked' => 'Blocked by dependencies',
    'focus_limit_exceeded' => 'Exceeds focus duration limit',
    'insufficient_space_for_buffer_or_break' =>
      'Insufficient preparation or recovery time',
    'no_capacity' => 'Insufficient capacity',
    'priority-v1' => 'Priority first',
    'deadline-first-v1' => 'Deadline first',
    'affected-first-v1' => 'Affected work first',
    _ => value.replaceAll('_', ' '),
  };
}

const planningWeekdays = [
  'Sunday',
  'Monday',
  'Tuesday',
  'Wednesday',
  'Thursday',
  'Friday',
  'Saturday',
];

const planningBlockKinds = {
  'external_commitment': 'Appointment',
  'protected_time': 'Protected time',
  'break': 'Break',
  'unavailable': 'Unavailable',
};

class PlanningPreferences {
  const PlanningPreferences({
    this.start = '',
    this.maxFocusMinutes = 0,
    this.bufferBeforeMinutes = 0,
    this.breakAfterMinutes = 0,
  });

  final String start;
  final int maxFocusMinutes;
  final int bufferBeforeMinutes;
  final int breakAfterMinutes;

  PlanningMap toJson() => {
    'start': start,
    'max_focus_minutes': maxFocusMinutes,
    'buffer_before_minutes': bufferBeforeMinutes,
    'break_after_minutes': breakAfterMinutes,
  };

  factory PlanningPreferences.fromFields(Map<String, String> fields) {
    int readMinutes(String key) {
      final value = int.tryParse(fields[key] ?? '');

      if (value == null || value < 0 || value > 1440) {
        throw const FormatException(
          'Planning durations must be between 0 and 1440 minutes',
        );
      }

      return value;
    }

    return PlanningPreferences(
      start: fields['start']?.trim() ?? '',
      maxFocusMinutes: readMinutes('max_focus_minutes'),
      bufferBeforeMinutes: readMinutes('buffer_before_minutes'),
      breakAfterMinutes: readMinutes('break_after_minutes'),
    );
  }
}
