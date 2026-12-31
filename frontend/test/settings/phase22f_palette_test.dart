import 'dart:convert';
import 'dart:ui' as ui;

import 'package:finishline/core/configuration/appearance_store.dart';
import 'package:finishline/design_system/adaptive/adaptive_design_host.dart';
import 'package:finishline/design_system/surfaces/electric_border.dart';
import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/theme/appearance.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/design_system/tokens/map_tokens.dart';
import 'package:finishline/features/project_map/domain/project_graph.dart';
import 'package:finishline/features/project_map/layout/graph_layout.dart';
import 'package:finishline/features/project_map/presentation/graph_painter.dart';
import 'package:finishline/features/settings/palette_picker.dart';
import 'package:finishline/l10n/generated/app_localizations.dart';

import 'package:flutter/gestures.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:finishline/design_system/tokens/geometry.dart';

const englishNames = {
  ThemeFamily.glacierLime: 'Glacier Lime',
  ThemeFamily.arcticBlue: 'Arctic Blue',
  ThemeFamily.irisViolet: 'Iris Violet',
  ThemeFamily.titanium: 'Titanium',
};

const chineseNames = {
  ThemeFamily.glacierLime: '冰川青柠',
  ThemeFamily.arcticBlue: '北极蓝',
  ThemeFamily.irisViolet: '鸢尾紫',
  ThemeFamily.titanium: '钛银',
};

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  group('Phase 22F palette definitions', () {
    test('exactly four appearance families exist', () {
      expect(
        ThemeFamily.values,
        orderedEquals([
          ThemeFamily.glacierLime,
          ThemeFamily.arcticBlue,
          ThemeFamily.irisViolet,
          ThemeFamily.titanium,
        ]),
      );
    });

    test('Glacier Lime is the default', () {
      const settings = AppearanceSettings();

      expect(settings.family, ThemeFamily.glacierLime);
    });

    test('legacy Champagne Gold remains readable', () {
      final decoded = _legacyAppearance('champagneGold');

      expect(decoded.family, ThemeFamily.glacierLime);
    });

    test('legacy Sunrise Coral remains readable', () {
      final decoded = _legacyAppearance('sunriseCoral');

      expect(decoded.family, ThemeFamily.irisViolet);
    });

    test('invalid palette values are rejected', () {
      expect(() => _legacyAppearance('invalid-palette'), throwsFormatException);
    });

    for (final family in ThemeFamily.values) {
      test('${family.name} survives serialization', () {
        final original = AppearanceSettings(
          family: family,
          mode: ThemeMode.system,
          ambientMotion: true,
          reduceTransparency: true,
          compactDensity: true,
          fontPercent: 125,
        );

        final encoded = AppearanceCodec.encode(original);

        final decoded = AppearanceCodec.decode(encoded);

        expect(decoded, original);

        expect((jsonDecode(encoded) as Map)['family'], family.name);
      });

      for (final brightness in Brightness.values) {
        test('${family.name} ${brightness.name} resolves correctly', () {
          final theme = AppTheme.build(family, brightness);

          final colors = theme.extension<AppColors>()!;

          final accent = family.accent(brightness);

          expect(colors.accent, accent);
          expect(colors.action, accent);
          expect(colors.focus, accent);

          expect(theme.colorScheme.primary, accent);

          expect(
            _contrast(colors.action, colors.onAction),
            greaterThanOrEqualTo(4.5),
          );

          expect(
            _contrast(colors.text, colors.surface),
            greaterThanOrEqualTo(4.5),
          );
        });

        test('${family.name} ${brightness.name} preserves semantic colors', () {
          final reference = AppPalettes.resolve(
            ThemeFamily.glacierLime,
            brightness,
          );

          final actual = AppPalettes.resolve(family, brightness);

          expect(actual.success, reference.success);
          expect(actual.warning, reference.warning);
          expect(actual.danger, reference.danger);
          expect(actual.blocked, reference.blocked);
          expect(actual.canvas, reference.canvas);
          expect(actual.surface, reference.surface);
          expect(actual.panel, reference.panel);
          expect(actual.text, reference.text);
        });
      }
    }

    for (final brightness in Brightness.values) {
      test('${brightness.name} palettes have four distinct accents', () {
        final accents = ThemeFamily.values
            .map((family) => family.accent(brightness))
            .toSet();

        expect(accents, hasLength(4));
      });
    }
  });

  group('Phase 22F completed Map paths', () {
    for (final family in ThemeFamily.values) {
      for (final brightness in Brightness.values) {
        final dark = brightness == Brightness.dark;

        final expected = dark
            ? const Color(0xFF91E8C9)
            : const Color(0xFF35AA87);

        test('${family.name} ${brightness.name} completion is green', () {
          final palette = MapPalette.resolve(dark, family.accent(brightness));

          expect(palette.completed, expected);

          expect(palette.selected, family.accent(brightness));

          final colors = AppPalettes.resolve(family, brightness);

          expect(
            graphNodeColor(
              _task(
                id: 'completed',
                completed: true,
                layer: 0,
                position: const Offset(20, 40),
              ),
              colors,
            ),
            expected,
          );

          expect(
            graphNodeColor(
              _task(
                id: 'active',
                completed: false,
                layer: 1,
                position: const Offset(220, 40),
              ),
              colors,
            ),
            family.accent(brightness),
          );
        });

        test(
          '${family.name} ${brightness.name} painted completion stays green',
          () async {
            final layout = _layout(completedTarget: true);

            final painter = GraphConnectionPainter(
              layout: layout,
              camera: const GraphCamera(scale: 1, offset: Offset.zero),
              dark: dark,
              accent: family.accent(brightness),
              selectedId: 'b',
              criticalOnly: true,
              conservative: true,
              reduceTransparency: true,
            );

            final actual = await _sampleConnection(painter);

            _expectColorNear(actual, expected);
          },
        );

        test(
          '${family.name} ${brightness.name} active path follows palette',
          () async {
            final layout = _layout(completedTarget: false);

            final painter = GraphConnectionPainter(
              layout: layout,
              camera: const GraphCamera(scale: 1, offset: Offset.zero),
              dark: dark,
              accent: family.accent(brightness),
              selectedId: 'b',
              criticalOnly: true,
              conservative: true,
              reduceTransparency: true,
            );

            final actual = await _sampleConnection(painter);

            _expectColorNear(actual, family.accent(brightness));
          },
        );
      }
    }

    test('connection painter repaints after palette change', () {
      final layout = _layout(completedTarget: false);

      GraphConnectionPainter create(ThemeFamily family) {
        return GraphConnectionPainter(
          layout: layout,
          camera: const GraphCamera(scale: 1, offset: Offset.zero),
          dark: true,
          accent: family.accent(Brightness.dark),
          selectedId: 'b',
          criticalOnly: false,
          conservative: false,
          reduceTransparency: false,
        );
      }

      final original = create(ThemeFamily.glacierLime);

      final updated = create(ThemeFamily.arcticBlue);

      expect(updated.shouldRepaint(original), isTrue);
    });
  });

  group('Phase 22F settings interaction', () {
    for (final platform in [TargetPlatform.windows, TargetPlatform.android]) {
      for (final brightness in Brightness.values) {
        testWidgets(
          '${platform.name} ${brightness.name} switches all palettes',
          (tester) async {
            final controller = await _pumpPalette(
              tester,
              platform: platform,
              brightness: brightness,
            );

            for (final family in ThemeFamily.values) {
              final action = find.byKey(
                ValueKey('palette-action-${family.name}'),
              );

              expect(action, findsOneWidget);

              await tester.ensureVisible(action);

              await tester.pump();

              await tester.tap(action);

              await _pumpFrames(tester);

              expect(controller.value.family, family);

              final context = tester.element(action);

              expect(
                Theme.of(context).colorScheme.primary,
                family.accent(brightness),
              );

              expect(tester.takeException(), isNull);
            }
          },
        );
      }
    }

    testWidgets('palette selection preserves other appearance preferences', (
      tester,
    ) async {
      final controller = await _pumpPalette(
        tester,
        initial: const AppearanceSettings(
          family: ThemeFamily.glacierLime,
          motion: MotionPreference.off,
          compactDensity: true,
          reduceTransparency: true,
          ambientMotion: false,
          fontPercent: 125,
        ),
      );

      final target = find.byKey(const ValueKey('palette-action-irisViolet'));

      await tester.ensureVisible(target);
      await tester.tap(target);

      await _pumpFrames(tester);

      final settings = controller.value;

      expect(settings.family, ThemeFamily.irisViolet);
      expect(settings.motion, MotionPreference.off);
      expect(settings.compactDensity, isTrue);
      expect(settings.reduceTransparency, isTrue);
      expect(settings.ambientMotion, isFalse);
      expect(settings.fontPercent, 125);

      expect(tester.takeException(), isNull);
    });

    testWidgets('electric hover uses the individual palette accent', (
      tester,
    ) async {
      await _pumpPalette(tester, platform: TargetPlatform.windows);

      final target = find.byKey(const ValueKey('palette-action-arcticBlue'));

      final border = find.byKey(const ValueKey('palette-electric-arcticBlue'));

      await tester.ensureVisible(target);

      final electric = tester.widget<ElectricBorder>(border);

      expect(electric.color, ThemeFamily.arcticBlue.accent(Brightness.dark));

      final mouse = await tester.createGesture(kind: PointerDeviceKind.mouse);

      await mouse.addPointer(location: Offset.zero);

      await mouse.moveTo(tester.getCenter(target));

      await tester.pump();

      await tester.pump(const Duration(milliseconds: 120));

      expect(
        find.descendant(
          of: border,
          matching: find.byKey(const ValueKey('electric-border-painter')),
        ),
        findsOneWidget,
      );

      await mouse.moveTo(Offset.zero);

      await mouse.removePointer();

      await tester.pump();

      expect(tester.takeException(), isNull);
    });
  });

  group('Phase 22F localization', () {
    for (final locale in [const Locale('en'), const Locale('zh')]) {
      testWidgets('${locale.languageCode} displays localized palette labels', (
        tester,
      ) async {
        await _pumpPalette(tester, locale: locale);

        final expected = locale.languageCode == 'zh'
            ? chineseNames
            : englishNames;

        final other = locale.languageCode == 'zh' ? englishNames : chineseNames;

        for (final name in expected.values) {
          expect(find.text(name), findsOneWidget);
        }

        for (final name in other.values) {
          expect(find.text(name), findsNothing);
        }

        expect(
          find.text(locale.languageCode == 'zh' ? '配色方案' : 'Color palette'),
          findsOneWidget,
        );

        expect(tester.takeException(), isNull);
      });
    }
  });

  group('Phase 22F responsive accessibility', () {
    const sizes = [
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

    for (final size in sizes) {
      for (final brightness in Brightness.values) {
        testWidgets('${size.width}x${size.height} ${brightness.name}', (
          tester,
        ) async {
          await _pumpPalette(
            tester,
            size: size,
            brightness: brightness,
            platform: size.width < 768
                ? TargetPlatform.android
                : TargetPlatform.windows,
          );

          for (final family in ThemeFamily.values) {
            final target = find.byKey(
              ValueKey('palette-action-${family.name}'),
            );

            expect(target, findsOneWidget);

            await tester.ensureVisible(target);

            await tester.pump();

            final rectangle = tester.getRect(target);

            expect(rectangle.width, greaterThan(0));

            expect(
              tester.getSize(target).height,
              greaterThanOrEqualTo(AppSize.minimumTouchTarget),
            );

            expect(rectangle.left, greaterThanOrEqualTo(-.5));

            expect(rectangle.right, lessThanOrEqualTo(size.width + .5));
          }

          expect(tester.takeException(), isNull);
        });
      }
    }

    for (final scale in [1.3, 1.5, 2.0]) {
      for (final locale in [const Locale('en'), const Locale('zh')]) {
        testWidgets('${locale.languageCode} text scale $scale', (tester) async {
          final controller = await _pumpPalette(
            tester,
            platform: TargetPlatform.android,
            size: const Size(320, 568),
            locale: locale,
            textScale: scale,
          );

          final target = find.byKey(const ValueKey('palette-action-titanium'));

          await tester.ensureVisible(target);

          await tester.pump();

          await tester.tap(target);

          await _pumpFrames(tester);

          expect(controller.value.family, ThemeFamily.titanium);

          expect(tester.takeException(), isNull);
        });
      }
    }

    testWidgets('selected palette exposes accessible semantics', (
      tester,
    ) async {
      final semantics = tester.ensureSemantics();

      try {
        await _pumpPalette(tester);

        final target = find.bySemanticsLabel('Glacier Lime');

        expect(target, findsOneWidget);

        final node = tester.getSemantics(target);

        expect(node.flagsCollection.isSelected, ui.Tristate.isTrue);

        expect(node.flagsCollection.isButton, isTrue);

        expect(tester.takeException(), isNull);
      } finally {
        semantics.dispose();
      }
    });
  });
}

AppearanceSettings _legacyAppearance(String family) {
  final encoded = AppearanceCodec.encode(const AppearanceSettings());

  final data = jsonDecode(encoded) as Map<String, dynamic>;

  data['family'] = family;

  return AppearanceCodec.decode(jsonEncode(data));
}

double _contrast(Color a, Color b) {
  final first = a.computeLuminance();

  final second = b.computeLuminance();

  final high = first > second ? first : second;

  final low = first > second ? second : first;

  return (high + .05) / (low + .05);
}

GraphTask _task({
  required String id,
  required bool completed,
  required int layer,
  required Offset position,
}) {
  return GraphTask(
    id: id,
    title: id,
    status: completed ? 'completed' : 'in_progress',
    graphState: completed ? 'completed' : 'in_progress',
    taskType: 'task',
    layer: layer,
    priority: 1,
    revision: 1,
    estimateMinutes: 30,
    parentId: null,
    milestoneId: null,
    startBlocked: false,
    finishBlocked: false,
    timingUnverified: false,
    critical: true,
    floatMinutes: 0,
    savedPosition: position,
    layoutRevision: 1,
  );
}

GraphLayout _layout({required bool completedTarget}) {
  return GraphLayout(
    ProjectGraph(
      projectId: 'phase22f',
      title: 'Palette verification',
      revision: 1,
      nodes: [
        _task(
          id: 'a',
          completed: true,
          layer: 0,
          position: const Offset(20, 40),
        ),

        _task(
          id: 'b',
          completed: completedTarget,
          layer: 1,
          position: const Offset(220, 40),
        ),
      ],
      edges: const [
        GraphDependency(
          from: 'a',
          to: 'b',
          type: 'finish_to_start',
          lagMinutes: 0,
          reasonCode: '',
          critical: true,
        ),
      ],
      milestones: const [],
      layoutAvailable: true,
      criticalPathMinutes: 60,
      criticalPathReason: '',
      criticalPathsTruncated: false,
    ),
  );
}

Future<Color> _sampleConnection(GraphConnectionPainter painter) async {
  final recorder = ui.PictureRecorder();

  final canvas = Canvas(recorder);

  painter.paint(canvas, const Size(240, 80));

  final picture = recorder.endRecording();

  final image = await picture.toImage(240, 80);

  try {
    final bytes = await image.toByteData(format: ui.ImageByteFormat.rawRgba);

    if (bytes == null) {
      throw StateError('Map connection image could not be read.');
    }

    final offset = (40 * 240 + 120) * 4;

    final red = bytes.getUint8(offset);

    final green = bytes.getUint8(offset + 1);

    final blue = bytes.getUint8(offset + 2);

    final alpha = bytes.getUint8(offset + 3);

    expect(alpha, greaterThan(240), reason: 'The connection must be visible.');

    return Color.fromARGB(alpha, red, green, blue);
  } finally {
    image.dispose();

    picture.dispose();
  }
}

void _expectColorNear(Color actual, Color expected) {
  final actualValue = actual.toARGB32();

  final expectedValue = expected.toARGB32();

  for (final shift in [16, 8, 0]) {
    final actualChannel = (actualValue >> shift) & 255;

    final expectedChannel = (expectedValue >> shift) & 255;

    expect(
      actualChannel,
      closeTo(expectedChannel, 3),
      reason: 'Unexpected painted Map connection color.',
    );
  }
}

Future<AppearanceController> _pumpPalette(
  WidgetTester tester, {
  TargetPlatform platform = TargetPlatform.windows,
  Brightness brightness = Brightness.dark,
  Locale locale = const Locale('en'),
  Size? size,
  double textScale = 1,
  AppearanceSettings? initial,
}) async {
  final viewport =
      size ??
      (platform == TargetPlatform.android
          ? const Size(390, 844)
          : const Size(1440, 900));

  tester.view.devicePixelRatio = 1;

  tester.view.physicalSize = viewport;

  addTearDown(() {
    tester.view.resetPhysicalSize();

    tester.view.resetDevicePixelRatio();
  });

  final controller = AppearanceController(
    initial:
        initial ??
        AppearanceSettings(
          mode: brightness == Brightness.dark
              ? ThemeMode.dark
              : ThemeMode.light,
        ),
  );

  addTearDown(controller.dispose);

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
            home: const Scaffold(
              body: SafeArea(
                child: SingleChildScrollView(
                  child: PalettePicker(key: ValueKey('appearance-family')),
                ),
              ),
            ),
          );
        },
      ),
    ),
  );

  await _pumpFrames(tester);

  return controller;
}

Future<void> _pumpFrames(WidgetTester tester) async {
  await tester.pump();

  await tester.pump(const Duration(milliseconds: 80));

  await tester.pump(const Duration(milliseconds: 250));
}
