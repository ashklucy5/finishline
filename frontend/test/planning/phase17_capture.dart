import 'dart:io';
import 'dart:ui' as ui;

import 'package:finishline/app/finishline_app.dart';
import 'package:finishline/app/navigation/workspace_navigation.dart';
import 'package:finishline/core/configuration/appearance_store.dart';

import 'package:finishline/design_system/theme/appearance.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/design_system/tokens/typography.dart';

import 'package:finishline/features/planning/application/plan_calendar_data.dart';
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

import 'plan_calendar_test.dart' show samplePlan;

const _captureKey = ValueKey(
  'phase-17b-plan-capture',
);

late final String _output;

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

    final run = DateTime.now().microsecondsSinceEpoch;

    _output = 'build/visual_review/phase_17/run_$run';

    await Directory(_output).create(
      recursive: true,
    );

    debugPrint('PLAN_CAPTURE_DIRECTORY=$_output');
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
      testWidgets(
        'Phase 17B capture '
        '${device.name} ${appearance.name}',
        (tester) async {
          final previousPlatform =
              debugDefaultTargetPlatformOverride;

          debugDefaultTargetPlatformOverride =
              device.platform;

          tester.view.devicePixelRatio = 1;
          tester.view.physicalSize = device.size;

          addTearDown(tester.view.resetDevicePixelRatio);
          addTearDown(tester.view.resetPhysicalSize);

          final monday = DateTime.utc(2026, 12, 28);

          final prefix =
              'plan_${device.name}_${appearance.name}';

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
                    planTodayProvider.overrideWith(
                      (ref, zone) => monday,
                    ),
                    planCalendarProvider.overrideWith(
                      (ref, request) async {
                        return samplePlan(
                          DateTime.parse(
                            '${request.monday}T00:00:00Z',
                          ),
                          zone: request.zone,
                        );
                      },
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
                  WorkspaceDestination.plan,
                ),
              ),
            );

            await tester.pumpAndSettle();

            expect(
              find.byKey(
                const ValueKey('plan-calendar-workspace'),
              ),
              findsOneWidget,
            );

            expect(
              find.byKey(
                const ValueKey('plan-half-0'),
              ),
              findsOneWidget,
            );

            expect(tester.takeException(), isNull);

            if (device.platform == TargetPlatform.windows) {
              await _capture(
                tester,
                '${prefix}_week_morning.png',
              );

              await _changeHalf(
                tester,
                afternoon: true,
              );

              await _capture(
                tester,
                '${prefix}_week_afternoon.png',
              );

              await _changeHalf(
                tester,
                afternoon: false,
              );

              await tester.tap(
                find.byKey(
                  const ValueKey('plan-day-view'),
                ),
              );

              await tester.pumpAndSettle();

              await _capture(
                tester,
                '${prefix}_day_morning.png',
              );

              await _changeHalf(
                tester,
                afternoon: true,
              );

              await _capture(
                tester,
                '${prefix}_day_afternoon.png',
              );
            } else {
              await _capture(
                tester,
                '${prefix}_morning.png',
              );

              await _changeHalf(
                tester,
                afternoon: true,
              );

              await _capture(
                tester,
                '${prefix}_afternoon.png',
              );

              await tester.tap(
                find.byKey(
                  const ValueKey('plan-unscheduled-bar'),
                ),
              );

              await tester.pumpAndSettle();

              await _capture(
                tester,
                '${prefix}_unscheduled.png',
              );
            }

            expect(tester.takeException(), isNull);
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

Future<void> _changeHalf(
  WidgetTester tester, {
  required bool afternoon,
}) async {
  final calendar = find.byKey(
    const ValueKey('plan-half-pages'),
  );

  expect(calendar, findsOneWidget);

  final height = tester.getSize(calendar).height;

  await tester.drag(
    calendar,
    Offset(
      0,
      afternoon ? -height * .8 : height * .8,
    ),
  );

  await tester.pumpAndSettle();

  expect(
    find.byKey(
      ValueKey(
        afternoon ? 'plan-half-1' : 'plan-half-0',
      ),
    ),
    findsOneWidget,
  );

  expect(tester.takeException(), isNull);
}

Future<void> _capture(
  WidgetTester tester,
  String filename,
) async {
  await tester.pumpAndSettle();

  await tester.pump(
    const Duration(milliseconds: 250),
  );

  expect(tester.takeException(), isNull);

  final boundary = tester.renderObject<RenderRepaintBoundary>(
    find.byKey(_captureKey),
  );

  final saved = await tester.runAsync<String>(() async {
    final image = await boundary.toImage(
      pixelRatio: 1,
    );

    try {
      final bytes = await image.toByteData(
        format: ui.ImageByteFormat.png,
      );

      if (bytes == null) {
        throw StateError(
          'Unable to encode $filename',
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
          'Empty screenshot $filename',
        );
      }

      return file.absolute.path;
    } finally {
      image.dispose();
    }
  });

  expect(saved, isNotNull);

  debugPrint('PHASE_17B_CAPTURE=PASS $saved');

  expect(tester.takeException(), isNull);
}
