import 'dart:math' as math;

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/native/workspace_api.dart';

import '../../../design_system/components/feedback.dart';
import '../../../design_system/tokens/colors.dart';
import '../../../design_system/tokens/geometry.dart';
import '../../../design_system/tokens/graph.dart';
import '../../../design_system/tokens/map_tokens.dart';

import '../../execution/application/focus_controller.dart';
import '../../execution/domain/execution_data.dart';

import '../../planning/presentation/planning_dialog.dart';
import '../../planning/presentation/planning_screen.dart';

import '../../today/presentation/overview_completion.dart';
import '../../workspace/application/workspace_repository.dart';
import '../../workspace/domain/workspace_record.dart';
import '../../workspace/presentation/workspace_fields.dart';
import '../../workspace/presentation/workspace_form.dart';
import '../../workspace/presentation/workspace_screen.dart';

import '../application/project_map_repository.dart';
import '../domain/project_graph.dart';
import '../layout/graph_layout.dart';

import 'graph_canvas.dart';
import 'graph_inspector.dart';
import 'graph_painter.dart';
import 'map_glass.dart';
import 'map_strings.dart';
import 'map_trace.dart';

class ProjectMapScreen extends ConsumerStatefulWidget {
  const ProjectMapScreen({super.key, this.onFocus});

  final VoidCallback? onFocus;

  @override
  ConsumerState<ProjectMapScreen> createState() {
    return _ProjectMapScreenState();
  }
}

class _ProjectMapScreenState extends ConsumerState<ProjectMapScreen> {
  String? _projectId;

  int _page = 0;

  bool _manage = false;

  bool _creating = false;

  void _refresh() {
    ref.invalidate(mapProjectsProvider(_page));

    final id = _projectId;

    if (id != null) {
      ref.invalidate(projectGraphProvider(id));
    }
  }

  void _message(String message) {
    if (!mounted) {
      return;
    }

    ScaffoldMessenger.of(
      context,
    ).showSnackBar(SnackBar(content: Text(message)));
  }

  Future<void> _create(WorkspaceLocation location) async {
    if (_creating) {
      return;
    }

    final strings = MapStrings.of(context);

    final repository = ref.read(workspaceRepositoryProvider);

    if (!repository.supports('${location.kind.action}.create')) {
      _message(strings.createUnavailable);

      return;
    }

    final changes = ref.read(workspaceChangesProvider.notifier);

    setState(() {
      _creating = true;
    });

    try {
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
        _message(strings.standaloneCreated);

        return;
      }

      setState(() {
        _projectId = projectId;

        _manage = false;
      });

      _refresh();
    } catch (error) {
      _message(workspaceErrorMessage(error));
    } finally {
      if (mounted) {
        setState(() {
          _creating = false;
        });
      }
    }
  }

  void _planning() {
    Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => PlanningScreen(initialProjectId: _projectId),
      ),
    );
  }

  void _toggleManage() {
    setState(() {
      _manage = !_manage;
    });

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

  void _selectProject(MapProject project) {
    setState(() {
      _projectId = project.id;

      _manage = false;
    });
  }

  Widget _projectPicker() {
    final strings = MapStrings.of(context);

    final projects = ref.watch(mapProjectsProvider(_page));

    return projects.when(
      loading: () => AppLoading(label: strings.loadingProjects),
      error: (_, _) => SingleChildScrollView(
        child: AppNotice(
          title: strings.projectsUnavailable,
          message: strings.projectsUnavailableDescription,
          icon: Icons.error_outline,
          actionLabel: strings.retry,
          onAction: _refresh,
        ),
      ),
      data: (items) {
        if (items.isEmpty && _page == 0) {
          return SingleChildScrollView(
            child: AppNotice(
              title: strings.noProjects,
              message: strings.noProjectsDescription,
              icon: Icons.account_tree_outlined,
              actionLabel: strings.createProject,
              onAction: () =>
                  _create(const WorkspaceLocation(WorkspaceKind.project)),
            ),
          );
        }

        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Align(
              alignment: Alignment.centerLeft,
              child: MapTextControl(
                label: strings.createProject,
                icon: Icons.add_rounded,
                onPressed: _creating
                    ? null
                    : () => _create(
                        const WorkspaceLocation(WorkspaceKind.project),
                      ),
              ),
            ),

            const SizedBox(height: 14),

            Expanded(
              child: ListView.separated(
                itemCount: items.length,
                separatorBuilder: (_, _) {
                  return const SizedBox(height: 10);
                },
                itemBuilder: (context, index) {
                  final project = items[index];

                  return MapGlass(
                    radius: 18,
                    onTap: () => _selectProject(project),
                    padding: const EdgeInsets.symmetric(
                      horizontal: 16,
                      vertical: 17,
                    ),
                    child: Row(
                      children: [
                        Icon(
                          Icons.folder_outlined,
                          color: MapPalette.of(context).completed,
                        ),

                        const SizedBox(width: 12),

                        Expanded(
                          child: Text(
                            project.title,
                            maxLines: 2,
                            overflow: TextOverflow.ellipsis,
                            style: MapGeometry.titleStyle(context),
                          ),
                        ),

                        const SizedBox(width: 10),

                        const Icon(Icons.chevron_right_rounded),
                      ],
                    ),
                  );
                },
              ),
            ),

            const SizedBox(height: 10),

            Row(
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                MapIconControl(
                  icon: Icons.chevron_left_rounded,
                  label: strings.previous,
                  onPressed: _page == 0
                      ? null
                      : () {
                          setState(() {
                            _page--;
                          });
                        },
                ),

                Flexible(
                  child: Text(
                    strings.page(_page + 1),
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                  ),
                ),

                MapIconControl(
                  icon: Icons.chevron_right_rounded,
                  label: strings.more,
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

  Widget _fallback(Widget body) {
    final strings = MapStrings.of(context);

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Align(
          alignment: Alignment.centerLeft,
          child: TextButton.icon(
            onPressed: _chooseProject,
            icon: const Icon(Icons.arrow_back),
            label: Text(strings.changeProject),
          ),
        ),

        Expanded(child: SingleChildScrollView(child: body)),
      ],
    );
  }

  Widget _projectView(String projectId) {
    final strings = MapStrings.of(context);

    final state = ref.watch(projectGraphProvider(projectId));

    return state.when(
      skipLoadingOnRefresh: true,
      skipLoadingOnReload: true,
      loading: () => _fallback(AppLoading(label: strings.loadingMap)),
      error: (_, _) => _fallback(
        AppNotice(
          title: strings.mapUnavailable,
          message: strings.mapUnavailableDescription,
          icon: Icons.error_outline,
          actionLabel: strings.retry,
          onAction: _refresh,
        ),
      ),
      data: (graph) {
        return _ProjectGraphWorkspace(
          key: ValueKey(graph.projectId),
          graph: graph,
          refreshing: state.isLoading,
          onRefresh: _refresh,
          onChooseProject: _chooseProject,
          onPlanning: _planning,
          onManage: _toggleManage,
          onCreateTask: () => _create(
            WorkspaceLocation(
              WorkspaceKind.task,
              parentId: projectId,
              projectId: projectId,
            ),
          ),
          onFocus: widget.onFocus,
        );
      },
    );
  }

  @override
  Widget build(BuildContext context) {
    final strings = MapStrings.of(context);

    final projectId = _projectId;

    if (projectId != null && !_manage) {
      return _projectView(projectId);
    }

    return LayoutBuilder(
      builder: (context, constraints) {
        final short = constraints.maxHeight < 230;

        final body = Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(
                    _manage ? strings.manage : strings.projectMap,
                    style: Theme.of(context).textTheme.titleLarge,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                  ),
                ),

                MapIconControl(
                  icon: Icons.refresh_rounded,
                  label: strings.refresh,
                  onPressed: _refresh,
                ),

                MapIconControl(
                  icon: Icons.calendar_month_outlined,
                  label: strings.planning,
                  onPressed: _planning,
                ),

                MapIconControl(
                  icon: _manage
                      ? Icons.account_tree_outlined
                      : Icons.folder_open_outlined,
                  label: _manage ? strings.showMap : strings.manage,
                  onPressed: _toggleManage,
                ),
              ],
            ),

            const SizedBox(height: 12),

            Expanded(
              child: _manage ? const WorkspaceScreen() : _projectPicker(),
            ),
          ],
        );

        if (short) {
          return SingleChildScrollView(
            child: SizedBox(height: 320, child: body),
          );
        }

        return Align(
          alignment: Alignment.topCenter,
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 1000),
            child: body,
          ),
        );
      },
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
  ConsumerState<_ProjectGraphWorkspace> createState() {
    return _ProjectGraphWorkspaceState();
  }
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

  Offset? _previewPosition;

  int _centerRequest = 0;

  ProjectGraph get graph => widget.graph;

  bool get _busy {
    return _saving || _editing || _starting || widget.refreshing;
  }

  @override
  void initState() {
    super.initState();

    _layout = MapTrace.layoutFor(graph, _via);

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
      final pairs = {for (final edge in graph.edges) (edge.from, edge.to)};
      _via.removeWhere((to, from) => !pairs.contains((from, to)));
      _layout = MapTrace.layoutFor(graph, _via);

      if (!graph.tasksById.containsKey(_selectedId)) {
        _selectedId = _initialSelection();

        _centerRequest++;
      }

      if (!graph.hasCriticalPath ||
          graph.tasksById[_selectedId]?.critical != true) {
        _criticalOnly = false;
      }

      _moving = false;

      _previewPosition = null;
    }
  }

  void _message(String message) {
    if (!mounted) {
      return;
    }

    ScaffoldMessenger.of(
      context,
    ).showSnackBar(SnackBar(content: Text(message)));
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
      builder: (_) => _GraphTaskPicker(graph: graph),
    );

    if (mounted && selected != null) {
      _select(selected, center: true);
    }
  }

  void _toggleCritical() {
    final strings = MapStrings.of(context);

    if (!graph.hasCriticalPath) {
      _message(strings.criticalUnavailable);

      return;
    }

    setState(() {
      _criticalOnly = !_criticalOnly;

      _moving = false;

      _previewPosition = null;

      if (_criticalOnly && graph.tasksById[_selectedId]?.critical != true) {
        for (final task in graph.nodes) {
          if (task.critical) {
            _selectedId = task.id;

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
      _message(MapStrings.of(context).invalidPosition);

      return;
    }

    setState(() {
      _previewPosition = position;
    });
  }

  void _beginMove() {
    if (_busy || !graph.layoutAvailable) {
      return;
    }

    setState(() {
      _moving = true;

      _previewPosition = null;
    });
  }

  void _cancelMove() {
    if (_saving) {
      return;
    }

    setState(() {
      _moving = false;

      _previewPosition = null;
    });
  }

  Future<void> _savePosition({
    required GraphTask task,
    required Offset position,
    required bool pinned,
  }) async {
    if (_busy) {
      return;
    }

    final strings = MapStrings.of(context);

    final projectId = graph.projectId;

    if (pinned && !_layout.canPlace(task.id, position)) {
      _message(strings.invalidPosition);

      return;
    }

    setState(() {
      _saving = true;
    });

    try {
      await ref
          .read(projectMapGatewayProvider)
          .savePosition(
            projectId: projectId,
            task: task,
            position: position,
            pinned: pinned,
          );

      if (!mounted) {
        return;
      }

      setState(() {
        _moving = false;

        _previewPosition = null;
      });

      ref.invalidate(projectGraphProvider(projectId));

      _message(pinned ? strings.positionSaved : strings.positionRestored);
    } catch (_) {
      if (!mounted) {
        return;
      }

      ref.invalidate(projectGraphProvider(projectId));

      _message(strings.positionFailed);
    } finally {
      if (mounted) {
        setState(() {
          _saving = false;
        });
      }
    }
  }

  Future<void> _showMilestones() async {
    final strings = MapStrings.of(context);

    await showDialog<void>(
      context: context,
      builder: (dialogContext) {
        return AlertDialog(
          title: Text(strings.milestones),
          content: SizedBox(
            width: AppSize.dialogWidth,
            height: math.min(
              GraphMetrics.searchListHeight,
              MediaQuery.sizeOf(dialogContext).height * .5,
            ),
            child: graph.milestones.isEmpty
                ? Text(strings.noMilestones)
                : ListView.builder(
                    itemCount: graph.milestones.length,
                    itemBuilder: (context, index) {
                      final item = graph.milestones[index];

                      return ListTile(
                        leading: const Icon(Icons.flag_outlined),
                        title: Text(item.title),
                        subtitle: Text(graphLabel(item.status)),
                      );
                    },
                  ),
          ),
          actions: [
            TextButton(
              onPressed: () {
                Navigator.pop(dialogContext);
              },
              child: Text(strings.close),
            ),
          ],
        );
      },
    );
  }

  Future<void> _showCriticalPath() async {
    final strings = MapStrings.of(context);

    final minutes = graph.criticalPathMinutes;

    await showDialog<void>(
      context: context,
      builder: (dialogContext) {
        return AlertDialog(
          title: Text(strings.criticalPath),
          content: SingleChildScrollView(
            child: Text(
              [
                minutes == null
                    ? strings.chinese
                          ? strings.criticalUnavailable
                          : graph.criticalPathMessage
                    : strings.criticalDuration(minutes),
                if (graph.criticalPathsTruncated) strings.truncated,
              ].join('\n\n'),
            ),
          ),
          actions: [
            if (graph.hasCriticalPath)
              TextButton(
                onPressed: () {
                  Navigator.pop(dialogContext);

                  _toggleCritical();
                },
                child: Text(
                  _criticalOnly ? strings.allTasks : strings.criticalOnly,
                ),
              ),

            TextButton(
              onPressed: () {
                Navigator.pop(dialogContext);
              },
              child: Text(strings.close),
            ),
          ],
        );
      },
    );
  }

  Future<void> _editTask(String id, {bool rename = false}) async {
    if (_busy) {
      return;
    }

    final strings = MapStrings.of(context);

    setState(() {
      _editing = true;
    });

    try {
      final repository = ref.read(workspaceRepositoryProvider);

      if (!repository.supports('task.get') ||
          !repository.supports('task.update')) {
        _message(strings.editUnavailable);

        return;
      }

      final record = await repository.get(WorkspaceKind.task, id);

      if (!mounted) {
        return;
      }

      if (record.archived ||
          record.id != id ||
          record.value('project_id') != graph.projectId) {
        _message(strings.changed);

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
          title: rename ? strings.rename : strings.edit,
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
        _message(rename ? strings.renamed : strings.updated);
      }
    } catch (error) {
      _message(workspaceErrorMessage(error));
    } finally {
      if (mounted) {
        setState(() {
          _editing = false;
        });
      }
    }
  }

  Future<void> _openTask(GraphTask task) async {
    if (_busy) {
      return;
    }

    final strings = MapStrings.of(context);

    setState(() {
      _editing = true;
    });

    try {
      final repository = ref.read(workspaceRepositoryProvider);

      final record = await repository.get(WorkspaceKind.task, task.id);

      if (!mounted) {
        return;
      }

      if (record.archived ||
          record.id != task.id ||
          record.value('project_id') != graph.projectId) {
        _message(strings.changed);

        widget.onRefresh();

        return;
      }

      await Navigator.of(context).push(
        MaterialPageRoute<void>(
          builder: (_) => Scaffold(
            appBar: AppBar(title: Text(strings.details)),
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
        setState(() {
          _editing = false;
        });
      }
    }
  }

  bool _canFocus(GraphTask task) {
    return widget.onFocus != null &&
        (task.state == GraphNodeState.ready ||
            task.state == GraphNodeState.active);
  }

  Future<void> _startFocus(GraphTask task) async {
    if (_busy || !_canFocus(task)) {
      return;
    }

    final strings = MapStrings.of(context);

    final projectId = graph.projectId;

    setState(() {
      _starting = true;
    });

    try {
      final controller = ref.read(focusControllerProvider);

      if (!controller.repository.supports('focus.start') ||
          !controller.repository.supports('focus.list')) {
        _message(strings.focusUnavailable);

        return;
      }

      await controller.refresh();

      if (!mounted) {
        return;
      }

      if (controller.session != null) {
        widget.onFocus?.call();

        return;
      }

      if (!controller.loaded ||
          controller.busy ||
          !controller.foreground ||
          controller.error != null) {
        _message(strings.focusUnavailable);

        return;
      }

      final repository = ref.read(workspaceRepositoryProvider);

      final record = await repository.get(WorkspaceKind.task, task.id);

      if (!mounted) {
        return;
      }

      if (record.archived ||
          record.id != task.id ||
          record.revision != task.revision ||
          record.value('project_id') != projectId ||
          (record.status != 'ready' && record.status != 'in_progress')) {
        _message(strings.changed);

        ref.invalidate(projectGraphProvider(projectId));

        return;
      }

      final values = await showPlanningDialog(
        context,
        title: strings.startFocus,
        message: strings.focusMessage(record.title),
        confirmLabel: strings.startFocus,
        fields: [
          PlanningField(
            key: 'planned_minutes',
            label: strings.plannedMinutes,
            required: false,
            initial: task.estimateMinutes?.toString() ?? '',
          ),
        ],
      );

      if (!mounted || values == null) {
        return;
      }

      final currentTask = graph.tasksById[task.id];

      if (currentTask == null ||
          currentTask.revision != task.revision ||
          !_canFocus(currentTask) ||
          graph.projectId != projectId ||
          widget.refreshing ||
          !identical(controller, ref.read(focusControllerProvider))) {
        _message(strings.changed);

        return;
      }

      final started = await controller.start(
        taskId: record.id,
        taskRevision: record.revision!,
        plannedMinutes: optionalExecutionMinutes(
          values['planned_minutes'],
          minimum: 1,
        ),
      );

      if (!mounted) {
        return;
      }

      if (started) {
        widget.onFocus?.call();
      } else {
        _message(strings.focusUnavailable);
      }
    } catch (error) {
      _message(workspaceErrorMessage(error));
    } finally {
      if (mounted) {
        setState(() {
          _starting = false;
        });
      }
    }
  }

  Future<void> _showInspector(GraphTask task) async {
    if (_busy) {
      return;
    }

    void act(VoidCallback action) {
      Navigator.of(context).pop();

      action();
    }

    await workspaceOverlay<void>(
      context,
      GraphInspector(
        graph: graph,
        task: task,
        moving: _moving,
        busy: _busy,
        onTaskSelected: (id) {
          act(() => _select(id, center: true));
        },
        onMove: graph.layoutAvailable ? () => act(_beginMove) : null,
        onUnpin: () {
          act(
            () => _savePosition(
              task: task,
              position: _layout.positions[task.id]!,
              pinned: false,
            ),
          );
        },
        onRename: () {
          act(() => _editTask(task.id, rename: true));
        },
        onEdit: () {
          act(() => _editTask(task.id));
        },
        onOpenTask: () {
          act(() => _openTask(task));
        },
        onStartFocus: _canFocus(task)
            ? () {
                act(() => _startFocus(task));
              }
            : null,
      ),
    );
  }

  void _command(_MapCommand command) {
    if (_busy) {
      return;
    }

    final selected = graph.tasksById[_selectedId];

    switch (command) {
      case _MapCommand.create:
        widget.onCreateTask();

      case _MapCommand.planning:
        widget.onPlanning();

      case _MapCommand.manage:
        widget.onManage();

      case _MapCommand.milestones:
        _showMilestones();

      case _MapCommand.refresh:
        widget.onRefresh();

      case _MapCommand.path:
        _showCriticalPath();

      case _MapCommand.filter:
        _toggleCritical();

      case _MapCommand.details:
        if (selected != null) {
          _showInspector(selected);
        }
    }
  }

  Widget _projectSelector() {
    final strings = MapStrings.of(context);

    return Tooltip(
      message: strings.changeProject,
      child: MapGlass(
        key: const ValueKey('map-project-selector'),
        onTap: _busy ? null : widget.onChooseProject,
        padding: const EdgeInsets.symmetric(horizontal: 15),
        child: ConstrainedBox(
          constraints: BoxConstraints(
            minHeight: MapGeometry.controlHeight(context),
          ),
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              Flexible(
                child: Text(
                  graph.title,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: MapGeometry.titleStyle(context),
                ),
              ),

              const SizedBox(width: 12),

              Text(
                '${graph.completedCount}/${graph.nodes.length}',
                maxLines: 1,
                style: MapGeometry.bodyStyle(context),
              ),

              const SizedBox(width: 8),

              Icon(
                Icons.keyboard_arrow_down_rounded,
                size: MapGeometry.iconSize(context),
              ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _options() {
    final strings = MapStrings.of(context);

    return MapGlass(
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          MapIconControl(
            icon: Icons.search_rounded,
            label: strings.findTask,
            onPressed: _busy || graph.nodes.isEmpty ? null : _findTask,
          ),

          const MapSeparator(),

          PopupMenuButton<_MapCommand>(
            tooltip: strings.filters,
            enabled: !_busy,
            onSelected: _command,
            padding: EdgeInsets.zero,
            icon: Icon(
              _criticalOnly
                  ? Icons.filter_alt_rounded
                  : Icons.filter_alt_outlined,
              size: MapGeometry.iconSize(context),
            ),
            itemBuilder: (context) {
              return [
                PopupMenuItem(
                  value: _MapCommand.create,
                  child: Text(strings.createTask),
                ),

                PopupMenuItem(
                  value: _MapCommand.details,
                  enabled: _selectedId != null,
                  child: Text(strings.details),
                ),

                PopupMenuItem(
                  value: _MapCommand.filter,
                  enabled: graph.hasCriticalPath,
                  child: Text(
                    _criticalOnly ? strings.allTasks : strings.criticalOnly,
                  ),
                ),

                PopupMenuItem(
                  value: _MapCommand.path,
                  child: Text(strings.criticalPath),
                ),

                PopupMenuItem(
                  value: _MapCommand.milestones,
                  child: Text(strings.milestones),
                ),

                const PopupMenuDivider(),

                PopupMenuItem(
                  value: _MapCommand.planning,
                  child: Text(strings.planning),
                ),

                PopupMenuItem(
                  value: _MapCommand.manage,
                  child: Text(strings.manage),
                ),

                PopupMenuItem(
                  value: _MapCommand.refresh,
                  child: Text(strings.refresh),
                ),
              ];
            },
          ),
        ],
      ),
    );
  }

  Widget _toolbar() {
    return LayoutBuilder(
      builder: (context, constraints) {
        final narrow =
            constraints.maxWidth < 370 ||
            MediaQuery.textScalerOf(context).scale(14) > 20;

        if (narrow) {
          return Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            mainAxisSize: MainAxisSize.min,
            children: [
              ConstrainedBox(
                constraints: BoxConstraints(maxWidth: constraints.maxWidth),
                child: _projectSelector(),
              ),

              const SizedBox(height: 6),

              Align(alignment: Alignment.centerRight, child: _options()),
            ],
          );
        }

        return Row(
          children: [
            Expanded(
              child: Align(
                alignment: Alignment.centerLeft,
                child: ConstrainedBox(
                  constraints: const BoxConstraints(
                    maxWidth: MapGeometry.projectSelectorWidth,
                  ),
                  child: _projectSelector(),
                ),
              ),
            ),

            const SizedBox(width: 10),

            _options(),
          ],
        );
      },
    );
  }

  final _via = <String, String>{};

  String _tr(String en, String zh) => MapStrings.of(context).chinese ? zh : en;

  String _taskStatus(String value) => switch (value) {
    'ready' => _tr('Ready', '待开始'),
    'in_progress' => _tr('In progress', '进行中'),
    'completed' => _tr('Completed', '已完成'),
    'on_hold' => _tr('On hold', '已暂停'),
    'cancelled' => _tr('Cancelled', '已取消'),
    _ => MapStrings.of(context).unavailable,
  };

  Future<bool> _ask(String title, String body, String action) async {
    final answer = await showDialog<bool>(
      context: context,
      builder: (dialog) => AlertDialog(
        scrollable: true,
        title: Text(title),
        content: Text(body),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(dialog, false),
            child: Text(MapStrings.of(dialog).cancel),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(dialog, true),
            child: Text(action),
          ),
        ],
      ),
    );
    return answer == true;
  }

  Future<void> _runMapAction(
    Future<bool> Function(WorkspaceRepository repository) action,
  ) async {
    if (_busy || _moving) return;
    setState(() => _editing = true);
    try {
      final repository = ref.read(workspaceRepositoryProvider);
      final saved = await action(repository);
      if (saved && mounted) {
        ref.read(workspaceChangesProvider.notifier).changed();
        _message(MapStrings.of(context).updated);
      }
    } catch (error) {
      if (mounted) {
        _message(workspaceErrorMessage(error));
        ref.invalidate(projectGraphProvider(graph.projectId));
      }
    } finally {
      if (mounted) setState(() => _editing = false);
    }
  }

  Future<void> _changeNodeStatus(GraphTask task, String next) async {
    await _runMapAction((repository) async {
      final record = await repository.get(WorkspaceKind.task, task.id);
      if (!mounted) return false;
      if (record.id != task.id ||
          record.archived ||
          record.revision != task.revision ||
          record.value('project_id') != graph.projectId ||
          record.status != task.status) {
        _message(MapStrings.of(context).changed);
        widget.onRefresh();
        return false;
      }
      if (next == 'completed') {
        return await workspaceOverlay<bool>(
              context,
              OverviewCompletion(repository: repository, task: record),
            ) ==
            true;
      }
      final confirmed = await _ask(
        record.title,
        '${_taskStatus(task.status)} → ${_taskStatus(next)}',
        _tr('Change status', '更改状态'),
      );
      if (!mounted || !confirmed) return false;
      await repository.changeStatus(record, next);
      return true;
    });
  }

  String _relation(String type) => switch (type) {
    'start_to_start' => _tr('Start → Start', '开始 → 开始'),
    'finish_to_finish' => _tr('Finish → Finish', '完成 → 完成'),
    'start_to_finish' => _tr('Start → Finish', '开始 → 完成'),
    _ => _tr('Finish → Start', '完成 → 开始'),
  };

  String _linkName(GraphDependency edge) =>
      '${graph.tasksById[edge.from]!.title} → ${graph.tasksById[edge.to]!.title}';

  Future<void> _editLink(
    GraphTask task, {
    GraphDependency? edge,
    bool successor = false,
    bool remove = false,
  }) async {
    await _runMapAction((repository) async {
      final action = remove
          ? 'dependency.remove'
          : edge == null
          ? 'dependency.add'
          : 'dependency.update';
      if (!repository.supports(action)) {
        _message(MapStrings.of(context).editUnavailable);
        return false;
      }
      final snapshot = graph;
      String from;
      String to;
      if (edge == null) {
        final other = await showDialog<String>(
          context: context,
          builder: (_) => _GraphTaskPicker(graph: snapshot),
        );
        if (!mounted || other == null) return false;
        if (graph != snapshot) {
          _message(MapStrings.of(context).changed);
          return false;
        }
        from = successor ? task.id : other;
        to = successor ? other : task.id;
        final reason = MapTrace.invalidLink(snapshot, from, to);
        if (reason != null) {
          _message(switch (reason) {
            'duplicate' => _tr('These tasks are already linked.', '这两个任务已连接。'),
            'cycle' => _tr(
              'This would create a dependency cycle.',
              '此连接将形成循环依赖。',
            ),
            _ => _tr('Choose a different task.', '请选择其他任务。'),
          });
          return false;
        }
      } else {
        from = edge.from;
        to = edge.to;
      }
      Future<bool> currentLink() async {
        if (!mounted) return false;
        final fresh = await ref
            .read(projectMapGatewayProvider)
            .load(snapshot.projectId);
        if (!mounted) return false;
        final matches = fresh.edges.where((e) => e.from == from && e.to == to);
        final sameLink = edge == null
            ? matches.isEmpty
            : matches.any(
                (e) => e.type == edge.type && e.lagMinutes == edge.lagMinutes,
              );
        if (graph != snapshot ||
            !sameLink ||
            fresh.tasksById[from]?.revision !=
                snapshot.tasksById[from]?.revision ||
            fresh.tasksById[to]?.revision != snapshot.tasksById[to]?.revision) {
          _message(MapStrings.of(context).changed);
          widget.onRefresh();
          return false;
        }
        return true;
      }

      final pair = <String, Object?>{
        'predecessor_task_id': from,
        'successor_task_id': to,
      };
      final names =
          '${snapshot.tasksById[from]!.title} → ${snapshot.tasksById[to]!.title}';
      if (remove) {
        final ok = await _ask(
          _tr('Disconnect tasks?', '断开任务连接？'),
          '$names\n\n${_tr('Both tasks will remain. This removes the dependency and may change readiness.', '保留两个任务。移除此依赖可能会改变任务的可开始状态。')}',
          _tr('Disconnect', '断开连接'),
        );
        if (!mounted || !ok) return false;
        if (graph != snapshot) {
          _message(MapStrings.of(context).changed);
          return false;
        }
        if (!await currentLink()) return false;
        final response = jsonObject(await repository.api.call(action, pair));
        if (response['removed'] != true) {
          throw StateError('Dependency removal was not acknowledged.');
        }
        if (_via[to] == from) _via.remove(to);
        return true;
      }
      if (!mounted) return false;
      final settings = await showDialog<({String type, int lag})>(
        context: context,
        builder: (_) =>
            _LinkDialog(names: names, existing: edge, label: _relation),
      );
      if (!mounted || settings == null) return false;
      if (graph != snapshot) {
        _message(MapStrings.of(context).changed);
        return false;
      }
      if (!await currentLink()) return false;
      final response = jsonObject(
        await repository.api.call(action, {
          ...pair,
          'type': settings.type,
          'lag_minutes': settings.lag,
        }),
      );
      if (response['predecessor_task_id'] != from ||
          response['successor_task_id'] != to) {
        throw StateError('Unexpected dependency identity.');
      }
      return true;
    });
  }

  Widget _nodeActions(GraphTask task) {
    final labels = MapStrings.of(context);
    final enabled = !_busy && !_moving;
    final touching = graph.edges
        .where((edge) => edge.from == task.id || edge.to == task.id)
        .toList();
    final incoming = touching.where(
      (edge) => edge.to == task.id && (!_criticalOnly || edge.critical),
    );
    final states = switch (task.status) {
      'completed' || 'cancelled' => ['ready', 'in_progress'],
      _ => ['ready', 'in_progress', 'on_hold', 'completed', 'cancelled'],
    };
    final tint = MapPalette.of(context);
    final menuTitle = _tr('Change status', '更改状态');
    final statusLabel =
        task.state == GraphNodeState.blocked ||
            task.state == GraphNodeState.uncertain
        ? labels.state(task)
        : _taskStatus(task.status);
    return MapGlass(
      key: const ValueKey('map-node-actions'),
      padding: const EdgeInsets.symmetric(horizontal: 5),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Flexible(
            child: PopupMenuButton<String>(
              key: const ValueKey('map-node-status'),
              enabled: enabled,
              tooltip: menuTitle,
              onSelected: (next) => _changeNodeStatus(task, next),
              itemBuilder: (_) => [
                for (final state in states)
                  if (state != task.status)
                    PopupMenuItem(
                      value: state,
                      child: Text(_taskStatus(state)),
                    ),
              ],
              child: Padding(
                padding: const EdgeInsets.symmetric(
                  horizontal: 7,
                  vertical: 12,
                ),
                child: Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Icon(
                      Icons.circle,
                      size: 10,
                      color: task.state == GraphNodeState.completed
                          ? tint.completed
                          : graphNodeColor(task, AppColors.of(context)),
                    ),
                    const SizedBox(width: 6),
                    Flexible(
                      child: Text(
                        statusLabel,
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                      ),
                    ),
                    const Icon(Icons.expand_more_rounded, size: 17),
                  ],
                ),
              ),
            ),
          ),
          const MapSeparator(),
          PopupMenuButton<String>(
            key: const ValueKey('map-choose-path'),
            enabled: enabled,
            tooltip: _tr('Highlight path', '高亮路径'),
            icon: const Icon(Icons.route_outlined, size: 20),
            itemBuilder: (_) => [
              CheckedPopupMenuItem(
                value: '',
                checked: !_via.containsKey(task.id),
                child: Text(_tr('Automatic route', '自动选择路径')),
              ),
              for (final edge in incoming)
                CheckedPopupMenuItem(
                  value: edge.from,
                  checked: _via[task.id] == edge.from,
                  child: Text(
                    _tr('Via ', '经过 ') + graph.tasksById[edge.from]!.title,
                  ),
                ),
            ],
            onSelected: (via) {
              setState(() {
                if (via.isEmpty) {
                  _via.remove(task.id);
                } else {
                  _via[task.id] = via;
                }
                _layout = MapTrace.layoutFor(graph, _via);
              });
            },
          ),
          PopupMenuButton<String>(
            key: const ValueKey('map-connect'),
            enabled: enabled,
            tooltip: _tr('Connect or edit links', '连接或编辑依赖'),
            icon: const Icon(Icons.add_link_rounded, size: 21),
            onSelected: (choice) {
              if (choice == 'before' || choice == 'after') {
                _editLink(task, successor: choice == 'after');
              } else {
                _editLink(task, edge: touching[int.parse(choice)]);
              }
            },
            itemBuilder: (_) => [
              PopupMenuItem(
                value: 'before',
                child: Text(_tr('Add prerequisite', '添加前置任务')),
              ),
              PopupMenuItem(
                value: 'after',
                child: Text(_tr('Add successor', '添加后续任务')),
              ),
              if (touching.isNotEmpty) const PopupMenuDivider(),
              for (var i = 0; i < touching.length; i++)
                PopupMenuItem(
                  value: '$i',
                  child: Text('${labels.edit} · ${_linkName(touching[i])}'),
                ),
            ],
          ),
          PopupMenuButton<GraphDependency>(
            key: const ValueKey('map-disconnect'),
            enabled: enabled && touching.isNotEmpty,
            tooltip: _tr('Disconnect tasks', '断开任务连接'),
            icon: const Icon(Icons.link_off_rounded, size: 20),
            onSelected: (edge) => _editLink(task, edge: edge, remove: true),
            itemBuilder: (_) => [
              for (final edge in touching)
                PopupMenuItem(value: edge, child: Text(_linkName(edge))),
            ],
          ),
        ],
      ),
    );
  }

  Widget _taskDock(GraphTask task, {required bool desktop}) {
    final strings = MapStrings.of(context);

    final canFocus = _canFocus(task);

    final minutes = task.estimateMinutes;

    final status = minutes == null ? '—' : strings.minutes(minutes);

    final title = Text(
      task.title,
      maxLines: 1,
      overflow: TextOverflow.ellipsis,
      style: MapGeometry.titleStyle(context),
    );

    final information = Text(
      status,
      maxLines: 1,
      overflow: TextOverflow.ellipsis,
      style: MapGeometry.bodyStyle(context),
    );

    if (!desktop) {
      return MapGlass(
        key: const ValueKey('map-task-dock'),
        onTap: _busy ? null : () => _showInspector(task),
        padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 5),
        child: ConstrainedBox(
          constraints: BoxConstraints(
            minHeight: MapGeometry.controlHeight(context),
          ),
          child: Row(
            children: [
              Expanded(flex: 5, child: title),

              const SizedBox(width: 10),

              const MapSeparator(),

              const SizedBox(width: 10),

              Flexible(flex: 3, child: information),

              const SizedBox(width: 8),

              const Icon(Icons.keyboard_arrow_down_rounded),
            ],
          ),
        ),
      );
    }

    return MapGlass(
      key: const ValueKey('map-task-dock'),
      padding: const EdgeInsets.fromLTRB(15, 5, 5, 5),
      child: Row(
        children: [
          Expanded(
            flex: 5,
            child: Tooltip(
              message: strings.details,
              child: InkWell(
                onTap: _busy ? null : () => _showInspector(task),
                borderRadius: MapGeometry.labelBorder,
                child: Padding(
                  padding: const EdgeInsets.symmetric(vertical: 10),
                  child: title,
                ),
              ),
            ),
          ),

          const SizedBox(width: 12),

          const MapSeparator(),

          const SizedBox(width: 12),

          Flexible(flex: 3, child: information),

          const SizedBox(width: 8),

          const MapSeparator(),

          MapIconControl(
            icon: Icons.edit_outlined,
            label: strings.rename,
            onPressed: _busy ? null : () => _editTask(task.id, rename: true),
          ),

          const SizedBox(width: 4),

          Flexible(
            flex: 4,
            child: MapTextControl(
              label: canFocus ? strings.startFocus : strings.details,
              emphasized: true,
              onPressed: _busy
                  ? null
                  : canFocus
                  ? () => _startFocus(task)
                  : () => _showInspector(task),
            ),
          ),
        ],
      ),
    );
  }

  Widget _moveControls(GraphTask task) {
    final strings = MapStrings.of(context);

    final preview = _previewPosition;

    return MapGlass(
      radius: 20,
      padding: const EdgeInsets.all(8),
      child: Wrap(
        alignment: WrapAlignment.center,
        crossAxisAlignment: WrapCrossAlignment.center,
        spacing: 8,
        runSpacing: 6,
        children: [
          Text(strings.moveHint, style: MapGeometry.bodyStyle(context)),

          TextButton(
            onPressed: _saving ? null : _cancelMove,
            child: Text(strings.cancel),
          ),

          MapTextControl(
            label: strings.savePosition,
            emphasized: true,
            onPressed: _busy || preview == null
                ? null
                : () => _savePosition(
                    task: task,
                    position: preview,
                    pinned: true,
                  ),
          ),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final strings = MapStrings.of(context);

    final selected = graph.tasksById[_selectedId];

    return LayoutBuilder(
      builder: (context, constraints) {
        final desktop = constraints.maxWidth >= MapGeometry.desktopBreakpoint;

        final short = constraints.maxHeight < 280;

        final mobileDock = !desktop && !short && selected != null;

        final bottomInset =
            short && selected != null && !_moving && constraints.maxWidth < 465
            ? 56.0
            : mobileDock
            ? (constraints.maxWidth < 465 && !_moving ? 122.0 : 66.0)
            : 0.0;

        return ColoredBox(
          color: MapPalette.of(context).canvas,
          child: Stack(
            fit: StackFit.expand,
            children: [
              if (graph.nodes.isEmpty)
                Center(
                  child: SingleChildScrollView(
                    padding: const EdgeInsets.fromLTRB(18, 120, 18, 20),
                    child: AppNotice(
                      title: strings.noTasks,
                      message: strings.noTasksDescription,
                      icon: Icons.account_tree_outlined,
                      actionLabel: strings.createTask,
                      onAction: widget.onCreateTask,
                    ),
                  ),
                )
              else
                GraphCanvas(
                  key: const ValueKey('project-graph-canvas'),
                  layout: _layout,
                  selectedId: _selectedId,
                  criticalOnly: _criticalOnly,
                  centerRequest: _centerRequest,
                  onSelected: _select,
                  onEditRequested: _busy
                      ? null
                      : (id) => _editTask(id, rename: true),
                  onPositionSelected: _moving ? _choosePosition : null,
                  previewPosition: _previewPosition,
                  bottomInset: bottomInset,
                ),

              Positioned(top: 8, left: 8, right: 8, child: _toolbar()),

              if (widget.refreshing)
                const Positioned(
                  top: 0,
                  left: 0,
                  right: 0,
                  child: LinearProgressIndicator(minHeight: 2),
                ),

              if (selected != null && !_moving && constraints.maxHeight >= 176)
                Positioned(
                  right: 8,
                  bottom: short ? 6 : (desktop ? 78 : 72),
                  child: ConstrainedBox(
                    constraints: BoxConstraints(
                      maxWidth: math.max(
                        0.0,
                        math.min(335.0, constraints.maxWidth - 16),
                      ),
                    ),
                    child: _nodeActions(selected),
                  ),
                ),
              if (selected != null && !short)
                Positioned(
                  left: desktop ? null : 8,
                  right: 8,
                  bottom: desktop ? 10 : 6,
                  width: desktop
                      ? math.min(
                          MapGeometry.maximumDockWidth,
                          constraints.maxWidth * .53,
                        )
                      : null,
                  child: _moving
                      ? _moveControls(selected)
                      : _taskDock(selected, desktop: desktop),
                ),

              if (short && _moving && selected != null)
                Positioned(
                  bottom: 4,
                  left: 4,
                  right: 4,
                  child: _moveControls(selected),
                ),
            ],
          ),
        );
      },
    );
  }
}

enum _MapCommand {
  create,
  planning,
  manage,
  milestones,
  refresh,
  path,
  filter,
  details,
}

class _GraphTaskPicker extends StatefulWidget {
  const _GraphTaskPicker({required this.graph});

  final ProjectGraph graph;

  @override
  State<_GraphTaskPicker> createState() {
    return _GraphTaskPickerState();
  }
}

class _GraphTaskPickerState extends State<_GraphTaskPicker> {
  String _query = '';

  @override
  Widget build(BuildContext context) {
    final strings = MapStrings.of(context);

    final query = _query.trim().toLowerCase();

    final tasks = query.isEmpty
        ? widget.graph.nodes
        : widget.graph.nodes
              .where((task) {
                return task.title.toLowerCase().contains(query) ||
                    task.id.toLowerCase().contains(query);
              })
              .toList(growable: false);

    return AlertDialog(
      title: Text(strings.findTask),
      scrollable: true,
      content: SizedBox(
        width: AppSize.dialogWidth,
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            TextField(
              autofocus: true,
              decoration: InputDecoration(
                hintText: strings.searchHint,
                prefixIcon: const Icon(Icons.search_rounded),
              ),
              onChanged: (value) {
                setState(() {
                  _query = value;
                });
              },
            ),

            const SizedBox(height: 12),

            SizedBox(
              height: math.min(
                GraphMetrics.searchListHeight,
                MediaQuery.sizeOf(context).height * .36,
              ),
              child: tasks.isEmpty
                  ? Center(child: Text(strings.noResults))
                  : ListView.builder(
                      itemCount: tasks.length,
                      itemBuilder: (context, index) {
                        final task = tasks[index];

                        return ListTile(
                          leading: Icon(graphNodeIcon(task)),
                          title: Text(
                            task.title,
                            maxLines: 2,
                            overflow: TextOverflow.ellipsis,
                          ),
                          subtitle: Text(strings.state(task)),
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
          child: Text(strings.close),
        ),
      ],
    );
  }
}

class _LinkDialog extends StatefulWidget {
  const _LinkDialog({
    required this.names,
    required this.existing,
    required this.label,
  });
  final String names;
  final GraphDependency? existing;
  final String Function(String) label;

  @override
  State<_LinkDialog> createState() => _LinkDialogState();
}

class _LinkDialogState extends State<_LinkDialog> {
  late String _type = widget.existing?.type ?? 'finish_to_start';
  late final _lag = TextEditingController(
    text: '${widget.existing?.lagMinutes ?? 0}',
  );
  bool _invalid = false;

  @override
  void dispose() {
    _lag.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final strings = MapStrings.of(context);
    final zh = strings.chinese;
    return AlertDialog(
      scrollable: true,
      title: Text(
        widget.existing == null
            ? (zh ? '连接任务' : 'Connect tasks')
            : (zh ? '编辑依赖' : 'Edit dependency'),
      ),
      content: SizedBox(
        width: 390,
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(widget.names),
            const SizedBox(height: 14),
            DropdownButton<String>(
              isExpanded: true,
              value: _type,
              items: [
                for (final type in dependencyTypes)
                  DropdownMenuItem(
                    value: type,
                    child: Text(widget.label(type)),
                  ),
              ],
              onChanged: (value) {
                if (value != null) setState(() => _type = value);
              },
            ),
            TextField(
              controller: _lag,
              keyboardType: TextInputType.number,
              decoration: InputDecoration(
                labelText: zh ? '延迟时间（分钟）' : 'Lag in minutes',
                errorText: _invalid
                    ? (zh ? '请输入非负整数' : 'Enter zero or a positive whole number')
                    : null,
              ),
            ),
          ],
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(context),
          child: Text(strings.cancel),
        ),
        FilledButton(
          onPressed: () {
            final lag = int.tryParse(_lag.text.trim(), radix: 10);
            if (lag == null || lag < 0) {
              setState(() => _invalid = true);
              return;
            }
            Navigator.pop(context, (type: _type, lag: lag));
          },
          child: Text(zh ? '保存' : 'Save'),
        ),
      ],
    );
  }
}
