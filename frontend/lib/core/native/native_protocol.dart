import 'dart:convert';
import 'dart:typed_data';

final class NativeProtocol {
  const NativeProtocol._();

  static const int version = 1;

  static const int maxRequestBytes = 1024 * 1024;
  static const int maxResponseBytes = 4 * 1024 * 1024;

  static const int defaultTimeoutMs = 30000;
  static const int maxTimeoutMs = 120000;
}

final class NativeFailure implements Exception {
  const NativeFailure(this.code, this.message, {this.status});

  final String code;
  final String message;
  final int? status;

  @override
  String toString() {
    final value = status;

    if (value == null) {
      return '$code: $message';
    }

    return '$code ($value): $message';
  }
}

final class NativeRequest {
  const NativeRequest({
    required this.requestId,
    required this.action,
    this.params = const {},
    this.timeoutMs = NativeProtocol.defaultTimeoutMs,
  });

  final String requestId;
  final String action;
  final Map<String, Object?> params;
  final int timeoutMs;

  Uint8List encode() {
    final validId = RegExp(r'^[a-zA-Z0-9_.-]{1,64}$');
    final validAction = RegExp(r'^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)*$');

    if (!validId.hasMatch(requestId) ||
        !validAction.hasMatch(action) ||
        action.length > 96 ||
        timeoutMs < 1 ||
        timeoutMs > NativeProtocol.maxTimeoutMs) {
      throw const NativeFailure('invalid_argument', 'Invalid native request.');
    }

    final bytes = Uint8List.fromList(
      utf8.encode(
        jsonEncode({
          'version': NativeProtocol.version,
          'request_id': requestId,
          'action': action,
          'timeout_ms': timeoutMs,
          'params': params,
        }),
      ),
    );

    if (bytes.length > NativeProtocol.maxRequestBytes) {
      throw const NativeFailure(
        'request_too_large',
        'The native request exceeds the supported size.',
      );
    }

    return bytes;
  }
}

Object? decodeNativeResponse(Uint8List bytes, String expectedRequestId) {
  if (bytes.isEmpty || bytes.length > NativeProtocol.maxResponseBytes) {
    throw const NativeFailure(
      'invalid_response',
      'Invalid native response size.',
    );
  }

  final Object? decoded;

  try {
    decoded = jsonDecode(utf8.decode(bytes));
  } on FormatException {
    throw const NativeFailure(
      'invalid_response',
      'The native response contains invalid JSON.',
    );
  }

  if (decoded is! Map<String, dynamic> ||
      decoded['version'] != NativeProtocol.version ||
      decoded['ok'] is! bool ||
      decoded['request_id'] is! String) {
    throw const NativeFailure(
      'invalid_response',
      'Invalid native response envelope.',
    );
  }

  final responseId = decoded['request_id'] as String;
  final ok = decoded['ok'] as bool;

  if (ok) {
    if (responseId != expectedRequestId ||
        !decoded.containsKey('result') ||
        decoded.containsKey('error')) {
      throw const NativeFailure(
        'invalid_response',
        'The native response does not match the request.',
      );
    }

    return decoded['result'];
  }

  final error = decoded['error'];

  if (error is! Map<String, dynamic> ||
      error['code'] is! String ||
      error['message'] is! String ||
      decoded.containsKey('result')) {
    throw const NativeFailure(
      'invalid_response',
      'Invalid native error envelope.',
    );
  }

  final code = error['code'] as String;

  final rejectedBeforeDispatch =
      responseId.isEmpty &&
      (code == 'invalid_argument' || code == 'request_too_large');

  if (responseId != expectedRequestId && !rejectedBeforeDispatch) {
    throw const NativeFailure(
      'invalid_response',
      'Native response correlation failed.',
    );
  }

  throw NativeFailure(code, error['message'] as String);
}

final class NativeCapabilities {
  const NativeCapabilities({
    required this.protocolVersion,
    required this.actions,
    required this.maxRequestBytes,
    required this.maxResponseBytes,
    required this.maxConcurrentRequests,
    required this.defaultTimeoutMs,
    required this.maxTimeoutMs,
  });

  final int protocolVersion;
  final List<String> actions;
  final int maxRequestBytes;
  final int maxResponseBytes;
  final int maxConcurrentRequests;
  final int defaultTimeoutMs;
  final int maxTimeoutMs;

  bool supports(String action) => actions.contains(action);

  factory NativeCapabilities.fromJson(Object? value) {
    if (value is! Map<String, dynamic>) {
      throw const NativeFailure(
        'invalid_response',
        'Invalid capability document.',
      );
    }

    int readPositiveInt(String key) {
      final field = value[key];

      if (field is! int || field < 1) {
        throw const NativeFailure(
          'invalid_response',
          'Invalid native capability value.',
        );
      }

      return field;
    }

    final rawActions = value['actions'];

    if (rawActions is! List || rawActions.any((action) => action is! String)) {
      throw const NativeFailure(
        'invalid_response',
        'Invalid native action catalog.',
      );
    }

    final capabilities = NativeCapabilities(
      protocolVersion: readPositiveInt('protocol_version'),
      actions: List<String>.unmodifiable(rawActions.cast<String>()),
      maxRequestBytes: readPositiveInt('max_request_bytes'),
      maxResponseBytes: readPositiveInt('max_response_bytes'),
      maxConcurrentRequests: readPositiveInt('max_concurrent_requests'),
      defaultTimeoutMs: readPositiveInt('default_timeout_ms'),
      maxTimeoutMs: readPositiveInt('max_timeout_ms'),
    );

    if (capabilities.protocolVersion != NativeProtocol.version ||
        capabilities.maxRequestBytes > NativeProtocol.maxRequestBytes ||
        capabilities.maxResponseBytes > NativeProtocol.maxResponseBytes ||
        capabilities.maxTimeoutMs > NativeProtocol.maxTimeoutMs ||
        capabilities.defaultTimeoutMs > capabilities.maxTimeoutMs ||
        !capabilities.supports('api.describe')) {
      throw const NativeFailure(
        'unsupported_version',
        'The native runtime is incompatible with this application.',
      );
    }

    return capabilities;
  }
}
