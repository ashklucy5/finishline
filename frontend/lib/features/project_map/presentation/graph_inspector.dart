import 'package:flutter/material.dart';

import '../../../design_system/components/controls.dart';
import '../../../design_system/components/effort_input.dart';
import '../../../design_system/surfaces/glass_surface.dart';
import '../../../design_system/tokens/colors.dart';
import '../../../design_system/tokens/geometry.dart';
import '../../../design_system/tokens/icons.dart';
import '../domain/project_graph.dart';
import 'graph_painter.dart';

class GraphInspector extends StatelessWidget {
  const GraphInspector({
    super.key,
    required this.graph,
    required this.task,
    required this.onTaskSelected,
    required this.onMove,
    required this.onUnpin,
    required this.moving,
    required this.busy,
    this.onRename,
    this.onEdit,
    this.onOpenTask,
    this.onStartFocus,
  });

  final ProjectGraph graph;
  final GraphTask task;

  final ValueChanged<String> onTaskSelected;

  final VoidCallback? onMove;
  final VoidCallback? onUnpin;

  final bool moving;
  final bool busy;

  final VoidCallback? onRename;
  final VoidCallback? onEdit;
  final VoidCallback? onOpenTask;
  final VoidCallback? onStartFocus;

  @override
  Widget build(BuildContext context) {
    final colors = AppColors.of(context);
    final text = Theme.of(context).textTheme;
    final color = graphNodeColor(task, colors);

    final incoming = graph.edges.where((edge) => edge.to == task.id).toList();

    final outgoing = graph.edges.where((edge) => edge.from == task.id).toList();

    final milestone = graph.milestonesById[task.milestoneId];

    final parent = graph.tasksById[task.parentId];

    return GlassSurface(
      role: GlassRole.elevated,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              DecoratedBox(
                decoration: BoxDecoration(
                  shape: BoxShape.circle,
                  border: Border.all(color: color),
                  color: colors.tint,
                ),
                child: Padding(
                  padding: const EdgeInsets.all(AppSpace.sm),
                  child: Icon(
                    graphNodeIcon(task),
                    color: color,
                    size: AppSize.icon,
                  ),
                ),
              ),
              const SizedBox(width: AppSpace.sm),
              Expanded(child: Text(task.title, style: text.titleMedium)),
              if (onRename != null)
                AppIconButton(
                  icon: Icons.edit_outlined,
                  label: 'Rename task',
                  onPressed: busy ? null : onRename,
                ),
            ],
          ),

          const SizedBox(height: AppSpace.md),
          const Divider(),

          _EvidenceLine(
            icon: graphNodeIcon(task),
            label: task.stateLabel,
            color: color,
          ),

          _EvidenceLine(
            icon: Icons.schedule_rounded,
            label: task.estimateMinutes == null
                ? 'Estimate not provided'
                : '${effortSummary(task.estimateMinutes!)} estimated',
          ),

          if (onStartFocus != null) ...[
            const SizedBox(height: AppSpace.sm),
            SizedBox(
              width: double.infinity,
              child: AppButton(
                label: 'Start focus',
                emphasized: true,
                icon: AppIcons.play,
                onPressed: busy ? null : onStartFocus,
              ),
            ),
          ],

          if (onEdit != null || onOpenTask != null)
            Wrap(
              spacing: AppSpace.xs,
              children: [
                if (onEdit != null)
                  TextButton(
                    onPressed: busy ? null : onEdit,
                    child: const Text('Edit task'),
                  ),
                if (onOpenTask != null)
                  TextButton(
                    onPressed: busy ? null : onOpenTask,
                    child: const Text('Task details'),
                  ),
              ],
            ),

          if (task.critical)
            _EvidenceLine(
              icon: Icons.account_tree_outlined,
              label: 'Critical task',
              color: colors.accent,
            ),

          if (task.floatMinutes != null)
            _EvidenceLine(
              icon: Icons.timeline_rounded,
              label: '${task.floatMinutes} min baseline float',
            ),

          if (task.finishBlocked)
            const _EvidenceLine(
              icon: Icons.lock_clock_outlined,
              label: 'Completion is dependency-blocked',
            ),

          if (task.timingUnverified)
            const _EvidenceLine(
              icon: Icons.info_outline,
              label: 'Dependency lag timing is unverified',
            ),

          ExpansionTile(
            key: PageStorageKey('map-dependencies-${task.id}'),
            tilePadding: EdgeInsets.zero,
            title: Text(
              'Dependencies (${incoming.length + outgoing.length})',
              style: text.titleSmall,
            ),
            children: [
              if (milestone != null) ...[
                const Divider(),
                Text('Milestone', style: text.labelLarge),
                const SizedBox(height: AppSpace.xs),
                Text(milestone.title, style: text.bodyMedium),
                Text(graphLabel(milestone.status), style: text.bodySmall),
              ],

              if (parent != null) ...[
                const Divider(),
                Text('Parent task', style: text.labelLarge),
                TextButton(
                  onPressed: () => onTaskSelected(parent.id),
                  child: Text(parent.title),
                ),
              ],

              const Divider(),

              _DependencySection(
                heading: 'Prerequisites',
                emptyMessage: 'No local prerequisites',
                edges: incoming,
                graph: graph,
                incoming: true,
                onSelected: onTaskSelected,
              ),

              const SizedBox(height: AppSpace.md),

              _DependencySection(
                heading: 'Dependents',
                emptyMessage: 'No local dependents',
                edges: outgoing,
                graph: graph,
                incoming: false,
                onSelected: onTaskSelected,
              ),

              const Divider(),

              if (graph.layoutAvailable) ...[
                AppButton(
                  label: moving ? 'Selecting position' : 'Move node',
                  icon: Icons.open_with_rounded,
                  variant: AppButtonVariant.secondary,
                  onPressed: moving || busy ? null : onMove,
                ),

                if (task.savedPosition != null)
                  TextButton(
                    onPressed: busy || moving ? null : onUnpin,
                    child: const Text('Restore automatic position'),
                  ),
              ],
            ],
          ),

          const SizedBox(height: AppSpace.sm),

          Text(
            'Local dependency evidence only. External prerequisites '
            'and calendar availability are not verified by this map.',
            style: text.bodySmall,
          ),
        ],
      ),
    );
  }
}

class _EvidenceLine extends StatelessWidget {
  const _EvidenceLine({required this.icon, required this.label, this.color});

  final IconData icon;
  final String label;
  final Color? color;

  @override
  Widget build(BuildContext context) {
    final foreground = color ?? AppColors.of(context).muted;

    return Padding(
      padding: const EdgeInsets.symmetric(vertical: AppSpace.xs),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Icon(icon, size: AppSize.iconSmall, color: foreground),
          const SizedBox(width: AppSpace.xs),
          Expanded(
            child: Text(label, style: Theme.of(context).textTheme.bodyMedium),
          ),
        ],
      ),
    );
  }
}

class _DependencySection extends StatelessWidget {
  const _DependencySection({
    required this.heading,
    required this.emptyMessage,
    required this.edges,
    required this.graph,
    required this.incoming,
    required this.onSelected,
  });

  final String heading;
  final String emptyMessage;
  final List<GraphDependency> edges;
  final ProjectGraph graph;
  final bool incoming;
  final ValueChanged<String> onSelected;

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text('$heading (${edges.length})', style: text.labelLarge),

        if (edges.isEmpty)
          Padding(
            padding: const EdgeInsets.only(top: AppSpace.xs),
            child: Text(emptyMessage, style: text.bodySmall),
          )
        else
          for (final edge in edges.take(20))
            Padding(
              padding: const EdgeInsets.only(top: AppSpace.xs),
              child: TextButton(
                onPressed: () => onSelected(incoming ? edge.from : edge.to),
                child: Align(
                  alignment: Alignment.centerLeft,
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        graph.tasksById[incoming ? edge.from : edge.to]!.title,
                      ),
                      Text(
                        edge.lagMinutes == 0
                            ? edge.label
                            : '${edge.label} · ${edge.lagMinutes} min lag',
                        style: text.bodySmall,
                      ),
                      if (edge.blocked)
                        Text(
                          graphLabel(edge.reasonCode),
                          style: text.bodySmall,
                        ),
                    ],
                  ),
                ),
              ),
            ),

        if (edges.length > 20)
          TextButton(
            onPressed: () => showDialog<void>(
              context: context,
              builder: (context) => AlertDialog(
                title: Text(heading),
                content: SizedBox(
                  width: AppSize.dialogWidth,
                  child: ListView.builder(
                    shrinkWrap: true,
                    itemCount: edges.length,
                    itemBuilder: (context, index) {
                      final edge = edges[index];
                      final id = incoming ? edge.from : edge.to;

                      return ListTile(
                        title: Text(graph.tasksById[id]!.title),
                        subtitle: Text(
                          '${edge.label} · ${edge.lagMinutes} min lag',
                        ),
                        onTap: () {
                          Navigator.pop(context);
                          onSelected(id);
                        },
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
            ),
            child: const Text('View all dependencies'),
          ),
      ],
    );
  }
}
