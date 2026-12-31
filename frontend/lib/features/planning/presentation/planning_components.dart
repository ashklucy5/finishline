import 'package:finishline/design_system/localization/deep_localization.dart';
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
      title: context.l10n.deepCapacity,
      children: [
        if (!configured)
          AppNotice(
            title: context.l10n.deepAvailabilityNotConfigured,
            message:
                context.l10n.deepAddYourWorkingHoursBeforeGenerating,
            icon: Icons.schedule_outlined,
          )
        else ...[
          PlanningMetrics(
            values: {
              context.l10n.deepWorkingTime: context.l10n.deepDuration(working),
              context.l10n.deepCalendarFree: context.l10n.deepDuration(calendarFree),
              context.l10n.deepUnreserved: context.l10n.deepDuration(unreserved),
              context.l10n.deepRemainingToday: context.l10n.deepDuration(future),
            },
          ),
          Semantics(
            label: context.l10n.deepProportionOfWorkingTimeReserved,
            child: LinearProgressIndicator(
              value: utilization,
              borderRadius: AppRadius.controlBorder,
            ),
          ),
          Text(
            context.l10n.deepReservedTime(displayValue(context.l10n.deepDuration(reserved))),
            style: Theme.of(context).textTheme.bodySmall,
          ),
          if (working == 0) Text(context.l10n.deepNoWorkingHoursApplyToThis),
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
                    Text(context.l10n.calendarDisplay(days[index].text('date'))),
                    Text(
                      context.l10n.deepFreeTime(displayValue(context.l10n.deepDuration(days[index].number('unreserved_ms')))),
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
                  context.l10n.planningIntervalText(entry.object('interval')),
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
                          ? context.l10n.deepCommitted
                          : context.l10n.deepBlock(entry.text('kind')),
                      tone: commitment ? StatusTone.active : StatusTone.neutral,
                    ),

                    if (overlap)
                      AppStatus(
                        label: context.l10n.deepOverlappingReservation,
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
              tooltip: context.l10n.deepReservationActions,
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
                    child: Text(context.l10n.deepEdit),
                  ),

                if (manual)
                  PopupMenuItem(
                    value: _PlanningEntryAction.archive,
                    enabled: onArchive != null,
                    child: Text(context.l10n.deepArchive),
                  ),

                if (commitment)
                  PopupMenuItem(
                    value: _PlanningEntryAction.postpone,
                    enabled: onPostpone != null,
                    child: Text(context.l10n.deepPostpone),
                  ),

                if (commitment)
                  PopupMenuItem(
                    value: _PlanningEntryAction.resolve,
                    enabled: onResolve != null,
                    child: Text(context.l10n.deepResolve),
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
            context.l10n.deepTerm(planningWeekdays[weekday]),
            style: Theme.of(context).textTheme.titleSmall,
          ),

          const SizedBox(height: AppSpace.xs),

          Text('${rule.text('start_time')} – ${rule.text('end_time')}'),

          Text(
            rule.text('timezone'),
            style: Theme.of(context).textTheme.bodySmall,
          ),

          Text(
            context.l10n.deepEffectiveDates(context.l10n.calendarDisplay(rule.text('effective_from')), context.l10n.calendarDisplay(rule.optionalText('effective_until') ?? context.l10n.deepOngoing)),
          ),

          const SizedBox(height: AppSpace.sm),

          Wrap(
            spacing: AppSpace.xs,
            children: [
              AppIconButton(
                icon: Icons.edit_outlined,
                label: context.l10n.deepEditWorkingHours,
                onPressed: onEdit,
              ),

              AppIconButton(
                icon: Icons.archive_outlined,
                label: context.l10n.deepArchiveWorkingHours2,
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
            label: context.l10n.deepShowMoreCount(displayValue(count), displayValue(widget.count)),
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
          title: context.l10n.deepFeasibility,
          children: [
            AppStatus(
              label: unscheduled > 0
                  ? context.l10n.deepUnscheduledWorkRemains
                  : context.l10n.deepNoUnscheduledEligibleWorkReported,
              tone: unscheduled > 0 ? StatusTone.warning : StatusTone.neutral,
            ),

            Text(context.l10n.planningIntervalText(snapshot.object('horizon'))),

            PlanningMetrics(
              values: {
                context.l10n.deepAllocatedWork: context.l10n.deepDuration(
                  feasibility.number('work_ms'),
                ),
                context.l10n.deepFreeCapacity: context.l10n.deepDuration(
                  feasibility.number('available_ms'),
                ),
                context.l10n.deepPreparation: context.l10n.deepDuration(
                  feasibility.number('preparation_ms'),
                ),
                context.l10n.deepRecovery: context.l10n.deepDuration(feasibility.number('recovery_ms')),
                context.l10n.deepRemaining: context.l10n.deepDuration(
                  feasibility.number('remaining_ms'),
                ),
                context.l10n.deepScheduled: '${feasibility.number('scheduled')}',
                context.l10n.deepUnscheduled: '$unscheduled',
                context.l10n.deepExcluded: '${feasibility.number('excluded')}',
                context.l10n.deepZeroDuration: '${feasibility.number('zero_duration')}',
              },
            ),

            Text(
              context.l10n.deepGraphVersion(displayValue(snapshot.number('graph_revision')), displayValue(snapshot.text('algorithm_version'))),
              style: Theme.of(context).textTheme.bodySmall,
            ),
          ],
        ),

        const SizedBox(height: AppSpace.md),

        PlanningPanel(
          title: context.l10n.deepTaskAllocations,
          children: [
            if (decisions.isEmpty)
              Text(context.l10n.deepNoTaskAllocationsInThisSchedule)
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
                          label: context.l10n.planningReasonText(decision.text('reason')),
                          tone: block == null
                              ? StatusTone.neutral
                              : StatusTone.active,
                        ),

                        const SizedBox(height: AppSpace.sm),

                        Text(context.l10n.planningIntervalText(block)),

                        if (preparation != null)
                          Text(
                            context.l10n.deepPreparationInterval(displayValue(context.l10n.planningIntervalText(preparation))),
                          ),

                        if (recovery != null)
                          Text(context.l10n.deepRecoveryInterval(displayValue(context.l10n.planningIntervalText(recovery)))),

                        if (decision.optionalText('effective_deadline')
                            case final deadline?)
                          Text(context.l10n.deepDeadlineLabel(displayValue(deadline))),

                        if (futureBlock && onCommit != null) ...[
                          const SizedBox(height: AppSpace.sm),

                          AppButton(
                            label: context.l10n.deepConfirmCommitment,
                            icon: Icons.event_available_outlined,
                            onPressed: () => onCommit!(decision),
                          ),
                        ],

                        if (elapsedBlock && onMissed != null) ...[
                          const SizedBox(height: AppSpace.sm),

                          AppButton(
                            label: context.l10n.deepReviewMissedWork,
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
            title: context.l10n.deepFindingsAndAlternatives,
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

                        Text(context.l10n.planningReasonText(finding.text('reason'))),

                        Text(context.l10n.deepTerm(finding.text('detail'))),

                        const SizedBox(height: AppSpace.sm),

                        Text(context.l10n.deepTerm(finding.text('suggestion'))),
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
            Text(context.l10n.deepTaskNotPresent)
          else ...[
            Text(context.l10n.planningReasonText(value.text('state'))),

            Text(context.l10n.planningIntervalText(value.optionalObject('block'))),

            Text(context.l10n.planningReasonText(value.text('reason'))),

            if (value.optionalObject('preparation') case final preparation?)
              Text(context.l10n.deepPreparationInterval(displayValue(context.l10n.planningIntervalText(preparation)))),

            if (value.optionalObject('recovery') case final recovery?)
              Text(context.l10n.deepRecoveryInterval(displayValue(context.l10n.planningIntervalText(recovery)))),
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
      title: context.l10n.deepPlanComparison,
      children: [
        Text(
          context.l10n.deepVersionComparison(displayValue(comparison.number('baseline')), displayValue(comparison.number('target'))),
        ),

        PlanningMetrics(
          values: {
            context.l10n.deepBefore: context.l10n.deepDuration(before.number('work_ms')),
            context.l10n.deepAfter: context.l10n.deepDuration(after.number('work_ms')),
            context.l10n.deepWorkDifference: context.l10n.deepDuration(delta.number('work_ms')),
            context.l10n.deepChangedTasks: '${changes.length}',
            context.l10n.deepPreviouslyUnscheduled: '${before.number('unscheduled')}',
            context.l10n.deepNowUnscheduled: '${after.number('unscheduled')}',
          },
        ),

        if (changes.isEmpty)
          Text(context.l10n.deepNoTaskLevelAllocationDifferences)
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
                        final old = _record(context, context.l10n.deepBefore, previous);

                        final next = _record(context, context.l10n.deepAfter, proposed);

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
                      Text(context.l10n.deepStartDifference(displayValue(context.l10n.deepDuration(value)))),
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
