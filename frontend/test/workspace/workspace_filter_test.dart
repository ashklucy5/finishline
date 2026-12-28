import 'package:finishline/core/native/workspace_api.dart';
import 'package:finishline/features/workspace/application/workspace_repository.dart';
import 'package:finishline/features/workspace/domain/workspace_record.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('task status filter applies before native pagination', () async {
    final requests = <Map<String, Object?>>[];

    final repository = WorkspaceRepository(
      WorkspaceApi(
        queue: NativeWorkspaceQueue((action, params) async {
          requests.add({'action': action, ...params});

          return <Object?>[];
        }),
        actions: const ['task.list', 'project.list'],
        isCurrent: () => true,
      ),
    );

    await repository.list(
      const WorkspaceLocation(WorkspaceKind.task, parentId: 'project-a'),
      page: 2,
      taskStatus: 'ready',
    );

    await repository.list(const WorkspaceLocation(WorkspaceKind.task));

    await repository.list(
      const WorkspaceLocation(WorkspaceKind.project),
      taskStatus: 'ready',
    );

    expect(requests.first, {
      'action': 'task.list',
      'project_id': 'project-a',
      'status': 'ready',
      'limit': WorkspaceRepository.pageSize,
      'offset': WorkspaceRepository.pageSize * 2,
      'include_archived': false,
    });

    expect(requests[1].containsKey('status'), isFalse);

    expect(requests[2].containsKey('status'), isFalse);
  });
}
