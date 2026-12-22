import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/native/workspace_api.dart';
import '../../workspace/presentation/workspace_screen.dart'
    show workspaceChangesProvider;
import '../domain/execution_data.dart';
import 'execution_repository.dart';

final focusControllerProvider = Provider<FocusController>((ref) {
  final controller = FocusController(
    repository: ref.watch(executionRepositoryProvider),
    onChanged: () {
      if (ref.mounted) {
        ref.read(workspaceChangesProvider.notifier).changed();
      }
    },
  );

  ref.onDispose(controller.dispose);

  return controller;
});

class FocusController extends ChangeNotifier
    with WidgetsBindingObserver {
  FocusController({
    required this.repository,
    required this.onChanged,
    bool observeLifecycle = true,
  }) : _observeLifecycle = observeLifecycle {
    if (_observeLifecycle) {
      final lifecycle = WidgetsBinding.instance.lifecycleState;

      _foreground =
          lifecycle == null ||
          lifecycle == AppLifecycleState.resumed;

      WidgetsBinding.instance.addObserver(this);
    }
  }

  final ExecutionRepository repository;

  final VoidCallback onChanged;

  final bool _observeLifecycle;

  final Stopwatch _clock = Stopwatch();

  Timer? _worker;

  FocusSessionRecord? _session;

  List<FocusSessionRecord> _history = const [];

  String? _token;

  String? _error;

  bool _busy = false;

  bool _initialized = false;

  bool _foreground = true;

  bool _disposed = false;

  bool _verified = false;

  bool _interruptPending = false;

  FocusSessionRecord? get session => _session;

  List<FocusSessionRecord> get history =>
      List.unmodifiable(_history);

  String? get error => _error;

  bool get busy => _busy;

  bool get initialized => _initialized;

  bool get foreground => _foreground;

  bool get owned =>
      _session?.active == true &&
      _token != null &&
      _verified;

  bool get canControl =>
      owned && _foreground && !_busy;

  bool get canStart =>
      _initialized &&
      _verified &&
      _foreground &&
      !_busy &&
      _session?.active != true;

  int get displayMillis =>
      _session?.displayMillis(
        _clock.elapsed,
        owned: owned && _foreground,
      ) ??
      0;

  void _emit() {
    if (!_disposed) {
      notifyListeners();
    }
  }

  void _stopClock() {
    _clock.stop();
    _worker?.cancel();
    _worker = null;
  }

  void _scheduleHeartbeat() {
    _worker?.cancel();

    if (!owned || !_foreground || _disposed) {
      return;
    }

    _worker = Timer.periodic(
      ExecutionLimits.heartbeat,
      (_) {
        if (canControl) {
          unawaited(change('heartbeat'));
        }
      },
    );
  }

  void _accept(
    FocusSessionRecord value, {
    required String? token,
  }) {
    _session = value;

    _history = [
      value,
      ..._history.where((item) => item.id != value.id),
    ].take(ExecutionLimits.sessionHistorySize).toList();

    _token = value.active ? token : null;
    _verified = true;

    _clock
      ..stop()
      ..reset();

    if (owned && value.running && _foreground) {
      _clock.start();
    }

    _scheduleHeartbeat();
  }

  Future<void> _run(
    Future<void> Function() operation,
  ) async {
    if (_disposed || _busy) {
      return;
    }

    _busy = true;
    _error = null;
    _emit();

    try {
      await operation();
    } catch (error) {
      if (!_disposed) {
        _verified = false;
        _stopClock();
        _error = workspaceErrorMessage(error);
      }
    } finally {
      if (!_disposed) {
        _busy = false;
        _emit();

        if (_interruptPending) {
          _interruptPending = false;

          if (owned) {
            unawaited(change('interrupt'));
          }
        }
      }
    }
  }

  Future<void> refresh() async {
    await _run(() async {
      final previous = _session;
      final token = _token;

      final history = await repository.sessions();

      if (_disposed) {
        return;
      }

      _history = history;
      _initialized = true;

      FocusSessionRecord? active;

      for (final item in history) {
        if (item.active) {
          active = item;
          break;
        }
      }

      if (active == null) {
        _stopClock();
        _token = null;
        _session = history.firstOrNull;
        _verified = true;

        return;
      }

      final retainToken =
          previous?.id == active.id &&
          previous?.revision == active.revision;

      _accept(
        active,
        token: retainToken ? token : null,
      );

      if (!_foreground && owned) {
        _interruptPending = true;
      }
    });
  }

  Future<void> start({
    required String taskId,
    required int taskRevision,
    int? plannedMinutes,
    String? commitmentId,
  }) async {
    if (!canStart) {
      return;
    }

    await _run(() async {
      final value = await repository.start(
        taskId: taskId,
        taskRevision: taskRevision,
        plannedMinutes: plannedMinutes,
        commitmentId: commitmentId,
      );

      if (_disposed) {
        return;
      }

      _accept(value, token: value.leaseToken);

      if (!_foreground && owned) {
        _interruptPending = true;
      }

      onChanged();
    });
  }

  Future<void> change(String action) async {
    final current = _session;
    final token = _token;

    if (_disposed ||
        _busy ||
        !owned ||
        current == null ||
        token == null ||
        (!_foreground && action != 'interrupt')) {
      return;
    }

    await _run(() async {
      final next = await repository.change(
        id: current.id,
        revision: current.revision,
        token: token,
        action: action,
      );

      if (_disposed) {
        return;
      }

      _accept(next, token: next.leaseToken);

      if (!_foreground && owned) {
        _interruptPending = true;
      }

      if (action != 'heartbeat') {
        onChanged();
      }
    });
  }

  void setForeground(bool foreground) {
    if (_disposed || _foreground == foreground) {
      return;
    }

    _foreground = foreground;

    if (!foreground) {
      _stopClock();

      if (_busy) {
        _interruptPending = true;
      } else if (owned) {
        unawaited(change('interrupt'));
      }
    } else if (_initialized && !_busy) {
      unawaited(refresh());
    }

    _emit();
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    switch (state) {
      case AppLifecycleState.resumed:
        setForeground(true);

      case AppLifecycleState.hidden:
      case AppLifecycleState.paused:
      case AppLifecycleState.detached:
        setForeground(false);

      case AppLifecycleState.inactive:
        // A desktop focus change or permission dialog is not
        // itself evidence of application backgrounding.
        break;
    }
  }

  @override
  void dispose() {
    _disposed = true;

    _stopClock();
    _token = null;

    if (_observeLifecycle) {
      WidgetsBinding.instance.removeObserver(this);
    }

    super.dispose();
  }
}
