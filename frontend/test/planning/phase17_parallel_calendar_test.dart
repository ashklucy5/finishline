import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/features/planning/application/plan_calendar_data.dart';
import 'package:finishline/features/planning/presentation/plan_calendar_grid.dart';
import 'package:finishline/l10n/generated/app_localizations.dart';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

final _monday = DateTime.utc(2026, 12, 28);

const _goldenKey = ValueKey('plan-parallel-golden');

PlanEntry _entry(
  String id,
  String title,
  int start,
  int end, {
  DateTime? day,
  bool commitment = true,
  bool overlap = true,
  String? rawStart,
  String? rawEnd,
}) {
  final date = day ?? _monday;

  String wall(int minutes) {
    final value = date.add(Duration(minutes: minutes));

    final formatted = value.toIso8601String();

    return '${formatted.substring(0, 19)}+09:00';
  }

  return PlanEntry.fromMap(
    {
      'id': id,
      'title': title,
      'task_id': commitment ? 'task-$id' : null,
      'kind': commitment ? 'task_commitment' : 'break',
      'commitment': commitment,
      'overlap': overlap,
      'source': 'manual',
      'revision': 1,
      'task_revision': 1,
      'description': '',
      'start_edit': rawStart ?? wall(start),
      'end_edit': rawEnd ?? wall(end),
    },
    date,
  );
}

PlanDay _day(
  DateTime date,
  List<PlanEntry> entries,
) {
  return PlanDay(
    date: date,
    entries: entries,
    workingMinutes: 480,
    availableMinutes: 360,
    unreservedMinutes: 180,
  );
}

PlanEntry _long(
  String id,
  DateTime date,
) {
  return _entry(
    id,
    'Product implementation',
    0,
    1440,
    day: date,
    rawStart: '2026-12-28T09:00:00+09:00',
    rawEnd: '2027-02-11T17:00:00+09:00',
  );
}

List<PlanDay> _sampleDays({
  required bool mobile,
}) {
  return [
    for (var i = 0; i < (mobile ? 1 : 7); i++)
      _day(
        _monday.add(Duration(days: i)),
        [
          _long(
            'long-project',
            _monday.add(Duration(days: i)),
          ),
          if (i == 0) ...[
            _entry('a', 'Build prototype', 540, 660),
            _entry('b', 'Review design', 540, 630),
            _entry('c', 'Team sync', 570, 645),
            _entry('d', 'Documentation', 690, 780),
            _entry(
              'lunch',
              'Lunch',
              780,
              840,
              commitment: false,
            ),
            _entry('e', 'Testing', 870, 990),
            _entry('f', 'Quality review', 900, 1020),
          ],
          if (i > 0)
            _entry(
              'day-$i',
              'Development',
              540,
              660,
              day: _monday.add(Duration(days: i)),
              overlap: false,
            ),
        ],
      ),
  ];
}

Future<void> _pumpCalendar(
  WidgetTester tester, {
  required List<PlanDay> days,
  Size size = const Size(390, 844),
  Brightness brightness = Brightness.dark,
  Locale locale = const Locale('en'),
  int initialPage = 0,
  void Function(PlanDay, PlanEntry)? onEntry,
  void Function(DateTime, int)? onEmptyTime,
}) async {
  tester.view.devicePixelRatio = 1;
  tester.view.physicalSize = size;

  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);

  await tester.pumpWidget(
    MaterialApp(
      debugShowCheckedModeBanner: false,
      locale: locale,
      supportedLocales: AppLocalizations.supportedLocales,
      localizationsDelegates:
          AppLocalizations.localizationsDelegates,
      theme: AppTheme.build(
        ThemeFamily.champagneGold,
        brightness,
      ),
      home: RepaintBoundary(
        key: _goldenKey,
        child: Scaffold(
          body: SafeArea(
            child: Padding(
              padding: const EdgeInsets.all(12),
              child: PlanCalendarGrid(
                days: days,
                selected: days.first.date,
                mobile: size.width < 900,
                initialPage: initialPage,
                onDaySelected: (_) {},
                onEntry: onEntry ?? (_, _) {},
                onEmptyTime: onEmptyTime ?? (_, _) {},
              ),
            ),
          ),
        ),
      ),
    ),
  );

  await tester.pumpAndSettle();
}

Finder _card(String id, {int page = 0}) {
  return find.byKey(ValueKey('plan-entry-$page-$id'));
}

Future<void> _afternoon(WidgetTester tester) async {
  final pages = find.byKey(
    const ValueKey('plan-half-pages'),
  );

  await tester.drag(
    pages,
    Offset(0, -tester.getSize(pages).height * .8),
  );

  await tester.pumpAndSettle();
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  group('Phase 17D calendar ranges', () {
    test('45-day commitment uses compact section', () {
      final entry = _long('project', _monday);

      expect(planIsLongCommitment(entry), isTrue);
    });

    test('Exactly 24 hours uses compact section', () {
      final entry = _entry(
        'full-day',
        'Full day',
        540,
        1980,
      );

      expect(planIsLongCommitment(entry), isTrue);
    });

    test('Short overnight task stays hourly', () {
      final entry = _entry(
        'overnight',
        'Overnight',
        1380,
        1560,
      );

      expect(planIsLongCommitment(entry), isFalse);

      expect(entry.start, 1380);
      expect(entry.end, 1440);
    });

    test('Following day contains remaining overnight time', () {
      final nextDay = _monday.add(const Duration(days: 1));

      final entry = _entry(
        'overnight',
        'Overnight',
        0,
        120,
        day: nextDay,
        rawStart: '2026-12-28T23:00:00+09:00',
        rawEnd: '2026-12-29T02:00:00+09:00',
      );

      expect(entry.start, 0);
      expect(entry.end, 120);
      expect(planIsLongCommitment(entry), isFalse);
    });

    test('Protected calendar blocks stay hourly', () {
      final entry = _entry(
        'block',
        'Calendar block',
        0,
        2880,
        commitment: false,
      );

      expect(planIsLongCommitment(entry), isFalse);
    });

    test('Project wall times preserve calendar date', () {
      final value = planWallDateTime(
        '2026-12-29T00:15:00+09:00',
      );

      expect(
        value,
        DateTime.utc(2026, 12, 29, 0, 15),
      );
    });

    test('Invalid wall time safely returns null', () {
      expect(planWallDateTime(null), isNull);
      expect(planWallDateTime('invalid'), isNull);

      expect(
        planWallDateTime('2026-02-31T09:00:00Z'),
        isNull,
      );

      expect(
        planWallDateTime('2026-12-29T25:00:00Z'),
        isNull,
      );
    });
  });

  testWidgets(
    'Two simultaneous commitments have equal independent columns',
    (tester) async {
      await _pumpCalendar(
        tester,
        days: [
          _day(_monday, [
            _entry('a', 'First', 540, 660),
            _entry('b', 'Second', 540, 660),
          ]),
        ],
      );

      final a = tester.getRect(_card('a'));
      final b = tester.getRect(_card('b'));

      expect(a.width, closeTo(b.width, 1));
      expect(a.top, closeTo(b.top, 1));
      expect(a.height, closeTo(b.height, 1));
      expect(a.right, lessThanOrEqualTo(b.left));

      expect(tester.takeException(), isNull);
    },
  );

  testWidgets(
    'Three simultaneous commitments remain independently selectable',
    (tester) async {
      final selected = <String>[];

      await _pumpCalendar(
        tester,
        days: [
          _day(_monday, [
            _entry('a', 'First', 540, 660),
            _entry('b', 'Second', 540, 660),
            _entry('c', 'Third', 540, 660),
          ]),
        ],
        onEntry: (_, entry) {
          selected.add(entry.id);
        },
      );

      for (final id in ['a', 'b', 'c']) {
        await tester.tap(_card(id));
        await tester.pumpAndSettle();
      }

      expect(selected, ['a', 'b', 'c']);

      expect(tester.takeException(), isNull);
    },
  );

  testWidgets(
    'Non-overlapping tasks recover full width',
    (tester) async {
      await _pumpCalendar(
        tester,
        days: [
          _day(_monday, [
            _entry('a', 'First', 540, 600),
            _entry('b', 'Second', 540, 600),
            _entry('c', 'Independent', 630, 690),
          ]),
        ],
      );

      final a = tester.getRect(_card('a'));
      final c = tester.getRect(_card('c'));

      expect(c.width, greaterThan(a.width * 1.8));

      expect(tester.takeException(), isNull);
    },
  );

  testWidgets(
    'Dense simultaneous tasks support horizontal scrolling',
    (tester) async {
      String? selected;

      await _pumpCalendar(
        tester,
        days: [
          _day(_monday, [
            for (var i = 0; i < 8; i++)
              _entry(
                'dense-$i',
                'Task $i',
                540,
                660,
              ),
          ]),
        ],
        onEntry: (_, entry) {
          selected = entry.id;
        },
      );

      final scroll = find.byKey(
        ValueKey(
          'plan-overlap-scroll-0-'
          '${_monday.toIso8601String()}',
        ),
      );

      expect(scroll, findsOneWidget);

      expect(
        tester.getSize(_card('dense-0')).width,
        greaterThan(75),
      );

      await tester.drag(
        scroll,
        const Offset(-850, 0),
      );

      await tester.pumpAndSettle();

      await tester.tap(_card('dense-7'));
      await tester.pumpAndSettle();

      expect(selected, 'dense-7');

      expect(
        find.byKey(const ValueKey('plan-half-0')),
        findsOneWidget,
      );

      expect(tester.takeException(), isNull);
    },
  );

  testWidgets(
    'Short task remains visible without changing its time',
    (tester) async {
      PlanEntry? selected;

      await _pumpCalendar(
        tester,
        days: [
          _day(_monday, [
            _entry('short', 'Quick task', 540, 545),
          ]),
        ],
        onEntry: (_, entry) {
          selected = entry;
        },
      );

      final rect = tester.getRect(_card('short'));

      expect(rect.height, greaterThan(16));

      await tester.tap(_card('short'));
      await tester.pumpAndSettle();

      expect(selected?.start, 540);
      expect(selected?.end, 545);

      expect(tester.takeException(), isNull);
    },
  );

  testWidgets(
    'Short task before noon remains inside morning page',
    (tester) async {
      await _pumpCalendar(
        tester,
        days: [
          _day(_monday, [
            _entry('last', 'Last minute', 719, 720),
          ]),
        ],
      );

      final card = tester.getRect(_card('last'));

      final timeline = tester.getRect(
        find.byKey(
          ValueKey(
            'plan-timeline-0-'
            '${_monday.toIso8601String()}',
          ),
        ),
      );

      expect(
        card.bottom,
        lessThanOrEqualTo(timeline.bottom + 1),
      );

      await _afternoon(tester);

      expect(_card('last', page: 1), findsNothing);

      expect(tester.takeException(), isNull);
    },
  );

  testWidgets(
    'Multi-day task appears once in desktop week',
    (tester) async {
      await _pumpCalendar(
        tester,
        size: const Size(1440, 900),
        days: _sampleDays(mobile: false),
      );

      expect(
        find.byKey(const ValueKey('plan-long-section')),
        findsOneWidget,
      );

      expect(
        find.byKey(
          const ValueKey('plan-long-long-project'),
        ),
        findsOneWidget,
      );

      expect(_card('long-project'), findsNothing);

      await _afternoon(tester);

      expect(
        find.byKey(
          const ValueKey('plan-long-long-project'),
        ),
        findsOneWidget,
      );

      expect(
        _card('long-project', page: 1),
        findsNothing,
      );

      expect(tester.takeException(), isNull);
    },
  );

  testWidgets(
    'Multi-day task opens with original identity and date range',
    (tester) async {
      PlanEntry? selected;

      await _pumpCalendar(
        tester,
        days: [
          _day(_monday, [
            _long('project', _monday),
          ]),
        ],
        onEntry: (_, entry) {
          selected = entry;
        },
      );

      await tester.tap(
        find.byKey(
          const ValueKey('plan-long-project'),
        ),
      );

      await tester.pumpAndSettle();

      expect(selected?.id, 'project');
      expect(selected?.raw['revision'], 1);
      expect(selected?.raw['task_revision'], 1);

      expect(selected?.timeLabel, contains('2026'));
      expect(selected?.timeLabel, contains('2027'));

      expect(tester.takeException(), isNull);
    },
  );

  testWidgets(
    'Multiple long tasks expand and collapse',
    (tester) async {
      await _pumpCalendar(
        tester,
        days: [
          _day(_monday, [
            _long('a', _monday),
            _long('b', _monday),
            _long('c', _monday),
          ]),
        ],
      );

      final toggle = find.byKey(
        const ValueKey('plan-long-toggle'),
      );

      expect(toggle, findsOneWidget);

      await tester.tap(toggle);
      await tester.pumpAndSettle();

      expect(
        find.byKey(const ValueKey('plan-long-expanded')),
        findsOneWidget,
      );

      expect(
        find.byKey(const ValueKey('plan-long-b')),
        findsOneWidget,
      );

      await tester.tap(toggle);
      await tester.pumpAndSettle();

      expect(
        find.byKey(const ValueKey('plan-long-expanded')),
        findsNothing,
      );

      expect(tester.takeException(), isNull);
    },
  );

  testWidgets(
    'Long commitment section is absent on ordinary days',
    (tester) async {
      await _pumpCalendar(
        tester,
        days: [
          _day(_monday, [
            _entry('normal', 'Regular task', 540, 600),
          ]),
        ],
      );

      expect(
        find.byKey(const ValueKey('plan-long-section')),
        findsNothing,
      );

      expect(_card('normal'), findsOneWidget);

      expect(tester.takeException(), isNull);
    },
  );

  testWidgets(
    'Multi-day list exposes every commitment',
    (tester) async {
      String? selected;

      await _pumpCalendar(
        tester,
        days: [
          _day(_monday, [
            _long('a', _monday),
            _long('b', _monday),
            _long('c', _monday),
          ]),
        ],
        onEntry: (_, entry) {
          selected = entry.id;
        },
      );

      await tester.tap(
        find.byKey(const ValueKey('plan-long-list')),
      );

      await tester.pumpAndSettle();

      await tester.tap(
        find.byKey(const ValueKey('plan-long-list-c')),
      );

      await tester.pumpAndSettle();

      expect(selected, 'c');
      expect(tester.takeException(), isNull);
    },
  );

  testWidgets(
    'Task crossing noon remains selectable on both pages',
    (tester) async {
      final selected = <String>[];

      await _pumpCalendar(
        tester,
        days: [
          _day(_monday, [
            _entry('cross', 'Cross noon', 690, 780),
          ]),
        ],
        onEntry: (_, entry) {
          selected.add(entry.id);
        },
      );

      await tester.tap(_card('cross'));
      await tester.pumpAndSettle();

      await _afternoon(tester);

      await tester.tap(_card('cross', page: 1));
      await tester.pumpAndSettle();

      expect(selected, ['cross', 'cross']);

      expect(tester.takeException(), isNull);
    },
  );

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
        Size(1920, 1080),
      ]) {
        testWidgets(
          'Parallel layout ${brightness.name} '
          '${locale.languageCode} '
          '${size.width.toInt()}x${size.height.toInt()}',
          (tester) async {
            final mobile = size.width < 900;

            await _pumpCalendar(
              tester,
              days: _sampleDays(mobile: mobile),
              size: size,
              brightness: brightness,
              locale: locale,
            );

            expect(
              find.byKey(
                const ValueKey('plan-24-hour-calendar'),
              ),
              findsOneWidget,
            );

            expect(
              find.byKey(
                const ValueKey('plan-long-section'),
              ),
              findsOneWidget,
            );

            expect(_card('a'), findsOneWidget);
            expect(_card('b'), findsOneWidget);
            expect(_card('c'), findsOneWidget);

            expect(tester.takeException(), isNull);

            await _afternoon(tester);

            expect(
              _card('e', page: 1),
              findsOneWidget,
            );

            expect(
              _card('f', page: 1),
              findsOneWidget,
            );

            expect(tester.takeException(), isNull);
          },
        );
      }
    }
  }

  for (final brightness in Brightness.values) {
    for (final mobile in [true, false]) {
      for (final page in [0, 1]) {
        final platform = mobile ? 'android' : 'windows';
        final period = page == 0 ? 'morning' : 'afternoon';

        testWidgets(
          'Phase 17D golden '
          '$platform ${brightness.name} $period',
          (tester) async {
            await _pumpCalendar(
              tester,
              days: _sampleDays(mobile: mobile),
              size: mobile
                  ? const Size(390, 844)
                  : const Size(1440, 900),
              brightness: brightness,
              initialPage: page,
            );

            expect(tester.takeException(), isNull);

            await expectLater(
              find.byKey(_goldenKey),
              matchesGoldenFile(
                'goldens/phase17d/'
                '${platform}_${brightness.name}_$period.png',
              ),
            );
          },
        );
      }
    }
  }
}
