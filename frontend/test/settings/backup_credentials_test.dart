import 'dart:convert';

import 'package:finishline/core/native/profile_recovery.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('generated export credentials satisfy the password contract', () {
    final first = PortableCredential.generatePassword();

    final second = PortableCredential.generatePassword();

    expect(first, isNot(second));

    expect(base64Url.decode(first), hasLength(32));

    final encoded = PortableCredential.encode(first, kind: 1);

    try {
      expect(utf8.decode(encoded), first);
    } finally {
      encoded.fillRange(0, encoded.length, 0);
    }
  });
}
