import 'package:finishline/features/project_map/domain/project_graph.dart';
import 'package:finishline/features/project_map/layout/graph_layout.dart';
import 'package:finishline/features/project_map/presentation/graph_painter.dart';
import 'package:finishline/features/project_map/presentation/map_trace.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/workspace_graph_fixture.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  final graph = WorkspaceGraphFixture.graph();

  final layout = GraphLayout(graph);

  Set<String> pairs(
    Iterable<GraphDependency> edges,
  ) {
    return {
      for (final edge in edges)
        '${edge.from}>${edge.to}',
    };
  }

  group('Project Map path selection', () {
    test(
      'Release validation with two completed '
      'tasks across 22 nodes',
      () {
        const lanes = [
          'engineering',
          'design',
          'quality',
          'operations',
        ];

        final nodes = [
          WorkspaceGraphFixture.task(
            id: 'start',
            title: 'Release preparation',
            layer: 0,
            state: 'completed',
          ),
          for (final lane in lanes)
            for (var step = 1; step <= 5; step++)
              WorkspaceGraphFixture.task(
                id: '$lane-$step',
                title: '$lane $step',
                layer: step,
                state: lane == 'design' &&
                        step == 1
                    ? 'completed'
                    : 'pending',
              ),
          WorkspaceGraphFixture.task(
            id: 'final',
            title: 'Final release approval',
            layer: 6,
            blocked: true,
          ),
        ];

        final edges = [
          for (final lane in lanes) ...[
            WorkspaceGraphFixture.dependency(
              'start',
              '$lane-1',
              satisfied: true,
            ),
            for (var step = 1;
                step < 5;
                step++)
              WorkspaceGraphFixture.dependency(
                '$lane-$step',
                '$lane-${step + 1}',
                satisfied: lane == 'design' &&
                    step == 1,
              ),
            WorkspaceGraphFixture.dependency(
              '$lane-5',
              'final',
            ),
          ],
        ];

        final project = ProjectGraph.fromJson({
          ...WorkspaceGraphFixture.data(),
          'nodes': nodes,
          'edges': edges,
        });

        expect(project.nodes, hasLength(22));

        final automatic = MapTrace.of(
          GraphLayout(project),
          'final',
          false,
        );

        expect(
          automatic.route,
          hasLength(6),
        );

        expect(
          pairs(automatic.route),
          contains('design-5>final'),
        );

        expect(
          pairs(automatic.finished),
          {'start>design-1'},
        );

        final manual = MapTrace.layoutFor(
          project,
          {
            'final': 'quality-5',
          },
        );

        final changed = MapTrace.of(
          manual,
          'final',
          false,
        );

        expect(
          pairs(changed.route),
          contains('quality-5>final'),
        );

        expect(
          pairs(changed.finished),
          {'start>design-1'},
        );

        expect(
          pairs(changed.contributors),
          contains('design-5>final'),
        );

        expect(
          pairs(
            MapTrace.of(
              manual,
              'design-2',
              false,
            ).route,
          ),
          {
            'start>design-1',
            'design-1>design-2',
          },
        );
      },
    );

    test(
      'Selected path crosses unfinished tasks',
      () {
        final trace = MapTrace.of(
          layout,
          'release',
          false,
        );

        expect(trace.route, hasLength(5));

        expect(
          pairs(trace.route),
          containsAll([
            'wireframes>visual-design',
            'testing>release',
          ]),
        );

        expect(
          trace.route.where(
            (edge) => edge.to == 'testing',
          ),
          hasLength(1),
        );
      },
    );

    test(
      'Highlighted path ends at the selected task',
      () {
        final trace = MapTrace.of(
          layout,
          'visual-design',
          false,
        );

        expect(
          trace.route.any(
            (edge) =>
                edge.from == 'visual-design',
          ),
          isFalse,
        );

        expect(
          pairs(trace.route),
          contains(
            'wireframes>visual-design',
          ),
        );
      },
    );

    test(
      'Completed connections remain visible '
      'when selection changes',
      () {
        for (final id in [
          'research',
          'content',
          'release',
          'visual-design',
          null,
        ]) {
          final trace = MapTrace.of(
            layout,
            id,
            false,
          );

          expect(
            pairs(trace.finished),
            {
              'research>wireframes',
              'requirements>wireframes',
            },
          );
        }
      },
    );

    test(
      'Starting task has no earlier path',
      () {
        final trace = MapTrace.of(
          layout,
          'research',
          false,
        );

        expect(trace.route, isEmpty);
      },
    );

    test(
      'No selection preserves completed work',
      () {
        final trace = MapTrace.of(
          layout,
          null,
          false,
        );

        expect(trace.route, isEmpty);

        expect(
          trace.finished,
          isNotEmpty,
        );
      },
    );

    test(
      'Unknown selection does not crash the map',
      () {
        final trace = MapTrace.of(
          layout,
          'unknown-task',
          false,
        );

        expect(trace.route, isEmpty);

        expect(
          trace.finished,
          isNotEmpty,
        );
      },
    );

    test(
      'Repeated selection reuses existing result',
      () {
        final first = MapTrace.of(
          layout,
          'release',
          false,
        );

        final second = MapTrace.of(
          layout,
          'release',
          false,
        );

        expect(
          identical(first, second),
          isTrue,
        );
      },
    );
  });

  group('Manual path control', () {
    test(
      'User can choose another branch',
      () {
        final manual = MapTrace.layoutFor(
          graph,
          {
            'testing': 'implementation',
            'implementation': 'copy-review',
          },
        );

        final trace = MapTrace.of(
          manual,
          'release',
          false,
        );

        expect(
          pairs(trace.route),
          {
            'requirements>content',
            'content>copy-review',
            'copy-review>implementation',
            'implementation>testing',
            'testing>release',
          },
        );
      },
    );

    test(
      'Changing paths preserves task connections',
      () {
        final original = pairs(graph.edges);

        final manual = MapTrace.layoutFor(
          graph,
          {
            'testing': 'implementation',
            'implementation': 'copy-review',
          },
        );

        MapTrace.of(
          manual,
          'release',
          false,
        );

        expect(
          pairs(graph.edges),
          original,
        );
      },
    );

    test(
      'Changing paths preserves node positions',
      () {
        final originalPositions = {
          ...layout.positions,
        };

        final manual = MapTrace.layoutFor(
          graph,
          {
            'testing': 'implementation',
          },
        );

        MapTrace.of(
          manual,
          'release',
          false,
        );

        expect(
          manual.positions,
          originalPositions,
        );

        expect(
          layout.positions,
          originalPositions,
        );
      },
    );

    test(
      'Unavailable manual path falls back '
      'to an available path',
      () {
        final manual = MapTrace.layoutFor(
          graph,
          {
            'testing': 'missing-task',
          },
        );

        final automatic = MapTrace.of(
          layout,
          'release',
          false,
        );

        final result = MapTrace.of(
          manual,
          'release',
          false,
        );

        expect(
          pairs(result.route),
          pairs(automatic.route),
        );
      },
    );

    test(
      'Critical path filter respects '
      'available connections',
      () {
        final manual = MapTrace.layoutFor(
          graph,
          {
            'testing': 'implementation',
            'implementation': 'copy-review',
          },
        );

        final critical = MapTrace.of(
          manual,
          'release',
          true,
        );

        expect(
          critical.route,
          hasLength(5),
        );

        expect(
          critical.route.every(
            (edge) => edge.critical,
          ),
          isTrue,
        );
      },
    );
  });

  group('Connection protection', () {
    test(
      'Task cannot connect to itself',
      () {
        expect(
          MapTrace.invalidLink(
            graph,
            'testing',
            'testing',
          ),
          'invalid',
        );
      },
    );

    test(
      'Missing starting task is rejected',
      () {
        expect(
          MapTrace.invalidLink(
            graph,
            'missing',
            'release',
          ),
          'invalid',
        );
      },
    );

    test(
      'Missing destination task is rejected',
      () {
        expect(
          MapTrace.invalidLink(
            graph,
            'release',
            'missing',
          ),
          'invalid',
        );
      },
    );

    test(
      'Duplicate connection is rejected',
      () {
        expect(
          MapTrace.invalidLink(
            graph,
            'testing',
            'release',
          ),
          'duplicate',
        );
      },
    );

    test(
      'Connection creating a loop is rejected',
      () {
        expect(
          MapTrace.invalidLink(
            graph,
            'release',
            'research',
          ),
          'cycle',
        );
      },
    );

    test(
      'Valid new connection is accepted',
      () {
        expect(
          MapTrace.invalidLink(
            graph,
            'research',
            'content',
          ),
          isNull,
        );
      },
    );
  });

  group('Completed subtasks', () {
    test(
      'Completed child remains connected '
      'to its parent',
      () {
        final raw = WorkspaceGraphFixture.data();

        final nodes = raw['nodes'] as List;

        final child =
            nodes.first as Map<String, Object?>;

        child['parent_task_id'] = 'release';

        final nested = ProjectGraph.fromJson(raw);

        final trace = MapTrace.of(
          GraphLayout(nested),
          'release',
          false,
        );

        expect(
          trace.children['research'],
          'release',
        );

        expect(
          pairs(trace.route),
          isNot(
            contains('research>release'),
          ),
        );
      },
    );

    test(
      'Finished connections only contain '
      'completed tasks',
      () {
        final trace = MapTrace.of(
          layout,
          'release',
          false,
        );

        for (final edge in trace.finished) {
          expect(
            graph.tasksById[edge.from]?.state,
            GraphNodeState.completed,
          );

          expect(
            graph.tasksById[edge.to]?.state,
            GraphNodeState.completed,
          );
        }
      },
    );
  });

  group('Electrical flow animation', () {
    test(
      'Blocked final task has no moving light',
      () {
        final connections =
            GraphFlowPolicy.connections(
          layout: layout,
          selectedId: 'release',
          criticalOnly: false,
        );

        expect(connections, isEmpty);
      },
    );

    test(
      'No selection has no moving light',
      () {
        final connections =
            GraphFlowPolicy.connections(
          layout: layout,
          selectedId: null,
          criticalOnly: false,
        );

        expect(connections, isEmpty);
      },
    );

    test(
      'Moving light follows the completed '
      'task to the current task',
      () {
        final connections =
            GraphFlowPolicy.connections(
          layout: layout,
          selectedId: 'visual-design',
          criticalOnly: false,
        );

        expect(
          connections,
          hasLength(1),
        );

        expect(
          connections.single.from,
          'wireframes',
        );

        expect(
          connections.single.to,
          'visual-design',
        );
      },
    );

    test(
      'Moving light never continues '
      'beyond the selected task',
      () {
        final connections =
            GraphFlowPolicy.connections(
          layout: layout,
          selectedId: 'visual-design',
          criticalOnly: false,
        );

        for (final edge in connections) {
          expect(
            edge.to,
            'visual-design',
          );

          expect(
            graph.tasksById[edge.from]?.state,
            GraphNodeState.completed,
          );
        }
      },
    );
  });
}
