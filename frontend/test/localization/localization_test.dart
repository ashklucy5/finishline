import 'dart:convert';
import 'dart:io';

import 'package:finishline/app/finishline_app.dart';
import 'package:finishline/app/navigation/workspace_navigation.dart';
import 'package:finishline/core/configuration/appearance_store.dart';
import 'package:finishline/core/configuration/language_preferences.dart';
import 'package:finishline/design_system/localization/localization_extension.dart';
import 'package:finishline/design_system/localization/localized_format.dart';
import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/theme/appearance.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/features/execution/application/focus_controller.dart';
import 'package:finishline/features/runtime/runtime_controller.dart';
import 'package:finishline/features/settings/language_settings_panel.dart';
import 'package:finishline/features/today/application/today_repository.dart';
import 'package:finishline/l10n/generated/app_localizations.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/today_fixtures.dart';
import '../support/workspace_fakes.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  group('Translation resources', () {
    test('English and Chinese translation keys match', () {
      final english = _readTranslations('en');

      final chinese = _readTranslations('zh');

      expect(chinese.keys.toSet(), english.keys.toSet());
    });

    test('translations are not empty', () {
      for (final language in ['en', 'zh']) {
        final values = _readTranslations(language);

        for (final entry in values.entries) {
          expect(
            entry.value,
            isA<String>(),
            reason: '${entry.key} in $language',
          );

          expect(
            (entry.value as String).trim(),
            isNotEmpty,
            reason: '${entry.key} in $language',
          );
        }
      }
    });

    test('generated locales include English and Chinese', () {
      expect(AppLocalizations.supportedLocales, contains(const Locale('en')));

      expect(AppLocalizations.supportedLocales, contains(const Locale('zh')));
    });

    test('English dynamic text supports pluralization', () async {
      final strings = await AppLocalizations.delegate.load(const Locale('en'));

      expect(strings.remainingTasks(0), 'No tasks remaining');

      expect(strings.remainingTasks(1), '1 task remaining');

      expect(strings.remainingTasks(5), '5 tasks remaining');

      expect(strings.completedTasks(6, 9), '6 of 9 completed');

      expect(strings.minutes(1), '1 minute');

      expect(strings.minutes(25), '25 minutes');
    });

    test('Chinese dynamic text uses Chinese grammar', () async {
      final strings = await AppLocalizations.delegate.load(const Locale('zh'));

      expect(strings.remainingTasks(0), '所有任务均已完成');

      expect(strings.remainingTasks(3), '剩余 3 项任务');

      expect(strings.completedTasks(6, 9), '已完成 6/9 项');

      expect(strings.startFocus, '开始专注');
    });
  });

  for (final locale in const [Locale('en'), Locale('zh')]) {
    testWidgets('localized duration formatting ${locale.languageCode}', (
      tester,
    ) async {
      await tester.pumpWidget(
        MaterialApp(
          locale: locale,
          supportedLocales: AppLocalizations.supportedLocales,
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          home: Builder(
            builder: (context) {
              return Scaffold(
                body: Text(LocalizedFormat.duration(context, 135)),
              );
            },
          ),
        ),
      );

      await tester.pumpAndSettle();

      expect(
        find.text(locale.languageCode == 'en' ? '2 h 15 min' : '2 小时 15 分钟'),
        findsOneWidget,
      );

      expect(tester.takeException(), isNull);
    });
  }

  testWidgets('language selector changes the UI and persists', (tester) async {
    final store = MemoryLanguageStore();

    final controller = LanguageController(
      store: store,
      initial: AppLanguage.english,
    );

    addTearDown(controller.dispose);

    await tester.pumpWidget(
      LanguageScope(
        controller: controller,
        child: ListenableBuilder(
          listenable: controller,
          builder: (context, _) {
            return MaterialApp(
              locale: controller.locale,
              supportedLocales: AppLocalizations.supportedLocales,
              localizationsDelegates: AppLocalizations.localizationsDelegates,
              theme: AppTheme.light(ThemeFamily.champagneGold),
              home: const Scaffold(
                body: SingleChildScrollView(child: LanguageSettingsPanel()),
              ),
            );
          },
        ),
      ),
    );

    await tester.pumpAndSettle();

    final selector = find.byKey(const ValueKey('language-selector'));

    expect(selector, findsOneWidget);

    await tester.tap(
      find.descendant(
        of: selector,
        matching: find.byType(DropdownButton<AppLanguage>),
      ),
    );

    await tester.pumpAndSettle();

    await tester.tap(find.text('简体中文').last);

    await tester.pumpAndSettle();

    await controller.flush();

    expect(controller.language, AppLanguage.simplifiedChinese);

    expect(store.current, 'zh');

    expect(find.text('选择 FINISHLINE 的界面语言。'), findsOneWidget);

    expect(tester.takeException(), isNull);

    await tester.pumpWidget(const SizedBox.shrink());
  });

  testWidgets('language changes retain navigation and focus ownership', (
    tester,
  ) async {
    tester.view.devicePixelRatio = 1;

    tester.view.physicalSize = const Size(1440, 900);

    addTearDown(tester.view.resetPhysicalSize);

    addTearDown(tester.view.resetDevicePixelRatio);

    final runtime = FakeRuntimeGateway();

    final languages = LanguageController(initial: AppLanguage.english);

    await tester.pumpWidget(
      ProviderScope(
        overrides: [
          runtimeGatewayProvider.overrideWithValue(runtime),

          todayRepositoryProvider.overrideWithValue(
            fakeTodayRepository(empty: true),
          ),
        ],
        child: FinishlineApp(
          appearanceStore: MemoryAppearanceStore(),
          languageController: languages,
          initialAppearance: const AppearanceLoad(
            settings: AppearanceSettings(motion: MotionPreference.off),
          ),
        ),
      ),
    );

    await tester.pumpAndSettle();

    final container = ProviderScope.containerOf(
      tester.element(find.byType(FinishlineApp)),
    );

    final focus = container.read(focusControllerProvider);

    await tester.tap(find.byTooltip('Settings'));

    await tester.pumpAndSettle();

    final preferences = find.byKey(const ValueKey('settings-nav-preferences'));

    expect(preferences, findsOneWidget);

    await tester.ensureVisible(preferences);

    await tester.tap(preferences);

    await tester.pumpAndSettle();

    expect(find.byKey(const ValueKey('language-selector')), findsOneWidget);

    final navigator = tester.state<NavigatorState>(
      find.byType(Navigator).first,
    );

    languages.setLanguage(AppLanguage.simplifiedChinese);

    await tester.pumpAndSettle();

    expect(find.byKey(const ValueKey('language-selector')), findsOneWidget);

    expect(
      tester.state<NavigatorState>(find.byType(Navigator).first),
      same(navigator),
    );

    expect(container.read(focusControllerProvider), same(focus));

    expect(runtime.openCalls, 1);

    final overview = find.byKey(const ValueKey(WorkspaceDestination.today));

    expect(overview, findsOneWidget);

    await tester.tap(overview);

    await tester.pumpAndSettle();

    expect(find.text('概览'), findsWidgets);

    languages.setLanguage(AppLanguage.english);

    await tester.pumpAndSettle();

    expect(find.text('Overview'), findsWidgets);

    expect(runtime.openCalls, 1);

    expect(tester.takeException(), isNull);

    await tester.pumpWidget(const SizedBox.shrink());
  });

  testWidgets('isolated widgets have an English fallback', (tester) async {
    await tester.pumpWidget(
      MaterialApp(
        home: Builder(
          builder: (context) {
            return Text(context.l10n.overview);
          },
        ),
      ),
    );

    expect(find.text('Overview'), findsOneWidget);
  });
}

Map<String, dynamic> _readTranslations(String language) {
  final file = File('lib/l10n/app_$language.arb');

  final values = jsonDecode(file.readAsStringSync()) as Map<String, dynamic>;

  return Map<String, dynamic>.fromEntries(
    values.entries.where((entry) => !entry.key.startsWith('@')),
  );
}
