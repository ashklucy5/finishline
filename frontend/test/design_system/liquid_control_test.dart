import 'package:finishline/design_system/components/controls.dart';
import 'package:finishline/design_system/surfaces/glass_surface.dart';
import 'package:finishline/design_system/surfaces/liquid_control.dart';
import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/theme/appearance.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/design_system/tokens/geometry.dart';
import 'package:finishline/design_system/tokens/glass.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  for (final family in ThemeFamily.values) {
    test('neutral canvas and accessible labels for ${family.name}', () {
      final light = AppTheme.light(family);
      final dark = AppTheme.dark(family);
      expect(light.scaffoldBackgroundColor, Colors.white);
      expect(dark.scaffoldBackgroundColor, const Color(0xFF141518));
      for (final theme in [light, dark]) {
        final colors = theme.extension<AppColors>()!;
        for (final ink in [colors.text, colors.muted]) {
          for (final base in [colors.canvas, colors.surface, colors.panel]) {
            final a = ink.computeLuminance() + 0.05;
            final b = base.computeLuminance() + 0.05;
            expect(a > b ? a / b : b / a, greaterThanOrEqualTo(4.5));
          }
        }
      }
    });
  }

  for (final brightness in Brightness.values) {
    for (final platform in [TargetPlatform.android, TargetPlatform.windows]) {
      testWidgets(
        'focus action on ${platform.name} ${brightness.name}',
        (tester) async {
          tester.view.devicePixelRatio = 1;
          tester.view.physicalSize = platform == TargetPlatform.android
              ? const Size(320, 640)
              : const Size(1440, 900);
          addTearDown(tester.view.resetPhysicalSize);
          addTearDown(tester.view.resetDevicePixelRatio);
          var taps = 0;
          await tester.pumpWidget(
            MaterialApp(
              theme: AppTheme.build(ThemeFamily.champagneGold, brightness),
              home: Scaffold(
                body: SafeArea(
                  child: Center(
                    child: Column(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        AppButton(
                          label: 'Start focus',
                          emphasized: true,
                          icon: Icons.play_arrow_rounded,
                          onPressed: () => taps++,
                        ),
                        const AppButton(label: 'Disabled', onPressed: null),
                      ],
                    ),
                  ),
                ),
              ),
            ),
          );
          final start = find.text('Start focus');
          final control = find.ancestor(
            of: start,
            matching: find.byType(LiquidControl),
          );
          expect(tester.widget<LiquidControl>(control).emphasized, isTrue);
          expect(AppGlass.focusReflection, 1.10);
          expect(
            tester.getSize(control).height,
            greaterThanOrEqualTo(AppSize.minimumTouchTarget),
          );
          await tester.tap(start);
          await tester.pumpAndSettle();
          expect(taps, 1);
          final disabled = find.widgetWithText(FilledButton, 'Disabled');
          expect(tester.widget<FilledButton>(disabled).onPressed, isNull);
          expect(tester.takeException(), isNull);
        },
        variant: TargetPlatformVariant({platform}),
      );
    }
  }

  testWidgets('reduced effects preserve the editor and disable blur', (
    tester,
  ) async {
    final appearance = AppearanceController(
      initial: const AppearanceSettings(motion: MotionPreference.off),
    );
    addTearDown(appearance.dispose);
    await tester.pumpWidget(
      AppearanceScope(
        controller: appearance,
        child: MaterialApp(
          theme: AppTheme.light(ThemeFamily.sunriseCoral),
          home: const Scaffold(
            body: GlassSurface(blur: true, child: AppTextField(label: 'Title')),
          ),
        ),
      ),
    );
    final filter = find.byType(BackdropFilter);
    expect(tester.widget<BackdropFilter>(filter).enabled, isTrue);
    await tester.enterText(find.byType(TextField), 'Keep my draft');
    final editor = tester.state<EditableTextState>(find.byType(EditableText));
    appearance.setReducedTransparency(true);
    await tester.pump();
    expect(tester.widget<BackdropFilter>(filter).enabled, isFalse);
    expect(
      tester.state<EditableTextState>(find.byType(EditableText)),
      same(editor),
    );
    expect(find.text('Keep my draft'), findsOneWidget);
    await tester.pumpWidget(const SizedBox.shrink());
  });
}
