import 'package:finishline/design_system/adaptive/adaptive_design.dart';
import 'package:finishline/design_system/adaptive/adaptive_design_host.dart';
import 'package:finishline/design_system/surfaces/glass_surface.dart';
import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/theme/appearance.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/design_system/tokens/typography.dart';
import 'package:finishline/features/tasks/presentation/task_details_panel.dart';
import 'package:finishline/features/tasks/presentation/task_editor_components.dart';
import 'package:finishline/features/tasks/presentation/tasks_screen.dart';
import 'package:finishline/features/workspace/application/workspace_repository.dart';
import 'package:finishline/features/workspace/domain/workspace_record.dart';
import 'package:finishline/l10n/generated/app_localizations.dart';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';

import 'phase16_tasks_test.dart' show Phase16Repository;

const _windows = Size(1440, 900);

const _android = Size(390, 844);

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

  group('Phase 21 task details', () {
    testWidgets(
      'Windows keeps the task inspector beside the list',
      (tester) async {
        await _open(tester);

        final inspector = find.byType(TaskDetailsPanel);

        final row = find.byKey(
          const ValueKey('tasks-row-design'),
        );

        expect(inspector, findsOneWidget);

        expect(row, findsOneWidget);

        expect(
          tester.getTopLeft(inspector).dx,
          greaterThan(
            tester.getTopLeft(row).dx,
          ),
        );

        expect(
          find.byKey(
            const ValueKey('task-details-design'),
          ),
          findsOneWidget,
        );

        expect(
          find.text('Definition of done'),
          findsOneWidget,
        );

        expect(
          find.text('Review latest feedback'),
          findsOneWidget,
        );

        expect(
          find.text('Update final screens'),
          findsOneWidget,
        );

        expect(
          find.text('Export handoff assets'),
          findsOneWidget,
        );

        expect(tester.takeException(), isNull);
      },
    );

    testWidgets(
      'Android opens a glass task details overlay',
      (tester) async {
        await _open(
          tester,
          size: _android,
          platform: TargetPlatform.android,
        );

        expect(
          find.byType(TaskDetailsPanel),
          findsNothing,
        );

        await _tap(
          tester,
          'tasks-row-design',
        );

        expect(
          find.byType(TaskDetailsPanel),
          findsOneWidget,
        );

        expect(
          find.byType(GlassSurface),
          findsWidgets,
        );

        expect(
          find.byKey(
            const ValueKey('task-details-design'),
          ),
          findsOneWidget,
        );

        expect(tester.takeException(), isNull);
      },
    );

    testWidgets(
      'inspector uses adaptive title typography',
      (tester) async {
        await _open(tester);

        final panel = find.byType(TaskDetailsPanel);

        final title = find.descendant(
          of: panel,
          matching: find.text('Finalize product design'),
        );

        expect(title, findsOneWidget);

        final context = tester.element(title);

        final text = tester.widget<Text>(title);

        expect(
          text.style?.fontSize,
          Theme.of(context).textTheme.titleLarge?.fontSize,
        );

        expect(tester.takeException(), isNull);
      },
    );

    testWidgets(
      'task criteria preserve accessible target height',
      (tester) async {
        await _open(tester);

        final criterion = find.byKey(
          const ValueKey('task-criterion-feedback'),
        );

        expect(criterion, findsOneWidget);

        final design = AdaptiveDesign.of(
          tester.element(criterion),
        );

        expect(
          tester.getSize(criterion).height,
          greaterThanOrEqualTo(
            design.geometry.touchTarget,
          ),
        );

        expect(tester.takeException(), isNull);
      },
    );

    testWidgets(
      'Chinese inspector uses translated labels',
      (tester) async {
        await _open(
          tester,
          locale: const Locale('zh'),
        );

        expect(
          find.text('完成条件'),
          findsOneWidget,
        );

        expect(
          find.text('备注'),
          findsWidgets,
        );

        expect(
          find.text('Definition of done'),
          findsNothing,
        );

        expect(tester.takeException(), isNull);
      },
    );
  });

  group('Phase 21 task creation', () {
    testWidgets(
      'new task opens the dedicated editor',
      (tester) async {
        await _open(tester);

        await _tap(tester, 'tasks-create');

        expect(
          find.byKey(
            const ValueKey('task-editor'),
          ),
          findsOneWidget,
        );

        expect(
          find.byType(TaskPrioritySelector),
          findsOneWidget,
        );

        expect(
          find.byKey(
            const ValueKey('task-editor-schedule'),
          ),
          findsOneWidget,
        );

        expect(
          find.byKey(
            const ValueKey('task-editor-effort'),
          ),
          findsOneWidget,
        );

        expect(
          find.byKey(
            const ValueKey('task-editor-advanced'),
          ),
          findsOneWidget,
        );

        expect(tester.takeException(), isNull);
      },
    );

    testWidgets(
      'empty title prevents task creation',
      (tester) async {
        final repository = await _open(tester);

        await _tap(tester, 'tasks-create');

        await _tap(tester, 'task-editor-save');

        expect(repository.createCalls, 0);

        expect(
          find.byKey(
            const ValueKey('task-editor'),
          ),
          findsOneWidget,
        );

        expect(
          find.text('Please fill this in.'),
          findsOneWidget,
        );

        expect(tester.takeException(), isNull);
      },
    );

    testWidgets(
      'creates a standalone task using the repository',
      (tester) async {
        final repository = await _open(tester);

        await _tap(tester, 'tasks-create');

        await _enter(
          tester,
          'title',
          'Prepare Phase 21 release',
        );

        await _enter(
          tester,
          'description',
          'Verify task creation and editing.',
        );

        await _tap(
          tester,
          'task-priority-5',
        );

        await _tap(
          tester,
          'task-editor-save',
        );

        expect(repository.createCalls, 1);

        expect(
          repository.createdPayload?['title'],
          'Prepare Phase 21 release',
        );

        expect(
          repository.createdPayload?['description'],
          'Verify task creation and editing.',
        );

        expect(
          repository.createdPayload?['priority'],
          5,
        );

        expect(
          repository.createdPayload?['type'],
          'task',
        );

        expect(
          repository.createdPayload?.containsKey(
            'project_id',
          ),
          isFalse,
        );

        expect(
          find.byKey(
            const ValueKey('task-editor'),
          ),
          findsNothing,
        );

        expect(tester.takeException(), isNull);
      },
    );

    testWidgets(
      'cancelling an unchanged task performs no mutation',
      (tester) async {
        final repository = await _open(tester);

        await _tap(tester, 'tasks-create');

        await _tap(tester, 'task-editor-cancel');

        expect(repository.createCalls, 0);
        expect(repository.updateCalls, 0);

        expect(
          find.byKey(
            const ValueKey('task-editor'),
          ),
          findsNothing,
        );

        expect(tester.takeException(), isNull);
      },
    );

    testWidgets(
      'dirty task can keep editing without losing its title',
      (tester) async {
        final repository = await _open(tester);

        await _tap(tester, 'tasks-create');

        await _enter(
          tester,
          'title',
          'Preserve this draft',
        );

        await _tap(tester, 'task-editor-cancel');

        expect(
          find.text('Discard changes?'),
          findsOneWidget,
        );

        await _tap(
          tester,
          'task-editor-keep-editing',
        );

        expect(
          find.text('Preserve this draft'),
          findsOneWidget,
        );

        expect(repository.createCalls, 0);

        expect(tester.takeException(), isNull);
      },
    );

    testWidgets(
      'confirmed discard performs no mutation',
      (tester) async {
        final repository = await _open(tester);

        await _tap(tester, 'tasks-create');

        await _enter(
          tester,
          'title',
          'Discard this draft',
        );

        await _tap(tester, 'task-editor-close');

        await _tap(tester, 'task-editor-discard');

        expect(repository.createCalls, 0);

        expect(
          find.byKey(
            const ValueKey('task-editor'),
          ),
          findsNothing,
        );

        expect(tester.takeException(), isNull);
      },
    );

    testWidgets(
      'failed creation retains the draft',
      (tester) async {
        final repository = await _open(tester);

        repository.failCreate = true;

        await _tap(tester, 'tasks-create');

        await _enter(
          tester,
          'title',
          'Retry this task',
        );

        await _tap(tester, 'task-editor-save');

        expect(repository.createCalls, 1);

        expect(
          find.byKey(
            const ValueKey('task-editor'),
          ),
          findsOneWidget,
        );

        expect(
          find.text('Retry this task'),
          findsOneWidget,
        );

        repository.failCreate = false;

        await _tap(tester, 'task-editor-save');

        expect(repository.createCalls, 2);

        expect(
          find.byKey(
            const ValueKey('task-editor'),
          ),
          findsNothing,
        );

        expect(tester.takeException(), isNull);
      },
    );

    testWidgets(
      'advanced task fields are accessible',
      (tester) async {
        await _open(tester);

        await _tap(tester, 'tasks-create');

        final advanced = find.text('Advanced options');

        await tester.ensureVisible(advanced);

        await _frames(tester);

        await tester.tap(advanced);

        await _frames(tester);

        expect(
          find.text('Task type'),
          findsWidgets,
        );

        expect(
          find.text('Life area'),
          findsOneWidget,
        );

        expect(
          find.text('Milestone'),
          findsOneWidget,
        );

        expect(
          find.text('Parent task'),
          findsOneWidget,
        );

        expect(tester.takeException(), isNull);
      },
    );
  });

  group('Phase 21 task editing', () {
    testWidgets(
      'editing preserves identity and revision',
      (tester) async {
        final repository = await _open(tester);

        await _tap(tester, 'task-details-actions');

        await _tap(tester, 'task-details-edit');

        expect(
          find.byKey(
            const ValueKey('task-editor'),
          ),
          findsOneWidget,
        );

        await _enter(
          tester,
          'title',
          'Updated product design',
        );

        await _tap(tester, 'task-editor-save');

        expect(repository.createCalls, 0);

        expect(repository.updateCalls, 1);

        expect(
          repository.updatedRecord?.id,
          'design',
        );

        expect(
          repository.updatedRecord?.revision,
          1,
        );

        expect(
          repository.updatedPayload?['title'],
          'Updated product design',
        );

        expect(
          repository.updatedPayload?['project_id'],
          'finishline',
        );

        expect(
          repository.updatedPayload?['estimate'],
          {
            'minimum_minutes': 360,
            'likely_minutes': 360,
            'maximum_minutes': 360,
          },
        );

        expect(tester.takeException(), isNull);
      },
    );

    testWidgets(
      'clearing an existing deadline sends clear_deadline',
      (tester) async {
        final repository = await _open(tester);

        await _tap(tester, 'task-details-actions');

        await _tap(tester, 'task-details-edit');

        await _tap(
          tester,
          'task-editor-clear-deadline',
        );

        await _tap(
          tester,
          'task-editor-save',
        );

        expect(repository.updateCalls, 1);

        expect(
          repository.updatedPayload?['clear_deadline'],
          isTrue,
        );

        expect(
          repository.updatedPayload?.containsKey(
            'deadline',
          ),
          isFalse,
        );

        expect(tester.takeException(), isNull);
      },
    );

    testWidgets(
      'clearing a project sends clear_project',
      (tester) async {
        final repository = await _open(tester);

        await _tap(tester, 'task-details-actions');

        await _tap(tester, 'task-details-edit');

        await _tap(
          tester,
          'task-relation-clear-project_id',
        );

        await _tap(
          tester,
          'task-editor-save',
        );

        expect(repository.updateCalls, 1);

        expect(
          repository.updatedPayload?['clear_project'],
          isTrue,
        );

        expect(tester.takeException(), isNull);
      },
    );

    testWidgets(
      'failed update retains existing task identity',
      (tester) async {
        final repository = await _open(tester);

        repository.failUpdate = true;

        await _tap(tester, 'task-details-actions');

        await _tap(tester, 'task-details-edit');

        await _enter(
          tester,
          'title',
          'Keep this edit',
        );

        await _tap(tester, 'task-editor-save');

        expect(repository.updateCalls, 1);

        expect(repository.createCalls, 0);

        expect(
          repository.updatedRecord?.id,
          'design',
        );

        expect(
          find.text('Keep this edit'),
          findsOneWidget,
        );

        expect(tester.takeException(), isNull);
      },
    );
  });

  group('Phase 21 responsive editor', () {
    for (final size in const [
      Size(320, 568),
      Size(360, 800),
      Size(390, 844),
      Size(412, 915),
      Size(844, 390),
      Size(768, 1024),
      Size(1024, 768),
      Size(1280, 720),
      Size(1440, 900),
      Size(1920, 1080),
    ]) {
      for (final brightness in Brightness.values) {
        testWidgets(
          '${size.width}x${size.height} '
          '${brightness.name}',
          (tester) async {
            await _open(
              tester,
              size: size,
              platform: size.width < 900
                  ? TargetPlatform.android
                  : TargetPlatform.windows,
              brightness: brightness,
            );

            await _tap(tester, 'tasks-create');

            final editor = find.byKey(
              const ValueKey('task-editor'),
            );

            expect(editor, findsOneWidget);

            expect(
              tester.getSize(editor).width,
              lessThanOrEqualTo(size.width),
            );

            final save = find.byKey(
              const ValueKey('task-editor-save'),
            );

            await tester.ensureVisible(save);

            await _frames(tester);

            expect(
              save.hitTestable(),
              findsOneWidget,
            );

            expect(tester.takeException(), isNull);
          },
        );
      }
    }

    for (final scale in [1.3, 1.5, 2.0]) {
      testWidgets(
        'Android accessibility scale $scale',
        (tester) async {
          await _open(
            tester,
            size: _android,
            platform: TargetPlatform.android,
            textScale: scale,
          );

          await _tap(tester, 'tasks-create');

          final save = find.byKey(
            const ValueKey('task-editor-save'),
          );

          await tester.ensureVisible(save);

          await _frames(tester);

          expect(
            save.hitTestable(),
            findsOneWidget,
          );

          expect(tester.takeException(), isNull);
        },
      );
    }

    testWidgets(
      'Android keyboard leaves Save reachable',
      (tester) async {
        await _open(
          tester,
          size: _android,
          platform: TargetPlatform.android,
        );

        await _tap(tester, 'tasks-create');

        await _enter(
          tester,
          'title',
          'Keyboard visibility',
        );

        tester.view.viewInsets = const FakeViewPadding(
          bottom: 300,
        );

        addTearDown(tester.view.resetViewInsets);

        await _frames(tester);

        final save = find.byKey(
          const ValueKey('task-editor-save'),
        );

        await tester.ensureVisible(save);

        await _frames(tester);

        expect(
          save.hitTestable(),
          findsOneWidget,
        );

        expect(
          tester.getBottomRight(save).dy,
          lessThanOrEqualTo(
            _android.height - 300,
          ),
        );

        expect(tester.takeException(), isNull);
      },
    );

    testWidgets(
      'Chinese task editor exposes translated sections',
      (tester) async {
        await _open(
          tester,
          locale: const Locale('zh'),
          size: _android,
          platform: TargetPlatform.android,
        );

        await _tap(tester, 'tasks-create');

        expect(
          find.text('任务详情'),
          findsWidgets,
        );

        expect(
          find.text('日程安排'),
          findsOneWidget,
        );

        expect(
          find.text('高级选项'),
          findsOneWidget,
        );

        expect(
          find.text('Advanced options'),
          findsNothing,
        );

        expect(tester.takeException(), isNull);
      },
    );
  });

  for (final platform in [
    TargetPlatform.windows,
    TargetPlatform.android,
  ]) {
    for (final brightness in Brightness.values) {
      for (final state in [
        'details',
        'create',
        'edit',
      ]) {
        final device = platform == TargetPlatform.windows
            ? 'windows'
            : 'android';

        final name =
            '${device}_${brightness.name}_$state';

        testWidgets(
          'Phase 21 golden $name',
          (tester) async {
            await _open(
              tester,
              size: platform == TargetPlatform.windows
                  ? _windows
                  : _android,
              platform: platform,
              brightness: brightness,
            );

            if (state == 'create') {
              await _tap(tester, 'tasks-create');
            } else {
              if (platform == TargetPlatform.android) {
                await _tap(
                  tester,
                  'tasks-row-design',
                );
              }

              if (state == 'edit') {
                await _tap(
                  tester,
                  'task-details-actions',
                );

                await _tap(
                  tester,
                  'task-details-edit',
                );
              }
            }

            await _frames(tester);

            expect(tester.takeException(), isNull);

            await expectLater(
              find.byKey(
                const ValueKey('phase21-boundary'),
              ),
              matchesGoldenFile(
                'goldens/phase21/$name.png',
              ),
            );
          },
        );
      }
    }
  }
}

Future<void> _frames(WidgetTester tester) async {
  await tester.pump();

  await tester.pump(
    const Duration(milliseconds: 16),
  );

  await tester.pump(
    const Duration(milliseconds: 350),
  );

  await tester.pump(
    const Duration(milliseconds: 200),
  );

  await tester.pump();
}

Future<void> _tap(
  WidgetTester tester,
  String key,
) async {
  final finder = find.byKey(ValueKey(key));

  expect(
    finder,
    findsOneWidget,
    reason: 'Missing widget $key',
  );

  await tester.ensureVisible(finder);

  await _frames(tester);

  expect(
    finder.hitTestable(),
    findsOneWidget,
    reason: 'Unreachable widget $key',
  );

  await tester.tap(finder);

  await _frames(tester);

  expect(tester.takeException(), isNull);
}

Future<void> _enter(
  WidgetTester tester,
  String key,
  String value,
) async {
  final finder = find.byKey(ValueKey(key));

  expect(finder, findsOneWidget);

  await tester.ensureVisible(finder);

  await _frames(tester);

  await tester.enterText(finder, value);

  await _frames(tester);

  expect(tester.takeException(), isNull);
}

Future<_Phase21Repository> _open(
  WidgetTester tester, {
  Size size = _windows,
  TargetPlatform platform = TargetPlatform.windows,
  Brightness brightness = Brightness.dark,
  Locale locale = const Locale('en'),
  double textScale = 1,
}) async {
  tester.view.devicePixelRatio = 1;

  tester.view.physicalSize = size;

  addTearDown(tester.view.resetPhysicalSize);

  addTearDown(tester.view.resetDevicePixelRatio);

  final repository = _Phase21Repository();

  final appearance = AppearanceController(
    initial: AppearanceSettings(
      mode: brightness == Brightness.dark
          ? ThemeMode.dark
          : ThemeMode.light,
      motion: MotionPreference.off,
    ),
  );

  addTearDown(appearance.dispose);

  await tester.pumpWidget(
    ProviderScope(
      overrides: [
        workspaceRepositoryProvider.overrideWithValue(
          repository,
        ),
      ],
      child: AppearanceScope(
        controller: appearance,
        child: MaterialApp(
          debugShowCheckedModeBanner: false,
          locale: locale,
          supportedLocales:
              AppLocalizations.supportedLocales,
          localizationsDelegates:
              AppLocalizations.localizationsDelegates,
          theme: AppTheme.build(
            ThemeFamily.champagneGold,
            brightness,
          ).copyWith(
            platform: platform,
          ),
          themeAnimationDuration: Duration.zero,
          builder: (context, child) {
            return MediaQuery(
              data: MediaQuery.of(context).copyWith(
                textScaler: TextScaler.linear(textScale),
              ),
              child: AdaptiveDesignHost(
                child: RepaintBoundary(
                  key: const ValueKey('phase21-boundary'),
                  child: child ??
                      const SizedBox.shrink(),
                ),
              ),
            );
          },
          home: const Scaffold(
            body: SafeArea(
              child: TasksScreen(),
            ),
          ),
        ),
      ),
    ),
  );

  await _frames(tester);

  expect(tester.takeException(), isNull);

  return repository;
}

class _Phase21Repository extends Phase16Repository {
  int createCalls = 0;

  int updateCalls = 0;

  bool failCreate = false;

  bool failUpdate = false;

  JsonObject? createdPayload;

  JsonObject? updatedPayload;

  WorkspaceRecord? updatedRecord;

  @override
  Future<WorkspaceRecord> get(
    WorkspaceKind kind,
    String id,
  ) async {
    if (kind == WorkspaceKind.project) {
      final project = projects.firstWhere(
        (item) => item.id == id,
      );

      return WorkspaceRecord.fromJson(
        WorkspaceKind.project,
        {
          ...project.data,
          'timezone': 'UTC',
        },
      );
    }

    if (kind == WorkspaceKind.task) {
      return tasks.firstWhere(
        (item) => item.id == id,
      );
    }

    return super.get(kind, id);
  }

  @override
  Future<WorkspaceRecord> create(
    WorkspaceKind kind,
    JsonObject fields,
  ) async {
    if (kind != WorkspaceKind.task) {
      return super.create(kind, fields);
    }

    createCalls++;

    createdPayload = Map<String, Object?>.of(fields);

    if (failCreate) {
      throw StateError('Simulated task creation failure');
    }

    final created = WorkspaceRecord.fromJson(
      WorkspaceKind.task,
      {
        ...fields,
        'id': 'phase21-created-$createCalls',
        'revision': 1,
        'status': 'ready',
      },
    );

    tasks.add(created);

    return created;
  }

  @override
  Future<WorkspaceRecord> update(
    WorkspaceRecord record,
    JsonObject fields,
  ) async {
    updateCalls++;

    updatedRecord = record;

    updatedPayload = Map<String, Object?>.of(fields);

    if (failUpdate) {
      throw StateError('Simulated task update failure');
    }

    final result = <String, Object?>{
      ...record.data,
      ...fields,
      'revision': (record.revision ?? 0) + 1,
    };

    for (final field in [
      'project',
      'milestone',
      'life_area',
      'parent_task',
      'deadline',
      'estimate',
    ]) {
      if (fields['clear_$field'] == true) {
        result.remove(
          field == 'deadline' || field == 'estimate'
              ? field
              : '${field}_id',
        );

        result.remove('clear_$field');
      }
    }

    final updated = WorkspaceRecord.fromJson(
      WorkspaceKind.task,
      result,
    );

    final index = tasks.indexWhere(
      (item) => item.id == record.id,
    );

    if (index >= 0) {
      tasks[index] = updated;
    }

    return updated;
  }
}
