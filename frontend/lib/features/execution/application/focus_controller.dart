import 'dart:async';

import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/legacy.dart';

import '../../workspace/presentation/workspace_screen.dart'
    show workspaceChangesProvider;
import '../domain/execution_data.dart';
import 'execution_repository.dart';

final focusControllerProvider = ChangeNotifierProvider<FocusController>((ref) {
  return FocusController(
    repository: ref.watch(executionRepositoryProvider),
    onChanged: () {
      if (ref.mounted) {
        ref.read(workspaceChangesProvider.notifier).changed();
      }
    },
  );
});

class FocusController extends ChangeNotifier with WidgetsBindingObserver {
  FocusController({required this.repository, VoidCallback? onChanged})
    : _onChanged = onChanged {
    final lifecycle = WidgetsBinding.instance.lifecycleState;

    _foreground = lifecycle == null || lifecycle == AppLifecycleState.resumed;

    WidgetsBinding.instance.addObserver(this);

    _heartbeat = Timer.periodic(ExecutionLimits.heartbeat, (_) => _tick());
  }

  final ExecutionRepository repository;
  final VoidCallback? _onChanged;

  final Stopwatch _observation = Stopwatch();

  Timer? _heartbeat;

  FocusSession? _session;

  List<FocusSession> _history = const [];

  String? _token;
  Object? _error;

  bool _busy = false;
  bool _loaded = false;
  bool _foreground = true;
  bool _disposed = false;

  FocusSession? get session => _session;

  FocusSession? get active => _session;

  List<FocusSession> get history => _history;

  Object? get error => _error;

  bool get busy => _busy;

  bool get loaded => _loaded;

  bool get foreground => _foreground;

  bool get ownsLease {
    final session = _session;
    final token = _token;
    final expiry = session?.leaseExpires;

    if (session == null ||
        token == null ||
        token.isEmpty ||
        expiry == null ||
        !session.status.active) {
      return false;
    }

    final allowance = expiry.difference(session.observedAt);

    return allowance > Duration.zero && _observation.elapsed < allowance;
  }

  bool get canControl => !_disposed && !_busy && _foreground && ownsLease;

  Duration get displayedEffort {
    final session = _session;

    if (session == null) {
      return Duration.zero;
    }

    return session.displayEffort(
      sinceObservation: _observation.elapsed,
      foreground: _foreground,
      ownsLease: ownsLease,
    );
  }

  int get displayMillis => displayedEffort.inMilliseconds;

  void _notify() {
    if (!_disposed) {
      notifyListeners();
    }
  }

  void _begin() {
    _busy = true;
    _error = null;

    _notify();
  }

  void _finish() {
    if (_disposed) {
      return;
    }

    _busy = false;

    _notify();

    if (!_foreground && ownsLease) {
      unawaited(change('interrupt'));
    }
  }

  void _observe() {
    _observation
      ..reset()
      ..start();
  }

  void _remember(FocusSession value) {
    _history = List.unmodifiable(
      [
        value,
        for (final item in _history)
          if (item.id != value.id) item,
      ].take(ExecutionLimits.historyLimit),
    );
  }

  void _accept(FocusSession value, {required bool ownsResult}) {
    _remember(value);

    if (value.status.active) {
      _session = value;

      if (ownsResult) {
        _token = value.leaseToken;
      }

      _observe();
    } else {
      _session = null;
      _token = null;

      _observation.stop();
    }

    _loaded = true;
  }

  Future<void> refresh() async {
    if (_disposed || _busy) {
      return;
    }

    _begin();

    try {
      final records = await repository.sessions();

      if (_disposed) {
        return;
      }

      final activeSessions = records
          .where((item) => item.status.active)
          .toList();

      if (activeSessions.length > 1) {
        throw const FormatException(
          'Multiple active focus sessions were returned.',
        );
      }

      final previous = _session;

      final current = activeSessions.isEmpty ? null : activeSessions.single;

      _history = records;

      final sameObservation =
          previous != null &&
          current != null &&
          previous.id == current.id &&
          previous.revision == current.revision &&
          previous.observedAt == current.observedAt;

      if (!sameObservation) {
        _token = null;

        _observe();
      }

      _session = current;

      if (current == null) {
        _token = null;

        _observation.stop();
      }

      _loaded = true;
    } catch (error) {
      if (!_disposed) {
        _error = error;
      }
    } finally {
      _finish();
    }
  }

  Future<bool> start({
    required String taskId,
    required int taskRevision,
    String? commitmentId,
    int? plannedMinutes,
  }) async {
    if (_disposed || _busy || !_loaded || !_foreground || _session != null) {
      return false;
    }

    _begin();

    try {
      final value = await repository.start(
        taskId: taskId,
        taskRevision: taskRevision,
        commitmentId: commitmentId,
        plannedMinutes: plannedMinutes,
      );

      if (_disposed) {
        return false;
      }

      if (!value.status.active ||
          value.leaseToken == null ||
          value.leaseToken!.isEmpty) {
        throw const FormatException(
          'Focus initialization did not return '
          'a usable session lease.',
        );
      }

      _accept(value, ownsResult: true);

      _onChanged?.call();

      return true;
    } catch (error) {
      if (!_disposed) {
        _error = error;

        // A failed response may have followed a committed
        // native operation. Reload before starting again.
        _loaded = false;
        _token = null;
      }

      return false;
    } finally {
      _finish();
    }
  }

  Future<bool> change(String action) async {
    final current = _session;
    final token = _token;

    if (_disposed || _busy || !ownsLease || current == null || token == null) {
      return false;
    }

    if (!_foreground && action != 'interrupt') {
      return false;
    }

    if (!const {
      'heartbeat',
      'pause',
      'resume',
      'end',
      'interrupt',
    }.contains(action)) {
      throw ArgumentError.value(
        action,
        'action',
        'Unsupported focus transition.',
      );
    }

    _begin();

    try {
      final updated = await repository.change(
        session: current,
        token: token,
        action: action,
      );

      if (_disposed) {
        return false;
      }

      if (updated.id != current.id || updated.revision <= current.revision) {
        throw const FormatException(
          'The native focus transition could not be verified.',
        );
      }

      _accept(updated, ownsResult: true);

      if (action != 'heartbeat') {
        _onChanged?.call();
      }

      return true;
    } catch (error) {
      if (!_disposed) {
        _error = error;

        // Never assume that a failed or interrupted transport
        // retained the previous native revision.
        _token = null;
        _loaded = false;

        _observation.stop();
      }

      return false;
    } finally {
      _finish();
    }
  }

  void _tick() {
    if (_disposed || !_foreground || _busy) {
      return;
    }

    if (ownsLease) {
      unawaited(change('heartbeat'));

      return;
    }

    if (_session != null) {
      unawaited(refresh());
    }
  }

  void setForeground(bool value) {
    if (_disposed || _foreground == value) {
      return;
    }

    _foreground = value;

    _notify();

    if (!value) {
      if (ownsLease && !_busy) {
        unawaited(change('interrupt'));
      }

      return;
    }

    if (!_busy && _loaded) {
      unawaited(refresh());
    }
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    setForeground(state == AppLifecycleState.resumed);
  }

  Future<bool> interruptForShutdown() async {
    if (_busy) {
      return false;
    }

    if (!ownsLease) {
      return true;
    }

    return change('interrupt');
  }

  @override
  void dispose() {
    _disposed = true;

    _heartbeat?.cancel();
    _observation.stop();

    WidgetsBinding.instance.removeObserver(this);

    super.dispose();
  }
}
