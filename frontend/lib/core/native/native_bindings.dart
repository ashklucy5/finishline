import 'dart:convert';
import 'dart:ffi';
import 'dart:isolate';
import 'dart:typed_data';

import 'package:ffi/ffi.dart';

import 'native_protocol.dart';

typedef _VersionNative = Uint32 Function();
typedef _VersionDart = int Function();

typedef _InitializeWindowsNative = Int32 Function(Pointer<Uint8>, UintPtr);

typedef _InitializeWindowsDart = int Function(Pointer<Uint8>, int);

typedef _CallNative =
    Int32 Function(
      Pointer<Uint8>,
      UintPtr,
      Pointer<Pointer<Uint8>>,
      Pointer<UintPtr>,
    );

typedef _CallDart =
    int Function(
      Pointer<Uint8>,
      int,
      Pointer<Pointer<Uint8>>,
      Pointer<UintPtr>,
    );

typedef _FreeNative = Void Function(Pointer<Uint8>);
typedef _FreeDart = void Function(Pointer<Uint8>);

typedef _CancelNative = Int32 Function(Pointer<Uint8>, UintPtr);

typedef _CancelDart = int Function(Pointer<Uint8>, int);

typedef _ShutdownNative = Int32 Function();
typedef _ShutdownDart = int Function();

final class NativeBindings {
  NativeBindings(String libraryPath)
    : _library = DynamicLibrary.open(libraryPath);

  final DynamicLibrary _library;

  late final _version = _library.lookupFunction<_VersionNative, _VersionDart>(
    'FLVersion',
  );

  late final _initializeWindows = _library
      .lookupFunction<_InitializeWindowsNative, _InitializeWindowsDart>(
        'FLInitializeWindows',
      );

  late final _call = _library.lookupFunction<_CallNative, _CallDart>('FLCall');

  late final _free = _library.lookupFunction<_FreeNative, _FreeDart>('FLFree');

  late final _cancel = _library.lookupFunction<_CancelNative, _CancelDart>(
    'FLCancel',
  );

  late final _shutdown = _library
      .lookupFunction<_ShutdownNative, _ShutdownDart>('FLShutdown');

  int version() => _version();

  void initializeWindows(String directory) {
    final bytes = utf8.encode(directory);

    if (bytes.isEmpty || bytes.length > 32768) {
      throw const NativeFailure(
        'invalid_directory',
        'Invalid Windows application directory.',
      );
    }

    using((arena) {
      final input = arena<Uint8>(bytes.length);

      input.asTypedList(bytes.length).setAll(0, bytes);

      try {
        final status = _initializeWindows(input, bytes.length);

        if (status != 0) {
          throw NativeFailure(
            'initialization_failed',
            'Windows native initialization failed.',
            status: status,
          );
        }
      } finally {
        input.asTypedList(bytes.length).fillRange(0, bytes.length, 0);
      }
    });
  }

  Object? call(NativeRequest request) {
    final bytes = request.encode();

    return using((arena) {
      final input = arena<Uint8>(bytes.length);
      final output = arena<Pointer<Uint8>>();
      final outputLength = arena<UintPtr>();

      input.asTypedList(bytes.length).setAll(0, bytes);

      output.value = nullptr;
      outputLength.value = 0;

      try {
        final status = _call(input, bytes.length, output, outputLength);

        if (status != 0) {
          throw NativeFailure(
            'native_call_failed',
            'The native dispatcher call failed.',
            status: status,
          );
        }

        final length = outputLength.value;

        if (output.value == nullptr ||
            length < 1 ||
            length > NativeProtocol.maxResponseBytes) {
          throw const NativeFailure(
            'invalid_response',
            'The native dispatcher returned an invalid buffer.',
          );
        }

        final response = Uint8List.fromList(output.value.asTypedList(length));

        try {
          return decodeNativeResponse(response, request.requestId);
        } finally {
          response.fillRange(0, response.length, 0);
        }
      } finally {
        if (output.value != nullptr) {
          _free(output.value);
        }

        input.asTypedList(bytes.length).fillRange(0, bytes.length, 0);
        bytes.fillRange(0, bytes.length, 0);
      }
    });
  }

  bool cancel(String requestId) {
    final bytes = utf8.encode(requestId);

    if (bytes.isEmpty || bytes.length > 64) {
      throw const NativeFailure(
        'invalid_argument',
        'Invalid cancellation request identifier.',
      );
    }

    return using((arena) {
      final input = arena<Uint8>(bytes.length);

      input.asTypedList(bytes.length).setAll(0, bytes);

      final status = _cancel(input, bytes.length);

      if (status < 0) {
        throw NativeFailure(
          'cancel_failed',
          'Native cancellation failed.',
          status: status,
        );
      }

      return status == 1;
    });
  }

  void shutdown() {
    final status = _shutdown();

    if (status != 0) {
      throw NativeFailure(
        'shutdown_failed',
        'Native runtime shutdown failed.',
        status: status,
      );
    }
  }
}

Future<int> nativeVersionInBackground(String libraryPath) {
  return Isolate.run(() => NativeBindings(libraryPath).version());
}

Future<void> initializeWindowsInBackground(
  String libraryPath,
  String directory,
) {
  return Isolate.run(
    () => NativeBindings(libraryPath).initializeWindows(directory),
  );
}

Future<Object?> nativeCallInBackground(
  String libraryPath,
  NativeRequest request,
) {
  return Isolate.run(() => NativeBindings(libraryPath).call(request));
}

Future<bool> nativeCancelInBackground(String libraryPath, String requestId) {
  return Isolate.run(() => NativeBindings(libraryPath).cancel(requestId));
}

Future<void> nativeShutdownInBackground(String libraryPath) {
  return Isolate.run(() => NativeBindings(libraryPath).shutdown());
}
