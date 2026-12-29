import 'package:finishline/core/native/workspace_api.dart';
import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/features/tasks/application/task_workspace_data.dart';
import 'package:finishline/features/tasks/presentation/task_strings.dart';
import 'package:finishline/features/tasks/presentation/tasks_screen.dart';
import 'package:finishline/features/workspace/application/workspace_repository.dart';
import 'package:finishline/features/workspace/domain/workspace_record.dart';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';

class Phase16Repository extends WorkspaceRepository {
  Phase16Repository()
      : super(
          WorkspaceApi(
            queue: NativeWorkspaceQueue(
              (action, params) async {
                throw StateError(
                  'Unexpected native action $action',
                );
              },
            ),
            actions: const [
              'task.list',
              'task.create',
              'task.update',
              'task.change_status',
              'task.completion_review',
              'task.complete',
              'project.list',
              'definition.list',
              'capture.list',
            ],
            isCurrent: () => true,
          ),
        );

  static WorkspaceRecord task({
    required String id,
    required String title,
    required String project,
    required int minutes,
    required int priority,
    required String date,
    String status = 'ready',
    String description = '',
  }) {
    return WorkspaceRecord.fromJson(
      WorkspaceKind.task,
      {
        'id': id,
        'revision': 1,
        'title': title,
        'description': description,
        'status': status,
        'type': 'task',
        'project_id': project,
        'priority': priority,
        'estimate': {
          'minimum_minutes': minutes,
          'likely_minutes': minutes,
          'maximum_minutes': minutes,
        },
        'deadline': {
          'kind': 'hard',
          'due_date': date,
        },
      },
    );
  }

  static WorkspaceRecord project(
    String id,
    String title,
  ) {
    return WorkspaceRecord.fromJson(
      WorkspaceKind.project,
      {
        'id': id,
        'revision': 1,
        'title': title,
        'status': 'active',
      },
    );
  }

  static WorkspaceRecord criterion(
    String id,
    String title,
    String status,
  ) {
    return WorkspaceRecord.fromJson(
      WorkspaceKind.definition,
      {
        'id': id,
        'revision': 1,
        'task_id': 'design',
        'title': title,
        'status': status,
        'required': true,
      },
    );
  }

  final projects = [
    project('finishline', 'FINISHLINE'),
    project('client', 'Client Portal'),
    project('platform', 'Platform'),
  ];

  final tasks = [
    task(
      id: 'design',
      title: 'Finalize product design',
      project: 'finishline',
      minutes: 360,
      priority: 4,
      date: '2025-01-30',
      description:
          'Complete the final design for the tasks '
          'experience, including list, detail, and filters. '
          'Align with the mobile flow and prepare '
          'assets for implementation.',
    ),
    task(
      id: 'notes',
      title: 'Write launch notes',
      project: 'finishline',
      minutes: 120,
      priority: 3,
      date: '2025-01-31',
    ),
    task(
      id: 'demo',
      title: 'Prepare project demo',
      project: 'client',
      minutes: 180,
      priority: 2,
      date: '2025-01-31',
    ),
    task(
      id: 'sprint',
      title: 'Plan next sprint',
      project: 'client',
      minutes: 60,
      priority: 1,
      date: '2025-02-03',
    ),
    task(
      id: 'filter',
      title: 'Implement task filtering',
      project: 'finishline',
      minutes: 240,
      priority: 4,
      date: '2025-01-30',
      status: 'in_progress',
    ),
    task(
      id: 'android',
      title: 'Polish Android task flow',
      project: 'finishline',
      minutes: 300,
      priority: 2,
      date: '2025-01-31',
      status: 'in_progress',
    ),
    task(
      id: 'offline',
      title: 'Sync offline data layer',
      project: 'platform',
      minutes: 480,
      priority: 3,
      date: '2025-02-03',
      status: 'in_progress',
    ),
    for (var index = 0; index < 12; index++)
      task(
        id: 'completed-$index',
        title: 'Completed task ${index + 1}',
        project: 'finishline',
        minutes: 30,
        priority: 3,
        date: '2025-01-29',
        status: 'completed',
      ),
  ];

  final criteria = [
    criterion(
      'feedback',
      'Review latest feedback',
      'open',
    ),
    criterion(
      'screens',
      'Update final screens',
      'completed',
    ),
    criterion(
      'handoff',
      'Export handoff assets',
      'open',
    ),
  ];

  final captures = [
    WorkspaceRecord.fromJson(
      WorkspaceKind.capture,
      {
        'id': 'capture-1',
        'raw_text': 'Review the launch plan',
        'status': 'inbox',
      },
    ),
  ];

  @override
  Future<WorkspacePage> list(
    WorkspaceLocation location, {
    int page = 0,
    bool includeArchived = false,
    String? taskStatus,
  }) async {
    final records = switch (location.kind) {
      WorkspaceKind.task => tasks,
      WorkspaceKind.project => projects,
      WorkspaceKind.capture => captures,
      WorkspaceKind.definition =>
        location.parentId == 'design'
            ? criteria
            : <WorkspaceRecord>[],
      _ => <WorkspaceRecord>[],
    };

    return WorkspacePage(
      records: page == 0
          ? records
          : const [],
      hasMore: false,
    );
  }
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  setUpAll(() async {
    await initializeDateFormatting();
  });

  group('Phase 16 task data', () {
    late Phase16Repository repository;

    late TaskWorkspaceData data;

    setUp(() {
      repository = Phase16Repository();

      data = TaskWorkspaceData(
        tasks: repository.tasks,
        projects: repository.projects,
        captures: repository.captures,
      );
    });

    test('Opening view includes seven active tasks', () {
      expect(
        data.count(TaskFilter.active, null),
        7,
      );
    });

    test('Ready and in-progress counts are separate', () {
      expect(
        data.count(TaskFilter.ready, null),
        4,
      );

      expect(
        data.count(TaskFilter.progress, null),
        3,
      );
    });

    test('Completed tasks remain accessible', () {
      expect(
        data.count(TaskFilter.completed, null),
        12,
      );

      expect(
        data.count(TaskFilter.all, null),
        19,
      );
    });

    test('Project filter isolates client tasks', () {
      expect(
        data.count(TaskFilter.active, 'client'),
        2,
      );
    });

    test('Inbox uses capture records', () {
      expect(
        data.count(TaskFilter.inbox, null),
        1,
      );
    });

    test('Task effort uses likely minutes', () {
      expect(
        taskEffortMinutes(repository.tasks.first),
        360,
      );
    });

    test('English and Chinese duration labels', () {
      const english = TaskStrings(chinese: false);

      const chinese = TaskStrings(chinese: true);

      expect(english.duration(90), '1h 30m');

      expect(chinese.duration(90), '1小时30分钟');

      expect(english.duration(null), '—');
    });

    test('Active groups preserve approved order', () {
      final groups = data.grouped(
        filter: TaskFilter.active,
        project: null,
      );

      expect(
        groups.keys.toList(),
        ['ready', 'in_progress'],
      );
    });
  });

  for (final brightness in Brightness.values) {
    for (final size in const [
      Size(320, 640),
      Size(360, 640),
      Size(390, 844),
      Size(412, 915),
      Size(768, 1024),
      Size(900, 420),
      Size(1024, 768),
      Size(1440, 900),
      Size(1536, 864),
      Size(1920, 1080),
    ]) {
      testWidgets(
        'Phase 16 ${brightness.name} '
        '${size.width.toInt()}x${size.height.toInt()}',
        (tester) async {
          tester.view.devicePixelRatio = 1;

          tester.view.physicalSize = size;

          addTearDown(
            tester.view.resetDevicePixelRatio,
          );

          addTearDown(
            tester.view.resetPhysicalSize,
          );

          await tester.pumpWidget(
            ProviderScope(
              overrides: [
                workspaceRepositoryProvider.overrideWithValue(
                  Phase16Repository(),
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

          expect(
            find.byKey(
              const ValueKey('phase16-tasks-workspace'),
            ),
            findsOneWidget,
          );

          expect(
            find.byKey(
              const ValueKey('tasks-group-ready'),
            ),
            findsOneWidget,
          );

          expect(
            find.byKey(
              const ValueKey('tasks-create'),
            ),
            findsOneWidget,
          );

          expect(
            tester.takeException(),
            isNull,
          );

          await tester.tap(
            find.byKey(
              const ValueKey('tasks-group-ready'),
            ),
          );

          await tester.pumpAndSettle();

          expect(
            find.byKey(
              const ValueKey('tasks-row-design'),
            ),
            findsNothing,
          );

          await tester.tap(
            find.byKey(
              const ValueKey('tasks-group-ready'),
            ),
          );

          await tester.pumpAndSettle();

          expect(
            find.byKey(
              const ValueKey('tasks-row-design'),
            ),
            findsOneWidget,
          );

          if (size.width >= 1024) {
            expect(
              find.byKey(
                const ValueKey('task-details-design'),
              ),
              findsOneWidget,
            );

            await tester.ensureVisible(
              find.byKey(
                const ValueKey('tasks-view-board'),
              ),
            );

            await tester.pumpAndSettle();

            await tester.tap(
              find.byKey(
                const ValueKey('tasks-view-board'),
              ),
            );

            await tester.pumpAndSettle();

            expect(
              find.byKey(
                const ValueKey('tasks-board'),
              ),
              findsOneWidget,
            );
          } else {
            expect(
              find.byKey(
                const ValueKey('tasks-filters'),
              ),
              findsOneWidget,
            );
          }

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
}
