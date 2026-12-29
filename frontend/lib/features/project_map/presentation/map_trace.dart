import '../domain/project_graph.dart';
import '../layout/graph_layout.dart';

typedef _Score = ({
  int hops,
  int complete,
  double length,
  String parent,
});

class MapTrace {
  MapTrace._(
    this.route,
    this.finished,
    this.contributors,
    this.children,
  );

  final Set<GraphDependency> route;

  final Set<GraphDependency> finished;

  final Set<GraphDependency> contributors;

  final Map<String, String> children;

  static final _preferences =
      Expando<Map<String, String>>();

  static final _cache = Expando<
      ({
        String? id,
        bool critical,
        MapTrace trace,
      })>();

  static GraphLayout layoutFor(
    ProjectGraph graph,
    Map<String, String> via,
  ) {
    final layout = GraphLayout(graph);

    _preferences[layout] = Map.unmodifiable(via);

    return layout;
  }

  static String? invalidLink(
    ProjectGraph graph,
    String from,
    String to,
  ) {
    if (from == to ||
        !graph.tasksById.containsKey(from) ||
        !graph.tasksById.containsKey(to)) {
      return 'invalid';
    }

    final children = <String, List<String>>{};

    for (final edge in graph.edges) {
      if (edge.from == from && edge.to == to) {
        return 'duplicate';
      }

      children
          .putIfAbsent(edge.from, () => [])
          .add(edge.to);
    }

    final pending = [to];

    final visited = <String>{};

    while (pending.isNotEmpty) {
      final current = pending.removeLast();

      if (current == from) {
        return 'cycle';
      }

      if (visited.add(current)) {
        pending.addAll(
          children[current] ?? const <String>[],
        );
      }
    }

    return null;
  }

  static bool _better(_Score a, _Score b) {
    if (a.hops != b.hops) {
      return a.hops < b.hops;
    }

    if (a.complete != b.complete) {
      return a.complete > b.complete;
    }

    if (a.length != b.length) {
      return a.length < b.length;
    }

    return a.parent.compareTo(b.parent) < 0;
  }

  static MapTrace of(
    GraphLayout layout,
    String? id,
    bool critical,
  ) {
    final saved = _cache[layout];

    if (saved != null &&
        saved.id == id &&
        saved.critical == critical) {
      return saved.trace;
    }

    final graph = layout.graph;

    final via = _preferences[layout] ??
        const <String, String>{};

    final incoming =
        <String, List<GraphDependency>>{};

    final done = <GraphDependency>{};

    final children = <String, String>{};

    final direct = <(String, String)>{};

    bool completed(String key) {
      return graph.tasksById[key]?.state ==
          GraphNodeState.completed;
    }

    for (final edge in graph.edges) {
      if (critical && !edge.critical) {
        continue;
      }

      incoming
          .putIfAbsent(edge.to, () => [])
          .add(edge);

      direct.add((edge.from, edge.to));

      if (completed(edge.from) &&
          completed(edge.to)) {
        done.add(edge);
      }
    }

    final nodes = graph.nodes
        .where(
          (node) => !critical || node.critical,
        )
        .toList()
      ..sort(
        (a, b) => a.layer.compareTo(b.layer),
      );

    final scores = <String, _Score>{};

    final best = <String, GraphDependency>{};

    final containsDone = <String>{};

    for (final node in nodes) {
      final key = node.id;

      final parent = node.parentId;

      if (completed(key)) {
        if (incoming.containsKey(key)) {
          containsDone.add(key);
        }

        if (!critical &&
            parent != null &&
            parent != key &&
            graph.tasksById.containsKey(parent) &&
            !direct.contains((key, parent)) &&
            !direct.contains((parent, key))) {
          children[key] = parent;
        }
      }

      final edges = incoming[key] ??
          const <GraphDependency>[];

      final preferred = via[key];

      final pinned = preferred != null &&
          edges.any(
            (edge) => edge.from == preferred,
          );

      for (final edge in edges) {
        if (containsDone.contains(edge.from)) {
          containsDone.add(key);
        }

        if (pinned && edge.from != preferred) {
          continue;
        }

        final before = scores[edge.from]!;

        final distance = (
          layout.positions[key]! -
              layout.positions[edge.from]!
        ).distance;

        final candidate = (
          hops: before.hops + 1,
          complete:
              before.complete + (completed(key) ? 1 : 0),
          length: before.length + distance,
          parent: edge.from,
        );

        final previous = scores[key];

        if (previous == null ||
            _better(candidate, previous)) {
          scores[key] = candidate;

          best[key] = edge;
        }
      }

      scores[key] ??= (
        hops: 0,
        complete: completed(key) ? 1 : 0,
        length: 0.0,
        parent: '',
      );
    }

    final route = <GraphDependency>{};

    var cursor = id;

    while (cursor != null) {
      final edge = best[cursor];

      if (edge == null) {
        break;
      }

      route.add(edge);

      cursor = edge.from;
    }

    final branches = <GraphDependency>{};

    final pending = <String>[?id];

    final seen = <String>{};

    while (pending.isNotEmpty) {
      final key = pending.removeLast();

      if (!seen.add(key)) {
        continue;
      }

      for (final edge in incoming[key] ??
          const <GraphDependency>[]) {
        if (containsDone.contains(edge.from) ||
            completed(edge.from)) {
          branches.add(edge);

          pending.add(edge.from);
        }
      }
    }

    final result = MapTrace._(
      route,
      done,
      branches,
      children,
    );

    _cache[layout] = (
      id: id,
      critical: critical,
      trace: result,
    );

    return result;
  }
}
