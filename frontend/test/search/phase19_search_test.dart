import 'dart:async';

import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/features/search/search_data.dart';
import 'package:finishline/features/search/workspace_search.dart';
import 'package:finishline/features/tasks/application/task_workspace_data.dart';
import 'package:finishline/features/workspace/domain/workspace_record.dart';
import 'package:finishline/l10n/generated/app_localizations.dart';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

const _boundary = ValueKey<String>(
  'phase19-boundary',
);

const _openButton = ValueKey<String>(
  'phase19-open',
);

Map<String, Object?> _hit({
  required String type,
  required String id,
  required String title,
  String preview = '',
  String? owner,
}) {
  return {
    'entity_type': type,
    'entity_id': id,
    'owner_id': owner,
    'title': title,
    'preview': preview,
    'rank': 1.0,
  };
}

class _SearchFake {
  bool available = true;

  bool fail = false;

  final calls = <Map<String, Object?>>[];

  final records = [
    _hit(
      type: 'task',
      id: 'design',
      title: 'Finalize product design',
      owner: 'launch',
    ),
    _hit(
      type: 'task',
      id: 'review',
      title: 'Design review',
      owner: 'launch',
    ),
    _hit(
      type: 'project',
      id: 'launch',
      title: 'Product launch',
      preview: 'Design and launch the product',
    ),
    _hit(
      type: 'note',
      id: 'note',
      title: 'Research findings',
      preview: 'Customer interviews',
    ),
    _hit(
      type: 'project_decision',
      id: 'decision',
      title: 'Release strategy',
      preview: 'Prepare the final release',
    ),
    _hit(
      type: 'note',
      id: 'chinese',
      title: '产品设计',
      preview: '产品设计说明',
    ),
  ];

  Future<Object?> request(
    String action,
    Map<String, Object?> parameters,
  ) async {
    if (action != 'search.query') {
      throw StateError('Unexpected native action');
    }

    calls.add(
      Map<String, Object?>.from(parameters),
    );

    if (fail) {
      throw StateError('Search unavailable');
    }

    final query = (parameters['text'] as String)
        .toLowerCase();

    final type = parameters['entity_type'];

    final offset = parameters['offset'] as int;

    final limit = parameters['limit'] as int;

    return records.where((record) {
      if (type != null &&
          type != '' &&
          record['entity_type'] != type) {
        return false;
      }

      final text = [
        record['title'],
        record['preview'],
      ].join(' ').toLowerCase();

      return text.contains(query);
    }).skip(offset).take(limit).toList();
  }

  SearchRepository get repository {
    return SearchRepository(
      request: request,
      supports: (action) {
        return available && action == 'search.query';
      },
    );
  }
}

TaskWorkspaceData _workspace() {
  return TaskWorkspaceData(
    tasks: [
      WorkspaceRecord.fromJson(
        WorkspaceKind.task,
        {
          'id': 'design',
          'revision': 1,
          'title': 'Finalize product design',
          'project_id': 'launch',
          'status': 'ready',
          'deadline': {
            'due_date': '2027-01-01',
          },
        },
      ),
      WorkspaceRecord.fromJson(
        WorkspaceKind.task,
        {
          'id': 'review',
          'revision': 1,
          'title': 'Design review',
          'project_id': 'launch',
          'status': 'ready',
          'deadline': {
            'due_date': '2027-01-05',
          },
        },
      ),
    ],
    projects: [
      WorkspaceRecord.fromJson(
        WorkspaceKind.project,
        {
          'id': 'launch',
          'revision': 1,
          'title': 'Product launch',
          'status': 'active',
        },
      ),
    ],
    captures: const [],
  );
}

class _Harness {
  final fake = _SearchFake();

  WorkspaceSearchSelection? selection;

  bool closed = false;
}

Future<void> _fonts() async {
  final inter = FontLoader('Inter')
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

  final icons = FontLoader('MaterialIcons')
    ..addFont(
      rootBundle.load(
        'fonts/MaterialIcons-Regular.otf',
      ),
    );

  await Future.wait([
    inter.load(),
    icons.load(),
  ]);
}

Future<_Harness> _open(
  WidgetTester tester, {
  Size size = const Size(390, 844),
  Brightness brightness = Brightness.light,
  Locale locale = const Locale('en'),
  double scale = 1,
  bool unavailable = false,
  bool failed = false,
}) async {
  tester.view.devicePixelRatio = 1;

  tester.view.physicalSize = size;

  addTearDown(() {
    tester.view.resetPhysicalSize();

    tester.view.resetDevicePixelRatio();

    tester.view.resetViewInsets();
  });

  final harness = _Harness();

  harness.fake.available = !unavailable;

  harness.fake.fail = failed;

  final theme = AppTheme.build(
    ThemeFamily.champagneGold,
    brightness,
  ).copyWith(
    platform: size.width >= 900
        ? TargetPlatform.windows
        : TargetPlatform.android,
  );

  await tester.pumpWidget(
    ProviderScope(
      overrides: [
        searchRepositoryProvider.overrideWithValue(
          harness.fake.repository,
        ),
        taskWorkspaceProvider.overrideWith(
          (ref) async => _workspace(),
        ),
      ],
      child: MaterialApp(
        debugShowCheckedModeBanner: false,
        theme: theme,
        darkTheme: theme,
        themeMode: brightness == Brightness.dark
            ? ThemeMode.dark
            : ThemeMode.light,
        locale: locale,
        supportedLocales:
            AppLocalizations.supportedLocales,
        localizationsDelegates:
            AppLocalizations.localizationsDelegates,
        builder: (context, child) {
          return MediaQuery(
            data: MediaQuery.of(context).copyWith(
              textScaler: TextScaler.linear(scale),
              disableAnimations: true,
            ),
            child: RepaintBoundary(
              key: _boundary,
              child: child!,
            ),
          );
        },
        home: Scaffold(
          body: Center(
            child: Builder(
              builder: (context) {
                return TextButton(
                  key: _openButton,
                  onPressed: () async {
                    harness.selection =
                        await showWorkspaceSearch(
                      context,
                    );

                    harness.closed = true;
                  },
                  child: const Text('Open'),
                );
              },
            ),
          ),
        ),
      ),
    ),
  );

  await tester.pumpAndSettle();

  await tester.tap(find.byKey(_openButton));

  await tester.pumpAndSettle();

  return harness;
}

Future<void> _query(
  WidgetTester tester,
  String value,
) async {
  await tester.enterText(
    find.byKey(WorkspaceSearchKeys.input),
    value,
  );

  await tester.pump();

  await tester.pump(
    const Duration(milliseconds: 250),
  );

  await tester.pumpAndSettle();
}

Future<void> _close(WidgetTester tester) async {
  await tester.pumpWidget(
    const SizedBox.shrink(),
  );

  await tester.pump();
}

void _clean(WidgetTester tester) {
  expect(tester.takeException(), isNull);
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  group('Phase 19 search domain', () {
    test('English query is valid', () {
      expect(
        validateSearchQuery('design'),
        isNull,
      );
    });

    test('Chinese query is valid', () {
      expect(
        validateSearchQuery('产品设计'),
        isNull,
      );
    });

    test('numeric query is valid', () {
      expect(
        validateSearchQuery('2027'),
        isNull,
      );
    });

    test('punctuation-only query is rejected', () {
      expect(
        validateSearchQuery('!!!'),
        SearchProblem.invalid,
      );
    });

    test('native character limit is enforced', () {
      final value = List.filled(201, '设').join();

      expect(
        validateSearchQuery(value),
        SearchProblem.tooLong,
      );
    });

    test('maximum accepted query is valid', () {
      final value = List.filled(200, '设').join();

      expect(
        validateSearchQuery(value),
        isNull,
      );
    });

    test('empty queries avoid native calls', () async {
      final fake = _SearchFake();

      final result = await fake.repository.search('  ');

      expect(result, isEmpty);

      expect(fake.calls, isEmpty);
    });

    test('native parameters use the correct contract', () async {
      final fake = _SearchFake();

      final results = await fake.repository.search(
        'design',
      );

      expect(results, hasLength(3));

      expect(fake.calls.single, {
        'text': 'design',
        'entity_type': '',
        'limit': 30,
        'offset': 0,
      });
    });

    test('entity filters are forwarded', () async {
      final fake = _SearchFake();

      final results = await fake.repository.search(
        'design',
        entityType: 'task',
      );

      expect(results, hasLength(2));

      expect(
        results.every((item) => item.isTask),
        isTrue,
      );
    });

    test('invalid pagination is rejected', () async {
      final fake = _SearchFake();

      await expectLater(
        fake.repository.search(
          'design',
          offset: -1,
        ),
        throwsFormatException,
      );

      await expectLater(
        fake.repository.search(
          'design',
          limit: 101,
        ),
        throwsFormatException,
      );

      expect(fake.calls, isEmpty);
    });

    test('groups preserve distinct record identities', () {
      final task = SearchHit.fromJson(
        _hit(
          type: 'task',
          id: 'same',
          title: 'Design',
        ),
      );

      final project = SearchHit.fromJson(
        _hit(
          type: 'project',
          id: 'same',
          title: 'Design',
        ),
      );

      final groups = groupSearchResults([
        project,
        task,
        task,
      ]);

      expect(groups, hasLength(2));

      expect(groups.first.type, 'task');

      expect(groups.last.type, 'project');

      expect(groups.first.items, hasLength(1));
    });

    test('unknown entity types are rejected', () {
      expect(
        () => SearchHit.fromJson(
          _hit(
            type: 'unknown',
            id: '1',
            title: 'Unknown',
          ),
        ),
        throwsFormatException,
      );
    });

    test('debouncing keeps the latest query', () async {
      final fake = _SearchFake();

      final controller = WorkspaceSearchController(
        repository: fake.repository,
        debounce: const Duration(milliseconds: 10),
      );

      addTearDown(controller.dispose);

      controller.update('d');

      controller.update('de');

      controller.update('design');

      await Future<void>.delayed(
        const Duration(milliseconds: 50),
      );

      expect(fake.calls, hasLength(1));

      expect(fake.calls.single['text'], 'design');

      expect(controller.hits, hasLength(3));
    });

    test('late responses cannot replace newer results', () async {
      final first = Completer<Object?>();

      final second = Completer<Object?>();

      final controller = WorkspaceSearchController(
        debounce: Duration.zero,
        repository: SearchRepository(
          supports: (_) => true,
          request: (action, parameters) {
            return parameters['text'] == 'first'
                ? first.future
                : second.future;
          },
        ),
      );

      addTearDown(controller.dispose);

      controller.update('first');

      await Future<void>.delayed(Duration.zero);

      controller.update('second');

      await Future<void>.delayed(Duration.zero);

      second.complete([
        _hit(
          type: 'task',
          id: 'second',
          title: 'Second',
        ),
      ]);

      await Future<void>.delayed(Duration.zero);

      first.complete([
        _hit(
          type: 'task',
          id: 'first',
          title: 'First',
        ),
      ]);

      await Future<void>.delayed(Duration.zero);

      expect(controller.query, 'second');

      expect(controller.hits.single.id, 'second');
    });

    test('pagination retrieves additional records', () async {
      final fake = _SearchFake();

      fake.records.clear();

      for (var i = 0; i < 45; i++) {
        fake.records.add(
          _hit(
            type: 'task',
            id: 'item-$i',
            title: 'Design $i',
          ),
        );
      }

      final controller = WorkspaceSearchController(
        repository: fake.repository,
        debounce: Duration.zero,
      );

      addTearDown(controller.dispose);

      controller.update('design');

      await Future<void>.delayed(
        const Duration(milliseconds: 10),
      );

      expect(controller.hits, hasLength(30));

      expect(controller.hasMore, isTrue);

      await controller.loadMore();

      expect(controller.hits, hasLength(45));

      expect(controller.hasMore, isFalse);

      expect(fake.calls.last['offset'], 30);
    });

    test('controller disposal cancels pending search', () async {
      final fake = _SearchFake();

      final controller = WorkspaceSearchController(
        repository: fake.repository,
      );

      controller.update('design');

      controller.dispose();

      await Future<void>.delayed(
        const Duration(milliseconds: 220),
      );

      expect(fake.calls, isEmpty);
    });
  });

  group('Phase 19 search interaction', () {
    testWidgets('opens without performing an empty query', (
      tester,
    ) async {
      final harness = await _open(tester);

      try {
        expect(
          find.byKey(WorkspaceSearchKeys.input),
          findsOneWidget,
        );

        expect(harness.fake.calls, isEmpty);

        expect(
          find.text('Search your workspace'),
          findsOneWidget,
        );

        _clean(tester);
      } finally {
        await _close(tester);
      }
    });

    testWidgets('displays grouped task and project results', (
      tester,
    ) async {
      await _open(tester);

      try {
        await _query(tester, 'design');

        expect(
          find.byKey(
            WorkspaceSearchKeys.group('task'),
          ),
          findsOneWidget,
        );

        expect(
          find.byKey(
            WorkspaceSearchKeys.group('project'),
          ),
          findsOneWidget,
        );

        expect(
          find.text('2 results'),
          findsOneWidget,
        );

        expect(
          find.text('1 result'),
          findsOneWidget,
        );

        expect(
          find.byType(SearchHighlightedText),
          findsNWidgets(3),
        );

        _clean(tester);
      } finally {
        await _close(tester);
      }
    });

    testWidgets('selecting a task returns its identity', (
      tester,
    ) async {
      final harness = await _open(tester);

      try {
        await _query(tester, 'design');

        final finder = find.byKey(
          const ValueKey<String>(
            'workspace-search-task:design',
          ),
        );

        await tester.ensureVisible(finder);

        await tester.tap(finder);

        await tester.pumpAndSettle();

        expect(harness.closed, isTrue);

        expect(harness.selection?.hit?.id, 'design');

        expect(harness.selection?.hit?.type, 'task');

        _clean(tester);
      } finally {
        await _close(tester);
      }
    });

    testWidgets('selecting a project returns its identity', (
      tester,
    ) async {
      final harness = await _open(tester);

      try {
        await _query(tester, 'design');

        final finder = find.byKey(
          const ValueKey<String>(
            'workspace-search-project:launch',
          ),
        );

        await tester.ensureVisible(finder);

        await tester.pumpAndSettle();

        await tester.tap(finder);

        await tester.pumpAndSettle();

        expect(harness.selection?.hit?.id, 'launch');

        expect(harness.selection?.hit?.type, 'project');

        _clean(tester);
      } finally {
        await _close(tester);
      }
    });

    testWidgets('notes are grouped separately', (
      tester,
    ) async {
      await _open(tester);

      try {
        await _query(tester, 'research');

        expect(
          find.byKey(
            WorkspaceSearchKeys.group('note'),
          ),
          findsOneWidget,
        );

        _clean(tester);
      } finally {
        await _close(tester);
      }
    });

    testWidgets('decisions are grouped separately', (
      tester,
    ) async {
      await _open(tester);

      try {
        await _query(tester, 'strategy');

        expect(
          find.byKey(
            WorkspaceSearchKeys.group(
              'project_decision',
            ),
          ),
          findsOneWidget,
        );

        _clean(tester);
      } finally {
        await _close(tester);
      }
    });

    testWidgets('clear removes the query and results', (
      tester,
    ) async {
      await _open(tester);

      try {
        await _query(tester, 'design');

        await tester.tap(
          find.byKey(WorkspaceSearchKeys.clear),
        );

        await tester.pumpAndSettle();

        expect(
          find.text('Search your workspace'),
          findsOneWidget,
        );

        expect(
          find.byType(SearchHighlightedText),
          findsNothing,
        );

        _clean(tester);
      } finally {
        await _close(tester);
      }
    });

    testWidgets('no results offers task creation', (
      tester,
    ) async {
      final harness = await _open(tester);

      try {
        await _query(tester, 'Prepare launch checklist');

        expect(
          find.text('No matching results'),
          findsOneWidget,
        );

        final create = find.byKey(
          WorkspaceSearchKeys.create,
        );

        await tester.ensureVisible(create);

        await tester.pumpAndSettle();

        await tester.tap(create);

        await tester.pumpAndSettle();

        expect(
          harness.selection?.createTitle,
          'Prepare launch checklist',
        );

        expect(harness.selection?.hit, isNull);

        expect(harness.fake.calls, hasLength(1));

        _clean(tester);
      } finally {
        await _close(tester);
      }
    });

    testWidgets('invalid query avoids native requests', (
      tester,
    ) async {
      final harness = await _open(tester);

      try {
        await _query(tester, '!!!');

        expect(harness.fake.calls, isEmpty);

        expect(
          find.text(
            'Enter at least one letter or number.',
          ),
          findsOneWidget,
        );

        _clean(tester);
      } finally {
        await _close(tester);
      }
    });

    testWidgets('unavailable search displays localized error', (
      tester,
    ) async {
      final harness = await _open(
        tester,
        unavailable: true,
      );

      try {
        await _query(tester, 'design');

        expect(harness.fake.calls, isEmpty);

        expect(
          find.text(
            'Search is currently unavailable.',
          ),
          findsOneWidget,
        );

        _clean(tester);
      } finally {
        await _close(tester);
      }
    });

    testWidgets('failed searches can be retried', (
      tester,
    ) async {
      final harness = await _open(
        tester,
        failed: true,
      );

      try {
        await _query(tester, 'design');

        expect(
          find.byKey(WorkspaceSearchKeys.retry),
          findsOneWidget,
        );

        harness.fake.fail = false;

        await tester.tap(
          find.byKey(WorkspaceSearchKeys.retry),
        );

        await tester.pumpAndSettle();

        expect(
          find.byType(SearchHighlightedText),
          findsNWidgets(3),
        );

        expect(harness.fake.calls, hasLength(2));

        _clean(tester);
      } finally {
        await _close(tester);
      }
    });

    testWidgets('keyboard navigation selects the next task', (
      tester,
    ) async {
      final harness = await _open(
        tester,
        size: const Size(1440, 900),
      );

      try {
        await _query(tester, 'design');

        await tester.sendKeyEvent(
          LogicalKeyboardKey.arrowDown,
        );

        await tester.pump();

        await tester.sendKeyEvent(
          LogicalKeyboardKey.enter,
        );

        await tester.pumpAndSettle();

        expect(harness.selection?.hit?.id, 'review');

        _clean(tester);
      } finally {
        await _close(tester);
      }
    });

    testWidgets('Escape dismisses search', (
      tester,
    ) async {
      final harness = await _open(
        tester,
        size: const Size(1440, 900),
      );

      try {
        await _query(tester, 'design');

        await tester.sendKeyEvent(
          LogicalKeyboardKey.escape,
        );

        await tester.pumpAndSettle();

        expect(harness.closed, isTrue);

        expect(harness.selection, isNull);

        _clean(tester);
      } finally {
        await _close(tester);
      }
    });

    testWidgets('Android keyboard resizing remains safe', (
      tester,
    ) async {
      await _open(tester);

      try {
        tester.view.viewInsets =
            const FakeViewPadding(
          bottom: 320,
        );

        await tester.pumpAndSettle();

        await _query(tester, 'design');

        expect(
          find.byKey(WorkspaceSearchKeys.input),
          findsOneWidget,
        );

        _clean(tester);

        tester.view.resetViewInsets();

        await tester.pumpAndSettle();

        _clean(tester);
      } finally {
        await _close(tester);
      }
    });
  });

  group('Phase 19 adaptive layouts', () {
    const sizes = [
      Size(320, 640),
      Size(360, 800),
      Size(390, 844),
      Size(412, 915),
      Size(600, 960),
      Size(768, 1024),
      Size(844, 390),
      Size(1024, 768),
      Size(1280, 720),
      Size(1366, 768),
      Size(1440, 900),
      Size(1536, 864),
      Size(1920, 1080),
    ];

    for (final brightness in Brightness.values) {
      for (final size in sizes) {
        testWidgets(
          'Search ${brightness.name} '
          '${size.width.toInt()}x${size.height.toInt()}',
          (tester) async {
            await _open(
              tester,
              size: size,
              brightness: brightness,
            );

            try {
              await _query(tester, 'design');

              final surface = find.byKey(
                WorkspaceSearchKeys.surface,
              );

              expect(surface, findsOneWidget);

              final bounds = tester.getSize(surface);

              expect(
                bounds.width,
                lessThanOrEqualTo(size.width),
              );

              expect(
                bounds.height,
                lessThanOrEqualTo(size.height),
              );

              expect(bounds.width, greaterThan(0));

              expect(bounds.height, greaterThan(0));

              _clean(tester);
            } finally {
              await _close(tester);
            }
          },
        );
      }

      for (final scale in [1.3, 1.5, 2.0]) {
        for (final size in [
          const Size(390, 844),
          const Size(1440, 900),
        ]) {
          testWidgets(
            'Search ${brightness.name} '
            '${size.width.toInt()} scale $scale',
            (tester) async {
              await _open(
                tester,
                size: size,
                brightness: brightness,
                scale: scale,
              );

              try {
                await _query(tester, 'design');

                expect(
                  find.byType(SearchHighlightedText),
                  findsNWidgets(3),
                );

                _clean(tester);
              } finally {
                await _close(tester);
              }
            },
          );
        }
      }
    }
  });

  group('Phase 19 localization', () {
    for (final brightness in Brightness.values) {
      for (final size in [
        const Size(390, 844),
        const Size(1440, 900),
      ]) {
        testWidgets(
          'Chinese ${brightness.name} '
          '${size.width.toInt()}',
          (tester) async {
            await _open(
              tester,
              size: size,
              locale: const Locale('zh'),
              brightness: brightness,
            );

            try {
              expect(
                find.text('搜索工作区'),
                findsOneWidget,
              );

              await _query(tester, '产品设计');

              expect(
                find.text('笔记'),
                findsOneWidget,
              );

              expect(
                find.text('1 个结果'),
                findsOneWidget,
              );

              expect(
                find.text('操作'),
                findsOneWidget,
              );

              _clean(tester);
            } finally {
              await _close(tester);
            }
          },
        );
      }
    }
  });

  group('Phase 19 golden', () {
    setUpAll(() async {
      await _fonts();
    });

    const platforms = {
      'android': Size(390, 844),
      'windows': Size(1440, 900),
    };

    const states = [
      'initial',
      'results',
      'empty',
    ];

    for (final platform in platforms.entries) {
      for (final brightness in Brightness.values) {
        for (final state in states) {
          testWidgets(
            '${platform.key} ${brightness.name} $state',
            (tester) async {
              await _open(
                tester,
                size: platform.value,
                brightness: brightness,
              );

              try {
                if (state == 'results') {
                  await _query(tester, 'design');
                }

                if (state == 'empty') {
                  await _query(
                    tester,
                    'Prepare launch checklist',
                  );
                }

                FocusManager.instance.primaryFocus
                    ?.unfocus();

                await tester.pumpAndSettle();

                await tester.pump(
                  const Duration(milliseconds: 500),
                );

                _clean(tester);

                final filename =
                    '${platform.key}_${brightness.name}_$state.png';

                await expectLater(
                  find.byKey(_boundary),
                  matchesGoldenFile(
                    'goldens/phase19/$filename',
                  ),
                );

                _clean(tester);
              } finally {
                await _close(tester);
              }
            },
          );
        }
      }
    }
  });
}
