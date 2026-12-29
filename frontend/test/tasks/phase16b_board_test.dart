import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/features/tasks/presentation/task_glass_board.dart';
import 'package:finishline/features/tasks/presentation/tasks_screen.dart';
import 'package:finishline/features/workspace/application/workspace_repository.dart';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';

import 'phase16_tasks_test.dart' show Phase16Repository;

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  setUpAll(() async {
    await initializeDateFormatting();
  });

  Future<void> openBoard(
    WidgetTester tester, {
    required Size size,
    required Brightness brightness,
    Phase16Repository? repository,
  }) async {
    tester.view.devicePixelRatio = 1;

    tester.view.physicalSize = size;

    addTearDown(
      tester.view.resetPhysicalSize,
    );

    addTearDown(
      tester.view.resetDevicePixelRatio,
    );

    await tester.pumpWidget(
      ProviderScope(
        overrides: [
          workspaceRepositoryProvider.overrideWithValue(
            repository ?? Phase16Repository(),
          ),
        ],
        child: MaterialApp(
          theme: AppTheme.build(
            ThemeFamily.values.first,
            brightness,
          ),
          home: const Scaffold(
            body: SafeArea(
              child: TasksScreen(),
            ),
          ),
        ),
      ),
    );

    await tester.pumpAndSettle();

    if (size.width >= 1024) {
      final button = find.byKey(
        const ValueKey('tasks-view-board'),
      );

      await tester.ensureVisible(button);

      await tester.pumpAndSettle();

      await tester.tap(button);
    } else {
      await tester.tap(
        find.byKey(
          const ValueKey('tasks-filters'),
        ),
      );

      await tester.pumpAndSettle();

      final board = find.text('Board');

      await tester.ensureVisible(board);

      await tester.pumpAndSettle();

      await tester.tap(board);
    }

    await tester.pumpAndSettle();

    expect(
      find.byType(TaskGlassBoard),
      findsOneWidget,
    );

    expect(
      tester.takeException(),
      isNull,
    );
  }

  for (final brightness in Brightness.values) {
    for (final size in const [
      Size(320, 640),
      Size(390, 844),
      Size(412, 915),
      Size(768, 1024),
      Size(1024, 768),
      Size(1440, 900),
      Size(1536, 864),
      Size(1920, 1080),
    ]) {
      testWidgets(
        'Phase 16B Board ${brightness.name} '
        '${size.width.toInt()}x${size.height.toInt()}',
        (tester) async {
          await openBoard(
            tester,
            size: size,
            brightness: brightness,
          );

          var board = tester.widget<TaskGlassBoard>(
            find.byType(TaskGlassBoard),
          );

          expect(
            board.groups.keys,
            containsAll([
              'ready',
              'in_progress',
              'on_hold',
              'completed',
              'cancelled',
            ]),
          );

          expect(
            board.focusedStatus,
            'ready',
          );

          await tester.tap(
            find.byKey(
              const ValueKey('board-next'),
            ),
          );

          await tester.pumpAndSettle();

          board = tester.widget<TaskGlassBoard>(
            find.byType(TaskGlassBoard),
          );

          expect(
            board.focusedStatus,
            'in_progress',
          );

          await tester.tap(
            find.byKey(
              const ValueKey('board-next'),
            ),
          );

          await tester.pumpAndSettle();

          board = tester.widget<TaskGlassBoard>(
            find.byType(TaskGlassBoard),
          );

          expect(
            board.focusedStatus,
            'on_hold',
          );

          await tester.tap(
            find.byKey(
              const ValueKey('board-previous'),
            ),
          );

          await tester.pumpAndSettle();

          board = tester.widget<TaskGlassBoard>(
            find.byType(TaskGlassBoard),
          );

          expect(
            board.focusedStatus,
            'in_progress',
          );

          expect(
            tester.takeException(),
            isNull,
          );

          await tester.pumpWidget(
            const SizedBox.shrink(),
          );

          await tester.pump();
        },
      );
    }
  }

  testWidgets(
    'Board opens and minimizes task details outside',
    (tester) async {
      await openBoard(
        tester,
        size: const Size(1440, 900),
        brightness: Brightness.dark,
      );

      await tester.tap(
        find.byKey(
          const ValueKey('tasks-row-design'),
        ),
      );

      await tester.pumpAndSettle();

      expect(
        find.byKey(
          const ValueKey('board-expanded-inspector'),
        ),
        findsOneWidget,
      );

      expect(
        find.byKey(
          const ValueKey('task-details-design'),
        ),
        findsOneWidget,
      );

      await tester.tapAt(
        const Offset(20, 250),
      );

      await tester.pumpAndSettle();

      expect(
        find.byKey(
          const ValueKey('board-expanded-inspector'),
        ),
        findsNothing,
      );

      expect(
        find.byKey(
          const ValueKey('board-minimized-task'),
        ),
        findsOneWidget,
      );

      await tester.tap(
        find.byKey(
          const ValueKey('board-minimized-task'),
        ),
      );

      await tester.pumpAndSettle();

      expect(
        find.byKey(
          const ValueKey('board-expanded-inspector'),
        ),
        findsOneWidget,
      );

      await tester.tap(
        find.byKey(
          const ValueKey('board-close-inspector'),
        ),
      );

      await tester.pumpAndSettle();

      expect(
        find.byKey(
          const ValueKey('board-minimized-task'),
        ),
        findsNothing,
      );

      expect(
        tester.takeException(),
        isNull,
      );

      await tester.pumpWidget(
        const SizedBox.shrink(),
      );
    },
  );

  testWidgets(
    'Board supports keyboard navigation',
    (tester) async {
      await openBoard(
        tester,
        size: const Size(1440, 900),
        brightness: Brightness.light,
      );

      await tester.sendKeyEvent(
        LogicalKeyboardKey.arrowRight,
      );

      await tester.pumpAndSettle();

      var board = tester.widget<TaskGlassBoard>(
        find.byType(TaskGlassBoard),
      );

      expect(board.focusedStatus, 'in_progress');

      await tester.sendKeyEvent(
        LogicalKeyboardKey.arrowLeft,
      );

      await tester.pumpAndSettle();

      board = tester.widget<TaskGlassBoard>(
        find.byType(TaskGlassBoard),
      );

      expect(board.focusedStatus, 'ready');

      expect(tester.takeException(), isNull);

      await tester.pumpWidget(
        const SizedBox.shrink(),
      );
    },
  );

  testWidgets(
    'Board supports Android swipe navigation',
    (tester) async {
      await openBoard(
        tester,
        size: const Size(390, 844),
        brightness: Brightness.dark,
      );

      await tester.drag(
        find.byType(PageView),
        const Offset(-260, 0),
      );

      await tester.pumpAndSettle();

      final board = tester.widget<TaskGlassBoard>(
        find.byType(TaskGlassBoard),
      );

      expect(
        board.focusedStatus,
        'in_progress',
      );

      expect(tester.takeException(), isNull);

      await tester.pumpWidget(
        const SizedBox.shrink(),
      );
    },
  );

  testWidgets(
    'Each status keeps its own vertical scroll position',
    (tester) async {
      final repository = Phase16Repository();

      for (var index = 0; index < 35; index++) {
        repository.tasks.add(
          Phase16Repository.task(
            id: 'additional-$index',
            title: 'Additional task $index',
            project: 'finishline',
            minutes: 45,
            priority: 3,
            date: '2025-02-03',
          ),
        );
      }

      await openBoard(
        tester,
        size: const Size(1440, 900),
        brightness: Brightness.dark,
        repository: repository,
      );

      final ready = find.byKey(
        const PageStorageKey('board-scroll-ready'),
      );

      expect(ready, findsOneWidget);

      await tester.drag(
        ready,
        const Offset(0, -360),
      );

      await tester.pumpAndSettle();

      final list = tester.widget<ListView>(ready);

      final before = list.controller!.offset;

      expect(before, greaterThan(0));

      await tester.tap(
        find.byKey(
          const ValueKey('board-next'),
        ),
      );

      await tester.pumpAndSettle();

      await tester.tap(
        find.byKey(
          const ValueKey('board-previous'),
        ),
      );

      await tester.pumpAndSettle();

      final restored = tester.widget<ListView>(ready);

      expect(
        restored.controller!.offset,
        closeTo(before, 2),
      );

      expect(tester.takeException(), isNull);

      await tester.pumpWidget(
        const SizedBox.shrink(),
      );
    },
  );

  testWidgets(
    'Board does not reserve permanent inspector width',
    (tester) async {
      await openBoard(
        tester,
        size: const Size(1440, 900),
        brightness: Brightness.light,
      );

      expect(
        find.byKey(
          const ValueKey('tasks-inspector-design'),
        ),
        findsNothing,
      );

      final size = tester.getSize(
        find.byType(TaskGlassBoard),
      );

      expect(size.width, greaterThan(1300));

      expect(
        tester.takeException(),
        isNull,
      );

      await tester.pumpWidget(
        const SizedBox.shrink(),
      );
    },
  );

  testWidgets(
    'Minimized task can be dismissed',
    (tester) async {
      await openBoard(
        tester,
        size: const Size(1440, 900),
        brightness: Brightness.dark,
      );

      await tester.tap(
        find.byKey(
          const ValueKey('tasks-row-design'),
        ),
      );

      await tester.pumpAndSettle();

      await tester.tap(
        find.byKey(
          const ValueKey('board-minimize-inspector'),
        ),
      );

      await tester.pumpAndSettle();

      expect(
        find.byKey(
          const ValueKey('board-minimized-task'),
        ),
        findsOneWidget,
      );

      await tester.tap(
        find.byKey(
          const ValueKey('board-dismiss-minimized'),
        ),
      );

      await tester.pumpAndSettle();

      expect(
        find.byKey(
          const ValueKey('board-minimized-task'),
        ),
        findsNothing,
      );

      expect(
        tester.takeException(),
        isNull,
      );

      await tester.pumpWidget(
        const SizedBox.shrink(),
      );
    },
  );
}
