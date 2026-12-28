import 'package:finishline/core/configuration/time_zone_preferences.dart';
import 'package:finishline/core/native/workspace_api.dart';
import 'package:finishline/design_system/components/date_input.dart';
import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/features/workspace/application/workspace_repository.dart';
import 'package:finishline/features/workspace/domain/workspace_record.dart';
import 'package:finishline/features/workspace/presentation/workspace_fields.dart';
import 'package:finishline/features/workspace/presentation/workspace_form.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

const projectId = '019abcde-0001-7000-8000-000000000001';

WorkspaceRepository _repository() {
  const project = <String, Object?>{
    'id': projectId,
    'title': 'Tokyo project',
    'revision': 1,
    'status': 'planning',
    'timezone': 'Asia/Tokyo',
  };

  return WorkspaceRepository(
    WorkspaceApi(
      queue: NativeWorkspaceQueue((action, params) async {
        if (action == 'project.get') {
          expect(params['id'], projectId);
          return project;
        }

        if (action == 'project.list') {
          return [project];
        }

        throw StateError('Unexpected operation: $action');
      }),
      actions: const ['project.get', 'project.list'],
      isCurrent: () => true,
    ),
  );
}

List<WorkspaceField> _taskFields() {
  return fieldsFor(WorkspaceKind.task)
      .where(
        (field) =>
            field.key == 'project_id' ||
            field.key == 'estimate.likely_minutes' ||
            field.key.startsWith('deadline.'),
      )
      .toList();
}

Future<void> _openForm(
  WidgetTester tester, {
  required List<WorkspaceField> fields,
  required Future<void> Function(JsonObject) onSave,
  JsonObject initial = const {},
  String? initialProject,
}) async {
  tester.view.devicePixelRatio = 1;
  tester.view.physicalSize = const Size(1200, 1000);

  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);

  final controller = TimeZoneController(
    initial: const TimeZonePreferences(
      mode: TimeZoneMode.manual,
      manualZone: 'Asia/Shanghai',
    ),
  );

  addTearDown(controller.dispose);

  await tester.pumpWidget(
    ProviderScope(
      child: TimeZoneScope(
        controller: controller,
        child: MaterialApp(
          theme: AppTheme.dark(ThemeFamily.champagneGold),
          home: Scaffold(
            body: Builder(
              builder: (context) {
                return TextButton(
                  onPressed: () async {
                    await workspaceOverlay<bool>(
                      context,
                      WorkspaceForm(
                        title: 'Test workspace form',
                        repository: _repository(),
                        fields: fields,
                        initial: initial,
                        projectId: initialProject,
                        onSave: onSave,
                      ),
                    );
                  },
                  child: const Text('Open form'),
                );
              },
            ),
          ),
        ),
      ),
    ),
  );

  await tester.tap(find.text('Open form'));
  await tester.pumpAndSettle();
}

String _formZone(WidgetTester tester) {
  final input = tester.widget<AppTimeZoneInput>(find.byType(AppTimeZoneInput));

  return input.value;
}

Future<void> _save(WidgetTester tester) async {
  final button = find.widgetWithText(FilledButton, 'Save');

  await tester.ensureVisible(button);
  await tester.tap(button);
  await tester.pumpAndSettle();
}

Future<void> _enterSpecificDeadline(WidgetTester tester, String zone) async {
  final mode = find.text('Set a specific time');

  await tester.ensureVisible(mode);
  await tester.tap(mode);
  await tester.pumpAndSettle();

  final field = find.byKey(ValueKey('deadline.due_at:$zone'));

  await tester.ensureVisible(field);

  await tester.enterText(field, '2027-1-2 9:30');
}

void main() {
  testWidgets('new project uses the application default', (tester) async {
    JsonObject? submitted;

    await _openForm(
      tester,
      fields: fieldsFor(WorkspaceKind.project),
      onSave: (values) async {
        submitted = values;
      },
    );

    expect(_formZone(tester), 'Asia/Shanghai');

    await tester.enterText(
      find.byKey(const ValueKey('title')),
      'Product launch',
    );

    final start = find.byKey(const ValueKey('start_date'));

    await tester.ensureVisible(start);

    await tester.enterText(start, '2027-1-2');

    await _save(tester);

    expect(submitted, isNotNull);
    expect(submitted!['timezone'], 'Asia/Shanghai');

    expect(submitted!['start_date'], '2027-01-02T00:00:00Z');

    expect(tester.takeException(), isNull);
  });

  testWidgets('standalone task uses the application default', (tester) async {
    JsonObject? submitted;

    await _openForm(
      tester,
      fields: _taskFields(),
      onSave: (values) async {
        submitted = values;
      },
    );

    expect(_formZone(tester), 'Asia/Shanghai');

    await _enterSpecificDeadline(tester, 'Asia/Shanghai');

    await _save(tester);

    expect(submitted, isNotNull);

    expect(
      DateTime.parse(submitted!['deadline.due_at'] as String),
      DateTime.utc(2027, 1, 2, 1, 30),
    );

    expect(submitted!.containsKey('@time_zone'), isFalse);

    expect(tester.takeException(), isNull);
  });

  testWidgets('project task inherits the saved project zone', (tester) async {
    JsonObject? submitted;

    await _openForm(
      tester,
      fields: _taskFields(),
      initial: const {'project_id': projectId},
      initialProject: projectId,
      onSave: (values) async {
        submitted = values;
      },
    );

    expect(_formZone(tester), 'Asia/Tokyo');
    expect(find.text('Inherited from project'), findsOneWidget);

    await _enterSpecificDeadline(tester, 'Asia/Tokyo');

    await _save(tester);

    expect(submitted, isNotNull);
    expect(submitted!['project_id'], projectId);

    expect(
      DateTime.parse(submitted!['deadline.due_at'] as String),
      DateTime.utc(2027, 1, 2, 0, 30),
    );

    expect(tester.takeException(), isNull);
  });

  testWidgets('changing project does not silently reinterpret entered times', (
    tester,
  ) async {
    JsonObject? submitted;

    await _openForm(
      tester,
      fields: _taskFields(),
      onSave: (values) async {
        submitted = values;
      },
    );

    await _enterSpecificDeadline(tester, 'Asia/Shanghai');

    final selectProject = find.text('Select project');

    await tester.ensureVisible(selectProject);
    await tester.tap(selectProject);
    await tester.pumpAndSettle();

    await tester.tap(find.text('Tokyo project'));
    await tester.pumpAndSettle();

    // The user already entered a specific local time.
    expect(_formZone(tester), 'Asia/Shanghai');

    expect(
      find.text('Entered times keep their previous time zone.'),
      findsOneWidget,
    );

    // Explicitly opting into the new project zone is allowed.
    final reset = find.text('Use project time zone');

    await tester.ensureVisible(reset);
    await tester.tap(reset);
    await tester.pumpAndSettle();

    expect(_formZone(tester), 'Asia/Tokyo');

    await _save(tester);

    expect(submitted, isNotNull);

    expect(
      DateTime.parse(submitted!['deadline.due_at'] as String),
      DateTime.utc(2027, 1, 2, 0, 30),
    );

    expect(tester.takeException(), isNull);
  });

  testWidgets('existing recurrence keeps its saved zone', (tester) async {
    JsonObject? submitted;

    await _openForm(
      tester,
      fields: fieldsFor(WorkspaceKind.recurrence),
      initialProject: projectId,
      initial: const {
        'schedule': {
          'start_date': '2027-01-01',
          'local_time': '09:00',
          'time_zone': 'Asia/Dhaka',
        },
      },
      onSave: (values) async {
        submitted = values;
      },
    );

    expect(_formZone(tester), 'Asia/Dhaka');

    await _save(tester);

    expect(submitted, isNotNull);

    expect(submitted!['schedule.time_zone'], 'Asia/Dhaka');

    expect(tester.takeException(), isNull);
  });
}
