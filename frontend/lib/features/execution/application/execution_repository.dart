import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/native/workspace_api.dart';
import '../../workspace/presentation/workspace_screen.dart'
    show workspaceChangesProvider;
import '../domain/execution_data.dart';

typedef ExecutionRequest = Future<Object?> Function(
  String action,
  ExecutionMap parameters,
);

class ExecutionRepository {
  const ExecutionRepository({
    required ExecutionRequest request,
    required bool Function(String action) supports,
  }) : _request = request,
       _supports = supports;

  final ExecutionRequest _request;

  final bool Function(String action) _supports;

  bool supports(String action) => _supports(action);

  Future<Object?> request(
    String action, [
    ExecutionMap parameters = const {},
  ]) async {
    if (!supports(action)) {
      throw StateError(
        'The native library does not support $action.',
      );
    }

    return _request(action, parameters);
  }

  Future<ExecutionMap> object(
    String action, [
    ExecutionMap parameters = const {},
  ]) async {
    return readExecutionMap(
      await request(action, parameters),
    );
  }

  Future<List<ExecutionMap>> rows(
    String action, [
    ExecutionMap parameters = const {},
  ]) async {
    return readExecutionRows(
      await request(action, parameters),
    );
  }

  Future<List<FocusSessionRecord>> sessions() async {
    return (await rows('focus.list', {
      'limit': ExecutionLimits.sessionHistorySize,
    })).map(FocusSessionRecord.fromJson).toList(
      growable: false,
    );
  }

  Future<FocusSessionRecord> start({
    required String taskId,
    required int taskRevision,
    String? commitmentId,
    int? plannedMinutes,
  }) async {
    return FocusSessionRecord.fromJson(
      await object('focus.start', {
        'task_id': taskId,
        'task_revision': taskRevision,
        'commitment_id': commitmentId,
        'planned_minutes': plannedMinutes,
      }),
    );
  }

  Future<FocusSessionRecord> change({
    required String id,
    required int revision,
    required String token,
    required String action,
  }) async {
    return FocusSessionRecord.fromJson(
      await object('focus.change', {
        'id': id,
        'revision': revision,
        'token': token,
        'action': action,
      }),
    );
  }
}

final executionRepositoryProvider =
    Provider<ExecutionRepository>((ref) {
      final api = ref.watch(workspaceApiProvider);

      return ExecutionRepository(
        request: api.call,
        supports: api.supports,
      );
    });

typedef ExecutionTaskPage = ({String status, int page});

final executionTasksProvider = FutureProvider.autoDispose
    .family<List<ExecutionMap>, ExecutionTaskPage>(
      (ref, query) {
        ref.watch(workspaceChangesProvider);

        return ref.watch(executionRepositoryProvider).rows(
          'task.list',
          {
            'status': query.status,
            'limit': ExecutionLimits.readPageSize,
            'offset':
                query.page * ExecutionLimits.readPageSize,
            'include_archived': false,
          },
        );
      },
      retry: (_, _) => null,
    );

final executionTaskProvider = FutureProvider.autoDispose
    .family<ExecutionMap, String>(
      (ref, id) {
        ref.watch(workspaceChangesProvider);

        return ref.watch(executionRepositoryProvider).object(
          'task.get',
          {'id': id},
        );
      },
      retry: (_, _) => null,
    );

final executionFeedProvider = FutureProvider.autoDispose
    .family<List<ExecutionMap>, String>(
      (ref, action) {
        ref.watch(workspaceChangesProvider);

        return ref.watch(executionRepositoryProvider).rows(
          action,
          {'limit': ExecutionLimits.readPageSize},
        );
      },
      retry: (_, _) => null,
    );

typedef ExecutionInsightsQuery = ({
  String zone,
  String from,
  String until,
});

final executionInsightsProvider = FutureProvider.autoDispose
    .family<ExecutionMap, ExecutionInsightsQuery>(
      (ref, query) {
        ref.watch(workspaceChangesProvider);

        return ref.watch(executionRepositoryProvider).object(
          'execution.insights',
          {
            'timezone': query.zone,
            'from': query.from,
            'until': query.until,
          },
        );
      },
      retry: (_, _) => null,
    );

final executionEstimateProvider = FutureProvider.autoDispose
    .family<ExecutionMap, String>(
      (ref, taskId) {
        ref.watch(workspaceChangesProvider);

        return ref.watch(executionRepositoryProvider).object(
          'execution.estimate',
          {'id': taskId},
        );
      },
      retry: (_, _) => null,
    );
