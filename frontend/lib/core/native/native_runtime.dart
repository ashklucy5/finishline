import 'dart:io';
import 'dart:math';

import 'package:flutter/services.dart';
import 'package:path/path.dart' as p;
import '../diagnostics/app_performance.dart';
import 'native_bindings.dart';
import 'native_protocol.dart';
import 'desktop_data_directory.dart';

enum RuntimePhase { stopped, opening, ready, closing, faulted }

final class NativeRuntime {
  static const _androidChannel = MethodChannel(
    'com.finishline.app/native_runtime',
  );

  RuntimePhase _phase = RuntimePhase.stopped;

  NativeCapabilities? _capabilities;
  String? _libraryPath;

  bool _ownsRuntime = false;

  Future<NativeCapabilities>? _opening;
  Future<void>? _closing;

  Future<Object?>? _activeCall;
  String? _activeRequestId;

  int _sequence = 0;

  RuntimePhase get phase => _phase;

  NativeCapabilities? get capabilities => _capabilities;

  String _requestId() {
    _sequence++;

    final timestamp = DateTime.now().microsecondsSinceEpoch;
    final random = Random.secure().nextInt(1 << 31);

    return 'fl-$timestamp-$random-$_sequence';
  }

  String _resolveLibrary() {
    if (Platform.isAndroid) {
      return 'libfinishline.so';
    }

    if (Platform.isWindows) {
      final path = p.join(
        p.dirname(Platform.resolvedExecutable),
        'finishline.dll',
      );

      if (!File(path).existsSync()) {
        throw const NativeFailure(
          'library_missing',
          'The FINISHLINE native library is missing.',
        );
      }

      return path;
    }

    throw const NativeFailure(
      'unsupported_platform',
      'This platform is not supported.',
    );
  }

  Future<NativeCapabilities> open() async {
    if (_phase == RuntimePhase.ready) {
      return _capabilities!;
    }

    final existing = _opening;

    if (existing != null) {
      return existing;
    }

    if (_phase != RuntimePhase.stopped) {
      throw const NativeFailure(
        'runtime_unavailable',
        'The runtime cannot be initialized in its current state.',
      );
    }

    _phase = RuntimePhase.opening;

    final opening = AppPerformance.measure(
      'native_runtime_open',
      _openInternal,
    );

    _opening = opening;

    try {
      return await opening;
    } finally {
      _opening = null;
    }
  }

  Future<NativeCapabilities> _openInternal() async {
    try {
      final libraryPath = _resolveLibrary();

      _libraryPath = libraryPath;

      if (Platform.isWindows) {
        final version = await nativeVersionInBackground(libraryPath);

        _verifyVersion(version);

        // Explicit directory required during integration.
        // This prevents accidentally opening the existing live database.
        final directory = DesktopDataDirectory.resolve(
          override: const String.fromEnvironment('FINISHLINE_DATA_DIR'),
          localAppData: Platform.environment['LOCALAPPDATA'],
        );

        if (directory.isEmpty || !p.isAbsolute(directory)) {
          throw const NativeFailure(
            'invalid_directory',
            'Start FINISHLINE with an explicit absolute data directory.',
          );
        }

        await initializeWindowsInBackground(libraryPath, directory);

        _ownsRuntime = true;
      } else if (Platform.isAndroid) {
        await _invokeAndroidLifecycle('initialize');

        _ownsRuntime = true;

        final version = await nativeVersionInBackground(libraryPath);

        _verifyVersion(version);
      }

      final result = await nativeCallInBackground(
        libraryPath,
        NativeRequest(requestId: _requestId(), action: 'api.describe'),
      );

      final capabilities = NativeCapabilities.fromJson(result);

      _capabilities = capabilities;
      _phase = RuntimePhase.ready;

      return capabilities;
    } catch (_) {
      _capabilities = null;

      if (_ownsRuntime) {
        try {
          await _shutdownOwnedRuntime();
        } catch (_) {
          _phase = RuntimePhase.faulted;

          throw const NativeFailure(
            'runtime_faulted',
            'Initialization failed and runtime cleanup could not be verified.',
          );
        }
      }

      _libraryPath = null;
      _phase = RuntimePhase.stopped;

      rethrow;
    }
  }

  void _verifyVersion(int version) {
    if (version != NativeProtocol.version) {
      throw const NativeFailure(
        'unsupported_version',
        'The installed Go library uses an unsupported protocol.',
      );
    }
  }

  Future<void> _invokeAndroidLifecycle(String method) async {
    final int? status;

    try {
      status = await _androidChannel.invokeMethod<int>(method);
    } on PlatformException {
      throw NativeFailure(
        'android_runtime_failed',
        'Android native $method failed.',
      );
    }

    if (status != 0) {
      throw NativeFailure(
        'android_runtime_failed',
        'Android native $method failed.',
        status: status,
      );
    }
  }

  Future<Object?> call(
    String action, {
    Map<String, Object?> params = const {},
    int timeoutMs = NativeProtocol.defaultTimeoutMs,
  }) async {
    final capabilities = _capabilities;
    final library = _libraryPath;

    if (_phase != RuntimePhase.ready ||
        capabilities == null ||
        library == null) {
      throw const NativeFailure(
        'unavailable',
        'The native runtime is not ready.',
      );
    }

    if (!capabilities.supports(action)) {
      throw const NativeFailure(
        'unknown_action',
        'The requested native operation is not supported.',
      );
    }

    if (_activeCall != null) {
      throw const NativeFailure(
        'busy',
        'Another native operation is already active.',
      );
    }

    if (timeoutMs < 1 || timeoutMs > capabilities.maxTimeoutMs) {
      throw const NativeFailure(
        'invalid_argument',
        'Invalid operation timeout.',
      );
    }

    final request = NativeRequest(
      requestId: _requestId(),
      action: action,
      params: params,
      timeoutMs: timeoutMs,
    );

    final future = nativeCallInBackground(library, request);

    _activeRequestId = request.requestId;
    _activeCall = future;

    try {
      return await future;
    } finally {
      if (identical(_activeCall, future)) {
        _activeCall = null;
        _activeRequestId = null;
      }
    }
  }

  Future<bool> cancelActive() async {
    final library = _libraryPath;
    final requestId = _activeRequestId;

    if (library == null || requestId == null) {
      return false;
    }

    return nativeCancelInBackground(library, requestId);
  }

  Future<void> close() async {
    final opening = _opening;

    if (opening != null) {
      try {
        await opening;
      } catch (_) {
        // Initialization already handles its own cleanup.
      }
    }

    final existing = _closing;

    if (existing != null) {
      return existing;
    }

    if (!_ownsRuntime) {
      _phase = RuntimePhase.stopped;
      return;
    }

    _phase = RuntimePhase.closing;

    final closing = _closeInternal();

    _closing = closing;

    try {
      await closing;
    } finally {
      _closing = null;
    }
  }

  Future<void> _closeInternal() async {
    final active = _activeCall;

    if (active != null) {
      try {
        await cancelActive();
      } catch (_) {
        // Shutdown must still wait for the actual call to finish.
      }

      try {
        await active;
      } catch (_) {
        // The operation has finished with an error.
      }
    }

    try {
      await _shutdownOwnedRuntime();

      _capabilities = null;
      _libraryPath = null;
      _activeRequestId = null;
      _activeCall = null;

      _phase = RuntimePhase.stopped;
    } catch (_) {
      _phase = RuntimePhase.faulted;
      rethrow;
    }
  }

  Future<void> _shutdownOwnedRuntime() async {
    if (!_ownsRuntime) {
      return;
    }

    if (Platform.isAndroid) {
      await _invokeAndroidLifecycle('shutdown');
    } else {
      await nativeShutdownInBackground(_libraryPath!);
    }

    _ownsRuntime = false;
  }
}
