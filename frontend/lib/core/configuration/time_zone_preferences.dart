import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_timezone/flutter_timezone.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../time/calendar_time.dart';

enum TimeZoneMode { automatic, manual }

enum TimeZoneSaveStatus { idle, saving, saved, readFailed, writeFailed }

@immutable
class TimeZonePreferences {
  const TimeZonePreferences({
    this.mode = TimeZoneMode.automatic,
    this.manualZone,
  });

  final TimeZoneMode mode;
  final String? manualZone;
}

typedef DeviceTimeZoneDetector = Future<String?> Function();

const fallbackTimeZone = 'UTC';

String? supportedTimeZone(String? value) {
  final name = value?.trim();

  if (name == null || name.isEmpty || name == 'Local') {
    return null;
  }

  try {
    projectLocation(name);

    return name == 'Etc/UTC' ? fallbackTimeZone : name;
  } on FormatException {
    return null;
  }
}

Future<String?> detectDeviceTimeZone() async {
  final result = await FlutterTimezone.getLocalTimezone();

  return supportedTimeZone(result.identifier);
}

abstract interface class TimeZoneStore {
  Future<TimeZonePreferences?> read();

  Future<void> write(TimeZonePreferences preferences);
}

abstract final class TimeZonePreferenceCodec {
  static const int version = 1;

  static String encode(TimeZonePreferences preferences) {
    return jsonEncode({
      'version': version,
      'mode': preferences.mode.name,
      'manual_zone': preferences.manualZone,
    });
  }

  static TimeZonePreferences decode(String raw) {
    final decoded = jsonDecode(raw);

    if (decoded is! Map<String, dynamic> || decoded['version'] != version) {
      throw const FormatException('Unsupported time zone preferences.');
    }

    final mode = switch (decoded['mode']) {
      'automatic' => TimeZoneMode.automatic,
      'manual' => TimeZoneMode.manual,
      _ => throw const FormatException('Invalid time zone preference mode.'),
    };

    final rawManual = decoded['manual_zone'];

    if (rawManual != null && rawManual is! String) {
      throw const FormatException('Invalid saved time zone.');
    }

    final manual = supportedTimeZone(rawManual as String?);

    if (rawManual != null && manual == null) {
      throw const FormatException(
        'The saved time zone is no longer supported.',
      );
    }

    if (mode == TimeZoneMode.manual && manual == null) {
      throw const FormatException('Manual time zone selection is missing.');
    }

    return TimeZonePreferences(mode: mode, manualZone: manual);
  }
}

final class DeviceTimeZoneStore implements TimeZoneStore {
  DeviceTimeZoneStore(this._preferences);

  static const String _key = 'finishline.time_zone.v1';

  final SharedPreferencesAsync _preferences;

  @override
  Future<TimeZonePreferences?> read() async {
    final raw = await _preferences.getString(_key);

    return raw == null ? null : TimeZonePreferenceCodec.decode(raw);
  }

  @override
  Future<void> write(TimeZonePreferences preferences) {
    return _preferences.setString(
      _key,
      TimeZonePreferenceCodec.encode(preferences),
    );
  }
}

final class TimeZoneController extends ChangeNotifier {
  TimeZoneController({
    TimeZoneStore? store,
    DeviceTimeZoneDetector? detector,
    TimeZonePreferences initial = const TimeZonePreferences(),
  }) : _store = store,
       _detector = detector,
       _preferences = initial;

  final TimeZoneStore? _store;
  final DeviceTimeZoneDetector? _detector;

  TimeZonePreferences _preferences;

  String? _deviceZone;

  bool _refreshing = false;
  bool _disposed = false;

  TimeZoneSaveStatus _saveStatus = TimeZoneSaveStatus.idle;

  Future<void> _writeQueue = Future<void>.value();

  int _writeRevision = 0;

  static const detectionTimeout = Duration(seconds: 3);

  TimeZonePreferences get preferences => _preferences;

  String? get deviceZone => _deviceZone;

  bool get refreshing => _refreshing;

  TimeZoneSaveStatus get saveStatus => _saveStatus;

  bool get automatic => _preferences.mode == TimeZoneMode.automatic;

  bool get usingFallback => automatic && _deviceZone == null;

  String get effectiveZone {
    if (!automatic) {
      return supportedTimeZone(_preferences.manualZone) ?? fallbackTimeZone;
    }

    return _deviceZone ?? fallbackTimeZone;
  }

  static Future<TimeZoneController> load({
    required TimeZoneStore store,
    required DeviceTimeZoneDetector detector,
  }) async {
    TimeZonePreferences initial = const TimeZonePreferences();

    bool readFailed = false;

    try {
      initial = await store.read() ?? const TimeZonePreferences();
    } catch (_) {
      readFailed = true;
    }

    final controller = TimeZoneController(
      store: store,
      detector: detector,
      initial: initial,
    );

    if (readFailed) {
      controller._saveStatus = TimeZoneSaveStatus.readFailed;
    }

    await controller.refreshDeviceZone();

    return controller;
  }

  void _publish() {
    if (!_disposed) {
      notifyListeners();
    }
  }

  Future<void> refreshDeviceZone() async {
    final detector = _detector;

    if (_disposed || _refreshing || detector == null) {
      return;
    }

    _refreshing = true;
    _publish();

    String? detected;

    try {
      final value = await detector().timeout(detectionTimeout);

      detected = supportedTimeZone(value);
    } catch (_) {
      detected = null;
    }

    if (_disposed) return;

    _deviceZone = detected;
    _refreshing = false;

    _publish();
  }

  Future<void> useDeviceTimeZone() async {
    if (_disposed) return;

    _preferences = TimeZonePreferences(
      mode: TimeZoneMode.automatic,
      manualZone: _preferences.manualZone,
    );

    _publish();

    await saveCurrent();
    await refreshDeviceZone();
  }

  Future<void> setManualTimeZone(String zone) {
    if (_disposed) {
      return Future<void>.value();
    }

    final validated = supportedTimeZone(zone);

    if (validated == null) {
      throw const FormatException('Select a supported time zone.');
    }

    _preferences = TimeZonePreferences(
      mode: TimeZoneMode.manual,
      manualZone: validated,
    );

    _publish();

    return saveCurrent();
  }

  Future<void> saveCurrent() {
    final store = _store;

    if (_disposed || store == null) {
      return Future<void>.value();
    }

    final settings = _preferences;
    final revision = ++_writeRevision;

    _saveStatus = TimeZoneSaveStatus.saving;
    _publish();

    _writeQueue = _writeQueue.then((_) async {
      try {
        await store.write(settings);

        if (!_disposed && revision == _writeRevision) {
          _saveStatus = TimeZoneSaveStatus.saved;
          _publish();
        }
      } catch (_) {
        if (!_disposed && revision == _writeRevision) {
          _saveStatus = TimeZoneSaveStatus.writeFailed;
          _publish();
        }
      }
    });

    return _writeQueue;
  }

  Future<void> flush() => _writeQueue;

  @override
  void dispose() {
    _disposed = true;

    super.dispose();
  }
}

class TimeZoneScope extends InheritedNotifier<TimeZoneController> {
  const TimeZoneScope({
    super.key,
    required TimeZoneController controller,
    required super.child,
  }) : super(notifier: controller);

  static TimeZoneController? maybeOf(BuildContext context) {
    return context
        .dependOnInheritedWidgetOfExactType<TimeZoneScope>()
        ?.notifier;
  }

  static String defaultOf(BuildContext context) {
    return maybeOf(context)?.effectiveZone ?? fallbackTimeZone;
  }
}

String displayInstantInDefaultZone(BuildContext context, String value) {
  final zone = TimeZoneScope.defaultOf(context);

  return '${projectDateDisplay(value, zone)} · $zone';
}
