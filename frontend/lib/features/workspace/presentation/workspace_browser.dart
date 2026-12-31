import 'package:finishline/design_system/localization/deep_localization.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/configuration/time_zone_preferences.dart';
import '../../../core/time/calendar_time.dart';
import '../../../design_system/components/controls.dart';
import '../../../design_system/components/feedback.dart';
import '../../../design_system/components/section_navigation.dart';
import '../../../design_system/surfaces/glass_surface.dart';
import '../../../design_system/tokens/geometry.dart';
import '../application/workspace_changes.dart';
import '../application/workspace_repository.dart';
import '../domain/workspace_record.dart';
import 'capture_review_screen.dart';
import 'workspace_fields.dart';
import 'workspace_form.dart';

export '../application/workspace_changes.dart';

class WorkspaceScreen extends StatefulWidget {
  const WorkspaceScreen({
    super.key,
    this.initialKind = WorkspaceKind.project,
    this.tasksOnly = false,
    this.initialRecord,
  });

  final WorkspaceKind initialKind;
  final bool tasksOnly;
  final WorkspaceRecord? initialRecord;

  @override
  State<WorkspaceScreen> createState() => _WorkspaceScreenState();
}

class _WorkspaceScreenState extends State<WorkspaceScreen> {
  late final List<WorkspaceLocation> _locations;

  @override
  void initState() {
    super.initState();

    _locations = [WorkspaceLocation(widget.initialKind)];
  }

  void _open(WorkspaceLocation location) {
    setState(() => _locations.add(location));
  }

  void _select(WorkspaceKind kind) {
    setState(() {
      _locations
        ..clear()
        ..add(WorkspaceLocation(kind));
    });
  }

  @override
  Widget build(BuildContext context) {
    final root = _locations.first.kind;
    final location = _locations.last;

    final roots = widget.tasksOnly
        ? const [WorkspaceKind.task]
        : const [
            WorkspaceKind.project,
            WorkspaceKind.goal,
            WorkspaceKind.lifeArea,
            WorkspaceKind.capture,
            WorkspaceKind.tag,
          ];

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (roots.length > 1)
          SingleChildScrollView(
            scrollDirection: Axis.horizontal,
            padding: AppSpace.content,
            child: Row(
              children: [
                for (final kind in roots) ...[
                  AppButton(
                    label: context.l10n.deepTerm(kind.label),
                    variant: kind == root
                        ? AppButtonVariant.primary
                        : AppButtonVariant.secondary,
                    onPressed: () => _select(kind),
                  ),
                  const SizedBox(width: AppSpace.xs),
                ],
              ],
            ),
          ),

        if (_locations.length > 1)
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: AppSpace.md),
            child: Align(
              alignment: Alignment.centerLeft,
              child: AppButton(
                label: context.l10n.deepBack,
                icon: Icons.arrow_back,
                variant: AppButtonVariant.secondary,
                onPressed: () => setState(() => _locations.removeLast()),
              ),
            ),
          ),

        Expanded(
          child: _WorkspaceBrowser(
            key: ValueKey(location.key),
            location: location,
            onOpen: _open,
            initialRecord:
                _locations.length == 1 &&
                    location.kind == widget.initialRecord?.kind
                ? widget.initialRecord
                : null,
          ),
        ),
      ],
    );
  }
}

class _WorkspaceBrowser extends ConsumerStatefulWidget {
  const _WorkspaceBrowser({
    super.key,
    required this.location,
    required this.onOpen,
    this.initialRecord,
  });

  final WorkspaceLocation location;
  final ValueChanged<WorkspaceLocation> onOpen;
  final WorkspaceRecord? initialRecord;

  @override
  ConsumerState<_WorkspaceBrowser> createState() => _WorkspaceBrowserState();
}

class _WorkspaceBrowserState extends ConsumerState<_WorkspaceBrowser> {
  WorkspaceRepository? _repository;
  Future<WorkspacePage>? _future;

  WorkspaceRecord? _selected;

  int _page = 0;
  int _observedChanges = -1;

  String _taskStatus = 'all';

  bool _includeArchived = false;

  WorkspaceLocation get location => widget.location;

  WorkspaceRepository get repository => _repository!;

  String get listAction =>
      location.attachedTags ? 'tag.task_list' : '${location.kind.action}.list';

  String get createAction => location.kind == WorkspaceKind.dependency
      ? 'dependency.add'
      : '${location.kind.action}.create';

  void _load() {
    _future = repository.list(
      location,
      page: _page,
      includeArchived: _includeArchived,
      taskStatus: _taskStatus == 'all' ? null : _taskStatus,
    );
  }

  void _refresh() {
    if (!mounted) return;

    setState(() {
      _selected = null;
      _load();
    });
  }

  void _committed() {
    if (!mounted) return;

    ref.read(workspaceChangesProvider.notifier).changed();
  }

  Future<void> _edit([WorkspaceRecord? record]) async {
    final currentRepository = repository;

    WorkspaceRecord? updated;

    final fields = fieldsFor(
      location.kind,
    ).where((field) => record == null || !field.createOnly).toList();

    final saved = await workspaceOverlay<bool>(
      context,
      WorkspaceForm(
        title: record == null
            ? context.l10n.deepCreateRecord(context.l10n.deepTerm(recordKindName(location.kind)))
            : context.l10n.deepEditRecord(context.l10n.deepTerm(recordKindName(location.kind))),
        repository: currentRepository,
        fields: fields,
        initial: initialFields(location, record),
        projectId:
            record?.value('project_id') as String? ??
            location.projectId ??
            (location.kind == WorkspaceKind.deliverable ||
                    location.kind == WorkspaceKind.milestone
                ? location.parentId
                : null),
        onSave: (values) async {
          final payload = buildWorkspacePayload(location, record, values);

          if (record == null) {
            await currentRepository.create(location.kind, payload);
          } else {
            updated = await currentRepository.update(record, payload);
          }

          _committed();
        },
      ),
    );

    if (mounted && saved == true) {
      if (updated != null && identical(currentRepository, repository)) {
        setState(() {
          _observedChanges = ref.read(workspaceChangesProvider);

          _selected = updated;
          _future = null;
        });
      } else {
        _refresh();
      }
    }
  }

  Future<void> _operation(
    WorkspaceRecord record,
    String operation,
    String title, {
    List<WorkspaceField> fields = const [],
    JsonObject initial = const {},
    JsonObject additional = const {},
    String? submitLabel,
  }) async {
    final currentRepository = repository;

    final saved = await workspaceOverlay<bool>(
      context,
      WorkspaceForm(
        title: title,
        repository: currentRepository,
        fields: fields,
        initial: initial,
        submitLabel: submitLabel ?? context.l10n.deepCode(operation),
        onSave: (values) async {
          await currentRepository.perform(record, operation, {
            ...additional,
            ...values,
          });

          _committed();
        },
      ),
    );

    if (mounted && saved == true) {
      _refresh();
    }
  }

  Future<void> _status(WorkspaceRecord record) async {
    final currentRepository = repository;

    final saved = await workspaceOverlay<bool>(
      context,
      WorkspaceForm(
        title: context.l10n.deepChangeStatus,
        repository: currentRepository,
        fields: [
          WorkspaceField(
            'status',
            context.l10n.deepStatus,
            type: WorkspaceFieldType.choice,
            choices: lifecycleStatuses(record.kind),
            required: true,
          ),
        ],
        initial: {
          if (lifecycleStatuses(record.kind).contains(record.status))
            'status': record.status,
        },
        onSave: (values) async {
          await currentRepository.changeStatus(
            record,
            values['status'] as String,
          );

          _committed();
        },
      ),
    );

    if (mounted && saved == true) {
      _refresh();
    }
  }

  Future<void> _attachTag() async {
    final currentRepository = repository;

    final selected = await workspaceOverlay<WorkspaceRecord>(
      context,
      WorkspaceRecordPicker(
        repository: currentRepository,
        location: const WorkspaceLocation(WorkspaceKind.tag),
      ),
    );

    if (!mounted || selected == null) return;

    final saved = await workspaceOverlay<bool>(
      context,
      WorkspaceForm(
        title: context.l10n.deepAttachRecord(displayValue(selected.title)),
        repository: currentRepository,
        fields: const [],
        submitLabel: context.l10n.deepAttachTag,
        onSave: (_) async {
          await currentRepository.api.call('tag.link', {
            'task_id': location.parentId,
            'tag_id': selected.id,
          });

          _committed();
        },
      ),
    );

    if (mounted && saved == true) {
      _refresh();
    }
  }

  Future<void> _detachTag(WorkspaceRecord record) async {
    final currentRepository = repository;

    final saved = await workspaceOverlay<bool>(
      context,
      WorkspaceForm(
        title: context.l10n.deepRemoveFromTask(displayValue(record.title)),
        repository: currentRepository,
        fields: const [],
        submitLabel: context.l10n.deepRemoveTag,
        onSave: (_) async {
          await currentRepository.api.call('tag.unlink', {
            'task_id': location.parentId,
            'tag_id': record.id,
          });

          _committed();
        },
      ),
    );

    if (mounted && saved == true) {
      _refresh();
    }
  }

  Future<void> _reviewCompletion(WorkspaceRecord record) async {
    final currentRepository = repository;

    final completed = await workspaceOverlay<bool>(
      context,
      _TaskCompletionReview(repository: currentRepository, task: record),
    );

    if (mounted && completed == true) {
      _committed();
      _refresh();
    }
  }

  AppButton _button(String label, VoidCallback onPressed, {IconData? icon}) {
    return AppButton(
      label: label,
      icon: icon,
      variant: AppButtonVariant.secondary,
      onPressed: onPressed,
    );
  }

  void _children(
    WorkspaceRecord record,
    WorkspaceKind child, {
    String? taskFilter,
    bool attachedTags = false,
  }) {
    widget.onOpen(
      WorkspaceLocation(
        child,
        parentId: record.id,
        parentTitle: context.l10n.recordTitle(record),
        projectId: record.kind == WorkspaceKind.project
            ? record.id
            : record.value('project_id') as String?,
        taskFilter: taskFilter,
        attachedTags: attachedTags,
      ),
    );
  }

  List<AppButton> _actions(WorkspaceRecord record) {
    final kind = record.kind;
    final prefix = kind.action;

    return [
      if (!record.archived && repository.supports('$prefix.update'))
        _button(context.l10n.deepEdit, () => _edit(record), icon: Icons.edit_outlined),

      if (!record.archived &&
          lifecycleStatuses(kind).isNotEmpty &&
          repository.supports('$prefix.change_status'))
        _button(context.l10n.deepChangeStatus, () => _status(record)),

      if (!record.archived && repository.supports('$prefix.archive'))
        _button(
          context.l10n.deepArchive,
          () => _operation(record, 'archive', context.l10n.deepArchiveThisRecord),
        ),

      if (record.archived && repository.supports('$prefix.restore'))
        _button(
          context.l10n.deepRestore,
          () => _operation(record, 'restore', context.l10n.deepRestoreThisRecord),
        ),

      if (kind == WorkspaceKind.project) ...[
        _button(
          context.l10n.deepTasks,
          () => _children(record, WorkspaceKind.task, taskFilter: 'project_id'),
        ),

        _button(context.l10n.deepMilestones, () => _children(record, WorkspaceKind.milestone)),

        _button(
          context.l10n.deepDeliverables,
          () => _children(record, WorkspaceKind.deliverable),
        ),
      ],

      if (kind == WorkspaceKind.lifeArea) ...[
        _button(context.l10n.deepGoals, () => _children(record, WorkspaceKind.goal)),

        _button(
          context.l10n.deepTasks,
          () =>
              _children(record, WorkspaceKind.task, taskFilter: 'life_area_id'),
        ),
      ],

      if (kind == WorkspaceKind.goal)
        _button(context.l10n.deepMetrics, () => _children(record, WorkspaceKind.metric)),

      if (kind == WorkspaceKind.metric &&
          repository.supports('goal_metric.measure'))
        _button(
          context.l10n.deepRecordMeasurement,
          () => _operation(
            record,
            'measure',
            context.l10n.deepRecordMeasurement,
            fields: [
              WorkspaceField(
                'value',
                context.l10n.deepMeasuredValue,
                type: WorkspaceFieldType.decimal,
                required: true,
              ),
            ],
            submitLabel: context.l10n.deepSaveMeasurement,
          ),
        ),

      if (kind == WorkspaceKind.task) ...[
        _button(
          context.l10n.deepSubtasks,
          () => _children(
            record,
            WorkspaceKind.task,
            taskFilter: 'parent_task_id',
          ),
        ),

        _button(
          context.l10n.deepDependencies,
          () => _children(record, WorkspaceKind.dependency),
        ),

        _button(
          context.l10n.deepDefinitionOfDone,
          () => _children(record, WorkspaceKind.definition),
        ),

        _button(
          context.l10n.deepTags,
          () => _children(record, WorkspaceKind.tag, attachedTags: true),
        ),

        _button(
          context.l10n.deepRecurrence,
          () => _children(record, WorkspaceKind.recurrence),
        ),

        if (!record.archived &&
            record.status != 'completed' &&
            repository.supports('task.complete'))
          _button(context.l10n.deepReviewCompletion, () => _reviewCompletion(record)),
      ],

      if (kind == WorkspaceKind.definition) ...[
        if (record.status == 'open') ...[
          _button(
            context.l10n.deepCompleteCriterion,
            () => _operation(
              record,
              'complete',
              context.l10n.deepCompleteCriterion,
              fields: [
                WorkspaceField(
                  'evidence',
                  context.l10n.deepCompletionEvidence,
                  type: WorkspaceFieldType.multiline,
                ),
              ],
            ),
          ),

          _button(
            context.l10n.deepWaiveCriterion,
            () => _operation(
              record,
              'waive',
              context.l10n.deepWaiveCriterion,
              fields: [
                WorkspaceField(
                  'reason',
                  context.l10n.deepReasonForWaiver,
                  type: WorkspaceFieldType.multiline,
                  required: true,
                ),
              ],
            ),
          ),
        ] else
          _button(
            context.l10n.deepReopenCriterion,
            () => _operation(record, 'reopen', context.l10n.deepReopenThisCriterion),
          ),
      ],

      if (kind == WorkspaceKind.dependency &&
          repository.supports('dependency.remove'))
        _button(
          context.l10n.deepRemoveDependency,
          () => _operation(record, 'remove', context.l10n.deepRemoveThisDependency),
        ),

      if (kind == WorkspaceKind.recurrence) ...[
        if (record.status == 'active')
          _button(
            context.l10n.deepPause,
            () => _operation(record, 'pause', context.l10n.deepPauseRecurringTasks),
          ),

        if (record.status == 'paused')
          _button(
            context.l10n.deepResume,
            () => _operation(record, 'resume', context.l10n.deepResumeRecurringTasks),
          ),

        if (record.status == 'active' || record.status == 'paused')
          _button(
            context.l10n.deepStopSeries,
            () => _operation(record, 'stop', context.l10n.deepStopThisRecurrenceSeries),
          ),
      ],

      if (kind == WorkspaceKind.capture && record.status == 'inbox')
        _button(
          context.l10n.deepMarkProcessed,
          () => _operation(
            record,
            'process',
            context.l10n.deepMarkThisCaptureProcessedWithoutCreating,
          ),
        ),

      if (location.attachedTags)
        _button(context.l10n.deepRemoveTag, () => _detachTag(record)),
    ];
  }

  Widget _detail(WorkspaceRecord record) {
    final actions = _actions(record);

    final primary = actions
        .where(
          (action) =>
              action.label == context.l10n.deepEdit ||
              action.label == context.l10n.deepReviewCompletion ||
              action.label == context.l10n.deepChangeStatus,
        )
        .toList();

    final secondary = actions
        .where((action) => !primary.contains(action))
        .toList();

    return ListView(
      padding: AppSpace.content,
      children: [
        Align(
          alignment: Alignment.centerLeft,
          child: _button(
            context.l10n.deepBackToRecords(context.l10n.deepTerm(location.kind.label).toLowerCase()),
            () => setState(() => _selected = null),
            icon: Icons.arrow_back,
          ),
        ),

        const SizedBox(height: AppSpace.md),

        GlassSurface(
          role: GlassRole.elevated,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Text(
                context.l10n.recordTitle(record),
                style: Theme.of(context).textTheme.headlineSmall,
              ),

              if (record.status != null || record.archived) ...[
                const SizedBox(height: AppSpace.xs),

                Text(context.l10n.deepCode(record.archived ? 'archived' : record.status!)),
              ],

              if (primary.isNotEmpty) ...[
                const SizedBox(height: AppSpace.sm),

                Wrap(
                  spacing: AppSpace.xs,
                  runSpacing: AppSpace.xs,
                  children: primary,
                ),
              ],

              if (record.kind != WorkspaceKind.capture) ...[
                const SizedBox(height: AppSpace.md),

                LayoutBuilder(
                  builder: (context, constraints) {
                    final factWidth =
                        constraints.maxWidth >= AppBreakpoint.medium
                        ? (constraints.maxWidth - AppSpace.md) / 2
                        : constraints.maxWidth;

                    return Wrap(
                      spacing: AppSpace.md,
                      runSpacing: AppSpace.md,
                      children: [
                        for (final field in fieldsFor(record.kind))
                          if (field.key != 'title' &&
                              field.key != 'name' &&
                              ((record.kind == WorkspaceKind.task &&
                                      field.key == 'project_id') ||
                                  (record.value(field.key) != null &&
                                      '${record.value(field.key)}'.isNotEmpty)))
                            SizedBox(
                              width: field.key == 'description'
                                  ? constraints.maxWidth
                                  : factWidth,
                              child: Column(
                                crossAxisAlignment: CrossAxisAlignment.start,
                                children: [
                                  Text(
                                    field.key.startsWith('estimate.')
                                        ? context.l10n.deepTerm(field.label.replaceFirst(' (minutes)', ''))
                                        : context.l10n.deepTerm(field.label),
                                    style: Theme.of(
                                      context,
                                    ).textTheme.labelMedium,
                                  ),

                                  if (field.relation != null &&
                                      record.value(field.key) is String)
                                    WorkspaceRelationName(
                                      repository: repository,
                                      kind: field.relation!,
                                      id: record.value(field.key) as String,
                                      style: Theme.of(
                                        context,
                                      ).textTheme.bodyMedium,
                                    )
                                  else
                                    Text(
                                      switch (record.value(field.key)) {
                                        null => context.l10n.deepStandaloneNoProjectMap,

                                        final int minutes
                                            when field.key.startsWith(
                                              'estimate.',
                                            ) =>
                                          context.l10n.deepEffort(minutes),

                                        final String value
                                            when field.type ==
                                                WorkspaceFieldType
                                                    .calendarInstant =>
                                          calendarInstantDate(value),

                                        final String value
                                            when field.type ==
                                                WorkspaceFieldType.instant =>
                                          displayInstantInDefaultZone(
                                            context,
                                            value,
                                          ),

                                        final String value when field.type == WorkspaceFieldType.choice =>
                                          context.l10n.deepCode(value),
                                        final bool value => value ? context.l10n.deepYes : context.l10n.deepNo,
                                        final value => '$value',
                                      },
                                      style: Theme.of(
                                        context,
                                      ).textTheme.bodyMedium,
                                    ),
                                ],
                              ),
                            ),
                      ],
                    );
                  },
                ),
              ],

              if (record.kind == WorkspaceKind.metric) ...[
                const SizedBox(height: AppSpace.md),

                Text(
                  context.l10n.deepCurrentMeasurementWithUnit(displayValue(record.value('current_value')), displayValue(record.value('unit') ?? '')),
                ),

                if (record.value('progress_percentage') != null)
                  Text(
                    context.l10n.deepProgressPercent(displayValue(record.value('progress_percentage'))),
                  ),

                if (record.value('maintain_state') != null)
                  Text(context.l10n.deepCode('${record.value('maintain_state')}')),
              ],

              if (record.kind == WorkspaceKind.capture) ...[
                const SizedBox(height: AppSpace.md),

                Text(context.l10n.deepCaptureTimestamp(displayValue(record.value('captured_at')))),

                Text(context.l10n.deepCaptureSource(context.l10n.deepCode(displayValue(record.value('source'))))),
              ],

              const SizedBox(height: AppSpace.lg),

              if (secondary.isNotEmpty)
                AppDisclosure(
                  key: PageStorageKey(
                    'task-actions-${record.kind.name}-${record.id}',
                  ),
                  title: context.l10n.deepMoreActions,
                  icon: Icons.more_horiz,
                  child: Wrap(
                    spacing: AppSpace.xs,
                    runSpacing: AppSpace.xs,
                    children: secondary,
                  ),
                ),
            ],
          ),
        ),

        if (record.kind == WorkspaceKind.capture &&
            record.status == 'inbox') ...[
          const SizedBox(height: AppSpace.md),

          CaptureReviewScreen(
            key: ValueKey(record.id),
            capture: record,
            repository: repository,
            onApproved: () {
              _committed();
              _refresh();
            },
          ),
        ],
      ],
    );
  }

  bool get _supportsArchiveFilter => switch (location.kind) {
    WorkspaceKind.project ||
    WorkspaceKind.task ||
    WorkspaceKind.goal ||
    WorkspaceKind.lifeArea ||
    WorkspaceKind.milestone ||
    WorkspaceKind.deliverable ||
    WorkspaceKind.capture => true,

    _ => false,
  };

  @override
  Widget build(BuildContext context) {
    final currentRepository = ref.watch(workspaceRepositoryProvider);

    final changes = ref.watch(workspaceChangesProvider);

    if (!identical(currentRepository, _repository)) {
      final firstLoad = _repository == null;

      _repository = currentRepository;

      _selected = firstLoad ? widget.initialRecord : null;

      if (firstLoad) {
        _observedChanges = changes;
      }

      _page = 0;
      _taskStatus = 'all';
      _future = null;
    }

    if (_observedChanges != changes) {
      _observedChanges = changes;
      _selected = null;
      _future = null;
    }

    if (!repository.supports(listAction)) {
      return Center(
        child: AppNotice(
          title: context.l10n.deepNativeOperationUnavailable,
          message: context.l10n.deepInstallTheUpdatedFINISHLINENativeLibrary,
        ),
      );
    }

    if (_future == null) {
      _load();
    }

    final selected = _selected;

    if (selected != null) {
      return _detail(selected);
    }

    return FutureBuilder<WorkspacePage>(
      future: _future,
      builder: (context, snapshot) {
        final loading = snapshot.connectionState != ConnectionState.done;

        final page = snapshot.data;

        return ListView(
          padding: AppSpace.content,
          children: [
            Wrap(
              alignment: WrapAlignment.spaceBetween,
              crossAxisAlignment: WrapCrossAlignment.center,
              spacing: AppSpace.md,
              runSpacing: AppSpace.sm,
              children: [
                Text(
                  context.l10n.deepLocation(location.kind.label, location.parentTitle),
                  style: Theme.of(context).textTheme.headlineSmall,
                ),

                Wrap(
                  spacing: AppSpace.xs,
                  children: [
                    AppIconButton(
                      icon: Icons.refresh,
                      label: context.l10n.deepRefresh,
                      onPressed: loading ? null : _refresh,
                    ),

                    if (location.attachedTags &&
                        repository.supports('tag.link'))
                      AppButton(
                        label: context.l10n.deepAttachTag,
                        icon: Icons.add,
                        onPressed: _attachTag,
                      )
                    else if (repository.supports(createAction))
                      AppButton(
                        label: location.kind == WorkspaceKind.capture
                            ? context.l10n.deepCaptureIdea
                            : context.l10n.deepCreateRecord(context.l10n.deepTerm(recordKindName(location.kind))),
                        icon: Icons.add,
                        onPressed: () => _edit(),
                      ),
                  ],
                ),
              ],
            ),

            if (location.kind == WorkspaceKind.task)
              AppSectionTabs<String>(
                options: {
                  'all': context.l10n.deepAllTasks,
                  'ready': context.l10n.deepReady,
                  'in_progress': context.l10n.deepInProgress,
                  'on_hold': context.l10n.deepOnHold,
                  'completed': context.l10n.deepCompleted,
                  'cancelled': context.l10n.deepCancelled,
                },
                selected: _taskStatus,
                onSelected: (status) => setState(() {
                  _taskStatus = status;
                  _page = 0;
                  _load();
                }),
              ),

            if (_supportsArchiveFilter)
              Align(
                alignment: Alignment.centerLeft,
                child: FilterChip(
                  label: Text(context.l10n.deepIncludeArchived),
                  selected: _includeArchived,
                  onSelected: (value) => setState(() {
                    _includeArchived = value;
                    _page = 0;
                    _load();
                  }),
                ),
              ),

            const SizedBox(height: AppSpace.md),

            if (loading)
              AppLoading(label: context.l10n.deepLoadingLocalRecords)
            else if (snapshot.hasError)
              AppNotice(
                title: context.l10n.deepUnableToLoadRecords,
                message: context.l10n.deepError(snapshot.error),
                actionLabel: context.l10n.deepRetry,
                onAction: _refresh,
              )
            else if (page == null || page.records.isEmpty)
              AppNotice(
                title: context.l10n.deepNothingHereYet,
                message: context.l10n.deepCreateARecordToBegin,
              )
            else
              for (final record in page.records)
                Padding(
                  key: ValueKey(record.id),
                  padding: const EdgeInsets.only(bottom: AppSpace.xs),
                  child: GlassSurface(
                    padding: EdgeInsets.zero,
                    child: ListTile(
                      title: Text(
                        context.l10n.recordTitle(record),
                        maxLines: 2,
                        overflow: TextOverflow.ellipsis,
                      ),
                      subtitle: record.archived
                          ? Text(context.l10n.deepArchived)
                          : record.status == null
                          ? null
                          : Text(context.l10n.deepCode(record.status!)),
                      trailing: const Icon(Icons.chevron_right),
                      onTap: () => setState(() => _selected = record),
                    ),
                  ),
                ),

            if (!loading && page != null)
              Padding(
                padding: const EdgeInsets.only(top: AppSpace.md),
                child: Wrap(
                  alignment: WrapAlignment.center,
                  crossAxisAlignment: WrapCrossAlignment.center,
                  spacing: AppSpace.sm,
                  children: [
                    AppIconButton(
                      icon: Icons.chevron_left,
                      label: context.l10n.deepPreviousPage,
                      onPressed: _page == 0
                          ? null
                          : () => setState(() {
                              _page--;
                              _load();
                            }),
                    ),

                    Text(context.l10n.deepPageNumber(displayValue(_page + 1))),

                    AppIconButton(
                      icon: Icons.chevron_right,
                      label: context.l10n.deepNextPage,
                      onPressed: page.hasMore
                          ? () => setState(() {
                              _page++;
                              _load();
                            })
                          : null,
                    ),
                  ],
                ),
              ),
          ],
        );
      },
    );
  }
}

class _TaskCompletionReview extends StatefulWidget {
  const _TaskCompletionReview({required this.repository, required this.task});

  final WorkspaceRepository repository;
  final WorkspaceRecord task;

  @override
  State<_TaskCompletionReview> createState() => _TaskCompletionReviewState();
}

class _TaskCompletionReviewState extends State<_TaskCompletionReview> {
  late final Future<JsonObject> _review;

  final _explanation = TextEditingController();

  bool _busy = false;
  String? _error;

  @override
  void initState() {
    super.initState();

    _review = widget.repository.api
        .call('task.completion_review', {'id': widget.task.id})
        .then(jsonObject);
  }

  @override
  void dispose() {
    _explanation.dispose();

    super.dispose();
  }

  Future<void> _complete(String mode) async {
    if (_busy) return;

    if (mode == 'with_exceptions' && _explanation.text.trim().isEmpty) {
      setState(() {
        _error = context.l10n.deepAnExplanationIsRequired;
      });

      return;
    }

    setState(() {
      _busy = true;
      _error = null;
    });

    try {
      await widget.repository.api.call('task.complete', {
        ...widget.task.identity,
        'mode': mode,
        'explanation': _explanation.text.trim(),
        'confirmed': true,
      });

      if (mounted) {
        Navigator.of(context).pop(true);
      }
    } catch (error) {
      if (!mounted) return;

      setState(() {
        _busy = false;
        _error = context.l10n.deepError(error);
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    return PopScope(
      canPop: !_busy,
      child: FutureBuilder<JsonObject>(
        future: _review,
        builder: (context, snapshot) {
          if (snapshot.connectionState != ConnectionState.done) {
            return AppLoading(label: context.l10n.deepReviewingCompletionCriteria);
          }

          if (snapshot.hasError) {
            return AppNotice(
              title: context.l10n.deepCompletionReviewUnavailable,
              message: context.l10n.deepError(snapshot.error),
            );
          }

          final review = snapshot.data!;

          return Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Text(
                context.l10n.deepCompleteTaskPrompt(displayValue(widget.task.title)),
                style: Theme.of(context).textTheme.titleLarge,
              ),

              const SizedBox(height: AppSpace.md),

              Text(
                context.l10n.deepCompletionProgress(displayValue(review['completed_required_items']), displayValue(review['required_items'])),
              ),

              const SizedBox(height: AppSpace.md),

              if (review['can_complete_with_exceptions'] == true) ...[
                AppTextField(
                  label: context.l10n.deepExplainTheCompletionException,
                  controller: _explanation,
                  enabled: !_busy,
                ),

                const SizedBox(height: AppSpace.md),
              ],

              if (_error != null)
                AppNotice(title: context.l10n.deepCompletionRejected, message: _error!),

              if (_busy)
                AppLoading(label: context.l10n.deepSavingCompletion)
              else
                Wrap(
                  spacing: AppSpace.sm,
                  runSpacing: AppSpace.sm,
                  children: [
                    if (review['can_complete_normally'] == true)
                      AppButton(
                        label: context.l10n.deepConfirmCompletion,
                        onPressed: () => _complete('normal'),
                      ),

                    if (review['can_complete_with_exceptions'] == true)
                      AppButton(
                        label: context.l10n.deepConfirmWithExceptions,
                        onPressed: () => _complete('with_exceptions'),
                      ),

                    AppButton(
                      label: context.l10n.deepCancel,
                      variant: AppButtonVariant.secondary,
                      onPressed: () {
                        Navigator.of(context).pop(false);
                      },
                    ),
                  ],
                ),
            ],
          );
        },
      ),
    );
  }
}
