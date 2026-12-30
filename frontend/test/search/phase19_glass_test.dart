import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/theme/appearance.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/design_system/tokens/geometry.dart';
import 'package:finishline/features/search/search_data.dart';
import 'package:finishline/features/search/search_glass.dart';
import 'package:finishline/features/search/search_strings.dart';
import 'package:finishline/features/search/workspace_search.dart';
import 'package:finishline/features/tasks/application/task_workspace_data.dart';
import 'package:finishline/features/workspace/domain/workspace_record.dart';
import 'package:finishline/l10n/generated/app_localizations.dart';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

const _boundary = ValueKey<String>(
  'phase19-glass-boundary',
);

const _openButton = ValueKey<String>(
  'phase19-glass-open',
);

const _android = Size(390, 844);

const _windows = Size(1440, 900);

class _SearchFake {
  final List<String> queries = [];

  Future<Object?> request(
    String action,
    Map<String, Object?> parameters,
  ) async {
    if (action != 'search.query') {
      throw StateError('Unexpected action');
    }

    final query = parameters['text'] as String;

    queries.add(query);

    if (query.toLowerCase() == 'design') {
      return [
        {
          'entity_type': 'task',
          'entity_id': 'design',
          'owner_id': 'launch',
          'title': 'Finalize product design',
          'preview': '',
          'rank': 1.0,
        },
        {
          'entity_type': 'task',
          'entity_id': 'review',
          'owner_id': 'launch',
          'title': 'Design review',
          'preview': '',
          'rank': 2.0,
        },
        {
          'entity_type': 'project',
          'entity_id': 'launch',
          'owner_id': null,
          'title': 'Product launch',
          'preview': 'Product design and launch',
          'rank': 3.0,
        },
      ];
    }

    if (query == '设计') {
      return [
        {
          'entity_type': 'task',
          'entity_id': 'chinese',
          'owner_id': null,
          'title': '完成产品设计',
          'preview': '产品设计审核',
          'rank': 1.0,
        },
      ];
    }

    return [];
  }

  SearchRepository get repository {
    return SearchRepository(
      request: request,
      supports: (action) => action == 'search.query',
    );
  }
}

TaskWorkspaceData _data() {
  return TaskWorkspaceData(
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
    tasks: [
      for (var index = 0; index < 8; index++)
        WorkspaceRecord.fromJson(
          WorkspaceKind.task,
          {
            'id': switch (index) {
              0 => 'design',
              1 => 'review',
              _ => 'task-$index',
            },
            'revision': 1,
            'title': switch (index) {
              0 => 'Finalize product design',
              1 => 'Design review',
              _ => 'Launch preparation $index',
            },
            'project_id': 'launch',
            'status': 'ready',
            'deadline': {
              'due_date': index == 0
                  ? '2027-01-01'
                  : '2027-01-05',
            },
          },
        ),
    ],
  );
}

class _WorkspaceBackground extends StatelessWidget {
  const _WorkspaceBackground();

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    final colors = theme.colorScheme;

    final desktop =
        MediaQuery.sizeOf(context).width >=
            AppBreakpoint.expanded;

    Widget panel(
      String title,
      List<String> items,
    ) {
      return DecoratedBox(
        decoration: BoxDecoration(
          borderRadius: AppRadius.panelBorder,
          color: colors.surfaceContainerLow,
          border: Border.all(
            color: colors.outlineVariant,
          ),
        ),
        child: Padding(
          padding: AppSpace.content,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                title,
                style: theme.textTheme.titleMedium,
              ),
              const SizedBox(height: AppSpace.sm),
              for (final item in items)
                Padding(
                  padding: const EdgeInsets.symmetric(
                    vertical: AppSpace.xs,
                  ),
                  child: Row(
                    children: [
                      Icon(
                        Icons.check_box_outline_blank,
                        color: colors.onSurfaceVariant,
                      ),
                      const SizedBox(width: AppSpace.sm),
                      Expanded(
                        child: Text(
                          item,
                          maxLines: 2,
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                    ],
                  ),
                ),
            ],
          ),
        ),
      );
    }

    return Scaffold(
      backgroundColor: colors.surface,
      body: SafeArea(
        child: Stack(
          children: [
            Positioned.fill(
              child: DecoratedBox(
                decoration: BoxDecoration(
                  gradient: RadialGradient(
                    center: Alignment.bottomRight,
                    radius: 1,
                    colors: [
                      colors.primary.withValues(
                        alpha: .18,
                      ),
                      colors.surface,
                    ],
                  ),
                ),
              ),
            ),
            SingleChildScrollView(
              child: Padding(
                padding: AppSpace.panel,
                child: Column(
                  crossAxisAlignment:
                      CrossAxisAlignment.stretch,
                  children: [
                    Row(
                      children: [
                        const Icon(
                          Icons.flag_rounded,
                        ),
                        const SizedBox(
                          width: AppSpace.xs,
                        ),
                        Expanded(
                          child: Text(
                            'FINISHLINE',
                            style: theme.textTheme.titleSmall,
                          ),
                        ),
                        IconButton(
                          key: _openButton,
                          onPressed: () async {
                            await showWorkspaceSearch(
                              context,
                            );
                          },
                          icon: const Icon(
                            Icons.search_rounded,
                          ),
                        ),
                        const Icon(
                          Icons.settings_outlined,
                        ),
                      ],
                    ),
                    const SizedBox(
                      height: AppSpace.xl,
                    ),
                    Text(
                      'Good afternoon.',
                      style: theme.textTheme.headlineMedium,
                    ),
                    const SizedBox(
                      height: AppSpace.xs,
                    ),
                    const Text(
                      'Make steady progress toward your goals.',
                    ),
                    const SizedBox(
                      height: AppSpace.xl,
                    ),
                    if (desktop)
                      Row(
                        crossAxisAlignment:
                            CrossAxisAlignment.start,
                        children: [
                          Expanded(
                            child: panel(
                              'Today',
                              const [
                                'Write launch announcement',
                                'Finalize product design',
                                'Sync with core team',
                                'Prepare assets',
                              ],
                            ),
                          ),
                          const SizedBox(
                            width: AppSpace.md,
                          ),
                          Expanded(
                            child: panel(
                              'Active projects',
                              const [
                                'Product launch',
                                'Home office setup',
                                'Fitness routine',
                                'Client portal',
                              ],
                            ),
                          ),
                        ],
                      )
                    else
                      panel(
                        'Today',
                        const [
                          'Write launch announcement',
                          'Finalize product design',
                          'Sync with core team',
                        ],
                      ),
                    const SizedBox(
                      height: AppSpace.md,
                    ),
                    panel(
                      'This week',
                      const [
                        'Design review',
                        'Build beta version',
                        'Update project plan',
                        'Follow up with partners',
                        'Prepare launch checklist',
                        'Review release assets',
                      ],
                    ),
                    const SizedBox(
                      height: AppSpace.md,
                    ),
                    panel(
                      'Focus',
                      const [
                        'Deep work',
                        'Product launch',
                      ],
                    ),
                  ],
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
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

Future<_SearchFake> _open(
  WidgetTester tester, {
  Size size = _android,
  Brightness brightness = Brightness.light,
  Locale locale = const Locale('en'),
  double scale = 1,
  bool reduced = false,
  TargetPlatform? platform,
}) async {
  tester.view.devicePixelRatio = 1;

  tester.view.physicalSize = size;

  addTearDown(() {
    tester.view.resetPhysicalSize();

    tester.view.resetDevicePixelRatio();

    tester.view.resetViewInsets();
  });

  final fake = _SearchFake();

  final theme = AppTheme.build(
    ThemeFamily.champagneGold,
    brightness,
  ).copyWith(
    platform: platform ??
        (size.width >= 900
            ? TargetPlatform.windows
            : TargetPlatform.android),
  );

  await tester.pumpWidget(
    ProviderScope(
      overrides: [
        searchRepositoryProvider.overrideWithValue(
          fake.repository,
        ),
        taskWorkspaceProvider.overrideWith(
          (ref) async => _data(),
        ),
      ],
      child: AppearanceHost(
        initial: AppearanceSettings(
          reduceTransparency: reduced,
        ),
        builder: (context, settings) {
          return MaterialApp(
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
            home: const _WorkspaceBackground(),
          );
        },
      ),
    ),
  );

  await tester.pumpAndSettle();

  await tester.tap(
    find.byKey(_openButton),
  );

  await tester.pumpAndSettle();

  return fake;
}

Future<void> _query(
  WidgetTester tester,
  String text,
) async {
  await tester.enterText(
    find.byKey(WorkspaceSearchKeys.input),
    text,
  );

  await tester.pump();

  await tester.pump(
    const Duration(milliseconds: 250),
  );

  await tester.pumpAndSettle();
}

Future<void> _close(
  WidgetTester tester,
) async {
  await tester.pumpWidget(
    const SizedBox.shrink(),
  );

  await tester.pump();
}

Finder _glass(SearchGlassRole role) {
  return find.byWidgetPredicate(
    (widget) =>
        widget is SearchGlass &&
        widget.role == role,
  );
}

Finder _insideSearch(Finder matching) {
  return find.descendant(
    of: find.byType(WorkspaceSearch),
    matching: matching,
  );
}

void _clean(WidgetTester tester) {
  expect(tester.takeException(), isNull);
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  group('Phase 19 glass structure', () {
    for (final brightness in Brightness.values) {
      for (final size in [_android, _windows]) {
        testWidgets(
          'Glass ${brightness.name} '
          '${size.width.toInt()}',
          (tester) async {
            await _open(
              tester,
              size: size,
              brightness: brightness,
            );

            try {
              expect(
                _glass(SearchGlassRole.palette),
                findsOneWidget,
              );

              expect(
                _glass(SearchGlassRole.input),
                findsOneWidget,
              );

              final filters = _insideSearch(
                find.byType(BackdropFilter),
              );

              expect(filters, findsOneWidget);

              final filter = tester.widget<BackdropFilter>(
                filters,
              );

              expect(filter.enabled, isTrue);

              await _query(tester, 'design');

              expect(
                _glass(SearchGlassRole.selection),
                findsOneWidget,
              );

              expect(
                _insideSearch(
                  find.byType(BackdropFilter),
                ),
                findsOneWidget,
              );

              _clean(tester);
            } finally {
              await _close(tester);
            }
          },
        );

        testWidgets(
          'Reduced transparency ${brightness.name} '
          '${size.width.toInt()}',
          (tester) async {
            await _open(
              tester,
              size: size,
              brightness: brightness,
              reduced: true,
            );

            try {
              final context = tester.element(
                find.byType(WorkspaceSearch),
              );

              final style = SearchGlassStyle.resolve(
                context,
                SearchGlassRole.palette,
              );

              expect(style.reduced, isTrue);

              expect(style.blur, 0);

              expect(style.primary.a, 1);

              final filter = tester.widget<BackdropFilter>(
                _insideSearch(
                  find.byType(BackdropFilter),
                ),
              );

              expect(filter.enabled, isFalse);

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

    testWidgets(
      'Glass palette has translucent layers',
      (tester) async {
        await _open(
          tester,
          size: _windows,
          brightness: Brightness.dark,
        );

        try {
          final context = tester.element(
            find.byType(WorkspaceSearch),
          );

          final style = SearchGlassStyle.resolve(
            context,
            SearchGlassRole.palette,
          );

          expect(style.primary.a, lessThan(1));

          expect(style.secondary.a, lessThan(1));

          expect(style.blur, greaterThan(0));

          expect(style.reflection.a, greaterThan(0));

          expect(style.edge.a, greaterThan(0));

          _clean(tester);
        } finally {
          await _close(tester);
        }
      },
    );

    testWidgets(
      'Desktop glass remains centered',
      (tester) async {
        await _open(
          tester,
          size: _windows,
        );

        try {
          await _query(tester, 'design');

          final bounds = tester.getRect(
            find.byKey(WorkspaceSearchKeys.surface),
          );

          expect(
            bounds.center.dx,
            closeTo(_windows.width / 2, 2),
          );

          expect(
            bounds.center.dy,
            closeTo(_windows.height / 2, 2),
          );

          expect(
            bounds.width,
            lessThan(_windows.width),
          );

          _clean(tester);
        } finally {
          await _close(tester);
        }
      },
    );

    testWidgets(
      'Android glass displays the drag handle',
      (tester) async {
        await _open(tester);

        try {
          expect(
            find.byKey(WorkspaceSearchKeys.handle),
            findsOneWidget,
          );

          _clean(tester);
        } finally {
          await _close(tester);
        }
      },
    );

    testWidgets(
      'Desktop hides the mobile drag handle',
      (tester) async {
        await _open(
          tester,
          size: _windows,
        );

        try {
          expect(
            find.byKey(WorkspaceSearchKeys.handle),
            findsNothing,
          );

          _clean(tester);
        } finally {
          await _close(tester);
        }
      },
    );
  });

  group('Phase 19 ARB localization', () {
    for (final locale in [
      const Locale('en'),
      const Locale('zh'),
    ]) {
      for (final brightness in Brightness.values) {
        testWidgets(
          '${locale.languageCode} '
          '${brightness.name} generated localization',
          (tester) async {
            await _open(
              tester,
              locale: locale,
              brightness: brightness,
            );

            try {
              final context = tester.element(
                find.byType(WorkspaceSearch),
              );

              final strings = SearchStrings.of(
                context,
              );

              final generated = AppLocalizations.of(
                context,
              );

              expect(
                strings.hint,
                generated.globalSearchHint,
              );

              expect(
                strings.results(2),
                generated.globalSearchResults(2),
              );

              expect(
                strings.createTask('Design'),
                generated.globalSearchCreateTask(
                  'Design',
                ),
              );

              expect(
                strings.shortcut,
                generated.globalSearchShortcut,
              );

              expect(
                strings.tasks,
                generated.tasks,
              );

              expect(
                _insideSearch(
                  find.text(generated.globalSearchTitle),
                ),
                findsOneWidget,
              );

              await _query(
                tester,
                locale.languageCode == 'zh'
                    ? '设计'
                    : 'design',
              );

              expect(
                _insideSearch(
                  find.text(
                    generated.globalSearchAction,
                  ),
                ),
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

    testWidgets(
      'English ARB pluralization',
      (tester) async {
        await _open(tester);

        try {
          final context = tester.element(
            find.byType(WorkspaceSearch),
          );

          final strings = SearchStrings.of(context);

          expect(strings.results(1), '1 result');

          expect(strings.results(2), '2 results');

          expect(strings.taskCount(1), '1 task');

          expect(strings.taskCount(8), '8 tasks');

          _clean(tester);
        } finally {
          await _close(tester);
        }
      },
    );

    testWidgets(
      'Chinese ARB pluralization',
      (tester) async {
        await _open(
          tester,
          locale: const Locale('zh'),
        );

        try {
          final context = tester.element(
            find.byType(WorkspaceSearch),
          );

          final strings = SearchStrings.of(context);

          expect(strings.results(1), '1 个结果');

          expect(strings.results(2), '2 个结果');

          expect(strings.taskCount(8), '8 个任务');

          _clean(tester);
        } finally {
          await _close(tester);
        }
      },
    );
  });

  group('Phase 19 glass adaptive sizing', () {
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
          'Glass ${brightness.name} '
          '${size.width.toInt()}x${size.height.toInt()}',
          (tester) async {
            await _open(
              tester,
              size: size,
              brightness: brightness,
            );

            try {
              await _query(tester, 'design');

              final rect = tester.getRect(
                find.byKey(
                  WorkspaceSearchKeys.surface,
                ),
              );

              expect(rect.width, greaterThan(0));

              expect(rect.height, greaterThan(0));

              expect(
                rect.width,
                lessThanOrEqualTo(size.width),
              );

              expect(
                rect.height,
                lessThanOrEqualTo(size.height),
              );

              expect(
                rect.left,
                greaterThanOrEqualTo(0),
              );

              expect(
                rect.top,
                greaterThanOrEqualTo(0),
              );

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

      for (final scale in [1.3, 1.5, 2.0]) {
        for (final size in [_android, _windows]) {
          testWidgets(
            'Glass ${brightness.name} '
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
                  find.byKey(WorkspaceSearchKeys.input),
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
            },
          );
        }
      }
    }

    testWidgets(
      'Search remains visible above Android keyboard',
      (tester) async {
        await _open(tester);

        try {
          tester.view.viewInsets =
              const FakeViewPadding(
            bottom: 320,
          );

          await tester.pumpAndSettle();

          await _query(tester, 'design');

          final input = tester.getRect(
            find.byKey(
              WorkspaceSearchKeys.input,
            ),
          );

          expect(
            input.bottom,
            lessThanOrEqualTo(
              _android.height - 320,
            ),
          );

          _clean(tester);

          tester.view.resetViewInsets();

          await tester.pumpAndSettle();

          _clean(tester);
        } finally {
          await _close(tester);
        }
      },
    );

    testWidgets(
      'Window resize preserves query and native results',
      (tester) async {
        final fake = await _open(
          tester,
          size: _windows,
        );

        try {
          await _query(tester, 'design');

          tester.view.physicalSize = const Size(
            1024,
            768,
          );

          await tester.pumpAndSettle();

          expect(
            find.byType(SearchHighlightedText),
            findsNWidgets(3),
          );

          expect(fake.queries, hasLength(1));

          tester.view.physicalSize = const Size(
            1920,
            1080,
          );

          await tester.pumpAndSettle();

          expect(
            find.byType(SearchHighlightedText),
            findsNWidgets(3),
          );

          expect(fake.queries, hasLength(1));

          _clean(tester);
        } finally {
          await _close(tester);
        }
      },
    );
  });

  group('Phase 19 glass golden', () {
    setUpAll(() async {
      await _fonts();
    });

    const platforms = {
      'android': _android,
      'windows': _windows,
    };

    const states = [
      'initial',
      'results',
      'empty',
      'reduced',
    ];

    for (final platform in platforms.entries) {
      for (final brightness in Brightness.values) {
        for (final state in states) {
          testWidgets(
            '${platform.key} '
            '${brightness.name} $state',
            (tester) async {
              await _open(
                tester,
                size: platform.value,
                brightness: brightness,
                reduced: state == 'reduced',
              );

              try {
                if (state == 'results' ||
                    state == 'reduced') {
                  await _query(
                    tester,
                    'design',
                  );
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
                    'goldens/phase19_glass/$filename',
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
