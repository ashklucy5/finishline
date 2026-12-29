import 'package:finishline/core/native/workspace_api.dart';
import 'package:finishline/design_system/components/controls.dart';
import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/features/today/presentation/overview_completion.dart';
import 'package:finishline/features/workspace/application/workspace_repository.dart';
import 'package:finishline/features/workspace/domain/workspace_record.dart';
import 'package:finishline/features/workspace/presentation/workspace_form.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  for (final size in const [
    Size(390, 844),
    Size(1440, 900),
  ]) {
    for (final brightness in Brightness.values) {
      final name =
          '${size.width.toInt()}x'
          '${size.height.toInt()} '
          '${brightness.name}';

      testWidgets(
        'Enter a reason and finish the task $name',
        (tester) async {
          final calls =
              <Map<String, Object?>>[];

          await _openForm(
            tester,
            size: size,
            brightness: brightness,
            calls: calls,
          );

          final field = find.byKey(
            const ValueKey(
              'completion-reason-field',
            ),
          );

          final confirm = find.byKey(
            const ValueKey(
              'completion-confirm-exception',
            ),
          );

          expect(field, findsOneWidget);

          expect(confirm, findsOneWidget);

          expect(
            tester.widget<AppButton>(
              confirm,
            ).onPressed,
            isNull,
          );

          await tester.ensureVisible(field);

          await tester.tap(field);

          await tester.pump();

          await tester.enterText(
            field,
            'The client approved the remaining '
            'item separately.',
          );

          await tester.pumpAndSettle();

          expect(
            tester.widget<AppButton>(
              confirm,
            ).onPressed,
            isNotNull,
          );

          await tester.ensureVisible(confirm);

          await tester.pumpAndSettle();

          await tester.tap(confirm);

          await tester.pumpAndSettle();

          expect(calls, hasLength(1));

          expect(
            calls.single['mode'],
            'with_exceptions',
          );

          expect(
            calls.single['explanation'],
            'The client approved the remaining '
            'item separately.',
          );

          expect(
            calls.single['confirmed'],
            isTrue,
          );

          expect(
            calls.single['id'],
            'homepage-ui',
          );

          expect(
            calls.single['revision'],
            1,
          );

          expect(
            find.byType(OverviewCompletion),
            findsNothing,
          );

          expect(
            tester.takeException(),
            isNull,
          );
        },
      );

      testWidgets(
        'Blank explanation cannot be submitted $name',
        (tester) async {
          final calls =
              <Map<String, Object?>>[];

          await _openForm(
            tester,
            size: size,
            brightness: brightness,
            calls: calls,
          );

          final field = find.byKey(
            const ValueKey(
              'completion-reason-field',
            ),
          );

          final confirm = find.byKey(
            const ValueKey(
              'completion-confirm-exception',
            ),
          );

          await tester.enterText(
            field,
            '   ',
          );

          await tester.pumpAndSettle();

          expect(
            tester.widget<AppButton>(
              confirm,
            ).onPressed,
            isNull,
          );

          expect(calls, isEmpty);

          expect(
            tester.takeException(),
            isNull,
          );
        },
      );

      testWidgets(
        'Normal completion needs no reason $name',
        (tester) async {
          final calls =
              <Map<String, Object?>>[];

          await _openForm(
            tester,
            size: size,
            brightness: brightness,
            calls: calls,
            normal: true,
          );

          expect(
            find.byKey(
              const ValueKey(
                'completion-reason-field',
              ),
            ),
            findsNothing,
          );

          final confirm = find.byKey(
            const ValueKey(
              'completion-confirm-normal',
            ),
          );

          expect(confirm, findsOneWidget);

          await tester.ensureVisible(confirm);

          await tester.tap(confirm);

          await tester.pumpAndSettle();

          expect(calls, hasLength(1));

          expect(
            calls.single['mode'],
            'normal',
          );

          expect(
            calls.single['explanation'],
            '',
          );

          expect(
            tester.takeException(),
            isNull,
          );
        },
      );

      testWidgets(
        'Reason remains after a failed save $name',
        (tester) async {
          final calls =
              <Map<String, Object?>>[];

          await _openForm(
            tester,
            size: size,
            brightness: brightness,
            calls: calls,
            failSave: true,
          );

          final field = find.byKey(
            const ValueKey(
              'completion-reason-field',
            ),
          );

          final confirm = find.byKey(
            const ValueKey(
              'completion-confirm-exception',
            ),
          );

          await tester.enterText(
            field,
            'The remaining work is no longer needed.',
          );

          await tester.pumpAndSettle();

          await tester.ensureVisible(confirm);

          await tester.pumpAndSettle();

          await tester.tap(confirm);

          await tester.pumpAndSettle();

          expect(calls, hasLength(1));

          expect(
            find.byType(OverviewCompletion),
            findsOneWidget,
          );

          expect(
            tester
                .widget<TextField>(field)
                .controller
                ?.text,
            'The remaining work is no longer needed.',
          );

          expect(
            tester.widget<AppButton>(
              confirm,
            ).onPressed,
            isNotNull,
          );

          expect(
            tester.takeException(),
            isNull,
          );
        },
      );
    }
  }
}

Future<void> _openForm(
  WidgetTester tester, {
  required Size size,
  required Brightness brightness,
  required List<Map<String, Object?>> calls,
  bool normal = false,
  bool failSave = false,
}) async {
  tester.view.devicePixelRatio = 1;

  tester.view.physicalSize = size;

  addTearDown(
    tester.view.resetDevicePixelRatio,
  );

  addTearDown(
    tester.view.resetPhysicalSize,
  );

  final api = WorkspaceApi(
    actions: const [
      'task.completion_review',
      'task.complete',
    ],
    isCurrent: () => true,
    queue: NativeWorkspaceQueue(
      (action, params) async {
        if (action == 'task.completion_review') {
          return <String, Object?>{
            'completed_required_items':
                normal ? 2 : 1,
            'required_items': 2,
            'can_complete_normally': normal,
            'can_complete_with_exceptions':
                !normal,
          };
        }

        if (action == 'task.complete') {
          calls.add(
            Map<String, Object?>.from(params),
          );

          if (failSave) {
            throw StateError(
              'Unable to save task.',
            );
          }

          return <String, Object?>{
            'id': 'homepage-ui',
            'status': 'completed',
            'revision': 2,
          };
        }

        throw StateError(
          'Unexpected operation $action',
        );
      },
    ),
  );

  final repository = WorkspaceRepository(api);

  final task = WorkspaceRecord.fromJson(
    WorkspaceKind.task,
    {
      'id': 'homepage-ui',
      'title': 'Homepage UI',
      'status': 'in_progress',
      'revision': 1,
    },
  );

  await tester.pumpWidget(
    MaterialApp(
      theme: AppTheme.build(
        ThemeFamily.values.first,
        brightness,
      ),
      home: Scaffold(
        body: Builder(
          builder: (context) {
            return Center(
              child: ElevatedButton(
                onPressed: () {
                  workspaceOverlay<bool>(
                    context,
                    OverviewCompletion(
                      repository: repository,
                      task: task,
                    ),
                  );
                },
                child: const Text(
                  'Open completion',
                ),
              ),
            );
          },
        ),
      ),
    ),
  );

  await tester.tap(
    find.text('Open completion'),
  );

  await tester.pumpAndSettle();
}
