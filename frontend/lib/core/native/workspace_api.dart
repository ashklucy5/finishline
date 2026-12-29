import 'dart:async';

import 'package:flutter/foundation.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../features/runtime/runtime_controller.dart';
import 'native_protocol.dart';
import 'work_trail.dart';

typedef NativeWorkspaceTransport =
    Future<Object?> Function(
      String action,
      Map<String, Object?> params,
    );

final workspaceTransportProvider =
    Provider<NativeWorkspaceTransport>((ref) {
  final runtime = ref.watch(nativeRuntimeProvider);

  return (action, params) {
    return runtime.call(
      action,
      params: params,
      timeoutMs:
          action == 'objective.evaluate' ||
                  action ==
                      'objective.followup.evaluate' ||
                  action ==
                      'settings.backup.check' ||
                  action ==
                      'settings.backup.export'
              ? NativeProtocol.maxTimeoutMs
              : NativeProtocol.defaultTimeoutMs,
    );
  };
});

final workspaceQueueProvider =
    Provider<NativeWorkspaceQueue>((ref) {
  return NativeWorkspaceQueue(
    ref.watch(workspaceTransportProvider),
  );
});

final workspaceApiProvider =
    Provider<WorkspaceApi>((ref) {
  final session = ref.watch(runtimeControllerProvider);

  final queue = ref.watch(workspaceQueueProvider);

  return WorkspaceApi(
    queue: queue,
    actions:
        session.capabilities?.actions ?? const [],
    isCurrent: () {
      return ref.mounted &&
          session.ready &&
          identical(
            ref.read(runtimeControllerProvider),
            session,
          );
    },
  );
});

class NativeWorkspaceQueue {
  NativeWorkspaceQueue(this._transport);

  final NativeWorkspaceTransport _transport;

  Future<void> _tail = Future<void>.value();

  Future<Object?> execute(
    String action,
    Map<String, Object?> params,
    bool Function() isCurrent,
  ) {
    final result = Completer<Object?>();

    _tail = _tail.then((_) async {
      try {
        if (!isCurrent()) {
          throw const NativeFailure(
            'session_changed',
            'The local runtime connection changed. '
                'Reload before continuing.',
          );
        }

        final value = await _transport(
          action,
          params,
        );

        if (!isCurrent()) {
          throw const NativeFailure(
            'session_changed',
            'The connection changed during the operation. '
                'Reload before retrying.',
          );
        }

        result.complete(value);
      } catch (error, stack) {
        result.completeError(error, stack);
      }
    });

    return result.future;
  }
}

class WorkspaceApi {
  WorkspaceApi({
    required NativeWorkspaceQueue queue,
    required Iterable<String> actions,
    required bool Function() isCurrent,
  })  : _queue = queue,
        _actions = Set.unmodifiable(actions),
        _isCurrent = isCurrent;

  final NativeWorkspaceQueue _queue;

  final Set<String> _actions;

  final bool Function() _isCurrent;

  bool supports(String action) {
    return _actions.contains(action);
  }

  void _recordProgress(
    String action,
    Map<String, Object?> params,
  ) {
    if (action != 'task.change_status' &&
        action != 'task.complete') {
      return;
    }

    final id = params['id'] ?? params['task_id'];

    if (id is! String || id.isEmpty) {
      return;
    }

    final status = action == 'task.complete'
        ? 'completed'
        : params['status'];

    if (status is! String ||
        status.isEmpty) {
      return;
    }

    unawaited(
      WorkTrailStore.record(
        taskId: id,
        status: status,
      ).catchError(
        (Object error, StackTrace stack) {
          if (kDebugMode) {
            debugPrint(
              'FINISHLINE progress history '
              'could not be saved.',
            );
          }
        },
      ),
    );
  }

  Future<Object?> call(
    String action, [
    Map<String, Object?> params = const {},
  ]) async {
    if (!_isCurrent()) {
      throw const NativeFailure(
        'unavailable',
        'Connect the local runtime before continuing.',
      );
    }

    if (!supports(action)) {
      throw const NativeFailure(
        'unknown_action',
        'This operation requires an updated '
            'native FINISHLINE library.',
      );
    }

    final immutableParams =
        Map<String, Object?>.unmodifiable(params);

    final result = await _queue.execute(
      action,
      immutableParams,
      _isCurrent,
    );

    _recordProgress(
      action,
      immutableParams,
    );

    return result;
  }
}

String workspaceErrorMessage(Object? error) {
  if (error is FormatException) {
    return error.message;
  }

  if (error is NativeFailure) {
    return switch (error.code) {
      'conflict' =>
        'The record changed or conflicts with an existing '
            'record. Reload and review the current state '
            'before trying again.',
      'invalid_argument' =>
        'The submitted values are invalid. '
            'Review the fields and constraints.',
      'failed_precondition' =>
        'The current state does not allow this operation.',
      'not_found' =>
        'The record no longer exists or is unavailable.',
      'unknown_action' =>
        'Update the native FINISHLINE library '
            'to use this operation.',
      'session_changed' =>
        'The local connection changed. '
            'Reload before retrying.',
      _ => error.message,
    };
  }

  return 'The operation could not be completed.';
}
