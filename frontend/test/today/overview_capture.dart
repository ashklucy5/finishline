import 'dart:io';
import 'dart:ui' as ui;

import 'package:finishline/app/finishline_app.dart';
import 'package:finishline/core/configuration/appearance_store.dart';
import 'package:finishline/core/configuration/language_preferences.dart';
import 'package:finishline/core/configuration/time_zone_preferences.dart';
import 'package:finishline/core/native/workspace_api.dart';
import 'package:finishline/design_system/theme/appearance.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/design_system/tokens/typography.dart';
import 'package:finishline/features/runtime/runtime_controller.dart';
import 'package:finishline/features/today/application/overview_repository.dart';
import 'package:finishline/features/today/application/today_repository.dart';
import 'package:finishline/features/today/presentation/overview_screen.dart';

import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/overview_fixtures.dart';
import '../support/workspace_fakes.dart';

const _captureKey = ValueKey('phase-14-overview-capture');

const _outputDirectory = 'build/visual_review/phase_14';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  setUpAll(() async {
    final fonts = FontLoader(AppTypography.family)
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

    await Directory(_outputDirectory).create(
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
          'overview_${device.name}_${appearance.name}.png';

      testWidgets(
        'Phase 14 populated capture '
        '${device.name} ${appearance.name}',
        (tester) async {
          final previousPlatform = debugDefaultTargetPlatformOverride;

          debugDefaultTargetPlatformOverride = device.platform;

          tester.view.devicePixelRatio = 1;

          tester.view.physicalSize = device.size;

          addTearDown(tester.view.resetDevicePixelRatio);

          addTearDown(tester.view.resetPhysicalSize);

          try {
            final runtime = FakeRuntimeGateway();

            final snapshot = overviewSnapshotFixture();

            final data = populatedOverviewFixture();

            final repository = TodayRepository(
              clock: () => overviewFixtureTime,
              supports: (action) {
                return const {
                  'dashboard.get',
                  'task.get',
                  'task.list',
                  'task.create',
                  'task.complete',
                  'task.completion_review',
                  'project.create',
                  'project.get',
                  'project.next_action',
                  'graph.get',
                  'focus.start',
                  'focus.list',
                  'commitment.list',
                  'goal.list',
                  'execution.insights',
                }.contains(action);
              },
              read: (action, params) async {
                throw StateError(
                  'Unexpected native operation during '
                  'visual capture: $action',
                );
              },
            );

            final load = TodayLoad(
              repository: repository,
              snapshot: snapshot,
            );

            final workspaceApi = WorkspaceApi(
              queue: NativeWorkspaceQueue(
                (action, params) async {
                  throw StateError(
                    'Native writes and reads are disabled '
                    'during visual capture: $action',
                  );
                },
              ),
              actions: const [
                'task.get',
                'task.list',
                'task.create',
                'task.complete',
                'task.completion_review',
                'project.create',
              ],
              isCurrent: () => true,
            );

            final settings = AppearanceSettings(
              family: ThemeFamily.champagneGold,
              mode: appearance.mode,
              motion: MotionPreference.off,
              ambientMotion: false,
              reduceTransparency: false,
            );

            final timeZones = TimeZoneController(
              initial: const TimeZonePreferences(
                mode: TimeZoneMode.manual,
                manualZone: 'Asia/Shanghai',
              ),
            );

            final languages = LanguageController(
              initial: AppLanguage.english,
            );

            await tester.pumpWidget(
              RepaintBoundary(
                key: _captureKey,
                child: ProviderScope(
                  overrides: [
                    runtimeGatewayProvider.overrideWithValue(
                      runtime,
                    ),
                    workspaceApiProvider.overrideWithValue(
                      workspaceApi,
                    ),
                    todayRepositoryProvider.overrideWithValue(
                      repository,
                    ),
                    todaySnapshotProvider.overrideWith(
                      (ref) async => load,
                    ),
                    overviewDataProvider(
                      (
                        load: load,
                        zone: 'Asia/Shanghai',
                      ),
                    ).overrideWith(
                      (ref) async => data,
                    ),
                  ],
                  child: FinishlineApp(
                    appearanceStore: MemoryAppearanceStore(),
                    initialAppearance: AppearanceLoad(
                      settings: settings,
                    ),
                    timeZoneController: timeZones,
                    languageController: languages,
                  ),
                ),
              ),
            );

            await tester.pumpAndSettle();

            await tester.pump(
              const Duration(milliseconds: 300),
            );

            expect(
              tester.takeException(),
              isNull,
              reason: 'Rendering error before capturing $filename',
            );

            expect(
              find.byType(OverviewScreen),
              findsOneWidget,
            );

            expect(
              find.byKey(
                const ValueKey('overview-hero'),
              ),
              findsOneWidget,
            );

            expect(
              find.byKey(
                const ValueKey('overview-priorities'),
              ),
              findsOneWidget,
            );

            expect(
              find.byKey(
                const ValueKey('overview-projects'),
              ),
              findsOneWidget,
            );

            expect(
              find.text('Finalize product design'),
              findsWidgets,
            );

            expect(
              find.text('Review launch checklist'),
              findsWidgets,
            );

            expect(
              find.text('Prepare demo assets'),
              findsWidgets,
            );

            expect(
              find.text('Product launch'),
              findsWidgets,
            );

            expect(
              find.text('Marketing site'),
              findsOneWidget,
            );

            expect(
              find.text('User research'),
              findsOneWidget,
            );

            expect(
              find.text('Start focus'),
              findsOneWidget,
            );

            expect(
              find.text('New task'),
              findsOneWidget,
            );

            expect(
              find.text('Your workspace is ready'),
              findsNothing,
            );

            if (appearance.mode == ThemeMode.dark) {
              expect(
                find.byKey(
                  const ValueKey('overview-dark-metrics'),
                ),
                findsOneWidget,
              );
            } else {
              expect(
                find.byKey(
                  const ValueKey('overview-day-summary'),
                ),
                findsOneWidget,
              );
            }

            final boundary = tester.renderObject<RenderRepaintBoundary>(
              find.byKey(_captureKey),
            );

            expect(boundary.debugNeedsPaint, isFalse);

            final savedPath = await tester.runAsync<String>(() async {
              final image = await boundary.toImage(
                pixelRatio: 1,
              );

              try {
                expect(
                  image.width,
                  device.size.width.toInt(),
                );

                expect(
                  image.height,
                  device.size.height.toInt(),
                );

                final bytes = await image.toByteData(
                  format: ui.ImageByteFormat.png,
                );

                if (bytes == null) {
                  throw StateError(
                    'PNG encoding failed for $filename',
                  );
                }

                final file = File(
                  '$_outputDirectory/$filename',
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
                    'Screenshot file is empty: $filename',
                  );
                }

                return file.absolute.path;
              } finally {
                image.dispose();
              }
            });

            expect(savedPath, isNotNull);

            debugPrint(
              'PHASE_14_CAPTURE=PASS $savedPath',
            );

            expect(tester.takeException(), isNull);
          } finally {
            await tester.pumpWidget(
              const SizedBox.shrink(),
            );

            await tester.pump();

            debugDefaultTargetPlatformOverride = previousPlatform;
          }
        },
      );
    }
  }
}
