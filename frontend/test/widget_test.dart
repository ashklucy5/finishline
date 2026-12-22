import 'package:finishline/features/today/application/today_repository.dart';
import 'package:finishline/app/finishline_app.dart';
import 'package:finishline/core/configuration/appearance_store.dart';
import 'package:finishline/design_system/theme/appearance.dart';
import 'package:finishline/features/runtime/runtime_controller.dart';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

import 'support/workspace_fakes.dart';

import 'support/today_fixtures.dart';

void main() {
  testWidgets('application can open without initializing native runtime', (
    tester,
  ) async {
    final runtime = FakeRuntimeGateway();

    await tester.pumpWidget(
      ProviderScope(
        overrides: [
          todayRepositoryProvider.overrideWithValue(
            fakeTodayRepository(empty: true),
          ),
          runtimeGatewayProvider.overrideWithValue(runtime),
        ],
        child: FinishlineApp(
          appearanceStore: MemoryAppearanceStore(),
          autoConnect: false,
          initialAppearance: const AppearanceLoad(
            settings: AppearanceSettings(motion: MotionPreference.off),
          ),
        ),
      ),
    );

    await tester.pumpAndSettle();

    expect(find.text('FINISHLINE'), findsOneWidget);

    expect(find.text('Connect native runtime'), findsOneWidget);

    expect(runtime.openCalls, 0);

    await tester.pumpWidget(const SizedBox.shrink());
  });

  testWidgets('normal application startup connects exactly once', (
    tester,
  ) async {
    final runtime = FakeRuntimeGateway();

    await tester.pumpWidget(
      ProviderScope(
        overrides: [
          todayRepositoryProvider.overrideWithValue(
            fakeTodayRepository(empty: true),
          ),
          runtimeGatewayProvider.overrideWithValue(runtime),
        ],
        child: FinishlineApp(
          appearanceStore: MemoryAppearanceStore(),
          initialAppearance: const AppearanceLoad(
            settings: AppearanceSettings(motion: MotionPreference.off),
          ),
        ),
      ),
    );

    await tester.pumpAndSettle();

    expect(runtime.openCalls, 1);

    expect(find.text('Your workspace is ready'), findsOneWidget);

    expect(find.text('Connect native runtime'), findsNothing);

    await tester.pumpWidget(const SizedBox.shrink());
  });
}
