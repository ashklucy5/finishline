import 'dart:async';

import 'package:finishline/app/finishline_app.dart';
import 'package:finishline/app/navigation/workspace_navigation.dart';
import 'package:finishline/app/shell/workspace_navigation_bar.dart';
import 'package:finishline/core/configuration/appearance_store.dart';
import 'package:finishline/core/native/desktop_data_directory.dart';
import 'package:finishline/core/native/native_protocol.dart';
import 'package:finishline/design_system/theme/appearance.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/design_system/tokens/typography.dart';
import 'package:finishline/features/runtime/runtime_controller.dart';
import 'package:finishline/features/workspace/presentation/workspace_screen.dart';
import 'package:finishline/features/today/application/today_repository.dart';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import '../support/today_fixtures.dart';
import '../support/workspace_fakes.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  setUpAll(() async {
    final fonts = FontLoader(AppTypography.family)
      ..addFont(rootBundle.load('assets/fonts/inter/Inter-Regular.ttf'))
      ..addFont(rootBundle.load('assets/fonts/inter/Inter-Bold.ttf'));

    await fonts.load();

    final icons = FontLoader('MaterialIcons')
      ..addFont(rootBundle.load('fonts/MaterialIcons-Regular.otf'));

    await icons.load();
  });

  group('Desktop data directory', () {
    test('normal launch uses isolated persistent directory', () {
      expect(
        DesktopDataDirectory.resolve(
          override: '',
          localAppData: r'C:\Users\Developer\AppData\Local',
        ),
        r'C:\Users\Developer\AppData\Local\FINISHLINE-Desktop',
      );
    });

    test('retains explicit absolute override', () {
      expect(
        DesktopDataDirectory.resolve(
          override: r'D:\FinishlineTest',
          localAppData: r'C:\Users\Developer\AppData\Local',
        ),
        r'D:\FinishlineTest',
      );
    });

    test('rejects relative directory override', () {
      expect(
        () => DesktopDataDirectory.resolve(
          override: r'test\workspace',
          localAppData: r'C:\Users\Developer\AppData\Local',
        ),
        throwsA(isA<NativeFailure>()),
      );
    });

    test('rejects missing Windows application root', () {
      expect(
        () => DesktopDataDirectory.resolve(override: '', localAppData: null),
        throwsA(isA<NativeFailure>()),
      );
    });
  });

  group('Appearance persistence', () {
    const custom = AppearanceSettings(
      family: ThemeFamily.sunriseCoral,
      mode: ThemeMode.light,
      motion: MotionPreference.reduced,
      ambientMotion: true,
      reduceTransparency: true,
    );

    test('appearance round trip retains every preference', () {
      expect(AppearanceCodec.decode(AppearanceCodec.encode(custom)), custom);
    });

    test('rejects invalid appearance format', () {
      expect(
        () => AppearanceCodec.decode('{"version":99}'),
        throwsFormatException,
      );
    });

    test('restores preferences before startup', () async {
      final store = MemoryAppearanceStore(custom);

      final restored = await loadAppearance(store);

      expect(restored.settings, custom);
      expect(restored.failed, isFalse);
      expect(store.writes, isEmpty);
    });

    test('first launch uses approved default', () async {
      final store = MemoryAppearanceStore();

      final restored = await loadAppearance(store);

      expect(restored.settings, const AppearanceSettings());

      expect(restored.failed, isFalse);
    });

    test('restoration failure does not overwrite storage', () async {
      final store = MemoryAppearanceStore()..failReads = true;

      final restored = await loadAppearance(store);

      expect(restored.failed, isTrue);

      expect(restored.settings, const AppearanceSettings());

      expect(store.writes, isEmpty);
    });

    test('rapid changes are saved in order', () async {
      final store = MemoryAppearanceStore();

      final persistence = AppearancePersistence(store: store);

      addTearDown(persistence.dispose);

      final first = persistence.save(custom);

      final second = persistence.save(const AppearanceSettings());

      await Future.wait([first, second]);

      await persistence.flush();

      expect(store.writes, [custom, const AppearanceSettings()]);

      expect(store.current, const AppearanceSettings());

      expect(persistence.value, AppearanceSaveStatus.saved);
    });

    test('failed save can be retried', () async {
      final store = MemoryAppearanceStore()..failWrites = true;

      final persistence = AppearancePersistence(store: store);

      addTearDown(persistence.dispose);

      await persistence.save(custom);

      expect(persistence.value, AppearanceSaveStatus.writeFailed);

      store.failWrites = false;

      await persistence.save(custom);

      expect(persistence.value, AppearanceSaveStatus.saved);

      expect(store.current, custom);
    });
  });

  group('Navigation history', () {
    test('does not duplicate the current destination', () {
      final navigation = WorkspaceNavigation();

      addTearDown(navigation.dispose);

      navigation.open(WorkspaceDestination.today);

      expect(navigation.canGoBack, isFalse);

      navigation.open(WorkspaceDestination.map);
      navigation.open(WorkspaceDestination.map);

      expect(navigation.goBack(), isTrue);

      expect(navigation.current, WorkspaceDestination.today);

      expect(navigation.canGoBack, isFalse);
    });

    test('returns through visited destinations', () {
      final navigation = WorkspaceNavigation();

      addTearDown(navigation.dispose);

      navigation.open(WorkspaceDestination.map);
      navigation.open(WorkspaceDestination.tasks);
      navigation.open(WorkspaceDestination.settings);

      expect(navigation.goBack(), isTrue);

      expect(navigation.current, WorkspaceDestination.tasks);

      expect(navigation.goBack(), isTrue);

      expect(navigation.current, WorkspaceDestination.map);
    });
  });

  group('Runtime lifecycle', () {
    test('connection and shutdown are serialized', () async {
      final runtime = FakeRuntimeGateway()..openingGate = Completer<void>();

      final container = ProviderContainer(
        overrides: [runtimeGatewayProvider.overrideWithValue(runtime)],
      );

      addTearDown(container.dispose);

      final controller = container.read(runtimeControllerProvider.notifier);

      final opening = controller.connect();

      await controller.connect();

      expect(runtime.openCalls, 1);

      expect(
        container.read(runtimeControllerProvider).status,
        RuntimeStatus.connecting,
      );

      final closing = controller.disconnect();
      final secondClosing = controller.disconnect();

      expect(
        container.read(runtimeControllerProvider).status,
        RuntimeStatus.disconnecting,
      );

      runtime.openingGate!.complete();

      await opening;

      expect(await closing, isTrue);
      expect(await secondClosing, isTrue);

      expect(runtime.closeCalls, 1);

      expect(
        container.read(runtimeControllerProvider).status,
        RuntimeStatus.disconnected,
      );
    });

    test('failed cleanup requires reset before reconnect', () async {
      final runtime = FakeRuntimeGateway()
        ..openError = const NativeFailure(
          'runtime_faulted',
          'Initialization cleanup failed.',
        )
        ..faultOnOpen = true;

      final container = ProviderContainer(
        overrides: [runtimeGatewayProvider.overrideWithValue(runtime)],
      );

      addTearDown(container.dispose);

      final controller = container.read(runtimeControllerProvider.notifier);

      await controller.connect();

      expect(container.read(runtimeControllerProvider).requiresReset, isTrue);

      await controller.connect();

      expect(runtime.openCalls, 1);

      runtime.closeError = const NativeFailure(
        'shutdown_failed',
        'Runtime cleanup could not complete.',
      );

      expect(await controller.disconnect(), isFalse);

      expect(container.read(runtimeControllerProvider).requiresReset, isTrue);

      runtime.closeError = null;

      expect(await controller.disconnect(), isTrue);

      runtime.openError = null;

      await controller.connect();

      expect(container.read(runtimeControllerProvider).ready, isTrue);
    });
  });

  group('Production workspace', () {
    testWidgets('desktop navigation adapts to mobile without resetting state', (
      tester,
    ) async {
      _setViewport(tester, const Size(1440, 900));

      final runtime = FakeRuntimeGateway();

      await tester.pumpWidget(
        _application(runtime: runtime, store: MemoryAppearanceStore()),
      );

      await tester.pumpAndSettle();

      await tester.tap(find.text('Map'));
      await tester.pumpAndSettle();

      expect(
        find.byKey(const ValueKey('project-map-workspace')),
        findsOneWidget,
      );

      expect(find.byType(WorkspaceBottomNavigation), findsNothing);

      tester.view.physicalSize = const Size(390, 844);

      await tester.pumpAndSettle();

      expect(find.byType(WorkspaceBottomNavigation), findsOneWidget);

      expect(
        find.byKey(const ValueKey('project-map-workspace')),
        findsOneWidget,
      );

      await tester.tap(find.text('Tasks').first);
      await tester.pumpAndSettle();

      expect(
        find.byWidgetPredicate(
          (widget) => widget is WorkspaceScreen && widget.tasksOnly,
        ),
        findsOneWidget,
      );

      await tester.binding.handlePopRoute();
      await tester.pumpAndSettle();

      expect(
        find.byKey(const ValueKey('project-map-workspace')),
        findsOneWidget,
      );

      expect(runtime.openCalls, 1);

      expect(tester.takeException(), isNull);
    });

    for (final viewport in const [
      Size(320, 640),
      Size(390, 844),
      Size(768, 1024),
      Size(1440, 900),
      Size(1920, 1080),
    ]) {
      testWidgets('workspace fits ${viewport.width} x ${viewport.height}', (
        tester,
      ) async {
        _setViewport(tester, viewport);

        final runtime = FakeRuntimeGateway();

        await tester.pumpWidget(
          _application(runtime: runtime, store: MemoryAppearanceStore()),
        );

        await tester.pumpAndSettle();

        expect(find.text('FINISHLINE'), findsOneWidget);

        expect(find.text('Your workspace is ready'), findsOneWidget);

        expect(runtime.openCalls, 1);

        expect(tester.takeException(), isNull);
      });
    }

    testWidgets(
      'appearance changes are persisted without reconnecting runtime',
      (tester) async {
        _setViewport(tester, const Size(1440, 900));

        final runtime = FakeRuntimeGateway();
        final store = MemoryAppearanceStore();

        await tester.pumpWidget(_application(runtime: runtime, store: store));

        await tester.pumpAndSettle();

        await tester.tap(find.byTooltip('Settings'));

        await tester.pumpAndSettle();

        final family = find.descendant(
          of: find.byKey(const ValueKey('appearance-family')),
          matching: find.byWidgetPredicate(
            (widget) => widget is DropdownButton<ThemeFamily>,
          ),
        );

        await tester.ensureVisible(family);
        await tester.tap(family);
        await tester.pumpAndSettle();

        await tester.tap(find.text('Sunrise Coral').last);

        await tester.pumpAndSettle();

        expect(store.current?.family, ThemeFamily.sunriseCoral);

        final application = tester.widget<MaterialApp>(
          find.byType(MaterialApp),
        );

        expect(
          application.darkTheme?.extension<AppColors>()?.canvas,
          AppPalettes.coralDark.canvas,
        );

        expect(runtime.openCalls, 1);

        expect(tester.takeException(), isNull);
      },
    );

    testWidgets('keyboard shortcut selects map workspace', (tester) async {
      _setViewport(tester, const Size(1440, 900));

      await tester.pumpWidget(
        _application(
          runtime: FakeRuntimeGateway(),
          store: MemoryAppearanceStore(),
        ),
      );

      await tester.pumpAndSettle();

      await tester.sendKeyDownEvent(LogicalKeyboardKey.controlLeft);

      await tester.sendKeyEvent(LogicalKeyboardKey.digit2);

      await tester.sendKeyUpEvent(LogicalKeyboardKey.controlLeft);

      await tester.pumpAndSettle();

      expect(
        find.byKey(const ValueKey('project-map-workspace')),
        findsOneWidget,
      );

      expect(tester.takeException(), isNull);
    });

    testWidgets('native startup failure is displayed honestly', (tester) async {
      _setViewport(tester, const Size(390, 844));

      final runtime = FakeRuntimeGateway()
        ..openError = const NativeFailure(
          'initialization_failed',
          'The local workspace could not be opened.',
        );

      await tester.pumpWidget(
        _application(runtime: runtime, store: MemoryAppearanceStore()),
      );

      await tester.pumpAndSettle();

      expect(find.text('Connection failed'), findsOneWidget);

      expect(find.text('Retry connection'), findsOneWidget);

      expect(find.text('Your workspace is ready'), findsNothing);

      expect(tester.takeException(), isNull);
    });
  });

  group('Production visual acceptance', () {
    for (final family in ThemeFamily.values) {
      for (final mode in [ThemeMode.dark, ThemeMode.light]) {
        for (final viewport in const [Size(1440, 900), Size(390, 844)]) {
          testWidgets('workspace reference capture '
              '${family.name} ${mode.name} '
              '${viewport.width.toInt()}', (tester) async {
            _setViewport(tester, viewport);

            await tester.pumpWidget(
              RepaintBoundary(
                key: const ValueKey('workspace-capture'),
                child: _application(
                  runtime: FakeRuntimeGateway(),
                  store: MemoryAppearanceStore(),
                  settings: AppearanceSettings(
                    family: family,
                    mode: mode,
                    motion: MotionPreference.off,
                  ),
                ),
              ),
            );

            await tester.pumpAndSettle();

            expect(tester.takeException(), isNull);

            await expectLater(
              find.byKey(const ValueKey('workspace-capture')),
              matchesGoldenFile(
                'goldens/workspace_'
                '${family.name}_'
                '${mode.name}_'
                '${viewport.width.toInt()}.png',
              ),
            );
          });
        }
      }
    }
  });
}

Widget _application({
  required FakeRuntimeGateway runtime,
  required MemoryAppearanceStore store,
  AppearanceSettings settings = const AppearanceSettings(
    motion: MotionPreference.off,
  ),
}) {
  return ProviderScope(
    overrides: [
      runtimeGatewayProvider.overrideWithValue(runtime),
      todayRepositoryProvider.overrideWithValue(
        fakeTodayRepository(empty: true),
      ),
    ],
    child: FinishlineApp(
      appearanceStore: store,
      initialAppearance: AppearanceLoad(settings: settings),
    ),
  );
}

void _setViewport(WidgetTester tester, Size size) {
  tester.view.devicePixelRatio = 1;
  tester.view.physicalSize = size;

  addTearDown(tester.view.resetPhysicalSize);

  addTearDown(tester.view.resetDevicePixelRatio);
}
