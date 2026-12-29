import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../workspace/application/workspace_changes.dart';
import '../../workspace/application/workspace_repository.dart';
import '../../workspace/domain/workspace_record.dart';

enum TaskView {
  list,
  board,
}

enum TaskFilter {
  active,
  inbox,
  all,
  ready,
  progress,
  completed,
  suspended,
  cancelled,
}

class TaskWorkspaceData {
  TaskWorkspaceData({
    required List<WorkspaceRecord> tasks,
    required List<WorkspaceRecord> projects,
    required List<WorkspaceRecord> captures,
  })  : tasks = List.unmodifiable(tasks),
        projects = List.unmodifiable(projects),
        captures = List.unmodifiable(captures),
        projectsById = Map.unmodifiable({
          for (final project in projects)
            project.id: project,
        });

  final List<WorkspaceRecord> tasks;

  final List<WorkspaceRecord> projects;

  final List<WorkspaceRecord> captures;

  final Map<String, WorkspaceRecord> projectsById;

  String? projectId(WorkspaceRecord task) {
    final value = task.value('project_id');

    return value is String && value.isNotEmpty
        ? value
        : null;
  }

  String? projectName(WorkspaceRecord task) {
    final id = projectId(task);

    if (id == null) {
      return null;
    }

    return projectsById[id]?.title;
  }

  List<WorkspaceRecord> scopedTasks(
    String? project,
  ) {
    if (project == null) {
      return tasks;
    }

    return tasks.where((task) {
      final id = projectId(task);

      if (project.isEmpty) {
        return id == null;
      }

      return id == project;
    }).toList(growable: false);
  }

  List<WorkspaceRecord> filtered({
    required TaskFilter filter,
    required String? project,
  }) {
    if (filter == TaskFilter.inbox) {
      return captures;
    }

    final scoped = scopedTasks(project);

    return scoped.where((task) {
      final status = task.status;

      return switch (filter) {
        TaskFilter.active =>
          status == 'ready' ||
              status == 'in_progress' ||
              status == 'on_hold',
        TaskFilter.all => true,
        TaskFilter.ready => status == 'ready',
        TaskFilter.progress => status == 'in_progress',
        TaskFilter.completed => status == 'completed',
        TaskFilter.suspended => status == 'on_hold',
        TaskFilter.cancelled => status == 'cancelled',
        TaskFilter.inbox => false,
      };
    }).toList(growable: false);
  }

  int count(
    TaskFilter filter,
    String? project,
  ) {
    return filtered(
      filter: filter,
      project: project,
    ).length;
  }

  Map<String, List<WorkspaceRecord>> grouped({
    required TaskFilter filter,
    required String? project,
  }) {
    final records = filtered(
      filter: filter,
      project: project,
    );

    final groups = <String, List<WorkspaceRecord>>{};

    const order = [
      'ready',
      'in_progress',
      'on_hold',
      'completed',
      'cancelled',
      'inbox',
    ];

    for (final status in order) {
      final matching = records
          .where((record) => record.status == status)
          .toList(growable: false);

      if (matching.isNotEmpty) {
        groups[status] = matching;
      }
    }

    for (final record in records) {
      final status = record.status ?? 'unknown';

      if (!order.contains(status)) {
        groups.putIfAbsent(status, () => []).add(record);
      }
    }

    return groups;
  }
}

Future<List<WorkspaceRecord>> loadTaskWorkspaceRecords(
  WorkspaceRepository repository,
  WorkspaceLocation location,
) async {
  final records = <WorkspaceRecord>[];

  final seen = <String>{};

  var page = 0;

  while (true) {
    final result = await repository.list(
      location,
      page: page,
    );

    var added = 0;

    for (final record in result.records) {
      if (seen.add(record.id)) {
        records.add(record);
        added++;
      }
    }

    if (!result.hasMore) {
      break;
    }

    if (added == 0) {
      throw StateError(
        'Workspace pagination did not advance.',
      );
    }

    page++;
  }

  return List.unmodifiable(records);
}

final taskWorkspaceProvider =
    FutureProvider.autoDispose<TaskWorkspaceData>((ref) async {
  ref.watch(workspaceChangesProvider);

  final repository = ref.watch(
    workspaceRepositoryProvider,
  );

  if (!repository.supports('task.list')) {
    throw StateError('Task listing is unavailable.');
  }

  final tasks = await loadTaskWorkspaceRecords(
    repository,
    const WorkspaceLocation(
      WorkspaceKind.task,
    ),
  );

  final projects = repository.supports('project.list')
      ? await loadTaskWorkspaceRecords(
          repository,
          const WorkspaceLocation(
            WorkspaceKind.project,
          ),
        )
      : <WorkspaceRecord>[];

  final captures = repository.supports('capture.list')
      ? await loadTaskWorkspaceRecords(
          repository,
          const WorkspaceLocation(
            WorkspaceKind.capture,
          ),
        )
      : <WorkspaceRecord>[];

  return TaskWorkspaceData(
    tasks: tasks
        .where((record) => !record.archived)
        .toList(growable: false),
    projects: projects
        .where((record) => !record.archived)
        .toList(growable: false),
    captures: captures
        .where(
          (record) =>
              !record.archived &&
              record.status == 'inbox',
        )
        .toList(growable: false),
  );
});

final taskCriteriaProvider = FutureProvider.autoDispose
    .family<List<WorkspaceRecord>, String>((ref, taskId) async {
  ref.watch(workspaceChangesProvider);

  final repository = ref.watch(
    workspaceRepositoryProvider,
  );

  if (!repository.supports('definition.list')) {
    return const [];
  }

  return loadTaskWorkspaceRecords(
    repository,
    WorkspaceLocation(
      WorkspaceKind.definition,
      parentId: taskId,
    ),
  );
});

int? taskEffortMinutes(WorkspaceRecord task) {
  final likely = task.value('estimate.likely_minutes');

  if (likely is int && likely > 0) {
    return likely;
  }

  final minimum = task.value('estimate.minimum_minutes');

  if (minimum is int && minimum > 0) {
    return minimum;
  }

  final maximum = task.value('estimate.maximum_minutes');

  if (maximum is int && maximum > 0) {
    return maximum;
  }

  return null;
}

int taskPriority(WorkspaceRecord task) {
  final value = task.value('priority');

  if (value is! int) {
    return 0;
  }

  return value.clamp(1, 5).toInt();
}
