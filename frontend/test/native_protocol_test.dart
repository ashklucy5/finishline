import 'dart:convert';
import 'dart:typed_data';

import 'package:finishline/core/native/native_protocol.dart';
import 'package:flutter_test/flutter_test.dart';

Uint8List encodeJson(Object? value) {
  return Uint8List.fromList(utf8.encode(jsonEncode(value)));
}

void main() {
  test('encodes a versioned native request', () {
    const request = NativeRequest(
      requestId: 'request-123',
      action: 'api.describe',
    );

    final decoded = jsonDecode(utf8.decode(request.encode()));

    expect(decoded['version'], 1);
    expect(decoded['request_id'], 'request-123');
    expect(decoded['action'], 'api.describe');
    expect(decoded['params'], isEmpty);
    expect(decoded['timeout_ms'], 30000);
  });

  test('rejects invalid native request identifiers', () {
    const request = NativeRequest(
      requestId: 'invalid identifier',
      action: 'api.describe',
    );

    expect(request.encode, throwsA(isA<NativeFailure>()));
  });

  test('decodes a correlated native response', () {
    final response = encodeJson({
      'version': 1,
      'request_id': 'request-123',
      'ok': true,
      'result': {'protocol_version': 1},
    });

    final result = decodeNativeResponse(response, 'request-123');

    expect(result, {'protocol_version': 1});
  });

  test('rejects mismatched response identifiers', () {
    final response = encodeJson({
      'version': 1,
      'request_id': 'different-request',
      'ok': true,
      'result': {},
    });

    expect(
      () => decodeNativeResponse(response, 'request-123'),
      throwsA(isA<NativeFailure>()),
    );
  });

  test('preserves Go dispatcher error codes', () {
    final response = encodeJson({
      'version': 1,
      'request_id': 'request-123',
      'ok': false,
      'error': {
        'code': 'conflict',
        'message': 'The requested operation conflicts with current data.',
      },
    });

    expect(
      () => decodeNativeResponse(response, 'request-123'),
      throwsA(
        isA<NativeFailure>().having((error) => error.code, 'code', 'conflict'),
      ),
    );
  });

  test('validates the actual capability schema', () {
    final capabilities = NativeCapabilities.fromJson({
      'protocol_version': 1,
      'actions': ['api.describe', 'capture.analyze'],
      'max_request_bytes': 1024 * 1024,
      'max_response_bytes': 4 * 1024 * 1024,
      'max_concurrent_requests': 8,
      'default_timeout_ms': 30000,
      'max_timeout_ms': 120000,
    });

    expect(capabilities.protocolVersion, 1);
    expect(capabilities.supports('capture.analyze'), isTrue);
    expect(capabilities.supports('unknown.action'), isFalse);
  });
}
