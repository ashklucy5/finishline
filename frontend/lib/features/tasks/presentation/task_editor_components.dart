import 'package:flutter/material.dart';

import '../../../design_system/adaptive/adaptive_design.dart';
import '../../../design_system/localization/localization_extension.dart';
import '../../../design_system/surfaces/glass_surface.dart';
import '../../../design_system/tokens/geometry.dart';
import '../../../design_system/tokens/workspace_colors.dart';

class TaskEditorSection extends StatelessWidget {
  const TaskEditorSection({
    super.key,
    required this.icon,
    required this.title,
    required this.children,
    this.description,
  });

  final IconData icon;
  final String title;
  final String? description;
  final List<Widget> children;

  @override
  Widget build(BuildContext context) {
    final design = AdaptiveDesign.of(context);
    final theme = Theme.of(context);
    final spacing = design.spacing;
    final colors = WorkspaceColors.of(context);

    return GlassSurface(
      role: GlassRole.surface,
      padding: spacing.content,
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              Icon(
                icon,
                size: design.icons.normal,
                color: colors.green,
              ),
              SizedBox(width: spacing.xs),
              Expanded(
                child: Text(
                  title,
                  style: theme.textTheme.titleSmall?.copyWith(
                    fontWeight: FontWeight.w600,
                  ),
                ),
              ),
            ],
          ),
          if (description != null) ...[
            SizedBox(height: spacing.xxs),
            Text(
              description!,
              style: theme.textTheme.bodySmall?.copyWith(
                color: theme.colorScheme.onSurfaceVariant,
              ),
            ),
          ],
          SizedBox(height: spacing.md),
          for (var index = 0;
              index < children.length;
              index++) ...[
            if (index > 0)
              SizedBox(height: spacing.sm),
            children[index],
          ],
        ],
      ),
    );
  }
}

class TaskEditorPair extends StatelessWidget {
  const TaskEditorPair({
    super.key,
    required this.first,
    required this.second,
  });

  final Widget first;
  final Widget second;

  @override
  Widget build(BuildContext context) {
    final design = AdaptiveDesign.of(context);
    final spacing = design.spacing;

    return LayoutBuilder(
      builder: (context, constraints) {
        final textSize = MediaQuery.textScalerOf(context)
            .scale(design.typography.body);

        final minimum =
            AppSize.preferenceWidth +
            (textSize - design.typography.body)
                .clamp(0.0, double.infinity);

        final horizontal =
            constraints.maxWidth >= minimum * 2 + spacing.md &&
            textSize <= design.typography.bodyLarge;

        if (!horizontal) {
          return Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              first,
              SizedBox(height: spacing.sm),
              second,
            ],
          );
        }

        return Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Expanded(child: first),
            SizedBox(width: spacing.md),
            Expanded(child: second),
          ],
        );
      },
    );
  }
}

class TaskPrioritySelector extends StatelessWidget {
  const TaskPrioritySelector({
    super.key,
    required this.value,
    required this.onChanged,
  });

  final int value;
  final ValueChanged<int>? onChanged;

  @override
  Widget build(BuildContext context) {
    final design = AdaptiveDesign.of(context);
    final spacing = design.spacing;
    final colors = WorkspaceColors.of(context);
    final theme = Theme.of(context);
    final strings = context.l10n;

    final labels = <int, String>{
      1: strings.taskEditorPriorityLowest,
      2: strings.taskEditorPriorityLow,
      3: strings.taskEditorPriorityNormal,
      4: strings.taskEditorPriorityHigh,
      5: strings.taskEditorPriorityHighest,
    };

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Wrap(
          alignment: WrapAlignment.spaceBetween,
          crossAxisAlignment: WrapCrossAlignment.center,
          spacing: spacing.xs,
          runSpacing: spacing.xxs,
          children: [
            Text(
              strings.taskEditorPriority,
              style: theme.textTheme.labelLarge,
            ),
            Text(
              labels[value] ?? strings.unknown,
              style: theme.textTheme.bodySmall?.copyWith(
                color: colors.green,
                fontWeight: FontWeight.w500,
              ),
            ),
          ],
        ),
        SizedBox(height: spacing.xs),
        Wrap(
          spacing: spacing.xs,
          runSpacing: spacing.xs,
          children: [
            for (final entry in labels.entries)
              Semantics(
                selected: entry.key == value,
                button: true,
                label: entry.value,
                child: Tooltip(
                  message: entry.value,
                  child: Material(
                    color: entry.key == value
                        ? colors.greenSoft
                        : Colors.transparent,
                    shape: RoundedRectangleBorder(
                      borderRadius:
                          design.geometry.controlBorder,
                      side: BorderSide(
                        color: entry.key == value
                            ? colors.green
                            : colors.navigationEdge,
                        width: AppStroke.normal,
                      ),
                    ),
                    child: InkWell(
                      key: ValueKey(
                        'task-priority-${entry.key}',
                      ),
                      borderRadius:
                          design.geometry.controlBorder,
                      onTap: onChanged == null
                          ? null
                          : () => onChanged!(entry.key),
                      child: ConstrainedBox(
                        constraints: BoxConstraints(
                          minWidth:
                              design.geometry.touchTarget,
                          minHeight:
                              design.geometry.touchTarget,
                        ),
                        child: Padding(
                          padding: spacing.control,
                          child: Text(
                            MaterialLocalizations.of(context)
                                .formatDecimal(entry.key),
                            textAlign: TextAlign.center,
                            style: theme.textTheme.bodyMedium
                                ?.copyWith(
                              color: entry.key == value
                                  ? colors.green
                                  : theme.colorScheme.onSurface,
                              fontWeight: entry.key == value
                                  ? FontWeight.w600
                                  : FontWeight.w400,
                            ),
                          ),
                        ),
                      ),
                    ),
                  ),
                ),
              ),
          ],
        ),
      ],
    );
  }
}

class TaskEditorExpansion extends StatelessWidget {
  const TaskEditorExpansion({
    super.key,
    required this.title,
    required this.icon,
    required this.children,
    this.description,
    this.initiallyExpanded = false,
  });

  final String title;
  final IconData icon;
  final String? description;
  final bool initiallyExpanded;
  final List<Widget> children;

  @override
  Widget build(BuildContext context) {
    final design = AdaptiveDesign.of(context);
    final theme = Theme.of(context);
    final spacing = design.spacing;

    return GlassSurface(
      role: GlassRole.surface,
      padding: EdgeInsets.zero,
      child: ExpansionTile(
        maintainState: true,
        initiallyExpanded: initiallyExpanded,
        tilePadding: spacing.content,
        childrenPadding: EdgeInsetsDirectional.only(
          start: spacing.md,
          end: spacing.md,
          bottom: spacing.md,
        ),
        shape: const Border(),
        collapsedShape: const Border(),
        leading: Icon(
          icon,
          size: design.icons.normal,
        ),
        title: Text(
          title,
          style: theme.textTheme.titleSmall,
        ),
        subtitle: description == null
            ? null
            : Text(
                description!,
                style: theme.textTheme.bodySmall,
              ),
        children: [
          for (var index = 0;
              index < children.length;
              index++) ...[
            if (index > 0)
              SizedBox(height: spacing.sm),
            children[index],
          ],
        ],
      ),
    );
  }
}

class TaskEditorActions extends StatelessWidget {
  const TaskEditorActions({
    super.key,
    required this.editing,
    required this.busy,
    required this.onCancel,
    required this.onSave,
  });

  final bool editing;
  final bool busy;
  final VoidCallback onCancel;
  final VoidCallback onSave;

  @override
  Widget build(BuildContext context) {
    final design = AdaptiveDesign.of(context);
    final spacing = design.spacing;
    final strings = context.l10n;

    if (busy) {
      return Semantics(
        liveRegion: true,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            const LinearProgressIndicator(),
            SizedBox(height: spacing.xs),
            Text(
              strings.taskEditorSaving,
              textAlign: TextAlign.center,
            ),
          ],
        ),
      );
    }

    return Wrap(
      alignment: WrapAlignment.end,
      spacing: spacing.sm,
      runSpacing: spacing.xs,
      children: [
        OutlinedButton(
          key: const ValueKey('task-editor-cancel'),
          onPressed: onCancel,
          child: Text(strings.cancel),
        ),
        FilledButton.icon(
          key: const ValueKey('task-editor-save'),
          onPressed: onSave,
          icon: Icon(
            editing
                ? Icons.check_rounded
                : Icons.add_rounded,
          ),
          label: Text(
            editing ? strings.save : strings.createTask,
          ),
        ),
      ],
    );
  }
}
