import 'dart:ui' as ui;

import 'package:finishline/app/finishline_app.dart';
import 'package:finishline/app/shell/workspace_navigation_bar.dart';
import 'package:finishline/core/configuration/appearance_store.dart';
import 'package:finishline/design_system/adaptive/adaptive_design_host.dart';
import 'package:finishline/design_system/surfaces/electric_border.dart';
import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/theme/appearance.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/design_system/tokens/geometry.dart';
import 'package:finishline/design_system/tokens/map_tokens.dart';
import 'package:finishline/design_system/tokens/typography.dart';
import 'package:finishline/features/execution/presentation/focus_timer.dart';
import 'package:finishline/features/runtime/runtime_controller.dart';
import 'package:finishline/features/settings/palette_picker.dart';
import 'package:finishline/features/settings/settings_theme_preview.dart';
import 'package:finishline/features/today/application/today_repository.dart';
import 'package:finishline/l10n/generated/app_localizations.dart';

import 'package:flutter/gestures.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/today_fixtures.dart';
import '../support/workspace_fakes.dart';

const _captureKey = ValueKey('phase22g-capture');

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  setUpAll(() async {
    final inter = FontLoader(AppTypography.family)
      ..addFont(rootBundle.load('assets/fonts/inter/Inter-Regular.ttf'))
      ..addFont(rootBundle.load('assets/fonts/inter/Inter-Bold.ttf'));

    await inter.load();

    final icons = FontLoader('MaterialIcons')
      ..addFont(rootBundle.load('fonts/MaterialIcons-Regular.otf'));

    await icons.load();
  });

  group('Phase 22G theme preview rendering', () {
    for (final family in ThemeFamily.values) {
      for (final reduced in [false, true]) {
        test(
          '${family.name} reduced=$reduced accurate preview brightness',
          () async {
            final light = await _previewPixels(
              family,
              ThemeMode.light,
              reduced,
            );

            final dark = await _previewPixels(family, ThemeMode.dark, reduced);

            final system = await _previewPixels(
              family,
              ThemeMode.system,
              reduced,
            );

            expect(light.$1.computeLuminance(), greaterThan(.55));

            expect(dark.$1.computeLuminance(), lessThan(.20));

            expect(system.$1.computeLuminance(), greaterThan(.55));

            expect(system.$2.computeLuminance(), lessThan(.20));
          },
        );
      }

      test('${family.name} preview responds to palette changes', () {
        final other = family == ThemeFamily.glacierLime
            ? ThemeFamily.arcticBlue
            : ThemeFamily.glacierLime;

        final first = ThemeWindowPainter(
          family: family,
          mode: ThemeMode.dark,
          reducedTransparency: false,
        );

        final second = ThemeWindowPainter(
          family: other,
          mode: ThemeMode.dark,
          reducedTransparency: false,
        );

        expect(second.shouldRepaint(first), isTrue);

        expect(first.shouldRepaint(first), isFalse);
      });
    }

    test('preview responds to reduced transparency', () {
      const original = ThemeWindowPainter(
        family: ThemeFamily.glacierLime,
        mode: ThemeMode.system,
        reducedTransparency: false,
      );

      const reduced = ThemeWindowPainter(
        family: ThemeFamily.glacierLime,
        mode: ThemeMode.system,
        reducedTransparency: true,
      );

      expect(reduced.shouldRepaint(original), isTrue);
    });
  });

  group('Phase 22G focus gradients', () {
    for (final family in ThemeFamily.values) {
      for (final brightness in Brightness.values) {
        final name = '${family.name} ${brightness.name}';

        test('$name uses the selected accent', () {
          final painter = _ring(family, brightness);

          expect(painter.ringColor, family.accent(brightness));

          expect(painter.ringGradient.first, painter.ringGradient.last);

          expect(painter.ringGradient.toSet().length, greaterThan(1));
        });

        test('$name reduced transparency remains solid', () {
          final painter = _ring(family, brightness, solid: true);

          expect(painter.ringGradient.toSet(), hasLength(1));
        });

        test('$name overtime preserves warning color', () {
          final painter = _ring(family, brightness, overtime: true);

          final colors = AppPalettes.resolve(family, brightness);

          expect(painter.ringColor, colors.warning);
        });

        test('$name paused timer is visually distinct', () {
          final running = _ring(family, brightness);

          final paused = _ring(family, brightness, paused: true);

          expect(paused.ringColor, isNot(running.ringColor));

          expect(paused.shouldRepaint(running), isTrue);
        });

        test('$name painter handles small dimensions', () {
          final recorder = ui.PictureRecorder();

          final canvas = Canvas(recorder);

          final painter = _ring(family, brightness);

          for (final size in const [
            Size.zero,
            Size(12, 12),
            Size(80, 80),
            Size(240, 240),
            Size(480, 480),
          ]) {
            expect(() => painter.paint(canvas, size), returnsNormally);
          }

          recorder.endRecording().dispose();
        });
      }
    }

    test('untimed focus remains untimed', () {
      final result = FocusTimerValue.calculate(
        effort: const Duration(minutes: 12),
        plannedMinutes: null,
        active: true,
      );

      expect(result.untimed, isTrue);
      expect(result.overtime, isFalse);
      expect(result.progress, 0);
    });

    test('focus countdown retains correct progress', () {
      final result = FocusTimerValue.calculate(
        effort: const Duration(minutes: 5),
        plannedMinutes: 25,
        active: true,
      );

      expect(result.progress, closeTo(.8, .0001));
      expect(result.overtime, isFalse);
      expect(result.untimed, isFalse);
    });

    test('overtime keeps elapsed overtime semantics', () {
      final result = FocusTimerValue.calculate(
        effort: const Duration(minutes: 26),
        plannedMinutes: 25,
        active: true,
      );

      expect(result.overtime, isTrue);
      expect(result.text, startsWith('+'));
    });
  });

  group('Phase 22G completed Map paths', () {
    for (final family in ThemeFamily.values) {
      for (final brightness in Brightness.values) {
        test('${family.name} ${brightness.name} preserves green', () {
          final dark = brightness == Brightness.dark;

          final palette = MapPalette.resolve(dark, family.accent(brightness));

          expect(
            palette.completed,
            dark ? const Color(0xFF91E8C9) : const Color(0xFF35AA87),
          );

          expect(palette.selected, family.accent(brightness));
        });
      }
    }
  });

  group('Phase 22G glass interaction', () {
    for (final family in ThemeFamily.values) {
      for (final brightness in Brightness.values) {
        testWidgets('${family.name} ${brightness.name} selection', (
          tester,
        ) async {
          final controller = await _pumpRefinement(
            tester,
            brightness: brightness,
          );

          final target = find.byKey(ValueKey('palette-action-${family.name}'));

          await tester.ensureVisible(target);

          await tester.pump();

          await tester.tap(target);

          await _frames(tester);

          expect(controller.value.family, family);

          expect(
            Theme.of(tester.element(target)).colorScheme.primary,
            family.accent(brightness),
          );

          final electric = tester.widget<ElectricBorder>(
            find.byKey(ValueKey('palette-electric-${family.name}')),
          );

          expect(electric.color, family.accent(brightness));

          expect(tester.takeException(), isNull);
        });
      }
    }

    testWidgets('electric hover appears and stops after pointer exit', (
      tester,
    ) async {
      await _pumpRefinement(tester);

      final target = find.byKey(const ValueKey('palette-action-arcticBlue'));

      await tester.ensureVisible(target);
      await tester.pump();

      final mouse = await tester.createGesture(kind: PointerDeviceKind.mouse);

      await mouse.addPointer(location: Offset.zero);

      try {
        await mouse.moveTo(tester.getCenter(target));

        await tester.pump();

        await tester.pump(const Duration(milliseconds: 120));

        final painter = find.descendant(
          of: find.byKey(const ValueKey('palette-electric-arcticBlue')),
          matching: find.byKey(const ValueKey('electric-border-painter')),
        );

        expect(painter, findsOneWidget);

        await mouse.moveTo(Offset.zero);

        await _frames(tester);

        expect(painter, findsNothing);
      } finally {
        await mouse.removePointer();
        await tester.pump();
      }

      expect(tester.takeException(), isNull);
    });

    testWidgets('reduced transparency retains palette selection', (
      tester,
    ) async {
      final controller = await _pumpRefinement(tester, reduced: true);

      final target = find.byKey(const ValueKey('palette-action-irisViolet'));

      await tester.ensureVisible(target);

      await tester.tap(target);

      await _frames(tester);

      expect(controller.value.family, ThemeFamily.irisViolet);

      expect(controller.value.reduceTransparency, isTrue);

      expect(tester.takeException(), isNull);
    });

    testWidgets('theme previews retain selected semantics', (tester) async {
      final handle = tester.ensureSemantics();

      try {
        await _pumpRefinement(tester);

        final finder = find.byKey(const ValueKey('settings-theme-dark'));

        final node = tester.getSemantics(finder);

        expect(node.flagsCollection.isSelected, ui.Tristate.isTrue);

        expect(node.flagsCollection.isButton, isTrue);
      } finally {
        handle.dispose();
      }
    });

    testWidgets('switching brightness preserves the selected family', (
      tester,
    ) async {
      final controller = await _pumpRefinement(
        tester,
        family: ThemeFamily.titanium,
      );

      final light = find.byKey(const ValueKey('settings-theme-light'));

      await tester.ensureVisible(light);

      await tester.tap(light);

      await _frames(tester);

      expect(controller.value.mode, ThemeMode.light);

      expect(controller.value.family, ThemeFamily.titanium);

      expect(tester.takeException(), isNull);
    });
  });

  group('Phase 22G responsive localization', () {
    const viewports = [
      Size(320, 568),
      Size(360, 800),
      Size(390, 844),
      Size(412, 915),
      Size(844, 390),
      Size(768, 1024),
      Size(1024, 768),
      Size(1280, 720),
      Size(1440, 900),
      Size(1920, 1080),
    ];

    for (final size in viewports) {
      for (final brightness in Brightness.values) {
        for (final locale in const [Locale('en'), Locale('zh')]) {
          testWidgets('${size.width}x${size.height} '
              '${brightness.name} ${locale.languageCode}', (tester) async {
            await _pumpRefinement(
              tester,
              size: size,
              brightness: brightness,
              locale: locale,
            );

            for (final family in ThemeFamily.values) {
              final target = find.byKey(
                ValueKey('palette-action-${family.name}'),
              );

              expect(target, findsOneWidget);

              await tester.ensureVisible(target);

              await tester.pump();

              final rect = tester.getRect(target);

              expect(
                tester.getSize(target).height,
                greaterThanOrEqualTo(AppSize.minimumTouchTarget),
              );

              expect(rect.left, greaterThanOrEqualTo(-.5));

              expect(rect.right, lessThanOrEqualTo(size.width + .5));

              expect(
                find.text(family.localizedLabel(tester.element(target))),
                findsOneWidget,
              );
            }

            for (final mode in ThemeMode.values) {
              expect(
                find.byKey(ValueKey('settings-theme-${mode.name}')),
                findsOneWidget,
              );
            }

            expect(tester.takeException(), isNull);
          });
        }
      }
    }

    for (final scale in [1.3, 1.5, 2.0]) {
      for (final locale in const [Locale('en'), Locale('zh')]) {
        for (final brightness in Brightness.values) {
          testWidgets('Accessibility $scale '
              '${locale.languageCode} ${brightness.name}', (tester) async {
            final controller = await _pumpRefinement(
              tester,
              size: const Size(320, 568),
              textScale: scale,
              locale: locale,
              brightness: brightness,
            );

            final target = find.byKey(
              const ValueKey('palette-action-titanium'),
            );

            await tester.ensureVisible(target);

            await tester.pump();

            await tester.tap(target);

            await _frames(tester);

            expect(controller.value.family, ThemeFamily.titanium);

            expect(tester.takeException(), isNull);
          });
        }
      }
    }
  });

  group('Phase 22G Android Overview reachability', () {
    for (final size in const [
      Size(320, 568),
      Size(360, 800),
      Size(390, 844),
      Size(412, 915),
    ]) {
      for (final mode in [ThemeMode.dark, ThemeMode.light]) {
        testWidgets('${size.width}x${size.height} ${mode.name}', (
          tester,
        ) async {
          _viewport(tester, size);

          await tester.pumpWidget(
            ProviderScope(
              overrides: [
                runtimeGatewayProvider.overrideWithValue(FakeRuntimeGateway()),
                todayRepositoryProvider.overrideWithValue(
                  fakeTodayRepository(empty: true),
                ),
              ],
              child: FinishlineApp(
                appearanceStore: MemoryAppearanceStore(),
                initialAppearance: AppearanceLoad(
                  settings: AppearanceSettings(
                    mode: mode,
                    motion: MotionPreference.off,
                  ),
                ),
              ),
            ),
          );

          final schedule = find.byKey(const ValueKey('overview-schedule'));

          await _waitFor(tester, schedule);

          final workspace = find.byKey(const ValueKey('today-workspace'));

          expect(workspace, findsOneWidget);

          final navigation = find.byType(WorkspaceBottomNavigation);

          expect(navigation, findsOneWidget);

          final scrollable = find.descendant(
            of: workspace,
            matching: find.byType(Scrollable),
          );

          expect(scrollable, findsWidgets);

          final state = tester.state<ScrollableState>(scrollable.first);

          final position = state.position;

          if (position.hasContentDimensions && position.maxScrollExtent > 0) {
            position.jumpTo(position.maxScrollExtent);
          }

          await _frames(tester);

          final scheduleRect = tester.getRect(schedule);

          final workspaceRect = tester.getRect(workspace);

          final navigationRect = tester.getRect(navigation);

          expect(
            scheduleRect.bottom,
            lessThanOrEqualTo(workspaceRect.bottom + 1),
            reason: 'Schedule must be reachable by scrolling.',
          );

          expect(
            scheduleRect.bottom,
            lessThanOrEqualTo(navigationRect.top + 1),
            reason:
                'Bottom navigation must not cover '
                'the schedule after scrolling.',
          );

          expect(scheduleRect.top, greaterThanOrEqualTo(workspaceRect.top - 1));

          expect(tester.takeException(), isNull);
        });
      }
    }
  });

  group('Phase 22G golden', () {
    for (final family in ThemeFamily.values) {
      for (final brightness in Brightness.values) {
        for (final mobile in [false, true]) {
          for (final reduced in [false, true]) {
            final platform = mobile ? 'android' : 'windows';

            final effect = reduced ? 'reduced' : 'glass';

            final name =
                '${platform}_${family.name}_'
                '${brightness.name}_$effect';

            testWidgets(name, (tester) async {
              await _pumpRefinement(
                tester,
                family: family,
                brightness: brightness,
                reduced: reduced,
                size: mobile ? const Size(390, 844) : const Size(1440, 900),
              );

              expect(tester.takeException(), isNull);

              await expectLater(
                find.byKey(_captureKey),
                matchesGoldenFile('goldens/phase22g/$name.png'),
              );
            });
          }
        }
      }
    }
  });
}

FocusRingPainter _ring(
  ThemeFamily family,
  Brightness brightness, {
  bool solid = false,
  bool overtime = false,
  bool paused = false,
}) {
  final colors = AppPalettes.resolve(family, brightness);

  return FocusRingPainter(
    progress: .75,
    dark: brightness == Brightness.dark,
    paused: paused,
    overtime: overtime,
    untimed: false,
    solid: solid,
    surface: colors.canvas,
    accent: colors.accent,
    warning: colors.warning,
  );
}

Future<(Color, Color)> _previewPixels(
  ThemeFamily family,
  ThemeMode mode,
  bool reduced,
) async {
  final recorder = ui.PictureRecorder();

  final canvas = Canvas(recorder);

  final painter = ThemeWindowPainter(
    family: family,
    mode: mode,
    reducedTransparency: reduced,
  );

  painter.paint(canvas, const Size(300, 180));

  final picture = recorder.endRecording();

  final image = await picture.toImage(300, 180);

  try {
    final bytes = await image.toByteData(format: ui.ImageByteFormat.rawRgba);

    if (bytes == null) {
      throw StateError('Preview image unavailable.');
    }

    Color pixel(int x, int y) {
      final index = (y * 300 + x) * 4;

      return Color.fromARGB(
        bytes.getUint8(index + 3),
        bytes.getUint8(index),
        bytes.getUint8(index + 1),
        bytes.getUint8(index + 2),
      );
    }

    return (pixel(30, 155), pixel(270, 155));
  } finally {
    image.dispose();

    picture.dispose();
  }
}

void _viewport(WidgetTester tester, Size size) {
  tester.view.devicePixelRatio = 1;

  tester.view.physicalSize = size;

  addTearDown(tester.view.resetPhysicalSize);

  addTearDown(tester.view.resetDevicePixelRatio);
}

Future<void> _frames(WidgetTester tester) async {
  await tester.pump();

  await tester.pump(const Duration(milliseconds: 100));

  await tester.pump(const Duration(milliseconds: 300));
}

Future<void> _waitFor(WidgetTester tester, Finder finder) async {
  for (var attempt = 0; attempt < 60; attempt++) {
    await tester.pump(const Duration(milliseconds: 50));

    if (finder.evaluate().isNotEmpty) {
      return;
    }
  }

  fail('Expected widget did not appear: $finder');
}

Future<AppearanceController> _pumpRefinement(
  WidgetTester tester, {
  ThemeFamily family = ThemeFamily.glacierLime,
  Brightness brightness = Brightness.dark,
  Size size = const Size(1440, 900),
  Locale locale = const Locale('en'),
  double textScale = 1,
  bool reduced = false,
}) async {
  _viewport(tester, size);

  final controller = AppearanceController(
    initial: AppearanceSettings(
      family: family,
      mode: brightness == Brightness.dark ? ThemeMode.dark : ThemeMode.light,
      motion: MotionPreference.off,
      reduceTransparency: reduced,
    ),
  );

  addTearDown(controller.dispose);

  final platform = size.width < 768
      ? TargetPlatform.android
      : TargetPlatform.windows;

  await tester.pumpWidget(
    AppearanceScope(
      controller: controller,
      child: ValueListenableBuilder<AppearanceSettings>(
        valueListenable: controller,
        builder: (context, settings, _) {
          return MaterialApp(
            debugShowCheckedModeBanner: false,
            locale: locale,
            supportedLocales: AppLocalizations.supportedLocales,
            localizationsDelegates: AppLocalizations.localizationsDelegates,
            theme: AppTheme.light(settings.family).copyWith(platform: platform),
            darkTheme: AppTheme.dark(
              settings.family,
            ).copyWith(platform: platform),
            themeMode: settings.mode,
            themeAnimationDuration: Duration.zero,
            builder: (context, child) {
              final media = MediaQuery.of(context);

              return MediaQuery(
                data: media.copyWith(textScaler: TextScaler.linear(textScale)),
                child: AdaptiveDesignHost(
                  child: child ?? const SizedBox.shrink(),
                ),
              );
            },
            home: Scaffold(
              body: RepaintBoundary(
                key: _captureKey,
                child: _PreviewFixture(controller: controller),
              ),
            ),
          );
        },
      ),
    ),
  );

  await _frames(tester);

  return controller;
}

class _PreviewFixture extends StatelessWidget {
  const _PreviewFixture({required this.controller});

  final AppearanceController controller;

  @override
  Widget build(BuildContext context) {
    final settings = controller.value;

    final media = MediaQuery.sizeOf(context);

    final desktop = media.width >= 768;

    final colors = AppColors.of(context);

    return ColoredBox(
      color: colors.canvas,
      child: SafeArea(
        child: SingleChildScrollView(
          padding: const EdgeInsets.all(AppSpace.md),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              SettingsThemePreview(
                desktop: desktop,
                value: settings.mode,
                onChanged: controller.setMode,
              ),

              const SizedBox(height: AppSpace.md),

              const PalettePicker(key: ValueKey('appearance-family')),

              const SizedBox(height: AppSpace.md),

              Center(
                child: SizedBox.square(
                  dimension: media.shortestSide * .34,
                  child: CustomPaint(
                    painter: _ring(
                      settings.family,
                      Theme.of(context).brightness,
                      solid: settings.reduceTransparency,
                    ),
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
