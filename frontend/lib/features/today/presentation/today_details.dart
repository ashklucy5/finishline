import 'package:flutter/material.dart';

import '../../../design_system/components/controls.dart';
import '../../../design_system/components/feedback.dart';
import '../../../design_system/components/overlays.dart';
import '../../../design_system/tokens/geometry.dart';
import '../application/today_repository.dart';
import '../domain/today_snapshot.dart';
import 'today_components.dart';

abstract final class TodayDetails {
  static Future<void> _show(BuildContext context, Widget child) async {
    final window = WindowClass.resolve(MediaQuery.sizeOf(context).width);

    if (window.supportsInspector) {
      await AppOverlays.dialog<void>(context: context, child: child);
    } else {
      await AppOverlays.sheet<void>(context: context, child: child);
    }
  }

  static Future<void> task(
    BuildContext context,
    TodayRepository repository,
    String taskId,
  ) {
    return _show(
      context,
      _EvidenceLoader<TodayEvidence>(
        title: 'Task details',
        load: () => repository.task(taskId),
        builder: (context, task) {
          final estimate = task.object('estimate');
          final deadline = task.object('deadline');

          return Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                task.requireText('title'),
                style: Theme.of(context).textTheme.headlineSmall,
              ),
              const SizedBox(height: AppSpace.sm),
              AppStatus(
                label: todayLabel(task.text('status')),
                tone: StatusTone.neutral,
              ),
              const SizedBox(height: AppSpace.md),
              TodayFacts(
                values: [
                  (
                    label: 'Stored priority',
                    value: 'P${task.integer('priority') ?? '?'}',
                  ),
                  (
                    label: 'Likely estimate',
                    value: todayMinutes(estimate?.count('likely_minutes')),
                  ),
                  (
                    label: 'Minimum estimate',
                    value: todayMinutes(estimate?.count('minimum_minutes')),
                  ),
                  (
                    label: 'Maximum estimate',
                    value: todayMinutes(estimate?.count('maximum_minutes')),
                  ),
                ],
              ),
              const SizedBox(height: AppSpace.md),
              if (task.text('description') != null) ...[
                Text(task.requireText('description')),
                const SizedBox(height: AppSpace.md),
              ],
              if (deadline != null) ...[
                Text('Deadline', style: Theme.of(context).textTheme.titleSmall),
                const SizedBox(height: AppSpace.xs),
                TodayMuted(todayLabel(deadline.text('kind'))),
                TodayMuted(
                  deadline.text('due_date') ??
                      todayTimestamp(
                        context,
                        deadline.instant('due_at') ??
                            deadline.instant('flexible_until'),
                      ),
                ),
                const SizedBox(height: AppSpace.md),
              ],
              TodayMuted('Task revision ${task.requireCount('revision')}'),
              const TodayMuted(
                'Stored estimates are not necessarily remaining effort.',
              ),
            ],
          );
        },
      ),
    );
  }

  static Future<void> project(
    BuildContext context,
    TodayRepository repository,
    TodayProject summary,
  ) {
    return _show(
      context,
      _EvidenceLoader<TodayProjectDetails>(
        title: 'Project evidence',
        load: () => repository.project(summary.id),
        builder: (context, details) {
          final revision = details.graph.requireCount('graph_revision');

          final suggested = details.suggestion;

          return Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                details.project.requireText('title'),
                style: Theme.of(context).textTheme.headlineSmall,
              ),
              const SizedBox(height: AppSpace.xs),
              TodayMuted('Current graph revision $revision'),
              if (revision != summary.graphRevision) ...[
                const SizedBox(height: AppSpace.sm),
                const AppStatus(
                  label: 'Portfolio evidence has changed',
                  tone: StatusTone.warning,
                ),
                const TodayMuted(
                  'Refresh Today to update the portfolio assessment.',
                ),
              ],
              const SizedBox(height: AppSpace.md),
              if (suggested != null) ...[
                Text(
                  'Task-level recommendation',
                  style: Theme.of(context).textTheme.titleMedium,
                ),
                const SizedBox(height: AppSpace.xs),
                Text(
                  suggested.text('instruction') ?? 'Review the suggested task.',
                ),
                for (final reason in suggested.strings('reasons'))
                  TodayMuted(reason),
                if (suggested.flag('finish_pending') == true)
                  const TodayMuted('Completion prerequisites remain pending.'),
                const SizedBox(height: AppSpace.sm),
                AppButton(
                  label: 'Review task',
                  icon: Icons.task_alt,
                  onPressed: suggested.text('task_id') == null
                      ? null
                      : () => task(
                          context,
                          repository,
                          suggested.requireText('task_id'),
                        ),
                ),
              ] else
                const TodayMuted('No task-level recommendation is available.'),
              const SizedBox(height: AppSpace.md),
              const Divider(),
              Text(
                'Eligible and ranked tasks',
                style: Theme.of(context).textTheme.titleMedium,
              ),
              const SizedBox(height: AppSpace.xs),
              const TodayMuted(
                'Native ranking order. Eligibility is not a guarantee '
                'that every external prerequisite is satisfied.',
              ),
              if (details.ranked.isEmpty)
                const TodayMuted('No eligible tasks found.'),
              for (final ranked in details.ranked.take(
                TodayPolicy.inspectorRows,
              )) ...[
                TodayLink(
                  title: details.taskTitle(ranked.requireText('task_id')),
                  subtitle: ranked.text('policy_version'),
                  onPressed: () =>
                      task(context, repository, ranked.requireText('task_id')),
                ),
                for (final reason in ranked.records('reasons'))
                  TodayMuted(
                    reason.flag('known') == true
                        ? '${reason.text('code') ?? 'Evidence'}: '
                              '${reason.text('evidence') ?? 'Known'}'
                        : '${todayLabel(reason.text('factor'))}: unknown',
                  ),
                const Divider(),
              ],
              if (details.ranked.length > TodayPolicy.inspectorRows)
                TodayMuted(
                  'Showing ${TodayPolicy.inspectorRows} of '
                  '${details.ranked.length} ranked tasks.',
                ),
              const SizedBox(height: AppSpace.md),
              Text(
                'Excluded tasks and reasons',
                style: Theme.of(context).textTheme.titleMedium,
              ),
              if (details.excluded.isEmpty)
                const TodayMuted('No excluded tasks reported.'),
              for (final excluded in details.excluded.take(
                TodayPolicy.inspectorRows,
              ))
                TodayLink(
                  title: excluded.requireText('title'),
                  subtitle: excluded.strings('codes').join(' · '),
                  onPressed: () => task(
                    context,
                    repository,
                    excluded.requireText('task_id'),
                  ),
                ),
              if (details.excluded.length > TodayPolicy.inspectorRows)
                TodayMuted(
                  'Showing ${TodayPolicy.inspectorRows} of '
                  '${details.excluded.length} excluded tasks.',
                ),
              const SizedBox(height: AppSpace.md),
              Text(
                'Portfolio findings',
                style: Theme.of(context).textTheme.titleMedium,
              ),
              const SizedBox(height: AppSpace.xs),
              TodayMuted(
                'From dashboard graph revision ${summary.graphRevision}.',
              ),
              if (summary.findings.isEmpty)
                const TodayMuted('No findings reported in the snapshot.'),
              for (final finding in summary.findings)
                TodayFinding(finding: finding, showCode: true),
              if (summary.evidence.requireCount('omitted_findings') > 0)
                TodayMuted(
                  '${summary.evidence.requireCount('omitted_findings')} '
                  'additional findings omitted by the engine.',
                ),
              const SizedBox(height: AppSpace.md),
              AppButton(
                label: 'Preview schedule',
                icon: Icons.calendar_month_outlined,
                variant: AppButtonVariant.secondary,
                onPressed: repository.supports('schedule.preview')
                    ? () => schedule(context, repository, summary.id)
                    : null,
              ),
            ],
          );
        },
      ),
    );
  }

  static Future<void> schedule(
    BuildContext context,
    TodayRepository repository,
    String projectId,
  ) {
    return _show(
      context,
      _EvidenceLoader<TodaySchedule>(
        title: 'Schedule preview',
        load: () => repository.schedule(projectId),
        builder: (context, preview) {
          final feasibility = preview.feasibility;

          return Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              const AppStatus(
                label: 'Read-only preview',
                tone: StatusTone.neutral,
              ),
              const SizedBox(height: AppSpace.sm),
              TodayMuted('Project timezone: ${preview.timezone}'),
              TodayMuted('From ${todayTimestamp(context, preview.start)}'),
              TodayMuted('Until ${todayTimestamp(context, preview.end)}'),
              const TodayMuted('Displayed times use your device timezone.'),
              const SizedBox(height: AppSpace.md),
              TodayFacts(
                values: [
                  (
                    label: 'Available time',
                    value: todayDurationMillis(
                      feasibility.count('available_ms'),
                    ),
                  ),
                  (
                    label: 'Planned work',
                    value: todayDurationMillis(feasibility.count('work_ms')),
                  ),
                  (
                    label: 'Scheduled tasks',
                    value: '${feasibility.requireCount('scheduled')}',
                  ),
                  (
                    label: 'Unscheduled tasks',
                    value: '${feasibility.requireCount('unscheduled')}',
                  ),
                  (
                    label: 'Excluded tasks',
                    value: '${feasibility.requireCount('excluded')}',
                  ),
                  (
                    label: 'Remaining capacity',
                    value: todayDurationMillis(
                      feasibility.count('remaining_ms'),
                    ),
                  ),
                ],
              ),
              const SizedBox(height: AppSpace.md),
              const TodayMuted(
                'This is a candidate allocation, not a committed plan. '
                'No additional focus limits or buffers were applied.',
              ),
              const SizedBox(height: AppSpace.md),
              for (final decision in preview.decisions.take(
                TodayPolicy.inspectorRows,
              )) ...[
                TodayLink(
                  title: decision.requireText('title'),
                  subtitle: todayLabel(decision.text('reason')),
                  onPressed: () => task(
                    context,
                    repository,
                    decision.requireText('task_id'),
                  ),
                ),
                if (decision.object('block') case final block?)
                  TodayMuted(
                    '${todayTimestamp(context, block.instant('start'))}'
                    ' – '
                    '${todayTimestamp(context, block.instant('end'))}',
                  ),
                const Divider(),
              ],
              if (preview.decisions.length > TodayPolicy.inspectorRows)
                TodayMuted(
                  'Showing ${TodayPolicy.inspectorRows} of '
                  '${preview.decisions.length} native decisions.',
                ),
              for (final finding
                  in feasibility
                      .records('findings')
                      .take(TodayPolicy.inspectorRows)) ...[
                Text(finding.text('title') ?? 'Scheduling finding'),
                TodayMuted(
                  finding.text('detail') ?? todayLabel(finding.text('reason')),
                ),
                if (finding.text('suggestion') != null)
                  TodayMuted(finding.requireText('suggestion')),
                const SizedBox(height: AppSpace.sm),
              ],
              TodayMuted(
                'Graph revision '
                '${preview.evidence.requireCount('graph_revision')}',
              ),
            ],
          );
        },
      ),
    );
  }

  static Future<void> goal(
    BuildContext context,
    TodayRepository repository,
    String goalId,
  ) {
    return _show(
      context,
      _EvidenceLoader<TodayGoal>(
        title: 'Goal progress',
        load: () => repository.goal(goalId),
        builder: (context, goal) {
          final metrics = goal.metrics.value;

          return Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                goal.title,
                style: Theme.of(context).textTheme.headlineSmall,
              ),
              const SizedBox(height: AppSpace.sm),
              AppStatus(
                label: todayLabel(goal.evidence.text('status')),
                tone: StatusTone.neutral,
              ),
              const SizedBox(height: AppSpace.md),
              if (goal.evidence.text('outcome') != null) ...[
                Text(goal.evidence.requireText('outcome')),
                const SizedBox(height: AppSpace.sm),
              ],
              if (goal.evidence.text('success_criteria') != null) ...[
                Text(
                  'Success criteria',
                  style: Theme.of(context).textTheme.titleSmall,
                ),
                Text(goal.evidence.requireText('success_criteria')),
                const SizedBox(height: AppSpace.sm),
              ],
              if (metrics == null)
                TodayMuted(goal.metrics.error ?? 'Metric evidence unavailable.')
              else if (metrics.isEmpty)
                const TodayMuted(
                  'No quantitative metrics have been configured.',
                )
              else
                for (final metric in metrics) ...[
                  TodayMetric(metric: metric),
                  const SizedBox(height: AppSpace.md),
                ],
              if (metrics != null && metrics.length >= TodayPolicy.metricLimit)
                const TodayMuted(
                  'Additional metrics may exist outside this result.',
                ),
            ],
          );
        },
      ),
    );
  }
}

typedef EvidenceBuilder<T> = Widget Function(BuildContext context, T value);

class _EvidenceLoader<T> extends StatefulWidget {
  const _EvidenceLoader({
    required this.title,
    required this.load,
    required this.builder,
  });

  final String title;
  final Future<T> Function() load;
  final EvidenceBuilder<T> builder;

  @override
  State<_EvidenceLoader<T>> createState() => _EvidenceLoaderState<T>();
}

class _EvidenceLoaderState<T> extends State<_EvidenceLoader<T>> {
  late Future<T> _future;

  @override
  void initState() {
    super.initState();

    _future = widget.load();
  }

  void _retry() {
    setState(() {
      _future = widget.load();
    });
  }

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      mainAxisSize: MainAxisSize.min,
      children: [
        Row(
          children: [
            Expanded(
              child: Text(
                widget.title,
                style: Theme.of(context).textTheme.titleMedium,
              ),
            ),
            AppIconButton(
              icon: Icons.close,
              label: 'Close inspector',
              onPressed: () => Navigator.of(context).pop(),
            ),
          ],
        ),
        const Divider(),
        const SizedBox(height: AppSpace.sm),
        FutureBuilder<T>(
          future: _future,
          builder: (context, snapshot) {
            if (snapshot.connectionState != ConnectionState.done) {
              return const Center(
                child: AppLoading(label: 'Loading local evidence'),
              );
            }

            if (snapshot.hasError) {
              return AppNotice(
                title: 'Evidence unavailable',
                message: TodayRepository.errorMessage(snapshot.error!),
                icon: Icons.error_outline,
                actionLabel: 'Retry',
                onAction: _retry,
              );
            }

            final value = snapshot.data;

            if (value == null) {
              return const AppNotice(
                title: 'Evidence unavailable',
                message: 'No usable evidence was returned.',
              );
            }

            return widget.builder(context, value);
          },
        ),
      ],
    );
  }
}
