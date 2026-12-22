import '../domain/workspace_record.dart';

enum WorkspaceFieldType {
  text,
  multiline,
  integer,
  decimal,
  instant,
  date,
  choice,
  boolean,
  relation,
  weekdays,
}

class WorkspaceField {
  const WorkspaceField(
    this.key,
    this.label, {
    this.type = WorkspaceFieldType.text,
    this.required = false,
    this.initial,
    this.choices = const [],
    this.relation,
    this.createOnly = false,
    this.hint,
  });

  final String key;
  final String label;
  final WorkspaceFieldType type;
  final bool required;
  final Object? initial;
  final List<String> choices;
  final WorkspaceKind? relation;
  final bool createOnly;
  final String? hint;
}

const priorityField = WorkspaceField(
  'priority',
  'Priority (1–5)',
  type: WorkspaceFieldType.integer,
  initial: 3,
  required: true,
);

const titleField = WorkspaceField('title', 'Title', required: true);

const descriptionField = WorkspaceField(
  'description',
  'Description',
  type: WorkspaceFieldType.multiline,
);

const dependencyTypes = [
  'finish_to_start',
  'start_to_start',
  'finish_to_finish',
  'start_to_finish',
];

List<WorkspaceField> fieldsFor(WorkspaceKind kind) {
  return switch (kind) {
    WorkspaceKind.project => const [
      titleField,
      descriptionField,
      priorityField,
      WorkspaceField(
        'timezone',
        'Time zone',
        required: true,
        hint: 'Asia/Tokyo, Asia/Shanghai or UTC',
      ),
      WorkspaceField(
        'start_date',
        'Start timestamp',
        type: WorkspaceFieldType.instant,
      ),
      WorkspaceField(
        'target_date',
        'Target timestamp',
        type: WorkspaceFieldType.instant,
      ),
    ],

    WorkspaceKind.lifeArea => const [
      WorkspaceField('name', 'Name', required: true),
      descriptionField,
      WorkspaceField('color', 'Classification color', hint: 'Optional'),
      WorkspaceField(
        'sort_order',
        'Order',
        type: WorkspaceFieldType.integer,
        initial: 0,
      ),
    ],

    WorkspaceKind.goal => const [
      titleField,
      WorkspaceField(
        'area_id',
        'Life area',
        type: WorkspaceFieldType.relation,
        relation: WorkspaceKind.lifeArea,
        required: true,
      ),
      WorkspaceField('outcome', 'Desired outcome', required: true),
      WorkspaceField(
        'success_criteria',
        'Success criteria',
        type: WorkspaceFieldType.multiline,
      ),
      priorityField,
      WorkspaceField(
        'target_date',
        'Target timestamp',
        type: WorkspaceFieldType.instant,
      ),
    ],

    WorkspaceKind.metric => const [
      WorkspaceField('name', 'Metric name', required: true),
      WorkspaceField(
        'direction',
        'Direction',
        type: WorkspaceFieldType.choice,
        choices: ['increase', 'decrease', 'maintain'],
        initial: 'increase',
        required: true,
      ),
      WorkspaceField(
        'target_value',
        'Target value',
        type: WorkspaceFieldType.decimal,
        required: true,
      ),
      WorkspaceField(
        'current_value',
        'Current measurement',
        type: WorkspaceFieldType.decimal,
        createOnly: true,
      ),
      WorkspaceField(
        'baseline_value',
        'Baseline value',
        type: WorkspaceFieldType.decimal,
      ),
      WorkspaceField('unit', 'Unit'),
      WorkspaceField(
        'maintain_min_value',
        'Acceptable minimum',
        type: WorkspaceFieldType.decimal,
      ),
      WorkspaceField(
        'maintain_max_value',
        'Acceptable maximum',
        type: WorkspaceFieldType.decimal,
      ),
    ],

    WorkspaceKind.milestone => const [
      titleField,
      descriptionField,
      WorkspaceField(
        'target_at',
        'Target timestamp',
        type: WorkspaceFieldType.instant,
      ),
      WorkspaceField(
        'sequence',
        'Sequence',
        type: WorkspaceFieldType.integer,
        required: true,
        initial: 1,
      ),
    ],

    WorkspaceKind.deliverable => const [
      titleField,
      WorkspaceField(
        'acceptance_criteria',
        'Acceptance criteria',
        type: WorkspaceFieldType.multiline,
      ),
      WorkspaceField(
        'milestone_id',
        'Milestone',
        type: WorkspaceFieldType.relation,
        relation: WorkspaceKind.milestone,
      ),
    ],

    WorkspaceKind.task => const [
      titleField,
      descriptionField,
      WorkspaceField(
        'type',
        'Task type',
        type: WorkspaceFieldType.choice,
        choices: ['task', 'habit', 'event'],
        initial: 'task',
        required: true,
      ),
      priorityField,
      WorkspaceField(
        'project_id',
        'Project',
        type: WorkspaceFieldType.relation,
        relation: WorkspaceKind.project,
      ),
      WorkspaceField(
        'life_area_id',
        'Life area',
        type: WorkspaceFieldType.relation,
        relation: WorkspaceKind.lifeArea,
      ),
      WorkspaceField(
        'milestone_id',
        'Milestone',
        type: WorkspaceFieldType.relation,
        relation: WorkspaceKind.milestone,
      ),
      WorkspaceField(
        'parent_task_id',
        'Parent task',
        type: WorkspaceFieldType.relation,
        relation: WorkspaceKind.task,
      ),
      WorkspaceField(
        'estimate.minimum_minutes',
        'Minimum effort (minutes)',
        type: WorkspaceFieldType.integer,
      ),
      WorkspaceField(
        'estimate.likely_minutes',
        'Likely effort (minutes)',
        type: WorkspaceFieldType.integer,
      ),
      WorkspaceField(
        'estimate.maximum_minutes',
        'Maximum effort (minutes)',
        type: WorkspaceFieldType.integer,
      ),
      WorkspaceField(
        'deadline.kind',
        'Deadline type',
        type: WorkspaceFieldType.choice,
        choices: ['hard', 'flexible'],
      ),
      WorkspaceField(
        'deadline.due_date',
        'Due date',
        type: WorkspaceFieldType.date,
      ),
      WorkspaceField(
        'deadline.due_at',
        'Due timestamp',
        type: WorkspaceFieldType.instant,
        hint: 'Use a date or timestamp, not both',
      ),
      WorkspaceField(
        'deadline.flexible_until',
        'Flexible until',
        type: WorkspaceFieldType.instant,
      ),
    ],

    WorkspaceKind.definition => const [
      titleField,
      descriptionField,
      WorkspaceField(
        'required',
        'Required for completion',
        type: WorkspaceFieldType.boolean,
        initial: true,
      ),
      WorkspaceField(
        'position',
        'Position',
        type: WorkspaceFieldType.integer,
        initial: 0,
        required: true,
      ),
    ],

    WorkspaceKind.dependency => const [
      WorkspaceField(
        'predecessor_task_id',
        'Predecessor task',
        type: WorkspaceFieldType.relation,
        relation: WorkspaceKind.task,
        required: true,
        createOnly: true,
      ),
      WorkspaceField(
        'successor_task_id',
        'Successor task',
        type: WorkspaceFieldType.relation,
        relation: WorkspaceKind.task,
        required: true,
        createOnly: true,
      ),
      WorkspaceField(
        'type',
        'Relationship',
        type: WorkspaceFieldType.choice,
        choices: dependencyTypes,
        initial: 'finish_to_start',
        required: true,
      ),
      WorkspaceField(
        'lag_minutes',
        'Lag (minutes)',
        type: WorkspaceFieldType.integer,
        initial: 0,
      ),
    ],

    WorkspaceKind.tag => const [
      WorkspaceField('name', 'Tag name', required: true),
      WorkspaceField('color', 'Classification color'),
    ],

    WorkspaceKind.recurrence => const [
      WorkspaceField(
        'rule.frequency',
        'Frequency',
        type: WorkspaceFieldType.choice,
        choices: ['daily', 'weekly', 'monthly'],
        initial: 'daily',
        required: true,
      ),
      WorkspaceField(
        'rule.interval',
        'Interval',
        type: WorkspaceFieldType.integer,
        initial: 1,
        required: true,
      ),
      WorkspaceField(
        'rule.weekdays',
        'Weekdays',
        type: WorkspaceFieldType.weekdays,
        hint: 'Weekly rules: 0=Sun, 1=Mon, …, 6=Sat',
      ),
      WorkspaceField(
        'rule.day_of_month',
        'Day of month',
        type: WorkspaceFieldType.integer,
        hint: 'Monthly rules only',
      ),
      WorkspaceField(
        'schedule.start_date',
        'Start date',
        type: WorkspaceFieldType.date,
        required: true,
      ),
      WorkspaceField(
        'schedule.local_time',
        'Local time',
        required: true,
        hint: 'HH:mm',
      ),
      WorkspaceField(
        'schedule.time_zone',
        'Time zone',
        required: true,
        hint: 'Explicit IANA time zone',
      ),
      WorkspaceField(
        'schedule.end_date',
        'End date',
        type: WorkspaceFieldType.date,
      ),
      WorkspaceField(
        'schedule.max_occurrences',
        'Maximum occurrences',
        type: WorkspaceFieldType.integer,
      ),
    ],

    WorkspaceKind.capture => const [
      WorkspaceField(
        'raw_text',
        'Idea or thought',
        type: WorkspaceFieldType.multiline,
        required: true,
      ),
    ],
  };
}

List<String> lifecycleStatuses(WorkspaceKind kind) {
  return switch (kind) {
    WorkspaceKind.project => [
      'planning',
      'active',
      'on_hold',
      'completed',
      'cancelled',
    ],

    WorkspaceKind.goal => [
      'draft',
      'active',
      'paused',
      'completed',
      'cancelled',
    ],

    WorkspaceKind.task => ['ready', 'in_progress', 'on_hold', 'cancelled'],

    WorkspaceKind.milestone => [
      'planned',
      'in_progress',
      'completed',
      'missed',
      'cancelled',
    ],

    WorkspaceKind.deliverable => [
      'planned',
      'in_progress',
      'accepted',
      'rejected',
    ],

    _ => const [],
  };
}

String humanize(String value) {
  final words = value.replaceAll('_', ' ');

  if (words.isEmpty) return words;

  return '${words[0].toUpperCase()}${words.substring(1)}';
}

JsonObject initialFields(WorkspaceLocation location, WorkspaceRecord? record) {
  if (record != null) {
    return Map.of(record.data);
  }

  final id = location.parentId;

  if (id == null) {
    return {};
  }

  return switch (location.kind) {
    WorkspaceKind.goal => {'area_id': id},

    WorkspaceKind.metric => {'goal_id': id},

    WorkspaceKind.milestone || WorkspaceKind.deliverable => {'project_id': id},

    WorkspaceKind.task => {
      (location.taskFilter ?? 'project_id'): id,
      if (location.projectId != null) 'project_id': location.projectId,
    },

    WorkspaceKind.definition => {'task_id': id},

    WorkspaceKind.dependency => {'successor_task_id': id},

    WorkspaceKind.recurrence => {'template_task_id': id},

    _ => <String, Object?>{},
  };
}

JsonObject buildWorkspacePayload(
  WorkspaceLocation location,
  WorkspaceRecord? existing,
  JsonObject fields,
) {
  final result = <String, Object?>{...fields};

  final kind = location.kind;

  if (kind == WorkspaceKind.task) {
    for (final key in [
      'project_id',
      'life_area_id',
      'milestone_id',
      'parent_task_id',
    ]) {
      if (result[key] == null) {
        result.remove(key);

        if (existing?.value(key) != null) {
          final relation = key.substring(0, key.length - 3);

          result['clear_$relation'] = true;
        }
      }
    }
  }

  for (final group in ['estimate', 'deadline', 'rule', 'schedule']) {
    final nested = <String, Object?>{};

    for (final key in result.keys.toList()) {
      if (!key.startsWith('$group.')) {
        continue;
      }

      final value = result.remove(key);

      if (value != null) {
        nested[key.substring(group.length + 1)] = value;
      }
    }

    if (nested.isNotEmpty) {
      result[group] = nested;
    } else if (kind == WorkspaceKind.task && existing?.value(group) != null) {
      result['clear_$group'] = true;
    }
  }

  if (existing == null && kind != WorkspaceKind.task) {
    final seed = initialFields(location, null);

    for (final key in [
      'project_id',
      'goal_id',
      'task_id',
      'template_task_id',
    ]) {
      if (seed.containsKey(key)) {
        result.putIfAbsent(key, () => seed[key]);
      }
    }
  }

  if (kind == WorkspaceKind.capture) {
    result['source'] = 'manual';
  }

  return result;
}
