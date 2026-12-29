import 'dart:math' as math;

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/native/workspace_api.dart';
import '../../../design_system/motion/motion_policy.dart';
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
        _boardStatus = _statusForFilter(_filter);

        if (_filter == TaskFilter.inbox) {
          _boardStatus = 'ready';
        }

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
    final repository = _repository;

    final strings = TaskStrings.of(context);

    final project = _project;

    final projectId = project == null || project.isEmpty
        ? null
        : project;

    final location = WorkspaceLocation(
      WorkspaceKind.task,
      parentId: projectId,
      projectId: projectId,
    );

    final fields = fieldsFor(WorkspaceKind.task)
        .where(
          (field) => task == null || !field.createOnly,
        )
        .toList(growable: false);

    WorkspaceRecord? result;

    final saved = await workspaceOverlay<bool>(
      context,
      WorkspaceForm(
        title: task == null
            ? strings.newTask
            : strings.edit,
        repository: repository,
        fields: fields,
        initial: initialFields(location, task),
        submitLabel: strings.save,
        projectId: task?.value('project_id') as String? ??
            location.projectId,
        onSave: (values) async {
          final payload = buildWorkspacePayload(
            location,
            task,
            values,
          );

          result = task == null
              ? await repository.create(
                  WorkspaceKind.task,
                  payload,
                )
              : await repository.update(
                  task,
                  payload,
                );

          _changed();
        },
      ),
    );

    final updated = result;

    if (!mounted || saved != true || updated == null) {
      return;
    }

    setState(() {
      _selectedId = updated.id;

      if (task == null) {
        _filter = _boardMode
            ? TaskFilter.all
            : TaskFilter.active;

        _boardStatus = updated.status ?? 'ready';

        _collapsed.clear();

        final createdProject = updated.value('project_id');

        if (_project != null &&
            (_project!.isEmpty ? null : _project) !=
                createdProject) {
          _project = null;
        }
      }
    });
  }

  Future<void> _complete(WorkspaceRecord task) async {
    if (_busy.contains(task.id)) {
      return;
    }

    if (task.status == 'completed') {
      await _status(task, 'ready');
      return;
    }

    final repository = _repository;

    if (!repository.supports('task.complete') ||
        !repository.supports('task.completion_review')) {
      return;
    }

    setState(() => _busy.add(task.id));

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
        setState(() => _busy.remove(task.id));
      }
    }
  }

  Future<void> _status(
    WorkspaceRecord task,
    String status,
  ) async {
    if (task.status == status ||
        _busy.contains(task.id)) {
      return;
    }

    if (status == 'completed') {
      await _complete(task);
      return;
    }

    final strings = TaskStrings.of(context);

    final repository = _repository;

    if (!repository.supports('task.change_status')) {
      return;
    }

    setState(() => _busy.add(task.id));

    try {
      final confirmed = await showDialog<bool>(
        context: context,
        builder: (dialogContext) {
          return AlertDialog(
            title: Text(task.title),
            content: Text(
              strings.changeStatus(status),
            ),
            actions: [
              TextButton(
                onPressed: () {
                  Navigator.pop(dialogContext, false);
                },
                child: Text(strings.cancel),
              ),
              FilledButton(
                onPressed: () {
                  Navigator.pop(dialogContext, true);
                },
                child: Text(strings.confirm),
              ),
            ],
          );
        },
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
        setState(() => _boardStatus = status);
      }

      _changed();
    } catch (error) {
      _message(error);
    } finally {
      if (mounted) {
        setState(() => _busy.remove(task.id));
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
          return Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Text(
                strings.project,
                style: Theme.of(context).textTheme.titleLarge,
              ),
              const SizedBox(height: 12),
              ListTile(
                leading: const Icon(Icons.layers_outlined),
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
                leading: const Icon(Icons.inbox_outlined),
                title: Text(strings.standalone),
                selected: _project == '',
                onTap: () {
                  Navigator.pop(pickerContext, '');
                },
              ),
              for (final project in data.projects)
                ListTile(
                  leading: const Icon(Icons.folder_outlined),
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
          return Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            mainAxisSize: MainAxisSize.min,
            children: [
              Text(
                strings.filter,
                style: Theme.of(context).textTheme.titleLarge,
              ),
              const SizedBox(height: 12),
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
                      ? _filterForStatus(_boardStatus) ==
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
                leading: const Icon(Icons.layers_outlined),
                title: Text(strings.project),
                onTap: () {
                  Navigator.pop(sheetContext, 'project');
                },
              ),
              ListTile(
                leading: const Icon(Icons.list_rounded),
                title: Text(strings.list),
                selected: !_boardMode,
                onTap: () {
                  Navigator.pop(sheetContext, 'list');
                },
              ),
              ListTile(
                leading: const Icon(
                  Icons.view_kanban_outlined,
                ),
                title: Text(strings.board),
                selected: _boardMode,
                onTap: () {
                  Navigator.pop(sheetContext, 'board');
                },
              ),
              ListTile(
                leading: const Icon(Icons.tune_rounded),
                title: Text(strings.additional),
                onTap: () {
                  Navigator.pop(sheetContext, 'advanced');
                },
              ),
              ListTile(
                leading: const Icon(Icons.refresh_rounded),
                title: Text(strings.refresh),
                onTap: () {
                  Navigator.pop(sheetContext, 'refresh');
                },
              ),
              ListTile(
                leading: const Icon(
                  Icons.filter_alt_off_outlined,
                ),
                title: Text(strings.reset),
                onTap: () {
                  Navigator.pop(sheetContext, 'reset');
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

    return TaskGlassButton(
      key: const ValueKey('tasks-create'),
      tooltip: TaskStrings.of(context).newTask,
      onPressed: _repository.supports('task.create')
          ? () => _edit()
          : null,
      radius: 15,
      padding: EdgeInsets.all(compact ? 13 : 11),
      child: Icon(
        Icons.add_rounded,
        size: compact ? 27 : 29,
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

    final title = Text(
      strings.tasks,
      maxLines: 1,
      overflow: TextOverflow.ellipsis,
      style: TextStyle(
        color: colors.text,
        fontSize: compact ? 28 : 36,
        fontWeight: colors.dark
            ? FontWeight.w700
            : FontWeight.w500,
        letterSpacing: -.8,
      ),
    );

    return Row(
      children: [
        if (compact)
          Expanded(child: title)
        else
          Flexible(child: title),
        if (!compact) ...[
          const SizedBox(width: 20),
          _addButton(compact: false),
        ],
        if (compact)
          TaskGlassButton(
            key: const ValueKey('tasks-filters'),
            tooltip: strings.filter,
            onPressed: () => _filters(data),
            radius: 15,
            padding: const EdgeInsets.symmetric(
              horizontal: 13,
              vertical: 9,
            ),
            child: const Icon(
              Icons.filter_alt_outlined,
              size: 22,
            ),
          ),
      ],
    );
  }

  Widget _toolbar(TaskWorkspaceData data) {
    final strings = TaskStrings.of(context);

    final colors = TaskPalette.of(context);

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
        key: ValueKey('tasks-filter-${filter.name}'),
        selected: selected,
        onPressed: () => _setFilter(filter),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            Text(_filterName(filter, strings)),
            const SizedBox(width: 10),
            Container(
              padding: const EdgeInsets.symmetric(
                horizontal: 6,
                vertical: 2,
              ),
              decoration: BoxDecoration(
                borderRadius: BorderRadius.circular(10),
                color: colors.dark
                    ? Colors.white.withValues(alpha: .08)
                    : Colors.transparent,
              ),
              child: Text(
                '${data.count(filter, _project)}',
                style: const TextStyle(fontSize: 13),
              ),
            ),
          ],
        ),
      );
    }

    return SingleChildScrollView(
      scrollDirection: Axis.horizontal,
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 5),
        child: Row(
          children: [
            for (final filter in [
              TaskFilter.inbox,
              TaskFilter.all,
              TaskFilter.ready,
              TaskFilter.progress,
              if (_boardMode) TaskFilter.suspended,
              TaskFilter.completed,
              if (_boardMode) TaskFilter.cancelled,
            ]) ...[
              filterButton(filter),
              const SizedBox(width: 10),
            ],
            const SizedBox(width: 10),
            TaskGlassButton(
              key: const ValueKey(
                'tasks-project-selector',
              ),
              onPressed: () => _projectPicker(data),
              child: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  const Icon(Icons.layers_outlined),
                  const SizedBox(width: 9),
                  ConstrainedBox(
                    constraints: const BoxConstraints(
                      maxWidth: 170,
                    ),
                    child: Text(
                      projectName,
                      overflow: TextOverflow.ellipsis,
                    ),
                  ),
                  const SizedBox(width: 10),
                  const Icon(
                    Icons.keyboard_arrow_down_rounded,
                  ),
                ],
              ),
            ),
            const SizedBox(width: 20),
            TaskGlassButton(
              key: const ValueKey('tasks-view-list'),
              selected: !_boardMode,
              onPressed: () => _setView(TaskView.list),
              child: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  const Icon(Icons.list_rounded),
                  const SizedBox(width: 7),
                  Text(strings.list),
                ],
              ),
            ),
            const SizedBox(width: 5),
            TaskGlassButton(
              key: const ValueKey('tasks-view-board'),
              selected: _boardMode,
              onPressed: () => _setView(TaskView.board),
              child: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  const Icon(Icons.view_kanban_outlined),
                  const SizedBox(width: 7),
                  Text(strings.board),
                ],
              ),
            ),
            const SizedBox(width: 12),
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
    return _TaskInspector(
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

            return _inspector(task, workspace);
          },
          loading: () => const Center(
            child: CircularProgressIndicator(),
          ),
          error: (error, stack) {
            return Text(
              workspaceErrorMessage(error),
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

    final colors = TaskPalette.of(context);

    bool? dismissCompletely;

    try {
      dismissCompletely = await showGeneralDialog<bool>(
        context: context,
        barrierDismissible: true,
        barrierLabel: strings.text(
          'Minimize task details',
          '最小化任务详情',
        ),
        barrierColor: Colors.black.withValues(
          alpha: colors.dark ? .42 : .20,
        ),
        transitionDuration: motion.transitions
            ? const Duration(milliseconds: 240)
            : Duration.zero,
        pageBuilder: (dialogContext, animation, secondary) {
          return SafeArea(
            child: Center(
              child: Padding(
                padding: const EdgeInsets.all(18),
                child: ConstrainedBox(
                  constraints: const BoxConstraints(
                    maxWidth: 490,
                    maxHeight: 680,
                  ),
                  child: Material(
                    key: const ValueKey(
                      'board-expanded-inspector',
                    ),
                    clipBehavior: Clip.antiAlias,
                    elevation: 16,
                    shadowColor: Colors.black.withValues(
                      alpha: .25,
                    ),
                    color: colors.surface,
                    shape: RoundedRectangleBorder(
                      borderRadius: BorderRadius.circular(26),
                      side: BorderSide(
                        color: colors.edge,
                      ),
                    ),
                    child: DecoratedBox(
                      decoration: BoxDecoration(
                        gradient: LinearGradient(
                          begin: Alignment.topLeft,
                          end: Alignment.bottomRight,
                          colors: [
                            Color.lerp(
                              colors.surface,
                              colors.highlight,
                              .55,
                            )!,
                            colors.surface,
                            colors.surface,
                          ],
                          stops: const [0, .27, 1],
                        ),
                      ),
                      child: Column(
                        mainAxisSize: MainAxisSize.min,
                        children: [
                          Padding(
                            padding: const EdgeInsets.fromLTRB(
                              20,
                              8,
                              8,
                              0,
                            ),
                            child: Row(
                              children: [
                                Expanded(
                                  child: Text(
                                    strings.task,
                                    style: TextStyle(
                                      fontSize: 13,
                                      fontWeight:
                                          FontWeight.w500,
                                      color: colors.muted,
                                    ),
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
                                  tooltip: strings.close,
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
                              padding: const EdgeInsets.fromLTRB(
                                22,
                                6,
                                22,
                                24,
                              ),
                              child: _liveInspector(task.id),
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

          final curved = CurvedAnimation(
            parent: animation,
            curve: Curves.easeOutCubic,
            reverseCurve: Curves.easeInCubic,
          );

          return FadeTransition(
            opacity: curved,
            child: ScaleTransition(
              scale: Tween<double>(
                begin: .88,
                end: 1,
              ).animate(curved),
              child: child,
            ),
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

    setState(() => _selectedId = task.id);

    if (!compact) {
      return;
    }

    await workspaceOverlay<void>(
      context,
      _liveInspector(task.id),
    );

    if (mounted) {
      setState(() => _selectedId = null);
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
        key: ValueKey('tasks-inbox-${task.id}'),
        leading: const Icon(Icons.inbox_outlined),
        title: Text(
          task.title,
          maxLines: 3,
          overflow: TextOverflow.ellipsis,
        ),
        trailing: const Icon(Icons.chevron_right_rounded),
        onTap: () => _select(task, compact),
      );
    }

    final enabled = !_busy.contains(task.id) &&
        task.status != 'cancelled' &&
        (task.status == 'completed'
            ? _repository.supports('task.change_status')
            : _repository.supports('task.complete') &&
                _repository.supports(
                  'task.completion_review',
                ));

    return TaskRecordRow(
      key: ValueKey('tasks-row-${task.id}'),
      task: task,
      project: data.projectName(task) ?? strings.standalone,
      compact: compact || board,
      selected: (!compact || board) &&
          task.id == selectedId,
      onPressed: () => _select(task, compact),
      onComplete: enabled ? () => _complete(task) : null,
    );
  }

  Widget _list(
    TaskWorkspaceData data,
    Map<String, List<WorkspaceRecord>> groups,
    bool compact,
    String? selectedId,
  ) {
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
          await ref.read(taskWorkspaceProvider.future);
        } catch (error) {
          _message(error);
        }
      },
      child: ListView.builder(
        key: const ValueKey('tasks-list'),
        physics: const AlwaysScrollableScrollPhysics(),
        padding: EdgeInsets.only(
          bottom: compact ? 90 : 30,
        ),
        itemCount: rows.length,
        itemBuilder: (context, index) {
          final value = rows[index];

          if (value is String) {
            return Padding(
              padding: EdgeInsets.only(
                top: index == 0 ? 0 : 18,
              ),
              child: TaskGroupHeader(
                key: ValueKey('tasks-group-$value'),
                status: value,
                count: groups[value]!.length,
                compact: compact,
                expanded: !_collapsed.contains(value),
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
        if (!mounted || _boardStatus == status) {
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

    final groups = data.grouped(
      filter: _filter,
      project: _project,
    );

    final records = groups.values.expand(
      (group) => group,
    );

    WorkspaceRecord? selected;

    if (!compact && _filter != TaskFilter.inbox) {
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
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Icon(
                _filter == TaskFilter.inbox
                    ? Icons.inbox_outlined
                    : Icons.checklist_rounded,
                size: 42,
                color: colors.muted,
              ),
              const SizedBox(height: 15),
              Text(
                _filter == TaskFilter.inbox
                    ? strings.emptyInbox
                    : strings.empty,
                textAlign: TextAlign.center,
              ),
              const SizedBox(height: 15),
              TaskGlassButton(
                onPressed: _reset,
                child: Text(strings.reset),
              ),
              if (_filter == TaskFilter.inbox) ...[
                const SizedBox(height: 10),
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

    if (compact || _filter == TaskFilter.inbox) {
      return body;
    }

    final activeTask = selected;

    return LayoutBuilder(
      builder: (context, constraints) {
        final inspectorWidth = (constraints.maxWidth * .30)
            .clamp(300.0, 440.0)
            .toDouble();

        return Row(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Expanded(
              child: Column(
                children: [
                  const TaskTableHeader(),
                  Expanded(child: body),
                ],
              ),
            ),
            const SizedBox(width: 20),
            Container(
              width: inspectorWidth,
              decoration: BoxDecoration(
                border: Border(
                  left: BorderSide(
                    color: colors.edge,
                  ),
                  top: BorderSide(
                    color: colors.edge,
                  ),
                ),
              ),
              child: SingleChildScrollView(
                key: ValueKey(
                  'tasks-inspector-${activeTask?.id}',
                ),
                padding: const EdgeInsets.all(20),
                child: activeTask == null
                    ? Text(strings.selectTask)
                    : _inspector(activeTask, data),
              ),
            ),
          ],
        );
      },
    );
  }

  @override
  Widget build(BuildContext context) {
    final result = ref.watch(taskWorkspaceProvider);

    final strings = TaskStrings.of(context);

    return result.when(
      loading: () {
        return Center(
          child: Semantics(
            label: strings.loading,
            child: const CircularProgressIndicator(),
          ),
        );
      },
      error: (error, stack) {
        return Center(
          child: SingleChildScrollView(
            padding: const EdgeInsets.all(20),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                const Icon(
                  Icons.warning_amber_rounded,
                  size: 34,
                ),
                const SizedBox(height: 12),
                Text(strings.unavailable),
                const SizedBox(height: 8),
                Text(
                  workspaceErrorMessage(error),
                  textAlign: TextAlign.center,
                ),
                const SizedBox(height: 14),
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
            final textScale =
                MediaQuery.textScalerOf(context).scale(16) /
                    16;

            final compact = constraints.maxWidth <
                    1024 * math.min(textScale, 1.35) ||
                constraints.maxWidth < 960;

            final short = constraints.maxHeight < 260;

            return Padding(
              key: const ValueKey('phase16-tasks-workspace'),
              padding: EdgeInsets.fromLTRB(
                compact ? 6 : 12,
                compact ? 5 : 15,
                compact ? 6 : 12,
                compact ? 4 : 10,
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
                            height: compact ? 8 : 18,
                          ),
                          if (!compact) ...[
                            _toolbar(data),
                            const SizedBox(height: 18),
                          ],
                        ],
                        Expanded(
                          child: _content(data, compact),
                        ),
                      ],
                    ),
                  ),
                  if (compact && !short)
                    Positioned(
                      right: 5,
                      bottom: _boardMode ? 0 : 12,
                      child: _addButton(compact: true),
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

class _TaskInspector extends ConsumerWidget {
  const _TaskInspector({
    required this.task,
    required this.data,
    required this.onEdit,
    required this.onAdvanced,
    required this.onStatus,
    required this.onComplete,
  });

  final WorkspaceRecord task;

  final TaskWorkspaceData data;

  final Future<void> Function(WorkspaceRecord) onEdit;

  final Future<void> Function(WorkspaceRecord) onAdvanced;

  final Future<void> Function(
    WorkspaceRecord,
    String,
  ) onStatus;

  final Future<void> Function(WorkspaceRecord) onComplete;

  Future<void> _criterion(
    BuildContext context,
    WidgetRef ref,
    WorkspaceRecord item,
  ) async {
    final strings = TaskStrings.of(context);

    final repository = ref.read(
      workspaceRepositoryProvider,
    );

    final open = item.status == 'open';

    final operation = open ? 'complete' : 'reopen';

    if (!repository.supports('definition.$operation')) {
      return;
    }

    final changes = ref.read(
      workspaceChangesProvider.notifier,
    );

    await workspaceOverlay<bool>(
      context,
      WorkspaceForm(
        title: open
            ? strings.completeCriterion
            : strings.reopenCriterion,
        repository: repository,
        fields: [
          if (open)
            WorkspaceField(
              'evidence',
              strings.evidence,
              type: WorkspaceFieldType.multiline,
            ),
        ],
        submitLabel: strings.confirm,
        onSave: (values) async {
          await repository.perform(
            item,
            operation,
            values,
          );

          changes.changed();
        },
      ),
    );
  }

  Widget _metadata(
    BuildContext context,
    IconData icon,
    String label,
    String value,
  ) {
    final colors = TaskPalette.of(context);

    return Row(
      crossAxisAlignment: CrossAxisAlignment.center,
      children: [
        Icon(
          icon,
          color: colors.text,
          size: 22,
        ),
        const SizedBox(width: 12),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            mainAxisSize: MainAxisSize.min,
            children: [
              Text(
                label,
                style: TextStyle(
                  fontSize: 13,
                  color: colors.muted,
                ),
              ),
              const SizedBox(height: 3),
              Text(
                value,
                maxLines: 2,
                overflow: TextOverflow.ellipsis,
                style: TextStyle(
                  fontSize: 15,
                  color: colors.text,
                  fontWeight: FontWeight.w500,
                ),
              ),
            ],
          ),
        ),
      ],
    );
  }

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final strings = TaskStrings.of(context);

    final colors = TaskPalette.of(context);

    final criteria = ref.watch(
      taskCriteriaProvider(task.id),
    );

    final repository = ref.watch(
      workspaceRepositoryProvider,
    );

    final description = task.value('description');

    final notes = description is String
        ? description.trim()
        : '';

    final statuses = switch (task.status) {
      'completed' => const [
          'ready',
          'in_progress',
        ],
      'cancelled' => const [
          'ready',
        ],
      _ => const [
          'ready',
          'in_progress',
          'on_hold',
          'cancelled',
        ],
    };

    return Column(
      key: ValueKey('task-details-${task.id}'),
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Expanded(
              child: Text(
                task.title,
                style: TextStyle(
                  fontSize: 22,
                  fontWeight: colors.dark
                      ? FontWeight.w700
                      : FontWeight.w500,
                  height: 1.3,
                  color: colors.text,
                ),
              ),
            ),
            const SizedBox(width: 10),
            PopupMenuButton<String>(
              tooltip: strings.more,
              icon: const Icon(Icons.more_horiz_rounded),
              onSelected: (action) {
                switch (action) {
                  case 'edit':
                    onEdit(task);
                  case 'advanced':
                    onAdvanced(task);
                  case 'complete':
                    onComplete(task);
                }
              },
              itemBuilder: (context) => [
                if (repository.supports('task.update'))
                  PopupMenuItem(
                    value: 'edit',
                    child: Text(strings.edit),
                  ),
                if (task.status != 'cancelled' &&
                    (task.status == 'completed'
                        ? repository.supports(
                            'task.change_status',
                          )
                        : repository.supports('task.complete') &&
                            repository.supports(
                              'task.completion_review',
                            )))
                  PopupMenuItem(
                    value: 'complete',
                    child: Text(
                      task.status == 'completed'
                          ? strings.reopen
                          : strings.complete,
                    ),
                  ),
                PopupMenuItem(
                  value: 'advanced',
                  child: Text(strings.advanced),
                ),
              ],
            ),
          ],
        ),
        const SizedBox(height: 14),
        Align(
          alignment: Alignment.centerLeft,
          child: PopupMenuButton<String>(
            enabled: repository.supports(
              'task.change_status',
            ),
            tooltip: strings.status,
            onSelected: (status) {
              onStatus(task, status);
            },
            itemBuilder: (context) => [
              for (final status in statuses)
                if (status != task.status)
                  PopupMenuItem(
                    value: status,
                    child: Text(
                      strings.statusLabel(status),
                    ),
                  ),
            ],
            child: DecoratedBox(
              decoration: BoxDecoration(
                color: colors.surface,
                borderRadius: BorderRadius.circular(22),
                border: Border.all(
                  color: colors.edge,
                ),
              ),
              child: Padding(
                padding: const EdgeInsets.symmetric(
                  horizontal: 14,
                  vertical: 10,
                ),
                child: Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    TaskStatusDot(status: task.status),
                    const SizedBox(width: 9),
                    Flexible(
                      child: Text(
                        strings.statusLabel(task.status),
                      ),
                    ),
                    const SizedBox(width: 10),
                    const Icon(
                      Icons.keyboard_arrow_down_rounded,
                      size: 18,
                    ),
                  ],
                ),
              ),
            ),
          ),
        ),
        const SizedBox(height: 24),
        LayoutBuilder(
          builder: (context, constraints) {
            final due = _metadata(
              context,
              Icons.calendar_today_outlined,
              strings.due,
              taskDeadlineLabel(
                context,
                task,
                relative: false,
              ),
            );

            final effort = _metadata(
              context,
              Icons.schedule_rounded,
              strings.effort,
              strings.duration(
                taskEffortMinutes(task),
              ),
            );

            if (constraints.maxWidth < 255 ||
                MediaQuery.textScalerOf(context).scale(16) >
                    20) {
              return Column(
                children: [
                  due,
                  const SizedBox(height: 16),
                  effort,
                ],
              );
            }

            return Row(
              children: [
                Expanded(child: due),
                const SizedBox(width: 15),
                Expanded(child: effort),
              ],
            );
          },
        ),
        const SizedBox(height: 20),
        _metadata(
          context,
          Icons.layers_outlined,
          strings.project,
          data.projectName(task) ?? strings.standalone,
        ),
        const SizedBox(height: 20),
        Divider(color: colors.edge),
        const SizedBox(height: 12),
        Text(
          strings.notes,
          style: TextStyle(
            color: colors.text,
            fontSize: 17,
            fontWeight: FontWeight.w600,
          ),
        ),
        const SizedBox(height: 7),
        Text(
          notes.isEmpty ? strings.noNotes : notes,
          style: TextStyle(
            color: notes.isEmpty
                ? colors.muted
                : colors.text,
            fontSize: 15,
            height: 1.45,
          ),
        ),
        const SizedBox(height: 16),
        criteria.when(
          data: (items) {
            if (items.isEmpty) {
              return const SizedBox.shrink();
            }

            return Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                for (final item in items)
                  InkWell(
                    key: ValueKey(
                      'task-criterion-${item.id}',
                    ),
                    onTap: repository.supports(
                      item.status == 'open'
                          ? 'definition.complete'
                          : 'definition.reopen',
                    )
                        ? () => _criterion(
                              context,
                              ref,
                              item,
                            )
                        : null,
                    borderRadius: BorderRadius.circular(10),
                    child: Padding(
                      padding: const EdgeInsets.symmetric(
                        vertical: 10,
                      ),
                      child: Row(
                        children: [
                          Icon(
                            item.status == 'completed'
                                ? Icons.check_box_rounded
                                : item.status == 'waived'
                                ? Icons.indeterminate_check_box_outlined
                                : Icons.check_box_outline_blank_rounded,
                            color: item.status == 'completed'
                                ? colors.ready
                                : colors.muted,
                            size: 22,
                          ),
                          const SizedBox(width: 12),
                          Expanded(
                            child: Text(
                              item.title,
                              style: TextStyle(
                                color: colors.text,
                                fontSize: 14,
                              ),
                            ),
                          ),
                        ],
                      ),
                    ),
                  ),
              ],
            );
          },
          loading: () => const LinearProgressIndicator(),
          error: (error, stack) {
            return TextButton.icon(
              onPressed: () {
                ref.invalidate(
                  taskCriteriaProvider(task.id),
                );
              },
              icon: const Icon(Icons.refresh_rounded),
              label: Text(strings.retry),
            );
          },
        ),
        const SizedBox(height: 16),
      ],
    );
  }
}
