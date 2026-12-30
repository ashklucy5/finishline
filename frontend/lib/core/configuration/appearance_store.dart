import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../../design_system/theme/appearance.dart';
import '../../design_system/tokens/colors.dart';

abstract interface class AppearanceStore {
  Future<AppearanceSettings?> read();

  Future<void> write(AppearanceSettings settings);
}

abstract final class AppearanceCodec {
  static const int version = 1;

  static String encode(AppearanceSettings settings) {
    return jsonEncode({
      'version': version,
      'family': settings.family.name,
      'mode': settings.mode.name,
      'motion': settings.motion.name,
      'ambientMotion': settings.ambientMotion,
      'reduceTransparency': settings.reduceTransparency,
      'compactDensity': settings.compactDensity,
      'fontPercent': settings.fontPercent,
    });
  }

  static AppearanceSettings decode(String source) {
    final decoded = jsonDecode(source);

    if (decoded is! Map<String, dynamic> ||
        decoded['version'] != version ||
        decoded['ambientMotion'] is! bool ||
        decoded['reduceTransparency'] is! bool) {
      throw const FormatException(
        'Invalid appearance preferences.',
      );
    }

    T readEnum<T extends Enum>(
      List<T> values,
      String key,
    ) {
      final value = decoded[key];

      for (final entry in values) {
        if (entry.name == value) {
          return entry;
        }
      }

      throw FormatException(
        'Unsupported appearance preference: $key',
      );
    }

    final compact = decoded.containsKey('compactDensity')
        ? decoded['compactDensity']
        : false;

    final percent = decoded.containsKey('fontPercent')
        ? decoded['fontPercent']
        : 100;

    if (compact is! bool) {
      throw const FormatException(
        'Invalid compact density preference.',
      );
    }

    if (percent is! int ||
        !AppearanceSettings.supportedFontPercentages
            .contains(percent)) {
      throw const FormatException(
        'Invalid font percentage.',
      );
    }

    return AppearanceSettings(
      family: readEnum(ThemeFamily.values, 'family'),
      mode: readEnum(ThemeMode.values, 'mode'),
      motion: readEnum(MotionPreference.values, 'motion'),
      ambientMotion: decoded['ambientMotion'] as bool,
      reduceTransparency:
          decoded['reduceTransparency'] as bool,
      compactDensity: compact,
      fontPercent: percent,
    );
  }
}

final class DeviceAppearanceStore
    implements AppearanceStore {
  DeviceAppearanceStore(this._preferences);

  static const _key = 'finishline.appearance.v1';

  final SharedPreferencesAsync _preferences;

  @override
  Future<AppearanceSettings?> read() async {
    final raw = await _preferences.getString(_key);

    return raw == null ? null : AppearanceCodec.decode(raw);
  }

  @override
  Future<void> write(AppearanceSettings settings) {
    return _preferences.setString(
      _key,
      AppearanceCodec.encode(settings),
    );
  }
}

@immutable
class AppearanceLoad {
  const AppearanceLoad({
    this.settings = const AppearanceSettings(),
    this.failed = false,
  });

  final AppearanceSettings settings;
  final bool failed;
}

Future<AppearanceLoad> loadAppearance(
  AppearanceStore store,
) async {
  try {
    final settings = await store.read();

    return AppearanceLoad(
      settings: settings ?? const AppearanceSettings(),
    );
  } catch (_) {
    return const AppearanceLoad(failed: true);
  }
}

enum AppearanceSaveStatus {
  idle,
  saving,
  saved,
  readFailed,
  writeFailed,
}

final class AppearancePersistence
    extends ValueNotifier<AppearanceSaveStatus> {
  AppearancePersistence({
    required AppearanceStore store,
    bool initialReadFailed = false,
  })  : _store = store,
        super(
          initialReadFailed
              ? AppearanceSaveStatus.readFailed
              : AppearanceSaveStatus.idle,
        );

  final AppearanceStore _store;

  Future<void> _queue = Future<void>.value();

  int _revision = 0;
  bool _disposed = false;

  Future<void> save(AppearanceSettings settings) {
    if (_disposed) {
      return Future<void>.value();
    }

    final revision = ++_revision;

    value = AppearanceSaveStatus.saving;

    _queue = _queue.then((_) async {
      try {
        await _store.write(settings);

        if (!_disposed && revision == _revision) {
          value = AppearanceSaveStatus.saved;
        }
      } catch (_) {
        if (!_disposed && revision == _revision) {
          value = AppearanceSaveStatus.writeFailed;
        }
      }
    });

    return _queue;
  }

  Future<void> flush() {
    return _queue;
  }

  @override
  void dispose() {
    _disposed = true;
    super.dispose();
  }
}
