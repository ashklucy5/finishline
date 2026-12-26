import 'dart:io';

import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

enum NotificationAccessStatus { unsupported, allowed, denied }

class NotificationAccess {
  const NotificationAccess();

  static const MethodChannel _channel = MethodChannel(
    'com.finishline.app/native_runtime',
  );

  bool get supported => Platform.isAndroid;

  NotificationAccessStatus _decode(Object? value) {
    if (value is bool) {
      return value
          ? NotificationAccessStatus.allowed
          : NotificationAccessStatus.denied;
    }

    if (value is Map) {
      final enabled = value['enabled'] ?? value['allowed'] ?? value['granted'];

      if (enabled is bool) {
        return enabled
            ? NotificationAccessStatus.allowed
            : NotificationAccessStatus.denied;
      }
    }

    return switch (value) {
      'allowed' || 'granted' => NotificationAccessStatus.allowed,
      'denied' || 'disabled' => NotificationAccessStatus.denied,
      _ => throw const FormatException(
        'Invalid notification permission response.',
      ),
    };
  }

  Future<NotificationAccessStatus> status() async {
    if (!supported) {
      return NotificationAccessStatus.unsupported;
    }

    final value = await _channel.invokeMethod<Object?>('notifications.status');

    return _decode(value);
  }

  Future<NotificationAccessStatus> request() async {
    if (!supported) {
      return NotificationAccessStatus.unsupported;
    }

    await _channel.invokeMethod<Object?>('notifications.request');

    return status();
  }

  Future<void> check() async {
    if (!supported) {
      return;
    }

    await _channel.invokeMethod<Object?>('notifications.check');
  }
}

final notificationAccessProvider = Provider<NotificationAccess>((ref) {
  return const NotificationAccess();
});
