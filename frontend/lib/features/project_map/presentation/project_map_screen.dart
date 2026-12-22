import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../design_system/components/controls.dart';
import '../../../design_system/components/feedback.dart';
import '../../../design_system/surfaces/glass_surface.dart';
import '../../../design_system/tokens/geometry.dart';
import '../../../design_system/tokens/graph.dart';
import '../../workspace/presentation/workspace_screen.dart';
import '../application/project_map_repository.dart';
import '../domain/project_graph.dart';
import '../layout/graph_layout.dart';
import '../../planning/presentation/planning_screen.dart';
import 'graph_canvas.dart';
import 'graph_inspector.dart';
import 'graph_painter.dart';

class ProjectMapScreen extends ConsumerStatefulWidget {
  const ProjectMapScreen({super.key});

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

  @override
  Widget build(BuildContext context) {
    final projectId = _projectId;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Wrap(
          spacing: AppSpace.xs,
          runSpacing: AppSpace.xs,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            Text(
              'Project map',
              style: Theme.of(context).textTheme.headlineMedium,
            ),

            AppIconButton(
              icon: Icons.refresh_rounded,
              label: 'Refresh map',
              onPressed: _refresh,
            ),

            AppButton(
              label: 'Planning',
              icon: Icons.calendar_month_outlined,
              variant: AppButtonVariant.secondary,
              onPressed: () {
                Navigator.of(context).push(
                  MaterialPageRoute<void>(
                    builder: (_) => PlanningScreen(initialProjectId: projectId),
                  ),
                );
              },
            ),

            AppButton(
              label: _manage ? 'Show map' : 'Manage workspace',
              icon: _manage
                  ? Icons.account_tree_outlined
                  : Icons.folder_open_outlined,
              variant: AppButtonVariant.secondary,
              onPressed: () {
                setState(() {
                  _manage = !_manage;
                });

                if (!_manage) {
                  _refresh();
                }
              },
            ),

            if (projectId != null && !_manage)
              AppButton(
                label: 'Change project',
                variant: AppButtonVariant.secondary,
                onPressed: () {
                  setState(() => _projectId = null);
                },
              ),
          ],
        ),

        const SizedBox(height: AppSpace.md),

        Expanded(
          child: _manage
              ? const WorkspaceScreen()
              : projectId == null
              ? _projectPicker()
              : _projectView(projectId),
        ),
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
            message: 'Create a project before opening its map.',
            icon: Icons.account_tree_outlined,
            actionLabel: 'Manage workspace',
            onAction: () => setState(() => _manage = true),
          );
        }

        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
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
                  onPressed: _page == 0 ? null : () => setState(() => _page--),
                ),
                Text('Page ${_page + 1}'),
                AppIconButton(
                  icon: Icons.chevron_right_rounded,
                  label: 'More projects',
                  onPressed: items.length < GraphMetrics.projectPageSize
                      ? null
                      : () => setState(() => _page++),
                ),
              ],
            ),
          ],
        );
      },
    );
  }

  Widget _projectView(String projectId) {
    final state = ref.watch(projectGraphProvider(projectId));

    return state.when(
      skipLoadingOnRefresh: true,
      skipLoadingOnReload: true,
      loading: () => const AppLoading(label: 'Loading project map'),
      error: (_, _) => AppNotice(
        title: 'Project map unavailable',
        message:
            'The native graph could not be loaded. '
            'Check the native runtime and refresh.',
        icon: Icons.error_outline,
        actionLabel: 'Retry',
        onAction: _refresh,
      ),
      data: (graph) => _ProjectGraphWorkspace(
        key: ValueKey(graph.projectId),
        graph: graph,
        refreshing: state.isLoading,
      ),
    );
  }
}

class _ProjectGraphWorkspace extends ConsumerStatefulWidget {
  const _ProjectGraphWorkspace({
    super.key,
    required this.graph,
    required this.refreshing,
  });

  final ProjectGraph graph;
  final bool refreshing;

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
    if (!graph.tasksById.containsKey(id) || _saving) {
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
    if (value && !graph.hasCriticalPath) return;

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

    if (id == null || !_moving || _saving) return;

    if (!_layout.canPlace(id, position)) {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(
          content: Text('Choose a position away from other nodes.'),
        ),
      );
      return;
    }

    setState(() => _previewPosition = position);
  }

  Future<void> _savePosition({
    required GraphTask task,
    required Offset position,
    required bool pinned,
  }) async {
    if (_saving) return;

    setState(() => _saving = true);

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
          content: Text('Position could not be saved. Layout refreshed.'),
        ),
      );
    } finally {
      if (mounted) {
        setState(() => _saving = false);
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
            onPressed: () => Navigator.pop(context),
            child: const Text('Close'),
          ),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final selected = graph.tasksById[_selectedId];

    final text = Theme.of(context).textTheme;

    if (graph.nodes.isEmpty) {
      return AppNotice(
        title: graph.title,
        message: 'Add tasks to this project to build its map.',
        icon: Icons.account_tree_outlined,
      );
    }

    return LayoutBuilder(
      builder: (context, constraints) {
        final desktop = WindowClass.resolve(
          constraints.maxWidth,
        ).supportsInspector;

        final canvasHeight = desktop
            ? (constraints.maxHeight * 0.72)
                  .clamp(
                    GraphMetrics.minimumCanvasHeight,
                    GraphMetrics.maximumCanvasHeight,
                  )
                  .toDouble()
            : GraphMetrics.mobileCanvasHeight;

        final canvas = GlassSurface(
          padding: const EdgeInsets.all(AppSpace.xs),
          child: SizedBox(
            height: canvasHeight,
            child: GraphCanvas(
              key: const ValueKey('project-graph-canvas'),
              layout: _layout,
              selectedId: _selectedId,
              criticalOnly: _criticalOnly,
              centerRequest: _centerRequest,
              onSelected: _select,
              onPositionSelected: _moving ? _choosePosition : null,
              previewPosition: _previewPosition,
            ),
          ),
        );

        final inspector = selected == null
            ? const AppNotice(
                title: 'Select a task',
                message: 'Select a node to inspect its dependencies.',
                icon: Icons.touch_app_outlined,
              )
            : GraphInspector(
                graph: graph,
                task: selected,
                moving: _moving,
                busy: _saving || widget.refreshing,
                onTaskSelected: (id) => _select(id, center: true),
                onMove: () {
                  setState(() {
                    _moving = true;
                    _previewPosition = null;
                  });
                },
                onUnpin: () => _savePosition(
                  task: selected,
                  position: _layout.positions[selected.id]!,
                  pinned: false,
                ),
              );

        return SingleChildScrollView(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Row(
                children: [
                  const Icon(Icons.flag_outlined),
                  const SizedBox(width: AppSpace.xs),
                  Expanded(child: Text(graph.title, style: text.titleLarge)),
                ],
              ),

              const SizedBox(height: AppSpace.xs),

              Text(
                '${graph.completedCount} of ${graph.nodes.length} completed',
                style: text.bodySmall,
              ),

              const SizedBox(height: AppSpace.xs),

              LinearProgressIndicator(
                value: graph.completedCount / graph.nodes.length,
              ),

              const SizedBox(height: AppSpace.md),

              Wrap(
                spacing: AppSpace.xs,
                runSpacing: AppSpace.xs,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  ChoiceChip(
                    label: const Text('All tasks'),
                    selected: !_criticalOnly,
                    onSelected: (_) => _toggleCritical(false),
                  ),

                  ChoiceChip(
                    label: const Text('Critical path'),
                    selected: _criticalOnly,
                    onSelected: graph.hasCriticalPath
                        ? (_) => _toggleCritical(true)
                        : null,
                  ),

                  AppButton(
                    label: 'Find task',
                    icon: Icons.search_rounded,
                    variant: AppButtonVariant.secondary,
                    onPressed: _findTask,
                  ),

                  AppButton(
                    label: 'Milestones (${graph.milestones.length})',
                    icon: Icons.flag_outlined,
                    variant: AppButtonVariant.secondary,
                    onPressed: _showMilestones,
                  ),
                ],
              ),

              const SizedBox(height: AppSpace.sm),

              Text(graph.criticalPathMessage, style: text.bodySmall),

              if (graph.criticalPathsTruncated)
                Text(
                  'Some equivalent critical paths are omitted '
                  'by the native enumeration limit.',
                  style: text.bodySmall,
                ),

              if (widget.refreshing) const LinearProgressIndicator(),

              const SizedBox(height: AppSpace.sm),

              if (_moving && selected != null) ...[
                GlassSurface(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text('Choose a new position for ${selected.title}.'),
                      const SizedBox(height: AppSpace.sm),
                      Wrap(
                        spacing: AppSpace.xs,
                        runSpacing: AppSpace.xs,
                        children: [
                          AppButton(
                            label: 'Save position',
                            onPressed: _previewPosition == null || _saving
                                ? null
                                : () => _savePosition(
                                    task: selected,
                                    position: _previewPosition!,
                                    pinned: true,
                                  ),
                          ),
                          AppButton(
                            label: 'Cancel',
                            variant: AppButtonVariant.secondary,
                            onPressed: _saving
                                ? null
                                : () => setState(() {
                                    _moving = false;
                                    _previewPosition = null;
                                  }),
                          ),
                        ],
                      ),
                    ],
                  ),
                ),
                const SizedBox(height: AppSpace.sm),
              ],

              if (desktop)
                Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Expanded(child: canvas),
                    const SizedBox(width: AppSpace.md),
                    SizedBox(
                      width: AppSize.desktopInspector,
                      height: canvasHeight,
                      child: SingleChildScrollView(child: inspector),
                    ),
                  ],
                )
              else ...[
                canvas,
                const SizedBox(height: AppSpace.md),
                inspector,
              ],

              const SizedBox(height: AppSpace.sm),

              Text(
                'Arrows indicate dependency direction. '
                'Parent-task and milestone membership do not create '
                'scheduling dependencies.',
                style: text.bodySmall,
              ),
            ],
          ),
        );
      },
    );
  }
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
                setState(() => _query = value);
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
          onPressed: () => Navigator.pop(context),
          child: const Text('Close'),
        ),
      ],
    );
  }
}
