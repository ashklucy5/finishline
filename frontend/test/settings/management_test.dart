import 'dart:convert';

import 'package:finishline/core/native/workspace_api.dart';
import 'package:finishline/features/planning/application/planning_defaults.dart';
import 'package:finishline/features/planning/domain/planning_data.dart';
import 'package:finishline/features/settings/management_repository.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  group('Management repository', () {
    test('saving a provider key only calls credential storage', () async {
      final actions = <String>[];

      final repository = ManagementRepository(
        WorkspaceApi(
          queue: NativeWorkspaceQueue((action, params) async {
            actions.add(action);

            expect(params['provider'], 'groq');
            expect(params['confirmed'], true);

            expect(
              utf8.decode(base64Decode(params['api_key'] as String)),
              'fixture-key',
            );

            return {
              'providers': [
                {'provider': 'groq', 'configured': true},
              ],
              'order': ['groq'],
            };
          }),
          actions: const ['settings.provider.save'],
          isCurrent: () => true,
        ),
      );

      await repository.saveCredential('groq', 'fixture-key');

      expect(actions, ['settings.provider.save']);
    });

    test('evaluation includes exact reviewed revision and digest', () async {
      final repository = ManagementRepository(
        WorkspaceApi(
          queue: NativeWorkspaceQueue((action, params) async {
            expect(action, 'objective.evaluate');
            expect(params['id'], 'draft-id');
            expect(params['revision'], 4);
            expect(params['request_digest'], 'reviewed-digest');
            expect(params['confirmed'], true);

            expect(params['grants'], [
              {'provider': 'groq'},
            ]);

            return {'revision': 5};
          }),
          actions: const ['objective.evaluate'],
          isCurrent: () => true,
        ),
      );

      final result = await repository.evaluate(
        {'id': 'draft-id', 'revision': 4, 'request_digest': 'reviewed-digest'},
        [
          {'provider': 'groq'},
        ],
      );

      expect(result['revision'], 5);
    });

    test('proposal approval does not request AI evaluation', () async {
      final actions = <String>[];

      final repository = ManagementRepository(
        WorkspaceApi(
          queue: NativeWorkspaceQueue((action, params) async {
            actions.add(action);

            expect(params['digest'], 'proposal-digest');
            expect(params['route'], 'route_001');
            expect(params['confirmed'], true);

            return {'status': 'approved'};
          }),
          actions: const ['objective.approve'],
          isCurrent: () => true,
        ),
      );

      await repository.approve({
        'id': 'draft-id',
        'revision': 2,
        'proposal_digest': 'proposal-digest',
      }, 'route_001');

      expect(actions, ['objective.approve']);
    });
  });

  group('Planning defaults', () {
    test('preferences round trip without scheduled date', () {
      const value = PlanningPreferences(
        start: '2027-01-01 09:00',
        maxFocusMinutes: 90,
        bufferBeforeMinutes: 10,
        breakAfterMinutes: 15,
      );

      final restored = PlanningDefaultsStore.decode(
        PlanningDefaultsStore.encode(value),
      );

      expect(restored.start, isEmpty);
      expect(restored.maxFocusMinutes, 90);
      expect(restored.bufferBeforeMinutes, 10);
      expect(restored.breakAfterMinutes, 15);
    });

    test('rejects invalid durations', () {
      expect(
        () => PlanningDefaultsStore.decode('''
          {
            "version": 1,
            "max_focus_minutes": -1,
            "buffer_before_minutes": 10,
            "break_after_minutes": 15
          }
          '''),
        throwsFormatException,
      );
    });
  });
}
