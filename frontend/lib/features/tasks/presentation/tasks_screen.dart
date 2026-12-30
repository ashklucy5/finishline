import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/native/workspace_api.dart';
import '../../../design_system/adaptive/adaptive_design.dart';
import '../../../design_system/localization/localization_extension.dart';
import '../../../design_system/motion/motion_policy.dart';
import '../../../design_system/surfaces/glass_surface.dart';
import '../../../design_system/tokens/geometry.dart';
import '../../../design_system/tokens/glass.dart';
import '../../../design_system/tokens/motion.dart';

import '../../today/presentation/overview_completion.dart';

import '../../workspace/application/workspace_changes.dart';
import '../../workspace/application/workspace_repository.dart';
import '../../workspace/domain/workspace_record.dart';
import '../../workspace/presentation/workspace_browser.dart'
    as browser;
import '../../workspace/presentation/workspace_fields.dart';
import '../../workspace/presentation/workspace_form.dart';

import '../application/task_workspace_data.dart';

import 'task_components.dart';
import 'task_details_panel.dart';
import 'task_glass_board.dart';
import 'task_strings.dart';

class TasksScreen extends ConsumerStatefulWidget {
  const TasksScreen({
    super.key,
  });

  @override
  ConsumerState<TasksScreen> createState() {
    return _TasksScreenState();
  }
}

class _TasksScreenState extends ConsumerState<TasksScreen> {
  TaskFilter _filter = TaskFilter.active;

  TaskView _view = TaskView.list;

  String _boardStatus = 'ready';

  String? _project;

  String? _selectedId;

  String? _minimizedId;

  bool _inspectorOpen = false;

  bool _editorOpen = false;

  final Set<String> _collapsed = {};

  final Set<String> _busy = {};

  WorkspaceRepository get _repository {
    return ref.read(workspaceRepositoryProvider);
  }

  bool get _boardMode => _view == TaskView.board;

  void _changed() {
    if (!mounted) {
      return;
    }

    ref.read(workspaceChangesProvider.notifier).changed();
  }

  void _refresh() {
    ref.invalidate(taskWorkspaceProvider);
  }

  String _statusForFilter(TaskFilter filter) {
    return switch (filter) {
      TaskFilter.active => 'ready',
      TaskFilter.ready => 'ready',
      TaskFilter.progress => 'in_progress',
      TaskFilter.completed => 'completed',
      TaskFilter.suspended => 'on_hold',
      TaskFilter.cancelled => 'cancelled',
      TaskFilter.inbox => 'inbox',
      TaskFilter.all => 'ready',
    };
  }

  TaskFilter _filterForStatus(String status) {
    return switch (status) {
      'ready' => TaskFilter.ready,
      'in_progress' => TaskFilter.progress,
      'completed' => TaskFilter.completed,
      'on_hold' => TaskFilter.suspended,
      'cancelled' => TaskFilter.cancelled,
      'inbox' => TaskFilter.inbox,
      _ => TaskFilter.all,
    };
  }

  void _setView(TaskView value) {
    if (_view == value) {
      return;
    }

    setState(() {
      if (value == TaskView.board) {
        _boardStatus = _filter == TaskFilter.inbox
            ? 'ready'
            : _statusForFilter(_filter);

        _filter = TaskFilter.all;
      } else {
        _filter = TaskFilter.active;
      }

      _view = value;

      _selectedId = null;
      _minimizedId = null;

      _collapsed.clear();
    });
  }

  void _setFilter(TaskFilter value) {
    setState(() {
      if (_boardMode && value == TaskFilter.inbox) {
        _view = TaskView.list;

        _filter = TaskFilter.inbox;
      } else if (_boardMode) {
        _boardStatus = _statusForFilter(value);

        _filter = TaskFilter.all;
      } else {
        _filter = value;
      }

      _selectedId = null;
      _minimizedId = null;

      _collapsed.clear();
    });
  }

  void _setProject(String? value) {
    setState(() {
      _project = value;

      _selectedId = null;
      _minimizedId = null;

      _collapsed.clear();

      if (_filter == TaskFilter.inbox) {
        _filter = TaskFilter.active;
      }
    });
  }

  void _reset() {
    setState(() {
      _filter = TaskFilter.active;

      _project = null;

      _selectedId = null;
      _minimizedId = null;

      _boardStatus = 'ready';

      _collapsed.clear();

      _view = TaskView.list;
    });
  }

  void _message(Object error) {
    if (!mounted) {
      return;
    }

    ScaffoldMessenger.of(context)
      ..hideCurrentSnackBar()
      ..showSnackBar(
        SnackBar(
          content: Text(
            workspaceErrorMessage(error),
          ),
        ),
      );
  }

  Future<void> _edit([WorkspaceRecord? task]) async {
    if (!mounted || _editorOpen) {
      return;
    }

    final repository = _repository;

    final action = task == null
        ? 'task.create'
        : 'task.update';

    if (!repository.supports(action)) {
      return;
    }

    if (task != null &&
        (task.archived || _busy.contains(task.id))) {
      return;
    }

    final strings = context.l10n;

    final project = _project;

    final projectId = project == null || project.isEmpty
        ? null
        : project;

    final location = WorkspaceLocation(
      WorkspaceKind.task,
      parentId: projectId,
      projectId: projectId,
    );

    final fields = fieldsFor(
      WorkspaceKind.task,
    ).where(
      (field) => task == null || !field.createOnly,
    ).toList(growable: false);

    WorkspaceRecord? result;

    _editorOpen = true;

    try {
      final saved = await workspaceOverlay<bool>(
        context,
        WorkspaceForm(
          title: task == null
              ? strings.newTask
              : strings.editTask,
          repository: repository,
          fields: fields,
          initial: initialFields(location, task),
          submitLabel: task == null
              ? strings.createTask
              : strings.save,
          projectId: task == null
              ? location.projectId
              : task.value('project_id') as String?,
          onSave: (values) async {
            final payload = buildWorkspacePayload(
              location,
              task,
              values,
            );

            final updated = task == null
                ? await repository.create(
                    WorkspaceKind.task,
                    payload,
                  )
                : await repository.update(
                    task,
                    payload,
                  );

            result = updated;

            _changed();
          },
        ),
      );

      final updated = result;

      if (!mounted ||
          saved != true ||
          updated == null) {
        return;
      }

      setState(() {
        _selectedId = updated.id;

        final updatedProject = updated.value(
          'project_id',
        );

        if (_project != null &&
            (_project!.isEmpty ? null : _project) !=
                updatedProject) {
          _project = null;
        }

        if (task == null) {
          _filter = _boardMode
              ? TaskFilter.all
              : TaskFilter.active;

          _boardStatus = updated.status ?? 'ready';

          _collapsed.clear();
        } else {
          final status = updated.status;

          if (status != null) {
            _collapsed.remove(status);
          }
        }
      });
    } finally {
      _editorOpen = false;
    }
  }

  Future<void> _complete(
    WorkspaceRecord task,
  ) async {
    if (!mounted ||
        task.archived ||
        _busy.contains(task.id)) {
      return;
    }

    if (task.status == 'completed') {
      await _status(task, 'ready');

      return;
    }

    final repository = _repository;

    if (!repository.supports('task.complete') ||
        !repository.supports(
          'task.completion_review',
        )) {
      return;
    }

    setState(() {
      _busy.add(task.id);
    });

    try {
      final result = await workspaceOverlay<bool>(
        context,
        OverviewCompletion(
          repository: repository,
          task: task,
        ),
      );

      if (mounted && result == true) {
        _changed();
      }
    } catch (error) {
      _message(error);
    } finally {
      if (mounted) {
        setState(() {
          _busy.remove(task.id);
        });
      }
    }
  }

  Future<void> _status(
    WorkspaceRecord task,
    String status,
  ) async {
    if (!mounted ||
        task.archived ||
        task.status == status ||
        _busy.contains(task.id)) {
      return;
    }

    if (status == 'completed') {
      await _complete(task);

      return;
    }

    final strings = TaskStrings.of(context);

    final repository = _repository;

    if (!repository.supports(
      'task.change_status',
    )) {
      return;
    }

    setState(() {
      _busy.add(task.id);
    });

    try {
      final confirmed = await workspaceOverlay<bool>(
        context,
        Builder(
          builder: (dialogContext) {
            final design = AdaptiveDesign.of(
              dialogContext,
            );

            final spacing = design.spacing;

            return Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment:
                  CrossAxisAlignment.stretch,
              children: [
                Text(
                  task.title,
                  style: Theme.of(dialogContext)
                      .textTheme
                      .titleLarge,
                ),
                SizedBox(height: spacing.sm),
                Text(
                  strings.changeStatus(status),
                ),
                SizedBox(height: spacing.lg),
                Wrap(
                  alignment: WrapAlignment.end,
                  spacing: spacing.sm,
                  runSpacing: spacing.xs,
                  children: [
                    TextButton(
                      onPressed: () {
                        Navigator.pop(
                          dialogContext,
                          false,
                        );
                      },
                      child: Text(
                        dialogContext.l10n.cancel,
                      ),
                    ),
                    FilledButton(
                      onPressed: () {
                        Navigator.pop(
                          dialogContext,
                          true,
                        );
                      },
                      child: Text(
                        dialogContext.l10n.confirm,
                      ),
                    ),
                  ],
                ),
              ],
            );
          },
        ),
      );

      if (!mounted || confirmed != true) {
        return;
      }

      await repository.changeStatus(
        task,
        status,
      );

      if (!mounted) {
        return;
      }

      if (_boardMode) {
        setState(() {
          _boardStatus = status;
        });
      }

      _changed();
    } catch (error) {
      _message(error);
    } finally {
      if (mounted) {
        setState(() {
          _busy.remove(task.id);
        });
      }
    }
  }

  Future<void> _advanced({
    WorkspaceRecord? record,
    WorkspaceKind kind = WorkspaceKind.task,
  }) async {
    final strings = TaskStrings.of(context);

    await Navigator.of(context).push<void>(
      MaterialPageRoute<void>(
        builder: (routeContext) {
          return Scaffold(
            appBar: AppBar(
              title: Text(
                kind == WorkspaceKind.capture
                    ? strings.inbox
                    : strings.advanced,
              ),
            ),
            body: SafeArea(
              child: browser.WorkspaceScreen(
                initialKind: kind,
                tasksOnly: kind == WorkspaceKind.task,
                initialRecord: record,
              ),
            ),
          );
        },
      ),
    );

    if (mounted) {
      _refresh();
    }
  }

  Future<void> _projectPicker(
    TaskWorkspaceData data,
  ) async {
    final strings = TaskStrings.of(context);

    final selection = await workspaceOverlay<String>(
      context,
      Builder(
        builder: (pickerContext) {
          final design = AdaptiveDesign.of(
            pickerContext,
          );

          return Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment:
                CrossAxisAlignment.stretch,
            children: [
              Text(
                strings.project,
                style: Theme.of(pickerContext)
                    .textTheme
                    .titleLarge,
              ),
              SizedBox(
                height: design.spacing.sm,
              ),
              ListTile(
                leading: const Icon(
                  Icons.layers_outlined,
                ),
                title: Text(strings.projects),
                selected: _project == null,
                onTap: () {
                  Navigator.pop(
                    pickerContext,
                    '__all_projects__',
                  );
                },
              ),
              ListTile(
                leading: const Icon(
                  Icons.inbox_outlined,
                ),
                title: Text(strings.standalone),
                selected: _project == '',
                onTap: () {
                  Navigator.pop(
                    pickerContext,
                    '',
                  );
                },
              ),
              for (final project in data.projects)
                ListTile(
                  leading: const Icon(
                    Icons.folder_outlined,
                  ),
                  title: Text(project.title),
                  selected: _project == project.id,
                  onTap: () {
                    Navigator.pop(
                      pickerContext,
                      project.id,
                    );
                  },
                ),
            ],
          );
        },
      ),
    );

    if (!mounted || selection == null) {
      return;
    }

    _setProject(
      selection == '__all_projects__'
          ? null
          : selection,
    );
  }

  String _filterName(
    TaskFilter filter,
    TaskStrings strings,
  ) {
    return switch (filter) {
      TaskFilter.active => strings.ready,
      TaskFilter.inbox => strings.inbox,
      TaskFilter.all => strings.all,
      TaskFilter.ready => strings.ready,
      TaskFilter.progress => strings.progress,
      TaskFilter.completed => strings.completed,
      TaskFilter.suspended => strings.suspended,
      TaskFilter.cancelled => strings.cancelled,
    };
  }

  Future<void> _filters(
    TaskWorkspaceData data,
  ) async {
    final strings = TaskStrings.of(context);

    final selection = await workspaceOverlay<String>(
      context,
      Builder(
        builder: (sheetContext) {
          final design = AdaptiveDesign.of(
            sheetContext,
          );

          return Column(
            crossAxisAlignment:
                CrossAxisAlignment.stretch,
            mainAxisSize: MainAxisSize.min,
            children: [
              Text(
                strings.filter,
                style: Theme.of(sheetContext)
                    .textTheme
                    .titleLarge,
              ),
              SizedBox(
                height: design.spacing.sm,
              ),
              for (final filter in const [
                TaskFilter.inbox,
                TaskFilter.all,
                TaskFilter.ready,
                TaskFilter.progress,
                TaskFilter.suspended,
                TaskFilter.completed,
                TaskFilter.cancelled,
              ])
                ListTile(
                  title: Text(
                    _filterName(filter, strings),
                  ),
                  trailing: Text(
                    '${data.count(filter, _project)}',
                  ),
                  selected: _boardMode
                      ? _filterForStatus(
                            _boardStatus,
                          ) ==
                          filter
                      : _filter == filter,
                  onTap: () {
                    Navigator.pop(
                      sheetContext,
                      'filter:${filter.name}',
                    );
                  },
                ),

              const Divider(),

              ListTile(
                leading: const Icon(
                  Icons.layers_outlined,
                ),
                title: Text(strings.project),
                onTap: () {
                  Navigator.pop(
                    sheetContext,
                    'project',
                  );
                },
              ),

              ListTile(
                leading: const Icon(
                  Icons.list_rounded,
                ),
                title: Text(strings.list),
                selected: !_boardMode,
                onTap: () {
                  Navigator.pop(
                    sheetContext,
                    'list',
                  );
                },
              ),

              ListTile(
                leading: const Icon(
                  Icons.view_kanban_outlined,
                ),
                title: Text(strings.board),
                selected: _boardMode,
                onTap: () {
                  Navigator.pop(
                    sheetContext,
                    'board',
                  );
                },
              ),

              ListTile(
                leading: const Icon(
                  Icons.tune_rounded,
                ),
                title: Text(strings.additional),
                onTap: () {
                  Navigator.pop(
                    sheetContext,
                    'advanced',
                  );
                },
              ),

              ListTile(
                leading: const Icon(
                  Icons.refresh_rounded,
                ),
                title: Text(strings.refresh),
                onTap: () {
                  Navigator.pop(
                    sheetContext,
                    'refresh',
                  );
                },
              ),

              ListTile(
                leading: const Icon(
                  Icons.filter_alt_off_outlined,
                ),
                title: Text(strings.reset),
                onTap: () {
                  Navigator.pop(
                    sheetContext,
                    'reset',
                  );
                },
              ),
            ],
          );
        },
      ),
    );

    if (!mounted || selection == null) {
      return;
    }

    if (selection.startsWith('filter:')) {
      _setFilter(
        TaskFilter.values.byName(
          selection.substring(7),
        ),
      );

      return;
    }

    switch (selection) {
      case 'project':
        await _projectPicker(data);

      case 'list':
        _setView(TaskView.list);

      case 'board':
        _setView(TaskView.board);

      case 'advanced':
        await _advanced();

      case 'refresh':
        _refresh();

      case 'reset':
        _reset();
    }
  }

  Widget _addButton({
    required bool compact,
  }) {
    final colors = TaskPalette.of(context);

    final design = AdaptiveDesign.of(context);

    final spacing = design.spacing;

    return TaskGlassButton(
      key: const ValueKey('tasks-create'),
      tooltip: context.l10n.newTask,
      onPressed: _repository.supports('task.create')
          ? () => _edit()
          : null,
      radius: design.geometry.controlRadius,
      padding: EdgeInsets.all(
        compact ? spacing.sm : spacing.xs,
      ),
      child: Icon(
        Icons.add_rounded,
        size: design.icons.large,
        color: colors.dark
            ? colors.ready
            : colors.text,
      ),
    );
  }

  Widget _header(
    TaskWorkspaceData data,
    bool compact,
  ) {
    final strings = TaskStrings.of(context);

    final colors = TaskPalette.of(context);

    final design = AdaptiveDesign.of(context);

    final theme = Theme.of(context);

    final spacing = design.spacing;

    final title = Text(
      strings.tasks,
      maxLines: 1,
      overflow: TextOverflow.ellipsis,
      style: theme.textTheme.displayLarge?.copyWith(
        color: colors.text,
        fontWeight: colors.dark
            ? FontWeight.w700
            : FontWeight.w500,
      ),
    );

    return Row(
      children: [
        if (compact)
          Expanded(child: title)
        else
          Flexible(child: title),

        if (!compact) ...[
          SizedBox(width: spacing.lg),
          _addButton(compact: false),
        ],

        if (compact)
          TaskGlassButton(
            key: const ValueKey('tasks-filters'),
            tooltip: strings.filter,
            onPressed: () => _filters(data),
            radius: design.geometry.controlRadius,
            padding: spacing.control,
            child: Icon(
              Icons.filter_alt_outlined,
              size: design.icons.normal,
            ),
          ),
      ],
    );
  }

  Widget _toolbar(TaskWorkspaceData data) {
    final strings = TaskStrings.of(context);

    final colors = TaskPalette.of(context);

    final design = AdaptiveDesign.of(context);

    final spacing = design.spacing;

    final theme = Theme.of(context);

    final projectName = _project == null
        ? strings.projects
        : _project!.isEmpty
            ? strings.standalone
            : data.projectsById[_project]?.title ??
                strings.projects;

    Widget filterButton(TaskFilter filter) {
      final selected = _boardMode
          ? _filterForStatus(_boardStatus) == filter
          : _filter == filter ||
              (_filter == TaskFilter.active &&
                  filter == TaskFilter.ready);

      return TaskGlassButton(
        key: ValueKey(
          'tasks-filter-${filter.name}',
        ),
        selected: selected,
        onPressed: () => _setFilter(filter),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            Text(
              _filterName(filter, strings),
            ),
            SizedBox(width: spacing.xs),
            Container(
              padding: EdgeInsets.symmetric(
                horizontal: spacing.xs,
                vertical: spacing.xxs,
              ),
              decoration: BoxDecoration(
                borderRadius:
                    design.geometry.controlBorder,
                color: colors.dark
                    ? theme.colorScheme.surfaceContainerHighest
                    : Colors.transparent,
              ),
              child: Text(
                '${data.count(filter, _project)}',
                style: theme.textTheme.bodySmall,
              ),
            ),
          ],
        ),
      );
    }

    return SingleChildScrollView(
      scrollDirection: Axis.horizontal,
      child: Padding(
        padding: EdgeInsets.symmetric(
          vertical: spacing.xxs,
        ),
        child: Row(
          children: [
            for (final filter in [
              TaskFilter.inbox,
              TaskFilter.all,
              TaskFilter.ready,
              TaskFilter.progress,
              if (_boardMode)
                TaskFilter.suspended,
              TaskFilter.completed,
              if (_boardMode)
                TaskFilter.cancelled,
            ]) ...[
              filterButton(filter),
              SizedBox(width: spacing.xs),
            ],

            SizedBox(width: spacing.xs),

            TaskGlassButton(
              key: const ValueKey(
                'tasks-project-selector',
              ),
              onPressed: () => _projectPicker(data),
              child: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  const Icon(
                    Icons.layers_outlined,
                  ),
                  SizedBox(width: spacing.xs),
                  ConstrainedBox(
                    constraints: const BoxConstraints(
                      maxWidth: AppSize.preferenceWidth,
                    ),
                    child: Text(
                      projectName,
                      overflow: TextOverflow.ellipsis,
                    ),
                  ),
                  SizedBox(width: spacing.xs),
                  const Icon(
                    Icons.keyboard_arrow_down_rounded,
                  ),
                ],
              ),
            ),

            SizedBox(width: spacing.lg),

            TaskGlassButton(
              key: const ValueKey(
                'tasks-view-list',
              ),
              selected: !_boardMode,
              onPressed: () {
                _setView(TaskView.list);
              },
              child: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  const Icon(Icons.list_rounded),
                  SizedBox(width: spacing.xs),
                  Text(strings.list),
                ],
              ),
            ),

            SizedBox(width: spacing.xxs),

            TaskGlassButton(
              key: const ValueKey(
                'tasks-view-board',
              ),
              selected: _boardMode,
              onPressed: () {
                _setView(TaskView.board);
              },
              child: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  const Icon(
                    Icons.view_kanban_outlined,
                  ),
                  SizedBox(width: spacing.xs),
                  Text(strings.board),
                ],
              ),
            ),

            SizedBox(width: spacing.sm),

            TaskGlassButton(
              tooltip: strings.filter,
              onPressed: () => _filters(data),
              child: const Icon(Icons.tune_rounded),
            ),
          ],
        ),
      ),
    );
  }

  WorkspaceRecord? _findTask(
    TaskWorkspaceData data,
    String? id,
  ) {
    if (id == null) {
      return null;
    }

    for (final task in data.tasks) {
      if (task.id == id) {
        return task;
      }
    }

    return null;
  }

  Widget _inspector(
    WorkspaceRecord task,
    TaskWorkspaceData data,
  ) {
    return TaskDetailsPanel(
      key: ValueKey(
        'phase21-inspector-${task.id}',
      ),
      task: task,
      data: data,
      onEdit: _edit,
      onAdvanced: (record) {
        return _advanced(record: record);
      },
      onStatus: _status,
      onComplete: _complete,
    );
  }

  Widget _liveInspector(String taskId) {
    return Consumer(
      builder: (context, ref, child) {
        final latest = ref.watch(
          taskWorkspaceProvider,
        );

        return latest.when(
          data: (workspace) {
            final task = _findTask(
              workspace,
              taskId,
            );

            if (task == null) {
              return Text(
                TaskStrings.of(context).empty,
              );
            }

            return _inspector(
              task,
              workspace,
            );
          },
          loading: () => const Center(
            child: CircularProgressIndicator(),
          ),
          error: (error, stack) {
            return Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                Text(
                  workspaceErrorMessage(error),
                  textAlign: TextAlign.center,
                ),
                TextButton.icon(
                  onPressed: _refresh,
                  icon: const Icon(
                    Icons.refresh_rounded,
                  ),
                  label: Text(
                    context.l10n.retry,
                  ),
                ),
              ],
            );
          },
        );
      },
    );
  }

  Future<void> _openBoardInspector(
    WorkspaceRecord task,
  ) async {
    if (_inspectorOpen || !mounted) {
      return;
    }

    _inspectorOpen = true;

    setState(() {
      _selectedId = task.id;
      _minimizedId = null;
    });

    final motion = MotionPolicy.of(context);

    final strings = TaskStrings.of(context);

    final scheme = Theme.of(context).colorScheme;

    bool? dismissCompletely;

    try {
      dismissCompletely =
          await showGeneralDialog<bool>(
        context: context,
        barrierDismissible: true,
        barrierLabel: MaterialLocalizations.of(context)
            .modalBarrierDismissLabel,
        barrierColor: scheme.scrim.withValues(
          alpha: AppGlass.scrimOpacity,
        ),
        transitionDuration: motion.duration(
          AppMotion.overlay,
        ),
        pageBuilder: (
          dialogContext,
          animation,
          secondary,
        ) {
          final design = AdaptiveDesign.of(
            dialogContext,
          );

          final spacing = design.spacing;

          return SafeArea(
            child: Center(
              child: Padding(
                padding: spacing.content,
                child: ConstrainedBox(
                  constraints: const BoxConstraints(
                    maxWidth: AppSize.dialogWidth,
                  ),
                  child: GlassSurface(
                    key: const ValueKey(
                      'board-expanded-inspector',
                    ),
                    role: GlassRole.elevated,
                    blur: true,
                    padding: EdgeInsets.zero,
                    child: Material(
                      color: Colors.transparent,
                      child: Column(
                        mainAxisSize: MainAxisSize.min,
                        children: [
                          Padding(
                            padding: EdgeInsetsDirectional.only(
                              start: spacing.md,
                              end: spacing.xs,
                              top: spacing.xs,
                            ),
                            child: Row(
                              children: [
                                Expanded(
                                  child: Text(
                                    dialogContext
                                        .l10n
                                        .taskDetails,
                                    style: Theme.of(
                                      dialogContext,
                                    ).textTheme.labelLarge,
                                  ),
                                ),

                                IconButton(
                                  key: const ValueKey(
                                    'board-minimize-inspector',
                                  ),
                                  tooltip: strings.text(
                                    'Minimize',
                                    '最小化',
                                  ),
                                  onPressed: () {
                                    Navigator.pop(
                                      dialogContext,
                                      false,
                                    );
                                  },
                                  icon: const Icon(
                                    Icons.remove_rounded,
                                  ),
                                ),

                                IconButton(
                                  key: const ValueKey(
                                    'board-close-inspector',
                                  ),
                                  tooltip: dialogContext
                                      .l10n
                                      .close,
                                  onPressed: () {
                                    Navigator.pop(
                                      dialogContext,
                                      true,
                                    );
                                  },
                                  icon: const Icon(
                                    Icons.close_rounded,
                                  ),
                                ),
                              ],
                            ),
                          ),

                          Flexible(
                            child: SingleChildScrollView(
                              padding: spacing.content,
                              keyboardDismissBehavior:
                                  ScrollViewKeyboardDismissBehavior
                                      .onDrag,
                              child: _liveInspector(
                                task.id,
                              ),
                            ),
                          ),
                        ],
                      ),
                    ),
                  ),
                ),
              ),
            ),
          );
        },
        transitionBuilder: (
          context,
          animation,
          secondary,
          child,
        ) {
          if (!motion.transitions) {
            return child;
          }

          return FadeTransition(
            opacity: animation,
            child: child,
          );
        },
      );
    } finally {
      _inspectorOpen = false;

      if (mounted) {
        setState(() {
          if (dismissCompletely == true) {
            _minimizedId = null;
            _selectedId = null;
          } else {
            _minimizedId = task.id;
          }
        });
      }
    }
  }

  Future<void> _select(
    WorkspaceRecord task,
    bool compact,
  ) async {
    if (!mounted) {
      return;
    }

    if (task.kind == WorkspaceKind.capture) {
      await _advanced(
        record: task,
        kind: WorkspaceKind.capture,
      );

      return;
    }

    if (_boardMode) {
      await _openBoardInspector(task);

      return;
    }

    setState(() {
      _selectedId = task.id;
    });

    if (!compact) {
      return;
    }

    if (_inspectorOpen) {
      return;
    }

    _inspectorOpen = true;

    try {
      await workspaceOverlay<void>(
        context,
        _liveInspector(task.id),
      );
    } finally {
      _inspectorOpen = false;

      if (mounted) {
        setState(() {
          _selectedId = null;
        });
      }
    }
  }

  Widget _record(
    WorkspaceRecord task,
    TaskWorkspaceData data, {
    required bool compact,
    required String? selectedId,
    bool board = false,
  }) {
    final strings = TaskStrings.of(context);

    if (task.kind == WorkspaceKind.capture) {
      return ListTile(
        key: ValueKey(
          'tasks-inbox-${task.id}',
        ),
        leading: const Icon(
          Icons.inbox_outlined,
        ),
        title: Text(
          task.title,
          maxLines: 3,
          overflow: TextOverflow.ellipsis,
        ),
        trailing: const Icon(
          Icons.chevron_right_rounded,
        ),
        onTap: () => _select(task, compact),
      );
    }

    final enabled = !_busy.contains(task.id) &&
        !task.archived &&
        task.status != 'cancelled' &&
        (task.status == 'completed'
            ? _repository.supports(
                'task.change_status',
              )
            : _repository.supports(
                  'task.complete',
                ) &&
                _repository.supports(
                  'task.completion_review',
                ));

    return TaskRecordRow(
      key: ValueKey(
        'tasks-row-${task.id}',
      ),
      task: task,
      project: data.projectName(task) ??
          strings.standalone,
      compact: compact || board,
      selected: (!compact || board) &&
          task.id == selectedId,
      onPressed: () => _select(task, compact),
      onComplete: enabled
          ? () => _complete(task)
          : null,
    );
  }

  Widget _list(
    TaskWorkspaceData data,
    Map<String, List<WorkspaceRecord>> groups,
    bool compact,
    String? selectedId,
  ) {
    final design = AdaptiveDesign.of(context);

    final spacing = design.spacing;

    final rows = <Object>[];

    for (final entry in groups.entries) {
      rows.add(entry.key);

      if (!_collapsed.contains(entry.key)) {
        rows.addAll(entry.value);
      }
    }

    return RefreshIndicator(
      onRefresh: () async {
        ref.invalidate(taskWorkspaceProvider);

        try {
          await ref.read(
            taskWorkspaceProvider.future,
          );
        } catch (error) {
          _message(error);
        }
      },
      child: ListView.builder(
        key: const ValueKey('tasks-list'),
        physics:
            const AlwaysScrollableScrollPhysics(),
        padding: EdgeInsets.only(
          bottom: compact
              ? design.geometry.touchTarget +
                  spacing.xxl
              : spacing.xxl,
        ),
        itemCount: rows.length,
        itemBuilder: (context, index) {
          final value = rows[index];

          if (value is String) {
            return Padding(
              padding: EdgeInsets.only(
                top: index == 0
                    ? 0
                    : spacing.md,
              ),
              child: TaskGroupHeader(
                key: ValueKey(
                  'tasks-group-$value',
                ),
                status: value,
                count: groups[value]!.length,
                compact: compact,
                expanded: !_collapsed.contains(
                  value,
                ),
                onPressed: () {
                  setState(() {
                    if (!_collapsed.add(value)) {
                      _collapsed.remove(value);
                    }
                  });
                },
              ),
            );
          }

          return _record(
            value as WorkspaceRecord,
            data,
            compact: compact,
            selectedId: selectedId,
          );
        },
      ),
    );
  }

  Widget _board(
    TaskWorkspaceData data,
    bool compact,
  ) {
    final groups = data.grouped(
      filter: TaskFilter.all,
      project: _project,
    );

    final ordered = <String, List<WorkspaceRecord>>{
      'ready': groups['ready'] ?? const [],
      'in_progress': groups['in_progress'] ?? const [],
      'on_hold': groups['on_hold'] ?? const [],
      'completed': groups['completed'] ?? const [],
      'cancelled': groups['cancelled'] ?? const [],
    };

    for (final entry in groups.entries) {
      if (!ordered.containsKey(entry.key)) {
        ordered[entry.key] = entry.value;
      }
    }

    final minimized = _findTask(
      data,
      _minimizedId,
    );

    return TaskGlassBoard(
      key: const ValueKey('tasks-board'),
      groups: ordered,
      focusedStatus: _boardStatus,
      compact: compact,
      minimizedTask: minimized,
      onStatusFocused: (status) {
        if (!mounted ||
            _boardStatus == status) {
          return;
        }

        setState(() {
          _boardStatus = status;
        });
      },
      onRestore: minimized == null
          ? null
          : () => _openBoardInspector(minimized),
      onDismiss: () {
        setState(() {
          _minimizedId = null;
          _selectedId = null;
        });
      },
      itemBuilder: (task) {
        return _record(
          task,
          data,
          compact: compact,
          selectedId: _selectedId,
          board: true,
        );
      },
    );
  }

  Widget _content(
    TaskWorkspaceData data,
    bool compact,
  ) {
    if (_boardMode) {
      return _board(data, compact);
    }

    final strings = TaskStrings.of(context);

    final colors = TaskPalette.of(context);

    final design = AdaptiveDesign.of(context);

    final spacing = design.spacing;

    final groups = data.grouped(
      filter: _filter,
      project: _project,
    );

    final records = groups.values.expand(
      (group) => group,
    );

    WorkspaceRecord? selected;

    if (!compact &&
        _filter != TaskFilter.inbox) {
      for (final task in records) {
        selected ??= task;

        if (task.id == _selectedId) {
          selected = task;

          break;
        }
      }
    }

    if (groups.isEmpty) {
      return Center(
        child: SingleChildScrollView(
          padding: spacing.content,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Icon(
                _filter == TaskFilter.inbox
                    ? Icons.inbox_outlined
                    : Icons.checklist_rounded,
                size: design.geometry.buttonHeight,
                color: colors.muted,
              ),

              SizedBox(height: spacing.md),

              Text(
                _filter == TaskFilter.inbox
                    ? strings.emptyInbox
                    : strings.empty,
                textAlign: TextAlign.center,
              ),

              SizedBox(height: spacing.md),

              TaskGlassButton(
                onPressed: _reset,
                child: Text(strings.reset),
              ),

              if (_filter == TaskFilter.inbox) ...[
                SizedBox(height: spacing.sm),
                TaskGlassButton(
                  onPressed: () => _advanced(
                    kind: WorkspaceKind.capture,
                  ),
                  child: Text(strings.openInbox),
                ),
              ],
            ],
          ),
        ),
      );
    }

    final body = _list(
      data,
      groups,
      compact,
      selected?.id,
    );

    if (compact ||
        _filter == TaskFilter.inbox) {
      return body;
    }

    final activeTask = selected;

    return LayoutBuilder(
      builder: (context, constraints) {
        final preferredInspectorWidth =
            design.dimension(
          AppSize.desktopInspector,
          AppSize.dialogWidth,
          minimum: AppSize.desktopInspector,
          maximum: AppSize.dialogWidth,
        );

        final maximumInspectorWidth =
            constraints.maxWidth -
                AppBreakpoint.medium -
                spacing.lg;

        final inspectorWidth =
            preferredInspectorWidth.clamp(
          0.0,
          maximumInspectorWidth
              .clamp(
                0.0,
                constraints.maxWidth,
              )
              .toDouble(),
        ).toDouble();

        return Row(
          crossAxisAlignment:
              CrossAxisAlignment.stretch,
          children: [
            Expanded(
              child: Column(
                children: [
                  const TaskTableHeader(),
                  Expanded(child: body),
                ],
              ),
            ),

            SizedBox(width: spacing.lg),

            Container(
              width: inspectorWidth,
              decoration: BoxDecoration(
                border: BorderDirectional(
                  start: BorderSide(
                    color: colors.edge,
                    width: AppStroke.hairline,
                  ),
                  top: BorderSide(
                    color: colors.edge,
                    width: AppStroke.hairline,
                  ),
                ),
              ),
              child: SingleChildScrollView(
                key: ValueKey(
                  'tasks-inspector-${activeTask?.id}',
                ),
                padding: spacing.content,
                child: activeTask == null
                    ? Text(strings.selectTask)
                    : _inspector(
                        activeTask,
                        data,
                      ),
              ),
            ),
          ],
        );
      },
    );
  }

  @override
  Widget build(BuildContext context) {
    final result = ref.watch(
      taskWorkspaceProvider,
    );

    final strings = TaskStrings.of(context);

    final design = AdaptiveDesign.of(context);

    final spacing = design.spacing;

    return result.when(
      loading: () {
        return Center(
          child: Semantics(
            label: strings.loading,
            child:
                const CircularProgressIndicator(),
          ),
        );
      },
      error: (error, stack) {
        return Center(
          child: SingleChildScrollView(
            padding: spacing.content,
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                Icon(
                  Icons.warning_amber_rounded,
                  size: design.geometry.buttonHeight,
                ),

                SizedBox(height: spacing.sm),

                Text(strings.unavailable),

                SizedBox(height: spacing.xs),

                Text(
                  workspaceErrorMessage(error),
                  textAlign: TextAlign.center,
                ),

                SizedBox(height: spacing.md),

                TaskGlassButton(
                  onPressed: _refresh,
                  child: Text(strings.retry),
                ),
              ],
            ),
          ),
        );
      },
      data: (data) {
        return LayoutBuilder(
          builder: (context, constraints) {
            final bodySize = design.typography.body;

            final scaledBody =
                MediaQuery.textScalerOf(context)
                    .scale(bodySize);

            final additionalWidth =
                (scaledBody - bodySize)
                    .clamp(0.0, double.infinity)
                    .toDouble();

            final minimumInspectorLayout =
                AppBreakpoint.expanded +
                    additionalWidth *
                        TaskFilter.values.length;

            final compact =
                constraints.maxWidth <
                    minimumInspectorLayout;

            final short =
                constraints.maxHeight <
                    AppSize.graphSpecimenHeight;

            return Padding(
              key: const ValueKey(
                'phase16-tasks-workspace',
              ),
              padding: EdgeInsetsDirectional.fromSTEB(
                compact ? spacing.xxs : spacing.sm,
                compact ? spacing.xxs : spacing.md,
                compact ? spacing.xxs : spacing.sm,
                compact ? spacing.xxs : spacing.sm,
              ),
              child: Stack(
                children: [
                  Positioned.fill(
                    child: Column(
                      crossAxisAlignment:
                          CrossAxisAlignment.stretch,
                      children: [
                        if (!short) ...[
                          _header(data, compact),

                          SizedBox(
                            height: compact
                                ? spacing.xs
                                : spacing.md,
                          ),

                          if (!compact) ...[
                            _toolbar(data),

                            SizedBox(
                              height: spacing.md,
                            ),
                          ],
                        ],

                        Expanded(
                          child: _content(
                            data,
                            compact,
                          ),
                        ),
                      ],
                    ),
                  ),

                  if (compact && !short)
                    PositionedDirectional(
                      end: spacing.xxs,
                      bottom: _boardMode
                          ? 0
                          : spacing.sm,
                      child: _addButton(
                        compact: true,
                      ),
                    ),
                ],
              ),
            );
          },
        );
      },
    );
  }
}
