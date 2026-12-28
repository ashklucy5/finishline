import 'package:finishline/features/project_map/application/project_map_repository.dart';
import 'package:finishline/features/project_map/domain/project_graph.dart';
import 'package:flutter/widgets.dart';

abstract final class WorkspaceGraphFixture {
  static const projectId = 'product-launch';

  static const projectTitle = 'Product launch';

  static const selectedTaskId = 'visual-design';

  static const projects = <MapProject>[
    MapProject(id: projectId, title: projectTitle),
  ];

  static Map<String, Object?> task({
    required String id,
    required String title,
    required int layer,
    String state = 'pending',
    bool blocked = false,
    bool critical = false,
    int estimate = 30,
    int revision = 1,
  }) {
    final status = switch (state) {
      'completed' => 'completed',
      'in_progress' => 'in_progress',
      'on_hold' => 'on_hold',
      _ => 'ready',
    };

    return {
      'id': id,
      'title': title,
      'status': status,
      'graph_state': state,
      'task_type': 'task',
      'layer': layer,
      'priority': 2,
      'revision': revision,
      'estimate_minutes': estimate,
      'parent_task_id': null,
      'milestone_id': null,
      'start_blocked': blocked,
      'finish_blocked': false,
      'timing_unverified': false,
      'critical': critical,
      'float_minutes': critical ? 0 : 30,
      'position': null,
      'layout_revision': 0,
    };
  }

  static Map<String, Object?> dependency(
    String from,
    String to, {
    bool critical = false,
    bool satisfied = false,
  }) {
    return {
      'from': from,
      'to': to,
      'type': 'finish_to_start',
      'lag_minutes': 0,
      'reason_code': satisfied ? '' : 'predecessor_must_finish_before_start',
      'critical': critical,
    };
  }

  static Map<String, Object?> data({
    String designTitle = 'Visual design',
    int revision = 1,
  }) {
    return {
      'version': 1,
      'project_id': projectId,
      'title': projectTitle,
      'graph_revision': revision,
      'scope': 'local_project_dependencies',
      'layout_available': true,
      'critical_path_minutes': 225,
      'critical_path_reason': '',
      'critical_paths_truncated': false,
      'milestones': <Object?>[],
      'nodes': [
        task(
          id: 'research',
          title: 'Research',
          layer: 0,
          state: 'completed',
          critical: true,
          estimate: 30,
        ),
        task(
          id: 'requirements',
          title: 'Requirements',
          layer: 0,
          state: 'completed',
          estimate: 20,
        ),
        task(
          id: 'wireframes',
          title: 'Wireframes',
          layer: 1,
          state: 'completed',
          critical: true,
          estimate: 30,
        ),
        task(
          id: 'content',
          title: 'Content preparation',
          layer: 1,
          estimate: 30,
        ),
        task(
          id: selectedTaskId,
          title: designTitle,
          layer: 2,
          state: 'in_progress',
          critical: true,
          estimate: 45,
          revision: revision,
        ),
        task(
          id: 'copy-review',
          title: 'Copy review',
          layer: 2,
          blocked: true,
          estimate: 20,
        ),
        task(
          id: 'prototype',
          title: 'Interactive prototype',
          layer: 3,
          blocked: true,
          critical: true,
          estimate: 45,
        ),
        task(
          id: 'implementation',
          title: 'Implementation',
          layer: 3,
          blocked: true,
          estimate: 40,
        ),
        task(
          id: 'testing',
          title: 'Quality assurance',
          layer: 4,
          blocked: true,
          critical: true,
          estimate: 45,
        ),
        task(
          id: 'release',
          title: 'Product release',
          layer: 5,
          blocked: true,
          critical: true,
          estimate: 30,
        ),
      ],
      'edges': [
        dependency('research', 'wireframes', critical: true, satisfied: true),
        dependency('requirements', 'wireframes', satisfied: true),
        dependency('requirements', 'content', satisfied: true),
        dependency(
          'wireframes',
          selectedTaskId,
          critical: true,
          satisfied: true,
        ),
        dependency('content', 'copy-review'),
        dependency(selectedTaskId, 'prototype', critical: true),
        dependency(selectedTaskId, 'implementation'),
        dependency('copy-review', 'implementation'),
        dependency('prototype', 'testing', critical: true),
        dependency('implementation', 'testing'),
        dependency('testing', 'release', critical: true),
      ],
    };
  }

  static ProjectGraph graph({
    String designTitle = 'Visual design',
    int revision = 1,
  }) {
    return ProjectGraph.fromJson(
      data(designTitle: designTitle, revision: revision),
    );
  }
}

final class WorkspaceGraphGateway implements ProjectMapGateway {
  WorkspaceGraphGateway({ProjectGraph? graph})
    : current = graph ?? WorkspaceGraphFixture.graph();

  ProjectGraph current;

  bool failProjects = false;
  bool failGraph = false;
  bool emptyProjects = false;

  int projectReads = 0;
  int graphReads = 0;
  int positionWrites = 0;

  final Map<String, Offset> savedPositions = {};

  @override
  Future<List<MapProject>> projects(int page) async {
    projectReads++;

    if (failProjects) {
      throw StateError('Project fixture unavailable');
    }

    if (emptyProjects || page != 0) {
      return const <MapProject>[];
    }

    return WorkspaceGraphFixture.projects;
  }

  @override
  Future<ProjectGraph> load(String projectId) async {
    graphReads++;

    if (failGraph) {
      throw StateError('Graph fixture unavailable');
    }

    if (projectId != current.projectId) {
      throw StateError('Unexpected project identity');
    }

    return current;
  }

  @override
  Future<void> savePosition({
    required String projectId,
    required GraphTask task,
    required Offset position,
    required bool pinned,
  }) async {
    if (projectId != current.projectId) {
      throw StateError('Unexpected project identity');
    }

    if (!current.tasksById.containsKey(task.id)) {
      throw StateError('Unknown graph task');
    }

    if (!position.dx.isFinite || !position.dy.isFinite) {
      throw const FormatException('Invalid graph position');
    }

    positionWrites++;

    if (pinned) {
      savedPositions[task.id] = position;
    } else {
      savedPositions.remove(task.id);
    }
  }
}
