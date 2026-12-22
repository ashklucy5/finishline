import 'dart:async';

import 'package:finishline/core/native/native_protocol.dart';
import 'package:finishline/core/native/workspace_api.dart';
import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/theme/appearance.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/features/workspace/application/workspace_repository.dart';
import 'package:finishline/features/workspace/domain/workspace_record.dart';
import 'package:finishline/features/workspace/presentation/workspace_fields.dart';
import 'package:finishline/features/workspace/presentation/workspace_screen.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

const projectId = '019abcde-0001-7000-8000-000000000001';

JsonObject projectRecord({
  String title = 'Research project',
  int revision = 1,
}) => {
  'id': projectId,
  'title': title,
  'description': 'Research workspace',
  'status': 'planning',
  'priority': 2,
  'timezone': 'UTC',
  'revision': revision,
  'deleted_at': null,
};

void main() {
  test('native workspace requests are serialized', () async {
    final first = Completer<Object?>();

    final calls = <String>[];

    final queue = NativeWorkspaceQueue((action, params) async {
      calls.add(action);

      if (action == 'project.list') {
        return first.future;
      }

      return <Object?>[];
    });

    final api = WorkspaceApi(
      queue: queue,
      actions: ['project.list', 'task.list'],
      isCurrent: () => true,
    );

    final projects = api.call('project.list');
    final tasks = api.call('task.list');

    await Future<void>.delayed(Duration.zero);

    expect(calls, ['project.list']);

    first.complete(<Object?>[]);

    await projects;
    await tasks;

    expect(calls, ['project.list', 'task.list']);
  });

  test('obsolete queued requests cannot reach a new connection', () async {
    var current = true;

    final first = Completer<Object?>();

    final calls = <String>[];

    final queue = NativeWorkspaceQueue((action, params) {
      calls.add(action);
      return first.future;
    });

    final api = WorkspaceApi(
      queue: queue,
      actions: ['project.list', 'task.list'],
      isCurrent: () => current,
    );

    final projects = api.call('project.list');
    final tasks = api.call('task.list');

    final projectExpectation = expectLater(
      projects,
      throwsA(isA<NativeFailure>()),
    );

    final taskExpectation = expectLater(tasks, throwsA(isA<NativeFailure>()));

    await Future<void>.delayed(Duration.zero);

    current = false;
    first.complete(<Object?>[]);

    await projectExpectation;
    await taskExpectation;

    expect(calls, ['project.list']);
  });

  test('project update preserves the exact source revision', () async {
    JsonObject? submitted;

    final repository = WorkspaceRepository(
      WorkspaceApi(
        queue: NativeWorkspaceQueue((action, params) async {
          submitted = params;

          return projectRecord(title: 'Updated project', revision: 4);
        }),
        actions: ['project.update'],
        isCurrent: () => true,
      ),
    );

    final original = WorkspaceRecord.fromJson(
      WorkspaceKind.project,
      projectRecord(revision: 3),
    );

    final updated = await repository.update(original, {
      'title': 'Updated project',
    });

    expect(submitted?['id'], projectId);
    expect(submitted?['revision'], 3);
    expect(updated.revision, 4);
  });

  test('missing canonical revision is rejected', () {
    final invalid = projectRecord()..remove('revision');

    expect(
      () => WorkspaceRecord.fromJson(WorkspaceKind.project, invalid),
      throwsA(isA<NativeFailure>()),
    );
  });

  test('clearing task relations does not restore previous associations', () {
    final task = WorkspaceRecord.fromJson(WorkspaceKind.task, {
      'id': '019abcde-0002-7000-8000-000000000002',
      'title': 'Draft',
      'revision': 2,
      'project_id': projectId,
      'estimate': {'likely_minutes': 30},
    });

    final payload = buildWorkspacePayload(
      const WorkspaceLocation(WorkspaceKind.task),
      task,
      {'title': 'Draft', 'project_id': null, 'estimate.likely_minutes': null},
    );

    expect(payload['clear_project'], true);
    expect(payload['clear_estimate'], true);
    expect(payload.containsKey('project_id'), false);
  });

  test('capture approval preserves the reviewed identity', () async {
    JsonObject? submitted;

    final repository = WorkspaceRepository(
      WorkspaceApi(
        queue: NativeWorkspaceQueue((action, params) async {
          submitted = params;
          return {'project_id': projectId};
        }),
        actions: ['capture.approve'],
        isCurrent: () => true,
      ),
    );

    final reviewed = ReviewedCapture(
      captureId: 'capture-id',
      timeZone: 'UTC',
      report: {
        'plan': {
          'source': {'id': 'capture-id'},
          'timezone': 'UTC',
          'digest': 'reviewed-digest',
          'review': {'title': 'Reviewed objective'},
          'proposal': {
            'id': 'proposal-id',
            'revision': 2,
            'tasks': <Object?>[],
            'clarification': {'questions': <Object?>[]},
          },
        },
      },
    );

    await repository.approveCapture(reviewed);

    expect(submitted?['proposal_id'], 'proposal-id');
    expect(submitted?['revision'], 2);
    expect(submitted?['digest'], 'reviewed-digest');
    expect(submitted?['confirmed'], true);
    expect(submitted?['input'], {'title': 'Reviewed objective'});
  });

  for (final family in ThemeFamily.values) {
    for (final size in const [Size(390, 844), Size(1440, 900)]) {
      testWidgets('workspace renders ${family.name} at ${size.width}', (
        tester,
      ) async {
        tester.view.devicePixelRatio = 1;
        tester.view.physicalSize = size;

        addTearDown(tester.view.resetDevicePixelRatio);
        addTearDown(tester.view.resetPhysicalSize);

        final repository = WorkspaceRepository(
          WorkspaceApi(
            queue: NativeWorkspaceQueue((action, params) async {
              return [projectRecord()];
            }),
            actions: ['project.list'],
            isCurrent: () => true,
          ),
        );

        await tester.pumpWidget(
          ProviderScope(
            overrides: [
              workspaceRepositoryProvider.overrideWithValue(repository),
            ],
            child: AppearanceHost(
              initial: AppearanceSettings(
                family: family,
                motion: MotionPreference.off,
              ),
              builder: (context, appearance) {
                return MaterialApp(
                  theme: AppTheme.dark(appearance.family),
                  home: const Scaffold(
                    body: SafeArea(child: WorkspaceScreen()),
                  ),
                );
              },
            ),
          ),
        );

        await tester.pumpAndSettle();

        expect(find.text('Research project'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });
    }
  }
}
