import 'package:finishline/design_system/adaptive/adaptive_design.dart';
import 'package:finishline/design_system/adaptive/adaptive_design_host.dart';
import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/design_system/tokens/geometry.dart';
import 'package:finishline/design_system/tokens/overview_tokens.dart';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  group('Adaptive design reference geometry', () {
    test('mobile reference preserves baseline', () {
      final design = AdaptiveDesign.resolve(
        const Size(390, 844),
      );

      expect(design.scale, closeTo(1, .0001));

      expect(design.typography.pageHeading, 24);

      expect(design.typography.heroTitle, 19);

      expect(design.typography.body, 13);

      expect(design.icons.project, 18);

      expect(design.desktop, isFalse);
    });

    test('desktop reference preserves baseline', () {
      final design = AdaptiveDesign.resolve(
        const Size(1440, 900),
      );

      expect(design.scale, closeTo(1, .0001));

      expect(design.typography.pageHeading, 32);

      expect(design.typography.heroTitle, 24);

      expect(design.typography.metric, 26);

      expect(design.icons.project, 20);

      expect(design.desktop, isTrue);
    });

    test('Windows 125 percent configuration', () {
      final design = AdaptiveDesign.resolve(
        const Size(
          1920 / 1.25,
          1080 / 1.25,
        ),
      );

      expect(design.viewport.width, 1536);

      expect(design.viewport.height, 864);

      expect(
        design.typography.pageHeading,
        inInclusiveRange(31.0, 33.0),
      );

      expect(
        design.typography.metric,
        inInclusiveRange(25.0, 27.0),
      );

      expect(
        design.typography.heroTitle,
        inInclusiveRange(23.0, 25.0),
      );
    });

    test('Android 420 dpi configuration', () {
      const density = 420 / 160;

      final design = AdaptiveDesign.resolve(
        const Size(
          1080 / density,
          2400 / density,
        ),
      );

      expect(
        design.viewport.width,
        closeTo(411.43, .01),
      );

      expect(
        design.viewport.height,
        closeTo(914.29, .01),
      );

      expect(
        design.typography.pageHeading,
        inInclusiveRange(23.0, 25.0),
      );

      expect(design.desktop, isFalse);
    });

    test('equivalent logical resolutions have identical tokens', () {
      final first = AdaptiveDesign.resolve(
        const Size(1440, 900),
      );

      final second = AdaptiveDesign.resolve(
        const Size(
          2880 / 2,
          1800 / 2,
        ),
      );

      expect(first, second);

      expect(
        first.typography.pageHeading,
        second.typography.pageHeading,
      );

      expect(
        first.icons.project,
        second.icons.project,
      );

      expect(
        first.spacing.section,
        second.spacing.section,
      );

      expect(
        first.geometry.panelRadius,
        second.geometry.panelRadius,
      );
    });

    test('continuous width changes avoid typography jumps', () {
      var previous = AdaptiveDesign.resolve(
        const Size(280, 900),
      );

      for (var width = 281; width <= 3840; width++) {
        final current = AdaptiveDesign.resolve(
          Size(width.toDouble(), 900),
        );

        final difference = (
          current.typography.pageHeading -
          previous.typography.pageHeading
        ).abs();

        expect(
          difference,
          lessThan(.1),
          reason: 'Unexpected font jump at width $width',
        );

        previous = current;
      }
    });

    test('desktop structure breakpoint preserves typography', () {
      final before = AdaptiveDesign.resolve(
        const Size(1023, 768),
      );

      final after = AdaptiveDesign.resolve(
        const Size(1024, 768),
      );

      expect(before.desktop, isFalse);

      expect(after.desktop, isTrue);

      expect(
        (
          before.typography.pageHeading -
          after.typography.pageHeading
        ).abs(),
        lessThan(.1),
      );
    });

    test('invalid and extreme dimensions remain bounded', () {
      for (final size in const [
        Size.zero,
        Size(1, 1),
        Size(240, 320),
        Size(320, 640),
        Size(390, 844),
        Size(768, 1024),
        Size(1920, 1080),
        Size(3840, 2160),
        Size(7680, 4320),
        Size(double.infinity, double.infinity),
      ]) {
        final design = AdaptiveDesign.resolve(size);

        expect(design.scale.isFinite, isTrue);

        expect(
          design.typography.pageHeading,
          inInclusiveRange(22.0, 35.0),
        );

        expect(
          design.typography.body,
          inInclusiveRange(13.0, 16.0),
        );

        expect(
          design.geometry.touchTarget,
          greaterThanOrEqualTo(
            AppSize.minimumTouchTarget,
          ),
        );

        expect(
          design.geometry.progressHeight,
          inInclusiveRange(5.0, 9.0),
        );

        expect(
          design.spacing.section,
          inInclusiveRange(10.0, 22.0),
        );
      }
    });

    test('landscape dimensions stay usable', () {
      final design = AdaptiveDesign.resolve(
        const Size(844, 390),
      );

      expect(design.landscape, isTrue);

      expect(design.shortViewport, isTrue);

      expect(
        design.typography.body,
        greaterThanOrEqualTo(13),
      );
    });

    test('large displays do not produce giant typography', () {
      final design = AdaptiveDesign.resolve(
        const Size(5120, 2880),
      );

      expect(
        design.typography.pageHeading,
        lessThanOrEqualTo(35),
      );

      expect(
        design.typography.heroTitle,
        lessThanOrEqualTo(27),
      );

      expect(
        design.typography.metric,
        lessThanOrEqualTo(28),
      );
    });
  });

  group('Adaptive design application integration', () {
    testWidgets('window resizing updates design tokens', (
      tester,
    ) async {
      tester.view.devicePixelRatio = 1;

      tester.view.physicalSize = const Size(390, 844);

      addTearDown(tester.view.resetPhysicalSize);

      addTearDown(tester.view.resetDevicePixelRatio);

      AdaptiveDesign? observed;

      await tester.pumpWidget(
        _application(
          child: Builder(
            builder: (context) {
              observed = AdaptiveDesign.of(context);

              return const SizedBox.shrink();
            },
          ),
        ),
      );

      await tester.pumpAndSettle();

      expect(observed!.desktop, isFalse);

      expect(observed!.typography.pageHeading, 24);

      tester.view.physicalSize = const Size(1440, 900);

      await tester.pumpAndSettle();

      expect(observed!.desktop, isTrue);

      expect(observed!.typography.pageHeading, 32);

      expect(tester.takeException(), isNull);
    });

    testWidgets('accessibility text scaling is preserved', (
      tester,
    ) async {
      double? result;

      await tester.pumpWidget(
        MaterialApp(
          theme: AppTheme.light(
            ThemeFamily.champagneGold,
          ),
          home: MediaQuery(
            data: const MediaQueryData(
              size: Size(390, 844),
              textScaler: TextScaler.linear(1.5),
            ),
            child: AdaptiveDesignHost(
              child: Builder(
                builder: (context) {
                  result = MediaQuery.textScalerOf(
                    context,
                  ).scale(20);

                  return const SizedBox.shrink();
                },
              ),
            ),
          ),
        ),
      );

      await tester.pumpAndSettle();

      expect(result, 30);

      expect(tester.takeException(), isNull);
    });

    testWidgets('keyboard height does not rescale typography', (
      tester,
    ) async {
      final values = <double>[];

      Widget application(double keyboard) {
        return MaterialApp(
          theme: AppTheme.light(
            ThemeFamily.champagneGold,
          ),
          home: MediaQuery(
            data: MediaQueryData(
              size: const Size(390, 844),
              viewInsets: EdgeInsets.only(
                bottom: keyboard,
              ),
            ),
            child: AdaptiveDesignHost(
              child: Builder(
                builder: (context) {
                  values.add(
                    AdaptiveDesign.of(
                      context,
                    ).typography.pageHeading,
                  );

                  return const SizedBox.shrink();
                },
              ),
            ),
          ),
        );
      }

      await tester.pumpWidget(application(0));

      await tester.pumpAndSettle();

      final before = values.last;

      await tester.pumpWidget(application(320));

      await tester.pumpAndSettle();

      expect(values.last, before);
    });

    testWidgets('permanent system insets are respected', (
      tester,
    ) async {
      AdaptiveDesign? result;

      await tester.pumpWidget(
        MaterialApp(
          theme: AppTheme.dark(
            ThemeFamily.champagneGold,
          ),
          home: MediaQuery(
            data: const MediaQueryData(
              size: Size(390, 844),
              viewPadding: EdgeInsets.only(
                top: 24,
                bottom: 20,
              ),
            ),
            child: AdaptiveDesignHost(
              child: Builder(
                builder: (context) {
                  result = AdaptiveDesign.of(context);

                  return const SizedBox.shrink();
                },
              ),
            ),
          ),
        ),
      );

      await tester.pumpAndSettle();

      expect(result!.viewport, const Size(390, 800));
    });

    for (final brightness in Brightness.values) {
      testWidgets(
        'Overview consumes adaptive tokens ${brightness.name}',
        (tester) async {
          tester.view.devicePixelRatio = 1.25;

          tester.view.physicalSize = const Size(1920, 1080);

          addTearDown(tester.view.resetPhysicalSize);

          addTearDown(tester.view.resetDevicePixelRatio);

          await tester.pumpWidget(
            MaterialApp(
              theme: AppTheme.build(
                ThemeFamily.champagneGold,
                brightness,
              ),
              home: AdaptiveDesignHost(
                child: Builder(
                  builder: (context) {
                    final design = AdaptiveDesign.of(context);

                    expect(
                      OverviewTypography.heading(
                        context,
                      ).fontSize,
                      design.typography.pageHeading,
                    );

                    expect(
                      OverviewGeometry.projectIcon(context),
                      design.icons.project,
                    );

                    expect(
                      OverviewGeometry.heroHeight(context),
                      greaterThan(170),
                    );

                    return const SizedBox.shrink();
                  },
                ),
              ),
            ),
          );

          await tester.pumpAndSettle();

          expect(tester.takeException(), isNull);
        },
      );
    }
  });
}

Widget _application({
  required Widget child,
}) {
  return MaterialApp(
    theme: AppTheme.light(
      ThemeFamily.champagneGold,
    ),
    home: AdaptiveDesignHost(
      child: child,
    ),
  );
}
