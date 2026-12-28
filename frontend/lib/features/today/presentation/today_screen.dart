import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../design_system/components/controls.dart';
import '../../../design_system/components/feedback.dart';
import '../../../design_system/components/section_navigation.dart';
import '../../../design_system/layout/adaptive_layout.dart';
import '../../../design_system/localization/localization_extension.dart';
import '../../../design_system/motion/motion_policy.dart';
import '../../../design_system/surfaces/glass_surface.dart';
import '../../../design_system/tokens/geometry.dart';
import '../application/today_repository.dart';
import '../domain/today_snapshot.dart';
import 'today_components.dart';
import 'today_details.dart';

class TodayScreen extends ConsumerStatefulWidget {
  const TodayScreen({super.key});

  @override
  ConsumerState<TodayScreen> createState() => _TodayScreenState();
}

class _TodayScreenState extends ConsumerState<TodayScreen>
    with WidgetsBindingObserver {
  Timer? _freshnessTimer;

  bool _visible = false;
  bool _visibilityKnown = false;

  @override
  void initState() {
    super.initState();

    WidgetsBinding.instance.addObserver(this);

    _freshnessTimer = Timer.periodic(TodayPolicy.freshnessInterval, (_) {
      if (mounted && _visible) {
        setState(() {});
      }
    });
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();

    final visible = TickerMode.of(context);
    final returned = _visibilityKnown && !_visible && visible;

    _visible = visible;
    _visibilityKnown = true;

    if (returned) {
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (mounted && _visible) {
          _refresh();
        }
      });
    }
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.resumed && mounted && _visible) {
      _refresh();
    }
  }

  @override
  void dispose() {
    _freshnessTimer?.cancel();

    WidgetsBinding.instance.removeObserver(this);

    super.dispose();
  }

  void _refresh() {
    if (!ref.read(todaySnapshotProvider).isLoading) {
      ref.invalidate(todaySnapshotProvider);
    }
  }

  @override
  Widget build(BuildContext context) {
    final repository = ref.watch(todayRepositoryProvider);

    final state = ref.watch(todaySnapshotProvider);

    final loaded = state.hasValue ? state.requireValue : null;

    // Never show evidence originating from
    // a previous native session.
    final snapshot = loaded != null && identical(loaded.repository, repository)
        ? loaded.snapshot
        : null;

    final dashboard = snapshot?.dashboard;

    final stale =
        dashboard != null &&
        (dashboard.isStaleAt(repository.now()) || state.hasError);

    return SingleChildScrollView(
      key: const ValueKey('today-workspace'),
      keyboardDismissBehavior: ScrollViewKeyboardDismissBehavior.onDrag,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      context.l10n.overview,
                      style: Theme.of(context).textTheme.headlineMedium,
                    ),

                    if (dashboard != null) ...[
                      const SizedBox(height: AppSpace.xxs),

                      TodayMuted(
                        context.l10n.evidenceUpdated(
                          todayTimestamp(context, dashboard.asOf),
                        ),
                      ),
                    ],
                  ],
                ),
              ),

              AppIconButton(
                icon: Icons.refresh,
                label: context.l10n.refreshOverview,
                onPressed: state.isLoading ? null : _refresh,
              ),
            ],
          ),

          const SizedBox(height: AppSpace.md),

          if (snapshot == null)
            GlassSurface(
              child: state.isLoading
                  ? const AppLoading(label: 'Assessing your workspace')
                  : AppNotice(
                      title: 'Dashboard unavailable',
                      message: state.hasError
                          ? TodayRepository.errorMessage(state.error!)
                          : 'No local dashboard evidence is available.',
                      icon: Icons.info_outline,
                      actionLabel: 'Retry',
                      onAction: _refresh,
                    ),
            )
          else ...[
            if (state.isLoading) ...[
              const AppStatus(
                label: 'Refreshing local evidence',
                tone: StatusTone.neutral,
              ),
              const SizedBox(height: AppSpace.sm),
            ],

            if (stale) ...[
              GlassSurface(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    const AppStatus(
                      label: 'Showing previous evidence',
                      tone: StatusTone.warning,
                    ),

                    const SizedBox(height: AppSpace.xs),

                    TodayMuted(
                      state.hasError
                          ? TodayRepository.errorMessage(state.error!)
                          : 'Refresh before acting on older recommendations.',
                    ),
                  ],
                ),
              ),
              const SizedBox(height: AppSpace.md),
            ],

            _TodayRecommendation(
              dashboard: snapshot.dashboard,
              repository: repository,
              stale: stale,
            ),

            const SizedBox(height: AppSpace.md),

            AdaptiveInspectorLayout(
              workspace: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  _CommitmentsSection(
                    result: snapshot.commitments,
                    repository: repository,
                  ),

                  const SizedBox(height: AppSpace.md),

                  _PortfolioSection(
                    dashboard: snapshot.dashboard,
                    repository: repository,
                  ),
                ],
              ),

              inspector: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  _TodayOverview(dashboard: snapshot.dashboard),

                  const SizedBox(height: AppSpace.sm),

                  AppDisclosure(
                    key: const PageStorageKey('today-capacity-disclosure'),
                    title: 'Capacity and availability',
                    child: _CapacitySection(dashboard: snapshot.dashboard),
                  ),

                  AppDisclosure(
                    key: const PageStorageKey('today-goals-disclosure'),
                    title: 'Goals and progress',
                    child: _GoalsSection(
                      result: snapshot.goals,
                      repository: repository,
                    ),
                  ),

                  AppDisclosure(
                    key: const PageStorageKey('today-diagnostics-disclosure'),
                    title: 'Evidence and diagnostics',
                    child: _EvidenceSection(dashboard: snapshot.dashboard),
                  ),
                ],
              ),
            ),
          ],
        ],
      ),
    );
  }
}

class _TodayRecommendation extends StatelessWidget {
  const _TodayRecommendation({
    required this.dashboard,
    required this.repository,
    required this.stale,
  });

  final TodayDashboard dashboard;
  final TodayRepository repository;
  final bool stale;

  @override
  Widget build(BuildContext context) {
    final focus = dashboard.activeFocus;

    if (focus != null) {
      return TodaySection(
        title: 'Current focus',
        icon: Icons.track_changes,
        elevated: true,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            AppStatus(
              label: todayLabel(focus.text('status')),
              tone: StatusTone.active,
            ),

            const SizedBox(height: AppSpace.sm),

            const Text(
              'A focus session was active in the latest native snapshot.',
            ),

            const SizedBox(height: AppSpace.xs),

            TodayMuted(
              'Lease expires '
              '${todayTimestamp(context, focus.instant('lease_expires_at'))}',
            ),

            const SizedBox(height: AppSpace.md),

            AppButton(
              label: 'Review current task',
              icon: Icons.task_alt,
              onPressed: () => TodayDetails.task(
                context,
                repository,
                focus.requireText('task_id'),
              ),
            ),
          ],
        ),
      );
    }

    final project = dashboard.firstSuggestedProject;
    final action = project?.recommendation;

    if (project == null || action == null) {
      return TodaySection(
        title: 'Next action',
        icon: Icons.explore_outlined,
        elevated: true,
        child: AppNotice(
          title: dashboard.isEmpty
              ? 'Your workspace is ready'
              : 'No verified next action',
          message: dashboard.isEmpty
              ? 'Create or capture work to receive local recommendations.'
              : 'The current evidence does not establish a supported '
                    'project recommendation. Review project findings.',
          icon: Icons.track_changes,
        ),
      );
    }

    final instruction = action.requireText('instruction');

    final remaining = action.count('remaining_minutes');

    final dependentCount = action.count('directly_blocked_dependents');

    final identity = ValueKey(
      '${project.id}:'
      '${action.requireText('task_id')}:'
      '$instruction:$remaining:$dependentCount',
    );

    return TodaySection(
      title: 'Next suggested action',
      icon: Icons.track_changes,
      elevated: true,
      child: AppContentTransition(
        child: Column(
          key: identity,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            AppStatus(
              label: stale
                  ? 'Previous recommendation'
                  : 'Native recommendation',
              tone: stale ? StatusTone.warning : StatusTone.active,
            ),

            const SizedBox(height: AppSpace.md),

            Text(
              action.requireText('title'),
              style: Theme.of(context).textTheme.headlineSmall,
            ),

            const SizedBox(height: AppSpace.xs),

            TodayMuted(project.title),

            const SizedBox(height: AppSpace.sm),

            Text(instruction),

            const SizedBox(height: AppSpace.md),

            TodayFacts(
              values: [
                (label: 'Remaining effort', value: todayMinutes(remaining)),
                (
                  label: 'Directly blocked dependents',
                  value: dependentCount?.toString() ?? 'Unknown',
                ),
              ],
            ),

            if (action.instant('deadline_influence') != null) ...[
              const SizedBox(height: AppSpace.sm),
              TodayMuted(
                'Deadline influence: '
                '${todayTimestamp(context, action.instant('deadline_influence'))}',
              ),
            ],

            const SizedBox(height: AppSpace.md),

            Wrap(
              spacing: AppSpace.xs,
              runSpacing: AppSpace.xs,
              children: [
                AppButton(
                  label: 'Review task',
                  icon: Icons.arrow_forward,
                  onPressed: () => TodayDetails.task(
                    context,
                    repository,
                    action.requireText('task_id'),
                  ),
                ),

                AppButton(
                  label: 'Why this task?',
                  variant: AppButtonVariant.secondary,
                  onPressed: () =>
                      TodayDetails.project(context, repository, project),
                ),
              ],
            ),

            const SizedBox(height: AppSpace.sm),

            const TodayMuted(
              'First available suggestion in native portfolio order. '
              'Not a global ranking of all your tasks.',
            ),
          ],
        ),
      ),
    );
  }
}

class _TodayOverview extends StatelessWidget {
  const _TodayOverview({required this.dashboard});

  final TodayDashboard dashboard;

  @override
  Widget build(BuildContext context) {
    final counts = dashboard.taskCounts;

    return TodaySection(
      title: 'Your workload',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          TodayFacts(
            values: [
              (label: 'Inbox', value: '${dashboard.inbox}'),
              (label: 'Ready status', value: '${counts.requireCount('ready')}'),
              (
                label: 'In progress',
                value: '${counts.requireCount('in_progress')}',
              ),
              (label: 'On hold', value: '${counts.requireCount('on_hold')}'),
              (
                label: 'Completed',
                value: '${counts.requireCount('completed')}',
              ),
              (
                label: 'Standalone open',
                value: '${counts.requireCount('standalone_open')}',
              ),
            ],
          ),

          const SizedBox(height: AppSpace.sm),

          const TodayMuted(
            'Global non-archived task counts. Ready status does not '
            'necessarily establish graph eligibility.',
          ),
        ],
      ),
    );
  }
}

class _CapacitySection extends StatelessWidget {
  const _CapacitySection({required this.dashboard});

  final TodayDashboard dashboard;

  @override
  Widget build(BuildContext context) {
    final capacity = dashboard.capacity;

    final configured = capacity.requireFlag('configured');

    return TodaySection(
      title: 'Shared capacity',
      icon: Icons.schedule_outlined,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          if (!configured) ...[
            const AppStatus(
              label: 'Availability not configured',
              tone: StatusTone.warning,
            ),

            const SizedBox(height: AppSpace.xs),

            const TodayMuted('Available working time is unknown, not zero.'),
          ] else
            TodayFacts(
              values: [
                (
                  label: 'Calendar-free time',
                  value: todayMinutes(capacity.count('calendar_free_minutes')),
                ),
                (
                  label: 'Unreserved time',
                  value: todayMinutes(capacity.count('unreserved_minutes')),
                ),
              ],
            ),

          const SizedBox(height: AppSpace.md),

          TodayMuted(
            'Through '
            '${todayTimestamp(context, dashboard.capacityThrough)}',
          ),

          const SizedBox(height: AppSpace.xs),

          const TodayMuted(
            'Capacity is shared across projects. It is not an '
            'allocation or completion guarantee.',
          ),
        ],
      ),
    );
  }
}

class _CommitmentsSection extends StatelessWidget {
  const _CommitmentsSection({required this.result, required this.repository});

  final TodaySectionResult<TodayCommitments> result;
  final TodayRepository repository;

  @override
  Widget build(BuildContext context) {
    final commitments = result.value;

    return TodaySection(
      title: 'Commitments',
      icon: Icons.event_available_outlined,
      child: commitments == null
          ? TodayMuted(result.error ?? 'Commitment evidence unavailable.')
          : Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                TodayFacts(
                  values: [
                    (
                      label: 'Elapsed unresolved',
                      value: '${commitments.elapsed}',
                    ),
                    (label: 'Recorded missed', value: '${commitments.missed}'),
                    (label: 'Upcoming', value: '${commitments.upcoming}'),
                  ],
                ),

                const SizedBox(height: AppSpace.sm),

                if (commitments.items.isEmpty)
                  const TodayMuted(
                    'No matching commitments in the returned records.',
                  ),

                for (final commitment in commitments.items)
                  TodayLink(
                    title: commitment.taskTitle ?? 'Task commitment',
                    subtitle:
                        '${todayTimestamp(context, commitment.start)}'
                        ' – '
                        '${todayTimestamp(context, commitment.end)}',
                    status: AppStatus(
                      label: switch (commitment.attention) {
                        CommitmentAttention.elapsed => 'Awaiting resolution',

                        CommitmentAttention.missed => 'Recorded missed',

                        CommitmentAttention.upcoming => 'Upcoming',
                      },
                      tone: commitment.attention == CommitmentAttention.upcoming
                          ? StatusTone.neutral
                          : StatusTone.warning,
                    ),
                    onPressed: () => TodayDetails.task(
                      context,
                      repository,
                      commitment.taskId,
                    ),
                  ),

                if (commitments.matchingCount > commitments.items.length)
                  TodayMuted(
                    'Showing ${commitments.items.length} of '
                    '${commitments.matchingCount} matching records.',
                  ),

                const SizedBox(height: AppSpace.xs),

                TodayMuted(
                  commitments.sourceLimitReached
                      ? 'Latest ${TodayPolicy.commitmentLimit} records only. '
                            'Additional commitments may exist.'
                      : 'Upcoming commitments use the dashboard horizon; '
                            'missed records use its lookback window.',
                ),
              ],
            ),
    );
  }
}

class _PortfolioSection extends StatelessWidget {
  const _PortfolioSection({required this.dashboard, required this.repository});

  final TodayDashboard dashboard;
  final TodayRepository repository;

  @override
  Widget build(BuildContext context) {
    return TodaySection(
      title: 'Project health',
      icon: Icons.account_tree_outlined,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (dashboard.projects.isEmpty)
            const TodayMuted('No projects in the current portfolio.'),

          for (final project in dashboard.projects) ...[
            _ProjectHealthCard(project: project, repository: repository),

            const SizedBox(height: AppSpace.sm),
          ],

          if (dashboard.omittedProjects > 0)
            TodayMuted(
              'Showing ${dashboard.projects.length} of '
              '${dashboard.totalProjects} portfolio projects. '
              '${dashboard.omittedProjects} were omitted by the query.',
            ),
        ],
      ),
    );
  }
}

class _ProjectHealthCard extends StatelessWidget {
  const _ProjectHealthCard({required this.project, required this.repository});

  final TodayProject project;
  final TodayRepository repository;

  @override
  Widget build(BuildContext context) {
    final evidence = project.evidence;
    final action = project.recommendation;

    final outcomes = evidence.requireObject('outcomes');

    return GlassSurface(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          TodayLink(
            title: project.title,
            subtitle: todayLabel(project.status),
            status: AppStatus(
              label: todayLabel(project.state),
              tone: todayHealthTone(project.state),
            ),
            onPressed: () => TodayDetails.project(context, repository, project),
          ),

          const Divider(),

          TodayFacts(
            values: [
              (label: 'Open', value: '${evidence.requireCount('open')}'),
              (
                label: 'Completed',
                value: '${evidence.requireCount('completed')}',
              ),
              (
                label: 'Graph eligible',
                value: '${evidence.requireCount('graph_eligible')}',
              ),
              (
                label: 'Start blocked',
                value: '${evidence.requireCount('start_blocked')}',
              ),
              (
                label: 'Finish blocked',
                value: '${evidence.requireCount('finish_blocked')}',
              ),
              (
                label: 'Unverified timing',
                value: '${evidence.requireCount('timing_unverified')}',
              ),
            ],
          ),

          const SizedBox(height: AppSpace.md),

          TodayMuted(
            'Known remaining leaf work: '
            '${todayMinutes(evidence.count('known_leaf_minutes'))}',
          ),

          TodayMuted(
            'Dependency-only critical path: '
            '${todayMinutes(evidence.count('remaining_critical_path_minutes'))}',
          ),

          if (!project.workloadComplete) ...[
            const SizedBox(height: AppSpace.xs),

            const AppStatus(
              label: 'Workload incomplete',
              tone: StatusTone.warning,
            ),

            TodayMuted(
              '${evidence.requireCount('unknown_effort_tasks')} '
              'tasks with unknown effort; '
              '${evidence.requireCount('container_tasks')} '
              'open parent tasks.',
            ),
          ],

          const SizedBox(height: AppSpace.sm),

          TodayMuted(
            'Target: '
            '${todayTimestamp(context, evidence.instant('target_at'))}',
          ),

          TodayMuted(todayLabel(evidence.text('target_assessment'))),

          if ((outcomes.count('overdue_milestones') ?? 0) > 0)
            TodayMuted(
              '${outcomes.count('overdue_milestones')} overdue milestones',
            ),

          if ((outcomes.count('missed_milestones') ?? 0) > 0)
            TodayMuted(
              '${outcomes.count('missed_milestones')} missed milestones',
            ),

          if ((outcomes.count('rejected_deliverables') ?? 0) > 0)
            TodayMuted(
              '${outcomes.count('rejected_deliverables')} '
              'rejected deliverables',
            ),

          if (action != null) ...[
            const SizedBox(height: AppSpace.sm),

            TodayLink(
              title: action.requireText('title'),
              subtitle: action.requireText('instruction'),
              onPressed: () => TodayDetails.task(
                context,
                repository,
                action.requireText('task_id'),
              ),
            ),
          ],

          for (final finding in project.findings.take(
            TodayPolicy.visibleFindings,
          ))
            TodayFinding(finding: finding),

          if (project.findings.length > TodayPolicy.visibleFindings ||
              evidence.requireCount('omitted_findings') > 0)
            TextButton(
              onPressed: () =>
                  TodayDetails.project(context, repository, project),
              child: const Text('Review supporting findings'),
            ),

          const SizedBox(height: AppSpace.xs),

          AppButton(
            label: 'Preview schedule',
            icon: Icons.calendar_month_outlined,
            variant: AppButtonVariant.secondary,
            onPressed: repository.supports('schedule.preview')
                ? () => TodayDetails.schedule(context, repository, project.id)
                : null,
          ),
        ],
      ),
    );
  }
}

class _GoalsSection extends StatelessWidget {
  const _GoalsSection({required this.result, required this.repository});

  final TodaySectionResult<List<TodayGoal>> result;
  final TodayRepository repository;

  @override
  Widget build(BuildContext context) {
    final goals = result.value;

    return TodaySection(
      title: 'Goal progress',
      icon: Icons.flag_outlined,
      child: goals == null
          ? TodayMuted(result.error ?? 'Goal evidence unavailable.')
          : Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                if (goals.isEmpty) const TodayMuted('No goals available.'),

                for (final goal in goals) ...[
                  TodayLink(
                    title: goal.title,
                    subtitle: todayLabel(goal.evidence.text('status')),
                    onPressed: () =>
                        TodayDetails.goal(context, repository, goal.id),
                  ),

                  if (goal.metrics.value case final metrics?)
                    if (metrics.isEmpty)
                      const TodayMuted('No quantitative metric configured.')
                    else
                      for (final metric in metrics.take(
                        TodayPolicy.visibleMetrics,
                      )) ...[
                        TodayMetric(metric: metric),
                        const SizedBox(height: AppSpace.sm),
                      ]
                  else
                    TodayMuted(
                      goal.metrics.error ?? 'Metric evidence unavailable.',
                    ),

                  if ((goal.metrics.value?.length ?? 0) >
                      TodayPolicy.visibleMetrics)
                    const TodayMuted(
                      'Open the goal to review additional metrics.',
                    ),

                  const Divider(),
                ],

                if (goals.length >= TodayPolicy.goalLimit)
                  const TodayMuted(
                    'Additional goals may exist. Open the Map workspace '
                    'to browse the complete goal collection.',
                  ),
              ],
            ),
    );
  }
}

class _EvidenceSection extends StatelessWidget {
  const _EvidenceSection({required this.dashboard});

  final TodayDashboard dashboard;

  @override
  Widget build(BuildContext context) {
    return TodaySection(
      title: 'Evidence and methodology',
      icon: Icons.info_outline,
      child: ExpansionTile(
        key: const PageStorageKey<String>('today-evidence-methodology'),
        tilePadding: EdgeInsets.zero,
        childrenPadding: EdgeInsets.zero,
        title: const Text('How these insights are calculated'),
        children: [
          TodayMuted(
            'Native rules version '
            '${dashboard.evidence.requireCount('rules_version')}',
          ),

          const SizedBox(height: AppSpace.sm),

          for (final explanation in dashboard.interpretation) ...[
            TodayMuted(explanation),
            const SizedBox(height: AppSpace.sm),
          ],

          const TodayMuted(
            'Dashboard evidence uses its native snapshot timestamp. '
            'Commitment and goal records are supplementary reads.',
          ),
        ],
      ),
    );
  }
}
