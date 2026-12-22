import 'package:flutter/widgets.dart';

Map<String, Object?> graphObject(Object? value) {
  if (value is! Map) {
    throw const FormatException('Expected graph object');
  }

  return Map<String, Object?>.from(value);
}

List<Object?> graphList(Object? value) {
  if (value is! List) {
    throw const FormatException('Expected graph list');
  }

  return List<Object?>.from(value);
}

String graphString(Map<String, Object?> map, String key) {
  final value = map[key];

  if (value is! String) {
    throw FormatException('Invalid graph field: $key');
  }

  return value;
}

int graphInt(Map<String, Object?> map, String key) {
  final value = map[key];

  if (value is! int) {
    throw FormatException('Invalid graph integer: $key');
  }

  return value;
}

bool graphBool(Map<String, Object?> map, String key) {
  final value = map[key];

  if (value is! bool) {
    throw FormatException('Invalid graph boolean: $key');
  }

  return value;
}

String graphLabel(String value) {
  return value.replaceAll('_', ' ');
}

@immutable
class MapProject {
  const MapProject({required this.id, required this.title});

  final String id;
  final String title;

  factory MapProject.fromJson(Object? json) {
    final map = graphObject(json);

    return MapProject(
      id: graphString(map, 'id'),
      title: graphString(map, 'title'),
    );
  }
}

enum GraphNodeState {
  completed,
  active,
  ready,
  blocked,
  held,
  unavailable,
  uncertain,
}

@immutable
class GraphTask {
  const GraphTask({
    required this.id,
    required this.title,
    required this.status,
    required this.graphState,
    required this.taskType,
    required this.layer,
    required this.priority,
    required this.revision,
    required this.estimateMinutes,
    required this.parentId,
    required this.milestoneId,
    required this.startBlocked,
    required this.finishBlocked,
    required this.timingUnverified,
    required this.critical,
    required this.floatMinutes,
    required this.savedPosition,
    required this.layoutRevision,
  });

  final String id;
  final String title;
  final String status;
  final String graphState;
  final String taskType;

  final int layer;
  final int priority;
  final int revision;

  final int? estimateMinutes;
  final String? parentId;
  final String? milestoneId;

  final bool startBlocked;
  final bool finishBlocked;
  final bool timingUnverified;
  final bool critical;

  final int? floatMinutes;
  final Offset? savedPosition;
  final int layoutRevision;

  GraphNodeState get state {
    if (graphState == 'completed') {
      return GraphNodeState.completed;
    }

    if (graphState == 'unavailable' || graphState == 'skipped') {
      return GraphNodeState.unavailable;
    }

    if (graphState == 'on_hold') {
      return GraphNodeState.held;
    }

    if (startBlocked) {
      return GraphNodeState.blocked;
    }

    if (timingUnverified) {
      return GraphNodeState.uncertain;
    }

    if (graphState == 'in_progress') {
      return GraphNodeState.active;
    }

    return GraphNodeState.ready;
  }

  String get stateLabel => switch (state) {
    GraphNodeState.completed => 'Completed',
    GraphNodeState.active => 'In progress',
    GraphNodeState.ready => 'Locally eligible',
    GraphNodeState.blocked => 'Start blocked',
    GraphNodeState.held => 'On hold',
    GraphNodeState.unavailable => 'Unavailable',
    GraphNodeState.uncertain => 'Timing unverified',
  };

  factory GraphTask.fromJson(Object? json) {
    final map = graphObject(json);

    Offset? position;

    if (map['position'] != null) {
      final data = graphObject(map['position']);
      final x = data['x'];
      final y = data['y'];

      if (x is! num || y is! num || !x.isFinite || !y.isFinite) {
        throw const FormatException('Invalid saved graph position');
      }

      position = Offset(x.toDouble(), y.toDouble());
    }

    return GraphTask(
      id: graphString(map, 'id'),
      title: graphString(map, 'title'),
      status: graphString(map, 'status'),
      graphState: graphString(map, 'graph_state'),
      taskType: graphString(map, 'task_type'),
      layer: graphInt(map, 'layer'),
      priority: graphInt(map, 'priority'),
      revision: graphInt(map, 'revision'),
      estimateMinutes: map['estimate_minutes'] as int?,
      parentId: map['parent_task_id'] as String?,
      milestoneId: map['milestone_id'] as String?,
      startBlocked: graphBool(map, 'start_blocked'),
      finishBlocked: graphBool(map, 'finish_blocked'),
      timingUnverified: graphBool(map, 'timing_unverified'),
      critical: graphBool(map, 'critical'),
      floatMinutes: map['float_minutes'] as int?,
      savedPosition: position,
      layoutRevision: graphInt(map, 'layout_revision'),
    );
  }
}

@immutable
class GraphDependency {
  const GraphDependency({
    required this.from,
    required this.to,
    required this.type,
    required this.lagMinutes,
    required this.reasonCode,
    required this.critical,
  });

  final String from;
  final String to;
  final String type;
  final int lagMinutes;
  final String reasonCode;
  final bool critical;

  bool get blocked => reasonCode.isNotEmpty;

  String get label => switch (type) {
    'finish_to_start' => 'Finish → Start',
    'start_to_start' => 'Start → Start',
    'finish_to_finish' => 'Finish → Finish',
    'start_to_finish' => 'Start → Finish',
    _ => graphLabel(type),
  };

  factory GraphDependency.fromJson(Object? json) {
    final map = graphObject(json);

    return GraphDependency(
      from: graphString(map, 'from'),
      to: graphString(map, 'to'),
      type: graphString(map, 'type'),
      lagMinutes: graphInt(map, 'lag_minutes'),
      reasonCode: graphString(map, 'reason_code'),
      critical: graphBool(map, 'critical'),
    );
  }
}

@immutable
class GraphMilestone {
  const GraphMilestone({
    required this.id,
    required this.title,
    required this.status,
    required this.targetAt,
  });

  final String id;
  final String title;
  final String status;
  final DateTime? targetAt;

  factory GraphMilestone.fromJson(Object? json) {
    final map = graphObject(json);
    final timestamp = map['target_at_ms'] as int?;

    return GraphMilestone(
      id: graphString(map, 'id'),
      title: graphString(map, 'title'),
      status: graphString(map, 'status'),
      targetAt: timestamp == null
          ? null
          : DateTime.fromMillisecondsSinceEpoch(timestamp, isUtc: true),
    );
  }
}

@immutable
class ProjectGraph {
  ProjectGraph({
    required this.projectId,
    required this.title,
    required this.revision,
    required List<GraphTask> nodes,
    required List<GraphDependency> edges,
    required List<GraphMilestone> milestones,
    required this.layoutAvailable,
    required this.criticalPathMinutes,
    required this.criticalPathReason,
    required this.criticalPathsTruncated,
  }) : nodes = List.unmodifiable(nodes),
       edges = List.unmodifiable(edges),
       milestones = List.unmodifiable(milestones),
       tasksById = Map.unmodifiable({for (final task in nodes) task.id: task}),
       milestonesById = Map.unmodifiable({
         for (final milestone in milestones) milestone.id: milestone,
       }) {
    _validate();
  }

  final String projectId;
  final String title;
  final int revision;

  final List<GraphTask> nodes;
  final List<GraphDependency> edges;
  final List<GraphMilestone> milestones;

  final Map<String, GraphTask> tasksById;
  final Map<String, GraphMilestone> milestonesById;

  final bool layoutAvailable;
  final int? criticalPathMinutes;
  final String criticalPathReason;
  final bool criticalPathsTruncated;

  bool get hasCriticalPath => criticalPathMinutes != null;

  int get completedCount =>
      nodes.where((task) => task.state == GraphNodeState.completed).length;

  String get criticalPathMessage {
    if (hasCriticalPath) {
      return 'Baseline dependency path: $criticalPathMinutes min';
    }

    return switch (criticalPathReason) {
      'no_tasks' => 'No tasks to analyse',
      'missing_estimates' => 'Critical path needs effort estimates',
      'container_effort_unverified' => 'Parent-task effort needs clarification',
      'inactive_task_duration_unverified' =>
        'Inactive task durations need clarification',
      _ => 'Critical path unavailable',
    };
  }

  void _validate() {
    if (tasksById.length != nodes.length) {
      throw const FormatException('Duplicate graph task');
    }

    for (final task in nodes) {
      if (task.id.isEmpty ||
          task.layer < 0 ||
          task.layer >= nodes.length ||
          task.revision < 1 ||
          task.layoutRevision < 0) {
        throw const FormatException('Invalid graph task');
      }

      if (!const {
        'pending',
        'in_progress',
        'completed',
        'on_hold',
        'unavailable',
        'skipped',
      }.contains(task.graphState)) {
        throw const FormatException('Unknown graph state');
      }

      if (task.critical && !hasCriticalPath) {
        throw const FormatException('Unsupported critical task');
      }
    }

    final unique = <(String, String)>{};

    for (final edge in edges) {
      final from = tasksById[edge.from];
      final to = tasksById[edge.to];

      if (from == null ||
          to == null ||
          from.layer >= to.layer ||
          edge.lagMinutes < 0 ||
          !unique.add((edge.from, edge.to))) {
        throw const FormatException('Invalid dependency topology');
      }

      if (!const {
        'finish_to_start',
        'start_to_start',
        'finish_to_finish',
        'start_to_finish',
      }.contains(edge.type)) {
        throw const FormatException('Unknown dependency type');
      }

      if (edge.critical && (!from.critical || !to.critical)) {
        throw const FormatException('Invalid critical dependency');
      }
    }
  }

  factory ProjectGraph.fromJson(Object? json) {
    final map = graphObject(json);

    if (graphInt(map, 'version') != 1 ||
        graphString(map, 'scope') != 'local_project_dependencies') {
      throw const FormatException('Unsupported project graph contract');
    }

    return ProjectGraph(
      projectId: graphString(map, 'project_id'),
      title: graphString(map, 'title'),
      revision: graphInt(map, 'graph_revision'),
      nodes: graphList(map['nodes']).map(GraphTask.fromJson).toList(),
      edges: graphList(map['edges']).map(GraphDependency.fromJson).toList(),
      milestones: graphList(
        map['milestones'],
      ).map(GraphMilestone.fromJson).toList(),
      layoutAvailable: graphBool(map, 'layout_available'),
      criticalPathMinutes: map['critical_path_minutes'] as int?,
      criticalPathReason: graphString(map, 'critical_path_reason'),
      criticalPathsTruncated: graphBool(map, 'critical_paths_truncated'),
    );
  }
}
