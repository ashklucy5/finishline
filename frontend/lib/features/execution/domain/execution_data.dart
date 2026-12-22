import 'package:flutter/foundation.dart';

typedef ExecutionMap = Map<String, Object?>;

ExecutionMap readExecutionMap(Object? value) {
  if (value is! Map) {
    throw const FormatException('Expected an execution record.');
  }

  return Map<String, Object?>.unmodifiable(
    Map<String, Object?>.from(value),
  );
}

List<ExecutionMap> readExecutionRows(Object? value) {
  if (value is! List) {
    throw const FormatException('Expected execution records.');
  }

  return List.unmodifiable(value.map(readExecutionMap));
}

extension ExecutionFields on ExecutionMap {
  String text(String key) {
    final value = this[key];

    if (value is! String) {
      throw FormatException('Invalid execution field: $key');
    }

    return value;
  }

  String? optionalText(String key) =>
      this[key] == null ? null : text(key);

  int number(String key) {
    final value = this[key];

    if (value is! int) {
      throw FormatException('Invalid execution number: $key');
    }

    return value;
  }

  int? optionalNumber(String key) =>
      this[key] == null ? null : number(key);

  bool flag(String key) {
    final value = this[key];

    if (value is! bool) {
      throw FormatException('Invalid execution flag: $key');
    }

    return value;
  }

  ExecutionMap object(String key) =>
      readExecutionMap(this[key]);

  ExecutionMap? optionalObject(String key) =>
      this[key] == null ? null : object(key);

  List<ExecutionMap> rows(String key) =>
      readExecutionRows(this[key]);

  DateTime time(String key) =>
      DateTime.parse(text(key)).toUtc();

  DateTime? optionalTime(String key) =>
      this[key] == null ? null : time(key);
}

abstract final class ExecutionLimits {
  static const heartbeat = Duration(seconds: 30);

  static const displayRefresh = Duration(seconds: 1);

  static const readPageSize = 50;

  static const sessionHistorySize = 100;

  static const maxEffortMinutes = 5256000;
}

@immutable
class FocusSessionRecord {
  FocusSessionRecord.fromJson(ExecutionMap value)
    : id = value.text('id'),
      taskId = value.text('task_id'),
      commitmentId = value.optionalText('commitment_id'),
      status = value.text('status'),
      revision = value.number('revision'),
      activeMillis = value.number('active_ms'),
      plannedMinutes = value.optionalNumber('planned_minutes'),
      observedAt = value.time('observed_at'),
      startedAt = value.time('started_at'),
      endedAt = value.optionalTime('ended_at'),
      leaseExpires = value.optionalTime('lease_expires'),
      leaseToken = value.optionalText('lease_token') {
    if (revision < 1 ||
        activeMillis < 0 ||
        !const {
          'running',
          'paused',
          'ended',
          'interrupted',
        }.contains(status)) {
      throw const FormatException('Invalid focus session.');
    }
  }

  final String id;

  final String taskId;

  final String? commitmentId;

  final String status;

  final int revision;

  final int activeMillis;

  final int? plannedMinutes;

  final DateTime observedAt;

  final DateTime startedAt;

  final DateTime? endedAt;

  final DateTime? leaseExpires;

  final String? leaseToken;

  bool get running => status == 'running';

  bool get paused => status == 'paused';

  bool get active => running || paused;

  int displayMillis(Duration elapsed, {required bool owned}) {
    final expiry = leaseExpires;

    if (!running || !owned || expiry == null) {
      return activeMillis;
    }

    final allowance = expiry
        .difference(observedAt)
        .inMilliseconds;

    if (allowance <= 0) {
      return activeMillis;
    }

    return activeMillis +
        elapsed.inMilliseconds.clamp(0, allowance).toInt();
  }
}

String executionClock(int milliseconds) {
  final duration = Duration(milliseconds: milliseconds);

  String two(int number) =>
      number.toString().padLeft(2, '0');

  return '${two(duration.inHours)}:'
      '${two(duration.inMinutes.remainder(60))}:'
      '${two(duration.inSeconds.remainder(60))}';
}

String executionLabel(String value) {
  if (value.isEmpty) {
    return 'Unknown';
  }

  final normalized = value.replaceAll('_', ' ');

  return '${normalized[0].toUpperCase()}'
      '${normalized.substring(1)}';
}

String executionDateTime(DateTime value) {
  final local = value.toLocal();

  String two(int number) =>
      number.toString().padLeft(2, '0');

  return '${local.year}-${two(local.month)}-${two(local.day)} '
      '${two(local.hour)}:${two(local.minute)}';
}

int? executionMinutes(String? value, {int minimum = 0}) {
  if (value == null || value.trim().isEmpty) {
    return null;
  }

  final parsed = int.tryParse(value.trim());

  if (parsed == null ||
      parsed < minimum ||
      parsed > ExecutionLimits.maxEffortMinutes) {
    throw const FormatException('Invalid effort duration.');
  }

  return parsed;
}

int? executionQuietMinute(String? value) {
  if (value == null || value.trim().isEmpty) {
    return null;
  }

  final match = RegExp(r'^(\d{2}):(\d{2})$')
      .firstMatch(value.trim());

  if (match == null) {
    throw const FormatException(
      'Quiet hours must use HH:mm.',
    );
  }

  final hour = int.parse(match.group(1)!);
  final minute = int.parse(match.group(2)!);

  if (hour > 23 || minute > 59) {
    throw const FormatException('Invalid quiet-hour time.');
  }

  return hour * 60 + minute;
}

DateTime executionInstant(String value) {
  final trimmed = value.trim();

  if (!RegExp(r'(Z|[+-]\d{2}:\d{2})$')
      .hasMatch(trimmed)) {
    throw const FormatException(
      'Supply an RFC3339 timestamp with an explicit offset.',
    );
  }

  final parsed = DateTime.tryParse(trimmed);

  if (parsed == null) {
    throw const FormatException('Invalid timestamp.');
  }

  return parsed.toUtc();
}
