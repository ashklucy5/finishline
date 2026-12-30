import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/features/execution/application/execution_repository.dart';
import 'package:finishline/features/execution/application/focus_controller.dart';
import 'package:finishline/features/execution/domain/execution_data.dart';
import 'package:finishline/features/execution/presentation/focus_screen.dart';
import 'package:finishline/features/execution/presentation/focus_timer.dart';
import 'package:finishline/features/tasks/application/task_workspace_data.dart';
import 'package:finishline/features/workspace/domain/workspace_record.dart';
import 'package:finishline/l10n/generated/app_localizations.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

const _boundary = ValueKey<String>('phase18-focus-boundary');

const _primary = ValueKey<String>('focus-primary');

const _stop = ValueKey<String>('focus-stop');

const _more = ValueKey<String>('focus-more');

const _project = ValueKey<String>('focus-project');

const _upcoming = ValueKey<String>('focus-upcoming');

const _duration = ValueKey<String>('focus-duration');

const _androidSize = Size(390, 844);

const _windowsSize = Size(1440, 900);

const _taskTitle = 'Finalize product design';

const _nextTaskTitle = 'Prepare launch assets';

const _projectTitle = 'Product launch';

const _longTaskTitle =
    'Finalize the complete product design and prepare all '
    'responsive layouts, accessibility requirements, '
    'localization resources and implementation handoff assets '
    'for the upcoming product release';

/// Golden screenshots must never depend on real elapsed wall time.
///
/// The production controller continues to manage session state,
/// ownership, lifecycle and native transitions.
///
/// Only the displayed effort is frozen for screenshot comparisons.
class _GoldenFocusController extends FocusController {
  _GoldenFocusController({
    required super.repository,
  });

  @override
  Duration get displayedEffort {
    final current = session;

    if (current == null) {
      return Duration.zero;
    }

    return current.displayEffort(
      sinceObservation: Duration.zero,
      foreground: foreground,
      ownsLease: ownsLease,
    );
  }
}

class _FocusFake {
  _FocusFake({
    this.empty = false,
    this.longTitle = false,
    this.foreign = false,
  }) {
    if (foreign) {
      current = _session(
        status: 'running',
        revision: 1,
        activeMillis: 22000,
        includeToken: false,
      );
    }
  }

  final bool empty;

  final bool longTitle;

  final bool foreign;

  final List<String> calls = [];

  final List<ExecutionMap> startRequests = [];

  final List<ExecutionMap> changeRequests = [];

  final List<ExecutionMap> completedSessions = [];

  ExecutionMap? current;

  bool failStart = false;

  bool failChange = false;

  bool failList = false;

  int _sessionSequence = 0;

  String get title {
    return longTitle ? _longTaskTitle : _taskTitle;
  }

  ExecutionMap get designTask {
    return {
      'id': 'design',
      'revision': 1,
      'title': title,
      'status': 'in_progress',
      'project_id': 'launch',
      'priority': 5,
      'estimate': {
        'minimum_minutes': 20,
        'likely_minutes': 25,
        'maximum_minutes': 40,
      },
      'created_at': '2026-12-28T08:00:00Z',
      'updated_at': '2026-12-28T08:00:00Z',
      'archived_at': null,
      'deleted_at': null,
    };
  }

  ExecutionMap get assetsTask {
    return {
      'id': 'assets',
      'revision': 1,
      'title': _nextTaskTitle,
      'status': 'ready',
      'project_id': 'launch',
      'priority': 3,
      'estimate': {
        'minimum_minutes': 30,
        'likely_minutes': 45,
        'maximum_minutes': 60,
      },
      'created_at': '2026-12-28T08:00:00Z',
      'updated_at': '2026-12-28T08:00:00Z',
      'archived_at': null,
      'deleted_at': null,
    };
  }

  ExecutionMap get project {
    return {
      'id': 'launch',
      'revision': 1,
      'title': _projectTitle,
      'status': 'active',
      'created_at': '2026-12-28T08:00:00Z',
      'updated_at': '2026-12-28T08:00:00Z',
      'archived_at': null,
      'deleted_at': null,
    };
  }

  TaskWorkspaceData workspace() {
    return TaskWorkspaceData(
      tasks: [
        if (!empty) ...[
          WorkspaceRecord.fromJson(
            WorkspaceKind.task,
            designTask,
          ),
          WorkspaceRecord.fromJson(
            WorkspaceKind.task,
            assetsTask,
          ),
        ],
      ],
      projects: [
        if (!empty)
          WorkspaceRecord.fromJson(
            WorkspaceKind.project,
            project,
          ),
      ],
      captures: const [],
    );
  }

  bool supports(String action) {
    return const {
      'focus.list',
      'focus.get',
      'focus.start',
      'focus.change',
      'task.get',
      'task.list',
    }.contains(action);
  }

  ExecutionMap _session({
    required String status,
    required int revision,
    required int activeMillis,
    required bool includeToken,
    String taskId = 'design',
    String id = 'session-18',
    int? plannedMinutes = 25,
  }) {
    final active = status == 'running' || status == 'paused';

    return {
      'id': id,
      'task_id': taskId,
      'commitment_id': null,
      'planned_minutes': plannedMinutes,
      'status': status,
      'revision': revision,
      'active_ms': activeMillis,
      'started_at': '2026-12-28T09:00:00Z',
      'observed_at': '2026-12-28T09:00:22Z',
      'lease_expires': active
          ? '2026-12-28T09:02:22Z'
          : null,
      'ended_at': active
          ? null
          : '2026-12-28T09:00:22Z',
      if (includeToken && active)
        'lease_token': 'phase18-lease',
    };
  }

  ExecutionMap _publicSession(ExecutionMap session) {
    return Map<String, Object?>.from(session)
      ..remove('lease_token');
  }

  Future<Object?> request(
    String action,
    ExecutionMap parameters,
  ) async {
    calls.add(action);

    switch (action) {
      case 'focus.list':
        if (failList) {
          throw StateError('Focus history unavailable');
        }

        final taskId = parameters['task_id'];

        final records = <ExecutionMap>[
          if (current != null) _publicSession(current!),
          ...completedSessions.map(_publicSession),
        ];

        return records.where((record) {
          return taskId == null ||
              record['task_id'] == taskId;
        }).toList(growable: false);

      case 'focus.get':
        final id = parameters['id'];

        if (current != null && current!['id'] == id) {
          return _publicSession(current!);
        }

        final matches = completedSessions.where(
          (record) => record['id'] == id,
        );

        if (matches.isNotEmpty) {
          return _publicSession(matches.first);
        }

        throw StateError('Unknown focus session');

      case 'task.get':
        final id = parameters['id'];

        if (!empty && id == 'design') {
          return designTask;
        }

        if (!empty && id == 'assets') {
          return assetsTask;
        }

        throw StateError('Unknown task');

      case 'task.list':
        if (empty) {
          return <ExecutionMap>[];
        }

        final status = parameters['status'];

        return [
          for (final task in [designTask, assetsTask])
            if (status == null || task['status'] == status)
              task,
        ];

      case 'focus.start':
        startRequests.add(
          Map<String, Object?>.from(parameters),
        );

        if (failStart) {
          throw StateError('Focus start failed');
        }

        if (current != null) {
          throw StateError('A focus session is already active');
        }

        final taskId = parameters['task_id'];

        if (taskId != 'design' && taskId != 'assets') {
          throw StateError('Invalid task');
        }

        if (parameters['task_revision'] != 1) {
          throw StateError('Invalid task revision');
        }

        _sessionSequence++;

        current = _session(
          id: _sessionSequence == 1
              ? 'session-18'
              : 'session-18-$_sessionSequence',
          taskId: taskId as String,
          status: 'running',
          revision: 1,
          activeMillis: 22000,
          includeToken: true,
          plannedMinutes: parameters['planned_minutes'] as int?,
        );

        return Map<String, Object?>.from(current!);

      case 'focus.change':
        changeRequests.add(
          Map<String, Object?>.from(parameters),
        );

        if (failChange) {
          throw StateError('Focus transition failed');
        }

        final previous = current;

        if (previous == null) {
          throw StateError('No active focus session');
        }

        if (parameters['id'] != previous['id']) {
          throw StateError('Invalid focus session');
        }

        if (parameters['token'] != 'phase18-lease') {
          throw StateError('Invalid focus lease');
        }

        if (parameters['revision'] != previous['revision']) {
          throw StateError('Invalid focus revision');
        }

        final transition = parameters['action'];

        final status = switch (transition) {
          'pause' => 'paused',
          'resume' => 'running',
          'end' => 'ended',
          'interrupt' => 'interrupted',
          'heartbeat' => previous['status'] as String,
          _ => throw StateError('Unknown focus transition'),
        };

        final updated = _session(
          id: previous['id'] as String,
          taskId: previous['task_id'] as String,
          status: status,
          revision: (previous['revision'] as int) + 1,
          activeMillis: previous['active_ms'] as int,
          plannedMinutes: previous['planned_minutes'] as int?,
          includeToken: true,
        );

        if (status == 'ended' || status == 'interrupted') {
          completedSessions.insert(0, updated);

          current = null;
        } else {
          current = updated;
        }

        return Map<String, Object?>.from(updated);

      default:
        throw UnsupportedError(
          'Unexpected execution request: $action',
        );
    }
  }

  ExecutionRepository createRepository() {
    return ExecutionRepository(
      request: request,
      supports: supports,
    );
  }

  int count(String action) {
    return calls.where((item) => item == action).length;
  }

  int transitionCount(String action) {
    return changeRequests.where((request) {
      return request['action'] == action;
    }).length;
  }
}

class _FocusHarness {
  const _FocusHarness({
    required this.fake,
    required this.controller,
  });

  final _FocusFake fake;

  final FocusController controller;
}

Future<void> _loadFonts() async {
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

Future<_FocusHarness> _open(
  WidgetTester tester, {
  Size size = _androidSize,
  Brightness brightness = Brightness.light,
  Locale locale = const Locale('en'),
  bool running = false,
  bool paused = false,
  bool foreign = false,
  bool empty = false,
  bool longTitle = false,
  bool golden = false,
  bool failStart = false,
  double textScale = 1,
}) async {
  assert(!(running && paused));
  assert(!(foreign && running));
  assert(!(foreign && paused));

  tester.view.devicePixelRatio = 1;

  tester.view.physicalSize = size;

  addTearDown(() {
    tester.view.resetPhysicalSize();

    tester.view.resetDevicePixelRatio();
  });

  final fake = _FocusFake(
    empty: empty,
    longTitle: longTitle,
    foreign: foreign,
  );

  fake.failStart = failStart;

  final repository = fake.createRepository();

  final FocusController controller = golden
      ? _GoldenFocusController(
          repository: repository,
        )
      : FocusController(
          repository: repository,
        );

  controller.setForeground(true);

  await controller.refresh();

  if (running || paused) {
    final started = await controller.start(
      taskId: 'design',
      taskRevision: 1,
      plannedMinutes: 25,
    );

    expect(
      started,
      isTrue,
      reason: 'The initial focus fixture must start.',
    );
  }

  if (paused) {
    final changed = await controller.change('pause');

    expect(
      changed,
      isTrue,
      reason: 'The initial focus fixture must pause.',
    );
  }

  final platform = size.width >= 900
      ? TargetPlatform.windows
      : TargetPlatform.android;

  final theme = AppTheme.build(
    ThemeFamily.champagneGold,
    brightness,
  ).copyWith(
    platform: platform,
  );

  await tester.pumpWidget(
    ProviderScope(
      overrides: [
        executionRepositoryProvider.overrideWithValue(
          repository,
        ),
        focusControllerProvider.overrideWith(
          (ref) => controller,
        ),
        taskWorkspaceProvider.overrideWith(
          (ref) async => fake.workspace(),
        ),
      ],
      child: MaterialApp(
        debugShowCheckedModeBanner: false,
        locale: locale,
        supportedLocales: AppLocalizations.supportedLocales,
        localizationsDelegates:
            AppLocalizations.localizationsDelegates,
        theme: theme,
        darkTheme: theme,
        themeMode: brightness == Brightness.dark
            ? ThemeMode.dark
            : ThemeMode.light,
        builder: (context, child) {
          final media = MediaQuery.of(context);

          return MediaQuery(
            data: media.copyWith(
              textScaler: TextScaler.linear(textScale),
              disableAnimations: true,
            ),
            child: child!,
          );
        },
        home: const RepaintBoundary(
          key: _boundary,
          child: Scaffold(
            body: SafeArea(
              child: Padding(
                padding: EdgeInsets.all(12),
                child: FocusScreen(),
              ),
            ),
          ),
        ),
      ),
    ),
  );

  await tester.pump();

  await tester.pump(
    const Duration(milliseconds: 100),
  );

  await tester.pump(
    const Duration(milliseconds: 500),
  );

  await tester.pump();

  return _FocusHarness(
    fake: fake,
    controller: controller,
  );
}

Future<void> _close(
  WidgetTester tester,
) async {
  await tester.pumpWidget(
    const SizedBox.shrink(),
  );

  await tester.pump();

  await tester.pump(
    const Duration(milliseconds: 100),
  );
}

Future<void> _tap(
  WidgetTester tester,
  Key key,
) async {
  final finder = find.byKey(key);

  expect(finder, findsOneWidget);

  await tester.ensureVisible(finder);

  await tester.pump();

  await tester.tap(finder);

  await tester.pump();

  await tester.pump(
    const Duration(milliseconds: 500),
  );

  await tester.pump();
}

void _expectNoException(
  WidgetTester tester,
) {
  expect(
    tester.takeException(),
    isNull,
  );
}

void _expectVisibleTimer(
  WidgetTester tester,
) {
  final timer = find.byType(FocusTimer);

  expect(timer, findsOneWidget);

  final timerSize = tester.getSize(timer);

  expect(timerSize.width, greaterThan(0));

  expect(timerSize.height, greaterThan(0));

  expect(timerSize.width.isFinite, isTrue);

  expect(timerSize.height.isFinite, isTrue);
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  group('Phase 18 focus controller', () {
    testWidgets(
      'starts with no active focus session',
      (tester) async {
        final harness = await _open(tester);

        try {
          expect(harness.controller.loaded, isTrue);

          expect(harness.controller.session, isNull);

          expect(harness.controller.ownsLease, isFalse);

          expect(harness.fake.startRequests, isEmpty);

          expect(harness.fake.changeRequests, isEmpty);

          _expectNoException(tester);
        } finally {
          await _close(tester);
        }
      },
    );

    testWidgets(
      'starts focus using the selected task and revision',
      (tester) async {
        final harness = await _open(tester);

        try {
          expect(find.text(_taskTitle), findsWidgets);

          await _tap(tester, _primary);

          expect(
            harness.fake.startRequests,
            hasLength(1),
          );

          final request = harness.fake.startRequests.single;

          expect(request['task_id'], 'design');

          expect(request['task_revision'], 1);

          expect(request['planned_minutes'], 25);

          expect(
            harness.controller.session?.status,
            FocusSessionStatus.running,
          );

          expect(harness.controller.ownsLease, isTrue);

          expect(
            harness.controller.session?.recordedEffort,
            const Duration(seconds: 22),
          );

          _expectNoException(tester);
        } finally {
          await _close(tester);
        }
      },
    );

    testWidgets(
      'pause preserves recorded effort and session identity',
      (tester) async {
        final harness = await _open(
          tester,
          running: true,
        );

        try {
          final originalId = harness.controller.session?.id;

          await _tap(tester, _primary);

          expect(
            harness.controller.session?.status,
            FocusSessionStatus.paused,
          );

          expect(
            harness.controller.session?.id,
            originalId,
          );

          expect(
            harness.controller.displayedEffort,
            const Duration(seconds: 22),
          );

          expect(
            harness.fake.transitionCount('pause'),
            1,
          );

          expect(
            harness.fake.startRequests,
            hasLength(1),
          );

          _expectNoException(tester);
        } finally {
          await _close(tester);
        }
      },
    );

    testWidgets(
      'resume continues the existing paused session',
      (tester) async {
        final harness = await _open(
          tester,
          paused: true,
        );

        try {
          final originalId = harness.controller.session?.id;

          await _tap(tester, _primary);

          expect(
            harness.controller.session?.status,
            FocusSessionStatus.running,
          );

          expect(
            harness.controller.session?.id,
            originalId,
          );

          expect(
            harness.fake.transitionCount('resume'),
            1,
          );

          expect(
            harness.fake.startRequests,
            hasLength(1),
          );

          expect(harness.controller.ownsLease, isTrue);

          _expectNoException(tester);
        } finally {
          await _close(tester);
        }
      },
    );

    testWidgets(
      'paused effort remains stable after additional frames',
      (tester) async {
        final harness = await _open(
          tester,
          paused: true,
        );

        try {
          final before = harness.controller.displayedEffort;

          await tester.pump(
            const Duration(seconds: 5),
          );

          expect(
            harness.controller.displayedEffort,
            before,
          );

          expect(
            harness.controller.session?.status,
            FocusSessionStatus.paused,
          );

          expect(
            harness.fake.transitionCount('resume'),
            0,
          );

          _expectNoException(tester);
        } finally {
          await _close(tester);
        }
      },
    );

    testWidgets(
      'rejects starting a second simultaneous focus session',
      (tester) async {
        final harness = await _open(
          tester,
          running: true,
        );

        try {
          final started = await harness.controller.start(
            taskId: 'assets',
            taskRevision: 1,
            plannedMinutes: 45,
          );

          expect(started, isFalse);

          expect(
            harness.fake.startRequests,
            hasLength(1),
          );

          expect(
            harness.controller.session?.taskId,
            'design',
          );

          _expectNoException(tester);
        } finally {
          await _close(tester);
        }
      },
    );

    testWidgets(
      'foreign session cannot be controlled locally',
      (tester) async {
        final harness = await _open(
          tester,
          foreign: true,
        );

        try {
          expect(
            harness.controller.session?.status,
            FocusSessionStatus.running,
          );

          expect(harness.controller.ownsLease, isFalse);

          expect(harness.controller.canControl, isFalse);

          final paused = await harness.controller.change(
            'pause',
          );

          final ended = await harness.controller.change(
            'end',
          );

          expect(paused, isFalse);

          expect(ended, isFalse);

          expect(harness.fake.changeRequests, isEmpty);

          expect(harness.fake.startRequests, isEmpty);

          _expectNoException(tester);
        } finally {
          await _close(tester);
        }
      },
    );

    testWidgets(
      'refresh preserves ownership of the same observation',
      (tester) async {
        final harness = await _open(
          tester,
          running: true,
        );

        try {
          expect(harness.controller.ownsLease, isTrue);

          await harness.controller.refresh();

          await tester.pump();

          expect(harness.controller.ownsLease, isTrue);

          expect(
            harness.controller.session?.taskId,
            'design',
          );

          expect(
            harness.fake.startRequests,
            hasLength(1),
          );

          _expectNoException(tester);
        } finally {
          await _close(tester);
        }
      },
    );

    testWidgets(
      'failed start does not create a phantom session',
      (tester) async {
        final harness = await _open(
          tester,
          failStart: true,
        );

        try {
          await _tap(tester, _primary);

          expect(
            harness.fake.startRequests,
            hasLength(1),
          );

          expect(harness.controller.session, isNull);

          expect(harness.controller.ownsLease, isFalse);

          expect(harness.fake.current, isNull);

          expect(harness.controller.busy, isFalse);

          _expectNoException(tester);
        } finally {
          await _close(tester);
        }
      },
    );

    testWidgets(
      'failed native transition invalidates local ownership',
      (tester) async {
        final harness = await _open(
          tester,
          running: true,
        );

        try {
          harness.fake.failChange = true;

          final result = await harness.controller.change(
            'pause',
          );

          await tester.pump();

          expect(result, isFalse);

          expect(harness.controller.ownsLease, isFalse);

          expect(harness.controller.error, isNotNull);

          expect(
            harness.fake.transitionCount('pause'),
            1,
          );

          expect(
            harness.fake.current?['status'],
            'running',
          );

          _expectNoException(tester);
        } finally {
          await _close(tester);
        }
      },
    );

    testWidgets(
      'ending focus preserves history without completing task',
      (tester) async {
        final harness = await _open(
          tester,
          running: true,
        );

        try {
          final result = await harness.controller.change(
            'end',
          );

          await tester.pump();

          expect(result, isTrue);

          expect(harness.controller.session, isNull);

          expect(harness.controller.ownsLease, isFalse);

          expect(
            harness.fake.completedSessions,
            hasLength(1),
          );

          expect(
            harness.fake.completedSessions.single['status'],
            'ended',
          );

          expect(
            harness.controller.history.first.status,
            FocusSessionStatus.ended,
          );

          expect(
            harness.fake.count('task.complete'),
            0,
          );

          expect(
            harness.fake.designTask['status'],
            'in_progress',
          );

          _expectNoException(tester);
        } finally {
          await _close(tester);
        }
      },
    );
  });

  group('Phase 18 focus presentation', () {
    testWidgets(
      'idle screen displays task and focus controls',
      (tester) async {
        await _open(tester);

        try {
          expect(find.byType(FocusScreen), findsOneWidget);

          expect(find.text(_taskTitle), findsWidgets);

          expect(find.byKey(_project), findsOneWidget);

          expect(find.byKey(_primary), findsOneWidget);

          expect(find.byKey(_more), findsOneWidget);

          expect(find.byKey(_duration), findsOneWidget);

          expect(find.byKey(_stop), findsNothing);

          _expectVisibleTimer(tester);

          _expectNoException(tester);
        } finally {
          await _close(tester);
        }
      },
    );

    testWidgets(
      'running screen exposes stop and pause controls',
      (tester) async {
        await _open(
          tester,
          running: true,
        );

        try {
          expect(find.byKey(_primary), findsOneWidget);

          expect(find.byKey(_stop), findsOneWidget);

          expect(find.byKey(_more), findsOneWidget);

          expect(find.byKey(_duration), findsNothing);

          _expectVisibleTimer(tester);

          _expectNoException(tester);
        } finally {
          await _close(tester);
        }
      },
    );

    testWidgets(
      'paused screen retains all session controls',
      (tester) async {
        await _open(
          tester,
          paused: true,
        );

        try {
          expect(find.byKey(_primary), findsOneWidget);

          expect(find.byKey(_stop), findsOneWidget);

          expect(find.byKey(_more), findsOneWidget);

          _expectVisibleTimer(tester);

          _expectNoException(tester);
        } finally {
          await _close(tester);
        }
      },
    );

    testWidgets(
      'task chooser opens without automatically starting focus',
      (tester) async {
        final harness = await _open(tester);

        try {
          await _tap(tester, _project);

          expect(
            find.text(_nextTaskTitle),
            findsWidgets,
          );

          expect(harness.fake.startRequests, isEmpty);

          expect(harness.fake.changeRequests, isEmpty);

          _expectNoException(tester);
        } finally {
          await _close(tester);
        }
      },
    );

    testWidgets(
      'choosing another task updates the next start request',
      (tester) async {
        final harness = await _open(tester);

        try {
          await _tap(tester, _project);

          final next = find.text(_nextTaskTitle).last;

          await tester.ensureVisible(next);

          await tester.tap(next);

          await tester.pumpAndSettle();

          expect(harness.fake.startRequests, isEmpty);

          await _tap(tester, _primary);

          expect(
            harness.fake.startRequests,
            hasLength(1),
          );

          expect(
            harness.fake.startRequests.single['task_id'],
            'assets',
          );

          expect(
            harness.fake.startRequests.single['planned_minutes'],
            45,
          );

          _expectNoException(tester);
        } finally {
          await _close(tester);
        }
      },
    );

    testWidgets(
      'upcoming task selector preserves running session',
      (tester) async {
        final harness = await _open(
          tester,
          running: true,
        );

        try {
          final originalId = harness.controller.session?.id;

          expect(find.byKey(_upcoming), findsOneWidget);

          await _tap(tester, _upcoming);

          expect(
            harness.controller.session?.id,
            originalId,
          );

          expect(
            harness.controller.session?.status,
            FocusSessionStatus.running,
          );

          expect(
            harness.fake.startRequests,
            hasLength(1),
          );

          expect(harness.fake.changeRequests, isEmpty);

          _expectNoException(tester);
        } finally {
          await _close(tester);
        }
      },
    );

    testWidgets(
      'duration configuration does not automatically start focus',
      (tester) async {
        final harness = await _open(tester);

        try {
          await _tap(tester, _duration);

          expect(
            find.byType(EditableText),
            findsWidgets,
          );

          expect(harness.fake.startRequests, isEmpty);

          expect(harness.fake.changeRequests, isEmpty);

          _expectNoException(tester);
        } finally {
          await _close(tester);
        }
      },
    );

    testWidgets(
      'more actions open without changing session state',
      (tester) async {
        final harness = await _open(
          tester,
          running: true,
        );

        try {
          await _tap(tester, _more);

          expect(
            harness.controller.session?.status,
            FocusSessionStatus.running,
          );

          expect(
            harness.fake.startRequests,
            hasLength(1),
          );

          expect(harness.fake.changeRequests, isEmpty);

          _expectNoException(tester);
        } finally {
          await _close(tester);
        }
      },
    );

    testWidgets(
      'cancelling end confirmation preserves running focus',
      (tester) async {
        final harness = await _open(
          tester,
          running: true,
        );

        try {
          await _tap(tester, _stop);

          expect(
            harness.fake.transitionCount('end'),
            0,
          );

          final cancel = find.text('Cancel').last;

          await tester.ensureVisible(cancel);

          await tester.tap(cancel);

          await tester.pumpAndSettle();

          expect(
            harness.controller.session?.status,
            FocusSessionStatus.running,
          );

          expect(
            harness.fake.transitionCount('end'),
            0,
          );

          _expectNoException(tester);
        } finally {
          await _close(tester);
        }
      },
    );

    testWidgets(
      'confirming end closes focus exactly once',
      (tester) async {
        final harness = await _open(
          tester,
          running: true,
        );

        try {
          await _tap(tester, _stop);

          expect(
            harness.fake.transitionCount('end'),
            0,
          );

          final confirm = find.text('End focus').last;

          await tester.ensureVisible(confirm);

          await tester.tap(confirm);

          await tester.pumpAndSettle();

          expect(
            harness.fake.transitionCount('end'),
            1,
          );

          expect(harness.controller.session, isNull);

          expect(
            harness.fake.completedSessions,
            hasLength(1),
          );

          expect(
            harness.fake.count('task.complete'),
            0,
          );

          _expectNoException(tester);
        } finally {
          await _close(tester);
        }
      },
    );

    testWidgets(
      'empty workspace does not create an invalid session',
      (tester) async {
        final harness = await _open(
          tester,
          empty: true,
        );

        try {
          expect(
            find.byType(FocusScreen),
            findsOneWidget,
          );

          expect(find.text(_taskTitle), findsNothing);

          expect(find.text(_nextTaskTitle), findsNothing);

          expect(harness.controller.session, isNull);

          expect(harness.fake.startRequests, isEmpty);

          expect(harness.fake.changeRequests, isEmpty);

          _expectNoException(tester);
        } finally {
          await _close(tester);
        }
      },
    );
  });

  group('Phase 18 timer calculations', () {
    test(
      'recorded effort produces the correct remaining duration',
      () {
        const planned = Duration(minutes: 25);

        const recorded = Duration(seconds: 22);

        final remaining = planned - recorded;

        expect(
          executionClock(remaining),
          '24:38',
        );
      },
    );

    test(
      'running interpolation respects elapsed observation time',
      () {
        final fake = _FocusFake();

        final session = FocusSession.fromJson(
          fake._session(
            status: 'running',
            revision: 1,
            activeMillis: 22000,
            includeToken: true,
          ),
        );

        final effort = session.displayEffort(
          sinceObservation: const Duration(seconds: 8),
          foreground: true,
          ownsLease: true,
        );

        expect(
          effort,
          const Duration(seconds: 30),
        );

        expect(
          executionClock(
            const Duration(minutes: 25) - effort,
          ),
          '24:30',
        );
      },
    );

    test(
      'zero interpolation preserves exact native effort',
      () {
        final fake = _FocusFake();

        final session = FocusSession.fromJson(
          fake._session(
            status: 'running',
            revision: 1,
            activeMillis: 22000,
            includeToken: true,
          ),
        );

        for (var index = 0; index < 100; index++) {
          final effort = session.displayEffort(
            sinceObservation: Duration.zero,
            foreground: true,
            ownsLease: true,
          );

          expect(
            effort,
            const Duration(seconds: 22),
          );
        }
      },
    );

    test(
      'paused timer never consumes additional elapsed effort',
      () {
        final fake = _FocusFake();

        final session = FocusSession.fromJson(
          fake._session(
            status: 'paused',
            revision: 2,
            activeMillis: 22000,
            includeToken: true,
          ),
        );

        expect(
          session.displayEffort(
            sinceObservation: const Duration(hours: 12),
            foreground: true,
            ownsLease: true,
          ),
          const Duration(seconds: 22),
        );
      },
    );

    test(
      'background effort cannot accumulate locally',
      () {
        final fake = _FocusFake();

        final session = FocusSession.fromJson(
          fake._session(
            status: 'running',
            revision: 1,
            activeMillis: 22000,
            includeToken: true,
          ),
        );

        expect(
          session.displayEffort(
            sinceObservation: const Duration(minutes: 10),
            foreground: false,
            ownsLease: true,
          ),
          const Duration(seconds: 22),
        );
      },
    );

    test(
      'long focus durations preserve hours',
      () {
        expect(
          executionClock(
            const Duration(
              hours: 2,
              minutes: 30,
              seconds: 15,
            ),
          ),
          '02:30:15',
        );
      },
    );

    test(
      'untimed focus accepts a missing planned duration',
      () {
        final fake = _FocusFake();

        final session = FocusSession.fromJson(
          fake._session(
            status: 'running',
            revision: 1,
            activeMillis: 22000,
            includeToken: true,
            plannedMinutes: null,
          ),
        );

        expect(session.plannedMinutes, isNull);

        expect(
          session.recordedEffort,
          const Duration(seconds: 22),
        );
      },
    );

    testWidgets(
      'golden controller remains deterministic across frames',
      (tester) async {
        final harness = await _open(
          tester,
          running: true,
          golden: true,
        );

        try {
          expect(
            harness.controller,
            isA<_GoldenFocusController>(),
          );

          final before = harness.controller.displayedEffort;

          expect(
            before,
            const Duration(seconds: 22),
          );

          await tester.pump(
            const Duration(seconds: 5),
          );

          expect(
            harness.controller.displayedEffort,
            before,
          );

          await tester.pump(
            const Duration(seconds: 5),
          );

          expect(
            harness.controller.displayedEffort,
            before,
          );

          expect(
            harness.controller.displayMillis,
            22000,
          );

          expect(
            harness.controller.session?.status,
            FocusSessionStatus.running,
          );

          expect(
            harness.controller.ownsLease,
            isTrue,
          );

          _expectNoException(tester);
        } finally {
          await _close(tester);
        }
      },
    );

    testWidgets(
      'normal behaviour tests use the production controller',
      (tester) async {
        final harness = await _open(
          tester,
          running: true,
        );

        try {
          expect(
            harness.controller,
            isNot(isA<_GoldenFocusController>()),
          );

          expect(
            harness.controller.displayedEffort,
            greaterThanOrEqualTo(
              const Duration(seconds: 22),
            ),
          );

          _expectNoException(tester);
        } finally {
          await _close(tester);
        }
      },
    );
  });

  group('Phase 18 responsive layout', () {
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
        final width = size.width.toInt();

        final height = size.height.toInt();

        testWidgets(
          'Focus ${brightness.name} ${width}x$height',
          (tester) async {
            final harness = await _open(
              tester,
              size: size,
              brightness: brightness,
              running: true,
            );

            try {
              expect(
                find.byType(FocusScreen),
                findsOneWidget,
              );

              expect(
                find.byKey(_primary),
                findsOneWidget,
              );

              expect(
                find.byKey(_stop),
                findsOneWidget,
              );

              expect(
                find.byKey(_more),
                findsOneWidget,
              );

              _expectVisibleTimer(tester);

              final timerSize = tester.getSize(
                find.byType(FocusTimer),
              );

              expect(
                timerSize.width,
                lessThanOrEqualTo(size.width),
              );

              expect(
                harness.controller.session?.status,
                FocusSessionStatus.running,
              );

              expect(
                harness.fake.startRequests,
                hasLength(1),
              );

              _expectNoException(tester);
            } finally {
              await _close(tester);
            }
          },
        );
      }
    }

    for (final brightness in Brightness.values) {
      for (final scale in [1.3, 1.5, 2.0]) {
        testWidgets(
          'Android ${brightness.name} text scale $scale',
          (tester) async {
            await _open(
              tester,
              brightness: brightness,
              size: _androidSize,
              textScale: scale,
              longTitle: true,
              running: true,
            );

            try {
              _expectVisibleTimer(tester);

              expect(
                find.byKey(_primary),
                findsOneWidget,
              );

              expect(
                find.byKey(_more),
                findsOneWidget,
              );

              _expectNoException(tester);
            } finally {
              await _close(tester);
            }
          },
        );

        testWidgets(
          'Windows ${brightness.name} text scale $scale',
          (tester) async {
            await _open(
              tester,
              brightness: brightness,
              size: _windowsSize,
              textScale: scale,
              longTitle: true,
              running: true,
            );

            try {
              _expectVisibleTimer(tester);

              expect(
                find.byKey(_primary),
                findsOneWidget,
              );

              expect(
                find.byKey(_more),
                findsOneWidget,
              );

              _expectNoException(tester);
            } finally {
              await _close(tester);
            }
          },
        );
      }
    }

    testWidgets(
      'resizing preserves the active session and adapts the timer',
      (tester) async {
        final harness = await _open(
          tester,
          size: _windowsSize,
          running: true,
        );

        try {
          final sessionId = harness.controller.session?.id;

          final desktopTimer = tester.getSize(
            find.byType(FocusTimer),
          );

          tester.view.physicalSize = _androidSize;

          await tester.pump();

          await tester.pump(
            const Duration(milliseconds: 500),
          );

          final mobileTimer = tester.getSize(
            find.byType(FocusTimer),
          );

          expect(
            mobileTimer.width,
            lessThanOrEqualTo(_androidSize.width),
          );

          expect(
            mobileTimer.width,
            lessThanOrEqualTo(desktopTimer.width),
          );

          expect(
            harness.controller.session?.id,
            sessionId,
          );

          expect(
            harness.fake.startRequests,
            hasLength(1),
          );

          tester.view.physicalSize = const Size(
            1920,
            1080,
          );

          await tester.pump();

          await tester.pump(
            const Duration(milliseconds: 500),
          );

          expect(
            harness.controller.session?.id,
            sessionId,
          );

          expect(
            harness.fake.startRequests,
            hasLength(1),
          );

          _expectVisibleTimer(tester);

          _expectNoException(tester);
        } finally {
          await _close(tester);
        }
      },
    );
  });

  group('Phase 18 localization', () {
    const locales = [
      Locale('en'),
      Locale('zh'),
    ];

    const sizes = [
      _androidSize,
      _windowsSize,
    ];

    for (final locale in locales) {
      for (final brightness in Brightness.values) {
        for (final size in sizes) {
          final platform = size.width >= 900
              ? 'Windows'
              : 'Android';

          testWidgets(
            '$platform ${locale.languageCode} '
            '${brightness.name} focus localization',
            (tester) async {
              final harness = await _open(
                tester,
                size: size,
                locale: locale,
                brightness: brightness,
                running: true,
              );

              try {
                final context = tester.element(
                  find.byType(FocusScreen),
                );

                final resolvedLocale = Localizations.localeOf(
                  context,
                );

                expect(
                  resolvedLocale.languageCode,
                  locale.languageCode,
                );

                expect(
                  Theme.of(context).brightness,
                  brightness,
                );

                expect(
                  Localizations.of<AppLocalizations>(
                    context,
                    AppLocalizations,
                  ),
                  isNotNull,
                );

                expect(
                  find.text(_taskTitle),
                  findsWidgets,
                );

                expect(
                  find.byKey(_primary),
                  findsOneWidget,
                );

                expect(
                  find.byKey(_stop),
                  findsOneWidget,
                );

                expect(
                  harness.controller.session?.status,
                  FocusSessionStatus.running,
                );

                _expectVisibleTimer(tester);

                _expectNoException(tester);
              } finally {
                await _close(tester);
              }
            },
          );
        }
      }
    }

    testWidgets(
      'Chinese focus confirmation opens without layout errors',
      (tester) async {
        final harness = await _open(
          tester,
          locale: const Locale('zh'),
          brightness: Brightness.dark,
          running: true,
        );

        try {
          await _tap(tester, _stop);

          expect(
            harness.fake.transitionCount('end'),
            0,
          );

          expect(
            find.text('End focus'),
            findsNothing,
          );

          expect(
            find.text('Cancel'),
            findsNothing,
          );

          _expectNoException(tester);
        } finally {
          await _close(tester);
        }
      },
    );
  });

  group('Phase 18 golden', () {
    setUpAll(() async {
      await _loadFonts();
    });

    const platforms = {
      'android': _androidSize,
      'windows': _windowsSize,
    };

    const states = [
      'idle',
      'running',
      'paused',
    ];

    for (final brightness in Brightness.values) {
      for (final platform in platforms.entries) {
        for (final state in states) {
          testWidgets(
            '${platform.key} ${brightness.name} $state',
            (tester) async {
              final harness = await _open(
                tester,
                size: platform.value,
                brightness: brightness,
                locale: const Locale('en'),
                running: state == 'running',
                paused: state == 'paused',
                golden: true,
              );

              try {
                expect(
                  harness.controller,
                  isA<_GoldenFocusController>(),
                );

                expect(
                  find.byKey(_boundary),
                  findsOneWidget,
                );

                expect(
                  find.byType(FocusScreen),
                  findsOneWidget,
                );

                _expectVisibleTimer(tester);

                if (state == 'idle') {
                  expect(
                    harness.controller.session,
                    isNull,
                  );

                  expect(
                    harness.controller.displayedEffort,
                    Duration.zero,
                  );
                }

                if (state == 'running') {
                  expect(
                    harness.controller.session?.status,
                    FocusSessionStatus.running,
                  );

                  expect(
                    harness.controller.ownsLease,
                    isTrue,
                  );

                  expect(
                    harness.controller.displayedEffort,
                    const Duration(seconds: 22),
                  );
                }

                if (state == 'paused') {
                  expect(
                    harness.controller.session?.status,
                    FocusSessionStatus.paused,
                  );

                  expect(
                    harness.controller.displayedEffort,
                    const Duration(seconds: 22),
                  );
                }

                // Complete the same deterministic frame sequence
                // for every golden capture.
                await tester.pump();

                await tester.pump(
                  const Duration(milliseconds: 500),
                );

                await tester.pump();

                final effortBeforeCapture =
                    harness.controller.displayedEffort;

                _expectNoException(tester);

                final fileName =
                    '${platform.key}_${brightness.name}_$state.png';

                await expectLater(
                  find.byKey(_boundary),
                  matchesGoldenFile(
                    'goldens/phase18/$fileName',
                  ),
                );

                expect(
                  harness.controller.displayedEffort,
                  effortBeforeCapture,
                );

                _expectNoException(tester);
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
