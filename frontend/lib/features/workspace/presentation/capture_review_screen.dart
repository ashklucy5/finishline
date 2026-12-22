import 'package:flutter/material.dart';

import '../../../design_system/components/controls.dart';
import '../../../design_system/components/feedback.dart';
import '../../../design_system/surfaces/glass_surface.dart';
import '../../../design_system/tokens/geometry.dart';
import '../application/workspace_repository.dart';
import '../domain/workspace_record.dart';
import 'workspace_fields.dart';
import 'workspace_form.dart';

class CaptureReviewScreen extends StatefulWidget {
  const CaptureReviewScreen({
    super.key,
    required this.capture,
    required this.repository,
    required this.onApproved,
  });

  final WorkspaceRecord capture;
  final WorkspaceRepository repository;
  final VoidCallback onApproved;

  @override
  State<CaptureReviewScreen> createState() => _CaptureReviewScreenState();
}

class _CaptureReviewScreenState extends State<CaptureReviewScreen> {
  JsonObject? _analysis;
  ReviewedCapture? _review;

  String _zone = '';

  WorkspaceRepository get repository => widget.repository;

  List<JsonObject> _items(Object? value) {
    return value == null ? const [] : jsonObjects(value);
  }

  Future<void> _analyze() async {
    await workspaceOverlay<bool>(
      context,
      WorkspaceForm(
        title: 'Analyze capture locally',
        repository: repository,
        fields: const [
          WorkspaceField(
            'timezone',
            'Time zone',
            required: true,
            hint: 'Explicit IANA time zone',
          ),
        ],
        initial: {'timezone': _zone},
        submitLabel: 'Analyze',
        onSave: (values) async {
          final zone = values['timezone'] as String;

          final analysis = await repository.analyzeCapture(
            widget.capture.id,
            zone,
          );

          if (!mounted) return;

          setState(() {
            if (zone != _zone) {
              _review = null;
            }

            _zone = zone;
            _analysis = analysis;
          });
        },
      ),
    );
  }

  Future<void> _submitReview(JsonObject input) async {
    final review = await repository.reviewCapture(
      widget.capture.id,
      _zone,
      input,
    );

    if (!mounted) return;

    setState(() {
      _review = review;
    });
  }

  Future<void> _editReview() async {
    final analysis = _analysis;

    if (analysis == null) return;

    final preview = jsonObject(analysis['preview']);
    final candidate = jsonObject(preview['candidate']);

    final previous = _review?.input;

    final customLines = <String>[];

    if (previous?['playbook_id'] == 'custom' && previous?['outline'] != null) {
      final outline = jsonObject(previous!['outline']);

      for (final item in _items(outline['work_items'])) {
        if (item['kind'] == 'task') {
          customLines.add(requiredString(item, 'title'));
        }
      }
    }

    await workspaceOverlay<bool>(
      context,
      WorkspaceForm(
        title: 'Review project objective',
        repository: repository,
        fields: const [
          titleField,
          WorkspaceField(
            'playbook_id',
            'Project structure',
            type: WorkspaceFieldType.choice,
            choices: [
              'thesis-project',
              'software-project',
              'job-search',
              'custom',
            ],
            required: true,
          ),
          WorkspaceField(
            'scope',
            'Scope',
            type: WorkspaceFieldType.multiline,
            required: true,
          ),
          WorkspaceField(
            'done',
            'Definition of done',
            type: WorkspaceFieldType.multiline,
            required: true,
          ),
          WorkspaceField(
            'progress',
            'Current progress',
            type: WorkspaceFieldType.multiline,
          ),
          WorkspaceField(
            'constraints',
            'Constraints',
            type: WorkspaceFieldType.multiline,
          ),
          WorkspaceField(
            'target_date',
            'Target date',
            type: WorkspaceFieldType.date,
          ),
          WorkspaceField(
            'custom_tasks',
            'Custom outline tasks',
            type: WorkspaceFieldType.multiline,
            hint:
                'For a new custom outline, '
                'enter one task per line.',
          ),
          WorkspaceField(
            'max_focus_minutes',
            'Maximum focus block (minutes)',
            type: WorkspaceFieldType.integer,
            initial: 0,
          ),
          WorkspaceField(
            'buffer_before_minutes',
            'Preparation buffer (minutes)',
            type: WorkspaceFieldType.integer,
            initial: 0,
          ),
          WorkspaceField(
            'break_after_minutes',
            'Recovery break (minutes)',
            type: WorkspaceFieldType.integer,
            initial: 0,
          ),
        ],
        initial: {
          if (candidate['title'] is String) 'title': candidate['title'],
          if (preview['selected_playbook'] is String)
            'playbook_id': preview['selected_playbook'],
          ...?previous,
          'custom_tasks': customLines.join('\n'),
        },
        submitLabel: 'Generate reviewed preview',
        onSave: (values) async {
          final playbook = values['playbook_id'] as String;

          final samePlaybook = previous?['playbook_id'] == playbook;

          final customText = '${values['custom_tasks'] ?? ''}';

          final customChanged = customText.trim() != customLines.join('\n');

          final input = <String, Object?>{
            if (samePlaybook) ...?previous,
            ...values,
          };

          input.remove('custom_tasks');

          input['target_date'] ??= '';
          input['max_focus_minutes'] ??= 0;
          input['buffer_before_minutes'] ??= 0;
          input['break_after_minutes'] ??= 0;

          if (!samePlaybook || (playbook == 'custom' && customChanged)) {
            input
              ..remove('outline')
              ..remove('dependencies')
              ..remove('task_estimates')
              ..remove('task_life_areas');

            input['answers'] = <String, String>{};
            input['task_minutes'] = <String, int>{};
          }

          input['answers'] ??= <String, String>{};
          input['task_minutes'] ??= <String, int>{};

          if (playbook == 'custom' && input['outline'] == null) {
            final titles = customText
                .split('\n')
                .map((line) => line.trim())
                .where((line) => line.isNotEmpty)
                .toList();

            if (titles.isEmpty) {
              throw const FormatException(
                'Enter at least one task '
                'for the custom outline.',
              );
            }

            input['outline'] = {
              'fact_requirements': <Object?>[],
              'work_items': [
                for (var index = 0; index < titles.length; index++)
                  {
                    'id': 'task-${index + 1}',
                    'kind': 'task',
                    'title': titles[index],
                    'position': index + 1,
                    'activity_level': 'recommended_support',
                  },
              ],
            };

            input['dependencies'] = <Object?>[];
          }

          await _submitReview(input);
        },
      ),
    );
  }

  Future<void> _editAnswers(ReviewedCapture review) async {
    final outline = jsonObject(review.plan['editable_outline']);

    final requirements = _items(outline['fact_requirements'])
        .where(
          (item) =>
              !(item['value_type'] == 'date' &&
                  '${item['key']}'.endsWith('.target_date')),
        )
        .toList();

    final existing = review.input['answers'] == null
        ? <String, Object?>{}
        : jsonObject(review.input['answers']);

    await workspaceOverlay<bool>(
      context,
      WorkspaceForm(
        title: 'Review clarification answers',
        repository: repository,
        fields: [
          for (var index = 0; index < requirements.length; index++)
            WorkspaceField(
              'answer_$index',
              '${requirements[index]['prompt'] ?? requirements[index]['key']}',
              type: WorkspaceFieldType.multiline,
              hint:
                  'Expected '
                  '${requirements[index]['value_type']}',
            ),
        ],
        initial: {
          for (var index = 0; index < requirements.length; index++)
            'answer_$index': existing[requirements[index]['key']],
        },
        submitLabel: 'Review answers',
        onSave: (values) async {
          final answers = <String, Object?>{};

          for (var index = 0; index < requirements.length; index++) {
            final value = '${values['answer_$index'] ?? ''}'.trim();

            if (value.isNotEmpty) {
              answers[requiredString(requirements[index], 'key')] = value;
            }
          }

          await _submitReview({...review.input, 'answers': answers});
        },
      ),
    );
  }

  Future<void> _editEstimate(ReviewedCapture review, JsonObject task) async {
    final key = requiredString(task, 'local_id');

    final minutes = Map<String, Object?>.from(
      (review.input['task_minutes'] as Map?) ?? {},
    );

    final ranges = Map<String, Object?>.from(
      (review.input['task_estimates'] as Map?) ?? {},
    );

    final lifeAreas = Map<String, Object?>.from(
      (review.input['task_life_areas'] as Map?) ?? {},
    );

    final existingRange = ranges[key] == null
        ? <String, Object?>{}
        : jsonObject(ranges[key]);

    await workspaceOverlay<bool>(
      context,
      WorkspaceForm(
        title: 'Estimate ${requiredString(task, 'title')}',
        repository: repository,
        fields: const [
          WorkspaceField(
            'optimistic_minutes',
            'Optimistic (minutes)',
            type: WorkspaceFieldType.integer,
          ),
          WorkspaceField(
            'likely_minutes',
            'Likely (minutes)',
            type: WorkspaceFieldType.integer,
          ),
          WorkspaceField(
            'pessimistic_minutes',
            'Pessimistic (minutes)',
            type: WorkspaceFieldType.integer,
          ),
          WorkspaceField(
            'life_area_id',
            'Life area',
            type: WorkspaceFieldType.relation,
            relation: WorkspaceKind.lifeArea,
          ),
        ],
        initial: {
          'likely_minutes': minutes[key],
          ...existingRange,
          'life_area_id': lifeAreas[key],
        },
        submitLabel: 'Review estimate',
        onSave: (values) async {
          final minimum = values['optimistic_minutes'] as int?;

          final likely = values['likely_minutes'] as int?;

          final maximum = values['pessimistic_minutes'] as int?;

          if ((minimum != null || maximum != null) &&
              (minimum == null || likely == null || maximum == null)) {
            throw const FormatException(
              'A duration range requires '
              'all three estimates.',
            );
          }

          final editedMinutes = Map.of(minutes)..remove(key);

          final editedRanges = Map.of(ranges)..remove(key);

          final editedLifeAreas = Map.of(lifeAreas)..remove(key);

          if (minimum != null && likely != null && maximum != null) {
            editedRanges[key] = {
              'optimistic_minutes': minimum,
              'likely_minutes': likely,
              'pessimistic_minutes': maximum,
            };
          } else if (likely != null) {
            editedMinutes[key] = likely;
          }

          if (values['life_area_id'] != null) {
            editedLifeAreas[key] = values['life_area_id'];
          }

          await _submitReview({
            ...review.input,
            'task_minutes': editedMinutes,
            'task_estimates': editedRanges,
            'task_life_areas': editedLifeAreas,
          });
        },
      ),
    );
  }

  Future<void> _editOutline(ReviewedCapture review) async {
    final outline = jsonObject(review.plan['editable_outline']);

    final items = _items(outline['work_items']);

    await workspaceOverlay<bool>(
      context,
      WorkspaceForm(
        title: 'Edit reviewed project outline',
        repository: repository,
        fields: [
          for (var index = 0; index < items.length; index++) ...[
            WorkspaceField(
              'keep_$index',
              'Keep ${items[index]['title']}',
              type: WorkspaceFieldType.boolean,
              initial: true,
            ),
            WorkspaceField('title_$index', 'Title', required: true),
            WorkspaceField(
              'description_$index',
              'Description',
              type: WorkspaceFieldType.multiline,
            ),
          ],
          const WorkspaceField(
            'additional_tasks',
            'Additional tasks',
            type: WorkspaceFieldType.multiline,
            hint:
                'One task per line. Removed tasks '
                'lose their reviewed edges.',
          ),
        ],
        initial: {
          for (var index = 0; index < items.length; index++) ...{
            'title_$index': items[index]['title'],
            'description_$index': items[index]['description'],
          },
        },
        submitLabel: 'Review edited outline',
        onSave: (values) async {
          final retained = <JsonObject>[
            for (var index = 0; index < items.length; index++)
              if (values['keep_$index'] == true)
                {
                  ...items[index],
                  'title': values['title_$index'],
                  'description': values['description_$index'],
                },
          ];

          final usedIds = {
            for (final item in items) requiredString(item, 'id'),
          };

          var nextId = 1;
          var maxPosition = 0;

          for (final item in retained) {
            final position = item['position'] as int;

            if (position > maxPosition) {
              maxPosition = position;
            }
          }

          final newTitles = '${values['additional_tasks'] ?? ''}'
              .split('\n')
              .map((value) => value.trim())
              .where((value) => value.isNotEmpty);

          for (final title in newTitles) {
            while (usedIds.contains('added-task-$nextId')) {
              nextId++;
            }

            final id = 'added-task-$nextId';

            usedIds.add(id);

            nextId++;
            maxPosition++;

            retained.add({
              'id': id,
              'kind': 'task',
              'title': title,
              'position': maxPosition,
              'activity_level': 'recommended_support',
            });
          }

          final retainedIds = {
            for (final item in retained) requiredString(item, 'id'),
          };

          for (final item in retained) {
            final parent = item['parent_id'];

            if (parent != null &&
                parent != '' &&
                !retainedIds.contains(parent)) {
              item.remove('parent_id');
            }
          }

          final dependencies = _items(
            jsonObject(review.plan['graph'])['dependencies'],
          );

          final input = <String, Object?>{
            ...review.input,
            'outline': {
              'fact_requirements': outline['fact_requirements'] ?? [],
              'work_items': retained,
            },
            'dependencies': [
              for (final edge in dependencies)
                if (retainedIds.contains(edge['predecessor']) &&
                    retainedIds.contains(edge['successor']))
                  edge,
            ],
          };

          for (final field in [
            'task_minutes',
            'task_estimates',
            'task_life_areas',
          ]) {
            final previous = (input[field] as Map?) ?? {};

            input[field] = {
              for (final entry in previous.entries)
                if (retainedIds.contains(entry.key))
                  (entry.key as String): entry.value,
            };
          }

          await _submitReview(input);
        },
      ),
    );
  }

  Future<void> _editDependency(ReviewedCapture review, {int? index}) async {
    final edges = _items(jsonObject(review.plan['graph'])['dependencies']);

    final taskIds = [
      for (final task in review.tasks) requiredString(task, 'local_id'),
    ];

    final initial = index == null ? <String, Object?>{} : edges[index];

    await workspaceOverlay<bool>(
      context,
      WorkspaceForm(
        title: index == null ? 'Add dependency' : 'Edit dependency',
        repository: repository,
        fields: [
          WorkspaceField(
            'predecessor',
            'Predecessor',
            type: WorkspaceFieldType.choice,
            choices: taskIds,
            required: true,
          ),
          WorkspaceField(
            'successor',
            'Successor',
            type: WorkspaceFieldType.choice,
            choices: taskIds,
            required: true,
          ),
          const WorkspaceField(
            'type',
            'Relationship',
            type: WorkspaceFieldType.choice,
            choices: dependencyTypes,
            initial: 'finish_to_start',
            required: true,
          ),
          const WorkspaceField(
            'lag_minutes',
            'Lag (minutes)',
            type: WorkspaceFieldType.integer,
            initial: 0,
          ),
          const WorkspaceField(
            'reason',
            'Reason',
            type: WorkspaceFieldType.multiline,
          ),
        ],
        initial: initial,
        submitLabel: 'Review dependencies',
        onSave: (values) async {
          final edited = [...edges];

          final dependency = <String, Object?>{
            ...values,
            'lag_minutes': values['lag_minutes'] ?? 0,
          };

          if (index == null) {
            edited.add(dependency);
          } else {
            edited[index] = dependency;
          }

          await _submitReview({...review.input, 'dependencies': edited});
        },
      ),
    );
  }

  Future<void> _removeDependency(ReviewedCapture review, int index) async {
    final edges = _items(jsonObject(review.plan['graph'])['dependencies']);

    await workspaceOverlay<bool>(
      context,
      WorkspaceForm(
        title: 'Remove dependency from the proposal?',
        repository: repository,
        fields: const [],
        submitLabel: 'Review removal',
        onSave: (_) async {
          final edited = [...edges]..removeAt(index);

          await _submitReview({...review.input, 'dependencies': edited});
        },
      ),
    );
  }

  Future<void> _approve(ReviewedCapture review) async {
    if (!identical(review, _review) || review.needsClarification) {
      return;
    }

    final approved = await workspaceOverlay<bool>(
      context,
      WorkspaceForm(
        title: 'Approve creation of the reviewed project?',
        repository: repository,
        fields: const [],
        submitLabel: 'Approve and create project',
        onSave: (_) async {
          await repository.approveCapture(review);
        },
      ),
    );

    if (mounted && approved == true) {
      widget.onApproved();
    }
  }

  String _taskTitle(ReviewedCapture review, Object? key) {
    for (final task in review.tasks) {
      if (task['local_id'] == key) {
        return requiredString(task, 'title');
      }
    }

    return '$key';
  }

  Widget _action(String label, VoidCallback onPressed) {
    return AppButton(
      label: label,
      variant: AppButtonVariant.secondary,
      onPressed: onPressed,
    );
  }

  Widget _sectionTitle(String title) {
    return Text(title, style: Theme.of(context).textTheme.titleMedium);
  }

  Widget _analysisContent(JsonObject analysis) {
    final preview = jsonObject(analysis['preview']);

    final candidate = jsonObject(preview['candidate']);

    final matches = _items(analysis['similar_records']);

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _sectionTitle('Interpretation'),
        const SizedBox(height: AppSpace.sm),
        Text('Type: ${humanize('${candidate['kind']}')}'),
        Text('Confidence: ${candidate['confidence']}'),
        Text('Reason: ${candidate['reason_code']}'),
        if (candidate['title'] != null)
          Text('Suggested title: ${candidate['title']}'),
        if (preview['deadline_at'] != null)
          Text(
            'Extracted deadline: '
            '${preview['deadline_at']}',
          ),
        if (preview['effort_minutes'] != null)
          Text(
            'Extracted effort: '
            '${preview['effort_minutes']} minutes',
          ),
        for (final fact in _items(preview['facts']))
          Padding(
            padding: const EdgeInsets.only(top: AppSpace.xs),
            child: Text(
              '${fact['key']}: '
              '${fact['expression']} '
              '(${fact['rule_id']})',
            ),
          ),
        const SizedBox(height: AppSpace.md),
        _sectionTitle('Similar records'),
        if (matches.isEmpty)
          Text(
            analysis['duplicate_state'] == 'checked'
                ? 'No similar records returned.'
                : 'Duplicate search was not completed.',
          ),
        for (final match in matches)
          ListTile(
            contentPadding: EdgeInsets.zero,
            title: Text('${match['title']}'),
            subtitle: Text('${match['entity_type']}'),
          ),
        for (final issue in (preview['issues'] as List? ?? const []))
          Text('$issue'),
        for (final question in _items(preview['questions']))
          Padding(
            padding: const EdgeInsets.only(top: AppSpace.sm),
            child: Text('${question['prompt']}'),
          ),
        const SizedBox(height: AppSpace.md),
        Text(
          'Capacity assessment: '
          '${analysis['capacity_state']}',
        ),
        const SizedBox(height: AppSpace.md),
        Align(
          alignment: Alignment.centerLeft,
          child: AppButton(
            label: _review == null ? 'Review project' : 'Edit objective',
            onPressed: _editReview,
          ),
        ),
      ],
    );
  }

  Widget _clarificationContent(ReviewedCapture review) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _sectionTitle('Clarification'),
        for (final question in review.questions)
          Padding(
            padding: const EdgeInsets.only(top: AppSpace.sm),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text('${question['prompt']}'),
                Text('${question['reason']}'),
                if (question['blocks_scope'] == true)
                  const Text('Required before approval'),
              ],
            ),
          ),
      ],
    );
  }

  Widget _taskContent(ReviewedCapture review, JsonObject task) {
    final key = requiredString(task, 'local_id');

    final likely = valueAt(review.input, 'task_minutes.$key');

    final range = (review.input['task_estimates'] as Map?)?[key];

    final String estimate;

    if (range is Map && range['likely_minutes'] != null) {
      estimate =
          '${range['optimistic_minutes']}–'
          '${range['pessimistic_minutes']} minutes '
          '(${range['likely_minutes']} likely)';
    } else if (likely != null) {
      estimate = '$likely minutes';
    } else {
      estimate = 'Estimate not supplied';
    }

    return ListTile(
      contentPadding: EdgeInsets.zero,
      title: Text(requiredString(task, 'title')),
      subtitle: Text(estimate),
      trailing: AppIconButton(
        icon: Icons.schedule_outlined,
        label: 'Review task estimate',
        onPressed: () {
          _editEstimate(review, task);
        },
      ),
    );
  }

  Widget _dependencyContent(ReviewedCapture review, List<JsonObject> edges) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _sectionTitle('Dependencies'),
        for (var index = 0; index < edges.length; index++)
          ListTile(
            contentPadding: EdgeInsets.zero,
            title: Text(
              '${_taskTitle(review, edges[index]['predecessor'])}'
              ' → '
              '${_taskTitle(review, edges[index]['successor'])}',
            ),
            subtitle: Text('${edges[index]['reason'] ?? ''}'),
            trailing: Wrap(
              children: [
                AppIconButton(
                  icon: Icons.edit_outlined,
                  label: 'Edit dependency',
                  onPressed: () {
                    _editDependency(review, index: index);
                  },
                ),
                AppIconButton(
                  icon: Icons.close,
                  label: 'Remove dependency',
                  onPressed: () {
                    _removeDependency(review, index);
                  },
                ),
              ],
            ),
          ),
        Align(
          alignment: Alignment.centerLeft,
          child: _action('Add dependency', () => _editDependency(review)),
        ),
      ],
    );
  }

  Widget _reviewContent(ReviewedCapture review) {
    final plan = review.plan;

    final graph = jsonObject(plan['graph']);

    final edges = _items(graph['dependencies']);

    final schedule = review.report['schedule'] == null
        ? null
        : jsonObject(review.report['schedule']);

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _sectionTitle('Reviewed proposal'),
        const SizedBox(height: AppSpace.sm),
        Text(requiredString(jsonObject(review.proposal['objective']), 'title')),
        const Text('Preview only. No project has been created.'),
        const SizedBox(height: AppSpace.md),
        Wrap(
          spacing: AppSpace.sm,
          runSpacing: AppSpace.sm,
          children: [
            _action('Clarify inputs', () => _editAnswers(review)),
            _action('Edit outline', () => _editOutline(review)),
          ],
        ),
        if (review.questions.isNotEmpty) ...[
          const SizedBox(height: AppSpace.md),
          _clarificationContent(review),
        ],
        const SizedBox(height: AppSpace.md),
        if (_items(review.proposal['milestones']).isNotEmpty) ...[
          _sectionTitle('Milestones'),
          for (final milestone in _items(review.proposal['milestones']))
            ListTile(
              contentPadding: EdgeInsets.zero,
              title: Text(requiredString(milestone, 'title')),
            ),
          const SizedBox(height: AppSpace.md),
        ],
        _sectionTitle('Tasks and estimates'),
        for (final task in review.tasks) _taskContent(review, task),
        Text(
          'Known workload: '
          '${plan['known_work_minutes']} minutes',
        ),
        if (plan['critical_path_minutes'] != null)
          Text(
            'Dependency-only critical path: '
            '${plan['critical_path_minutes']} minutes',
          ),
        Text(
          'Tasks without estimates: '
          '${(plan['missing_estimates'] as List? ?? const []).length}',
        ),
        const SizedBox(height: AppSpace.md),
        _dependencyContent(review, edges),
        const SizedBox(height: AppSpace.md),
        Text('Capacity: ${review.report['capacity_state']}'),
        if (schedule != null) ...[
          Text('Schedule assessment: ${schedule['state']}'),
          Text('Placed tasks: ${schedule['placed_tasks']}'),
          Text('Unplaced tasks: ${schedule['unplaced_tasks']}'),
        ],
        for (final notice in (plan['notices'] as List? ?? const []))
          Padding(
            padding: const EdgeInsets.only(top: AppSpace.xs),
            child: Text(
              '$notice',
              style: Theme.of(context).textTheme.bodySmall,
            ),
          ),
        const SizedBox(height: AppSpace.lg),
        AppButton(
          label: 'Approve reviewed project',
          icon: Icons.check,
          onPressed:
              review.needsClarification ||
                  !repository.supports('capture.approve')
              ? null
              : () => _approve(review),
        ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    if (!repository.supports('capture.analyze') ||
        !repository.supports('capture.review')) {
      return const AppNotice(
        title: 'Native compiler unavailable',
        message:
            'Install the current FINISHLINE '
            'native library.',
      );
    }

    return GlassSurface(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text('Idea compiler', style: Theme.of(context).textTheme.titleLarge),
          const SizedBox(height: AppSpace.sm),
          Align(
            alignment: Alignment.centerLeft,
            child: AppButton(
              label: _analysis == null ? 'Analyze capture' : 'Analyze again',
              onPressed: _analyze,
            ),
          ),
          if (_analysis != null) ...[
            const SizedBox(height: AppSpace.lg),
            _analysisContent(_analysis!),
          ],
          if (_review != null) ...[
            const SizedBox(height: AppSpace.lg),
            _reviewContent(_review!),
          ],
        ],
      ),
    );
  }
}
