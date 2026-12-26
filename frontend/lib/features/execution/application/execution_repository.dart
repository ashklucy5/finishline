import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/native/workspace_api.dart';
import '../../workspace/presentation/workspace_screen.dart'
    show workspaceChangesProvider;
import '../domain/execution_data.dart';

typedef ExecutionRequest =
    Future<Object?> Function(String action, ExecutionMap parameters);

typedef ExecutionSupports = bool Function(String action);

abstract final class ExecutionActions {
  static const accountability = 'execution.accountability';

  static const accountabilityReview = 'execution.accountability.review';

  static const estimate = 'execution.estimate';

  static const insights = 'execution.insights';

  static const recovery = 'execution.recovery';

  static const reminderRules = 'reminder.rules';

  static const reminderCreate = 'reminder.add';

  static const reminderRuleChange = 'reminder.enable';

  static const reminders = 'reminder.list';

  static const reminderClaim = 'reminder.claim';

  static const reminderDelivery = 'reminder.delivery';

  static const reminderResponse = 'reminder.respond';
}

class ExecutionRepository {
  const ExecutionRepository({
    required ExecutionRequest request,
    required ExecutionSupports supports,
  }) : _request = request,
       _supports = supports;

  final ExecutionRequest _request;
  final ExecutionSupports _supports;

  bool supports(String action) => _supports(action);

  Future<Object?> request(String action, [ExecutionMap parameters = const {}]) {
    return _request(action, parameters);
  }

  Future<ExecutionMap> object(
    String action, [
    ExecutionMap parameters = const {},
  ]) async {
    return executionObject(await request(action, parameters));
  }

  Future<List<ExecutionMap>> rows(
    String action, [
    ExecutionMap parameters = const {},
  ]) async {
    return executionObjects(await request(action, parameters));
  }

  Future<List<FocusSession>> sessions({String? taskId}) async {
    final records = await rows('focus.list', {
      'limit': ExecutionLimits.historyLimit,
      'task_id': ?taskId,
    });

    return List.unmodifiable(records.map(FocusSession.fromJson));
  }

  Future<FocusSession> session(String id) async {
    return FocusSession.fromJson(await object('focus.get', {'id': id}));
  }

  Future<FocusSession> start({
    required String taskId,
    required int taskRevision,
    String? commitmentId,
    int? plannedMinutes,
  }) async {
    return FocusSession.fromJson(
      await object('focus.start', {
        'task_id': taskId,
        'task_revision': taskRevision,
        'commitment_id': ?commitmentId,
        'planned_minutes': ?plannedMinutes,
      }),
    );
  }

  Future<FocusSession> change({
    required FocusSession session,
    required String token,
    required String action,
  }) async {
    return FocusSession.fromJson(
      await object('focus.change', {
        'id': session.id,
        'revision': session.revision,
        'token': token,
        'action': action,
      }),
    );
  }

  Future<List<ExecutionMap>> tasks(ExecutionTaskQuery query) {
    if (query.page < 0) {
      throw const FormatException('Invalid execution task page.');
    }

    return rows('task.list', {
      'status': query.status,
      'limit': ExecutionLimits.pageSize,
      'offset': query.page * ExecutionLimits.pageSize,
      'include_archived': false,
    });
  }

  Future<ExecutionMap> task(String id) {
    return object('task.get', {'id': id});
  }

  Future<ExecutionMap> accountability(String taskId) {
    return object(ExecutionActions.accountability, {'id': taskId});
  }

  Future<ExecutionMap> estimate(String taskId) {
    return object(ExecutionActions.estimate, {'id': taskId});
  }

  Future<List<ExecutionMap>> feed(String action) {
    return rows(action, {'limit': ExecutionLimits.historyLimit});
  }

  Future<ExecutionMap> insights(InsightsQuery query) {
    return object(ExecutionActions.insights, query.parameters);
  }
}

final executionRepositoryProvider = Provider<ExecutionRepository>((ref) {
  final api = ref.watch(workspaceApiProvider);

  return ExecutionRepository(request: api.call, supports: api.supports);
});

final executionTasksProvider = FutureProvider.autoDispose
    .family<List<ExecutionMap>, ExecutionTaskQuery>((ref, query) {
      ref.watch(workspaceChangesProvider);

      return ref.watch(executionRepositoryProvider).tasks(query);
    }, retry: (_, _) => null);

final executionTaskProvider = FutureProvider.autoDispose
    .family<ExecutionMap, String>((ref, id) {
      ref.watch(workspaceChangesProvider);

      return ref.watch(executionRepositoryProvider).task(id);
    }, retry: (_, _) => null);

final executionFeedProvider = FutureProvider.autoDispose
    .family<List<ExecutionMap>, String>((ref, action) {
      ref.watch(workspaceChangesProvider);

      return ref.watch(executionRepositoryProvider).feed(action);
    }, retry: (_, _) => null);

final executionInsightsProvider = FutureProvider.autoDispose
    .family<ExecutionMap, InsightsQuery>((ref, query) {
      ref.watch(workspaceChangesProvider);

      return ref.watch(executionRepositoryProvider).insights(query);
    }, retry: (_, _) => null);
