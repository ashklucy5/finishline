import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/native/workspace_api.dart';
import '../../../design_system/components/controls.dart';
import '../../../design_system/motion/motion_policy.dart';
import '../../../design_system/components/feedback.dart';
import '../../../design_system/surfaces/glass_surface.dart';
import '../../../design_system/tokens/geometry.dart';
import '../../../design_system/tokens/colors.dart';
import '../../../design_system/tokens/graph.dart';
import '../../execution/application/focus_controller.dart';
import '../../execution/domain/execution_data.dart';
import '../../planning/presentation/planning_dialog.dart';
import '../../planning/presentation/planning_screen.dart';
import '../../workspace/application/workspace_repository.dart';
import '../../workspace/domain/workspace_record.dart';
import '../../workspace/presentation/workspace_form.dart';
import '../../workspace/presentation/workspace_fields.dart';
import '../../workspace/presentation/workspace_screen.dart';
import '../application/project_map_repository.dart';
import '../domain/project_graph.dart';
import '../layout/graph_layout.dart';
import 'graph_canvas.dart';
import 'graph_inspector.dart';
import 'graph_painter.dart';

class ProjectMapScreen extends ConsumerStatefulWidget {
  const ProjectMapScreen({super.key, this.onFocus});

  final VoidCallback? onFocus;

  @override
  ConsumerState<ProjectMapScreen> createState() => _ProjectMapScreenState();
}

class _ProjectMapScreenState extends ConsumerState<ProjectMapScreen> {
  String? _projectId;

  int _page = 0;

  bool _manage = false;

  void _refresh() {
    ref.invalidate(mapProjectsProvider(_page));

    final id = _projectId;

    if (id != null) {
      ref.invalidate(projectGraphProvider(id));
    }
  }

  Future<void> _create(WorkspaceLocation location) async {
    final repository = ref.read(workspaceRepositoryProvider);

    if (!repository.supports('${location.kind.action}.create')) {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(
          content: Text('Creation is not available in this runtime.'),
        ),
      );

      return;
    }

    final changes = ref.read(workspaceChangesProvider.notifier);

    final created = await createWorkspaceRecord(
      context,
      repository: repository,
      location: location,
      onCreated: changes.changed,
    );

    if (!mounted || created == null) {
      return;
    }

    final projectId = created.kind == WorkspaceKind.project
        ? created.id
        : created.value('project_id') as String?;

    if (projectId == null) {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(
          content: Text(
            'Task saved without a project. '
            'Find it in Tasks.',
          ),
        ),
      );

      return;
    }

    setState(() {
      _projectId = projectId;
      _manage = false;
    });

    _refresh();
  }

  void _planning() {
    Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => PlanningScreen(initialProjectId: _projectId),
      ),
    );
  }

  void _toggleManage() {
    setState(() => _manage = !_manage);

    if (!_manage) {
      _refresh();
    }
  }

  void _chooseProject() {
    setState(() {
      _projectId = null;
      _manage = false;
    });
  }

  @override
  Widget build(BuildContext context) {
    final projectId = _projectId;

    if (projectId != null && !_manage) {
      return _projectView(projectId);
    }

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Row(
          children: [
            Expanded(
              child: Text(
                _manage ? 'Workspace' : 'Project map',
                style: Theme.of(context).textTheme.titleLarge,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
              ),
            ),
            AppIconButton(
              icon: Icons.refresh_rounded,
              label: 'Refresh map',
              onPressed: _refresh,
            ),
            AppIconButton(
              icon: Icons.calendar_month_outlined,
              label: 'Planning',
              onPressed: _planning,
            ),
            AppIconButton(
              icon: _manage
                  ? Icons.account_tree_outlined
                  : Icons.folder_open_outlined,
              label: _manage ? 'Show map' : 'Manage workspace',
              onPressed: _toggleManage,
            ),
          ],
        ),
        const SizedBox(height: AppSpace.sm),
        Expanded(child: _manage ? const WorkspaceScreen() : _projectPicker()),
      ],
    );
  }

  Widget _projectPicker() {
    final projects = ref.watch(mapProjectsProvider(_page));

    return projects.when(
      loading: () => const AppLoading(label: 'Loading projects'),

      error: (_, _) => AppNotice(
        title: 'Projects unavailable',
        message: 'The local project list could not be loaded.',
        icon: Icons.error_outline,
        actionLabel: 'Retry',
        onAction: _refresh,
      ),

      data: (items) {
        if (items.isEmpty && _page == 0) {
          return AppNotice(
            title: 'No projects yet',
            message:
                'Create a project, then add or assign '
                'tasks to it. Standalone tasks '
                'are available in Tasks.',
            icon: Icons.account_tree_outlined,
            actionLabel: 'Create project',
            onAction: () =>
                _create(const WorkspaceLocation(WorkspaceKind.project)),
          );
        }

        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Align(
              alignment: Alignment.centerLeft,
              child: AppButton(
                label: 'Create project',
                icon: Icons.add,
                variant: AppButtonVariant.secondary,
                onPressed: () =>
                    _create(const WorkspaceLocation(WorkspaceKind.project)),
              ),
            ),

            const SizedBox(height: AppSpace.sm),

            Expanded(
              child: ListView.separated(
                itemCount: items.length,
                separatorBuilder: (_, _) => const SizedBox(height: AppSpace.xs),
                itemBuilder: (context, index) {
                  final project = items[index];

                  return GlassSurface(
                    child: ListTile(
                      leading: const Icon(Icons.account_tree_outlined),
                      title: Text(project.title),
                      trailing: const Icon(Icons.chevron_right_rounded),
                      onTap: () {
                        setState(() {
                          _projectId = project.id;
                        });
                      },
                    ),
                  );
                },
              ),
            ),

            Wrap(
              alignment: WrapAlignment.center,
              crossAxisAlignment: WrapCrossAlignment.center,
              spacing: AppSpace.sm,
              children: [
                AppIconButton(
                  icon: Icons.chevron_left_rounded,
                  label: 'Previous projects',
                  onPressed: _page == 0
                      ? null
                      : () {
                          setState(() {
                            _page--;
                          });
                        },
                ),

                Text('Page ${_page + 1}'),

                AppIconButton(
                  icon: Icons.chevron_right_rounded,
                  label: 'More projects',
                  onPressed: items.length < GraphMetrics.projectPageSize
                      ? null
                      : () {
                          setState(() {
                            _page++;
                          });
                        },
                ),
              ],
            ),
          ],
        );
      },
    );
  }

  Widget _mapFallback(Widget body) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Align(
          alignment: Alignment.centerLeft,
          child: TextButton.icon(
            onPressed: _chooseProject,
            icon: const Icon(Icons.arrow_back),
            label: const Text('Change project'),
          ),
        ),
        Expanded(child: SingleChildScrollView(child: body)),
      ],
    );
  }

  Widget _projectView(String projectId) {
    final state = ref.watch(projectGraphProvider(projectId));

    return state.when(
      skipLoadingOnRefresh: true,
      skipLoadingOnReload: true,

      loading: () =>
          _mapFallback(const AppLoading(label: 'Loading project map')),

      error: (_, _) => _mapFallback(
        AppNotice(
          title: 'Project map unavailable',
          message:
              'The native graph could not be loaded. '
              'Check the native runtime and refresh.',
          icon: Icons.error_outline,
          actionLabel: 'Retry',
          onAction: _refresh,
        ),
      ),

      data: (graph) => _ProjectGraphWorkspace(
        key: ValueKey(graph.projectId),
        graph: graph,
        refreshing: state.isLoading,
        onRefresh: _refresh,
        onChooseProject: _chooseProject,
        onPlanning: _planning,
        onManage: _toggleManage,
        onCreateTask: () =>
            _create(WorkspaceLocation(WorkspaceKind.task, parentId: projectId)),
        onFocus: widget.onFocus,
      ),
    );
  }
}

class _ProjectGraphWorkspace extends ConsumerStatefulWidget {
  const _ProjectGraphWorkspace({
    super.key,
    required this.graph,
    required this.refreshing,
    required this.onRefresh,
    required this.onChooseProject,
    required this.onPlanning,
    required this.onManage,
    required this.onCreateTask,
    this.onFocus,
  });

  final ProjectGraph graph;
  final bool refreshing;

  final VoidCallback onRefresh;
  final VoidCallback onChooseProject;
  final VoidCallback onPlanning;
  final VoidCallback onManage;
  final VoidCallback onCreateTask;
  final VoidCallback? onFocus;

  @override
  ConsumerState<_ProjectGraphWorkspace> createState() =>
      _ProjectGraphWorkspaceState();
}

class _ProjectGraphWorkspaceState
    extends ConsumerState<_ProjectGraphWorkspace> {
  late GraphLayout _layout;

  String? _selectedId;

  bool _criticalOnly = false;
  bool _moving = false;
  bool _saving = false;
  bool _editing = false;
  bool _starting = false;
  bool _inspectorVisible = true;

  Offset? _previewPosition;

  int _centerRequest = 0;

  ProjectGraph get graph => widget.graph;

  @override
  void initState() {
    super.initState();

    _layout = GraphLayout(graph);

    _selectedId = _initialSelection();
  }

  String? _initialSelection() {
    for (final task in graph.nodes) {
      if (task.state == GraphNodeState.active) {
        return task.id;
      }
    }

    for (final task in graph.nodes) {
      if (task.state == GraphNodeState.ready) {
        return task.id;
      }
    }

    return graph.nodes.isEmpty ? null : graph.nodes.first.id;
  }

  @override
  void didUpdateWidget(covariant _ProjectGraphWorkspace oldWidget) {
    super.didUpdateWidget(oldWidget);

    if (oldWidget.graph != widget.graph) {
      _layout = GraphLayout(graph);

      if (!graph.tasksById.containsKey(_selectedId)) {
        _selectedId = _initialSelection();
        _centerRequest++;
      }

      if (!graph.hasCriticalPath) {
        _criticalOnly = false;
      }

      if (_criticalOnly && graph.tasksById[_selectedId]?.critical != true) {
        _criticalOnly = false;
      }

      _moving = false;
      _previewPosition = null;
    }
  }

  void _select(String id, {bool center = false}) {
    if (!graph.tasksById.containsKey(id) || _saving || _editing || _starting) {
      return;
    }

    setState(() {
      _selectedId = id;

      _moving = false;

      _previewPosition = null;

      if (_criticalOnly && !graph.tasksById[id]!.critical) {
        _criticalOnly = false;
      }

      if (center) {
        _centerRequest++;
      }
    });
  }

  Future<void> _findTask() async {
    final selected = await showDialog<String>(
      context: context,
      builder: (context) =>
          _GraphTaskPicker(graph: graph, selectedId: _selectedId),
    );

    if (mounted && selected != null) {
      _select(selected, center: true);
    }
  }

  void _toggleCritical(bool value) {
    if (value && !graph.hasCriticalPath) {
      return;
    }

    setState(() {
      _criticalOnly = value;

      _moving = false;

      _previewPosition = null;

      if (value && graph.tasksById[_selectedId]?.critical != true) {
        for (final node in graph.nodes) {
          if (node.critical) {
            _selectedId = node.id;

            _centerRequest++;

            break;
          }
        }
      }
    });
  }

  void _choosePosition(Offset position) {
    final id = _selectedId;

    if (id == null || !_moving || _saving) {
      return;
    }

    if (!_layout.canPlace(id, position)) {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(
          content: Text('Choose a position away from other nodes.'),
        ),
      );

      return;
    }

    setState(() {
      _previewPosition = position;
    });
  }

  Future<void> _savePosition({
    required GraphTask task,
    required Offset position,
    required bool pinned,
  }) async {
    if (_saving) return;

    setState(() {
      _saving = true;
    });

    final projectId = graph.projectId;

    try {
      await ref
          .read(projectMapGatewayProvider)
          .savePosition(
            projectId: projectId,
            task: task,
            position: position,
            pinned: pinned,
          );

      if (!mounted) return;

      setState(() {
        _moving = false;

        _previewPosition = null;
      });

      ref.invalidate(projectGraphProvider(projectId));

      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(
            pinned ? 'Graph position saved' : 'Automatic layout restored',
          ),
        ),
      );
    } catch (_) {
      if (!mounted) return;

      ref.invalidate(projectGraphProvider(projectId));

      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(
          content: Text(
            'Position could not be saved. '
            'Layout refreshed.',
          ),
        ),
      );
    } finally {
      if (mounted) {
        setState(() {
          _saving = false;
        });
      }
    }
  }

  void _showMilestones() {
    showDialog<void>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Project milestones'),

        content: SizedBox(
          width: AppSize.dialogWidth,
          height: GraphMetrics.searchListHeight,
          child: graph.milestones.isEmpty
              ? const Text('No milestones')
              : ListView.builder(
                  itemCount: graph.milestones.length,

                  itemBuilder: (context, index) {
                    final milestone = graph.milestones[index];

                    return ListTile(
                      leading: const Icon(Icons.flag_outlined),

                      title: Text(milestone.title),

                      subtitle: Text(graphLabel(milestone.status)),
                    );
                  },
                ),
        ),

        actions: [
          TextButton(
            onPressed: () {
              Navigator.pop(context);
            },
            child: const Text('Close'),
          ),
        ],
      ),
    );
  }

  void _message(String message) {
    if (!mounted) return;

    ScaffoldMessenger.of(
      context,
    ).showSnackBar(SnackBar(content: Text(message)));
  }

  Future<void> _editTask(String id, {bool rename = false}) async {
    if (_editing || _saving || _starting) return;

    setState(() => _editing = true);

    try {
      final repository = ref.read(workspaceRepositoryProvider);

      if (!repository.supports('task.get') ||
          !repository.supports('task.update')) {
        _message('Task editing requires an updated local runtime.');
        return;
      }

      final record = await repository.get(WorkspaceKind.task, id);

      if (!mounted) return;

      if (record.archived || record.value('project_id') != graph.projectId) {
        _message('This task changed. Refresh the map before editing.');
        ref.invalidate(projectGraphProvider(graph.projectId));
        return;
      }

      final location = WorkspaceLocation(
        WorkspaceKind.task,
        parentId: graph.projectId,
        projectId: graph.projectId,
      );

      final saved = await workspaceOverlay<bool>(
        context,
        WorkspaceForm(
          title: rename ? 'Rename task' : 'Edit task',
          repository: repository,
          fields: rename
              ? const [titleField]
              : fieldsFor(
                  WorkspaceKind.task,
                ).where((field) => !field.createOnly).toList(),
          initial: rename
              ? {'title': record.title}
              : initialFields(location, record),
          projectId: graph.projectId,
          onSave: (values) async {
            // A title-only patch preserves relations, estimates and dates.
            await repository.update(
              record,
              rename
                  ? {'title': values['title']}
                  : buildWorkspacePayload(location, record, values),
            );

            if (mounted) {
              ref.read(workspaceChangesProvider.notifier).changed();
            }
          },
        ),
      );

      if (mounted && saved == true) {
        _message(rename ? 'Task renamed' : 'Task updated');
      }
    } catch (error) {
      _message(workspaceErrorMessage(error));
    } finally {
      if (mounted) {
        setState(() => _editing = false);
      }
    }
  }

  Future<void> _openTask(GraphTask task) async {
    if (_editing || _saving || _starting) return;

    setState(() => _editing = true);

    try {
      final repository = ref.read(workspaceRepositoryProvider);

      final record = await repository.get(WorkspaceKind.task, task.id);

      if (!mounted) return;

      await Navigator.of(context).push(
        MaterialPageRoute<void>(
          builder: (_) => Scaffold(
            appBar: AppBar(title: const Text('Task details')),
            body: SafeArea(
              child: WorkspaceScreen(
                tasksOnly: true,
                initialKind: WorkspaceKind.task,
                initialRecord: record,
              ),
            ),
          ),
        ),
      );
    } catch (error) {
      _message(workspaceErrorMessage(error));
    } finally {
      if (mounted) {
        setState(() => _editing = false);
      }
    }
  }

  Future<void> _startFocus(GraphTask task) async {
    if (_starting || _editing || _saving || widget.onFocus == null) {
      return;
    }

    setState(() => _starting = true);

    try {
      final controller = ref.read(focusControllerProvider);

      if (!controller.repository.supports('focus.start') ||
          !controller.repository.supports('focus.list')) {
        _message('Focus requires an updated local runtime.');
        return;
      }

      await controller.refresh();

      if (!mounted) return;

      if (controller.session != null) {
        widget.onFocus?.call();
        return;
      }

      if (!controller.loaded || controller.busy || !controller.foreground) {
        _message('Focus is unavailable. Try again from the Focus workspace.');
        return;
      }

      final record = await ref
          .read(workspaceRepositoryProvider)
          .get(WorkspaceKind.task, task.id);

      if (!mounted) return;

      if (record.archived || record.revision != task.revision) {
        _message('The task changed. Review the updated map before starting.');
        ref.invalidate(projectGraphProvider(graph.projectId));
        return;
      }

      final values = await showPlanningDialog(
        context,
        title: 'Start focus',
        message:
            'Focus on ${record.title}. '
            'Ending a session does not complete the task.',
        confirmLabel: 'Start focus',
        fields: [
          PlanningField(
            key: 'planned_minutes',
            label: 'Planned focus minutes',
            required: false,
            initial: task.estimateMinutes?.toString() ?? '',
          ),
        ],
      );

      if (!mounted || values == null) return;

      final started = await controller.start(
        taskId: record.id,
        taskRevision: record.revision!,
        plannedMinutes: optionalExecutionMinutes(
          values['planned_minutes'],
          minimum: 1,
        ),
      );

      if (!mounted) return;

      if (started) {
        widget.onFocus?.call();
      } else {
        _message('Focus could not start. Review the current session in Focus.');
      }
    } catch (error) {
      _message(workspaceErrorMessage(error));
    } finally {
      if (mounted) {
        setState(() => _starting = false);
      }
    }
  }

  bool get _busy => _saving || _editing || _starting || widget.refreshing;

  bool _canFocus(GraphTask task) =>
      widget.onFocus != null &&
      (task.state == GraphNodeState.ready ||
          task.state == GraphNodeState.active);

  void _beginMove() {
    setState(() {
      _moving = true;
      _previewPosition = null;
    });
  }

  Widget _inspector(GraphTask task, {bool sheet = false}) {
    void act(VoidCallback action) {
      if (sheet) Navigator.of(context).pop();
      action();
    }

    return GraphInspector(
      graph: graph,
      task: task,
      moving: _moving,
      busy: _busy,
      onTaskSelected: (id) => act(() => _select(id, center: true)),
      onMove: () => act(_beginMove),
      onUnpin: () => act(
        () => _savePosition(
          task: task,
          position: _layout.positions[task.id]!,
          pinned: false,
        ),
      ),
      onRename: () => act(() => _editTask(task.id, rename: true)),
      onEdit: () => act(() => _editTask(task.id)),
      onOpenTask: () => act(() => _openTask(task)),
      onStartFocus: _canFocus(task) ? () => act(() => _startFocus(task)) : null,
    );
  }

  Future<void> _showInspector(GraphTask task) async {
    await workspaceOverlay<void>(context, _inspector(task, sheet: true));
  }

  Widget _toolbar(bool desktop) {
    final text = Theme.of(context).textTheme;

    return Row(
      children: [
        Expanded(
          child: Tooltip(
            message: 'Change project · ${graph.title}',
            child: InkWell(
              onTap: _busy ? null : widget.onChooseProject,
              borderRadius: AppRadius.controlBorder,
              child: Row(
                children: [
                  const Icon(Icons.flag_outlined, size: AppSize.icon),
                  const SizedBox(width: AppSpace.xs),
                  Flexible(
                    child: Text(
                      graph.title,
                      style: text.titleMedium,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                    ),
                  ),
                  const Icon(Icons.keyboard_arrow_down, size: AppSize.icon),
                ],
              ),
            ),
          ),
        ),
        AppIconButton(
          icon: Icons.search_rounded,
          label: 'Find task',
          onPressed: graph.nodes.isEmpty || _busy ? null : _findTask,
        ),
        AppIconButton(
          icon: Icons.add_rounded,
          label: 'Create task',
          onPressed: _busy ? null : widget.onCreateTask,
        ),
        PopupMenuButton<_MapCommand>(
          tooltip: 'Project actions',
          enabled: !_busy,
          onSelected: (command) {
            switch (command) {
              case _MapCommand.planning:
                widget.onPlanning();
              case _MapCommand.manage:
                widget.onManage();
              case _MapCommand.milestones:
                _showMilestones();
              case _MapCommand.refresh:
                widget.onRefresh();
              case _MapCommand.path:
                _toggleCritical(!_criticalOnly);
              case _MapCommand.details:
                final selected = graph.tasksById[_selectedId];
                if (selected != null) {
                  _showInspector(selected);
                }
              case _MapCommand.inspector:
                setState(() => _inspectorVisible = !_inspectorVisible);
            }
          },
          itemBuilder: (_) => [
            const PopupMenuItem(
              value: _MapCommand.planning,
              child: Text('Planning'),
            ),
            const PopupMenuItem(
              value: _MapCommand.manage,
              child: Text('Manage workspace'),
            ),
            PopupMenuItem(
              value: _MapCommand.milestones,
              child: Text('Milestones (${graph.milestones.length})'),
            ),
            const PopupMenuItem(
              value: _MapCommand.refresh,
              child: Text('Refresh map'),
            ),
            if (_selectedId != null && (!desktop || !_inspectorVisible))
              const PopupMenuItem(
                value: _MapCommand.details,
                child: Text('Inspect selected task'),
              ),
            if (graph.hasCriticalPath)
              PopupMenuItem(
                value: _MapCommand.path,
                child: Text(
                  _criticalOnly ? 'Show all tasks' : 'Show critical path',
                ),
              ),
            if (desktop)
              PopupMenuItem(
                value: _MapCommand.inspector,
                child: Text(
                  _inspectorVisible
                      ? 'Hide task inspector'
                      : 'Show task inspector',
                ),
              ),
          ],
        ),
      ],
    );
  }

  Widget _progress() {
    return Row(
      children: [
        Expanded(
          child: LinearProgressIndicator(
            value: graph.nodes.isEmpty
                ? 0
                : graph.completedCount / graph.nodes.length,
            minHeight: GraphMetrics.indicatorHeight,
            borderRadius: AppRadius.controlBorder,
          ),
        ),
        const SizedBox(width: AppSpace.sm),
        Flexible(
          flex: 2,
          child: Text(
            '${graph.completedCount} of ${graph.nodes.length} completed',
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: Theme.of(context).textTheme.bodySmall,
          ),
        ),
      ],
    );
  }

  Widget _filters() {
    return SingleChildScrollView(
      scrollDirection: Axis.horizontal,
      child: Row(
        children: [
          ChoiceChip(
            label: const Text('All tasks'),
            selected: !_criticalOnly,
            onSelected: _busy ? null : (_) => _toggleCritical(false),
          ),
          const SizedBox(width: AppSpace.xs),
          ChoiceChip(
            label: const Text('Critical path'),
            selected: _criticalOnly,
            onSelected: !_busy && graph.hasCriticalPath
                ? (_) => _toggleCritical(true)
                : null,
          ),
          AppIconButton(
            icon: Icons.info_outline,
            label: 'Graph information',
            onPressed: () => showDialog<void>(
              context: context,
              builder: (context) => AlertDialog(
                title: const Text('Graph information'),
                content: Text(
                  '${graph.criticalPathMessage}\n\n'
                  '${graph.criticalPathsTruncated ? 'Some equivalent paths were omitted.\n\n' : ''}'
                  'Arrows show local dependencies. Parent and milestone '
                  'membership do not create scheduling dependencies. '
                  'External prerequisites and calendar availability '
                  'are not verified here. '
                  'Pinch or scroll to zoom. Drag to pan. '
                  'Double-click or long-press a task to rename it.',
                ),
                actions: [
                  TextButton(
                    onPressed: () => Navigator.pop(context),
                    child: const Text('Close'),
                  ),
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }

  Widget _taskDock(GraphTask task) {
    final text = Theme.of(context).textTheme;

    return GlassSurface(
      role: GlassRole.elevated,
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpace.sm,
        vertical: AppSpace.xxs,
      ),
      child: Row(
        children: [
          Icon(
            graphNodeIcon(task),
            color: graphNodeColor(task, AppColors.of(context)),
          ),
          const SizedBox(width: AppSpace.xs),
          Expanded(
            child: InkWell(
              onTap: _busy ? null : () => _showInspector(task),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                mainAxisSize: MainAxisSize.min,
                children: [
                  Text(
                    task.title,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: text.titleSmall,
                  ),
                  Text(
                    task.stateLabel,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: text.bodySmall,
                  ),
                ],
              ),
            ),
          ),
          AppIconButton(
            icon: Icons.edit_outlined,
            label: 'Rename task',
            onPressed: _busy ? null : () => _editTask(task.id, rename: true),
          ),
          AppIconButton(
            icon: Icons.keyboard_arrow_up,
            label: 'Task inspector',
            onPressed: _busy ? null : () => _showInspector(task),
          ),
        ],
      ),
    );
  }

  Widget _moveControls(GraphTask task) {
    return Row(
      children: [
        Expanded(
          child: Text(
            'Tap a new position',
            style: Theme.of(context).textTheme.bodySmall,
          ),
        ),
        AppIconButton(
          icon: Icons.close,
          label: 'Cancel',
          onPressed: _saving
              ? null
              : () => setState(() {
                  _moving = false;
                  _previewPosition = null;
                }),
        ),
        AppIconButton(
          icon: Icons.check,
          label: 'Save position',
          onPressed: _saving || _previewPosition == null
              ? null
              : () => _savePosition(
                  task: task,
                  position: _previewPosition!,
                  pinned: true,
                ),
        ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final selected = graph.tasksById[_selectedId];

    return LayoutBuilder(
      builder: (context, constraints) {
        final desktop = WindowClass.resolve(
          constraints.maxWidth,
        ).supportsInspector;

        final short =
            constraints.maxHeight < GraphMetrics.compactWorkspaceHeight;

        final showSide = desktop && _inspectorVisible && selected != null;

        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            _toolbar(desktop),

            if (!short) ...[_progress(), const SizedBox(height: AppSpace.xxs)],

            if (widget.refreshing) const LinearProgressIndicator(),

            if (!short) _filters(),

            if (_moving && selected != null) _moveControls(selected),

            const SizedBox(height: AppSpace.xxs),

            Expanded(
              child: graph.nodes.isEmpty
                  ? AppNotice(
                      title: 'No tasks yet',
                      message: 'Add a task to begin this project map.',
                      icon: Icons.account_tree_outlined,
                      actionLabel: 'Create task',
                      onAction: widget.onCreateTask,
                    )
                  : Row(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        Expanded(
                          child: GlassSurface(
                            padding: EdgeInsets.zero,
                            child: GraphCanvas(
                              key: const ValueKey('project-graph-canvas'),
                              layout: _layout,
                              selectedId: _selectedId,
                              criticalOnly: _criticalOnly,
                              centerRequest: _centerRequest,
                              onSelected: _select,
                              onEditRequested: _busy
                                  ? null
                                  : (id) => _editTask(id, rename: true),
                              onPositionSelected: _moving
                                  ? _choosePosition
                                  : null,
                              previewPosition: _previewPosition,
                            ),
                          ),
                        ),

                        if (desktop &&
                            _inspectorVisible &&
                            selected != null) ...[
                          const SizedBox(width: AppSpace.sm),
                          SizedBox(
                            width: AppSize.desktopInspector,
                            child: SingleChildScrollView(
                              child: AppContentTransition(
                                child: KeyedSubtree(
                                  key: ValueKey(selected.id),
                                  child: _inspector(selected),
                                ),
                              ),
                            ),
                          ),
                        ],
                      ],
                    ),
            ),

            if (!showSide && selected != null && !_moving && !short) ...[
              const SizedBox(height: AppSpace.xs),
              _taskDock(selected),
            ],
          ],
        );
      },
    );
  }
}

enum _MapCommand {
  planning,
  manage,
  milestones,
  refresh,
  inspector,
  path,
  details,
}

class _GraphTaskPicker extends StatefulWidget {
  const _GraphTaskPicker({required this.graph, required this.selectedId});

  final ProjectGraph graph;

  final String? selectedId;

  @override
  State<_GraphTaskPicker> createState() => _GraphTaskPickerState();
}

class _GraphTaskPickerState extends State<_GraphTaskPicker> {
  String _query = '';

  @override
  Widget build(BuildContext context) {
    final tasks = widget.graph.nodes
        .where((task) {
          return task.title.toLowerCase().contains(_query.trim().toLowerCase());
        })
        .toList(growable: false);

    return AlertDialog(
      title: const Text('Find task'),

      content: SizedBox(
        width: AppSize.dialogWidth,

        height: GraphMetrics.searchListHeight,

        child: Column(
          children: [
            AppTextField(
              label: 'Search tasks',

              prefixIcon: Icons.search_rounded,

              onChanged: (value) {
                setState(() {
                  _query = value;
                });
              },
            ),

            const SizedBox(height: AppSpace.sm),

            Expanded(
              child: tasks.isEmpty
                  ? const Center(child: Text('No matching tasks'))
                  : ListView.builder(
                      itemCount: tasks.length,

                      itemBuilder: (context, index) {
                        final task = tasks[index];

                        return ListTile(
                          selected: task.id == widget.selectedId,

                          leading: Icon(graphNodeIcon(task)),

                          title: Text(task.title),

                          subtitle: Text(task.stateLabel),

                          onTap: () {
                            Navigator.pop(context, task.id);
                          },
                        );
                      },
                    ),
            ),
          ],
        ),
      ),

      actions: [
        TextButton(
          onPressed: () {
            Navigator.pop(context);
          },

          child: const Text('Close'),
        ),
      ],
    );
  }
}
