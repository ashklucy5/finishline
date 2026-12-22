import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/native/native_protocol.dart';
import '../../core/native/native_runtime.dart';

final nativeRuntimeProvider = Provider<NativeRuntime>((ref) => NativeRuntime());

abstract interface class RuntimeGateway {
  RuntimePhase get phase;

  Future<NativeCapabilities> open();

  Future<void> close();
}

final class LocalRuntimeGateway implements RuntimeGateway {
  const LocalRuntimeGateway(this._runtime);

  final NativeRuntime _runtime;

  @override
  RuntimePhase get phase => _runtime.phase;

  @override
  Future<NativeCapabilities> open() {
    return _runtime.open();
  }

  @override
  Future<void> close() {
    return _runtime.close();
  }
}

final runtimeGatewayProvider = Provider<RuntimeGateway>(
  (ref) => LocalRuntimeGateway(ref.watch(nativeRuntimeProvider)),
);

enum RuntimeStatus {
  disconnected,
  connecting,
  connected,
  disconnecting,
  failed,
}

final class RuntimeState {
  const RuntimeState({
    required this.status,
    this.capabilities,
    this.failure,
    this.requiresReset = false,
  });

  const RuntimeState.disconnected() : this(status: RuntimeStatus.disconnected);

  final RuntimeStatus status;
  final NativeCapabilities? capabilities;
  final NativeFailure? failure;
  final bool requiresReset;

  bool get ready => status == RuntimeStatus.connected && capabilities != null;

  bool get busy =>
      status == RuntimeStatus.connecting ||
      status == RuntimeStatus.disconnecting;

  bool get canConnect =>
      status == RuntimeStatus.disconnected ||
      (status == RuntimeStatus.failed && !requiresReset);
}

final runtimeControllerProvider =
    NotifierProvider<RuntimeController, RuntimeState>(RuntimeController.new);

final class RuntimeController extends Notifier<RuntimeState> {
  Future<void>? _opening;
  Future<bool>? _closing;

  int _generation = 0;

  @override
  RuntimeState build() {
    return const RuntimeState.disconnected();
  }

  Future<void> connect() async {
    if (!state.canConnect || _closing != null) {
      return;
    }

    final gateway = ref.read(runtimeGatewayProvider);
    final generation = ++_generation;

    state = const RuntimeState(status: RuntimeStatus.connecting);

    final opening = _connectInternal(gateway, generation);

    _opening = opening;

    try {
      await opening;
    } finally {
      if (identical(_opening, opening)) {
        _opening = null;
      }
    }
  }

  Future<void> _connectInternal(RuntimeGateway gateway, int generation) async {
    try {
      final capabilities = await gateway.open();

      if (!_isCurrent(generation)) {
        return;
      }

      state = RuntimeState(
        status: RuntimeStatus.connected,
        capabilities: capabilities,
      );
    } catch (error) {
      if (!_isCurrent(generation)) {
        return;
      }

      state = RuntimeState(
        status: RuntimeStatus.failed,
        failure: _safeFailure(error),
        requiresReset: gateway.phase == RuntimePhase.faulted,
      );
    }
  }

  Future<bool> disconnect() async {
    final existing = _closing;

    if (existing != null) {
      return existing;
    }

    if (state.status == RuntimeStatus.disconnected) {
      return true;
    }

    final gateway = ref.read(runtimeGatewayProvider);
    final generation = ++_generation;
    final opening = _opening;

    state = const RuntimeState(status: RuntimeStatus.disconnecting);

    final closing = _disconnectInternal(gateway, opening, generation);

    _closing = closing;

    try {
      return await closing;
    } finally {
      if (identical(_closing, closing)) {
        _closing = null;
      }
    }
  }

  Future<bool> _disconnectInternal(
    RuntimeGateway gateway,
    Future<void>? opening,
    int generation,
  ) async {
    try {
      if (opening != null) {
        await opening;
      }

      await gateway.close();

      if (_isCurrent(generation)) {
        state = const RuntimeState.disconnected();
      }

      return true;
    } catch (error) {
      if (_isCurrent(generation)) {
        state = RuntimeState(
          status: RuntimeStatus.failed,
          failure: _safeFailure(error),
          requiresReset: true,
        );
      }

      return false;
    }
  }

  bool _isCurrent(int generation) {
    return ref.mounted && generation == _generation;
  }

  NativeFailure _safeFailure(Object error) {
    if (error is NativeFailure) {
      return error;
    }

    return const NativeFailure(
      'runtime_failed',
      'The local runtime could not complete the operation.',
    );
  }
}
