import 'package:finishline/app/navigation/workspace_navigation.dart';
import 'package:finishline/app/shell/workspace_navigation_bar.dart';
import 'package:finishline/design_system/surfaces/navigation_island.dart';
import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/design_system/tokens/geometry.dart';
import 'package:finishline/design_system/tokens/workspace_colors.dart';
import 'package:finishline/l10n/generated/app_localizations.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  group('Workspace navigation', () {
    test('provides five destinations in visual order', () {
      expect(WorkspaceDestination.primary, [
        WorkspaceDestination.today,
        WorkspaceDestination.map,
        WorkspaceDestination.tasks,
        WorkspaceDestination.plan,
        WorkspaceDestination.focus,
      ]);
    });

    test('search and settings remain secondary', () {
      expect(WorkspaceDestination.search.isPrimary, isFalse);

      expect(WorkspaceDestination.settings.isPrimary, isFalse);
    });

    test('plan preserves navigation history', () {
      final navigation = WorkspaceNavigation();

      addTearDown(navigation.dispose);

      navigation.open(WorkspaceDestination.map);

      navigation.open(WorkspaceDestination.plan);

      expect(navigation.current, WorkspaceDestination.plan);

      expect(navigation.goBack(), isTrue);

      expect(navigation.current, WorkspaceDestination.map);

      expect(navigation.goBack(), isTrue);

      expect(navigation.current, WorkspaceDestination.today);

      expect(navigation.canGoBack, isFalse);
    });

    test('duplicate destinations are ignored', () {
      final navigation = WorkspaceNavigation();

      addTearDown(navigation.dispose);

      navigation.open(WorkspaceDestination.tasks);

      navigation.open(WorkspaceDestination.tasks);

      expect(navigation.historyLength, 2);
    });

    test('history remains bounded', () {
      final navigation = WorkspaceNavigation();

      addTearDown(navigation.dispose);

      for (var index = 0; index < 200; index++) {
        navigation.open(
          index.isEven ? WorkspaceDestination.map : WorkspaceDestination.plan,
        );
      }

      expect(navigation.historyLength, WorkspaceNavigation.historyLimit);
    });

    test('reset returns to overview', () {
      final navigation = WorkspaceNavigation();

      addTearDown(navigation.dispose);

      navigation.open(WorkspaceDestination.tasks);

      navigation.open(WorkspaceDestination.focus);

      navigation.open(WorkspaceDestination.settings);

      navigation.reset();

      expect(navigation.current, WorkspaceDestination.today);

      expect(navigation.historyLength, 1);

      expect(navigation.canGoBack, isFalse);
    });
  });

  group('Workspace colors', () {
    test('semantic colors remain distinct', () {
      for (final palette in [WorkspaceColors.light, WorkspaceColors.dark]) {
        final accents = {
          palette.green,
          palette.amber,
          palette.lavender,
          palette.coral,
          palette.mint,
          palette.plum,
        };

        expect(accents.length, 6);
      }
    });

    test('project palette cycles consistently', () {
      const palette = WorkspaceColors.light;

      expect(palette.projectColor(0), palette.projectColor(4));

      expect(palette.projectColor(1), palette.projectColor(5));
    });
  });

  const viewports = [
    Size(320, 640),
    Size(390, 844),
    Size(430, 932),
    Size(768, 1024),
    Size(1024, 768),
    Size(1440, 900),
    Size(1920, 1080),
  ];

  const locales = [Locale('en'), Locale('zh')];

  for (final locale in locales) {
    for (final brightness in Brightness.values) {
      for (final viewport in viewports) {
        testWidgets('navigation ${locale.languageCode} '
            '${brightness.name} '
            '${viewport.width.toInt()}', (tester) async {
          tester.view.devicePixelRatio = 1;

          tester.view.physicalSize = viewport;

          addTearDown(tester.view.resetPhysicalSize);

          addTearDown(tester.view.resetDevicePixelRatio);

          final desktop = viewport.width >= AppBreakpoint.expanded;

          WorkspaceDestination? selected;

          await tester.pumpWidget(
            MaterialApp(
              locale: locale,
              supportedLocales: AppLocalizations.supportedLocales,
              localizationsDelegates: AppLocalizations.localizationsDelegates,
              theme: AppTheme.build(ThemeFamily.champagneGold, brightness),
              home: Scaffold(
                body: SafeArea(
                  child: Column(
                    children: [
                      WorkspaceHeader(
                        desktop: desktop,
                        selected: WorkspaceDestination.today,
                        onSelected: (value) {
                          selected = value;
                        },
                      ),

                      const Expanded(child: SizedBox.shrink()),

                      if (!desktop)
                        WorkspaceBottomNavigation(
                          selected: WorkspaceDestination.today,
                          onSelected: (value) {
                            selected = value;
                          },
                        ),
                    ],
                  ),
                ),
              ),
            ),
          );

          await tester.pumpAndSettle();

          expect(tester.takeException(), isNull);

          final context = tester.element(find.byType(WorkspaceHeader));

          final strings = AppLocalizations.of(context);

          expect(WorkspaceDestination.today.label(context), strings.overview);

          expect(WorkspaceDestination.plan.label(context), strings.plan);

          expect(find.byTooltip(strings.settings), findsOneWidget);

          expect(find.byTooltip(strings.search), findsOneWidget);

          for (final destination in WorkspaceDestination.primary) {
            final item = find.byKey(ValueKey(destination));

            expect(item, findsOneWidget);

            await tester.tap(item);

            await tester.pumpAndSettle();

            expect(selected, destination);

            expect(tester.takeException(), isNull);
          }

          expect(
            find.byType(NavigationIsland),
            desktop ? findsNothing : findsOneWidget,
          );
        });
      }
    }
  }

  testWidgets('mobile navigation remains above the bottom safe area', (
    tester,
  ) async {
    tester.view.devicePixelRatio = 1;

    tester.view.physicalSize = const Size(390, 844);

    tester.view.padding = const FakeViewPadding(top: 32, bottom: 24);

    tester.view.viewPadding = const FakeViewPadding(top: 32, bottom: 24);

    addTearDown(tester.view.resetPhysicalSize);

    addTearDown(tester.view.resetDevicePixelRatio);

    addTearDown(tester.view.resetPadding);

    addTearDown(tester.view.resetViewPadding);

    await tester.pumpWidget(
      MaterialApp(
        theme: AppTheme.dark(ThemeFamily.champagneGold),
        home: Scaffold(
          body: SafeArea(
            child: Column(
              children: [
                WorkspaceHeader(
                  desktop: false,
                  selected: WorkspaceDestination.today,
                  onSelected: (_) {},
                ),

                const Expanded(child: SizedBox.shrink()),

                WorkspaceBottomNavigation(
                  selected: WorkspaceDestination.today,
                  onSelected: (_) {},
                ),
              ],
            ),
          ),
        ),
      ),
    );

    await tester.pumpAndSettle();

    final island = tester.getRect(find.byType(NavigationIsland));

    expect(island.bottom, lessThanOrEqualTo(820));

    expect(tester.takeException(), isNull);
  });
}
