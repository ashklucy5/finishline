import 'dart:ui' as ui;

import 'package:finishline/design_system/adaptive/adaptive_design_host.dart';
import 'package:finishline/design_system/localization/localization_extension.dart';
import 'package:finishline/design_system/surfaces/electric_border.dart';
import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/theme/appearance.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/design_system/tokens/geometry.dart';
import 'package:finishline/design_system/tokens/workspace_colors.dart';
import 'package:finishline/features/today/presentation/evidence_glass.dart';
import 'package:finishline/l10n/generated/app_localizations.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

const _windows = Size(1440, 900);

const _android = Size(390, 844);

const _filterKey = ValueKey<String>(
  'phase22b-filter',
);

const _openKey = ValueKey<String>(
  'phase22b-open',
);

const _headerKey = PageStorageKey<String>(
  'phase22b-project',
);

const _contentKey = ValueKey<String>(
  'phase22b-content',
);

Future<void> _frames(WidgetTester tester) async {
  for (var i = 0; i < 8; i++) {
    await tester.pump(
      const Duration(milliseconds: 100),
    );
  }

  expect(tester.takeException(), isNull);
}

Future<void> _mount(
  WidgetTester tester, {
  Size size = _windows,
  Brightness brightness = Brightness.dark,
  String language = 'en',
  double scale = 1,
  bool reduced = false,
  bool selected = false,
}) async {
  tester.view.devicePixelRatio = 1;
  tester.view.physicalSize = size;

  addTearDown(tester.view.resetDevicePixelRatio);
  addTearDown(tester.view.resetPhysicalSize);

  final controller = AppearanceController(
    initial: AppearanceSettings(
      mode: brightness == Brightness.dark
          ? ThemeMode.dark
          : ThemeMode.light,
      motion: MotionPreference.off,
      reduceTransparency: reduced,
    ),
  );

  addTearDown(controller.dispose);

  await tester.pumpWidget(
    AppearanceScope(
      controller: controller,
      child: MaterialApp(
        debugShowCheckedModeBanner: false,
        locale: Locale(language),
        localizationsDelegates:
            AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        theme: AppTheme.build(
          ThemeFamily.champagneGold,
          brightness,
        ).copyWith(
          platform: size.width >= 1024
              ? TargetPlatform.windows
              : TargetPlatform.android,
        ),
        themeAnimationDuration: Duration.zero,
        builder: (context, child) {
          return MediaQuery(
            data: MediaQuery.of(context).copyWith(
              textScaler: TextScaler.linear(scale),
            ),
            child: AdaptiveDesignHost(
              child: child!,
            ),
          );
        },
        home: _GlassTestPage(
          initiallySelected: selected,
        ),
      ),
    ),
  );

  await _frames(tester);
}

class _GlassTestPage extends StatefulWidget {
  const _GlassTestPage({
    required this.initiallySelected,
  });

  final bool initiallySelected;

  @override
  State<_GlassTestPage> createState() =>
      _GlassTestPageState();
}

class _GlassTestPageState extends State<_GlassTestPage> {
  late bool _selected;

  @override
  void initState() {
    super.initState();

    _selected = widget.initiallySelected;
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;

    final colors = WorkspaceColors.of(context);

    return Scaffold(
      body: SafeArea(
        child: SingleChildScrollView(
          padding: AppSpace.content,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              EvidenceGlassFilter(
                key: _filterKey,
                label: l.overviewDueSoon,
                color: colors.amber,
                selected: _selected,
                onPressed: () {
                  setState(() {
                    _selected = !_selected;
                  });
                },
              ),
              const SizedBox(height: AppSpace.md),
              EvidenceGlassDisclosure(
                id: 'phase22b-project',
                title: l.projects,
                icon: Icons.folder_outlined,
                color: colors.amber,
                subtitle: l.inProgress,
                content: (context) {
                  return Text(
                    context.l10n.projectHealth,
                    key: _contentKey,
                  );
                },
              ),
              const SizedBox(height: AppSpace.md),
              TextButton(
                key: _openKey,
                onPressed: () {
                  EvidenceGlassOverlay.show(
                    context: context,
                    child: Builder(
                      builder: (context) {
                        return Column(
                          mainAxisSize: MainAxisSize.min,
                          crossAxisAlignment:
                              CrossAxisAlignment.start,
                          children: [
                            Text(
                              context.l10n.taskDetails,
                            ),
                            Text(
                              context.l10n.dueDate,
                            ),
                            TextButton(
                              onPressed: () {
                                Navigator.of(context).pop();
                              },
                              child: Text(
                                context.l10n.close,
                              ),
                            ),
                          ],
                        );
                      },
                    ),
                  );
                },
                child: Text(l.overviewReviewTask),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

void main() {
  group('Phase 22B frosted inspector', () {
    for (final brightness in Brightness.values) {
      testWidgets(
        'Windows ${brightness.name} uses frosted dialog',
        (tester) async {
          await _mount(
            tester,
            brightness: brightness,
          );

          await tester.tap(find.byKey(_openKey));

          await _frames(tester);

          expect(
            find.byKey(
              const ValueKey('evidence-frosted-dialog'),
            ),
            findsOneWidget,
          );

          expect(
            find.byKey(
              const ValueKey('evidence-frosted-sheet'),
            ),
            findsNothing,
          );

          final blur = tester.widget<BackdropFilter>(
            find.byKey(
              const ValueKey('evidence-frosted-blur'),
            ),
          );

          expect(blur.enabled, isTrue);

          expect(find.text('Task details'), findsOneWidget);
        },
      );

      testWidgets(
        'Android ${brightness.name} uses frosted sheet',
        (tester) async {
          await _mount(
            tester,
            size: _android,
            brightness: brightness,
          );

          await tester.tap(find.byKey(_openKey));

          await _frames(tester);

          expect(
            find.byKey(
              const ValueKey('evidence-frosted-sheet'),
            ),
            findsOneWidget,
          );

          expect(
            find.byKey(
              const ValueKey('evidence-frosted-dialog'),
            ),
            findsNothing,
          );

          final blur = tester.widget<BackdropFilter>(
            find.byKey(
              const ValueKey('evidence-frosted-blur'),
            ),
          );

          expect(blur.enabled, isTrue);
        },
      );
    }

    testWidgets(
      'Reduced transparency disables backdrop filtering',
      (tester) async {
        await _mount(
          tester,
          reduced: true,
        );

        await tester.tap(find.byKey(_openKey));

        await _frames(tester);

        final blur = tester.widget<BackdropFilter>(
          find.byKey(
            const ValueKey('evidence-frosted-blur'),
          ),
        );

        expect(blur.enabled, isFalse);
      },
    );

    testWidgets(
      'Inspector closes normally',
      (tester) async {
        await _mount(tester);

        await tester.tap(find.byKey(_openKey));

        await _frames(tester);

        expect(
          find.byType(EvidenceFrostedSurface),
          findsOneWidget,
        );

        await tester.tap(find.text('Close'));

        await _frames(tester);

        expect(
          find.byType(EvidenceFrostedSurface),
          findsNothing,
        );
      },
    );

    testWidgets(
      'Chinese inspector uses ARB localization',
      (tester) async {
        await _mount(
          tester,
          language: 'zh',
        );

        await tester.tap(find.byKey(_openKey));

        await _frames(tester);

        expect(find.text('任务详情'), findsOneWidget);

        expect(find.text('Task details'), findsNothing);
      },
    );
  });

  group('Phase 22B electric filter', () {
    for (final selected in [false, true]) {
      testWidgets(
        'Matching material and electric bounds selected=$selected',
        (tester) async {
          await _mount(
            tester,
            selected: selected,
          );

          final filter = find.byKey(_filterKey);

          final electric = find.descendant(
            of: filter,
            matching: find.byType(ElectricBorder),
          );

          final material = find.descendant(
            of: filter,
            matching: find.byType(Material),
          );

          expect(electric, findsOneWidget);
          expect(material, findsOneWidget);

          expect(
            tester.getRect(electric),
            tester.getRect(material),
          );

          final border = tester.widget<ElectricBorder>(
            electric,
          );

          final surface = tester.widget<Material>(
            material,
          );

          final shape =
              surface.shape! as RoundedRectangleBorder;

          expect(
            shape.borderRadius,
            border.borderRadius,
          );
        },
      );
    }

    testWidgets(
      'Filter preserves accessible touch target',
      (tester) async {
        await _mount(
          tester,
          size: _android,
        );

        expect(
          tester.getSize(find.byKey(_filterKey)).height,
          greaterThanOrEqualTo(
            AppSize.minimumTouchTarget,
          ),
        );
      },
    );

    testWidgets(
      'Filter selection changes correctly',
      (tester) async {
        await _mount(tester);

        expect(
          tester.widget<EvidenceGlassFilter>(
            find.byKey(_filterKey),
          ).selected,
          isFalse,
        );

        await tester.tap(find.byKey(_filterKey));

        await _frames(tester);

        expect(
          tester.widget<EvidenceGlassFilter>(
            find.byKey(_filterKey),
          ).selected,
          isTrue,
        );
      },
    );

    testWidgets(
      'Electric painter follows visible filter bounds',
      (tester) async {
        await _mount(tester);

        final filter = find.byKey(_filterKey);

        final mouse = await tester.createGesture(
          kind: ui.PointerDeviceKind.mouse,
        );

        await mouse.addPointer();

        await mouse.moveTo(
          tester.getCenter(filter),
        );

        await _frames(tester);

        final painter = find.descendant(
          of: filter,
          matching: find.byKey(
            const ValueKey('electric-border-painter'),
          ),
        );

        expect(painter, findsOneWidget);

        expect(
          tester.getRect(painter),
          tester.getRect(filter),
        );

        await mouse.removePointer();

        await _frames(tester);
      },
    );
  });

  group('Phase 22B project disclosure', () {
    testWidgets(
      'Electric header contains folder and chevron',
      (tester) async {
        await _mount(tester);

        final header = find.byKey(_headerKey);

        expect(header, findsOneWidget);

        final folder = find.descendant(
          of: header,
          matching: find.byIcon(Icons.folder_outlined),
        );

        final chevron = find.descendant(
          of: header,
          matching: find.byIcon(
            Icons.keyboard_arrow_down_rounded,
          ),
        );

        expect(folder, findsOneWidget);

        expect(chevron, findsOneWidget);

        final bounds = tester.getRect(header);

        expect(
          tester.getRect(folder).left,
          greaterThan(bounds.left),
        );

        expect(
          tester.getRect(chevron).right,
          lessThan(bounds.right),
        );
      },
    );

    testWidgets(
      'Project expansion and collapse work',
      (tester) async {
        await _mount(tester);

        expect(
          find.byKey(_contentKey),
          findsNothing,
        );

        await tester.tap(find.byKey(_headerKey));

        await _frames(tester);

        expect(
          find.byKey(_contentKey),
          findsOneWidget,
        );

        await tester.tap(find.byKey(_headerKey));

        await _frames(tester);

        expect(
          find.byKey(_contentKey),
          findsNothing,
        );
      },
    );

    testWidgets(
      'Expanded content stays outside electric header',
      (tester) async {
        await _mount(tester);

        await tester.tap(find.byKey(_headerKey));

        await _frames(tester);

        expect(
          find.descendant(
            of: find.byKey(_headerKey),
            matching: find.byKey(_contentKey),
          ),
          findsNothing,
        );

        expect(
          find.byKey(_contentKey),
          findsOneWidget,
        );
      },
    );
  });

  group('Phase 22B adaptive layout', () {
    for (final size in const [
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
    ]) {
      for (final brightness in Brightness.values) {
        testWidgets(
          '${size.width}x${size.height} ${brightness.name}',
          (tester) async {
            await _mount(
              tester,
              size: size,
              brightness: brightness,
            );

            await tester.tap(find.byKey(_headerKey));

            await _frames(tester);

            expect(
              find.byKey(_contentKey),
              findsOneWidget,
            );

            await tester.ensureVisible(
              find.byKey(_openKey),
            );

            await tester.tap(find.byKey(_openKey));

            await _frames(tester);

            expect(
              find.byType(EvidenceFrostedSurface),
              findsOneWidget,
            );

            expect(tester.takeException(), isNull);
          },
        );
      }
    }

    for (final scale in [1.3, 1.5, 2.0]) {
      for (final language in ['en', 'zh']) {
        testWidgets(
          'Accessibility $scale language $language',
          (tester) async {
            await _mount(
              tester,
              size: const Size(320, 568),
              language: language,
              scale: scale,
            );

            await tester.ensureVisible(
              find.byKey(_openKey),
            );

            await tester.tap(find.byKey(_openKey));

            await _frames(tester);

            expect(
              find.byType(EvidenceFrostedSurface),
              findsOneWidget,
            );

            expect(tester.takeException(), isNull);
          },
        );
      }
    }
  });
}
