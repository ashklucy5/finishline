import 'package:flutter/foundation.dart';

abstract final class TodayPolicy {
  static const int projectLimit = 20;
  static const int horizonDays = 14;
  static const int lookbackDays = 30;

  static const int commitmentLimit = 200;
  static const int visibleCommitments = 8;

  static const int goalLimit = 6;
  static const int metricLimit = 20;
  static const int visibleMetrics = 2;

  static const int visibleFindings = 2;
  static const int inspectorRows = 20;

  static const Duration staleAfter = Duration(minutes: 5);
  static const Duration freshnessInterval = Duration(minutes: 1);
}

@immutable
final class TodayEvidence {
  const TodayEvidence._(this.values);

  final Map<String, Object?> values;

  factory TodayEvidence.from(Object? value) {
    if (value is! Map) {
      throw const FormatException('Expected a native evidence object.');
    }

    final result = <String, Object?>{};

    for (final entry in value.entries) {
      if (entry.key is! String) {
        throw const FormatException('Invalid native evidence key.');
      }

      result[entry.key as String] = entry.value;
    }

    return TodayEvidence._(Map.unmodifiable(result));
  }

  Object? operator [](String key) => values[key];

  String? text(String key) {
    final value = values[key];

    return value is String && value.trim().isNotEmpty ? value : null;
  }

  int? integer(String key) {
    final value = values[key];

    return value is int ? value : null;
  }

  int? count(String key) {
    final value = integer(key);

    return value != null && value >= 0 ? value : null;
  }

  num? number(String key) {
    final value = values[key];

    return value is num && value.isFinite ? value : null;
  }

  bool? flag(String key) {
    final value = values[key];

    return value is bool ? value : null;
  }

  DateTime? instant(String key) {
    final value = text(key);

    return value == null ? null : DateTime.tryParse(value);
  }

  TodayEvidence? object(String key) {
    final value = values[key];

    if (value == null) {
      return null;
    }

    return TodayEvidence.from(value);
  }

  String requireText(String key) {
    final value = text(key);

    if (value == null) {
      throw FormatException('Missing native text field: $key');
    }

    return value;
  }

  int requireCount(String key) {
    final value = count(key);

    if (value == null) {
      throw FormatException('Invalid native count: $key');
    }

    return value;
  }

  DateTime requireInstant(String key) {
    final value = instant(key);

    if (value == null || !value.isUtc) {
      throw FormatException('Invalid native timestamp: $key');
    }

    return value;
  }

  TodayEvidence requireObject(String key) {
    final value = object(key);

    if (value == null) {
      throw FormatException('Missing native evidence object: $key');
    }

    return value;
  }

  bool requireFlag(String key) {
    final value = flag(key);

    if (value == null) {
      throw FormatException('Invalid native boolean: $key');
    }

    return value;
  }

  List<TodayEvidence> records(String key) {
    return decodeList(values[key]);
  }

  List<String> strings(String key) {
    final value = values[key];

    if (value == null) {
      return const [];
    }

    if (value is! List || value.any((item) => item is! String)) {
      throw FormatException('Invalid native text list: $key');
    }

    return List<String>.unmodifiable(value.cast<String>());
  }

  static List<TodayEvidence> decodeList(Object? value) {
    if (value is! List) {
      throw const FormatException('Expected a native evidence list.');
    }

    return List<TodayEvidence>.unmodifiable(value.map(TodayEvidence.from));
  }
}

@immutable
final class TodaySectionResult<T> {
  const TodaySectionResult.available(this.value) : error = null;

  const TodaySectionResult.unavailable(this.error) : value = null;

  final T? value;
  final String? error;

  bool get available => value != null;
}

@immutable
final class TodayProject {
  TodayProject(this.evidence) {
    evidence.requireText('project_id');
    evidence.requireText('title');
    evidence.requireText('state');
    evidence.requireText('status');
    evidence.requireText('action_state');
    evidence.requireText('target_assessment');
    evidence.requireCount('project_revision');
    evidence.requireCount('graph_revision');
    evidence.requireFlag('workload_complete');

    for (final field in const [
      'open',
      'completed',
      'cancelled',
      'on_hold',
      'graph_eligible',
      'start_blocked',
      'finish_blocked',
      'timing_unverified',
      'unknown_effort_tasks',
      'container_tasks',
      'known_leaf_minutes',
      'omitted_findings',
    ]) {
      evidence.requireCount(field);
    }

    final action = recommendation;

    if (action != null) {
      action.requireText('task_id');
      action.requireText('title');
      action.requireText('instruction');
    }

    for (final finding in findings) {
      finding.requireText('rule_id');
      finding.requireText('explanation');
    }

    evidence.requireObject('outcomes');
  }

  final TodayEvidence evidence;

  String get id => evidence.requireText('project_id');

  String get title => evidence.requireText('title');

  String get state => evidence.requireText('state');

  String get status => evidence.requireText('status');

  int get graphRevision => evidence.requireCount('graph_revision');

  bool get workloadComplete => evidence.requireFlag('workload_complete');

  TodayEvidence? get recommendation {
    return evidence.object('next_action');
  }

  List<TodayEvidence> get findings {
    return evidence.records('findings');
  }
}

@immutable
final class TodayDashboard {
  TodayDashboard(this.evidence)
    : projects = List.unmodifiable(
        evidence.records('projects').map(TodayProject.new),
      ) {
    evidence.requireInstant('as_of');
    evidence.requireInstant('capacity_through');
    evidence.requireInstant('lookback_start');
    evidence.requireCount('rules_version');
    evidence.requireCount('total_projects');
    evidence.requireCount('omitted_projects');
    evidence.requireCount('inbox');

    if (!capacityThrough.isAfter(asOf) || lookbackStart.isAfter(asOf)) {
      throw const FormatException('Invalid dashboard evidence window.');
    }

    if (totalProjects != projects.length + omittedProjects) {
      throw const FormatException('Inconsistent portfolio counts.');
    }

    for (final field in const [
      'ready',
      'in_progress',
      'on_hold',
      'completed',
      'cancelled',
      'standalone_open',
    ]) {
      taskCounts.requireCount(field);
    }

    final configured = capacity.requireFlag('configured');

    if (configured) {
      final free = capacity.requireCount('calendar_free_minutes');
      final unreserved = capacity.requireCount('unreserved_minutes');

      if (unreserved > free) {
        throw const FormatException('Inconsistent native capacity.');
      }
    }

    final focus = activeFocus;

    if (focus != null) {
      focus.requireText('session_id');
      focus.requireText('task_id');
      focus.requireText('status');
      focus.requireInstant('lease_expires_at');
    }
  }

  final TodayEvidence evidence;
  final List<TodayProject> projects;

  DateTime get asOf => evidence.requireInstant('as_of');

  DateTime get capacityThrough {
    return evidence.requireInstant('capacity_through');
  }

  DateTime get lookbackStart {
    return evidence.requireInstant('lookback_start');
  }

  int get totalProjects => evidence.requireCount('total_projects');

  int get omittedProjects => evidence.requireCount('omitted_projects');

  int get inbox => evidence.requireCount('inbox');

  TodayEvidence get capacity => evidence.requireObject('shared_capacity');

  TodayEvidence get taskCounts {
    return evidence.requireObject('non_archived_task_counts');
  }

  TodayEvidence? get activeFocus => evidence.object('active_focus');

  List<String> get interpretation => evidence.strings('interpretation');

  TodayProject? get firstSuggestedProject {
    // Preserve native portfolio order.
    // This is not a new cross-project ranking algorithm.
    for (final project in projects) {
      if (project.evidence.text('action_state') == 'suggestion' &&
          project.recommendation != null) {
        return project;
      }
    }

    return null;
  }

  bool get isEmpty {
    return totalProjects == 0 &&
        inbox == 0 &&
        taskCounts.requireCount('ready') == 0 &&
        taskCounts.requireCount('in_progress') == 0 &&
        taskCounts.requireCount('on_hold') == 0 &&
        activeFocus == null;
  }

  bool isStaleAt(DateTime now) {
    return now.toUtc().difference(asOf) >= TodayPolicy.staleAfter;
  }
}

enum CommitmentAttention { elapsed, missed, upcoming }

@immutable
final class TodayCommitment {
  const TodayCommitment({
    required this.evidence,
    required this.attention,
    this.taskTitle,
  });

  final TodayEvidence evidence;
  final CommitmentAttention attention;
  final String? taskTitle;

  String get taskId => evidence.requireText('task_id');

  DateTime get start => evidence.requireInstant('start');

  DateTime get end => evidence.requireInstant('end');
}

@immutable
final class TodayCommitments {
  const TodayCommitments({
    required this.items,
    required this.elapsed,
    required this.missed,
    required this.upcoming,
    required this.sourceLimitReached,
  });

  final List<TodayCommitment> items;

  final int elapsed;
  final int missed;
  final int upcoming;

  final bool sourceLimitReached;

  int get matchingCount => elapsed + missed + upcoming;
}

@immutable
final class TodayGoal {
  const TodayGoal({required this.evidence, required this.metrics});

  final TodayEvidence evidence;

  final TodaySectionResult<List<TodayEvidence>> metrics;

  String get id => evidence.requireText('id');

  String get title => evidence.requireText('title');
}

@immutable
final class TodaySnapshot {
  const TodaySnapshot({
    required this.dashboard,
    required this.commitments,
    required this.goals,
  });

  final TodayDashboard dashboard;

  final TodaySectionResult<TodayCommitments> commitments;

  final TodaySectionResult<List<TodayGoal>> goals;
}

@immutable
final class TodayProjectDetails {
  const TodayProjectDetails({
    required this.graph,
    required this.recommendations,
  });

  final TodayEvidence graph;
  final TodayEvidence recommendations;

  TodayEvidence get project => graph.requireObject('project');

  List<TodayEvidence> get tasks => graph.records('tasks');

  List<TodayEvidence> get ranked => recommendations.records('ranked');

  List<TodayEvidence> get excluded => recommendations.records('excluded');

  TodayEvidence? get suggestion => recommendations.object('suggestion');

  String taskTitle(String taskId) {
    for (final task in tasks) {
      if (task.text('id') == taskId) {
        return task.text('title') ?? 'Untitled task';
      }
    }

    return 'Task details';
  }
}

@immutable
final class TodaySchedule {
  const TodaySchedule({
    required this.evidence,
    required this.start,
    required this.end,
    required this.timezone,
  });

  final TodayEvidence evidence;
  final DateTime start;
  final DateTime end;
  final String timezone;

  TodayEvidence get feasibility {
    return evidence.requireObject('feasibility');
  }

  List<TodayEvidence> get decisions {
    return evidence.records('decisions');
  }
}
