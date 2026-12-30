import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/tokens/colors.dart';

import 'package:finishline/features/planning/application/plan_calendar_data.dart';
import 'package:finishline/features/planning/presentation/plan_calendar_grid.dart';
import 'package:finishline/features/planning/presentation/plan_date_picker.dart';
import 'package:finishline/features/planning/presentation/planning_screen.dart';

import 'package:finishline/l10n/generated/app_localizations.dart';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

import 'plan_calendar_test.dart' show samplePlan;

const _openKey = ValueKey('open-independent-picker');

Finder _key(String key) {
  return find.byKey(ValueKey(key));
}

Widget _app({
  required Widget home,
  Brightness brightness = Brightness.light,
  Locale locale = const Locale('en'),
}) {
  return MaterialApp(
    debugShowCheckedModeBanner: false,
    locale: locale,
    localizationsDelegates:
        AppLocalizations.localizationsDelegates,
    supportedLocales: AppLocalizations.supportedLocales,
    theme: AppTheme.build(
      ThemeFamily.champagneGold,
      brightness,
    ),
    home: home,
  );
}

Future<void> _openPicker(
  WidgetTester tester, {
  DateTime? initial,
  Size size = const Size(390, 844),
  Brightness brightness = Brightness.light,
  Locale locale = const Locale('en'),
  ValueChanged<DateTime?>? onResult,
}) async {
  tester.view.devicePixelRatio = 1;
  tester.view.physicalSize = size;

  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);

  await tester.pumpWidget(
    _app(
      locale: locale,
      brightness: brightness,
      home: Scaffold(
        body: Builder(
          builder: (context) {
            return Center(
              child: ElevatedButton(
                key: _openKey,
                onPressed: () async {
                  final result = await showPlanDatePicker(
                    context: context,
                    initialDate: initial ??
                        DateTime.utc(2026, 12, 30),
                    currentDate: DateTime.utc(
                      2026,
                      12,
                      30,
                    ),
                    firstDate: DateTime.utc(1),
                    lastDate: DateTime.utc(
                      9999,
                      12,
                      31,
                    ),
                  );

                  onResult?.call(result);
                },
                child: Text(
                  AppLocalizations.of(context).planChooseDate,
                ),
              ),
            );
          },
        ),
      ),
    ),
  );

  await tester.tap(find.byKey(_openKey));
  await tester.pumpAndSettle();

  expect(find.byType(PlanDatePicker), findsOneWidget);
  expect(tester.takeException(), isNull);
}

Future<void> _tap(
  WidgetTester tester,
  String key,
) async {
  final finder = _key(key);

  expect(finder, findsOneWidget);

  await tester.tap(finder);
  await tester.pumpAndSettle();
}

Future<void> _openWorkspace(
  WidgetTester tester, {
  required Size size,
  required Brightness brightness,
  required Locale locale,
}) async {
  tester.view.devicePixelRatio = 1;
  tester.view.physicalSize = size;

  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);

  final monday = DateTime.utc(2026, 12, 28);

  await tester.pumpWidget(
    ProviderScope(
      overrides: [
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
      child: _app(
        brightness: brightness,
        locale: locale,
        home: const Scaffold(
          body: PlanningScreen(
            embedded: true,
          ),
        ),
      ),
    ),
  );

  await tester.pumpAndSettle();

  expect(tester.takeException(), isNull);
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  testWidgets(
    'Month and year have independent controls',
    (tester) async {
      await _openPicker(tester);

      expect(
        _key('plan-picker-month'),
        findsOneWidget,
      );

      expect(
        _key('plan-picker-year'),
        findsOneWidget,
      );

      await _tap(tester, 'plan-picker-month');

      expect(
        _key('plan-picker-months'),
        findsOneWidget,
      );

      for (var month = 1; month <= 12; month++) {
        expect(
          _key('plan-picker-month-$month'),
          findsOneWidget,
        );
      }

      await _tap(tester, 'plan-picker-year');

      expect(
        _key('plan-picker-year-2026'),
        findsOneWidget,
      );

      expect(
        _key('plan-picker-months'),
        findsNothing,
      );

      expect(tester.takeException(), isNull);
    },
  );

  testWidgets(
    'Changing month preserves the selected year',
    (tester) async {
      DateTime? result;

      await _openPicker(
        tester,
        initial: DateTime.utc(2026, 12, 15),
        onResult: (value) => result = value,
      );

      await _tap(tester, 'plan-picker-month');
      await _tap(tester, 'plan-picker-month-4');
      await _tap(tester, 'plan-picker-confirm');

      expect(result, DateTime.utc(2026, 4, 15));
    },
  );

  testWidgets(
    'Changing year preserves the selected month',
    (tester) async {
      DateTime? result;

      await _openPicker(
        tester,
        onResult: (value) => result = value,
      );

      await _tap(tester, 'plan-picker-year');
      await _tap(tester, 'plan-picker-year-2027');
      await _tap(tester, 'plan-picker-confirm');

      expect(result, DateTime.utc(2027, 12, 30));
    },
  );

  testWidgets(
    'January 31 changes to February 28 safely',
    (tester) async {
      DateTime? result;

      await _openPicker(
        tester,
        initial: DateTime.utc(2027, 1, 31),
        onResult: (value) => result = value,
      );

      await _tap(tester, 'plan-picker-month');
      await _tap(tester, 'plan-picker-month-2');
      await _tap(tester, 'plan-picker-confirm');

      expect(result, DateTime.utc(2027, 2, 28));
    },
  );

  testWidgets(
    'Leap year February supports February 29',
    (tester) async {
      DateTime? result;

      await _openPicker(
        tester,
        initial: DateTime.utc(2028, 1, 31),
        onResult: (value) => result = value,
      );

      await _tap(tester, 'plan-picker-month');
      await _tap(tester, 'plan-picker-month-2');

      expect(
        _key('plan-picker-day-29'),
        findsOneWidget,
      );

      await _tap(tester, 'plan-picker-confirm');

      expect(result, DateTime.utc(2028, 2, 29));
    },
  );

  testWidgets(
    'Leap day adjusts when switching to a non-leap year',
    (tester) async {
      DateTime? result;

      await _openPicker(
        tester,
        initial: DateTime.utc(2028, 2, 29),
        onResult: (value) => result = value,
      );

      await _tap(tester, 'plan-picker-year');
      await _tap(tester, 'plan-picker-year-2027');
      await _tap(tester, 'plan-picker-confirm');

      expect(result, DateTime.utc(2027, 2, 28));
    },
  );

  testWidgets(
    'Next month crosses the year boundary',
    (tester) async {
      DateTime? result;

      await _openPicker(
        tester,
        initial: DateTime.utc(2026, 12, 15),
        onResult: (value) => result = value,
      );

      await _tap(tester, 'plan-picker-next');
      await _tap(tester, 'plan-picker-confirm');

      expect(result, DateTime.utc(2027, 1, 15));
    },
  );

  testWidgets(
    'Previous month crosses the year boundary',
    (tester) async {
      DateTime? result;

      await _openPicker(
        tester,
        initial: DateTime.utc(2027, 1, 15),
        onResult: (value) => result = value,
      );

      await _tap(tester, 'plan-picker-previous');
      await _tap(tester, 'plan-picker-confirm');

      expect(result, DateTime.utc(2026, 12, 15));
    },
  );

  testWidgets(
    'Cancel does not commit a changed date',
    (tester) async {
      DateTime? result;
      var returned = false;

      await _openPicker(
        tester,
        onResult: (value) {
          result = value;
          returned = true;
        },
      );

      await _tap(tester, 'plan-picker-month');
      await _tap(tester, 'plan-picker-month-6');
      await _tap(tester, 'plan-picker-cancel');

      expect(returned, isTrue);
      expect(result, isNull);
    },
  );

  testWidgets(
    'Date picker includes seven weekdays',
    (tester) async {
      await _openPicker(tester);

      for (var i = 1; i <= 7; i++) {
        expect(
          _key('plan-picker-weekday-$i'),
          findsOneWidget,
        );
      }
    },
  );

  for (final day in [2, 3]) {
    testWidgets(
      'Weekend January $day is selectable',
      (tester) async {
        DateTime? result;

        await _openPicker(
          tester,
          initial: DateTime.utc(2027, 1, 1),
          onResult: (value) => result = value,
        );

        await _tap(tester, 'plan-picker-day-$day');
        await _tap(tester, 'plan-picker-confirm');

        expect(result, DateTime.utc(2027, 1, day));
      },
    );
  }

  for (final brightness in Brightness.values) {
    for (final locale in const [
      Locale('en'),
      Locale('zh'),
    ]) {
      for (final size in const [
        Size(320, 568),
        Size(390, 844),
        Size(412, 915),
        Size(1024, 768),
        Size(1440, 900),
      ]) {
        testWidgets(
          'Independent picker ${brightness.name} '
          '${locale.languageCode} '
          '${size.width.toInt()}x${size.height.toInt()}',
          (tester) async {
            await _openPicker(
              tester,
              size: size,
              brightness: brightness,
              locale: locale,
            );

            await _tap(tester, 'plan-picker-month');

            expect(
              _key('plan-picker-month-12'),
              findsOneWidget,
            );

            await _tap(tester, 'plan-picker-month-7');
            await _tap(tester, 'plan-picker-year');
            await _tap(tester, 'plan-picker-year-2027');

            expect(
              _key('plan-picker-days'),
              findsOneWidget,
            );

            expect(tester.takeException(), isNull);
          },
        );

        testWidgets(
          'Seven-day workspace ${brightness.name} '
          '${locale.languageCode} '
          '${size.width.toInt()}x${size.height.toInt()}',
          (tester) async {
            await _openWorkspace(
              tester,
              size: size,
              brightness: brightness,
              locale: locale,
            );

            if (size.width < 900) {
              for (final date in [
                '2026-12-28',
                '2026-12-29',
                '2026-12-30',
                '2026-12-31',
                '2027-01-01',
                '2027-01-02',
                '2027-01-03',
              ]) {
                expect(
                  _key('plan-day-$date'),
                  findsOneWidget,
                );
              }

              await _tap(
                tester,
                'plan-day-2027-01-02',
              );

              var grid = tester.widget<PlanCalendarGrid>(
                find.byType(PlanCalendarGrid),
              );

              expect(
                grid.selected,
                DateTime.utc(2027, 1, 2),
              );

              expect(
                grid.days.single.date.weekday,
                DateTime.saturday,
              );

              await _tap(
                tester,
                'plan-day-2027-01-03',
              );

              grid = tester.widget<PlanCalendarGrid>(
                find.byType(PlanCalendarGrid),
              );

              expect(
                grid.selected,
                DateTime.utc(2027, 1, 3),
              );

              expect(
                grid.days.single.date.weekday,
                DateTime.sunday,
              );

              expect(
                _key('plan-day-2026-12-28'),
                findsOneWidget,
              );
            } else {
              final grid = tester.widget<PlanCalendarGrid>(
                find.byType(PlanCalendarGrid),
              );

              expect(grid.days, hasLength(7));

              expect(
                grid.days.first.date.weekday,
                DateTime.monday,
              );

              expect(
                grid.days[5].date.weekday,
                DateTime.saturday,
              );

              expect(
                grid.days.last.date.weekday,
                DateTime.sunday,
              );
            }

            expect(tester.takeException(), isNull);
          },
        );
      }
    }
  }
}
