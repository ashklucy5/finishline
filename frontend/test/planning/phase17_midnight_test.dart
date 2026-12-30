import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/features/planning/application/plan_calendar_data.dart';
import 'package:finishline/features/planning/presentation/plan_calendar_grid.dart';
import 'package:finishline/features/planning/presentation/planning_dialog.dart';
import 'package:finishline/l10n/generated/app_localizations.dart';
import 'package:finishline/features/planning/presentation/plan_date_picker.dart';

import 'package:flutter/gestures.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import 'plan_calendar_test.dart' show samplePlan;

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  const sizes = [
    Size(320, 568),
    Size(360, 800),
    Size(390, 844),
    Size(412, 915),
    Size(768, 1024),
    Size(1024, 768),
    Size(1440, 900),
    Size(1920, 1080),
  ];

  for (final brightness in Brightness.values) {
    for (final size in sizes) {
      testWidgets(
        'Phase 17B two calendar pages '
        '${brightness.name} '
        '${size.width.toInt()}x${size.height.toInt()}',
        (tester) async {
          await _openCalendar(
            tester,
            size: size,
            brightness: brightness,
          );

          expect(tester.takeException(), isNull);

          final calendar = find.byKey(
            const ValueKey('plan-24-hour-calendar'),
          );

          expect(calendar, findsOneWidget);

          await _verifyHalf(tester, 0);

          await _swipeToAfternoon(tester);

          await _verifyHalf(tester, 1);

          await _swipeToMorning(tester);

          await _verifyHalf(tester, 0);

          expect(tester.takeException(), isNull);
        },
      );
    }
  }

  testWidgets(
    'Windows arrow controls change calendar pages',
    (tester) async {
      await _openCalendar(
        tester,
        size: const Size(1440, 900),
      );

      await _verifyHalf(tester, 0);

      await tester.tap(
        find.byKey(
          const ValueKey('plan-next-half'),
        ),
      );

      await tester.pumpAndSettle();

      await _verifyHalf(tester, 1);

      await tester.tap(
        find.byKey(
          const ValueKey('plan-previous-half'),
        ),
      );

      await tester.pumpAndSettle();

      await _verifyHalf(tester, 0);

      expect(tester.takeException(), isNull);
    },
  );

  testWidgets(
    'Windows mouse wheel changes calendar pages',
    (tester) async {
      await _openCalendar(
        tester,
        size: const Size(1440, 900),
      );

      final position = tester.getCenter(
        find.byKey(
          const ValueKey('plan-half-pages'),
        ),
      );

      await tester.sendEventToBinding(
        PointerScrollEvent(
          position: position,
          scrollDelta: const Offset(0, 120),
        ),
      );

      await tester.pumpAndSettle();

      await _verifyHalf(tester, 1);

      await tester.sendEventToBinding(
        PointerScrollEvent(
          position: position,
          scrollDelta: const Offset(0, -120),
        ),
      );

      await tester.pumpAndSettle();

      await _verifyHalf(tester, 0);

      expect(tester.takeException(), isNull);
    },
  );

  testWidgets(
    'Appointment crossing noon appears on both pages',
    (tester) async {
      final day = _dayWithEntries([
        _entry(
          'cross-noon',
          'Cross noon',
          690,
          750,
        ),
      ]);

      await _openCalendar(
        tester,
        size: const Size(390, 844),
        customDay: day,
      );

      expect(
        find.byKey(
          const ValueKey('plan-entry-0-cross-noon'),
        ),
        findsOneWidget,
      );

      await _swipeToAfternoon(tester);

      expect(
        find.byKey(
          const ValueKey('plan-entry-1-cross-noon'),
        ),
        findsOneWidget,
      );

      expect(tester.takeException(), isNull);
    },
  );

  testWidgets(
    'Appointment starting at noon only appears in afternoon',
    (tester) async {
      final day = _dayWithEntries([
        _entry(
          'noon-start',
          'Lunch',
          720,
          780,
        ),
      ]);

      await _openCalendar(
        tester,
        size: const Size(390, 844),
        customDay: day,
      );

      expect(
        find.byKey(
          const ValueKey('plan-entry-0-noon-start'),
        ),
        findsNothing,
      );

      await _swipeToAfternoon(tester);

      expect(
        find.byKey(
          const ValueKey('plan-entry-1-noon-start'),
        ),
        findsOneWidget,
      );

      expect(tester.takeException(), isNull);
    },
  );

  testWidgets(
    'Appointment ending at noon stays in morning',
    (tester) async {
      final day = _dayWithEntries([
        _entry(
          'noon-end',
          'Morning meeting',
          660,
          720,
        ),
      ]);

      await _openCalendar(
        tester,
        size: const Size(390, 844),
        customDay: day,
      );

      expect(
        find.byKey(
          const ValueKey('plan-entry-0-noon-end'),
        ),
        findsOneWidget,
      );

      await _swipeToAfternoon(tester);

      expect(
        find.byKey(
          const ValueKey('plan-entry-1-noon-end'),
        ),
        findsNothing,
      );

      expect(tester.takeException(), isNull);
    },
  );

  testWidgets(
    'Tapping morning and afternoon selects correct time',
    (tester) async {
      int? selectedMinute;

      final day = _dayWithEntries([]);

      await _openCalendar(
        tester,
        size: const Size(390, 844),
        customDay: day,
        onEmptyTime: (date, minute) {
          selectedMinute = minute;
        },
      );

      Finder timeline(int page) {
        return find.byKey(
          ValueKey(
            'plan-timeline-$page-'
            '${day.date.toIso8601String()}',
          ),
        );
      }

      final morning = tester.getRect(timeline(0));

      await tester.tapAt(
        Offset(
          morning.center.dx,
          morning.top + 1,
        ),
      );

      await tester.pumpAndSettle();

      expect(selectedMinute, 0);

      await tester.tapAt(
        Offset(
          morning.center.dx,
          morning.top + morning.height * .51,
        ),
      );

      await tester.pumpAndSettle();

      expect(selectedMinute, 360);

      await _swipeToAfternoon(tester);

      final afternoon = tester.getRect(timeline(1));

      await tester.tapAt(
        Offset(
          afternoon.center.dx,
          afternoon.top + 1,
        ),
      );

      await tester.pumpAndSettle();

      expect(selectedMinute, 720);

      await tester.tapAt(
        Offset(
          afternoon.center.dx,
          afternoon.bottom - 1,
        ),
      );

      await tester.pumpAndSettle();

      expect(selectedMinute, 1425);

      expect(tester.takeException(), isNull);
    },
  );

  for (final brightness in Brightness.values) {
    for (final locale in const [
      Locale('en'),
      Locale('zh'),
    ]) {
      testWidgets(
        'Calendar and clock open independently '
        '${brightness.name} ${locale.languageCode}',
        (tester) async {
          await _openDialog(
            tester,
            brightness: brightness,
            locale: locale,
            fields: const [
              PlanningField(
                key: 'start',
                label: 'Start',
                initial: '2026-12-29 09:00',
              ),
              PlanningField(
                key: 'end',
                label: 'End',
                initial: '2026-12-29 12:00',
              ),
            ],
          );

          for (final key in [
            'plan-start-date',
            'plan-start-time',
            'plan-end-date',
            'plan-end-time',
          ]) {
            expect(
              find.byKey(ValueKey(key)),
              findsOneWidget,
            );
          }

          await tester.tap(
            find.byKey(
              const ValueKey('plan-start-date'),
            ),
          );

          await tester.pumpAndSettle();

          expect(
            find.byType(PlanDatePicker),
            findsOneWidget,
          );

          expect(
            find.byType(TimePickerDialog),
            findsNothing,
          );

          await tester.binding.handlePopRoute();
          await tester.pumpAndSettle();

          await tester.tap(
            find.byKey(
              const ValueKey('plan-start-time'),
            ),
          );

          await tester.pumpAndSettle();

          expect(
            find.byType(TimePickerDialog),
            findsOneWidget,
          );

          expect(
            find.byType(DatePickerDialog),
            findsNothing,
          );

          await tester.binding.handlePopRoute();
          await tester.pumpAndSettle();

          expect(tester.takeException(), isNull);
        },
      );
    }
  }

  for (final appointment in const [
    (
      name: 'Midnight appointment',
      start: '2026-12-29 00:00',
      end: '2026-12-29 01:00',
    ),
    (
      name: 'Overnight appointment',
      start: '2026-12-29 23:00',
      end: '2026-12-30 02:00',
    ),
    (
      name: 'Full midnight to midnight appointment',
      start: '2026-12-29 00:00',
      end: '2026-12-30 00:00',
    ),
  ]) {
    testWidgets(
      '${appointment.name} can be saved',
      (tester) async {
        Map<String, String>? result;

        await _openDialog(
          tester,
          fields: [
            PlanningField(
              key: 'start',
              label: 'Start',
              initial: appointment.start,
            ),
            PlanningField(
              key: 'end',
              label: 'End',
              initial: appointment.end,
            ),
          ],
          onResult: (value) {
            result = value;
          },
        );

        await tester.tap(find.text('Save'));
        await tester.pumpAndSettle();

        expect(result?['start'], appointment.start);
        expect(result?['end'], appointment.end);

        expect(tester.takeException(), isNull);
      },
    );
  }

  for (final invalid in const [
    (
      name: 'End before start',
      start: '2026-12-29 16:00',
      end: '2026-12-29 14:00',
    ),
    (
      name: 'Identical start and end',
      start: '2026-12-29 12:00',
      end: '2026-12-29 12:00',
    ),
  ]) {
    testWidgets(
      '${invalid.name} is rejected',
      (tester) async {
        Map<String, String>? result;

        await _openDialog(
          tester,
          fields: [
            PlanningField(
              key: 'start',
              label: 'Start',
              initial: invalid.start,
            ),
            PlanningField(
              key: 'end',
              label: 'End',
              initial: invalid.end,
            ),
          ],
          onResult: (value) {
            result = value;
          },
        );

        await tester.tap(find.text('Save'));
        await tester.pumpAndSettle();

        expect(result, isNull);

        final context = tester.element(find.byType(Dialog));

        final l10n = AppLocalizations.of(context);

        expect(
          find.text(l10n.planEndAfterStart),
          findsOneWidget,
        );

        expect(tester.takeException(), isNull);
      },
    );
  }

  testWidgets(
    'Optional earliest start can remain empty',
    (tester) async {
      Map<String, String>? result;

      await _openDialog(
        tester,
        fields: const [
          PlanningField(
            key: 'start',
            label: 'Earliest start',
            required: false,
          ),
          PlanningField(
            key: 'max_focus_minutes',
            label: 'Maximum focus minutes',
            initial: '60',
          ),
          PlanningField(
            key: 'buffer_before_minutes',
            label: 'Preparation minutes',
            initial: '5',
          ),
          PlanningField(
            key: 'break_after_minutes',
            label: 'Recovery minutes',
            initial: '10',
          ),
        ],
        onResult: (value) {
          result = value;
        },
      );

      await tester.tap(find.text('Save'));
      await tester.pumpAndSettle();

      expect(result?['start'], '');
      expect(result?['max_focus_minutes'], '60');
      expect(result?['buffer_before_minutes'], '5');
      expect(result?['break_after_minutes'], '10');

      expect(tester.takeException(), isNull);
    },
  );

  testWidgets(
    'Cancelling a schedule leaves work unchanged',
    (tester) async {
      Map<String, String>? result;

      await _openDialog(
        tester,
        fields: const [
          PlanningField(
            key: 'start',
            label: 'Start',
            initial: '2026-12-29 00:00',
          ),
          PlanningField(
            key: 'end',
            label: 'End',
            initial: '2026-12-29 03:00',
          ),
        ],
        onResult: (value) {
          result = value;
        },
      );

      await tester.tap(find.text('Cancel'));
      await tester.pumpAndSettle();

      expect(result, isNull);
      expect(find.byType(Dialog), findsNothing);
      expect(tester.takeException(), isNull);
    },
  );
}

Widget _testApp({
  required Widget home,
  Brightness brightness = Brightness.dark,
  Locale locale = const Locale('en'),
}) {
  return MaterialApp(
    debugShowCheckedModeBanner: false,
    locale: locale,
    supportedLocales: AppLocalizations.supportedLocales,
    localizationsDelegates:
        AppLocalizations.localizationsDelegates,
    theme: AppTheme.build(
      ThemeFamily.champagneGold,
      brightness,
    ),
    home: home,
  );
}

PlanEntry _entry(
  String id,
  String title,
  int start,
  int end,
) {
  return PlanEntry(
    id: id,
    title: title,
    start: start,
    end: end,
    kind: 'task_commitment',
    commitment: true,
    overlap: false,
    raw: const {},
  );
}

PlanDay _dayWithEntries(List<PlanEntry> entries) {
  return PlanDay(
    date: DateTime.utc(2026, 12, 28),
    entries: entries,
    workingMinutes: 480,
    availableMinutes: 480,
    unreservedMinutes: 480,
  );
}

Future<void> _openCalendar(
  WidgetTester tester, {
  required Size size,
  Brightness brightness = Brightness.dark,
  PlanDay? customDay,
  void Function(DateTime, int)? onEmptyTime,
}) async {
  tester.view.devicePixelRatio = 1;
  tester.view.physicalSize = size;

  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);

  final monday = DateTime.utc(2026, 12, 28);
  final data = samplePlan(monday);
  final mobile = size.width < 900;

  final days = customDay != null
    ? [customDay]
    : mobile
        ? data.days.take(1).toList()
        : data.days;

  await tester.pumpWidget(
    _testApp(
      brightness: brightness,
      home: Scaffold(
        body: Padding(
          padding: const EdgeInsets.all(12),
          child: Column(
            children: [
              const SizedBox(height: 72),
              Expanded(
                child: PlanCalendarGrid(
                  days: days,
                  selected: monday,
                  mobile: mobile,
                  onDaySelected: (_) {},
                  onEntry: (_, _) {},
                  onEmptyTime: onEmptyTime ?? (_, _) {},
                ),
              ),
              const SizedBox(height: 80),
            ],
          ),
        ),
      ),
    ),
  );

  await tester.pumpAndSettle();
}

Future<void> _verifyHalf(
  WidgetTester tester,
  int page,
) async {
  final half = find.byKey(
    ValueKey('plan-half-$page'),
  );

  expect(half, findsOneWidget);

  final viewport = tester.getRect(
    find.byKey(
      const ValueKey('plan-half-pages'),
    ),
  );

  final positions = <double>[];

  for (int index = 0; index <= 12; index++) {
    final finder = find.byKey(
      ValueKey('plan-hour-$page-$index'),
    );

    expect(finder, findsOneWidget);

    final label = tester.widget<Text>(finder);

    final hour = (page * 12 + index) % 24;

    final expected =
        '${hour.toString().padLeft(2, '0')}:00';

    expect(label.data, expected);

    final rect = tester.getRect(finder);

    expect(
      rect.top,
      greaterThanOrEqualTo(viewport.top - 1),
    );

    expect(
      rect.bottom,
      lessThanOrEqualTo(viewport.bottom + 1),
    );

    positions.add(rect.center.dy);
  }

  expect(positions.length, 13);

  final average =
      (positions.last - positions.first) / 12;

  for (int index = 1; index < positions.length; index++) {
    final distance =
        positions[index] - positions[index - 1];

    expect(distance, greaterThan(0));
    expect(distance, closeTo(average, 1));
  }

  expect(tester.takeException(), isNull);
}

Future<void> _swipeToAfternoon(
  WidgetTester tester,
) async {
  final calendar = find.byKey(
    const ValueKey('plan-half-pages'),
  );

  final height = tester.getSize(calendar).height;

  await tester.drag(
    calendar,
    Offset(0, -height * .8),
  );

  await tester.pumpAndSettle();
}

Future<void> _swipeToMorning(
  WidgetTester tester,
) async {
  final calendar = find.byKey(
    const ValueKey('plan-half-pages'),
  );

  final height = tester.getSize(calendar).height;

  await tester.drag(
    calendar,
    Offset(0, height * .8),
  );

  await tester.pumpAndSettle();
}

Future<void> _openDialog(
  WidgetTester tester, {
  required List<PlanningField> fields,
  Brightness brightness = Brightness.dark,
  Locale locale = const Locale('en'),
  ValueChanged<Map<String, String>?>? onResult,
}) async {
  tester.view.devicePixelRatio = 1;
  tester.view.physicalSize = const Size(390, 844);

  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);

  await tester.pumpWidget(
    _testApp(
      brightness: brightness,
      locale: locale,
      home: Scaffold(
        body: Builder(
          builder: (context) {
            final l10n = AppLocalizations.of(context);

            return Center(
              child: ElevatedButton(
                key: const ValueKey('open-planning-dialog'),
                onPressed: () async {
                  final localizedFields = fields.map((field) {
                    final label = switch (field.key) {
                      'start' => l10n.planStart,
                      'end' => l10n.planEnd,
                      _ => field.label,
                    };

                    return PlanningField(
                      key: field.key,
                      label: label,
                      initial: field.initial,
                      required: field.required,
                      hint: field.hint,
                      options: field.options,
                    );
                  }).toList();

                  final result = await showPlanningDialog(
                    context,
                    title: l10n.planAddAppointment,
                    message: l10n.planTimesShownIn(
                      'Asia/Tokyo',
                    ),
                    timeZone: 'Asia/Tokyo',
                    fields: localizedFields,
                    confirmLabel: l10n.save,
                    suggestCurrentTime: false,
                  );

                  onResult?.call(result);
                },
                child: Text(l10n.planAddAppointment),
              ),
            );
          },
        ),
      ),
    ),
  );

  await tester.pumpAndSettle();

  await tester.tap(
    find.byKey(
      const ValueKey('open-planning-dialog'),
    ),
  );

  await tester.pumpAndSettle();

  expect(tester.takeException(), isNull);
}
