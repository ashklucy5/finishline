import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/features/runtime/runtime_controller.dart';
import 'package:finishline/features/runtime/runtime_screen.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/workspace_fakes.dart';

void main() {
  testWidgets(
    'runtime expansion and scroll position retain independent state',
    (tester) async {
      final runtime = FakeRuntimeGateway();

      final container = ProviderContainer(
        overrides: [runtimeGatewayProvider.overrideWithValue(runtime)],
      );

      final bucket = PageStorageBucket();
      final visible = ValueNotifier<bool>(true);
      final scrollController = ScrollController();

      addTearDown(container.dispose);
      addTearDown(visible.dispose);
      addTearDown(scrollController.dispose);

      await container.read(runtimeControllerProvider.notifier).connect();

      await tester.pumpWidget(
        UncontrolledProviderScope(
          container: container,
          child: MaterialApp(
            theme: AppTheme.light(ThemeFamily.champagneGold),
            home: Scaffold(
              body: PageStorage(
                bucket: bucket,
                child: ValueListenableBuilder<bool>(
                  valueListenable: visible,
                  builder: (context, showRuntime, _) {
                    if (!showRuntime) {
                      return const SizedBox.shrink();
                    }

                    return SingleChildScrollView(
                      key: const PageStorageKey<String>('runtime-test-scroll'),
                      controller: scrollController,
                      child: const Column(
                        children: [
                          SizedBox(height: 400),
                          RuntimeScreen(),
                          SizedBox(height: 600),
                        ],
                      ),
                    );
                  },
                ),
              ),
            ),
          ),
        ),
      );

      await tester.pumpAndSettle();

      final operations = find.text('Available native operations');

      await tester.ensureVisible(operations);
      await tester.pumpAndSettle();

      expect(scrollController.offset, greaterThan(0));

      await tester.tap(operations);
      await tester.pumpAndSettle();

      final nativeAction = find.byKey(
        const PageStorageKey<String>('runtime-action-api.describe'),
      );

      expect(nativeAction, findsOneWidget);
      expect(tester.takeException(), isNull);

      final savedOffset = scrollController.offset;

      // Remove the workspace while retaining its PageStorage bucket.
      visible.value = false;

      await tester.pumpAndSettle();

      expect(scrollController.hasClients, isFalse);

      // Restore it using the same storage bucket.
      visible.value = true;

      await tester.pumpAndSettle();

      expect(scrollController.offset, closeTo(savedOffset, 1));

      expect(nativeAction, findsOneWidget);
      expect(tester.takeException(), isNull);

      await tester.ensureVisible(operations);
      await tester.pumpAndSettle();

      await tester.tap(operations);
      await tester.pumpAndSettle();

      expect(nativeAction, findsNothing);
      expect(tester.takeException(), isNull);

      expect(runtime.openCalls, 1);

      await tester.pumpWidget(const SizedBox.shrink());
    },
  );
}
