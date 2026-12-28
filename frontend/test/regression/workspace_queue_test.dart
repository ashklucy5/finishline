import 'dart:async';

import 'package:finishline/core/native/native_protocol.dart';
import 'package:finishline/core/native/workspace_api.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  group('Workspace native queue regression', () {
    test('native operations execute sequentially', () async {
      final started = Completer<void>();
      final release = Completer<void>();

      final events = <String>[];

      final queue = NativeWorkspaceQueue((action, params) async {
        events.add('start:$action');

        if (action == 'project.list') {
          started.complete();
          await release.future;
        }

        events.add('end:$action');

        return action;
      });

      final first = queue.execute('project.list', const {}, () => true);

      final second = queue.execute('task.list', const {}, () => true);

      await started.future;

      expect(events, ['start:project.list']);

      release.complete();

      expect(await first, 'project.list');
      expect(await second, 'task.list');

      expect(events, [
        'start:project.list',
        'end:project.list',
        'start:task.list',
        'end:task.list',
      ]);
    });

    test('failed operations do not permanently block the queue', () async {
      final queue = NativeWorkspaceQueue((action, params) async {
        if (action == 'task.get') {
          throw const NativeFailure('not_found', 'Task unavailable');
        }

        return 'available';
      });

      await expectLater(
        queue.execute('task.get', const {}, () => true),
        throwsA(
          isA<NativeFailure>().having(
            (error) => error.code,
            'code',
            'not_found',
          ),
        ),
      );

      final result = await queue.execute('project.list', const {}, () => true);

      expect(result, 'available');
    });

    test('obsolete sessions never reach the transport', () async {
      var calls = 0;

      final queue = NativeWorkspaceQueue((action, params) async {
        calls++;
        return null;
      });

      await expectLater(
        queue.execute('task.create', const {}, () => false),
        throwsA(
          isA<NativeFailure>().having(
            (error) => error.code,
            'code',
            'session_changed',
          ),
        ),
      );

      expect(calls, 0);
    });

    test('results from replaced sessions are rejected', () async {
      var current = true;

      final started = Completer<void>();
      final release = Completer<void>();

      final queue = NativeWorkspaceQueue((action, params) async {
        started.complete();

        await release.future;

        return 'obsolete result';
      });

      final operation = queue.execute('graph.map', const {}, () => current);

      await started.future;

      current = false;

      final verification = expectLater(
        operation,
        throwsA(
          isA<NativeFailure>().having(
            (error) => error.code,
            'code',
            'session_changed',
          ),
        ),
      );

      release.complete();

      await verification;
    });

    test('unsupported actions are rejected locally', () async {
      var calls = 0;

      final api = WorkspaceApi(
        queue: NativeWorkspaceQueue((action, params) async {
          calls++;
          return null;
        }),
        actions: const ['project.list'],
        isCurrent: () => true,
      );

      expect(api.supports('project.list'), isTrue);
      expect(api.supports('task.create'), isFalse);

      await expectLater(
        api.call('task.create'),
        throwsA(
          isA<NativeFailure>().having(
            (error) => error.code,
            'code',
            'unknown_action',
          ),
        ),
      );

      expect(calls, 0);
    });

    test('disconnected sessions reject requests', () async {
      var calls = 0;

      final api = WorkspaceApi(
        queue: NativeWorkspaceQueue((action, params) async {
          calls++;
          return null;
        }),
        actions: const ['project.list'],
        isCurrent: () => false,
      );

      await expectLater(
        api.call('project.list'),
        throwsA(
          isA<NativeFailure>().having(
            (error) => error.code,
            'code',
            'unavailable',
          ),
        ),
      );

      expect(calls, 0);
    });

    test('top-level parameters are captured at submission time', () async {
      final params = <String, Object?>{'title': 'Original title'};

      final api = WorkspaceApi(
        queue: NativeWorkspaceQueue((action, request) async {
          return request['title'];
        }),
        actions: const ['task.create'],
        isCurrent: () => true,
      );

      final pending = api.call('task.create', params);

      params['title'] = 'Changed title';

      expect(await pending, 'Original title');
    });
  });
}
