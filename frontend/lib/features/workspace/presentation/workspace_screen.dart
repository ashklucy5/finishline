import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/configuration/time_zone_preferences.dart';
import '../../../core/native/workspace_api.dart';
import '../../../core/time/calendar_time.dart';
import '../../../design_system/components/controls.dart';
import '../../../design_system/components/effort_input.dart';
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
                    label: kind.label,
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
                label: 'Back',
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
            ? 'Create ${recordKindName(location.kind)}'
            : 'Edit ${recordKindName(location.kind)}',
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
        submitLabel: submitLabel ?? humanize(operation),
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
        title: 'Change status',
        repository: currentRepository,
        fields: [
          WorkspaceField(
            'status',
            'Status',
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
        title: 'Attach ${selected.title}',
        repository: currentRepository,
        fields: const [],
        submitLabel: 'Attach tag',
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
        title: 'Remove ${record.title} from this task?',
        repository: currentRepository,
        fields: const [],
        submitLabel: 'Remove tag',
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
        parentTitle: record.title,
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
        _button('Edit', () => _edit(record), icon: Icons.edit_outlined),

      if (!record.archived &&
          lifecycleStatuses(kind).isNotEmpty &&
          repository.supports('$prefix.change_status'))
        _button('Change status', () => _status(record)),

      if (!record.archived && repository.supports('$prefix.archive'))
        _button(
          'Archive',
          () => _operation(record, 'archive', 'Archive this record?'),
        ),

      if (record.archived && repository.supports('$prefix.restore'))
        _button(
          'Restore',
          () => _operation(record, 'restore', 'Restore this record?'),
        ),

      if (kind == WorkspaceKind.project) ...[
        _button(
          'Tasks',
          () => _children(record, WorkspaceKind.task, taskFilter: 'project_id'),
        ),

        _button('Milestones', () => _children(record, WorkspaceKind.milestone)),

        _button(
          'Deliverables',
          () => _children(record, WorkspaceKind.deliverable),
        ),
      ],

      if (kind == WorkspaceKind.lifeArea) ...[
        _button('Goals', () => _children(record, WorkspaceKind.goal)),

        _button(
          'Tasks',
          () =>
              _children(record, WorkspaceKind.task, taskFilter: 'life_area_id'),
        ),
      ],

      if (kind == WorkspaceKind.goal)
        _button('Metrics', () => _children(record, WorkspaceKind.metric)),

      if (kind == WorkspaceKind.metric &&
          repository.supports('goal_metric.measure'))
        _button(
          'Record measurement',
          () => _operation(
            record,
            'measure',
            'Record measurement',
            fields: const [
              WorkspaceField(
                'value',
                'Measured value',
                type: WorkspaceFieldType.decimal,
                required: true,
              ),
            ],
            submitLabel: 'Save measurement',
          ),
        ),

      if (kind == WorkspaceKind.task) ...[
        _button(
          'Subtasks',
          () => _children(
            record,
            WorkspaceKind.task,
            taskFilter: 'parent_task_id',
          ),
        ),

        _button(
          'Dependencies',
          () => _children(record, WorkspaceKind.dependency),
        ),

        _button(
          'Definition of done',
          () => _children(record, WorkspaceKind.definition),
        ),

        _button(
          'Tags',
          () => _children(record, WorkspaceKind.tag, attachedTags: true),
        ),

        _button(
          'Recurrence',
          () => _children(record, WorkspaceKind.recurrence),
        ),

        if (!record.archived &&
            record.status != 'completed' &&
            repository.supports('task.complete'))
          _button('Review completion', () => _reviewCompletion(record)),
      ],

      if (kind == WorkspaceKind.definition) ...[
        if (record.status == 'open') ...[
          _button(
            'Complete criterion',
            () => _operation(
              record,
              'complete',
              'Complete criterion',
              fields: const [
                WorkspaceField(
                  'evidence',
                  'Completion evidence',
                  type: WorkspaceFieldType.multiline,
                ),
              ],
            ),
          ),

          _button(
            'Waive criterion',
            () => _operation(
              record,
              'waive',
              'Waive criterion',
              fields: const [
                WorkspaceField(
                  'reason',
                  'Reason for waiver',
                  type: WorkspaceFieldType.multiline,
                  required: true,
                ),
              ],
            ),
          ),
        ] else
          _button(
            'Reopen criterion',
            () => _operation(record, 'reopen', 'Reopen this criterion?'),
          ),
      ],

      if (kind == WorkspaceKind.dependency &&
          repository.supports('dependency.remove'))
        _button(
          'Remove dependency',
          () => _operation(record, 'remove', 'Remove this dependency?'),
        ),

      if (kind == WorkspaceKind.recurrence) ...[
        if (record.status == 'active')
          _button(
            'Pause',
            () => _operation(record, 'pause', 'Pause recurring tasks?'),
          ),

        if (record.status == 'paused')
          _button(
            'Resume',
            () => _operation(record, 'resume', 'Resume recurring tasks?'),
          ),

        if (record.status == 'active' || record.status == 'paused')
          _button(
            'Stop series',
            () => _operation(record, 'stop', 'Stop this recurrence series?'),
          ),
      ],

      if (kind == WorkspaceKind.capture && record.status == 'inbox')
        _button(
          'Mark processed',
          () => _operation(
            record,
            'process',
            'Mark this capture processed without creating a project?',
          ),
        ),

      if (location.attachedTags)
        _button('Remove tag', () => _detachTag(record)),
    ];
  }

  Widget _detail(WorkspaceRecord record) {
    final actions = _actions(record);

    final primary = actions
        .where(
          (action) =>
              action.label == 'Edit' ||
              action.label == 'Review completion' ||
              action.label == 'Change status',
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
            'Back to ${location.kind.label.toLowerCase()}',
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
                record.title,
                style: Theme.of(context).textTheme.headlineSmall,
              ),

              if (record.status != null || record.archived) ...[
                const SizedBox(height: AppSpace.xs),

                Text(humanize(record.archived ? 'archived' : record.status!)),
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
                                        ? field.label.replaceFirst(
                                            ' (minutes)',
                                            '',
                                          )
                                        : field.label,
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
                                        null => 'Standalone · No project map',

                                        final int minutes
                                            when field.key.startsWith(
                                              'estimate.',
                                            ) =>
                                          effortSummary(minutes),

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
                  'Current: ${record.value('current_value')} '
                  '${record.value('unit') ?? ''}',
                ),

                if (record.value('progress_percentage') != null)
                  Text(
                    'Progress: '
                    '${record.value('progress_percentage')}%',
                  ),

                if (record.value('maintain_state') != null)
                  Text(humanize('${record.value('maintain_state')}')),
              ],

              if (record.kind == WorkspaceKind.capture) ...[
                const SizedBox(height: AppSpace.md),

                Text('Captured: ${record.value('captured_at')}'),

                Text('Source: ${record.value('source')}'),
              ],

              const SizedBox(height: AppSpace.lg),

              if (secondary.isNotEmpty)
                AppDisclosure(
                  key: PageStorageKey(
                    'task-actions-${record.kind.name}-${record.id}',
                  ),
                  title: 'More actions',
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
      return const Center(
        child: AppNotice(
          title: 'Native operation unavailable',
          message: 'Install the updated FINISHLINE native library.',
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
                  location.title,
                  style: Theme.of(context).textTheme.headlineSmall,
                ),

                Wrap(
                  spacing: AppSpace.xs,
                  children: [
                    AppIconButton(
                      icon: Icons.refresh,
                      label: 'Refresh',
                      onPressed: loading ? null : _refresh,
                    ),

                    if (location.attachedTags &&
                        repository.supports('tag.link'))
                      AppButton(
                        label: 'Attach tag',
                        icon: Icons.add,
                        onPressed: _attachTag,
                      )
                    else if (repository.supports(createAction))
                      AppButton(
                        label: location.kind == WorkspaceKind.capture
                            ? 'Capture idea'
                            : 'Create ${recordKindName(location.kind)}',
                        icon: Icons.add,
                        onPressed: () => _edit(),
                      ),
                  ],
                ),
              ],
            ),

            if (location.kind == WorkspaceKind.task)
              AppSectionTabs<String>(
                options: const {
                  'all': 'All tasks',
                  'ready': 'Ready',
                  'in_progress': 'In progress',
                  'on_hold': 'On hold',
                  'completed': 'Completed',
                  'cancelled': 'Cancelled',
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
                  label: const Text('Include archived'),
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
              const AppLoading(label: 'Loading local records')
            else if (snapshot.hasError)
              AppNotice(
                title: 'Unable to load records',
                message: workspaceErrorMessage(snapshot.error),
                actionLabel: 'Retry',
                onAction: _refresh,
              )
            else if (page == null || page.records.isEmpty)
              const AppNotice(
                title: 'Nothing here yet',
                message: 'Create a record to begin.',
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
                        record.title,
                        maxLines: 2,
                        overflow: TextOverflow.ellipsis,
                      ),
                      subtitle: record.archived
                          ? const Text('Archived')
                          : record.status == null
                          ? null
                          : Text(humanize(record.status!)),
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
                      label: 'Previous page',
                      onPressed: _page == 0
                          ? null
                          : () => setState(() {
                              _page--;
                              _load();
                            }),
                    ),

                    Text('Page ${_page + 1}'),

                    AppIconButton(
                      icon: Icons.chevron_right,
                      label: 'Next page',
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
        _error = 'An explanation is required.';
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
        _error = workspaceErrorMessage(error);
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
            return const AppLoading(label: 'Reviewing completion criteria');
          }

          if (snapshot.hasError) {
            return AppNotice(
              title: 'Completion review unavailable',
              message: workspaceErrorMessage(snapshot.error),
            );
          }

          final review = snapshot.data!;

          return Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Text(
                'Complete ${widget.task.title}?',
                style: Theme.of(context).textTheme.titleLarge,
              ),

              const SizedBox(height: AppSpace.md),

              Text(
                '${review['completed_required_items']} of '
                '${review['required_items']} required criteria completed.',
              ),

              const SizedBox(height: AppSpace.md),

              if (review['can_complete_with_exceptions'] == true) ...[
                AppTextField(
                  label: 'Explain the completion exception',
                  controller: _explanation,
                  enabled: !_busy,
                ),

                const SizedBox(height: AppSpace.md),
              ],

              if (_error != null)
                AppNotice(title: 'Completion rejected', message: _error!),

              if (_busy)
                const AppLoading(label: 'Saving completion')
              else
                Wrap(
                  spacing: AppSpace.sm,
                  runSpacing: AppSpace.sm,
                  children: [
                    if (review['can_complete_normally'] == true)
                      AppButton(
                        label: 'Confirm completion',
                        onPressed: () => _complete('normal'),
                      ),

                    if (review['can_complete_with_exceptions'] == true)
                      AppButton(
                        label: 'Confirm with exceptions',
                        onPressed: () => _complete('with_exceptions'),
                      ),

                    AppButton(
                      label: 'Cancel',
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
