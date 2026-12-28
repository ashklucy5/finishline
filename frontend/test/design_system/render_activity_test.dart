import 'package:finishline/design_system/motion/motion_policy.dart';
import 'package:finishline/design_system/motion/render_activity_host.dart';
import 'package:finishline/design_system/theme/appearance.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  testWidgets('visual tickers suspend and resume with application lifecycle', (
    tester,
  ) async {
    tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.resumed);

    addTearDown(() {
      tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.resumed);
    });

    await tester.pumpWidget(
      RenderActivityHost(
        child: Directionality(
          textDirection: TextDirection.ltr,
          child: Builder(
            builder: (context) {
              return Text(TickerMode.of(context) ? 'Active' : 'Suspended');
            },
          ),
        ),
      ),
    );

    expect(find.text('Active'), findsOneWidget);

    tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.inactive);

    await tester.pump();

    expect(find.text('Suspended'), findsOneWidget);

    tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.resumed);

    await tester.pump();

    expect(find.text('Active'), findsOneWidget);
  });

  test('foreground motion retains the approved settings', () {
    final policy = MotionPolicy.resolve(
      settings: const AppearanceSettings(ambientMotion: true),
      systemReduced: false,
    );

    expect(policy.transitions, isTrue);
    expect(policy.ambient, isTrue);
  });

  test('background rendering does not initiate decorative motion', () {
    final policy = MotionPolicy.resolve(
      settings: const AppearanceSettings(ambientMotion: true),
      systemReduced: false,
      foreground: false,
    );

    expect(policy.transitions, isFalse);
    expect(policy.ambient, isFalse);
  });

  testWidgets('content transition preserves state when motion changes', (
    tester,
  ) async {
    final controller = AppearanceController();

    var initializations = 0;

    await tester.pumpWidget(
      AppearanceScope(
        controller: controller,
        child: MaterialApp(
          home: Scaffold(
            body: AppContentTransition(
              child: _StateProbe(
                onInitialize: () {
                  initializations++;
                },
              ),
            ),
          ),
        ),
      ),
    );

    expect(initializations, 1);

    controller.setMotion(MotionPreference.off);

    await tester.pumpAndSettle();

    controller.setMotion(MotionPreference.system);

    await tester.pumpAndSettle();

    expect(initializations, 1);

    await tester.pumpWidget(const SizedBox.shrink());

    controller.dispose();
  });
}

class _StateProbe extends StatefulWidget {
  const _StateProbe({required this.onInitialize});

  final VoidCallback onInitialize;

  @override
  State<_StateProbe> createState() => _StateProbeState();
}

class _StateProbeState extends State<_StateProbe> {
  @override
  void initState() {
    super.initState();

    widget.onInitialize();
  }

  @override
  Widget build(BuildContext context) {
    return const Text('Preserved content');
  }
}
