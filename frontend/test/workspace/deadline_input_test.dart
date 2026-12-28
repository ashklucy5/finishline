import 'package:finishline/core/native/workspace_api.dart';
import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/features/workspace/application/workspace_repository.dart';
import 'package:finishline/features/workspace/domain/workspace_record.dart';
import 'package:finishline/features/workspace/presentation/workspace_fields.dart';
import 'package:finishline/features/workspace/presentation/workspace_form.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  for (final specific in [false, true]) {
    testWidgets('task deadline submits only one representation: '
        '${specific ? 'specific time' : 'date only'}', (tester) async {
      tester.view.devicePixelRatio = 1;
      tester.view.physicalSize = const Size(1200, 1000);

      addTearDown(tester.view.resetPhysicalSize);
      addTearDown(tester.view.resetDevicePixelRatio);

      JsonObject? submitted;

      final repository = WorkspaceRepository(
        WorkspaceApi(
          queue: NativeWorkspaceQueue((action, params) async {
            throw StateError('Unexpected operation: $action');
          }),
          actions: const [],
          isCurrent: () => true,
        ),
      );

      final fields = fieldsFor(WorkspaceKind.task)
          .where(
            (field) =>
                field.key.startsWith('deadline.') ||
                field.key == 'estimate.likely_minutes',
          )
          .toList();

      await tester.pumpWidget(
        MaterialApp(
          theme: AppTheme.dark(ThemeFamily.sunriseCoral),
          home: Scaffold(
            body: Builder(
              builder: (context) {
                return TextButton(
                  onPressed: () async {
                    await workspaceOverlay<bool>(
                      context,
                      WorkspaceForm(
                        title: 'Create task',
                        repository: repository,
                        fields: fields,
                        onSave: (values) async {
                          submitted = buildWorkspacePayload(
                            const WorkspaceLocation(WorkspaceKind.task),
                            null,
                            values,
                          );
                        },
                      ),
                    );
                  },
                  child: const Text('Open form'),
                );
              },
            ),
          ),
        ),
      );

      await tester.tap(find.text('Open form'));
      await tester.pumpAndSettle();

      final dateField = find.byKey(const ValueKey('deadline.due_date'));

      await tester.ensureVisible(dateField);
      await tester.enterText(dateField, '2027-1-2');

      final mode = find.text('Set a specific time');

      await tester.ensureVisible(mode);
      await tester.tap(mode);
      await tester.pumpAndSettle();

      final timedField = find.byKey(const ValueKey('deadline.due_at:UTC'));

      expect(dateField, findsNothing);
      expect(timedField, findsOneWidget);

      await tester.ensureVisible(timedField);

      await tester.enterText(timedField, '2027-1-2 9:30');

      if (!specific) {
        await tester.ensureVisible(mode);
        await tester.tap(mode);
        await tester.pumpAndSettle();

        expect(timedField, findsNothing);
        expect(dateField, findsOneWidget);
      }

      final save = find.widgetWithText(FilledButton, 'Save');

      await tester.ensureVisible(save);
      await tester.tap(save);
      await tester.pumpAndSettle();

      expect(submitted, isNotNull);

      final deadline = submitted!['deadline'] as Map<String, Object?>;

      expect(deadline['kind'], 'flexible');

      if (specific) {
        expect(deadline.containsKey('due_date'), isFalse);

        expect(
          DateTime.parse(deadline['due_at'] as String),
          DateTime.utc(2027, 1, 2, 9, 30),
        );
      } else {
        expect(deadline.containsKey('due_at'), isFalse);
        expect(deadline['due_date'], '2027-01-02');
      }

      expect(submitted!.containsKey('@time_zone'), isFalse);

      expect(tester.takeException(), isNull);
    });
  }
}
