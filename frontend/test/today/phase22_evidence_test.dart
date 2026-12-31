import 'dart:ui' as ui;

import 'package:finishline/design_system/adaptive/adaptive_design_host.dart';
import 'package:finishline/design_system/localization/localization_extension.dart';
import 'package:finishline/design_system/surfaces/electric_border.dart';
import 'package:finishline/design_system/surfaces/glass_surface.dart';
import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/theme/appearance.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/design_system/tokens/typography.dart';
import 'package:finishline/features/execution/application/execution_repository.dart';
import 'package:finishline/features/today/application/today_repository.dart';
import 'package:finishline/features/today/domain/overview_data.dart';
import 'package:finishline/features/today/presentation/overview_components.dart';
import 'package:finishline/features/today/presentation/today_screen.dart';
import 'package:finishline/features/workspace/application/workspace_repository.dart';
import 'package:finishline/features/workspace/domain/workspace_record.dart';
import 'package:finishline/l10n/generated/app_localizations.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';

import '../support/today_fixtures.dart';

const windows = Size(1440, 900);
const android = Size(390, 844);

class _Tasks implements WorkspaceRepository {
  _Tasks(this.partial);

  final bool partial;

  @override
  bool supports(String action) => action == 'task.list';

  @override
  Future<WorkspacePage> list(
    WorkspaceLocation location, {
    int page = 0,
    bool includeArchived = false,
    String? taskStatus,
  }) async {
    return WorkspacePage(
      hasMore: false,
      records: [
        for (var i = 0; i < (partial ? 1 : 4); i++)
          WorkspaceRecord.fromJson(
            WorkspaceKind.task,
            {
              ...todayTaskFixture(),
              'id': i == 0 ? todayTaskId : 'task-$i',
              'title': 'Deadline $i',
              'deadline': {
                'due_date': '2026-12-23',
              },
            },
          ),
      ],
    );
  }

  @override
  dynamic noSuchMethod(Invocation invocation) {
    return super.noSuchMethod(invocation);
  }
}

Future<void> frames(WidgetTester t) async {
  for (var i = 0; i < 8; i++) {
    await t.pump(
      const Duration(milliseconds: 100),
    );
  }

  expect(t.takeException(), isNull);
}

Future<void> mount(
  WidgetTester t, {
  Size size = windows,
  Brightness brightness = Brightness.dark,
  EvidenceSection section = EvidenceSection.overview,
  String language = 'en',
  double scale = 1,
  bool reduced = false,
  bool partial = false,
  bool history = true,
  bool summary = false,
  TodayRepository? repository,
}) async {
  t.view.devicePixelRatio = 1;
  t.view.physicalSize = size;

  addTearDown(t.view.resetDevicePixelRatio);
  addTearDown(t.view.resetPhysicalSize);

  final controller = AppearanceController(
    initial: AppearanceSettings(
      mode: brightness == Brightness.dark
          ? ThemeMode.dark
          : ThemeMode.light,
      motion: MotionPreference.off,
      reduceTransparency: reduced,
      compactDensity: reduced,
    ),
  );

  addTearDown(controller.dispose);

  final repo = repository ?? fakeTodayRepository();

  final exec = ExecutionRepository(
    supports: (action) =>
        action == 'execution.insights' ||
        (history && action == 'focus.list'),
    request: (action, parameters) async {
      if (action == 'execution.insights') {
        return {
          'Total': {
            'ObservedFocusMillis': 900000,
          },
        };
      }

      if (action != 'focus.list') {
        throw StateError(action);
      }

      return [
        {
          'id': 'session1',
          'task_id': todayTaskId,
          'status': 'ended',
          'revision': 1,
          'active_ms': 900000,
          'started_at': '2026-12-22T08:00:00Z',
          'observed_at': '2026-12-22T08:15:00Z',
          'ended_at': '2026-12-22T08:15:00Z',
        },
      ];
    },
  );

  Widget home = TodayScreen(
    initial: section,
  );

  if (summary) {
    final data = OverviewData.compose(
      snapshot: await repo.load(),
      day: OverviewDay.from(
        todayFixtureTime,
        'UTC',
      ),
      records: const [],
      tasksComplete: true,
      focusMinutes: 15,
    );

    home = Scaffold(
      body: Builder(
        builder: (context) {
          void open(EvidenceSection target) {
            Navigator.of(context).push<void>(
              MaterialPageRoute<void>(
                builder: (_) => TodayScreen(
                  initial: target,
                ),
              ),
            );
          }

          return OverviewSummary(
            data: data,
            onEvidence: () => open(
              EvidenceSection.overview,
            ),
            onCompleted: () => open(
              EvidenceSection.completed,
            ),
            onDue: () => open(
              EvidenceSection.due,
            ),
            onHistory: () => open(
              EvidenceSection.focus,
            ),
          );
        },
      ),
    );
  }

  await t.pumpWidget(
    ProviderScope(
      overrides: [
        todayRepositoryProvider.overrideWithValue(
          repo,
        ),
        workspaceRepositoryProvider.overrideWithValue(
          _Tasks(partial),
        ),
        executionRepositoryProvider.overrideWithValue(
          exec,
        ),
      ],
      child: AppearanceScope(
        controller: controller,
        child: MaterialApp(
          debugShowCheckedModeBanner: false,
          locale: Locale(language),
          localizationsDelegates:
              AppLocalizations.localizationsDelegates,
          supportedLocales:
              AppLocalizations.supportedLocales,
          theme: AppTheme.build(
            ThemeFamily.champagneGold,
            brightness,
          ).copyWith(
            platform: size.width >= 1024
                ? TargetPlatform.windows
                : TargetPlatform.android,
          ),
          themeAnimationDuration: Duration.zero,
          builder: (context, child) {
            return MediaQuery(
              data: MediaQuery.of(context).copyWith(
                textScaler: TextScaler.linear(scale),
              ),
              child: AdaptiveDesignHost(
                child: RepaintBoundary(
                  key: const ValueKey(
                    'phase22-boundary',
                  ),
                  child: child!,
                ),
              ),
            );
          },
          home: home,
        ),
      ),
    ),
  );

  await frames(t);
}

Future<void> tap(
  WidgetTester t,
  Finder finder,
) async {
  expect(finder, findsOneWidget);

  await Scrollable.ensureVisible(
    t.element(finder),
    alignment: 0.5,
  );

  await frames(t);

  await t.tap(finder);

  await frames(t);
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  setUpAll(() async {
    await initializeDateFormatting();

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
  });

  for (final brightness in Brightness.values) {
    for (final size in [windows, android]) {
      testWidgets(
        'Phase 22 metric navigation $brightness $size',
        (t) async {
          await mount(
            t,
            size: size,
            brightness: brightness,
            summary: true,
          );

          final context = t.element(
            find.byType(OverviewSummary),
          );

          final l = context.l10n;

          final dark = brightness == Brightness.dark;

          final labels = {
            EvidenceSection.completed: dark
                ? l.completed
                : l.overviewCompletedLabel,
            EvidenceSection.due: dark
                ? l.overviewDueSoon
                : l.overviewDueSoonLabel,
            EvidenceSection.focus: dark
                ? l.overviewFocusTime
                : l.overviewFocusLabel,
          };

          for (final entry in labels.entries) {
            await tap(
              t,
              find.textContaining(entry.value),
            );

            expect(
              find.byKey(
                ValueKey(
                  'evidence-primary-${entry.key.name}',
                ),
              ),
              findsOneWidget,
            );

            await tap(
              t,
              find.byTooltip(l.back),
            );
          }
        },
      );

      for (final section in EvidenceSection.values) {
        final platform = size == windows
            ? 'windows'
            : 'android';

        final name =
            '${platform}_${brightness.name}_${section.name}';

        testWidgets(
          'Phase 22 golden $name',
          (t) async {
            await mount(
              t,
              size: size,
              brightness: brightness,
              section: section,
            );

            expect(
              find.byKey(
                ValueKey(
                  'evidence-primary-${section.name}',
                ),
              ),
              findsOneWidget,
            );

            await expectLater(
              find.byKey(
                const ValueKey('phase22-boundary'),
              ),
              matchesGoldenFile(
                'goldens/phase22/$name.png',
              ),
            );
          },
        );
      }
    }
  }

  testWidgets(
    'Phase 22 due list includes tasks beyond priority cap',
    (t) async {
      await mount(
        t,
        section: EvidenceSection.due,
      );

      for (var i = 0; i < 4; i++) {
        expect(
          find.text('Deadline $i'),
          findsOneWidget,
        );
      }
    },
  );

  testWidgets(
    'Phase 22 incomplete task read is marked',
    (t) async {
      await mount(
        t,
        section: EvidenceSection.due,
        partial: true,
      );

      final l = t.element(
        find.byType(TodayScreen),
      ).l10n;

      expect(
        find.text(l.overviewPartialTasks),
        findsOneWidget,
      );

      expect(
        find.text(l.evNoDue),
        findsNothing,
      );
    },
  );

  testWidgets(
    'Phase 22 focus history opens the session task',
    (t) async {
      await mount(
        t,
        section: EvidenceSection.focus,
      );

      final l = t.element(
        find.byType(TodayScreen),
      ).l10n;

      await tap(
        t,
        find.byKey(
          const ValueKey('session-session1'),
        ),
      );

      expect(
        find.text(l.evLikely),
        findsOneWidget,
      );

      await tap(
        t,
        find.byTooltip(l.evClose),
      );

      expect(
        find.text(l.evLikely),
        findsNothing,
      );
    },
  );

  testWidgets(
    'Phase 22 missing history capability does not mean zero sessions',
    (t) async {
      await mount(
        t,
        section: EvidenceSection.focus,
        history: false,
      );

      final l = t.element(
        find.byType(TodayScreen),
      ).l10n;

      expect(
        find.text(l.evUnavailable),
        findsOneWidget,
      );

      expect(
        find.text(l.evNoHistory),
        findsNothing,
      );
    },
  );

  testWidgets(
    'Phase 22 why opens project and a read-only preview',
    (t) async {
      final calls = <String>[];

      final repo = TodayRepository(
        supports: (_) => true,
        clock: () => todayFixtureTime,
        read: (action, params) async {
          calls.add(action);

          return switch (action) {
            'dashboard.get' => todayDashboardFixture(),
            'goal.list' || 'commitment.list' => <Object?>[],
            'graph.get' => {
                'project_id': todayProjectId,
                'graph_revision': 4,
                'project': {
                  'id': todayProjectId,
                  'title': 'Product launch',
                },
                'tasks': [
                  todayTaskFixture(),
                ],
              },
            'project.next_action' => {
                'project_id': todayProjectId,
                'graph_revision': 4,
                'read_only': true,
                'ranked': <Object?>[],
                'excluded': <Object?>[],
              },
            'project.get' => {
                'id': todayProjectId,
                'timezone': 'Asia/Tokyo',
              },
            'schedule.preview' => {
                'project_id': todayProjectId,
                'graph_revision': 4,
                'read_only': true,
                'decisions': <Object?>[],
                'feasibility': {
                  'working_ms': 3600000,
                  'available_ms': 3600000,
                  'calendar_busy_ms': 0,
                  'work_ms': 0,
                  'preparation_ms': 0,
                  'recovery_ms': 0,
                  'remaining_ms': 3600000,
                  'scheduled': 0,
                  'zero_duration': 0,
                  'excluded': 0,
                  'unscheduled': 0,
                  'findings': <Object?>[],
                },
              },
            _ => throw StateError(action),
          };
        },
      );

      await mount(
        t,
        repository: repo,
      );

      final l = t.element(
        find.byType(TodayScreen),
      ).l10n;

      await tap(
        t,
        find.byKey(
          const ValueKey('evidence-why'),
        ),
      );

      expect(
        find.text(l.evProject),
        findsOneWidget,
      );

      await tap(
        t,
        find.text(l.evPreview),
      );

      expect(
        find.text(l.evReadOnly),
        findsOneWidget,
      );

      expect(
        find.text('Asia/Tokyo'),
        findsOneWidget,
      );

      expect(
        calls.where(
          (action) => action.startsWith('schedule.'),
        ),
        ['schedule.preview'],
      );
    },
  );

  testWidgets(
    'Phase 22 goal inspector uses stored metrics',
    (t) async {
      await mount(t);

      final l = t.element(
        find.byType(TodayScreen),
      ).l10n;

      await tap(
        t,
        find.byKey(
          const PageStorageKey<String>(
            'today-goals-disclosure',
          ),
        ),
      );

      await tap(
        t,
        find.text('Complete launch preparation'),
      );

      expect(
        find.text(l.evSuccess),
        findsOneWidget,
      );

      expect(
        find.text('Verified deliverables'),
        findsWidgets,
      );

      expect(
        find.byTooltip(l.evClose),
        findsOneWidget,
      );
    },
  );

  testWidgets(
    'Phase 22 electric hover and task inspector',
    (t) async {
      await mount(t);

      final l = t.element(
        find.byType(TodayScreen),
      ).l10n;

      final review = find.byKey(
        const ValueKey('evidence-review'),
      );

      expect(
        t.widget<ElectricBorder>(review).enabled,
        isTrue,
      );

      expect(
        find.byType(GlassSurface),
        findsWidgets,
      );

      final mouse = await t.createGesture(
        kind: ui.PointerDeviceKind.mouse,
      );

      await mouse.addPointer();

      try {
        await mouse.moveTo(
          t.getCenter(review),
        );

        await frames(t);

        expect(
          find.descendant(
            of: review,
            matching: find.byKey(
              const ValueKey('electric-border-painter'),
            ),
          ),
          findsOneWidget,
        );
      } finally {
        await mouse.removePointer();
      }

      await tap(t, review);

      expect(
        find.text(l.taskDetails),
        findsOneWidget,
      );
    },
  );

  testWidgets(
    'Phase 22 refresh failure keeps the previous snapshot',
    (t) async {
      var fail = false;

      await mount(
        t,
        repository: fakeTodayRepository(
          shouldFail: (action) =>
              fail && action == 'dashboard.get',
        ),
      );

      final l = t.element(
        find.byType(TodayScreen),
      ).l10n;

      fail = true;

      await tap(
        t,
        find.byTooltip(l.refreshOverview),
      );

      expect(
        find.text(l.overviewPreviousEvidence),
        findsOneWidget,
      );

      expect(
        find.byKey(
          const ValueKey('evidence-review'),
        ),
        findsOneWidget,
      );
    },
  );

  testWidgets(
    'Phase 22 project expands and capacity stays unknown',
    (t) async {
      await mount(
        t,
        repository: fakeTodayRepository(
          configured: false,
        ),
      );

      final l = t.element(
        find.byType(TodayScreen),
      ).l10n;

      await tap(
        t,
        find.byKey(
          const PageStorageKey<String>(
            'health-$todayProjectId',
          ),
        ),
      );

      expect(
        find.text(l.evPreview),
        findsOneWidget,
      );

      await tap(
        t,
        find.byKey(
          const PageStorageKey<String>(
            'today-capacity-disclosure',
          ),
        ),
      );

      expect(
        find.textContaining(l.evUnconfigured),
        findsWidgets,
      );
    },
  );

  for (final size in const [
    Size(320, 568),
    Size(844, 390),
    Size(1024, 768),
    windows,
  ]) {
    testWidgets(
      'Phase 22 Chinese scaled compact $size',
      (t) async {
        await mount(
          t,
          size: size,
          language: 'zh',
          scale: 2,
          reduced: true,
        );

        final l = t.element(
          find.byType(TodayScreen),
        ).l10n;

        expect(
          find.text(l.overviewOpenEvidence),
          findsWidgets,
        );

        expect(
          find.text('依据与诊断'),
          findsWidgets,
        );

        await tap(
          t,
          find.byKey(
            const ValueKey('evidence-review'),
          ),
        );

        expect(
          find.text(l.taskDetails),
          findsOneWidget,
        );

        expect(
          find.text('任务详情'),
          findsOneWidget,
        );

        expect(
          find.text('Task details'),
          findsNothing,
        );
      },
    );
  }
}
