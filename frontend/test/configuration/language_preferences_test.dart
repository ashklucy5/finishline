import 'package:finishline/core/configuration/language_preferences.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  group('Language configuration', () {
    test('defaults to system language', () {
      final controller = LanguageController();

      addTearDown(controller.dispose);

      expect(controller.language, AppLanguage.system);

      expect(controller.locale, isNull);
    });

    test('supports English', () {
      expect(AppLanguage.english.locale, const Locale('en'));
    });

    test('supports Simplified Chinese', () {
      expect(AppLanguage.simplifiedChinese.locale, const Locale('zh'));
    });

    test('unknown values fall back safely', () {
      expect(AppLanguage.decode('unsupported-language'), AppLanguage.system);

      expect(AppLanguage.decode(null), AppLanguage.system);
    });

    test('restores a saved language', () async {
      final store = MemoryLanguageStore(current: 'zh');

      final controller = await LanguageController.load(store);

      addTearDown(controller.dispose);

      expect(controller.language, AppLanguage.simplifiedChinese);

      expect(store.writes, isEmpty);
    });

    test('changes apply immediately', () async {
      final store = MemoryLanguageStore();

      final controller = LanguageController(store: store);

      addTearDown(controller.dispose);

      controller.setLanguage(AppLanguage.simplifiedChinese);

      expect(controller.locale, const Locale('zh'));

      await controller.flush();

      expect(store.current, 'zh');

      expect(controller.status, LanguageSaveStatus.saved);
    });

    test('rapid switches retain the latest selection', () async {
      final store = MemoryLanguageStore();

      final controller = LanguageController(store: store);

      addTearDown(controller.dispose);

      controller.setLanguage(AppLanguage.english);

      controller.setLanguage(AppLanguage.simplifiedChinese);

      controller.setLanguage(AppLanguage.system);

      controller.setLanguage(AppLanguage.simplifiedChinese);

      await controller.flush();

      expect(store.writes, ['en', 'zh', 'system', 'zh']);

      expect(store.current, 'zh');
    });

    test('duplicate selection does not save again', () async {
      final store = MemoryLanguageStore();

      final controller = LanguageController(store: store);

      addTearDown(controller.dispose);

      controller.setLanguage(AppLanguage.english);

      controller.setLanguage(AppLanguage.english);

      await controller.flush();

      expect(store.writes, ['en']);
    });

    test('read failure preserves startup', () async {
      final store = MemoryLanguageStore()..failRead = true;

      final controller = await LanguageController.load(store);

      addTearDown(controller.dispose);

      expect(controller.status, LanguageSaveStatus.readFailed);

      expect(controller.language, AppLanguage.system);

      expect(store.writes, isEmpty);
    });

    test('failed save can be retried', () async {
      final store = MemoryLanguageStore()..failWrite = true;

      final controller = LanguageController(store: store);

      addTearDown(controller.dispose);

      controller.setLanguage(AppLanguage.simplifiedChinese);

      await controller.flush();

      expect(controller.status, LanguageSaveStatus.writeFailed);

      expect(controller.language, AppLanguage.simplifiedChinese);

      store.failWrite = false;

      controller.retrySave();

      await controller.flush();

      expect(controller.status, LanguageSaveStatus.saved);

      expect(store.current, 'zh');
    });

    test('system selection persists across restarts', () async {
      final store = MemoryLanguageStore(current: 'en');

      final first = await LanguageController.load(store);

      first.setLanguage(AppLanguage.system);

      await first.flush();

      first.dispose();

      final restored = await LanguageController.load(store);

      addTearDown(restored.dispose);

      expect(restored.language, AppLanguage.system);

      expect(restored.locale, isNull);
    });
  });
}
