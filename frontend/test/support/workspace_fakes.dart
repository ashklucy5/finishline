import 'dart:async';

import 'package:finishline/core/configuration/appearance_store.dart';
import 'package:finishline/core/native/native_protocol.dart';
import 'package:finishline/core/native/native_runtime.dart';
import 'package:finishline/design_system/theme/appearance.dart';
import 'package:finishline/features/runtime/runtime_controller.dart';

final class MemoryAppearanceStore implements AppearanceStore {
  MemoryAppearanceStore([this.current]);

  AppearanceSettings? current;

  final List<AppearanceSettings> writes = [];

  bool failReads = false;
  bool failWrites = false;

  @override
  Future<AppearanceSettings?> read() async {
    if (failReads) {
      throw StateError('Test preference read failure.');
    }

    return current;
  }

  @override
  Future<void> write(AppearanceSettings settings) async {
    if (failWrites) {
      throw StateError('Test preference write failure.');
    }

    writes.add(settings);

    current = settings;
  }
}

final class FakeRuntimeGateway implements RuntimeGateway {
  static const capabilities = NativeCapabilities(
    protocolVersion: 1,
    actions: ['api.describe'],
    maxRequestBytes: NativeProtocol.maxRequestBytes,
    maxResponseBytes: NativeProtocol.maxResponseBytes,
    maxConcurrentRequests: 8,
    defaultTimeoutMs: NativeProtocol.defaultTimeoutMs,
    maxTimeoutMs: NativeProtocol.maxTimeoutMs,
  );

  RuntimePhase _phase = RuntimePhase.stopped;

  int openCalls = 0;
  int closeCalls = 0;

  Object? openError;
  Object? closeError;

  bool faultOnOpen = false;

  Completer<void>? openingGate;

  @override
  RuntimePhase get phase => _phase;

  @override
  Future<NativeCapabilities> open() async {
    openCalls++;

    _phase = RuntimePhase.opening;

    final gate = openingGate;

    if (gate != null) {
      await gate.future;
    }

    final failure = openError;

    if (failure != null) {
      _phase = faultOnOpen ? RuntimePhase.faulted : RuntimePhase.stopped;

      throw failure;
    }

    _phase = RuntimePhase.ready;

    return capabilities;
  }

  @override
  Future<void> close() async {
    closeCalls++;

    _phase = RuntimePhase.closing;

    final failure = closeError;

    if (failure != null) {
      _phase = RuntimePhase.faulted;

      throw failure;
    }

    _phase = RuntimePhase.stopped;
  }
}
