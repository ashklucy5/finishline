import 'package:flutter/material.dart';

import '../../../design_system/components/controls.dart';
import '../../../design_system/components/feedback.dart';
import '../../../design_system/layout/adaptive_layout.dart';
import '../../../design_system/surfaces/glass_surface.dart';
import '../../../design_system/tokens/colors.dart';
import '../../../design_system/tokens/geometry.dart';
import '../domain/planning_data.dart';

class PlanningPanel extends StatelessWidget {
  const PlanningPanel({
    super.key,
    required this.title,
    required this.children,
    this.action,
  });

  final String title;
  final List<Widget> children;
  final Widget? action;

  @override
  Widget build(BuildContext context) {
    return GlassSurface(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Wrap(
            spacing: AppSpace.md,
            runSpacing: AppSpace.sm,
            alignment: WrapAlignment.spaceBetween,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Text(title, style: Theme.of(context).textTheme.titleMedium),
              ?action,
            ],
          ),
          const SizedBox(height: AppSpace.md),
          for (var i = 0; i < children.length; i++) ...[
            if (i > 0) const SizedBox(height: AppSpace.md),
            children[i],
          ],
        ],
      ),
    );
  }
}

class PlanningMetric extends StatelessWidget {
  const PlanningMetric({super.key, required this.label, required this.value});

  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    return Semantics(
      container: true,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(label, style: theme.textTheme.bodySmall),
          const SizedBox(height: AppSpace.xxs),
          Text(value, style: theme.textTheme.titleLarge),
        ],
      ),
    );
  }
}

class PlanningMetrics extends StatelessWidget {
  const PlanningMetrics({super.key, required this.values});

  final Map<String, String> values;

  @override
  Widget build(BuildContext context) {
    return Wrap(
      spacing: AppSpace.xl,
      runSpacing: AppSpace.md,
      children: [
        for (final entry in values.entries)
          PlanningMetric(label: entry.key, value: entry.value),
      ],
    );
  }
}

class PlanningCapacity extends StatelessWidget {
  const PlanningCapacity({
    super.key,
    required this.day,
    required this.configured,
  });

  final PlanningMap day;
  final bool configured;

  @override
  Widget build(BuildContext context) {
    final working = day.number('working_ms');
    final calendarFree = day.number('available_ms');
    final unreserved = day.number('unreserved_ms');
    final future = day.number('future_unreserved_ms');

    final reserved = working - unreserved;

    final utilization = working == 0
        ? 0.0
        : (reserved / working).clamp(0.0, 1.0).toDouble();

    return PlanningPanel(
      title: 'Capacity',
      children: [
        if (!configured)
          const AppNotice(
            title: 'Availability not configured',
            message:
                'Add your working hours before generating a schedule. '
                'No available time is assumed.',
            icon: Icons.schedule_outlined,
          )
        else ...[
          PlanningMetrics(
            values: {
              'Working time': planningDuration(working),
              'Calendar-free': planningDuration(calendarFree),
              'Unreserved': planningDuration(unreserved),
              'Remaining today': planningDuration(future),
            },
          ),
          Semantics(
            label: 'Proportion of working time reserved',
            child: LinearProgressIndicator(
              value: utilization,
              borderRadius: AppRadius.controlBorder,
            ),
          ),
          Text(
            '${planningDuration(reserved)} occupied or reserved',
            style: Theme.of(context).textTheme.bodySmall,
          ),
          if (working == 0) const Text('No working hours apply to this date.'),
        ],
      ],
    );
  }
}

class PlanningDaySelector extends StatelessWidget {
  const PlanningDaySelector({
    super.key,
    required this.days,
    required this.selected,
    required this.onSelected,
  });

  final List<PlanningMap> days;
  final int selected;
  final ValueChanged<int>? onSelected;

  @override
  Widget build(BuildContext context) {
    return SingleChildScrollView(
      scrollDirection: Axis.horizontal,
      child: Row(
        children: [
          for (var index = 0; index < days.length; index++)
            Padding(
              padding: const EdgeInsets.only(right: AppSpace.xs),
              child: ChoiceChip(
                selected: index == selected,
                label: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(days[index].text('date')),
                    Text(
                      '${planningDuration(days[index].number('unreserved_ms'))} free',
                      style: Theme.of(context).textTheme.bodySmall,
                    ),
                  ],
                ),
                onSelected: onSelected == null
                    ? null
                    : (_) => onSelected!(index),
              ),
            ),
        ],
      ),
    );
  }
}

class PlanningEntryTile extends StatelessWidget {
  const PlanningEntryTile({
    super.key,
    required this.entry,
    required this.onEdit,
    required this.onArchive,
    required this.onResolve,
    required this.onPostpone,
  });

  final PlanningMap entry;
  final VoidCallback? onEdit;
  final VoidCallback? onArchive;
  final VoidCallback? onResolve;
  final VoidCallback? onPostpone;

  @override
  Widget build(BuildContext context) {
    final commitment = entry.flag('commitment');
    final overlap = entry.flag('overlap');
    final manual = entry.optionalText('source') == 'manual';

    final colors = AppColors.of(context);
    final text = Theme.of(context).textTheme;

    return GlassSurface(
      role: GlassRole.elevated,
      padding: AppSpace.content,
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Icon(
            commitment ? Icons.event_available_outlined : Icons.event_outlined,
            color: commitment ? colors.accent : colors.muted,
          ),

          const SizedBox(width: AppSpace.sm),

          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  planningIntervalLabel(entry.object('interval')),
                  style: text.labelLarge?.copyWith(color: colors.accent),
                ),

                const SizedBox(height: AppSpace.xxs),

                Text(entry.text('title'), style: text.titleMedium),

                const SizedBox(height: AppSpace.xs),

                Wrap(
                  spacing: AppSpace.xs,
                  runSpacing: AppSpace.xxs,
                  children: [
                    AppStatus(
                      label: commitment
                          ? 'Committed'
                          : planningBlockKinds[entry.text('kind')] ??
                                planningReason(entry.text('kind')),
                      tone: commitment ? StatusTone.active : StatusTone.neutral,
                    ),

                    if (overlap)
                      const AppStatus(
                        label: 'Overlapping reservation',
                        tone: StatusTone.warning,
                      ),
                  ],
                ),

                if (entry.optionalText('description') case final description?
                    when description.isNotEmpty) ...[
                  const SizedBox(height: AppSpace.xs),
                  Text(description, style: text.bodyMedium),
                ],
              ],
            ),
          ),

          if (manual || commitment)
            PopupMenuButton<_PlanningEntryAction>(
              tooltip: 'Reservation actions',
              onSelected: (action) {
                switch (action) {
                  case _PlanningEntryAction.edit:
                    onEdit?.call();
                  case _PlanningEntryAction.archive:
                    onArchive?.call();
                  case _PlanningEntryAction.postpone:
                    onPostpone?.call();
                  case _PlanningEntryAction.resolve:
                    onResolve?.call();
                }
              },
              itemBuilder: (_) => [
                if (manual)
                  PopupMenuItem(
                    value: _PlanningEntryAction.edit,
                    enabled: onEdit != null,
                    child: const Text('Edit'),
                  ),

                if (manual)
                  PopupMenuItem(
                    value: _PlanningEntryAction.archive,
                    enabled: onArchive != null,
                    child: const Text('Archive'),
                  ),

                if (commitment)
                  PopupMenuItem(
                    value: _PlanningEntryAction.postpone,
                    enabled: onPostpone != null,
                    child: const Text('Postpone'),
                  ),

                if (commitment)
                  PopupMenuItem(
                    value: _PlanningEntryAction.resolve,
                    enabled: onResolve != null,
                    child: const Text('Resolve'),
                  ),
              ],
            ),
        ],
      ),
    );
  }
}

enum _PlanningEntryAction { edit, archive, postpone, resolve }

class PlanningRuleTile extends StatelessWidget {
  const PlanningRuleTile({
    super.key,
    required this.rule,
    required this.onEdit,
    required this.onArchive,
  });

  final PlanningMap rule;
  final VoidCallback? onEdit;
  final VoidCallback? onArchive;

  @override
  Widget build(BuildContext context) {
    final weekday = rule.number('weekday');

    return GlassSurface(
      role: GlassRole.elevated,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            planningWeekdays[weekday],
            style: Theme.of(context).textTheme.titleSmall,
          ),

          const SizedBox(height: AppSpace.xs),

          Text('${rule.text('start_time')} – ${rule.text('end_time')}'),

          Text(
            rule.text('timezone'),
            style: Theme.of(context).textTheme.bodySmall,
          ),

          Text(
            '${rule.text('effective_from')} → '
            '${rule.optionalText('effective_until') ?? 'Ongoing'}',
          ),

          const SizedBox(height: AppSpace.sm),

          Wrap(
            spacing: AppSpace.xs,
            children: [
              AppIconButton(
                icon: Icons.edit_outlined,
                label: 'Edit working hours',
                onPressed: onEdit,
              ),

              AppIconButton(
                icon: Icons.archive_outlined,
                label: 'Archive working hours',
                onPressed: onArchive,
              ),
            ],
          ),
        ],
      ),
    );
  }
}

class PlanningPagedList extends StatefulWidget {
  const PlanningPagedList({
    super.key,
    required this.count,
    required this.itemBuilder,
  });

  final int count;
  final IndexedWidgetBuilder itemBuilder;

  @override
  State<PlanningPagedList> createState() => _PlanningPagedListState();
}

class _PlanningPagedListState extends State<PlanningPagedList> {
  static const _pageSize = 20;

  int _visible = _pageSize;

  @override
  Widget build(BuildContext context) {
    final count = widget.count < _visible ? widget.count : _visible;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (var index = 0; index < count; index++) ...[
          if (index > 0) const SizedBox(height: AppSpace.sm),

          widget.itemBuilder(context, index),
        ],

        if (count < widget.count) ...[
          const SizedBox(height: AppSpace.md),

          AppButton(
            label: 'Show more ($count of ${widget.count})',
            variant: AppButtonVariant.secondary,
            onPressed: () => setState(() {
              _visible += _pageSize;
            }),
          ),
        ],
      ],
    );
  }
}

class PlanningSnapshotView extends StatelessWidget {
  const PlanningSnapshotView({
    super.key,
    required this.snapshot,
    this.onCommit,
    this.onMissed,
  });

  final PlanningMap snapshot;

  final ValueChanged<PlanningMap>? onCommit;
  final ValueChanged<PlanningMap>? onMissed;

  @override
  Widget build(BuildContext context) {
    final feasibility = snapshot.object('feasibility');
    final decisions = snapshot.rows('decisions');
    final findings = feasibility.rows('findings');

    final unscheduled = feasibility.number('unscheduled');

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        PlanningPanel(
          title: 'Feasibility',
          children: [
            AppStatus(
              label: unscheduled > 0
                  ? 'Unscheduled work remains'
                  : 'No unscheduled eligible work reported',
              tone: unscheduled > 0 ? StatusTone.warning : StatusTone.neutral,
            ),

            Text(planningIntervalLabel(snapshot.object('horizon'))),

            PlanningMetrics(
              values: {
                'Allocated work': planningDuration(
                  feasibility.number('work_ms'),
                ),
                'Free capacity': planningDuration(
                  feasibility.number('available_ms'),
                ),
                'Preparation': planningDuration(
                  feasibility.number('preparation_ms'),
                ),
                'Recovery': planningDuration(feasibility.number('recovery_ms')),
                'Remaining': planningDuration(
                  feasibility.number('remaining_ms'),
                ),
                'Scheduled': '${feasibility.number('scheduled')}',
                'Unscheduled': '$unscheduled',
                'Excluded': '${feasibility.number('excluded')}',
                'Zero duration': '${feasibility.number('zero_duration')}',
              },
            ),

            Text(
              'Graph revision ${snapshot.number('graph_revision')} · '
              '${snapshot.text('algorithm_version')}',
              style: Theme.of(context).textTheme.bodySmall,
            ),
          ],
        ),

        const SizedBox(height: AppSpace.md),

        PlanningPanel(
          title: 'Task allocations',
          children: [
            if (decisions.isEmpty)
              const Text('No task allocations in this schedule.')
            else
              PlanningPagedList(
                key: ObjectKey(snapshot),
                count: decisions.length,
                itemBuilder: (context, index) {
                  final decision = decisions[index];

                  final block = decision.optionalObject('block');
                  final preparation = decision.optionalObject('preparation');
                  final recovery = decision.optionalObject('recovery');

                  final now = DateTime.now().toUtc();

                  final futureBlock =
                      block != null &&
                      DateTime.parse(block.text('start')).isAfter(now);

                  final elapsedBlock =
                      block != null &&
                      !DateTime.parse(block.text('end')).isAfter(now);

                  return GlassSurface(
                    role: GlassRole.elevated,
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          decision.text('title'),
                          style: Theme.of(context).textTheme.titleSmall,
                        ),

                        const SizedBox(height: AppSpace.xs),

                        AppStatus(
                          label: planningReason(decision.text('reason')),
                          tone: block == null
                              ? StatusTone.neutral
                              : StatusTone.active,
                        ),

                        const SizedBox(height: AppSpace.sm),

                        Text(planningIntervalLabel(block)),

                        if (preparation != null)
                          Text(
                            'Preparation: ${planningIntervalLabel(preparation)}',
                          ),

                        if (recovery != null)
                          Text('Recovery: ${planningIntervalLabel(recovery)}'),

                        if (decision.optionalText('effective_deadline')
                            case final deadline?)
                          Text('Deadline: $deadline'),

                        if (futureBlock && onCommit != null) ...[
                          const SizedBox(height: AppSpace.sm),

                          AppButton(
                            label: 'Confirm commitment',
                            icon: Icons.event_available_outlined,
                            onPressed: () => onCommit!(decision),
                          ),
                        ],

                        if (elapsedBlock && onMissed != null) ...[
                          const SizedBox(height: AppSpace.sm),

                          AppButton(
                            label: 'Review missed work',
                            variant: AppButtonVariant.secondary,
                            onPressed: () => onMissed!(decision),
                          ),
                        ],
                      ],
                    ),
                  );
                },
              ),
          ],
        ),

        if (findings.isNotEmpty) ...[
          const SizedBox(height: AppSpace.md),

          PlanningPanel(
            title: 'Findings and alternatives',
            children: [
              PlanningPagedList(
                count: findings.length,
                itemBuilder: (context, index) {
                  final finding = findings[index];

                  return GlassSurface(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          finding.text('title'),
                          style: Theme.of(context).textTheme.titleSmall,
                        ),

                        const SizedBox(height: AppSpace.xs),

                        Text(planningReason(finding.text('reason'))),

                        Text(finding.text('detail')),

                        const SizedBox(height: AppSpace.sm),

                        Text(finding.text('suggestion')),
                      ],
                    ),
                  );
                },
              ),
            ],
          ),
        ],
      ],
    );
  }
}

class PlanningComparisonView extends StatelessWidget {
  const PlanningComparisonView({super.key, required this.comparison});

  final PlanningMap comparison;

  Widget _record(BuildContext context, String heading, PlanningMap? value) {
    return GlassSurface(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(heading, style: Theme.of(context).textTheme.labelMedium),

          const SizedBox(height: AppSpace.xs),

          if (value == null)
            const Text('Task not present')
          else ...[
            Text(planningReason(value.text('state'))),

            Text(planningIntervalLabel(value.optionalObject('block'))),

            Text(planningReason(value.text('reason'))),

            if (value.optionalObject('preparation') case final preparation?)
              Text('Preparation: ${planningIntervalLabel(preparation)}'),

            if (value.optionalObject('recovery') case final recovery?)
              Text('Recovery: ${planningIntervalLabel(recovery)}'),
          ],
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final before = comparison.object('before');
    final after = comparison.object('after');
    final delta = comparison.object('delta');
    final changes = comparison.rows('changes');

    return PlanningPanel(
      title: 'Plan comparison',
      children: [
        Text(
          'Version ${comparison.number('baseline')} → '
          '${comparison.number('target')}',
        ),

        PlanningMetrics(
          values: {
            'Before': planningDuration(before.number('work_ms')),
            'After': planningDuration(after.number('work_ms')),
            'Work difference': planningDuration(delta.number('work_ms')),
            'Changed tasks': '${changes.length}',
            'Previously unscheduled': '${before.number('unscheduled')}',
            'Now unscheduled': '${after.number('unscheduled')}',
          },
        ),

        if (changes.isEmpty)
          const Text('No task-level allocation differences.')
        else
          PlanningPagedList(
            key: ObjectKey(comparison),
            count: changes.length,
            itemBuilder: (context, index) {
              final change = changes[index];

              final previous = change.optionalObject('before');
              final proposed = change.optionalObject('after');

              return GlassSurface(
                role: GlassRole.elevated,
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Text(
                      proposed?.text('title') ??
                          previous?.text('title') ??
                          change.text('task_id'),
                      style: Theme.of(context).textTheme.titleSmall,
                    ),

                    const SizedBox(height: AppSpace.sm),

                    AdaptiveLayout(
                      builder: (context, windowClass) {
                        final old = _record(context, 'Before', previous);

                        final next = _record(context, 'After', proposed);

                        if (windowClass == WindowClass.compact) {
                          return Column(
                            crossAxisAlignment: CrossAxisAlignment.stretch,
                            children: [
                              old,
                              const SizedBox(height: AppSpace.sm),
                              next,
                            ],
                          );
                        }

                        return Row(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Expanded(child: old),
                            const SizedBox(width: AppSpace.md),
                            Expanded(child: next),
                          ],
                        );
                      },
                    ),

                    if (change['start_delta_ms'] case final int value) ...[
                      const SizedBox(height: AppSpace.sm),
                      Text('Start difference: ${planningDuration(value)}'),
                    ],
                  ],
                ),
              );
            },
          ),
      ],
    );
  }
}
