import 'dart:convert';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../domain/planning_data.dart';

final planningDefaultsStoreProvider = Provider<PlanningDefaultsStore>(
  (ref) => PlanningDefaultsStore(SharedPreferencesAsync()),
);

class PlanningDefaultsStore {
  PlanningDefaultsStore(this._preferences);

  static const _key = 'finishline.planning.defaults.v1';

  final SharedPreferencesAsync _preferences;

  static PlanningPreferences decode(String raw) {
    final decoded = jsonDecode(raw);

    if (decoded is! Map<String, dynamic> || decoded['version'] != 1) {
      throw const FormatException('Invalid planning preferences.');
    }

    int minutes(String key) {
      final value = decoded[key];

      if (value is! int || value < 0 || value > 1440) {
        throw const FormatException('Invalid planning duration.');
      }

      return value;
    }

    return PlanningPreferences(
      maxFocusMinutes: minutes('max_focus_minutes'),
      bufferBeforeMinutes: minutes('buffer_before_minutes'),
      breakAfterMinutes: minutes('break_after_minutes'),
    );
  }

  static String encode(PlanningPreferences value) {
    final encoded = jsonEncode({
      'version': 1,
      'max_focus_minutes': value.maxFocusMinutes,
      'buffer_before_minutes': value.bufferBeforeMinutes,
      'break_after_minutes': value.breakAfterMinutes,
    });

    decode(encoded);

    return encoded;
  }

  Future<PlanningPreferences> load() async {
    final raw = await _preferences.getString(_key);

    return raw == null ? const PlanningPreferences() : decode(raw);
  }

  Future<void> save(PlanningPreferences value) {
    return _preferences.setString(_key, encode(value));
  }
}
