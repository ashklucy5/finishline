import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:intl/intl.dart';

import '../../../core/configuration/time_zone_preferences.dart';
import '../../../core/time/calendar_time.dart';
import '../../../design_system/adaptive/adaptive_design.dart';
import '../../../design_system/localization/localization_extension.dart';
import '../../../design_system/surfaces/glass_surface.dart';
import '../../../design_system/tokens/geometry.dart';
import '../../../design_system/tokens/workspace_colors.dart';
import '../../workspace/application/workspace_changes.dart';
import '../../workspace/application/workspace_repository.dart';
import '../../workspace/domain/workspace_record.dart';
import '../../workspace/presentation/workspace_fields.dart';
import '../../workspace/presentation/workspace_form.dart';
import '../application/task_workspace_data.dart';
import 'task_components.dart';

class TaskDetailsPanel extends ConsumerWidget {
  const TaskDetailsPanel({
    super.key,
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

  String _statusLabel(
    BuildContext context,
    String? status,
  ) {
    final strings = context.l10n;

    return switch (status) {
      'ready' => strings.ready,
      'in_progress' => strings.inProgress,
      'on_hold' => strings.onHold,
      'completed' => strings.completed,
      'cancelled' => strings.taskEditorCancelled,
      'archived' => strings.taskEditorArchived,
      'inbox' => strings.inbox,
      _ => strings.unknown,
    };
  }

  String _effort(BuildContext context) {
    final minutes = taskEffortMinutes(task);
    final strings = context.l10n;

    if (minutes == null || minutes <= 0) {
      return strings.notSet;
    }

    final hours = minutes ~/ 60;
    final remainder = minutes % 60;

    if (hours == 0) {
      return strings.shortMinutes(minutes);
    }

    if (remainder == 0) {
      return strings.shortHours(hours);
    }

    return strings.hoursAndMinutes(
      hours,
      remainder,
    );
  }

  String _deadline(BuildContext context) {
    final strings = context.l10n;

    final zone = TimeZoneScope.defaultOf(context);

    final date = taskDeadline(task, zone);

    if (date == null) {
      return strings.notSet;
    }

    final locale = Localizations.localeOf(context);

    final formatted = DateFormat(
      strings.planDatePattern,
      locale.toLanguageTag(),
    ).format(date);

    final instant = task.value('deadline.due_at');

    if (instant is! String || instant.trim().isEmpty) {
      return formatted;
    }

    final displayed = projectDateDisplay(
      instant,
      zone,
    );

    final parts = displayed.split(' ');

    if (parts.length < 2) {
      return formatted;
    }

    return '$formatted · ${parts[1]}';
  }

  List<String> get _availableStatuses {
    return switch (task.status) {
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
  }

  Future<void> _criterion(
    BuildContext context,
    WidgetRef ref,
    WorkspaceRecord item,
  ) async {
    final strings = context.l10n;

    final repository = ref.read(
      workspaceRepositoryProvider,
    );

    final open = item.status == 'open';

    final operation = open
        ? 'complete'
        : 'reopen';

    if (!repository.supports(
      'definition.$operation',
    )) {
      return;
    }

    final changes = ref.read(
      workspaceChangesProvider.notifier,
    );

    await workspaceOverlay<bool>(
      context,
      WorkspaceForm(
        title: open
            ? strings.taskEditorCompleteCriterion
            : strings.taskEditorReopenCriterion,
        repository: repository,
        fields: [
          if (open)
            WorkspaceField(
              'evidence',
              strings.taskEditorEvidence,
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
    BuildContext context, {
    required IconData icon,
    required String label,
    required String value,
  }) {
    final design = AdaptiveDesign.of(context);
    final theme = Theme.of(context);
    final spacing = design.spacing;

    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Icon(
          icon,
          size: design.icons.normal,
          color: theme.colorScheme.onSurfaceVariant,
        ),
        SizedBox(width: spacing.xs),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                label,
                style: theme.textTheme.bodySmall?.copyWith(
                  color: theme.colorScheme.onSurfaceVariant,
                ),
              ),
              SizedBox(height: spacing.xxs),
              Text(
                value,
                style: theme.textTheme.bodyMedium?.copyWith(
                  fontWeight: FontWeight.w500,
                ),
              ),
            ],
          ),
        ),
      ],
    );
  }

  Widget _statusControl(
    BuildContext context,
    WorkspaceRepository repository,
  ) {
    final design = AdaptiveDesign.of(context);
    final spacing = design.spacing;
    final strings = context.l10n;

    final enabled =
        repository.supports('task.change_status') &&
        !task.archived;

    return Align(
      alignment: AlignmentDirectional.centerStart,
      child: PopupMenuButton<String>(
        key: const ValueKey('task-details-status'),
        enabled: enabled,
        tooltip: strings.taskEditorStatus,
        onSelected: (status) {
          onStatus(task, status);
        },
        itemBuilder: (context) {
          return [
            for (final status in _availableStatuses)
              if (status != task.status)
                PopupMenuItem<String>(
                  value: status,
                  child: Text(
                    _statusLabel(context, status),
                  ),
                ),
          ];
        },
        child: GlassSurface(
          role: GlassRole.surface,
          padding: spacing.control,
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              TaskStatusDot(
                status: task.status,
                size: design.icons.small,
              ),
              SizedBox(width: spacing.xs),
              Flexible(
                child: Text(
                  _statusLabel(context, task.status),
                  style: Theme.of(context)
                      .textTheme
                      .labelLarge,
                ),
              ),
              if (enabled) ...[
                SizedBox(width: spacing.xs),
                Icon(
                  Icons.keyboard_arrow_down_rounded,
                  size: design.icons.normal,
                ),
              ],
            ],
          ),
        ),
      ),
    );
  }

  Widget _actions(
    BuildContext context,
    WorkspaceRepository repository,
  ) {
    final strings = context.l10n;

    final canComplete = !task.archived &&
        task.status != 'cancelled' &&
        (task.status == 'completed'
            ? repository.supports('task.change_status')
            : repository.supports('task.complete') &&
                repository.supports(
                  'task.completion_review',
                ));

    return PopupMenuButton<String>(
      key: const ValueKey('task-details-actions'),
      tooltip: strings.taskEditorMore,
      icon: const Icon(Icons.more_horiz_rounded),
      onSelected: (action) {
        switch (action) {
          case 'edit':
            onEdit(task);

          case 'complete':
            onComplete(task);

          case 'advanced':
            onAdvanced(task);
        }
      },
      itemBuilder: (context) => [
        if (repository.supports('task.update') &&
            !task.archived)
          PopupMenuItem<String>(
            key: const ValueKey('task-details-edit'),
            value: 'edit',
            child: Text(strings.editTask),
          ),
        if (canComplete)
          PopupMenuItem<String>(
            key: const ValueKey('task-details-complete'),
            value: 'complete',
            child: Text(
              task.status == 'completed'
                  ? strings.taskEditorReopen
                  : strings.overviewCompleteTask,
            ),
          ),
        PopupMenuItem<String>(
          key: const ValueKey('task-details-advanced'),
          value: 'advanced',
          child: Text(strings.taskEditorAdvanced),
        ),
      ],
    );
  }

  Widget _criteria(
    BuildContext context,
    WidgetRef ref,
    WorkspaceRepository repository,
    List<WorkspaceRecord> items,
  ) {
    if (items.isEmpty) {
      return const SizedBox.shrink();
    }

    final design = AdaptiveDesign.of(context);
    final spacing = design.spacing;
    final theme = Theme.of(context);
    final strings = context.l10n;
    final colors = WorkspaceColors.of(context);

    final completed = items.where(
      (item) => item.status == 'completed',
    ).length;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Divider(
          color: colors.separator,
          thickness: AppStroke.hairline,
        ),
        SizedBox(height: spacing.sm),
        Text(
          strings.taskEditorCriteria,
          style: theme.textTheme.titleSmall?.copyWith(
            fontWeight: FontWeight.w600,
          ),
        ),
        SizedBox(height: spacing.xxs),
        Text(
          strings.taskEditorCriteriaProgress(
            completed,
            items.length,
          ),
          style: theme.textTheme.bodySmall?.copyWith(
            color: theme.colorScheme.onSurfaceVariant,
          ),
        ),
        SizedBox(height: spacing.sm),
        LinearProgressIndicator(
          value: completed / items.length,
          color: colors.green,
          backgroundColor: colors.greenSoft,
          minHeight: design.geometry.progressHeight,
          borderRadius: design.geometry.controlBorder,
        ),
        SizedBox(height: spacing.sm),
        for (final item in items)
          _CriterionRow(
            key: ValueKey(
              'task-criterion-${item.id}',
            ),
            item: item,
            onPressed: repository.supports(
                      item.status == 'open'
                          ? 'definition.complete'
                          : 'definition.reopen',
                    ) &&
                    !task.archived
                ? () => _criterion(
                      context,
                      ref,
                      item,
                    )
                : null,
          ),
      ],
    );
  }

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final design = AdaptiveDesign.of(context);
    final spacing = design.spacing;
    final theme = Theme.of(context);
    final strings = context.l10n;
    final colors = WorkspaceColors.of(context);

    final repository = ref.watch(
      workspaceRepositoryProvider,
    );

    final criteria = ref.watch(
      taskCriteriaProvider(task.id),
    );

    final description = task.value('description');

    final notes = description is String
        ? description.trim()
        : '';

    return Column(
      key: ValueKey('task-details-${task.id}'),
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Expanded(
              child: Semantics(
                header: true,
                child: Text(
                  task.title,
                  style: theme.textTheme.titleLarge?.copyWith(
                    fontWeight: FontWeight.w600,
                  ),
                ),
              ),
            ),
            SizedBox(width: spacing.xs),
            _actions(context, repository),
          ],
        ),

        SizedBox(height: spacing.sm),

        _statusControl(context, repository),

        SizedBox(height: spacing.lg),

        LayoutBuilder(
          builder: (context, constraints) {
            final due = _metadata(
              context,
              icon: Icons.calendar_today_outlined,
              label: strings.dueDate,
              value: _deadline(context),
            );

            final effort = _metadata(
              context,
              icon: Icons.schedule_rounded,
              label: strings.taskEditorEffort,
              value: _effort(context),
            );

            final textSize = MediaQuery.textScalerOf(context)
                .scale(design.typography.body);

            final stack = constraints.maxWidth <
                    AppSize.desktopInspector ||
                textSize > design.typography.bodyLarge;

            if (stack) {
              return Column(
                crossAxisAlignment:
                    CrossAxisAlignment.stretch,
                children: [
                  due,
                  SizedBox(height: spacing.md),
                  effort,
                ],
              );
            }

            return Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Expanded(child: due),
                SizedBox(width: spacing.md),
                Expanded(child: effort),
              ],
            );
          },
        ),

        SizedBox(height: spacing.md),

        _metadata(
          context,
          icon: Icons.layers_outlined,
          label: strings.project,
          value: data.projectName(task) ??
              strings.globalSearchNoProject,
        ),

        SizedBox(height: spacing.md),

        Divider(
          color: colors.separator,
          thickness: AppStroke.hairline,
        ),

        SizedBox(height: spacing.sm),

        Text(
          strings.planNotes,
          style: theme.textTheme.titleSmall?.copyWith(
            fontWeight: FontWeight.w600,
          ),
        ),

        SizedBox(height: spacing.xs),

        Text(
          notes.isEmpty
              ? strings.taskEditorNoNotes
              : notes,
          style: theme.textTheme.bodyMedium?.copyWith(
            color: notes.isEmpty
                ? theme.colorScheme.onSurfaceVariant
                : theme.colorScheme.onSurface,
          ),
        ),

        SizedBox(height: spacing.md),

        criteria.when(
          data: (items) => _criteria(
            context,
            ref,
            repository,
            items,
          ),
          loading: () => const LinearProgressIndicator(),
          error: (error, stack) {
            return Align(
              alignment: AlignmentDirectional.centerStart,
              child: TextButton.icon(
                key: const ValueKey(
                  'task-criteria-retry',
                ),
                onPressed: () {
                  ref.invalidate(
                    taskCriteriaProvider(task.id),
                  );
                },
                icon: const Icon(Icons.refresh_rounded),
                label: Text(strings.retry),
              ),
            );
          },
        ),

        SizedBox(height: spacing.md),
      ],
    );
  }
}

class _CriterionRow extends StatelessWidget {
  const _CriterionRow({
    super.key,
    required this.item,
    required this.onPressed,
  });

  final WorkspaceRecord item;
  final VoidCallback? onPressed;

  @override
  Widget build(BuildContext context) {
    final design = AdaptiveDesign.of(context);
    final theme = Theme.of(context);
    final spacing = design.spacing;
    final colors = WorkspaceColors.of(context);

    final completed = item.status == 'completed';
    final waived = item.status == 'waived';

    return Semantics(
      button: onPressed != null,
      checked: completed,
      enabled: onPressed != null,
      child: Material(
        color: Colors.transparent,
        child: InkWell(
          borderRadius: design.geometry.controlBorder,
          onTap: onPressed,
          child: ConstrainedBox(
            constraints: BoxConstraints(
              minHeight: design.geometry.touchTarget,
            ),
            child: Padding(
              padding: EdgeInsets.symmetric(
                vertical: spacing.xs,
              ),
              child: Row(
                children: [
                  Icon(
                    completed
                        ? Icons.check_box_rounded
                        : waived
                            ? Icons.indeterminate_check_box_outlined
                            : Icons.check_box_outline_blank_rounded,
                    size: design.icons.checkbox,
                    color: completed
                        ? colors.green
                        : theme.colorScheme.onSurfaceVariant,
                  ),
                  SizedBox(width: spacing.sm),
                  Expanded(
                    child: Text(
                      item.title,
                      style: theme.textTheme.bodyMedium?.copyWith(
                        decoration: completed
                            ? TextDecoration.lineThrough
                            : TextDecoration.none,
                        color: completed
                            ? theme.colorScheme.onSurfaceVariant
                            : theme.colorScheme.onSurface,
                      ),
                    ),
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}
