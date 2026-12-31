import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';

import 'package:finishline/design_system/motion/motion_policy.dart';
import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/theme/appearance.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/design_system/tokens/geometry.dart';
import 'package:finishline/design_system/tokens/motion.dart';
import 'package:finishline/design_system/tokens/typography.dart';
import 'package:finishline/dev/design_catalog.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  setUpAll(() async {
    final fontLoader = FontLoader(AppTypography.family)
      ..addFont(rootBundle.load('assets/fonts/inter/Inter-Regular.ttf'))
      ..addFont(rootBundle.load('assets/fonts/inter/Inter-Bold.ttf'));

    await fontLoader.load();

    final iconLoader = FontLoader('MaterialIcons')
      ..addFont(rootBundle.load('fonts/MaterialIcons-Regular.otf'));

    await iconLoader.load();
  });

  group('Theme system', () {
    for (final family in ThemeFamily.values) {
      for (final brightness in Brightness.values) {
        test('resolves ${family.name} ${brightness.name}', () {
          final theme = AppTheme.build(family, brightness);

          final colors = theme.extension<AppColors>();

          expect(colors, isNotNull);
          expect(theme.brightness, brightness);

          expect(theme.colorScheme.primary, colors!.action);

          expect(theme.scaffoldBackgroundColor, colors.canvas);

          expect(theme.textTheme.bodyMedium?.fontFamily, AppTypography.family);

          expect(
            _contrast(colors.text, colors.surface),
            greaterThanOrEqualTo(4.5),
          );

          expect(
            _contrast(colors.onAction, colors.action),
            greaterThanOrEqualTo(4.5),
          );
        });
      }
    }

    test('appearance family and brightness remain independent', () {
      final controller = AppearanceController();

      addTearDown(controller.dispose);

      expect(controller.value.family, ThemeFamily.champagneGold);

      expect(controller.value.mode, ThemeMode.dark);

      controller.setFamily(ThemeFamily.sunriseCoral);

      expect(controller.value.family, ThemeFamily.sunriseCoral);

      expect(controller.value.mode, ThemeMode.dark);

      controller.setMode(ThemeMode.light);

      expect(controller.value.family, ThemeFamily.sunriseCoral);

      expect(controller.value.mode, ThemeMode.light);
    });
  });

  group('Responsive constraints', () {
    test('resolves available window width', () {
      expect(WindowClass.resolve(320), WindowClass.compact);

      expect(WindowClass.resolve(599), WindowClass.compact);

      expect(WindowClass.resolve(600), WindowClass.medium);

      expect(WindowClass.resolve(1023), WindowClass.medium);

      expect(WindowClass.resolve(1024), WindowClass.expanded);

      expect(WindowClass.resolve(1439), WindowClass.expanded);

      expect(WindowClass.resolve(1440), WindowClass.wide);
    });

    for (final size in const [
      Size(320, 640),
      Size(390, 844),
      Size(768, 1024),
      Size(1024, 768),
      Size(1440, 900),
      Size(1920, 1080),
    ]) {
      testWidgets('catalog fits ${size.width} x ${size.height}', (
        tester,
      ) async {
        _setViewport(tester, size);

        await tester.pumpWidget(const DesignCatalogApp());

        await tester.pumpAndSettle();

        expect(tester.takeException(), isNull);

        expect(find.text('Product launch'), findsOneWidget);

        await tester.pumpWidget(const SizedBox.shrink());
      });
    }

    testWidgets('supports enlarged text', (tester) async {
      _setViewport(tester, const Size(390, 844));

      tester.platformDispatcher.textScaleFactorTestValue = 1.6;

      addTearDown(tester.platformDispatcher.clearTextScaleFactorTestValue);

      await tester.pumpWidget(const DesignCatalogApp());

      await tester.pumpAndSettle();

      expect(tester.takeException(), isNull);

      await tester.pumpWidget(const SizedBox.shrink());
    });
  });

  group('Motion policy', () {
    const settings = AppearanceSettings(ambientMotion: true);

    test('allows deliberate ambient movement', () {
      final policy = MotionPolicy.resolve(
        settings: settings,
        systemReduced: false,
      );

      expect(policy.transitions, isTrue);
      expect(policy.ambient, isTrue);

      expect(policy.duration(AppMotion.control), AppMotion.control);
    });

    test('respects operating system accessibility', () {
      final policy = MotionPolicy.resolve(
        settings: settings,
        systemReduced: true,
      );

      expect(policy.transitions, isFalse);
      expect(policy.ambient, isFalse);

      expect(policy.duration(AppMotion.content), Duration.zero);
    });

    for (final preference in [MotionPreference.reduced, MotionPreference.off]) {
      test('disables decorative motion for ${preference.name}', () {
        final policy = MotionPolicy.resolve(
          settings: settings.copyWith(motion: preference),
          systemReduced: false,
        );

        expect(policy.transitions, isFalse);
        expect(policy.ambient, isFalse);
      });
    }

    test('freezes ambience during focused work', () {
      final policy = MotionPolicy.resolve(
        settings: settings,
        systemReduced: false,
        focused: true,
      );

      expect(policy.transitions, isTrue);
      expect(policy.ambient, isFalse);
    });

    test('disables ambience for conservative rendering', () {
      final policy = MotionPolicy.resolve(
        settings: settings,
        systemReduced: false,
        quality: RenderQuality.conservative,
      );

      expect(policy.ambient, isFalse);
    });

    test('stops motion when not visible', () {
      final policy = MotionPolicy.resolve(
        settings: settings,
        systemReduced: false,
        visible: false,
      );

      expect(policy.transitions, isFalse);
      expect(policy.ambient, isFalse);
    });

    test('stops motion in the background', () {
      final policy = MotionPolicy.resolve(
        settings: settings,
        systemReduced: false,
        foreground: false,
      );

      expect(policy.transitions, isFalse);
      expect(policy.ambient, isFalse);
    });

    test('respects reduced transparency', () {
      final policy = MotionPolicy.resolve(
        settings: settings.copyWith(reduceTransparency: true),
        systemReduced: false,
      );

      expect(policy.ambient, isFalse);
    });

    testWidgets('disposes the ambient animation controller', (tester) async {
      _setViewport(tester, const Size(1440, 900));

      await tester.pumpWidget(
        const DesignCatalogApp(
          initial: AppearanceSettings(ambientMotion: true),
        ),
      );

      await tester.pump(const Duration(milliseconds: 500));

      await tester.pumpWidget(const SizedBox.shrink());

      await tester.pump();

      expect(tester.takeException(), isNull);

      expect(tester.binding.transientCallbackCount, 0);
    });
  });

  group('Component interaction', () {
    testWidgets('switches theme through appearance controls', (tester) async {
      _setViewport(tester, const Size(1440, 900));

      await tester.pumpWidget(const DesignCatalogApp());

      await tester.pumpAndSettle();

      final familyControl = find.byKey(const ValueKey('theme-family'));

      await tester.ensureVisible(familyControl);
      await tester.tap(familyControl);
      await tester.pumpAndSettle();

      await tester.tap(find.text('Iris Violet').last);

      await tester.pumpAndSettle();

      final application = tester.widget<MaterialApp>(find.byType(MaterialApp));

      expect(
        application.darkTheme?.extension<AppColors>()?.canvas,
        AppPalettes.resolve(ThemeFamily.irisViolet, Brightness.dark).canvas,
      );

      expect(tester.takeException(), isNull);
    });

    testWidgets('opens and closes the glass dialog', (tester) async {
      _setViewport(tester, const Size(1440, 900));

      await tester.pumpWidget(const DesignCatalogApp());

      await tester.pumpAndSettle();

      final action = find.text('Start focus');

      await tester.ensureVisible(action);
      await tester.tap(action);
      await tester.pumpAndSettle();

      expect(find.text('Focus preview'), findsOneWidget);

      await tester.tap(find.text('Close'));
      await tester.pumpAndSettle();

      expect(find.text('Focus preview'), findsNothing);

      expect(tester.takeException(), isNull);
    });
  });

  group('Visual acceptance', () {
    for (final family in ThemeFamily.values) {
      for (final mode in [ThemeMode.light, ThemeMode.dark]) {
        testWidgets('reference capture ${family.name} ${mode.name}', (
          tester,
        ) async {
          _setViewport(tester, const Size(1440, 900));

          await tester.pumpWidget(
            DesignCatalogApp(
              initial: AppearanceSettings(
                family: family,
                mode: mode,
                motion: MotionPreference.off,
                ambientMotion: false,
              ),
            ),
          );

          await tester.pumpAndSettle();

          expect(tester.takeException(), isNull);

          await expectLater(
            find.byKey(const ValueKey('catalog-scene')),
            matchesGoldenFile(
              'goldens/'
              '${family.referenceName}_${mode.name}.png',
            ),
          );
        });
      }
    }
  });
}

void _setViewport(WidgetTester tester, Size size) {
  tester.view.devicePixelRatio = 1;
  tester.view.physicalSize = size;

  addTearDown(tester.view.resetPhysicalSize);

  addTearDown(tester.view.resetDevicePixelRatio);
}

double _contrast(Color first, Color second) {
  final firstLuminance = first.computeLuminance();

  final secondLuminance = second.computeLuminance();

  final lighter = firstLuminance > secondLuminance
      ? firstLuminance
      : secondLuminance;

  final darker = firstLuminance < secondLuminance
      ? firstLuminance
      : secondLuminance;

  return (lighter + 0.05) / (darker + 0.05);
}
