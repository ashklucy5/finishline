import 'package:finishline/app/finishline_app.dart';
import 'package:finishline/app/navigation/workspace_navigation.dart';
import 'package:finishline/core/configuration/appearance_store.dart';
import 'package:finishline/design_system/theme/appearance.dart';
import 'package:finishline/features/project_map/application/project_map_repository.dart';
import 'package:finishline/features/project_map/presentation/graph_paint_surface.dart';
import 'package:finishline/features/runtime/runtime_controller.dart';
import 'package:finishline/features/today/application/today_repository.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/today_fixtures.dart';
import '../support/workspace_fakes.dart';
import '../support/workspace_graph_fixture.dart';

const _visualTesting = bool.fromEnvironment('FINISHLINE_VISUAL_TESTS');

const _captureKey = ValueKey('workspace-visual-capture');

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  if (!_visualTesting) {
    test('visual regression is explicitly enabled', () {
      expect(_visualTesting, isFalse);
    });

    return;
  }

  setUpAll(() async {
    final inter = FontLoader('Inter')
      ..addFont(rootBundle.load('assets/fonts/inter/Inter-Regular.ttf'))
      ..addFont(rootBundle.load('assets/fonts/inter/Inter-Bold.ttf'));

    await inter.load();
  });

  const configurations = [
    (
      name: 'android',
      viewport: Size(390, 844),
      platform: TargetPlatform.android,
    ),
    (
      name: 'windows',
      viewport: Size(1440, 900),
      platform: TargetPlatform.windows,
    ),
  ];

  for (final configuration in configurations) {
    for (final mode in [ThemeMode.light, ThemeMode.dark]) {
      final suffix = '${configuration.name}_${mode.name}';

      testWidgets(
        'dashboard visual baseline $suffix',
        (tester) async {
          await _pumpApplication(
            tester,
            viewport: configuration.viewport,
            mode: mode,
          );

          expect(find.text('Next suggested action'), findsOneWidget);

          expect(tester.takeException(), isNull);

          await expectLater(
            find.byKey(_captureKey),
            matchesGoldenFile('goldens/dashboard_$suffix.png'),
          );

          await tester.pumpWidget(const SizedBox.shrink());
        },
        variant: TargetPlatformVariant({configuration.platform}),
      );

      testWidgets(
        'project map visual baseline $suffix',
        (tester) async {
          await _pumpApplication(
            tester,
            viewport: configuration.viewport,
            mode: mode,
          );

          await tester.tap(
            find.byKey(const ValueKey(WorkspaceDestination.map)),
          );

          await tester.pumpAndSettle();

          await tester.tap(find.text(WorkspaceGraphFixture.projectTitle));

          await tester.pumpAndSettle();

          expect(find.byType(GraphPaintSurface), findsOneWidget);

          expect(tester.takeException(), isNull);

          await expectLater(
            find.byKey(_captureKey),
            matchesGoldenFile('goldens/project_map_$suffix.png'),
          );

          await tester.pumpWidget(const SizedBox.shrink());
        },
        variant: TargetPlatformVariant({configuration.platform}),
      );
    }
  }
}

Future<void> _pumpApplication(
  WidgetTester tester, {
  required Size viewport,
  required ThemeMode mode,
}) async {
  tester.view.devicePixelRatio = 1;

  tester.view.physicalSize = viewport;

  addTearDown(tester.view.resetDevicePixelRatio);
  addTearDown(tester.view.resetPhysicalSize);

  await tester.pumpWidget(
    RepaintBoundary(
      key: _captureKey,
      child: ProviderScope(
        overrides: [
          runtimeGatewayProvider.overrideWithValue(FakeRuntimeGateway()),
          todayRepositoryProvider.overrideWithValue(fakeTodayRepository()),
          projectMapGatewayProvider.overrideWithValue(WorkspaceGraphGateway()),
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
    ),
  );

  await tester.pumpAndSettle();
}
