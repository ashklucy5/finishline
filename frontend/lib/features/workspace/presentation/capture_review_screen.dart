import 'package:finishline/design_system/localization/deep_localization.dart';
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
        title: context.l10n.deepAnalyzeCaptureLocally,
        repository: repository,
        fields: [
          WorkspaceField(
            'timezone',
            context.l10n.deepTimeZone,
            required: true,
            hint: context.l10n.deepExplicitIANATimeZone,
          ),
        ],
        initial: {'timezone': _zone},
        submitLabel: context.l10n.deepAnalyze,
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
        title: context.l10n.deepReviewProjectObjective,
        repository: repository,
        fields: [
          titleField,
          WorkspaceField(
            'playbook_id',
            context.l10n.deepProjectStructure,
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
            context.l10n.deepScope,
            type: WorkspaceFieldType.multiline,
            required: true,
          ),
          WorkspaceField(
            'done',
            context.l10n.deepDefinitionOfDone,
            type: WorkspaceFieldType.multiline,
            required: true,
          ),
          WorkspaceField(
            'progress',
            context.l10n.deepCurrentProgress,
            type: WorkspaceFieldType.multiline,
          ),
          WorkspaceField(
            'constraints',
            context.l10n.deepConstraints,
            type: WorkspaceFieldType.multiline,
          ),
          WorkspaceField(
            'target_date',
            context.l10n.deepTargetDate,
            type: WorkspaceFieldType.date,
          ),
          WorkspaceField(
            'custom_tasks',
            context.l10n.deepCustomOutlineTasks,
            type: WorkspaceFieldType.multiline,
            hint:
                context.l10n.deepForANewCustomOutlineEnter,
          ),
          WorkspaceField(
            'max_focus_minutes',
            context.l10n.deepMaximumFocusBlockMinutes,
            type: WorkspaceFieldType.integer,
            initial: 0,
          ),
          WorkspaceField(
            'buffer_before_minutes',
            context.l10n.deepPreparationBufferMinutes,
            type: WorkspaceFieldType.integer,
            initial: 0,
          ),
          WorkspaceField(
            'break_after_minutes',
            context.l10n.deepRecoveryBreakMinutes,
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
        submitLabel: context.l10n.deepGenerateReviewedPreview,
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
              throw FormatException(
                context.l10n.deepEnterAtLeastOneTaskFor,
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
        title: context.l10n.deepReviewClarificationAnswers,
        repository: repository,
        fields: [
          for (var index = 0; index < requirements.length; index++)
            WorkspaceField(
              'answer_$index',
              '${requirements[index]['prompt'] ?? requirements[index]['key']}',
              type: WorkspaceFieldType.multiline,
              hint:
                  context.l10n.deepExpectedValue(context.l10n.deepCode(displayValue(requirements[index]['value_type']))),
            ),
        ],
        initial: {
          for (var index = 0; index < requirements.length; index++)
            'answer_$index': existing[requirements[index]['key']],
        },
        submitLabel: context.l10n.deepReviewAnswers,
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
        title: context.l10n.deepEstimateTask(displayValue(requiredString(task, 'title'))),
        repository: repository,
        fields: [
          WorkspaceField(
            'optimistic_minutes',
            context.l10n.deepOptimisticMinutes,
            type: WorkspaceFieldType.integer,
          ),
          WorkspaceField(
            'likely_minutes',
            context.l10n.deepLikelyMinutes,
            type: WorkspaceFieldType.integer,
          ),
          WorkspaceField(
            'pessimistic_minutes',
            context.l10n.deepPessimisticMinutes,
            type: WorkspaceFieldType.integer,
          ),
          WorkspaceField(
            'life_area_id',
            context.l10n.deepLifeArea,
            type: WorkspaceFieldType.relation,
            relation: WorkspaceKind.lifeArea,
          ),
        ],
        initial: {
          'likely_minutes': minutes[key],
          ...existingRange,
          'life_area_id': lifeAreas[key],
        },
        submitLabel: context.l10n.deepReviewEstimate,
        onSave: (values) async {
          final minimum = values['optimistic_minutes'] as int?;

          final likely = values['likely_minutes'] as int?;

          final maximum = values['pessimistic_minutes'] as int?;

          if ((minimum != null || maximum != null) &&
              (minimum == null || likely == null || maximum == null)) {
            throw FormatException(
              context.l10n.deepADurationRangeRequiresAllThree,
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
        title: context.l10n.deepEditReviewedProjectOutline,
        repository: repository,
        fields: [
          for (var index = 0; index < items.length; index++) ...[
            WorkspaceField(
              'keep_$index',
              context.l10n.deepKeepTask(displayValue(items[index]['title'])),
              type: WorkspaceFieldType.boolean,
              initial: true,
            ),
            WorkspaceField('title_$index', context.l10n.deepTitle, required: true),
            WorkspaceField(
              'description_$index',
              context.l10n.deepDescription,
              type: WorkspaceFieldType.multiline,
            ),
          ],
          WorkspaceField(
            'additional_tasks',
            context.l10n.deepAdditionalTasks,
            type: WorkspaceFieldType.multiline,
            hint:
                context.l10n.deepOneTaskPerLineRemovedTasks,
          ),
        ],
        initial: {
          for (var index = 0; index < items.length; index++) ...{
            'title_$index': items[index]['title'],
            'description_$index': items[index]['description'],
          },
        },
        submitLabel: context.l10n.deepReviewEditedOutline,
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
        title: index == null ? context.l10n.deepAddDependency : context.l10n.deepEditDependency,
        repository: repository,
        fields: [
          WorkspaceField(
            'predecessor',
            context.l10n.deepPredecessor,
            type: WorkspaceFieldType.choice,
            choices: taskIds,
            required: true,
          ),
          WorkspaceField(
            'successor',
            context.l10n.deepSuccessor,
            type: WorkspaceFieldType.choice,
            choices: taskIds,
            required: true,
          ),
          WorkspaceField(
            'type',
            context.l10n.deepRelationship,
            type: WorkspaceFieldType.choice,
            choices: dependencyTypes,
            initial: 'finish_to_start',
            required: true,
          ),
          WorkspaceField(
            'lag_minutes',
            context.l10n.deepLagMinutes,
            type: WorkspaceFieldType.integer,
            initial: 0,
          ),
          WorkspaceField(
            'reason',
            context.l10n.deepReason,
            type: WorkspaceFieldType.multiline,
          ),
        ],
        initial: initial,
        submitLabel: context.l10n.deepReviewDependencies,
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
        title: context.l10n.deepRemoveDependencyFromTheProposal,
        repository: repository,
        fields: const [],
        submitLabel: context.l10n.deepReviewRemoval,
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
        title: context.l10n.deepApproveCreationOfTheReviewedProject,
        repository: repository,
        fields: const [],
        submitLabel: context.l10n.deepApproveAndCreateProject,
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
        _sectionTitle(context.l10n.deepInterpretation),
        const SizedBox(height: AppSpace.sm),
        Text(context.l10n.deepCaptureType(displayValue(context.l10n.deepCode('${candidate['kind']}')))),
        Text(context.l10n.deepCaptureConfidence(displayValue(candidate['confidence']))),
        Text(context.l10n.deepCaptureReason(context.l10n.deepCode(displayValue(candidate['reason_code'])))),
        if (candidate['title'] != null)
          Text(context.l10n.deepSuggestedTitleLabel(displayValue(candidate['title']))),
        if (preview['deadline_at'] != null)
          Text(
            context.l10n.deepExtractedDeadline(displayValue(preview['deadline_at'])),
          ),
        if (preview['effort_minutes'] != null)
          Text(
            context.l10n.deepExtractedEffort(displayValue(preview['effort_minutes'])),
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
        _sectionTitle(context.l10n.deepSimilarRecords),
        if (matches.isEmpty)
          Text(
            analysis['duplicate_state'] == 'checked'
                ? context.l10n.deepNoSimilarRecordsReturned
                : context.l10n.deepDuplicateSearchWasNotCompleted,
          ),
        for (final match in matches)
          ListTile(
            contentPadding: EdgeInsets.zero,
            title: Text('${match['title']}'),
            subtitle: Text(context.l10n.deepCode(displayValue(match['entity_type']))),
          ),
        for (final issue in (preview['issues'] as List? ?? const []))
          Text(context.l10n.deepTerm(displayValue(issue))),
        for (final question in _items(preview['questions']))
          Padding(
            padding: const EdgeInsets.only(top: AppSpace.sm),
            child: Text('${question['prompt']}'),
          ),
        const SizedBox(height: AppSpace.md),
        Text(
          context.l10n.deepCapacityAssessment(context.l10n.deepCode(displayValue(analysis['capacity_state']))),
        ),
        const SizedBox(height: AppSpace.md),
        Align(
          alignment: Alignment.centerLeft,
          child: AppButton(
            label: _review == null ? context.l10n.deepReviewProject : context.l10n.deepEditObjective,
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
        _sectionTitle(context.l10n.deepClarification),
        for (final question in review.questions)
          Padding(
            padding: const EdgeInsets.only(top: AppSpace.sm),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text('${question['prompt']}'),
                Text('${question['reason']}'),
                if (question['blocks_scope'] == true)
                  Text(context.l10n.deepRequiredBeforeApproval),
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
          context.l10n.deepEffortRange(displayValue(range['optimistic_minutes']), displayValue(range['pessimistic_minutes']), displayValue(range['likely_minutes']));
    } else if (likely != null) {
      estimate = context.l10n.deepMinutesLabel(displayValue(likely));
    } else {
      estimate = context.l10n.deepEstimateNotSupplied;
    }

    return ListTile(
      contentPadding: EdgeInsets.zero,
      title: Text(requiredString(task, 'title')),
      subtitle: Text(estimate),
      trailing: AppIconButton(
        icon: Icons.schedule_outlined,
        label: context.l10n.deepReviewTaskEstimate,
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
        _sectionTitle(context.l10n.deepDependencies),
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
                  label: context.l10n.deepEditDependency,
                  onPressed: () {
                    _editDependency(review, index: index);
                  },
                ),
                AppIconButton(
                  icon: Icons.close,
                  label: context.l10n.deepRemoveDependency,
                  onPressed: () {
                    _removeDependency(review, index);
                  },
                ),
              ],
            ),
          ),
        Align(
          alignment: Alignment.centerLeft,
          child: _action(context.l10n.deepAddDependency, () => _editDependency(review)),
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
        _sectionTitle(context.l10n.deepReviewedProposal),
        const SizedBox(height: AppSpace.sm),
        Text(requiredString(jsonObject(review.proposal['objective']), 'title')),
        Text(context.l10n.deepPreviewOnlyNoProjectHasBeen),
        const SizedBox(height: AppSpace.md),
        Wrap(
          spacing: AppSpace.sm,
          runSpacing: AppSpace.sm,
          children: [
            _action(context.l10n.deepClarifyInputs, () => _editAnswers(review)),
            _action(context.l10n.deepEditOutline, () => _editOutline(review)),
          ],
        ),
        if (review.questions.isNotEmpty) ...[
          const SizedBox(height: AppSpace.md),
          _clarificationContent(review),
        ],
        const SizedBox(height: AppSpace.md),
        if (_items(review.proposal['milestones']).isNotEmpty) ...[
          _sectionTitle(context.l10n.deepMilestones),
          for (final milestone in _items(review.proposal['milestones']))
            ListTile(
              contentPadding: EdgeInsets.zero,
              title: Text(requiredString(milestone, 'title')),
            ),
          const SizedBox(height: AppSpace.md),
        ],
        _sectionTitle(context.l10n.deepTasksAndEstimates),
        for (final task in review.tasks) _taskContent(review, task),
        Text(
          context.l10n.deepKnownWorkload(displayValue(plan['known_work_minutes'])),
        ),
        if (plan['critical_path_minutes'] != null)
          Text(
            context.l10n.deepDependencyCriticalPath(displayValue(plan['critical_path_minutes'])),
          ),
        Text(
          context.l10n.deepMissingEstimateCount(displayValue((plan['missing_estimates'] as List? ?? const []).length)),
        ),
        const SizedBox(height: AppSpace.md),
        _dependencyContent(review, edges),
        const SizedBox(height: AppSpace.md),
        Text(context.l10n.deepCapacityLabel(context.l10n.deepCode(displayValue(review.report['capacity_state'])))),
        if (schedule != null) ...[
          Text(context.l10n.deepScheduleAssessment(context.l10n.deepCode(displayValue(schedule['state'])))),
          Text(context.l10n.deepPlacedCount(displayValue(schedule['placed_tasks']))),
          Text(context.l10n.deepUnplacedCount(displayValue(schedule['unplaced_tasks']))),
        ],
        for (final notice in (plan['notices'] as List? ?? const []))
          Padding(
            padding: const EdgeInsets.only(top: AppSpace.xs),
            child: Text(
              context.l10n.deepTerm(displayValue(notice)),
              style: Theme.of(context).textTheme.bodySmall,
            ),
          ),
        const SizedBox(height: AppSpace.lg),
        AppButton(
          label: context.l10n.deepApproveReviewedProject,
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
      return AppNotice(
        title: context.l10n.deepNativeCompilerUnavailable,
        message:
            context.l10n.deepInstallTheCurrentFINISHLINENativeLibrary,
      );
    }

    return GlassSurface(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(context.l10n.deepIdeaCompiler, style: Theme.of(context).textTheme.titleLarge),
          const SizedBox(height: AppSpace.sm),
          Align(
            alignment: Alignment.centerLeft,
            child: AppButton(
              label: _analysis == null ? context.l10n.deepAnalyzeCapture : context.l10n.deepAnalyzeAgain,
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
