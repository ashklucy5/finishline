typedef ExecutionMap = Map<String, Object?>;

abstract final class ExecutionLimits {
  static const int pageSize = 50;
  static const int historyLimit = 100;
  static const int maximumMinutes = 5256000;
  static const int maximumInsightDays = 90;

  static const Duration heartbeat = Duration(seconds: 30);
  static const Duration displayRefresh = Duration(seconds: 1);
}

ExecutionMap executionObject(Object? value) {
  if (value is! Map) {
    throw const FormatException('Expected an execution record.');
  }

  return Map<String, Object?>.unmodifiable(Map<String, Object?>.from(value));
}

List<ExecutionMap> executionObjects(Object? value) {
  if (value is! List) {
    throw const FormatException('Expected an execution collection.');
  }

  return List.unmodifiable(value.map(executionObject));
}

extension ExecutionValues on ExecutionMap {
  String text(String key) {
    final value = this[key];

    if (value is! String) {
      throw FormatException('Invalid execution field: $key');
    }

    return value;
  }

  String? optionalText(String key) {
    return this[key] == null ? null : text(key);
  }

  int number(String key) {
    final value = this[key];

    if (value is! int) {
      throw FormatException('Invalid execution number: $key');
    }

    return value;
  }

  int? optionalNumber(String key) {
    return this[key] == null ? null : number(key);
  }

  bool flag(String key) {
    final value = this[key];

    if (value is! bool) {
      throw FormatException('Invalid execution flag: $key');
    }

    return value;
  }

  ExecutionMap object(String key) {
    return executionObject(this[key]);
  }

  ExecutionMap? optionalObject(String key) {
    final value = this[key];

    return value == null ? null : executionObject(value);
  }

  List<ExecutionMap> rows(String key) {
    final value = this[key];

    if (value == null) {
      return const [];
    }

    return executionObjects(value);
  }

  DateTime instant(String key) {
    final value = DateTime.tryParse(text(key));

    if (value == null) {
      throw FormatException('Invalid execution timestamp: $key');
    }

    return value.toUtc();
  }

  DateTime? optionalInstant(String key) {
    return this[key] == null ? null : instant(key);
  }

  ExecutionMap get identity => {
    'id': text('id'),
    'revision': number('revision'),
  };
}

enum FocusSessionStatus {
  running,
  paused,
  ended,
  interrupted;

  bool get active => this == running || this == paused;

  static FocusSessionStatus parse(String value) {
    return switch (value) {
      'running' => running,
      'paused' => paused,
      'ended' => ended,
      'interrupted' => interrupted,
      _ => throw FormatException('Unsupported focus status: $value'),
    };
  }
}

class FocusSession {
  FocusSession.fromJson(ExecutionMap value)
    : id = value.text('id'),
      taskId = value.text('task_id'),
      commitmentId = value.optionalText('commitment_id'),
      revision = value.number('revision'),
      status = FocusSessionStatus.parse(value.text('status')),
      activeMillis = value.number('active_ms'),
      plannedMinutes = value.optionalNumber('planned_minutes'),
      startedAt = value.instant('started_at'),
      observedAt = value.instant('observed_at'),
      endedAt = value.optionalInstant('ended_at'),
      leaseExpires = value.optionalInstant('lease_expires'),
      leaseToken = value.optionalText('lease_token') {
    if (id.isEmpty ||
        taskId.isEmpty ||
        revision < 1 ||
        activeMillis < 0 ||
        (plannedMinutes != null && plannedMinutes! < 1) ||
        observedAt.isBefore(startedAt)) {
      throw const FormatException('Invalid focus session evidence.');
    }

    if (status.active && leaseExpires == null) {
      throw const FormatException(
        'Active focus session is missing its lease expiry.',
      );
    }

    if (!status.active && endedAt == null) {
      throw const FormatException(
        'Closed focus session is missing its end time.',
      );
    }
  }

  final String id;
  final String taskId;
  final String? commitmentId;

  final int revision;
  final FocusSessionStatus status;

  final int activeMillis;
  final int? plannedMinutes;

  final DateTime startedAt;
  final DateTime observedAt;
  final DateTime? endedAt;

  final DateTime? leaseExpires;
  final String? leaseToken;

  Duration get recordedEffort => Duration(milliseconds: activeMillis);

  Duration displayEffort({
    required Duration sinceObservation,
    required bool foreground,
    required bool ownsLease,
  }) {
    if (status != FocusSessionStatus.running ||
        !foreground ||
        !ownsLease ||
        sinceObservation.isNegative) {
      return recordedEffort;
    }

    final expiry = leaseExpires;

    if (expiry == null) {
      return recordedEffort;
    }

    final allowance = expiry.difference(observedAt);

    if (allowance <= Duration.zero) {
      return recordedEffort;
    }

    final elapsed = sinceObservation > allowance ? allowance : sinceObservation;

    return recordedEffort + elapsed;
  }
}

String executionClock(Duration duration) {
  final totalSeconds = duration.inSeconds < 0 ? 0 : duration.inSeconds;

  final hours = totalSeconds ~/ 3600;
  final minutes = (totalSeconds ~/ 60) % 60;
  final seconds = totalSeconds % 60;

  String two(int value) {
    return value.toString().padLeft(2, '0');
  }

  if (hours > 0) {
    return '${two(hours)}:${two(minutes)}:${two(seconds)}';
  }

  return '${two(minutes)}:${two(seconds)}';
}

String executionDuration(int milliseconds) {
  if (milliseconds < 0) {
    throw const FormatException('Execution duration cannot be negative.');
  }

  final duration = Duration(milliseconds: milliseconds);

  final hours = duration.inHours;
  final minutes = duration.inMinutes % 60;

  if (hours > 0) {
    return '$hours h $minutes min';
  }

  if (duration.inMinutes > 0) {
    return '${duration.inMinutes} min';
  }

  return '${duration.inSeconds} sec';
}

String executionTimestamp(DateTime value) {
  final local = value.toLocal();

  String two(int number) {
    return number.toString().padLeft(2, '0');
  }

  return '${local.year}-${two(local.month)}-'
      '${two(local.day)} · '
      '${two(local.hour)}:${two(local.minute)}';
}

String executionLabel(String value) {
  if (value.isEmpty) {
    return 'Unknown';
  }

  final normalized = value.replaceAll('_', ' ');

  return normalized[0].toUpperCase() + normalized.substring(1);
}

int? optionalExecutionMinutes(String? input, {int minimum = 0}) {
  final text = input?.trim() ?? '';

  if (text.isEmpty) {
    return null;
  }

  final value = int.tryParse(text);

  if (value == null ||
      value < minimum ||
      value > ExecutionLimits.maximumMinutes) {
    throw FormatException(
      'Enter minutes between $minimum and '
      '${ExecutionLimits.maximumMinutes}.',
    );
  }

  return value;
}

int? executionQuietMinute(String? input) {
  final text = input?.trim() ?? '';

  if (text.isEmpty) {
    return null;
  }

  final match = RegExp(r'^(\d{2}):(\d{2})$').firstMatch(text);

  if (match == null) {
    throw const FormatException('Use HH:mm for quiet hours.');
  }

  final hours = int.parse(match.group(1)!);
  final minutes = int.parse(match.group(2)!);

  if (hours > 23 || minutes > 59) {
    throw const FormatException('Quiet hours contain an invalid time.');
  }

  return hours * 60 + minutes;
}

String executionExplicitInstant(String input) {
  final value = input.trim();

  final match = RegExp(
    r'^(\d{4})-(\d{2})-(\d{2})T'
    r'(\d{2}):(\d{2}):(\d{2})'
    r'(?:\.\d{1,9})?(Z|[+-]\d{2}:\d{2})$',
  ).firstMatch(value);

  if (match == null) {
    throw const FormatException('Use RFC3339 with an explicit UTC offset.');
  }

  final year = int.parse(match.group(1)!);
  final month = int.parse(match.group(2)!);
  final day = int.parse(match.group(3)!);
  final hour = int.parse(match.group(4)!);
  final minute = int.parse(match.group(5)!);
  final second = int.parse(match.group(6)!);

  final calendar = DateTime.utc(year, month, day);

  if (year < 1970 ||
      calendar.year != year ||
      calendar.month != month ||
      calendar.day != day ||
      hour > 23 ||
      minute > 59 ||
      second > 59) {
    throw const FormatException('The supplied date or time is invalid.');
  }

  final offset = match.group(7)!;

  if (offset != 'Z') {
    final offsetHours = int.parse(offset.substring(1, 3));

    final offsetMinutes = int.parse(offset.substring(4, 6));

    if (offsetHours > 23 || offsetMinutes > 59) {
      throw const FormatException('The supplied UTC offset is invalid.');
    }
  }

  final parsed = DateTime.tryParse(value);

  if (parsed == null || parsed.isBefore(DateTime.utc(1970))) {
    throw const FormatException('Invalid execution timestamp.');
  }

  return value;
}

const executionOutcomes = {
  'progressed': 'Progress made',
  'blocked': 'Blocked',
  'finished_work': 'Work finished',
  'abandoned': 'Abandoned',
  'interrupted': 'Interrupted',
};

const accountabilityDecisions = {
  'continue': 'Continue',
  'reduce_scope': 'Reduce scope',
  'renegotiate': 'Renegotiate',
  'defer': 'Defer',
  'cancel': 'Cancel',
  'revise_plan': 'Revise plan',
};

class ExecutionTaskQuery {
  const ExecutionTaskQuery({required this.status, this.page = 0});

  final String status;
  final int page;

  @override
  bool operator ==(Object other) {
    return other is ExecutionTaskQuery &&
        other.status == status &&
        other.page == page;
  }

  @override
  int get hashCode => Object.hash(status, page);
}

class InsightsQuery {
  const InsightsQuery({
    required this.from,
    required this.until,
    required this.zone,
    this.projectId,
  });

  final String from;
  final String until;
  final String zone;
  final String? projectId;

  ExecutionMap get parameters => {
    'from': from,
    'until': until,
    'timezone': zone,
    'project_id': ?projectId,
  };

  @override
  bool operator ==(Object other) {
    return other is InsightsQuery &&
        other.from == from &&
        other.until == until &&
        other.zone == zone &&
        other.projectId == projectId;
  }

  @override
  int get hashCode => Object.hash(from, until, zone, projectId);
}
