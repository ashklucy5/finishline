import 'dart:ui' show PointerDeviceKind;

import 'package:finishline/design_system/surfaces/electric_border.dart';
import 'package:finishline/design_system/theme/appearance.dart';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  const painterKey = ValueKey(
    'electric-border-painter',
  );

  const targetKey = ValueKey(
    'electric-border-target',
  );

  for (final brightness in Brightness.values) {
    testWidgets(
      'Electric border starts and stops on hover '
      '${brightness.name}',
      (tester) async {
        final appearance = AppearanceController(
          initial: const AppearanceSettings(),
        );

        addTearDown(appearance.dispose);

        await tester.pumpWidget(
          _BorderTestApp(
            appearance: appearance,
            brightness: brightness,
          ),
        );

        await tester.pumpAndSettle();

        expect(
          find.byKey(painterKey),
          findsNothing,
        );

        final mouse = await tester.createGesture(
          kind: PointerDeviceKind.mouse,
        );

        await mouse.addPointer(
          location: const Offset(5, 5),
        );

        await tester.pump();

        await mouse.moveTo(
          tester.getCenter(
            find.byKey(targetKey),
          ),
        );

        await tester.pump();

        expect(
          find.byKey(painterKey),
          findsOneWidget,
        );

        final paint = tester.widget<CustomPaint>(
          find.byKey(painterKey),
        );

        expect(paint.willChange, isTrue);

        var repaints = 0;

        void onRepaint() {
          repaints++;
        }

        final painter = paint.painter!;

        painter.addListener(onRepaint);

        try {
          await tester.pump(
            const Duration(milliseconds: 100),
          );

          await tester.pump(
            const Duration(milliseconds: 100),
          );

          expect(
            repaints,
            greaterThan(0),
          );
        } finally {
          painter.removeListener(onRepaint);
        }

        await mouse.moveTo(
          const Offset(5, 5),
        );

        await tester.pumpAndSettle();

        expect(
          find.byKey(painterKey),
          findsNothing,
        );

        expect(
          tester.binding.transientCallbackCount,
          0,
        );

        expect(tester.takeException(), isNull);

        await mouse.removePointer();

        await tester.pumpWidget(
          const SizedBox.shrink(),
        );
      },
    );
  }

  testWidgets(
    'Electric border respects disabled controls',
    (tester) async {
      final appearance = AppearanceController(
        initial: const AppearanceSettings(),
      );

      addTearDown(appearance.dispose);

      await tester.pumpWidget(
        _BorderTestApp(
          appearance: appearance,
          brightness: Brightness.dark,
          enabled: false,
        ),
      );

      await tester.pumpAndSettle();

      final mouse = await tester.createGesture(
        kind: PointerDeviceKind.mouse,
      );

      await mouse.addPointer(
        location: const Offset(5, 5),
      );

      await mouse.moveTo(
        tester.getCenter(
          find.byKey(targetKey),
        ),
      );

      await tester.pump();

      expect(
        find.byKey(painterKey),
        findsNothing,
      );

      expect(tester.takeException(), isNull);

      await mouse.removePointer();

      await tester.pumpWidget(
        const SizedBox.shrink(),
      );
    },
  );

  testWidgets(
    'Electric border respects disabled motion',
    (tester) async {
      final appearance = AppearanceController(
        initial: const AppearanceSettings(
          motion: MotionPreference.off,
        ),
      );

      addTearDown(appearance.dispose);

      await tester.pumpWidget(
        _BorderTestApp(
          appearance: appearance,
          brightness: Brightness.dark,
        ),
      );

      await tester.pumpAndSettle();

      final mouse = await tester.createGesture(
        kind: PointerDeviceKind.mouse,
      );

      await mouse.addPointer(
        location: const Offset(5, 5),
      );

      await mouse.moveTo(
        tester.getCenter(
          find.byKey(targetKey),
        ),
      );

      await tester.pumpAndSettle();

      expect(
        find.byKey(painterKey),
        findsOneWidget,
      );

      final paint = tester.widget<CustomPaint>(
        find.byKey(painterKey),
      );

      expect(paint.willChange, isFalse);

      expect(
        tester.binding.transientCallbackCount,
        0,
      );

      await mouse.removePointer();

      await tester.pumpWidget(
        const SizedBox.shrink(),
      );
    },
  );

  testWidgets(
    'Electric border preserves touch callbacks',
    (tester) async {
      final appearance = AppearanceController(
        initial: const AppearanceSettings(),
      );

      addTearDown(appearance.dispose);

      var taps = 0;

      await tester.pumpWidget(
        _BorderTestApp(
          appearance: appearance,
          brightness: Brightness.light,
          onTap: () {
            taps++;
          },
        ),
      );

      await tester.pumpAndSettle();

      final gesture = await tester.startGesture(
        tester.getCenter(
          find.byKey(targetKey),
        ),
      );

      await tester.pump();

      expect(
        find.byKey(painterKey),
        findsOneWidget,
      );

      await tester.pump(
        const Duration(milliseconds: 100),
      );

      await gesture.up();

      await tester.pumpAndSettle();

      expect(taps, 1);

      expect(
        find.byKey(painterKey),
        findsNothing,
      );

      expect(tester.takeException(), isNull);

      await tester.pumpWidget(
        const SizedBox.shrink(),
      );
    },
  );
}

class _BorderTestApp extends StatelessWidget {
  const _BorderTestApp({
    required this.appearance,
    required this.brightness,
    this.enabled = true,
    this.onTap,
  });

  final AppearanceController appearance;

  final Brightness brightness;

  final bool enabled;

  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    return AppearanceScope(
      controller: appearance,
      child: MaterialApp(
        theme: ThemeData(
          brightness: brightness,
        ),
        home: Scaffold(
          body: Center(
            child: ElectricBorder(
              enabled: enabled,
              borderRadius: BorderRadius.circular(18),
              child: InkWell(
                onTap: enabled
                    ? onTap ?? () {}
                    : null,
                child: const SizedBox(
                  key: ValueKey(
                    'electric-border-target',
                  ),
                  width: 240,
                  height: 100,
                  child: Center(
                    child: Text('Overview'),
                  ),
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}
