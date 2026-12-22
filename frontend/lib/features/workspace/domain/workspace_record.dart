import '../../../core/native/native_protocol.dart';

typedef JsonObject = Map<String, Object?>;

enum WorkspaceKind {
  project('project', 'Projects'),
  task('task', 'Tasks'),
  goal('goal', 'Goals'),
  lifeArea('life_area', 'Life areas'),
  metric('goal_metric', 'Metrics'),
  milestone('milestone', 'Milestones'),
  deliverable('deliverable', 'Deliverables'),
  capture('capture', 'Inbox'),
  definition('definition', 'Definition of done'),
  dependency('dependency', 'Dependencies'),
  tag('tag', 'Tags'),
  recurrence('recurrence', 'Recurrence');

  const WorkspaceKind(this.action, this.label);

  final String action;
  final String label;

  bool get versioned => switch (this) {
    capture || dependency || tag => false,
    _ => true,
  };
}

JsonObject jsonObject(Object? value) {
  if (value is! Map<String, dynamic>) {
    throw const NativeFailure(
      'invalid_response',
      'Expected a native record object.',
    );
  }

  return Map<String, Object?>.from(value);
}

List<JsonObject> jsonObjects(Object? value) {
  if (value is! List) {
    throw const NativeFailure(
      'invalid_response',
      'Expected a native record collection.',
    );
  }

  return value.map(jsonObject).toList(growable: false);
}

String requiredString(JsonObject value, String key) {
  final result = value[key];

  if (result is! String || result.isEmpty) {
    throw const NativeFailure(
      'invalid_response',
      'The native record is missing a required field.',
    );
  }

  return result;
}

int requiredRevision(JsonObject value) {
  final result = value['revision'];

  if (result is! int || result < 1) {
    throw const NativeFailure(
      'invalid_response',
      'The native record has an invalid revision.',
    );
  }

  return result;
}

Object? valueAt(JsonObject object, String path) {
  Object? current = object;

  for (final part in path.split('.')) {
    if (current is! Map) return null;

    current = current[part];
  }

  return current;
}

class WorkspaceRecord {
  WorkspaceRecord.fromJson(this.kind, JsonObject json)
    : data = Map.unmodifiable(json),
      revision = kind.versioned ? requiredRevision(json) : null,
      id = kind == WorkspaceKind.dependency
          ? '${requiredString(json, 'predecessor_task_id')}:'
                '${requiredString(json, 'successor_task_id')}'
          : requiredString(json, 'id');

  final WorkspaceKind kind;
  final JsonObject data;
  final String id;
  final int? revision;

  Object? value(String path) => valueAt(data, path);

  String get title => switch (kind) {
    WorkspaceKind.capture => requiredString(data, 'raw_text'),
    WorkspaceKind.lifeArea ||
    WorkspaceKind.metric ||
    WorkspaceKind.tag => requiredString(data, 'name'),
    WorkspaceKind.dependency => 'Task dependency',
    WorkspaceKind.recurrence =>
      '${value('rule.frequency') ?? 'Recurring'} series',
    _ => requiredString(data, 'title'),
  };

  String? get status => data['status'] as String?;

  bool get archived =>
      data['deleted_at'] != null ||
      data['archived_at'] != null ||
      status == 'archived';

  JsonObject get identity => {
    'id': id,
    if (revision != null) 'revision': revision,
  };

  JsonObject get mutationIdentity {
    if (kind == WorkspaceKind.definition) {
      return {
        'task_id': requiredString(data, 'task_id'),
        'item_id': id,
        'revision': revision,
      };
    }

    if (kind == WorkspaceKind.dependency) {
      return {
        'predecessor_task_id': data['predecessor_task_id'],
        'successor_task_id': data['successor_task_id'],
      };
    }

    return identity;
  }
}

class WorkspaceLocation {
  const WorkspaceLocation(
    this.kind, {
    this.parentId,
    this.parentTitle,
    this.projectId,
    this.taskFilter,
    this.attachedTags = false,
  });

  final WorkspaceKind kind;
  final String? parentId;
  final String? parentTitle;
  final String? projectId;
  final String? taskFilter;
  final bool attachedTags;

  String get key =>
      '${kind.name}:${parentId ?? ''}:${taskFilter ?? ''}:$attachedTags';

  String get title =>
      parentTitle == null ? kind.label : '${kind.label} · $parentTitle';
}

class WorkspacePage {
  const WorkspacePage({required this.records, required this.hasMore});

  final List<WorkspaceRecord> records;
  final bool hasMore;
}
