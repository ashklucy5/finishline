import 'dart:convert';

import 'package:shared_preferences/shared_preferences.dart';

class WorkTrailLink {
  const WorkTrailLink({
    required this.from,
    required this.to,
    required this.manual,
  });

  final String from;
  final String to;
  final bool manual;

  @override
  bool operator ==(Object other) {
    return other is WorkTrailLink &&
        other.from == from &&
        other.to == to &&
        other.manual == manual;
  }

  @override
  int get hashCode => Object.hash(from, to, manual);
}

class WorkTrail {
  const WorkTrail({
    required this.order,
    required this.previous,
    required this.disconnected,
    required this.statuses,
  });

  const WorkTrail.empty()
      : order = const [],
        previous = const {},
        disconnected = const {},
        statuses = const {};

  final List<String> order;

  final Map<String, String> previous;

  final Set<String> disconnected;

  final Map<String, String> statuses;

  static bool progressed(String? status) {
    return status == 'completed' ||
        status == 'in_progress';
  }

  factory WorkTrail.fromJson(
    Map<String, dynamic> json,
  ) {
    Map<String, String> strings(Object? value) {
      if (value is! Map) {
        return {};
      }

      return {
        for (final entry in value.entries)
          if (entry.key is String &&
              entry.value is String)
            entry.key as String: entry.value as String,
      };
    }

    List<String> ids(Object? value) {
      if (value is! List) {
        return [];
      }

      return value
          .whereType<String>()
          .where((id) => id.isNotEmpty)
          .toSet()
          .toList();
    }

    return WorkTrail(
      order: ids(json['order']),
      previous: strings(json['previous']),
      disconnected:
          ids(json['disconnected']).toSet(),
      statuses: strings(json['statuses']),
    );
  }

  Map<String, Object?> toJson() {
    return {
      'version': 1,
      'order': order,
      'previous': previous,
      'disconnected': disconnected.toList(),
      'statuses': statuses,
    };
  }

  WorkTrail reconcile({
    required Map<String, String> current,
    required List<String> recorded,
    required List<(String, String)> dependencies,
  }) {
    final valid = current.keys.toSet();

    final active = {
      for (final entry in current.entries)
        if (progressed(entry.value)) entry.key,
    };

    final nextOrder = order
        .where(active.contains)
        .toList();

    final nextPrevious = <String, String>{
      for (final entry in previous.entries)
        if (valid.contains(entry.key) &&
            valid.contains(entry.value) &&
            entry.key != entry.value)
          entry.key: entry.value,
    };

    final nextDisconnected =
        disconnected.where(valid.contains).toSet();

    final recordedIds = recorded
        .where(active.contains)
        .toSet()
        .toList();

    final unrecorded = active
        .where(
          (id) =>
              !nextOrder.contains(id) &&
              !recordedIds.contains(id),
        )
        .toSet();

    if (nextOrder.isEmpty &&
        unrecorded.isNotEmpty) {
      final outgoing = <String, Set<String>>{};

      final incoming = <String, Set<String>>{};

      for (final edge in dependencies) {
        final from = edge.$1;
        final to = edge.$2;

        if (!unrecorded.contains(from) ||
            !unrecorded.contains(to)) {
          continue;
        }

        outgoing
            .putIfAbsent(from, () => <String>{})
            .add(to);

        incoming
            .putIfAbsent(to, () => <String>{})
            .add(from);
      }

      final endpoints = unrecorded
          .where(
            (id) =>
                outgoing[id] == null ||
                outgoing[id]!.isEmpty,
          )
          .toList();

      if (endpoints.length == 1) {
        final chain = <String>[];

        final visited = <String>{};

        String? cursor = endpoints.single;

        while (cursor != null &&
            visited.add(cursor)) {
          chain.add(cursor);

          final parents =
              incoming[cursor] ?? const <String>{};

          cursor = parents.length == 1
              ? parents.single
              : null;
        }

        nextOrder.addAll(chain.reversed);
      }
    }

    final newlyProgressed = active
        .where(
          (id) =>
              statuses.containsKey(id) &&
              !progressed(statuses[id]) &&
              !nextOrder.contains(id) &&
              !recordedIds.contains(id),
        )
        .toList();

    if (newlyProgressed.length == 1) {
      nextOrder.add(newlyProgressed.single);
    }

    for (final id in recordedIds) {
      if (!nextOrder.contains(id)) {
        nextOrder.add(id);
      }
    }

    return WorkTrail(
      order: List.unmodifiable(nextOrder),
      previous: Map.unmodifiable(nextPrevious),
      disconnected:
          Set.unmodifiable(nextDisconnected),
      statuses: Map.unmodifiable(current),
    );
  }

  List<WorkTrailLink> links() {
    final result = <String, WorkTrailLink>{};

    for (var i = 1; i < order.length; i++) {
      final from = order[i - 1];
      final to = order[i];

      if (from == to ||
          disconnected.contains(to) ||
          previous.containsKey(to)) {
        continue;
      }

      if (!progressed(statuses[from]) ||
          !progressed(statuses[to])) {
        continue;
      }

      result[to] = WorkTrailLink(
        from: from,
        to: to,
        manual: false,
      );
    }

    for (final entry in previous.entries) {
      final from = entry.value;
      final to = entry.key;

      if (from == to ||
          disconnected.contains(to) ||
          !statuses.containsKey(from) ||
          !statuses.containsKey(to)) {
        continue;
      }

      result[to] = WorkTrailLink(
        from: from,
        to: to,
        manual: true,
      );
    }

    return List.unmodifiable(result.values);
  }

  String? predecessorOf(String taskId) {
    for (final link in links()) {
      if (link.to == taskId) {
        return link.from;
      }
    }

    return null;
  }

  bool canConnect({
    required String from,
    required String to,
  }) {
    if (from == to ||
        !statuses.containsKey(from) ||
        !statuses.containsKey(to)) {
      return false;
    }

    final parents = <String, String>{
      for (final link in links())
        if (link.to != to) link.to: link.from,
    };

    final visited = <String>{};

    String? cursor = from;

    while (cursor != null) {
      if (cursor == to) {
        return false;
      }

      if (!visited.add(cursor)) {
        return false;
      }

      cursor = parents[cursor];
    }

    return true;
  }

  WorkTrail connect({
    required String from,
    required String to,
  }) {
    if (!canConnect(from: from, to: to)) {
      throw StateError(
        'This progress connection would create a loop.',
      );
    }

    final nextPrevious = {
      ...previous,
      to: from,
    };

    final nextDisconnected = {
      ...disconnected,
    }..remove(to);

    return WorkTrail(
      order: order,
      previous: Map.unmodifiable(nextPrevious),
      disconnected:
          Set.unmodifiable(nextDisconnected),
      statuses: statuses,
    );
  }

  WorkTrail disconnect(String taskId) {
    final nextPrevious = {
      ...previous,
    }..remove(taskId);

    return WorkTrail(
      order: order,
      previous: Map.unmodifiable(nextPrevious),
      disconnected: Set.unmodifiable({
        ...disconnected,
        taskId,
      }),
      statuses: statuses,
    );
  }

  WorkTrail automatic(String taskId) {
    final nextPrevious = {
      ...previous,
    }..remove(taskId);

    final nextDisconnected = {
      ...disconnected,
    }..remove(taskId);

    final candidate = WorkTrail(
      order: order,
      previous: Map.unmodifiable(nextPrevious),
      disconnected:
          Set.unmodifiable(nextDisconnected),
      statuses: statuses,
    );

    final parent = candidate.predecessorOf(taskId);

    if (parent != null &&
        !candidate.canConnect(
          from: parent,
          to: taskId,
        )) {
      throw StateError(
        'Automatic routing would create a loop.',
      );
    }

    return candidate;
  }
}

abstract final class WorkTrailStore {
  static const _journalKey =
      'finishline.map.progress.journal.v1';

  static Future<void> _tail =
      Future<void>.value();

  static String _projectKey(String projectId) {
    return 'finishline.map.progress.project.v1.'
        '${Uri.encodeComponent(projectId)}';
  }

  static Future<T> _serialized<T>(
    Future<T> Function() operation,
  ) {
    final result = _tail.then<T>(
      (_) => operation(),
    );

    _tail = result.then<void>(
      (_) {},
      onError: (Object _, StackTrace _) {},
    );

    return result;
  }

  static Future<void> record({
    required String taskId,
    required String status,
  }) {
    return _serialized(() async {
      if (taskId.isEmpty) {
        return;
      }

      final preferences =
          await SharedPreferences.getInstance();

      final journal = List<String>.of(
        preferences.getStringList(_journalKey) ??
            const [],
      );

      if (WorkTrail.progressed(status)) {
        if (!journal.contains(taskId)) {
          journal.add(taskId);
        }
      } else {
        journal.remove(taskId);
      }

      if (journal.length > 5000) {
        journal.removeRange(
          0,
          journal.length - 5000,
        );
      }

      final saved = await preferences.setStringList(
        _journalKey,
        journal,
      );

      if (!saved) {
        throw StateError(
          'Unable to save work progress.',
        );
      }
    });
  }

  static Future<WorkTrail> load({
    required String projectId,
    required Map<String, String> statuses,
    required List<(String, String)> dependencies,
  }) {
    return _serialized(() async {
      final preferences =
          await SharedPreferences.getInstance();

      final key = _projectKey(projectId);

      final raw = preferences.getString(key);

      WorkTrail trail = const WorkTrail.empty();

      if (raw != null) {
        try {
          final decoded = jsonDecode(raw);

          if (decoded is Map<String, dynamic>) {
            trail = WorkTrail.fromJson(decoded);
          }
        } on FormatException {
          trail = const WorkTrail.empty();
        }
      }

      final journal =
          preferences.getStringList(_journalKey) ??
              const <String>[];

      final result = trail.reconcile(
        current: statuses,
        recorded: journal,
        dependencies: dependencies,
      );

      final encoded = jsonEncode(result.toJson());

      if (raw != encoded) {
        final saved = await preferences.setString(
          key,
          encoded,
        );

        if (!saved) {
          throw StateError(
            'Unable to save the project trail.',
          );
        }
      }

      return result;
    });
  }

  static Future<void> save(
    String projectId,
    WorkTrail trail,
  ) {
    return _serialized(() async {
      final preferences =
          await SharedPreferences.getInstance();

      final saved = await preferences.setString(
        _projectKey(projectId),
        jsonEncode(trail.toJson()),
      );

      if (!saved) {
        throw StateError(
          'Unable to save the project trail.',
        );
      }
    });
  }
}
