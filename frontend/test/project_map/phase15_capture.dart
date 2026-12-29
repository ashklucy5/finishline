import 'dart:io';
import 'dart:ui' as ui;

import 'package:finishline/app/finishline_app.dart';
import 'package:finishline/app/navigation/workspace_navigation.dart';
import 'package:finishline/core/configuration/appearance_store.dart';
import 'package:finishline/design_system/theme/appearance.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/design_system/tokens/typography.dart';
import 'package:finishline/features/project_map/application/project_map_repository.dart';
import 'package:finishline/features/project_map/presentation/graph_paint_surface.dart';
import 'package:finishline/features/runtime/runtime_controller.dart';
import 'package:finishline/features/today/application/today_repository.dart';

import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/today_fixtures.dart';
import '../support/workspace_fakes.dart';
import '../support/workspace_graph_fixture.dart';

const _captureKey = ValueKey(
  'phase-15-map-capture',
);

const _output =
    'build/visual_review/phase_15';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  setUpAll(() async {
    final fonts = FontLoader(
      AppTypography.family,
    )
      ..addFont(
        rootBundle.load(
          'assets/fonts/inter/Inter-Regular.ttf',
        ),
      )
      ..addFont(
        rootBundle.load(
          'assets/fonts/inter/Inter-Bold.ttf',
        ),
      );

    await fonts.load();

    final icons = FontLoader('MaterialIcons')
      ..addFont(
        rootBundle.load(
          'fonts/MaterialIcons-Regular.otf',
        ),
      );

    await icons.load();

    await Directory(_output).create(
      recursive: true,
    );
  });

  const devices = [
    (
      name: 'windows',
      size: Size(1440, 900),
      platform: TargetPlatform.windows,
    ),
    (
      name: 'android',
      size: Size(390, 844),
      platform: TargetPlatform.android,
    ),
  ];

  const appearances = [
    (
      name: 'day',
      mode: ThemeMode.light,
    ),
    (
      name: 'dark',
      mode: ThemeMode.dark,
    ),
  ];

  for (final device in devices) {
    for (final appearance in appearances) {
      final filename =
          'map_${device.name}_${appearance.name}.png';

      testWidgets(
        'Phase 15 capture $filename',
        (tester) async {
          final previousPlatform =
              debugDefaultTargetPlatformOverride;

          debugDefaultTargetPlatformOverride =
              device.platform;

          tester.view.devicePixelRatio = 1;

          tester.view.physicalSize = device.size;

          addTearDown(
            tester.view.resetPhysicalSize,
          );

          addTearDown(
            tester.view.resetDevicePixelRatio,
          );

          final gateway = WorkspaceGraphGateway();

          try {
            await tester.pumpWidget(
              RepaintBoundary(
                key: _captureKey,
                child: ProviderScope(
                  overrides: [
                    runtimeGatewayProvider.overrideWithValue(
                      FakeRuntimeGateway(),
                    ),

                    todayRepositoryProvider.overrideWithValue(
                      fakeTodayRepository(),
                    ),

                    projectMapGatewayProvider.overrideWithValue(
                      gateway,
                    ),
                  ],
                  child: FinishlineApp(
                    appearanceStore: MemoryAppearanceStore(),
                    initialAppearance: AppearanceLoad(
                      settings: AppearanceSettings(
                        family: ThemeFamily.champagneGold,
                        mode: appearance.mode,
                        motion: MotionPreference.off,
                        ambientMotion: false,
                        reduceTransparency: false,
                      ),
                    ),
                  ),
                ),
              ),
            );

            await tester.pumpAndSettle();

            await tester.tap(
              find.byKey(
                const ValueKey(
                  WorkspaceDestination.map,
                ),
              ),
            );

            await tester.pumpAndSettle();

            await tester.tap(
              find.text(
                WorkspaceGraphFixture.projectTitle,
              ),
            );

            await tester.pumpAndSettle();

            await tester.pump(
              const Duration(milliseconds: 250),
            );

            expect(
              find.byType(GraphPaintSurface),
              findsOneWidget,
            );

            expect(
              find.byKey(
                const ValueKey('map-task-dock'),
              ),
              findsOneWidget,
            );

            expect(
              gateway.positionWrites,
              0,
            );

            expect(
              tester.takeException(),
              isNull,
            );

            final boundary =
                tester.renderObject<RenderRepaintBoundary>(
              find.byKey(_captureKey),
            );

            final saved = await tester.runAsync(
              () async {
                final image = await boundary.toImage(
                  pixelRatio: 1,
                );

                try {
                  final bytes = await image.toByteData(
                    format: ui.ImageByteFormat.png,
                  );

                  if (bytes == null) {
                    throw StateError(
                      'PNG encoding failed: $filename',
                    );
                  }

                  final file = File(
                    '$_output/$filename',
                  );

                  await file.parent.create(
                    recursive: true,
                  );

                  await file.writeAsBytes(
                    bytes.buffer.asUint8List(
                      bytes.offsetInBytes,
                      bytes.lengthInBytes,
                    ),
                    flush: true,
                  );

                  if (!await file.exists() ||
                      await file.length() == 0) {
                    throw StateError(
                      'Empty screenshot: $filename',
                    );
                  }

                  return file.absolute.path;
                } finally {
                  image.dispose();
                }
              },
            );

            expect(saved, isNotNull);

            debugPrint(
              'PHASE_15_CAPTURE=PASS $saved',
            );

            expect(
              tester.takeException(),
              isNull,
            );
          } finally {
            await tester.pumpWidget(
              const SizedBox.shrink(),
            );

            await tester.pump();

            debugDefaultTargetPlatformOverride =
                previousPlatform;
          }
        },
      );
    }
  }
}
