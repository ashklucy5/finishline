import 'package:finishline/app/finishline_app.dart';
import 'package:finishline/app/navigation/workspace_navigation.dart';
import 'package:finishline/app/shell/workspace_deck.dart';
import 'package:finishline/core/configuration/appearance_store.dart';
import 'package:finishline/design_system/components/overlays.dart';
import 'package:finishline/design_system/layout/route_keyboard_viewport.dart';
import 'package:finishline/design_system/motion/keyboard_motion.dart';
import 'package:finishline/design_system/surfaces/ambient_backdrop.dart';
import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/theme/appearance.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/design_system/tokens/motion.dart';
import 'package:finishline/features/execution/application/focus_controller.dart';
import 'package:finishline/features/execution/presentation/focus_screen.dart';
import 'package:finishline/features/project_map/presentation/project_map_screen.dart';
import 'package:finishline/features/runtime/runtime_controller.dart';
import 'package:finishline/features/today/application/today_repository.dart';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/today_fixtures.dart';
import '../support/workspace_fakes.dart';

void main() {
  testWidgets(
    'destinations mount lazily and retain state '
    'without hidden layout',
    (tester) async {
      _viewport(tester);

      final layouts = [0, 0];

      final selected = ValueNotifier(0);

      addTearDown(selected.dispose);

      await tester.pumpWidget(
        MaterialApp(
          home: Scaffold(
            body: ValueListenableBuilder<int>(
              valueListenable: selected,
              builder: (context, index, _) => WorkspaceDeck(
                index: index,
                itemCount: 2,
                itemBuilder: (_, page) => LayoutBuilder(
                  builder: (_, _) {
                    layouts[page]++;

                    return _Counter(
                      key: ValueKey('counter-$page'),
                    );
                  },
                ),
              ),
            ),
          ),
        ),
      );

      await tester.pumpAndSettle();

      expect(layouts[0], greaterThan(0));
      expect(layouts[1], 0);

      await tester.tap(find.text('Count 0'));

      await tester.pump();

      final first = tester.state(
        find.byKey(const ValueKey('counter-0')),
      );

      selected.value = 1;

      await tester.pumpAndSettle();

      expect(layouts[1], greaterThan(0));

      final hiddenLayouts = layouts[0];

      tester.view.viewInsets =
          const FakeViewPadding(bottom: 280);

      await tester.pumpAndSettle();

      expect(layouts[0], hiddenLayouts);

      tester.view.resetViewInsets();

      selected.value = 0;

      await tester.pumpAndSettle();

      expect(
        tester.state(
          find.byKey(const ValueKey('counter-0')),
        ),
        same(first),
      );

      expect(find.text('Count 1'), findsOneWidget);

      expect(tester.takeException(), isNull);

      await tester.pumpWidget(
        const SizedBox.shrink(),
      );
    },
  );

  for (final family in ThemeFamily.values) {
    for (final brightness in Brightness.values) {
      testWidgets(
        'modal IME retains '
        '${family.name} ${brightness.name}',
        (tester) async {
          _viewport(tester);

          const backgroundKey = ValueKey(
            'workspace-background',
          );

          const fieldKey = ValueKey(
            'draft-field',
          );

          final background = find.byKey(
            backgroundKey,
            skipOffstage: false,
          );

          await tester.pumpWidget(
            MaterialApp(
              theme: AppTheme.build(
                family,
                brightness,
              ),
              builder: (context, child) {
                return KeyboardMotionHost(
                  child: child!,
                );
              },
              home: RouteKeyboardViewport(
                child: Scaffold(
                  body: SizedBox.expand(
                    key: backgroundKey,
                    child: Center(
                      child: Builder(
                        builder: (context) {
                          return TextButton(
                            onPressed: () {
                              AppOverlays.sheet<void>(
                                context: context,
                                child: const TextField(
                                  key: fieldKey,
                                ),
                              );
                            },
                            child: const Text(
                              'Open editor',
                            ),
                          );
                        },
                      ),
                    ),
                  ),
                ),
              ),
            ),
          );

          final initialSize = tester.getSize(
            background,
          );

          final initialElement = tester.element(
            background,
          );

          await tester.tap(
            find.text('Open editor'),
          );

          await tester.pumpAndSettle();

          await tester.enterText(
            find.byKey(fieldKey),
            'Unsaved draft',
          );

          await tester.pump();

          final editable = find.descendant(
            of: find.byKey(fieldKey),
            matching: find.byType(EditableText),
          );

          final editingState =
              tester.state<EditableTextState>(
            editable,
          );

          final focus = tester
              .widget<EditableText>(editable)
              .focusNode;

          bool blurEnabled() {
            return tester
                .widget<BackdropFilter>(
                  find.byType(BackdropFilter),
                )
                .enabled;
          }

          expect(blurEnabled(), isTrue);

          tester.view.viewInsets =
              const FakeViewPadding(bottom: 140);

          await tester.pump();

          expect(blurEnabled(), isFalse);

          expect(
            tester.getSize(background),
            initialSize,
          );

          expect(
            tester.element(background),
            same(initialElement),
          );

          expect(
            tester.state<EditableTextState>(
              editable,
            ),
            same(editingState),
          );

          expect(focus.hasFocus, isTrue);

          await tester.pump(AppMotion.feedback);

          tester.view.viewInsets =
              const FakeViewPadding(bottom: 280);

          await tester.pump();

          expect(blurEnabled(), isFalse);

          await tester.pump(
            AppMotion.keyboardSettle,
          );

          expect(blurEnabled(), isTrue);

          expect(
            find.text('Unsaved draft'),
            findsOneWidget,
          );

          expect(focus.hasFocus, isTrue);

          tester.view.resetViewInsets();

          await tester.pump();

          expect(blurEnabled(), isFalse);

          await tester.pump(
            AppMotion.keyboardSettle,
          );

          await tester.pump();

          expect(blurEnabled(), isTrue);

          expect(
            tester.state<EditableTextState>(
              editable,
            ),
            same(editingState),
          );

          expect(
            find.text('Unsaved draft'),
            findsOneWidget,
          );

          expect(focus.hasFocus, isTrue);

          expect(tester.takeException(), isNull);

          Navigator.of(
            tester.element(find.byKey(fieldKey)),
          ).pop();

          await tester.pumpAndSettle();

          expect(
            tester.element(background),
            same(initialElement),
          );

          await tester.pumpWidget(
            const SizedBox.shrink(),
          );
        },
      );
    }
  }

  testWidgets(
    'ambient motion pauses for IME and resumes '
    'without a phase jump',
    (tester) async {
      _viewport(tester);

      final appearance = AppearanceController(
        initial: const AppearanceSettings(
          ambientMotion: true,
        ),
      );

      addTearDown(appearance.dispose);

      await tester.pumpWidget(
        AppearanceScope(
          controller: appearance,
          child: MaterialApp(
            theme: AppTheme.dark(
              ThemeFamily.champagneGold,
            ),
            builder: (context, child) {
              return KeyboardMotionHost(
                child: child!,
              );
            },
            home: const Scaffold(
              body: AmbientBackdrop(
                child: SizedBox.expand(),
              ),
            ),
          ),
        ),
      );

      await tester.pump(AppMotion.content);

      final backdrop = find.byType(
        AmbientBackdrop,
      );

      expect(backdrop, findsOneWidget);

      final paintFinder = find.descendant(
        of: backdrop,
        matching: find.byWidgetPredicate(
          (widget) =>
              widget is CustomPaint &&
              widget.painter != null,
        ),
      );

      expect(
        paintFinder,
        findsOneWidget,
        reason: 'AmbientBackdrop must provide its painter.',
      );

      CustomPaint currentPaint() {
        return tester.widget<CustomPaint>(
          paintFinder,
        );
      }

      List<double> reflectionPositions() {
        final painter = currentPaint().painter!;

        final canvas = TestRecordingCanvas();

        // Use a constant canvas size so that keyboard
        // resizing cannot distort the phase comparison.
        painter.paint(
          canvas,
          const Size(390, 844),
        );

        return canvas.invocations
            .map((record) => record.invocation)
            .where(
              (invocation) =>
                  invocation.memberName == #translate,
            )
            .map(
              (invocation) =>
                  (invocation.positionalArguments.first
                          as num)
                      .toDouble(),
            )
            .toList(growable: false);
      }

      double firstReflection() {
        final positions = reflectionPositions();

        expect(
          positions,
          isNotEmpty,
          reason: 'Dark ambient reflections must be painted.',
        );

        return positions.first;
      }

      expect(
        currentPaint().willChange,
        isTrue,
        reason: 'Ambient animation should initially be active.',
      );

      final initialPosition = firstReflection();

      final initialPainter = currentPaint().painter!;

      var repaintNotifications = 0;

      void recordRepaint() {
        repaintNotifications++;
      }

      initialPainter.addListener(recordRepaint);

      try {
        await tester.pump(
          const Duration(milliseconds: 250),
        );

        await tester.pump(
          const Duration(milliseconds: 250),
        );

        expect(
          repaintNotifications,
          greaterThan(0),
          reason: 'The animation must request repaints.',
        );

        expect(
          firstReflection(),
          isNot(closeTo(initialPosition, .000001)),
          reason: 'The reflection must visibly move.',
        );
      } finally {
        initialPainter.removeListener(recordRepaint);
      }

      // Begin keyboard movement.
      tester.view.viewInsets =
          const FakeViewPadding(bottom: 120);

      await tester.pump();

      expect(
        currentPaint().willChange,
        isFalse,
        reason: 'Ambient animation must pause during IME movement.',
      );

      final pausedPosition = firstReflection();

      await tester.pump(AppMotion.feedback);

      expect(
        firstReflection(),
        closeTo(pausedPosition, .000001),
        reason: 'The reflection must remain stationary.',
      );

      // Simulate another keyboard animation frame.
      tester.view.viewInsets =
          const FakeViewPadding(bottom: 240);

      await tester.pump();

      expect(currentPaint().willChange, isFalse);

      expect(
        firstReflection(),
        closeTo(pausedPosition, .000001),
        reason: 'Repeated IME updates must preserve the phase.',
      );

      await tester.pump(AppMotion.keyboardSettle);

      await tester.pump();

      expect(
        currentPaint().willChange,
        isTrue,
        reason: 'Ambient animation must resume after IME settles.',
      );

      expect(
        firstReflection(),
        closeTo(pausedPosition, .001),
        reason: 'Resuming must preserve the previous phase.',
      );

      await tester.pump(
        const Duration(milliseconds: 250),
      );

      expect(
        firstReflection(),
        isNot(closeTo(pausedPosition, .000001)),
        reason: 'The reflection must move again after resuming.',
      );

      // Verify the keyboard closing transition.
      tester.view.resetViewInsets();

      await tester.pump();

      expect(
        currentPaint().willChange,
        isFalse,
        reason: 'Closing the keyboard must pause ambient motion.',
      );

      final closingPosition = firstReflection();

      await tester.pump(AppMotion.feedback);

      expect(
        firstReflection(),
        closeTo(closingPosition, .000001),
      );

      await tester.pump(AppMotion.keyboardSettle);

      await tester.pump();

      expect(
        currentPaint().willChange,
        isTrue,
        reason: 'Animation must resume after the keyboard closes.',
      );

      // Reduced transparency must disable decorative rendering.
      appearance.setReducedTransparency(true);

      await tester.pump();

      expect(
        currentPaint().willChange,
        isFalse,
        reason: 'Reduced transparency must stop ambient movement.',
      );

      expect(
        reflectionPositions(),
        isEmpty,
        reason: 'Reduced transparency must remove reflections.',
      );

      await tester.pump(
        const Duration(milliseconds: 250),
      );

      expect(currentPaint().willChange, isFalse);

      expect(tester.takeException(), isNull);

      await tester.pumpWidget(
        const SizedBox.shrink(),
      );
    },
  );

  testWidgets(
    'focus controller is retained outside '
    'the Focus destination',
    (tester) async {
      _viewport(
        tester,
        size: const Size(1440, 900),
      );

      final runtime = FakeRuntimeGateway();

      await tester.pumpWidget(
        ProviderScope(
          overrides: [
            runtimeGatewayProvider.overrideWithValue(
              runtime,
            ),
            todayRepositoryProvider.overrideWithValue(
              fakeTodayRepository(empty: true),
            ),
          ],
          child: FinishlineApp(
            appearanceStore: MemoryAppearanceStore(),
            initialAppearance: const AppearanceLoad(
              settings: AppearanceSettings(
                motion: MotionPreference.off,
              ),
            ),
          ),
        ),
      );

      await tester.pumpAndSettle();

      final container = ProviderScope.containerOf(
        tester.element(
          find.byType(FinishlineApp),
        ),
      );

      final focus = container.read(
        focusControllerProvider,
      );

      expect(
        find.byType(
          FocusScreen,
          skipOffstage: false,
        ),
        findsNothing,
      );

      expect(
        find.byType(
          ProjectMapScreen,
          skipOffstage: false,
        ),
        findsNothing,
      );

      await tester.tap(find.text('Map'));

      await tester.pumpAndSettle();

      expect(
        find.byType(ProjectMapScreen),
        findsOneWidget,
      );

      expect(
        container.read(focusControllerProvider),
        same(focus),
      );

      expect(runtime.openCalls, 1);

      await tester.tap(
        find.byKey(
          const ValueKey(
            WorkspaceDestination.today,
          ),
        ),
      );

      await tester.pumpAndSettle();

      expect(
        container.read(focusControllerProvider),
        same(focus),
      );

      expect(tester.takeException(), isNull);

      await tester.pumpWidget(
        const SizedBox.shrink(),
      );
    },
  );
}

void _viewport(
  WidgetTester tester, {
  Size size = const Size(390, 844),
}) {
  tester.view.devicePixelRatio = 1;

  tester.view.physicalSize = size;

  addTearDown(tester.view.resetViewInsets);

  addTearDown(tester.view.resetPhysicalSize);

  addTearDown(tester.view.resetDevicePixelRatio);
}

class _Counter extends StatefulWidget {
  const _Counter({super.key});

  @override
  State<_Counter> createState() => _CounterState();
}

class _CounterState extends State<_Counter> {
  int _count = 0;

  @override
  Widget build(BuildContext context) {
    return Center(
      child: TextButton(
        onPressed: () => setState(() => _count++),
        child: Text('Count $_count'),
      ),
    );
  }
}
