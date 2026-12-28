import 'package:finishline/core/native/workspace_api.dart';
import 'package:finishline/design_system/components/date_input.dart';
import 'package:finishline/design_system/components/effort_input.dart';
import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/features/workspace/application/workspace_changes.dart';
import 'package:finishline/features/workspace/application/workspace_repository.dart';
import 'package:finishline/features/workspace/domain/task_form_validation.dart';
import 'package:finishline/features/workspace/domain/workspace_record.dart';
import 'package:finishline/features/workspace/presentation/workspace_fields.dart';
import 'package:finishline/features/workspace/presentation/workspace_form.dart';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  group('Effort input', () {
    test('converts hours into exact minutes', () {
      expect(parseEffortMinutes('1.5', EffortUnit.hours), 90);

      expect(parseEffortMinutes('2.25', EffortUnit.hours), 135);

      expect(parseEffortMinutes('1h 31m', EffortUnit.hours), 91);

      expect(parseEffortMinutes('0', EffortUnit.minutes), 0);

      expect(parseEffortMinutes('', EffortUnit.hours), isNull);
    });

    test('unit conversions preserve original duration', () {
      for (final minutes in [0, 1, 59, 60, 91, 1440]) {
        final formatted = formatEffortMinutes(minutes, EffortUnit.hours);

        expect(parseEffortMinutes(formatted, EffortUnit.hours), minutes);
      }
    });

    test('rejects invalid durations', () {
      expect(
        () => parseEffortMinutes('-1', EffortUnit.minutes),
        throwsFormatException,
      );

      expect(
        () => parseEffortMinutes('1.333', EffortUnit.hours),
        throwsFormatException,
      );
    });
  });

  group('Calendar input', () {
    test('valid calendar dates are preserved', () {
      expect(calendarDateText(parseCalendarDate('2028-02-29')), '2028-02-29');
    });

    test('invalid dates are rejected', () {
      expect(() => parseCalendarDate('2027-02-29'), throwsFormatException);

      expect(calendarDateText(parseCalendarDate('2027-2-01')), '2027-02-01');
    });
  });

  group('Task form validation', () {
    test('accepts a likely-only estimate', () {
      final values = <String, Object?>{'estimate.likely_minutes': 60};

      expect(() => validateTaskForm(values), returnsNormally);
    });

    test('rejects an incomplete effort range', () {
      expect(
        () => validateTaskForm({'estimate.minimum_minutes': 30}),
        throwsFormatException,
      );
    });

    test('rejects an incorrectly ordered range', () {
      expect(
        () => validateTaskForm({
          'estimate.minimum_minutes': 90,
          'estimate.likely_minutes': 60,
          'estimate.maximum_minutes': 120,
        }),
        throwsFormatException,
      );
    });

    test('uses the existing flexible deadline default', () {
      final input = <String, Object?>{
        'estimate.minimum_minutes': 30,
        'estimate.likely_minutes': 60,
        'estimate.maximum_minutes': 90,
        'deadline.due_date': '2027-01-01',
      };

      validateTaskForm(input);

      expect(input['deadline.kind'], 'flexible');
    });

    test('rejects simultaneous date and timestamp', () {
      expect(
        () => validateTaskForm({
          'deadline.due_date': '2027-01-01',
          'deadline.due_at': '2027-01-01T01:00:00Z',
        }),
        throwsFormatException,
      );
    });

    test('rejects flexible boundary for hard deadline', () {
      expect(
        () => validateTaskForm({
          'deadline.kind': 'hard',
          'deadline.due_date': '2027-01-01',
          'deadline.flexible_until': '2027-01-02T01:00:00Z',
        }),
        throwsFormatException,
      );
    });

    test('preserves canonical project relationship', () {
      const projectId = '019abcde-0001-7000-8000-000000000001';

      final input = <String, Object?>{
        'title': 'Build software',
        'project_id': projectId,
        'estimate.minimum_minutes': 60,
        'estimate.likely_minutes': 90,
        'estimate.maximum_minutes': 120,
        'deadline.due_date': '2027-01-01',
      };

      validateTaskForm(input);

      final payload = buildWorkspacePayload(
        const WorkspaceLocation(WorkspaceKind.task),
        null,
        input,
      );

      expect(payload['project_id'], projectId);

      expect(payload['estimate'], {
        'minimum_minutes': 60,
        'likely_minutes': 90,
        'maximum_minutes': 120,
      });

      expect(payload['deadline'], {
        'due_date': '2027-01-01',
        'kind': 'flexible',
      });
    });
  });

  for (final family in ThemeFamily.values) {
    for (final size in const [Size(390, 844), Size(1440, 900)]) {
      testWidgets('creates project from empty picker '
          '${family.name} at ${size.width}', (tester) async {
        tester.view.devicePixelRatio = 1;
        tester.view.physicalSize = size;

        addTearDown(tester.view.resetDevicePixelRatio);

        addTearDown(tester.view.resetPhysicalSize);

        JsonObject? submitted;

        WorkspaceRecord? selected;

        const projectId = '019abcde-0001-7000-8000-000000000001';

        final repository = WorkspaceRepository(
          WorkspaceApi(
            queue: NativeWorkspaceQueue((action, params) async {
              if (action == 'project.list') {
                return <Object?>[];
              }

              if (action == 'project.create') {
                submitted = params;

                return {
                  ...params,
                  'id': projectId,
                  'revision': 1,
                  'status': 'planning',
                };
              }

              throw StateError('Unexpected native operation: $action');
            }),
            actions: const ['project.list', 'project.create'],
            isCurrent: () => true,
          ),
        );

        final container = ProviderContainer();

        addTearDown(container.dispose);

        await tester.pumpWidget(
          UncontrolledProviderScope(
            container: container,
            child: MaterialApp(
              theme: AppTheme.dark(family),
              home: Scaffold(
                body: Builder(
                  builder: (context) {
                    return TextButton(
                      onPressed: () async {
                        selected = await workspaceOverlay<WorkspaceRecord>(
                          context,
                          WorkspaceRecordPicker(
                            repository: repository,
                            location: const WorkspaceLocation(
                              WorkspaceKind.project,
                            ),
                          ),
                        );
                      },
                      child: const Text('Open picker'),
                    );
                  },
                ),
              ),
            ),
          ),
        );

        await tester.tap(find.text('Open picker'));

        await tester.pumpAndSettle();

        await tester.tap(find.text('Create project'));

        await tester.pumpAndSettle();

        await tester.enterText(
          find.byKey(const ValueKey('title')),
          'FINISHLINE',
        );

        final save = find.widgetWithText(FilledButton, 'Create project').last;

        await tester.ensureVisible(save);

        await tester.tap(save);

        await tester.pumpAndSettle();

        expect(submitted?['title'], 'FINISHLINE');

        expect(submitted?['timezone'], 'UTC');

        expect(selected?.id, projectId);

        expect(container.read(workspaceChangesProvider), 1);

        expect(tester.takeException(), isNull);
      });
    }
  }
}
