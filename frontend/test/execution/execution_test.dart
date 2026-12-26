import 'package:finishline/features/execution/application/execution_repository.dart';
import 'package:finishline/features/execution/application/focus_controller.dart';
import 'package:finishline/features/execution/domain/execution_data.dart';
import 'package:flutter_test/flutter_test.dart';

ExecutionMap sessionFixture({
  String status = 'running',
  int revision = 1,
  int activeMillis = 30000,
  bool includeToken = true,
}) {
  final active = status == 'running' || status == 'paused';

  return {
    'id': 'session-id',
    'task_id': 'task-id',
    'commitment_id': null,
    'planned_minutes': 25,
    'status': status,
    'revision': revision,
    'active_ms': activeMillis,
    'started_at': '2026-12-22T10:00:00Z',
    'observed_at': '2026-12-22T10:00:30Z',
    'lease_expires': active ? '2026-12-22T10:02:30Z' : null,
    'ended_at': active ? null : '2026-12-22T10:00:30Z',
    if (includeToken) 'lease_token': active ? 'lease-token' : null,
  };
}

void main() {
  group('Execution data', () {
    test('Preserves recorded native effort', () {
      final session = FocusSession.fromJson(sessionFixture());

      expect(session.recordedEffort, const Duration(seconds: 30));

      expect(session.status, FocusSessionStatus.running);
    });

    test('Live focus display uses bounded interpolation', () {
      final session = FocusSession.fromJson(sessionFixture());

      final displayed = session.displayEffort(
        sinceObservation: const Duration(seconds: 10),
        foreground: true,
        ownsLease: true,
      );

      expect(displayed, const Duration(seconds: 40));
    });

    test('Live display cannot extend beyond lease expiry', () {
      final session = FocusSession.fromJson(sessionFixture());

      final displayed = session.displayEffort(
        sinceObservation: const Duration(hours: 1),
        foreground: true,
        ownsLease: true,
      );

      expect(displayed, const Duration(minutes: 2, seconds: 30));
    });

    test('Paused sessions accumulate no live effort', () {
      final session = FocusSession.fromJson(sessionFixture(status: 'paused'));

      expect(
        session.displayEffort(
          sinceObservation: const Duration(minutes: 10),
          foreground: true,
          ownsLease: true,
        ),
        const Duration(seconds: 30),
      );
    });

    test('Background sessions accumulate no live effort', () {
      final session = FocusSession.fromJson(sessionFixture());

      expect(
        session.displayEffort(
          sinceObservation: const Duration(minutes: 10),
          foreground: false,
          ownsLease: true,
        ),
        const Duration(seconds: 30),
      );
    });

    test('Unowned sessions accumulate no live effort', () {
      final session = FocusSession.fromJson(
        sessionFixture(includeToken: false),
      );

      expect(
        session.displayEffort(
          sinceObservation: const Duration(minutes: 10),
          foreground: true,
          ownsLease: false,
        ),
        const Duration(seconds: 30),
      );
    });

    test('Ended sessions preserve recorded time', () {
      final session = FocusSession.fromJson(sessionFixture(status: 'ended'));

      expect(session.status.active, isFalse);

      expect(
        session.displayEffort(
          sinceObservation: const Duration(minutes: 10),
          foreground: true,
          ownsLease: false,
        ),
        const Duration(seconds: 30),
      );
    });

    test('Rejects invalid native focus status', () {
      expect(
        () => FocusSession.fromJson(sessionFixture(status: 'unknown')),
        throwsFormatException,
      );
    });

    test('Rejects negative recorded effort', () {
      expect(
        () => FocusSession.fromJson(sessionFixture(activeMillis: -1)),
        throwsFormatException,
      );
    });

    test('Clock formats short and long durations', () {
      expect(executionClock(const Duration(seconds: 65)), '01:05');

      expect(
        executionClock(const Duration(hours: 2, minutes: 5, seconds: 7)),
        '02:05:07',
      );
    });

    test('Optional effort preserves unknown values', () {
      expect(optionalExecutionMinutes(''), isNull);

      expect(optionalExecutionMinutes('0'), 0);

      expect(optionalExecutionMinutes('25'), 25);
    });

    test('Rejects invalid remaining effort', () {
      expect(() => optionalExecutionMinutes('-1'), throwsFormatException);

      expect(
        () => optionalExecutionMinutes('0', minimum: 1),
        throwsFormatException,
      );

      expect(() => optionalExecutionMinutes('unknown'), throwsFormatException);
    });

    test('Validates quiet-hour boundaries', () {
      expect(executionQuietMinute('00:00'), 0);

      expect(executionQuietMinute('23:59'), 1439);

      expect(executionQuietMinute(''), isNull);

      expect(() => executionQuietMinute('24:00'), throwsFormatException);
    });

    test('Explicit timestamps require UTC offsets', () {
      expect(
        executionExplicitInstant('2026-12-22T09:30:00+09:00'),
        '2026-12-22T09:30:00+09:00',
      );

      expect(
        executionExplicitInstant('2026-12-22T00:30:00Z'),
        '2026-12-22T00:30:00Z',
      );

      expect(
        () => executionExplicitInstant('2026-12-22T09:30:00'),
        throwsFormatException,
      );
    });

    test('Rejects normalized invalid calendar dates', () {
      expect(
        () => executionExplicitInstant('2026-02-30T09:30:00Z'),
        throwsFormatException,
      );

      expect(
        () => executionExplicitInstant('2026-12-22T25:30:00Z'),
        throwsFormatException,
      );
    });

    test('Task query equality supports provider caching', () {
      const first = ExecutionTaskQuery(status: 'ready', page: 1);

      const second = ExecutionTaskQuery(status: 'ready', page: 1);

      expect(first, second);
      expect(first.hashCode, second.hashCode);
    });
  });

  group('Execution repository', () {
    test('Preserves task revision and commitment identity', () async {
      String? requestedAction;
      ExecutionMap? requestedParameters;

      final repository = ExecutionRepository(
        request: (action, parameters) async {
          requestedAction = action;
          requestedParameters = parameters;

          return sessionFixture();
        },
        supports: (_) => true,
      );

      await repository.start(
        taskId: 'task-id',
        taskRevision: 7,
        commitmentId: 'commitment-id',
        plannedMinutes: 25,
      );

      expect(requestedAction, 'focus.start');

      expect(requestedParameters, {
        'task_id': 'task-id',
        'task_revision': 7,
        'commitment_id': 'commitment-id',
        'planned_minutes': 25,
      });
    });

    test('Focus change carries exact lease and revision', () async {
      ExecutionMap? requestedParameters;

      final repository = ExecutionRepository(
        request: (action, parameters) async {
          expect(action, 'focus.change');

          requestedParameters = parameters;

          return sessionFixture(status: 'paused', revision: 2);
        },
        supports: (_) => true,
      );

      final first = FocusSession.fromJson(sessionFixture());

      final updated = await repository.change(
        session: first,
        token: 'lease-token',
        action: 'pause',
      );

      expect(requestedParameters, {
        'id': 'session-id',
        'revision': 1,
        'token': 'lease-token',
        'action': 'pause',
      });

      expect(updated.revision, 2);

      expect(updated.status, FocusSessionStatus.paused);
    });
  });

  group('Focus lifecycle', () {
    testWidgets('Loads existing focus without acquiring its lease', (
      tester,
    ) async {
      final repository = ExecutionRepository(
        request: (action, parameters) async {
          expect(action, 'focus.list');

          return [sessionFixture(includeToken: false)];
        },
        supports: (_) => true,
      );

      final controller = FocusController(repository: repository);

      try {
        await controller.refresh();

        expect(controller.loaded, isTrue);
        expect(controller.session, isNotNull);
        expect(controller.ownsLease, isFalse);
        expect(controller.canControl, isFalse);
      } finally {
        controller.dispose();
      }
    });

    testWidgets('Starts and ends an explicitly owned focus session', (
      tester,
    ) async {
      final actions = <String>[];

      final repository = ExecutionRepository(
        request: (action, parameters) async {
          actions.add(action);

          return switch (action) {
            'focus.list' => <ExecutionMap>[],
            'focus.start' => sessionFixture(),
            'focus.change' => sessionFixture(status: 'ended', revision: 2),
            _ => throw StateError('Unexpected action: $action'),
          };
        },
        supports: (_) => true,
      );

      final controller = FocusController(repository: repository);

      try {
        controller.setForeground(true);

        await controller.refresh();

        expect(
          await controller.start(
            taskId: 'task-id',
            taskRevision: 1,
            plannedMinutes: 25,
          ),
          isTrue,
        );

        expect(controller.ownsLease, isTrue);
        expect(controller.session, isNotNull);

        expect(await controller.change('end'), isTrue);

        expect(controller.session, isNull);
        expect(controller.ownsLease, isFalse);

        expect(controller.history.first.status, FocusSessionStatus.ended);

        expect(actions, ['focus.list', 'focus.start', 'focus.change']);
      } finally {
        controller.dispose();
      }
    });

    testWidgets('Background transition closes the owned session', (
      tester,
    ) async {
      final transitions = <String>[];

      final repository = ExecutionRepository(
        request: (action, parameters) async {
          if (action == 'focus.change') {
            transitions.add(parameters.text('action'));

            return sessionFixture(status: 'interrupted', revision: 2);
          }

          return switch (action) {
            'focus.list' => <ExecutionMap>[],
            'focus.start' => sessionFixture(),
            _ => throw StateError('Unexpected action: $action'),
          };
        },
        supports: (_) => true,
      );

      final controller = FocusController(repository: repository);

      try {
        controller.setForeground(true);

        await controller.refresh();

        await controller.start(taskId: 'task-id', taskRevision: 1);

        controller.setForeground(false);

        await tester.pump();

        expect(transitions, ['interrupt']);

        expect(controller.session, isNull);
        expect(controller.ownsLease, isFalse);
      } finally {
        controller.dispose();
      }
    });

    testWidgets('Failed transition discards uncertain ownership', (
      tester,
    ) async {
      final repository = ExecutionRepository(
        request: (action, parameters) async {
          return switch (action) {
            'focus.list' => <ExecutionMap>[],
            'focus.start' => sessionFixture(),
            'focus.change' => throw StateError('Native connection interrupted'),
            _ => throw StateError('Unexpected action: $action'),
          };
        },
        supports: (_) => true,
      );

      final controller = FocusController(repository: repository);

      try {
        controller.setForeground(true);

        await controller.refresh();

        await controller.start(taskId: 'task-id', taskRevision: 1);

        expect(controller.ownsLease, isTrue);

        expect(await controller.change('pause'), isFalse);

        expect(controller.ownsLease, isFalse);
        expect(controller.loaded, isFalse);
        expect(controller.error, isNotNull);
        expect(controller.canControl, isFalse);
      } finally {
        controller.dispose();
      }
    });
  });
}
