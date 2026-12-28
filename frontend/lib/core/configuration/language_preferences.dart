import 'dart:async';

import 'package:flutter/material.dart';
import 'package:shared_preferences/shared_preferences.dart';

enum AppLanguage {
  system,
  english,
  simplifiedChinese;

  String get storageValue => switch (this) {
    system => 'system',
    english => 'en',
    simplifiedChinese => 'zh',
  };

  Locale? get locale => switch (this) {
    system => null,
    english => const Locale('en'),
    simplifiedChinese => const Locale('zh'),
  };

  static AppLanguage decode(String? value) {
    return switch (value) {
      'en' => AppLanguage.english,
      'zh' => AppLanguage.simplifiedChinese,
      'zh_CN' => AppLanguage.simplifiedChinese,
      'zh-Hans' => AppLanguage.simplifiedChinese,
      'system' => AppLanguage.system,
      _ => AppLanguage.system,
    };
  }
}

enum LanguageSaveStatus { idle, saving, saved, readFailed, writeFailed }

abstract interface class LanguageStore {
  Future<String?> read();

  Future<void> write(String value);
}

final class DeviceLanguageStore implements LanguageStore {
  const DeviceLanguageStore(this.preferences);

  final SharedPreferencesAsync preferences;

  static const storageKey = 'finishline.language.v1';

  @override
  Future<String?> read() {
    return preferences.getString(storageKey);
  }

  @override
  Future<void> write(String value) {
    return preferences.setString(storageKey, value);
  }
}

final class MemoryLanguageStore implements LanguageStore {
  MemoryLanguageStore({this.current});

  String? current;

  bool failRead = false;

  bool failWrite = false;

  final List<String> writes = [];

  @override
  Future<String?> read() async {
    if (failRead) {
      throw StateError('Language read failed');
    }

    return current;
  }

  @override
  Future<void> write(String value) async {
    if (failWrite) {
      throw StateError('Language write failed');
    }

    current = value;

    writes.add(value);
  }
}

final class LanguageController extends ChangeNotifier {
  LanguageController({
    LanguageStore? store,
    AppLanguage initial = AppLanguage.system,
    bool initialReadFailed = false,
  }) : _store = store ?? MemoryLanguageStore(),
       _language = initial,
       _status = initialReadFailed
           ? LanguageSaveStatus.readFailed
           : LanguageSaveStatus.idle;

  final LanguageStore _store;

  AppLanguage _language;

  LanguageSaveStatus _status;

  Future<void> _pending = Future<void>.value();

  int _revision = 0;

  bool _disposed = false;

  AppLanguage get language => _language;

  Locale? get locale => _language.locale;

  LanguageSaveStatus get status => _status;

  static Future<LanguageController> load(LanguageStore store) async {
    try {
      final value = await store.read();

      return LanguageController(
        store: store,
        initial: AppLanguage.decode(value),
      );
    } catch (_) {
      return LanguageController(store: store, initialReadFailed: true);
    }
  }

  void setLanguage(AppLanguage value) {
    if (_disposed || value == _language) {
      return;
    }

    _language = value;

    _queueSave();
  }

  void retrySave() {
    if (_disposed || _status == LanguageSaveStatus.saving) {
      return;
    }

    _queueSave();
  }

  void _queueSave() {
    final revision = ++_revision;

    final value = _language.storageValue;

    _status = LanguageSaveStatus.saving;

    notifyListeners();

    _pending = _pending.then((_) async {
      try {
        await _store.write(value);

        if (!_disposed && revision == _revision) {
          _status = LanguageSaveStatus.saved;

          notifyListeners();
        }
      } catch (_) {
        if (!_disposed && revision == _revision) {
          _status = LanguageSaveStatus.writeFailed;

          notifyListeners();
        }
      }
    });
  }

  Future<void> flush() async {
    Future<void> current;

    do {
      current = _pending;

      await current;
    } while (!identical(current, _pending));
  }

  @override
  void dispose() {
    _disposed = true;

    super.dispose();
  }
}

class LanguageScope extends InheritedNotifier<LanguageController> {
  const LanguageScope({
    super.key,
    required LanguageController controller,
    required super.child,
  }) : super(notifier: controller);

  static LanguageController? maybeOf(BuildContext context) {
    return context
        .dependOnInheritedWidgetOfExactType<LanguageScope>()
        ?.notifier;
  }

  static LanguageController of(BuildContext context) {
    final controller = maybeOf(context);

    if (controller == null) {
      throw FlutterError('LanguageScope is missing from the application.');
    }

    return controller;
  }
}
