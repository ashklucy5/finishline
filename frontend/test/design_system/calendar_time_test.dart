import 'package:finishline/design_system/components/date_input.dart';
import 'package:finishline/design_system/components/controls.dart';
import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  group('Calendar normalization', () {
    test('accepts and normalizes unpadded dates', () {
      expect(calendarDateText(parseCalendarDate('2000-1-02')), '2000-01-02');

      expect(calendarDateText(parseCalendarDate('2027/1/2')), '2027-01-02');

      expect(normalizeDateTimeText('2027-1-2 9:5'), '2027-01-02 09:05');
    });

    test('rejects impossible and ambiguous dates', () {
      for (final invalid in [
        '2027-02-29',
        '2027-13-01',
        '2027-04-31',
        '0000-01-01',
        '02/01/2027',
      ]) {
        expect(() => parseCalendarDate(invalid), throwsFormatException);
      }
    });

    test('accepts leap day', () {
      expect(calendarDateText(parseCalendarDate('2028-2-29')), '2028-02-29');
    });

    test('project calendar dates remain independent of time zones', () {
      expect(parseCalendarInstant('2027-1-2'), '2027-01-02T00:00:00Z');

      expect(calendarInstantDate('2027-01-02T00:00:00Z'), '2027-01-02');
    });
  });

  group('Time zone resolution', () {
    test('supports selectable regions', () {
      expect(
        availableTimeZones(),
        containsAll(['UTC', 'Asia/Shanghai', 'Asia/Tokyo', 'America/New_York']),
      );

      expect(timeZoneOffsetLabel('Asia/Shanghai'), 'UTC+08:00');

      expect(timeZoneOffsetLabel('Asia/Kathmandu'), 'UTC+05:45');
    });

    test('converts selected local time to the correct instant', () {
      final result = parseProjectTimestamp(
        '2027-1-2 9:30',
        timeZone: 'Asia/Shanghai',
      );

      expect(DateTime.parse(result), DateTime.utc(2027, 1, 2, 1, 30));
    });

    test('UTC requires no conversion', () {
      final result = parseProjectTimestamp('2027-1-2 9:30', timeZone: 'UTC');

      expect(DateTime.parse(result), DateTime.utc(2027, 1, 2, 9, 30));
    });

    test('specific deadlines require a time', () {
      expect(
        () => parseProjectTimestamp(
          '2027-1-2',
          timeZone: 'UTC',
          allowDateOnly: false,
        ),
        throwsFormatException,
      );
    });

    test('optional flexible boundary defaults to end of day', () {
      final result = parseProjectTimestamp(
        '2027-1-2',
        timeZone: 'Asia/Shanghai',
        endOfDay: true,
      );

      expect(DateTime.parse(result), DateTime.utc(2027, 1, 2, 15, 59, 59));
    });

    test('explicit offsets preserve the selected instant', () {
      final result = parseProjectTimestamp(
        '2027-01-02T09:30:00+08:00',
        timeZone: 'Asia/Tokyo',
      );

      expect(DateTime.parse(result), DateTime.utc(2027, 1, 2, 1, 30));
    });

    test('rejects nonexistent daylight-saving times', () {
      expect(
        () => parseProjectTimestamp(
          '2027-03-14 02:30',
          timeZone: 'America/New_York',
        ),
        throwsFormatException,
      );
    });

    test('rejects ambiguous daylight-saving times', () {
      expect(
        () => parseProjectTimestamp(
          '2027-11-07 01:30',
          timeZone: 'America/New_York',
        ),
        throwsFormatException,
      );
    });

    test('displays exact times in the requested zone', () {
      expect(
        projectDateDisplay('2027-01-02T01:30:00Z', 'Asia/Shanghai'),
        '2027-01-02 09:30',
      );
    });
  });

  testWidgets('date input normalizes text when focus leaves', (tester) async {
    await tester.pumpWidget(
      MaterialApp(
        theme: AppTheme.dark(ThemeFamily.sunriseCoral),
        home: Scaffold(
          body: Column(
            children: [
              AppDateInput(
                label: 'Due date',
                initialValue: '',
                onChanged: (_) {},
              ),
              const TextField(),
            ],
          ),
        ),
      ),
    );

    await tester.enterText(find.byType(AppDateInput), '2027-1-2');

    await tester.tap(find.byType(TextField).last);
    await tester.pumpAndSettle();

    final field = tester.widget<TextFormField>(
      find.descendant(
        of: find.byType(AppDateInput),
        matching: find.byType(TextFormField),
      ),
    );

    expect(field.controller?.text, '2027-01-02');
    expect(tester.takeException(), isNull);
  });

  testWidgets('time zone selector searches and selects a region', (
    tester,
  ) async {
    tester.view.devicePixelRatio = 1;
    tester.view.physicalSize = const Size(1200, 900);

    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);

    String selected = 'UTC';

    await tester.pumpWidget(
      MaterialApp(
        theme: AppTheme.dark(ThemeFamily.sunriseCoral),
        home: Scaffold(
          body: StatefulBuilder(
            builder: (context, setState) {
              return AppTimeZoneInput(
                value: selected,
                onChanged: (value) {
                  setState(() {
                    selected = value;
                  });
                },
              );
            },
          ),
        ),
      ),
    );

    await tester.tap(find.byType(AppTimeZoneInput));
    await tester.pumpAndSettle();

    await tester.enterText(find.byType(AppTextField), 'Shanghai');

    await tester.pumpAndSettle();

    await tester.tap(find.text('Asia/Shanghai'));
    await tester.pumpAndSettle();

    expect(selected, 'Asia/Shanghai');
    expect(tester.takeException(), isNull);
  });
}
