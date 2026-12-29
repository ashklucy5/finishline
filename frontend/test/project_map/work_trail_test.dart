import 'package:finishline/core/native/work_trail.dart';
import 'package:finishline/core/native/workspace_api.dart';
import 'package:finishline/features/project_map/layout/graph_layout.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../support/workspace_graph_fixture.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  const statuses = <String, String>{
    'start': 'completed',
    'design-1': 'completed',
    'design-2': 'ready',
    'design-3': 'ready',
    'design-4': 'ready',
    'design-5': 'ready',
    'engineering-4': 'ready',
    'quality-2': 'ready',
    'quality-3': 'ready',
    'quality-4': 'ready',
    'quality-5': 'ready',
    'operations-5': 'ready',
    'final': 'ready',
  };

  const dependencies = <(String, String)>[
    ('start', 'design-1'),
    ('design-1', 'design-2'),
    ('design-2', 'design-3'),
    ('design-3', 'design-4'),
    ('design-4', 'design-5'),
    ('design-5', 'final'),
    ('quality-2', 'quality-3'),
    ('quality-3', 'quality-4'),
    ('quality-4', 'quality-5'),
    ('quality-5', 'final'),
    ('operations-5', 'final'),
  ];

  WorkTrail initial() {
    return const WorkTrail.empty().reconcile(
      current: statuses,
      recorded: const [],
      dependencies: dependencies,
    );
  }

  Set<String> pairs(WorkTrail trail) {
    return {
      for (final link in trail.links())
        '${link.from}>${link.to}',
    };
  }

  setUp(() {
    SharedPreferences.setMockInitialValues({});
  });

  test(
    'Existing completed chain is recovered',
    () {
      final trail = initial();

      expect(
        trail.order,
        ['start', 'design-1'],
      );

      expect(
        pairs(trail),
        {'start>design-1'},
      );
    },
  );

  test(
    'In-progress task connects across branches',
    () {
      final trail = initial().reconcile(
        current: {
          ...statuses,
          'quality-2': 'in_progress',
        },
        recorded: const [
          'quality-2',
        ],
        dependencies: dependencies,
      );

      expect(
        pairs(trail),
        {
          'start>design-1',
          'design-1>quality-2',
        },
      );

      expect(
        trail.predecessorOf('quality-2'),
        'design-1',
      );
    },
  );

  test(
    'Completed task connects across branches',
    () {
      final trail = initial().reconcile(
        current: {
          ...statuses,
          'engineering-4': 'completed',
        },
        recorded: const [
          'engineering-4',
        ],
        dependencies: dependencies,
      );

      expect(
        pairs(trail),
        contains(
          'design-1>engineering-4',
        ),
      );
    },
  );

  test(
    'Actual journey supports backward and '
    'vertical connections',
    () {
      final trail = initial().reconcile(
        current: {
          ...statuses,
          'quality-2': 'completed',
          'design-2': 'completed',
          'quality-4': 'completed',
          'quality-3': 'completed',
          'design-5': 'completed',
          'quality-5': 'completed',
          'final': 'in_progress',
        },
        recorded: const [
          'quality-2',
          'design-2',
          'quality-4',
          'quality-3',
          'design-5',
          'quality-5',
          'final',
        ],
        dependencies: dependencies,
      );

      expect(
        trail.order,
        [
          'start',
          'design-1',
          'quality-2',
          'design-2',
          'quality-4',
          'quality-3',
          'design-5',
          'quality-5',
          'final',
        ],
      );

      expect(
        pairs(trail),
        {
          'start>design-1',
          'design-1>quality-2',
          'quality-2>design-2',
          'design-2>quality-4',
          'quality-4>quality-3',
          'quality-3>design-5',
          'design-5>quality-5',
          'quality-5>final',
        },
      );
    },
  );

  test(
    'Starting then completing a task does '
    'not duplicate the node',
    () {
      final active = initial().reconcile(
        current: {
          ...statuses,
          'quality-2': 'in_progress',
        },
        recorded: const [
          'quality-2',
        ],
        dependencies: dependencies,
      );

      final done = active.reconcile(
        current: {
          ...statuses,
          'quality-2': 'completed',
        },
        recorded: const [
          'quality-2',
        ],
        dependencies: dependencies,
      );

      expect(done.order, active.order);

      expect(done.links(), hasLength(2));
    },
  );

  test(
    'Manual progress connection supports '
    'different branches',
    () {
      final trail = initial().connect(
        from: 'design-1',
        to: 'engineering-4',
      );

      expect(
        trail.predecessorOf(
          'engineering-4',
        ),
        'design-1',
      );

      expect(
        trail.links().last.manual,
        isTrue,
      );
    },
  );

  test(
    'Manual planned path may cross several rows',
    () {
      var trail = initial();

      trail = trail.connect(
        from: 'design-3',
        to: 'engineering-4',
      );

      trail = trail.connect(
        from: 'engineering-4',
        to: 'design-5',
      );

      trail = trail.connect(
        from: 'design-5',
        to: 'quality-5',
      );

      trail = trail.connect(
        from: 'quality-5',
        to: 'operations-5',
      );

      trail = trail.connect(
        from: 'operations-5',
        to: 'final',
      );

      expect(
        pairs(trail),
        containsAll([
          'design-3>engineering-4',
          'engineering-4>design-5',
          'design-5>quality-5',
          'quality-5>operations-5',
          'operations-5>final',
        ]),
      );

      expect(
        trail.statuses['final'],
        'ready',
      );
    },
  );

  test(
    'Manual disconnection survives refresh',
    () {
      final trail = initial()
          .disconnect('design-1')
          .reconcile(
            current: statuses,
            recorded: const [],
            dependencies: dependencies,
          );

      expect(
        trail.predecessorOf('design-1'),
        isNull,
      );

      expect(
        trail.disconnected,
        contains('design-1'),
      );
    },
  );

  test(
    'Automatic mode restores progress history',
    () {
      final trail = initial()
          .disconnect('design-1')
          .automatic('design-1');

      expect(
        trail.predecessorOf('design-1'),
        'start',
      );
    },
  );

  test(
    'Manual override survives future activity',
    () {
      final manual = initial().connect(
        from: 'engineering-4',
        to: 'design-1',
      );

      final updated = manual.reconcile(
        current: {
          ...statuses,
          'quality-2': 'completed',
        },
        recorded: const [
          'quality-2',
        ],
        dependencies: dependencies,
      );

      expect(
        updated.predecessorOf('design-1'),
        'engineering-4',
      );
    },
  );

  test(
    'Self connections are rejected',
    () {
      expect(
        initial().canConnect(
          from: 'design-1',
          to: 'design-1',
        ),
        isFalse,
      );
    },
  );

  test(
    'Progress connection loops are rejected',
    () {
      final trail = initial();

      expect(
        trail.canConnect(
          from: 'design-1',
          to: 'start',
        ),
        isFalse,
      );

      expect(
        () => trail.connect(
          from: 'design-1',
          to: 'start',
        ),
        throwsStateError,
      );
    },
  );

  test(
    'Unknown task connections are rejected',
    () {
      expect(
        initial().canConnect(
          from: 'missing',
          to: 'start',
        ),
        isFalse,
      );
    },
  );

  test(
    'Reopened task leaves automatic progress',
    () {
      final trail = initial().reconcile(
        current: {
          ...statuses,
          'design-1': 'ready',
        },
        recorded: const [],
        dependencies: dependencies,
      );

      expect(
        trail.order,
        ['start'],
      );

      expect(
        trail.links(),
        isEmpty,
      );
    },
  );

  test(
    'Removed nodes disappear from manual paths',
    () {
      final trail = initial().connect(
        from: 'engineering-4',
        to: 'design-1',
      );

      final remaining = {
        ...statuses,
      }..remove('engineering-4');

      final result = trail.reconcile(
        current: remaining,
        recorded: const [],
        dependencies: dependencies,
      );

      expect(
        result.previous.containsKey('design-1'),
        isFalse,
      );
    },
  );

  test(
    'Progress does not modify graph layout',
    () {
      final graph =
          WorkspaceGraphFixture.graph();

      final layout = GraphLayout(graph);

      final positions = {
        ...layout.positions,
      };

      final originalEdges = [
        for (final edge in graph.edges)
          (edge.from, edge.to),
      ];

      final trail = const WorkTrail.empty()
          .reconcile(
            current: {
              for (final task in graph.nodes)
                task.id: task.status,
            },
            recorded: const [
              'research',
              'wireframes',
              'visual-design',
            ],
            dependencies: originalEdges,
          )
          .connect(
            from: 'wireframes',
            to: 'copy-review',
          );

      expect(
        trail.predecessorOf('copy-review'),
        'wireframes',
      );

      expect(layout.positions, positions);

      expect(
        [
          for (final edge in graph.edges)
            (edge.from, edge.to),
        ],
        originalEdges,
      );
    },
  );

  test(
    'Progress history survives serialization',
    () {
      final original = initial()
          .connect(
            from: 'design-1',
            to: 'quality-2',
          )
          .disconnect('final');

      final restored = WorkTrail.fromJson(
        original.toJson(),
      );

      expect(
        restored.order,
        original.order,
      );

      expect(
        restored.previous,
        original.previous,
      );

      expect(
        restored.disconnected,
        original.disconnected,
      );

      expect(
        restored.statuses,
        original.statuses,
      );
    },
  );

  test(
    'Project progress survives persistent storage',
    () async {
      await WorkTrailStore.record(
        taskId: 'quality-2',
        status: 'in_progress',
      );

      final current = {
        ...statuses,
        'quality-2': 'in_progress',
      };

      final trail = await WorkTrailStore.load(
        projectId: 'project-a',
        statuses: current,
        dependencies: dependencies,
      );

      expect(
        trail.predecessorOf('quality-2'),
        'design-1',
      );

      final disconnected =
          trail.disconnect('quality-2');

      await WorkTrailStore.save(
        'project-a',
        disconnected,
      );

      final restored = await WorkTrailStore.load(
        projectId: 'project-a',
        statuses: current,
        dependencies: dependencies,
      );

      expect(
        restored.predecessorOf('quality-2'),
        isNull,
      );
    },
  );

  test(
    'Manual paths are isolated between projects',
    () async {
      final first = initial().disconnect(
        'design-1',
      );

      await WorkTrailStore.save(
        'project-a',
        first,
      );

      final second = await WorkTrailStore.load(
        projectId: 'project-b',
        statuses: statuses,
        dependencies: dependencies,
      );

      expect(
        second.predecessorOf('design-1'),
        'start',
      );
    },
  );

  test(
    'Successful native mutation records progress',
    () async {
      final api = WorkspaceApi(
        queue: NativeWorkspaceQueue(
          (action, params) async {
            return {
              'id': params['id'],
              'status': params['status'],
            };
          },
        ),
        actions: const [
          'task.change_status',
        ],
        isCurrent: () => true,
      );

      await api.call(
        'task.change_status',
        {
          'id': 'quality-2',
          'status': 'in_progress',
        },
      );

      final result = await WorkTrailStore.load(
        projectId: 'test-project',
        statuses: {
          ...statuses,
          'quality-2': 'in_progress',
        },
        dependencies: dependencies,
      );

      expect(
        result.predecessorOf('quality-2'),
        'design-1',
      );
    },
  );

  test(
    'Failed native mutation does not '
    'record progress',
    () async {
      final api = WorkspaceApi(
        queue: NativeWorkspaceQueue(
          (action, params) async {
            throw StateError('Mutation rejected');
          },
        ),
        actions: const [
          'task.change_status',
        ],
        isCurrent: () => true,
      );

      await expectLater(
        api.call(
          'task.change_status',
          {
            'id': 'quality-2',
            'status': 'in_progress',
          },
        ),
        throwsStateError,
      );

      final result = await WorkTrailStore.load(
        projectId: 'test-project',
        statuses: statuses,
        dependencies: dependencies,
      );

      expect(
        result.order,
        ['start', 'design-1'],
      );
    },
  );
}
