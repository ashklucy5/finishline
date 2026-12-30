import 'dart:async';
import 'dart:convert';

import 'package:finishline/core/configuration/appearance_store.dart';
import 'package:finishline/design_system/adaptive/adaptive_design_host.dart';
import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/theme/appearance.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/design_system/tokens/typography.dart';
import 'package:finishline/features/search/search_glass.dart';
import 'package:finishline/features/settings/appearance_screen.dart';
import 'package:finishline/features/settings/settings_theme_preview.dart';
import 'package:finishline/l10n/generated/app_localizations.dart';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

const _desktopSize = Size(1440, 900);

const _androidSize = Size(390, 844);

const _shortFrame = Duration(milliseconds: 16);

const _transitionFrame = Duration(milliseconds: 350);

const _finalFrame = Duration(milliseconds: 150);

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  setUpAll(() async {
    final fonts = FontLoader(AppTypography.family)
      ..addFont(
        rootBundle.load(
          'assets/fonts/inter/Inter-Regular.ttf',
        ),
      )
      ..addFont(
        rootBundle.load(
          'assets/fonts/inter/Inter-Bold.ttf',
        ),
      );

    await fonts.load();

    final icons = FontLoader('MaterialIcons')
      ..addFont(
        rootBundle.load(
          'fonts/MaterialIcons-Regular.otf',
        ),
      );

    await icons.load();
  });

  group('Phase 20 appearance preferences', () {
    test('default settings remain compatible', () {
      const settings = AppearanceSettings();

      expect(
        settings.mode,
        ThemeMode.dark,
      );

      expect(
        settings.family,
        ThemeFamily.champagneGold,
      );

      expect(
        settings.motion,
        MotionPreference.system,
      );

      expect(settings.ambientMotion, isFalse);

      expect(settings.reduceTransparency, isFalse);

      expect(settings.compactDensity, isFalse);

      expect(settings.fontPercent, 100);

      expect(settings.fontMultiplier, 1.0);

      expect(settings.glassEnabled, isTrue);

      expect(settings.motionEnabled, isTrue);
    });

    test('new preferences survive serialization', () {
      const settings = AppearanceSettings(
        family: ThemeFamily.sunriseCoral,
        mode: ThemeMode.system,
        motion: MotionPreference.reduced,
        ambientMotion: true,
        reduceTransparency: true,
        compactDensity: true,
        fontPercent: 125,
      );

      final encoded = AppearanceCodec.encode(settings);

      final decoded = AppearanceCodec.decode(encoded);

      expect(decoded, settings);

      expect(
        decoded.hashCode,
        settings.hashCode,
      );

      expect(decoded.fontPercent, 125);

      expect(decoded.fontMultiplier, 1.25);

      expect(decoded.compactDensity, isTrue);

      expect(decoded.glassEnabled, isFalse);
    });

    test('previous appearance records remain readable', () {
      final legacy = jsonEncode({
        'version': 1,
        'family': 'sunriseCoral',
        'mode': 'light',
        'motion': 'reduced',
        'ambientMotion': true,
        'reduceTransparency': true,
      });

      final settings = AppearanceCodec.decode(legacy);

      expect(
        settings.family,
        ThemeFamily.sunriseCoral,
      );

      expect(
        settings.mode,
        ThemeMode.light,
      );

      expect(
        settings.motion,
        MotionPreference.reduced,
      );

      expect(settings.ambientMotion, isTrue);

      expect(settings.reduceTransparency, isTrue);

      expect(settings.compactDensity, isFalse);

      expect(settings.fontPercent, 100);
    });

    test('invalid font scale is rejected', () {
      final record = jsonDecode(
        AppearanceCodec.encode(
          const AppearanceSettings(),
        ),
      ) as Map<String, dynamic>;

      record['fontPercent'] = 999;

      expect(
        () => AppearanceCodec.decode(
          jsonEncode(record),
        ),
        throwsFormatException,
      );
    });

    test('invalid density is rejected', () {
      final record = jsonDecode(
        AppearanceCodec.encode(
          const AppearanceSettings(),
        ),
      ) as Map<String, dynamic>;

      record['compactDensity'] = 'yes';

      expect(
        () => AppearanceCodec.decode(
          jsonEncode(record),
        ),
        throwsFormatException,
      );
    });

    test('unsupported storage version is rejected', () {
      final record = jsonDecode(
        AppearanceCodec.encode(
          const AppearanceSettings(),
        ),
      ) as Map<String, dynamic>;

      record['version'] = 999;

      expect(
        () => AppearanceCodec.decode(
          jsonEncode(record),
        ),
        throwsFormatException,
      );
    });

    test('invalid appearance JSON is rejected', () {
      expect(
        () => AppearanceCodec.decode('{invalid-json'),
        throwsFormatException,
      );
    });

    test('glass preference maps correctly', () {
      final controller = AppearanceController();

      addTearDown(controller.dispose);

      controller.setGlassEnabled(false);

      expect(
        controller.value.reduceTransparency,
        isTrue,
      );

      expect(
        controller.value.glassEnabled,
        isFalse,
      );

      controller.setGlassEnabled(true);

      expect(
        controller.value.reduceTransparency,
        isFalse,
      );

      expect(
        controller.value.glassEnabled,
        isTrue,
      );
    });

    test('motion preference maps correctly', () {
      final controller = AppearanceController();

      addTearDown(controller.dispose);

      controller.setMotionEnabled(false);

      expect(
        controller.value.motion,
        MotionPreference.off,
      );

      expect(
        controller.value.motionEnabled,
        isFalse,
      );

      controller.setMotionEnabled(true);

      expect(
        controller.value.motion,
        MotionPreference.system,
      );

      expect(
        controller.value.motionEnabled,
        isTrue,
      );
    });

    test('all supported font scales are accepted', () {
      final controller = AppearanceController();

      addTearDown(controller.dispose);

      for (final percent
          in AppearanceSettings.supportedFontPercentages) {
        controller.setFontPercent(percent);

        expect(
          controller.value.fontPercent,
          percent,
        );

        expect(
          controller.value.fontMultiplier,
          closeTo(percent / 100, .0001),
        );
      }
    });

    test('unsupported font scale cannot be selected', () {
      final controller = AppearanceController();

      addTearDown(controller.dispose);

      expect(
        () => controller.setFontPercent(800),
        throwsArgumentError,
      );

      expect(
        controller.value.fontPercent,
        100,
      );
    });

    test('unchanged settings do not notify listeners', () {
      final controller = AppearanceController();

      addTearDown(controller.dispose);

      var notifications = 0;

      controller.addListener(() {
        notifications++;
      });

      controller.setMode(ThemeMode.dark);

      controller.setFontPercent(100);

      controller.setCompactDensity(false);

      controller.setGlassEnabled(true);

      expect(notifications, 0);

      controller.setCompactDensity(true);

      expect(notifications, 1);
    });

    test('restore defaults resets all appearance fields', () {
      final controller = AppearanceController();

      addTearDown(controller.dispose);

      controller.setMode(ThemeMode.light);

      controller.setFamily(ThemeFamily.sunriseCoral);

      controller.setCompactDensity(true);

      controller.setFontPercent(150);

      controller.setMotion(MotionPreference.off);

      controller.setAmbientMotion(true);

      controller.setGlassEnabled(false);

      controller.restoreDefaults();

      expect(
        controller.value,
        const AppearanceSettings(),
      );
    });

    test('rapid preference saves finish in order', () async {
      final store = _MemoryStore();

      final persistence = AppearancePersistence(
        store: store,
      );

      addTearDown(persistence.dispose);

      const first = AppearanceSettings(
        fontPercent: 110,
      );

      const second = AppearanceSettings(
        fontPercent: 125,
        compactDensity: true,
      );

      const third = AppearanceSettings(
        fontPercent: 150,
        compactDensity: true,
        mode: ThemeMode.light,
      );

      await Future.wait([
        persistence.save(first),
        persistence.save(second),
        persistence.save(third),
      ]);

      await persistence.flush();

      expect(
        store.writes,
        [first, second, third],
      );

      expect(store.current, third);

      expect(
        persistence.value,
        AppearanceSaveStatus.saved,
      );
    });

    test('write failure can be retried', () async {
      final store = _MemoryStore()
        ..failWrites = true;

      final persistence = AppearancePersistence(
        store: store,
      );

      addTearDown(persistence.dispose);

      const settings = AppearanceSettings(
        fontPercent: 125,
      );

      await persistence.save(settings);

      expect(
        persistence.value,
        AppearanceSaveStatus.writeFailed,
      );

      expect(store.current, isNull);

      store.failWrites = false;

      await persistence.save(settings);

      expect(
        persistence.value,
        AppearanceSaveStatus.saved,
      );

      expect(store.current, settings);
    });

    test('read failure returns safe defaults', () async {
      final store = _MemoryStore()
        ..failReads = true;

      final loaded = await loadAppearance(store);

      expect(loaded.failed, isTrue);

      expect(
        loaded.settings,
        const AppearanceSettings(),
      );
    });

    test('stored settings survive reload', () async {
      final store = _MemoryStore();

      const settings = AppearanceSettings(
        mode: ThemeMode.light,
        fontPercent: 110,
        compactDensity: true,
        reduceTransparency: true,
      );

      await store.write(settings);

      final loaded = await loadAppearance(store);

      expect(loaded.failed, isFalse);

      expect(loaded.settings, settings);
    });
  });

  group('Phase 20 Settings behaviour', () {
    for (final platform in [TargetPlatform.windows, TargetPlatform.android]) {
      testWidgets(
        '${platform.name} hides palette and preserves saved family',
        (tester) async {
          final desktop = platform == TargetPlatform.windows;
          final harness = await _pumpSettings(
            tester,
            platform: platform,
            size: desktop ? _desktopSize : _androidSize,
            initial: const AppearanceSettings(
              family: ThemeFamily.sunriseCoral,
            ),
          );

          expect(find.byKey(const ValueKey('appearance-family')), findsNothing);
          expect(find.byType(DropdownButton<ThemeFamily>), findsNothing);
          expect(find.text('Color palette'), findsNothing);

          if (!desktop) {
            await _tapKey(tester, 'appearance-mode');
          }
          await _tapKey(tester, 'settings-theme-light');
          expect(harness.store.current?.mode, ThemeMode.light);
          expect(harness.store.current?.family, ThemeFamily.sunriseCoral);
          _expectNoException(tester);
        },
      );
    }

    testWidgets('desktop sidebar uses navigation typography', (tester) async {
      await _pumpSettings(tester, size: const Size(1920, 1080));
      final item = find.byKey(const ValueKey('settings-nav-appearance'));
      final label = find.descendant(of: item, matching: find.byType(Text));
      final theme = Theme.of(tester.element(item));
      final style = tester.widget<Text>(label).style!;
      expect(style.fontSize, theme.textTheme.labelLarge!.fontSize);
      expect(style.fontSize, lessThan(theme.textTheme.bodyLarge!.fontSize!));
      _expectNoException(tester);
    });

    testWidgets(
      'desktop exposes all eight sections',
      (tester) async {
        await _pumpSettings(tester);

        expect(
          find.byKey(
            const ValueKey('settings-desktop'),
          ),
          findsOneWidget,
        );

        expect(
          find.byKey(
            const ValueKey('settings-mobile'),
          ),
          findsNothing,
        );

        for (final name in [
          'appearance',
          'preferences',
          'workspace',
          'notifications',
          'intelligence',
          'security',
          'backup',
          'help',
        ]) {
          expect(
            find.byKey(
              ValueKey('settings-nav-$name'),
            ),
            findsOneWidget,
            reason: 'Missing Settings section $name',
          );
        }

        expect(
          find.byType(SettingsThemePreview),
          findsOneWidget,
        );

        expect(
          find.byType(SearchGlass),
          findsWidgets,
        );

        _expectNoException(tester);
      },
    );

    testWidgets(
      'desktop exposes all three theme previews',
      (tester) async {
        await _pumpSettings(tester);

        for (final mode in [
          ThemeMode.light,
          ThemeMode.dark,
          ThemeMode.system,
        ]) {
          expect(
            find.byKey(
              ValueKey('settings-theme-${mode.name}'),
            ),
            findsOneWidget,
          );
        }

        _expectNoException(tester);
      },
    );

    testWidgets(
      'desktop theme previews update appearance',
      (tester) async {
        final harness = await _pumpSettings(tester);

        await _tapKey(
          tester,
          'settings-theme-light',
        );

        expect(
          harness.controller.value.mode,
          ThemeMode.light,
        );

        await _tapKey(
          tester,
          'settings-theme-system',
        );

        expect(
          harness.controller.value.mode,
          ThemeMode.system,
        );

        await _tapKey(
          tester,
          'settings-theme-dark',
        );

        expect(
          harness.controller.value.mode,
          ThemeMode.dark,
        );

        await _pumpFrames(tester);

        expect(
          harness.store.current?.mode,
          ThemeMode.dark,
        );

        expect(
          harness.persistence.value,
          AppearanceSaveStatus.saved,
        );

        _expectNoException(tester);
      },
    );

    testWidgets(
      'glass transparency can be disabled and restored',
      (tester) async {
        final harness = await _pumpSettings(tester);

        expect(
          harness.controller.value.glassEnabled,
          isTrue,
        );

        await _tapSwitch(
          tester,
          'appearance-transparency',
        );

        expect(
          harness.controller.value.reduceTransparency,
          isTrue,
        );

        expect(
          harness.controller.value.glassEnabled,
          isFalse,
        );

        await _tapSwitch(
          tester,
          'appearance-transparency',
        );

        expect(
          harness.controller.value.reduceTransparency,
          isFalse,
        );

        expect(
          harness.controller.value.glassEnabled,
          isTrue,
        );

        _expectNoException(tester);
      },
    );

    testWidgets(
      'motion can be disabled and restored',
      (tester) async {
        final harness = await _pumpSettings(tester);

        await _tapSwitch(
          tester,
          'appearance-motion-toggle',
        );

        expect(
          harness.controller.value.motion,
          MotionPreference.off,
        );

        await _tapSwitch(
          tester,
          'appearance-motion-toggle',
        );

        expect(
          harness.controller.value.motion,
          MotionPreference.system,
        );

        _expectNoException(tester);
      },
    );

    testWidgets(
      'compact density updates Material theme',
      (tester) async {
        final harness = await _pumpSettings(tester);

        await _tapSwitch(
          tester,
          'settings-density',
        );

        expect(
          harness.controller.value.compactDensity,
          isTrue,
        );

        final context = tester.element(
          find.byType(AppearanceScreen),
        );

        expect(
          Theme.of(context).visualDensity,
          VisualDensity.compact,
        );

        await _pumpFrames(tester);

        expect(
          harness.store.current?.compactDensity,
          isTrue,
        );

        _expectNoException(tester);
      },
    );

    testWidgets(
      'desktop preferences section opens',
      (tester) async {
        await _pumpSettings(tester);

        await _tapKey(
          tester,
          'settings-nav-preferences',
        );

        expect(
          find.byKey(
            const ValueKey('appearance-motion'),
          ),
          findsOneWidget,
        );

        expect(
          find.byKey(
            const ValueKey('appearance-ambient'),
          ),
          findsOneWidget,
        );

        expect(
          find.byKey(
            const ValueKey('settings-font-scale'),
          ),
          findsOneWidget,
        );

        await _tapKey(
          tester,
          'settings-nav-appearance',
        );

        expect(
          find.byType(SettingsThemePreview),
          findsOneWidget,
        );

        _expectNoException(tester);
      },
    );

    testWidgets(
      'desktop help section exposes runtime',
      (tester) async {
        await _pumpSettings(tester);

        await _tapKey(
          tester,
          'settings-nav-help',
        );

        expect(
          find.byKey(
            const ValueKey('settings-runtime'),
          ),
          findsOneWidget,
        );

        expect(
          find.text('How do I search my workspace?'),
          findsOneWidget,
        );

        _expectNoException(tester);
      },
    );

    testWidgets(
      'Android uses compact Settings navigation',
      (tester) async {
        await _pumpSettings(
          tester,
          size: _androidSize,
          platform: TargetPlatform.android,
        );

        expect(
          find.byKey(
            const ValueKey('settings-mobile'),
          ),
          findsOneWidget,
        );

        expect(
          find.byKey(
            const ValueKey('settings-menu'),
          ),
          findsOneWidget,
        );

        expect(
          find.byKey(
            const ValueKey('settings-desktop'),
          ),
          findsNothing,
        );

        await _tapKey(
          tester,
          'settings-menu',
        );

        expect(
          find.byKey(
            const ValueKey('settings-nav-preferences'),
          ),
          findsOneWidget,
        );

        await _tapKey(
          tester,
          'settings-nav-preferences',
        );

        expect(
          find.byKey(
            const ValueKey('appearance-motion'),
          ),
          findsOneWidget,
        );

        await _tapKey(
          tester,
          'settings-back',
        );

        expect(
          find.byKey(
            const ValueKey('appearance-mode'),
          ),
          findsOneWidget,
        );

        _expectNoException(tester);
      },
    );

    testWidgets(
      'Android exposes all eight navigation sections',
      (tester) async {
        await _pumpSettings(
          tester,
          size: _androidSize,
          platform: TargetPlatform.android,
        );

        await _tapKey(
          tester,
          'settings-menu',
        );

        for (final name in [
          'appearance',
          'preferences',
          'workspace',
          'notifications',
          'intelligence',
          'security',
          'backup',
          'help',
        ]) {
          expect(
            find.byKey(
              ValueKey('settings-nav-$name'),
            ),
            findsOneWidget,
          );
        }

        _expectNoException(tester);
      },
    );

    testWidgets(
      'Android theme picker changes theme',
      (tester) async {
        final harness = await _pumpSettings(
          tester,
          size: _androidSize,
          platform: TargetPlatform.android,
        );

        await _tapKey(
          tester,
          'appearance-mode',
        );

        expect(
          find.byType(SettingsThemePreview),
          findsOneWidget,
        );

        await _tapKey(
          tester,
          'settings-theme-light',
        );

        expect(
          harness.controller.value.mode,
          ThemeMode.light,
        );

        expect(
          find.byType(SettingsThemePreview),
          findsNothing,
        );

        _expectNoException(tester);
      },
    );

    testWidgets(
      'Android theme picker can be dismissed',
      (tester) async {
        final harness = await _pumpSettings(
          tester,
          size: _androidSize,
          platform: TargetPlatform.android,
        );

        await _tapKey(
          tester,
          'appearance-mode',
        );

        expect(
          find.byType(SettingsThemePreview),
          findsOneWidget,
        );

        await tester.tap(
          find.byIcon(Icons.close_rounded).last,
        );

        await _pumpFrames(tester);

        expect(
          find.byType(SettingsThemePreview),
          findsNothing,
        );

        expect(
          harness.controller.value.mode,
          ThemeMode.dark,
        );

        _expectNoException(tester);
      },
    );

    testWidgets(
      'font scale combines with system scaling',
      (tester) async {
        final harness = await _pumpSettings(
          tester,
          size: _androidSize,
          platform: TargetPlatform.android,
          textScale: 1.2,
        );

        await _tapKey(
          tester,
          'settings-font-scale',
        );

        await _tapKey(
          tester,
          'settings-scale-125',
        );

        expect(
          harness.controller.value.fontPercent,
          125,
        );

        final context = tester.element(
          find.byType(AppearanceScreen),
        );

        final scaler = MediaQuery.textScalerOf(context);

        expect(
          scaler.scale(20),
          closeTo(30, .001),
        );

        await _pumpFrames(tester);

        expect(
          harness.store.current?.fontPercent,
          125,
        );

        _expectNoException(tester);
      },
    );

    testWidgets(
      'desktop font scale dialog supports every option',
      (tester) async {
        await _pumpSettings(tester);

        await _tapKey(
          tester,
          'settings-font-scale',
        );

        for (final percent
            in AppearanceSettings.supportedFontPercentages) {
          expect(
            find.byKey(
              ValueKey('settings-scale-$percent'),
            ),
            findsOneWidget,
          );
        }

        _expectNoException(tester);
      },
    );

    testWidgets(
      'Chinese Settings uses ARB translations',
      (tester) async {
        await _pumpSettings(
          tester,
          locale: const Locale('zh'),
          size: _androidSize,
          platform: TargetPlatform.android,
        );

        expect(
          find.text('玻璃透明效果'),
          findsOneWidget,
        );

        expect(
          find.text('字体缩放'),
          findsOneWidget,
        );

        expect(
          find.text('Glass transparency'),
          findsNothing,
        );

        await _tapKey(
          tester,
          'settings-menu',
        );

        expect(
          find.text('设置分类'),
          findsOneWidget,
        );

        expect(
          find.text('偏好设置'),
          findsOneWidget,
        );

        expect(
          find.text('智能助手'),
          findsOneWidget,
        );

        _expectNoException(tester);
      },
    );

    testWidgets(
      'English Settings uses ARB translations',
      (tester) async {
        await _pumpSettings(
          tester,
          locale: const Locale('en'),
        );

        expect(
          find.text('Glass transparency'),
          findsOneWidget,
        );

        expect(
          find.text('Compact density'),
          findsOneWidget,
        );

        expect(
          find.text('Font scale'),
          findsOneWidget,
        );

        expect(
          find.text('玻璃透明效果'),
          findsNothing,
        );

        _expectNoException(tester);
      },
    );

    testWidgets(
      'restore defaults updates stored preferences',
      (tester) async {
        final harness = await _pumpSettings(
          tester,
          initial: const AppearanceSettings(
            family: ThemeFamily.sunriseCoral,
            mode: ThemeMode.light,
            fontPercent: 125,
            compactDensity: true,
            reduceTransparency: true,
            motion: MotionPreference.off,
          ),
        );

        await _tapKey(
          tester,
          'settings-reset',
        );

        await _pumpFrames(tester);

        expect(
          harness.controller.value,
          const AppearanceSettings(),
        );

        expect(
          harness.store.current,
          const AppearanceSettings(),
        );

        _expectNoException(tester);
      },
    );

    testWidgets(
      'appearance failure shows retry action',
      (tester) async {
        final harness = await _pumpSettings(
          tester,
          failWrites: true,
        );

        await _tapSwitch(
          tester,
          'appearance-transparency',
        );

        await _pumpFrames(tester);

        expect(
          harness.persistence.value,
          AppearanceSaveStatus.writeFailed,
        );

        final context = tester.element(
          find.byType(AppearanceScreen),
        );

        final strings = AppLocalizations.of(context);

        final retry = find.text(
          strings.saveCurrentAppearance,
        );

        expect(retry, findsOneWidget);

        harness.store.failWrites = false;

        await tester.ensureVisible(retry);

        await _pumpFrames(tester);

        await tester.tap(retry);

        await _pumpFrames(tester);

        expect(
          harness.persistence.value,
          AppearanceSaveStatus.saved,
        );

        expect(
          harness.store.current,
          harness.controller.value,
        );

        _expectNoException(tester);
      },
    );

    testWidgets(
      'initial read failure shows recovery feedback',
      (tester) async {
        await _pumpSettings(
          tester,
          initialReadFailed: true,
        );

        final context = tester.element(
          find.byType(AppearanceScreen),
        );

        final strings = AppLocalizations.of(context);

        expect(
          find.text(
            strings.appearanceStorageUnavailable,
          ),
          findsOneWidget,
        );

        expect(
          find.text(
            strings.saveCurrentAppearance,
          ),
          findsOneWidget,
        );

        _expectNoException(tester);
      },
    );

    testWidgets(
      'resizing preserves appearance changes',
      (tester) async {
        final harness = await _pumpSettings(tester);

        await _tapSwitch(
          tester,
          'settings-density',
        );

        tester.view.physicalSize = _androidSize;

        await _pumpFrames(tester);

        expect(
          find.byKey(
            const ValueKey('settings-mobile'),
          ),
          findsOneWidget,
        );

        expect(
          harness.controller.value.compactDensity,
          isTrue,
        );

        tester.view.physicalSize = _desktopSize;

        await _pumpFrames(tester);

        expect(
          find.byKey(
            const ValueKey('settings-desktop'),
          ),
          findsOneWidget,
        );

        expect(
          harness.controller.value.compactDensity,
          isTrue,
        );

        _expectNoException(tester);
      },
    );
  });

  group('Phase 20 responsive layouts', () {
    for (final size in const [
      Size(320, 568),
      Size(360, 800),
      Size(390, 844),
      Size(412, 915),
      Size(844, 390),
      Size(768, 1024),
      Size(1024, 720),
      Size(1280, 720),
      Size(1440, 900),
      Size(1920, 1080),
    ]) {
      for (final scale in [1.0, 1.5, 2.0]) {
        testWidgets(
          '${size.width}x${size.height} scale $scale',
          (tester) async {
            await _pumpSettings(
              tester,
              size: size,
              textScale: scale,
              platform: size.width < 900
                  ? TargetPlatform.android
                  : TargetPlatform.windows,
            );

            expect(
              find.byType(AppearanceScreen),
              findsOneWidget,
            );

            expect(
              find.byKey(
                const ValueKey('appearance-transparency'),
              ),
              findsOneWidget,
            );

            expect(
              find.byKey(
                const ValueKey('appearance-motion-toggle'),
              ),
              findsOneWidget,
            );

            _expectNoException(tester);
          },
        );
      }
    }

    for (final locale in const [
      Locale('en'),
      Locale('zh'),
    ]) {
      for (final mode in [
        ThemeMode.light,
        ThemeMode.dark,
      ]) {
        testWidgets(
          'small Android ${locale.languageCode} '
          '${mode.name} with large accessibility text',
          (tester) async {
            await _pumpSettings(
              tester,
              size: const Size(320, 568),
              locale: locale,
              platform: TargetPlatform.android,
              textScale: 1.5,
              initial: AppearanceSettings(
                mode: mode,
                fontPercent: 125,
              ),
            );

            expect(
              find.byKey(
                const ValueKey('settings-mobile'),
              ),
              findsOneWidget,
            );

            _expectNoException(tester);
          },
        );
      }
    }

    testWidgets(
      'Android landscape remains scrollable',
      (tester) async {
        await _pumpSettings(
          tester,
          size: const Size(844, 390),
          platform: TargetPlatform.android,
        );

        final reset = find.byKey(
          const ValueKey('settings-reset'),
        );

        expect(reset, findsOneWidget);

        await tester.ensureVisible(reset);

        await _pumpFrames(tester);

        expect(
          reset.hitTestable(),
          findsOneWidget,
        );

        _expectNoException(tester);
      },
    );
  });

  for (final platform in [
    TargetPlatform.windows,
    TargetPlatform.android,
  ]) {
    for (final mode in [
      ThemeMode.light,
      ThemeMode.dark,
    ]) {
      for (final reduced in [false, true]) {
        final desktop =
            platform == TargetPlatform.windows;

        final device = desktop
            ? 'windows'
            : 'android';

        final variant = reduced
            ? 'reduced'
            : 'appearance';

        final name =
            '${device}_${mode.name}_$variant';

        testWidgets(
          'Phase 20 golden $name',
          (tester) async {
            await _pumpSettings(
              tester,
              size: desktop
                  ? _desktopSize
                  : _androidSize,
              platform: platform,
              initial: AppearanceSettings(
                mode: mode,
                reduceTransparency: reduced,
                ambientMotion: false,
              ),
            );

            await _pumpFrames(tester);

            _expectNoException(tester);

            final boundary = find.byKey(
              const ValueKey('phase20-golden'),
            );

            expect(
              boundary,
              findsOneWidget,
            );

            await expectLater(
              boundary,
              matchesGoldenFile(
                'goldens/phase20/$name.png',
              ),
            );

            _expectNoException(tester);
          },
        );
      }
    }
  }
}

Future<void> _pumpFrames(
  WidgetTester tester,
) async {
  await tester.pump();

  await tester.pump(_shortFrame);

  await tester.pump(_transitionFrame);

  await tester.pump(_finalFrame);

  await tester.pump();
}

void _expectNoException(
  WidgetTester tester,
) {
  expect(
    tester.takeException(),
    isNull,
  );
}

Future<void> _tapKey(
  WidgetTester tester,
  String key,
) async {
  final finder = find.byKey(
    ValueKey(key),
  );

  expect(
    finder,
    findsOneWidget,
    reason: 'Expected one widget with key $key',
  );

  await tester.ensureVisible(finder);

  await _pumpFrames(tester);

  expect(
    finder.hitTestable(),
    findsOneWidget,
    reason: 'Widget $key is not reachable',
  );

  await tester.tap(finder);

  await _pumpFrames(tester);

  _expectNoException(tester);
}

Future<void> _tapSwitch(
  WidgetTester tester,
  String parentKey,
) async {
  final parent = find.byKey(
    ValueKey(parentKey),
  );

  expect(
    parent,
    findsOneWidget,
    reason: 'Missing setting $parentKey',
  );

  final toggle = find.descendant(
    of: parent,
    matching: find.byType(Switch),
  );

  expect(
    toggle,
    findsOneWidget,
    reason: 'Missing switch for $parentKey',
  );

  await tester.ensureVisible(toggle);

  await _pumpFrames(tester);

  expect(
    toggle.hitTestable(),
    findsOneWidget,
    reason: 'Switch $parentKey is not reachable',
  );

  await tester.tap(toggle);

  await _pumpFrames(tester);

  _expectNoException(tester);
}

Future<_SettingsHarness> _pumpSettings(
  WidgetTester tester, {
  Size size = _desktopSize,
  TargetPlatform platform = TargetPlatform.windows,
  Locale locale = const Locale('en'),
  AppearanceSettings initial = const AppearanceSettings(),
  double textScale = 1.0,
  bool failWrites = false,
  bool initialReadFailed = false,
}) async {
  tester.view.devicePixelRatio = 1.0;

  tester.view.physicalSize = size;

  addTearDown(
    tester.view.resetPhysicalSize,
  );

  addTearDown(
    tester.view.resetDevicePixelRatio,
  );

  final store = _MemoryStore()
    ..failWrites = failWrites;

  final persistence = AppearancePersistence(
    store: store,
    initialReadFailed: initialReadFailed,
  );

  final controller = AppearanceController(
    initial: initial,
  );

  void save() {
    unawaited(
      persistence.save(controller.value),
    );
  }

  controller.addListener(save);

  addTearDown(() {
    controller.removeListener(save);

    controller.dispose();

    persistence.dispose();
  });

  await tester.pumpWidget(
    ProviderScope(
      child: AppearanceScope(
        controller: controller,
        child: ValueListenableBuilder<AppearanceSettings>(
          valueListenable: controller,
          builder: (context, settings, _) {
            return MaterialApp(
              debugShowCheckedModeBanner: false,
              locale: locale,
              supportedLocales:
                  AppLocalizations.supportedLocales,
              localizationsDelegates:
                  AppLocalizations.localizationsDelegates,
              theme: AppTheme.light(
                settings.family,
              ).copyWith(
                platform: platform,
              ),
              darkTheme: AppTheme.dark(
                settings.family,
              ).copyWith(
                platform: platform,
              ),
              themeMode: settings.mode,
              themeAnimationDuration: Duration.zero,
              builder: (context, child) {
                final media = MediaQuery.of(context);

                return MediaQuery(
                  data: media.copyWith(
                    textScaler: TextScaler.linear(
                      textScale,
                    ),
                  ),
                  child: AdaptiveDesignHost(
                    child: child ??
                        const SizedBox.shrink(),
                  ),
                );
              },
              home: RepaintBoundary(
                key: const ValueKey('phase20-golden'),
                child: Scaffold(
                  body: SafeArea(
                    child: AppearanceScreen(
                      persistence: persistence,
                    ),
                  ),
                ),
              ),
            );
          },
        ),
      ),
    ),
  );

  await _pumpFrames(tester);

  _expectNoException(tester);

  return _SettingsHarness(
    controller: controller,
    persistence: persistence,
    store: store,
  );
}

class _SettingsHarness {
  const _SettingsHarness({
    required this.controller,
    required this.persistence,
    required this.store,
  });

  final AppearanceController controller;

  final AppearancePersistence persistence;

  final _MemoryStore store;
}

class _MemoryStore implements AppearanceStore {
  AppearanceSettings? current;

  final List<AppearanceSettings> writes = [];

  bool failReads = false;

  bool failWrites = false;

  @override
  Future<AppearanceSettings?> read() async {
    if (failReads) {
      throw StateError(
        'Simulated appearance storage read failure.',
      );
    }

    return current;
  }

  @override
  Future<void> write(
    AppearanceSettings settings,
  ) async {
    if (failWrites) {
      throw StateError(
        'Simulated appearance storage write failure.',
      );
    }

    writes.add(settings);

    current = settings;
  }
}
