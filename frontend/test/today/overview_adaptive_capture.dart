import 'dart:io';
import 'dart:ui' as ui;

import 'package:finishline/app/finishline_app.dart';
import 'package:finishline/core/configuration/appearance_store.dart';
import 'package:finishline/core/configuration/language_preferences.dart';
import 'package:finishline/core/configuration/time_zone_preferences.dart';
import 'package:finishline/core/native/workspace_api.dart';
import 'package:finishline/design_system/adaptive/adaptive_design.dart';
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

const _captureKey = ValueKey('phase-14b-capture');

const _output = 'build/visual_review/phase_14b';

typedef _Device = ({
  String name,
  Size physical,
  double ratio,
  TargetPlatform platform,
});

const List<_Device> _devices = [
  (
    name: 'windows_reference',
    physical: Size(1440, 900),
    ratio: 1.0,
    platform: TargetPlatform.windows,
  ),
  (
    name: 'windows_fhd_100',
    physical: Size(1920, 1080),
    ratio: 1.0,
    platform: TargetPlatform.windows,
  ),
  (
    name: 'windows_fhd_125',
    physical: Size(1920, 1080),
    ratio: 1.25,
    platform: TargetPlatform.windows,
  ),
  (
    name: 'windows_fhd_150',
    physical: Size(1920, 1080),
    ratio: 1.5,
    platform: TargetPlatform.windows,
  ),
  (
    name: 'windows_qhd_150',
    physical: Size(2560, 1440),
    ratio: 1.5,
    platform: TargetPlatform.windows,
  ),
  (
    name: 'windows_4k_200',
    physical: Size(3840, 2160),
    ratio: 2.0,
    platform: TargetPlatform.windows,
  ),
  (
    name: 'android_compact',
    physical: Size(720, 1280),
    ratio: 2.0,
    platform: TargetPlatform.android,
  ),
  (
    name: 'android_reference',
    physical: Size(390, 844),
    ratio: 1.0,
    platform: TargetPlatform.android,
  ),
  (
    name: 'android_emulator_420',
    physical: Size(1080, 2400),
    ratio: 2.625,
    platform: TargetPlatform.android,
  ),
  (
    name: 'android_large',
    physical: Size(1440, 3200),
    ratio: 3.5,
    platform: TargetPlatform.android,
  ),
  (
    name: 'android_tablet',
    physical: Size(1600, 2560),
    ratio: 2.0,
    platform: TargetPlatform.android,
  ),
];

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

    await Directory(_output).create(
      recursive: true,
    );
  });

  const appearances = [
    (name: 'day', mode: ThemeMode.light),
    (name: 'dark', mode: ThemeMode.dark),
  ];

  for (final device in _devices) {
    for (final appearance in appearances) {
      final filename =
          '${device.name}_${appearance.name}.png';

      testWidgets(
        'Phase 14B adaptive capture '
        '${device.name} ${appearance.name}',
        (tester) async {
          final previousPlatform =
              debugDefaultTargetPlatformOverride;

          debugDefaultTargetPlatformOverride = device.platform;

          tester.view.devicePixelRatio = device.ratio;

          tester.view.physicalSize = device.physical;

          addTearDown(tester.view.resetPhysicalSize);

          addTearDown(tester.view.resetDevicePixelRatio);

          try {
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
                  'Unexpected native call: $action',
                );
              },
            );

            final load = TodayLoad(
              repository: repository,
              snapshot: snapshot,
            );

            final api = WorkspaceApi(
              queue: NativeWorkspaceQueue(
                (action, params) async {
                  throw StateError(
                    'Native operation disabled: $action',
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
                      FakeRuntimeGateway(),
                    ),
                    workspaceApiProvider.overrideWithValue(api),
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
              const Duration(milliseconds: 250),
            );

            expect(
              tester.takeException(),
              isNull,
              reason: filename,
            );

            expect(
              find.byType(OverviewScreen),
              findsOneWidget,
            );

            expect(
              find.text('Finalize product design'),
              findsWidgets,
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
              find.text('Marketing site'),
              findsOneWidget,
            );

            expect(
              find.text('User research'),
              findsOneWidget,
            );

            final overviewContext = tester.element(
              find.byType(OverviewScreen),
            );

            final design = AdaptiveDesign.of(
              overviewContext,
            );

            final expectedWidth =
                device.physical.width / device.ratio;

            final expectedHeight =
                device.physical.height / device.ratio;

            expect(
              design.viewport.width,
              closeTo(expectedWidth, .1),
            );

            expect(
              design.viewport.height,
              closeTo(expectedHeight, .1),
            );

            final button = tester.getRect(
              find.byKey(
                const ValueKey('overview-new-task'),
              ),
            );

            final hero = tester.getRect(
              find.byKey(
                const ValueKey('overview-hero'),
              ),
            );

            expect(
              button.right,
              lessThanOrEqualTo(
                expectedWidth + .5,
              ),
            );

            expect(
              hero.left,
              greaterThanOrEqualTo(0),
            );

            debugPrint(
              'DEVICE=${device.name} '
              'DPR=${device.ratio} '
              'LOGICAL_WIDTH=${design.viewport.width.toStringAsFixed(2)} '
              'LOGICAL_HEIGHT=${design.viewport.height.toStringAsFixed(2)} '
              'HEADING=${design.typography.pageHeading.toStringAsFixed(2)} '
              'HERO=${design.typography.heroTitle.toStringAsFixed(2)} '
              'METRIC=${design.typography.metric.toStringAsFixed(2)} '
              'PROJECT_ICON=${design.icons.project.toStringAsFixed(2)}',
            );

            final boundary = tester.renderObject<
                RenderRepaintBoundary>(
              find.byKey(_captureKey),
            );

            expect(boundary.debugNeedsPaint, isFalse);

            final saved = await tester.runAsync<String>(
              () async {
                final image = await boundary.toImage(
                  pixelRatio: device.ratio,
                );

                try {
                  expect(
                    image.width,
                    closeTo(
                      device.physical.width,
                      1,
                    ),
                  );

                  expect(
                    image.height,
                    closeTo(
                      device.physical.height,
                      1,
                    ),
                  );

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
              'ADAPTIVE_CAPTURE=PASS $saved',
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
