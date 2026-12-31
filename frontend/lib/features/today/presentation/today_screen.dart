import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../design_system/localization/localization_extension.dart';
import '../../../design_system/surfaces/ambient_backdrop.dart';
import '../../../design_system/surfaces/overview_surface.dart';
import '../../../design_system/surfaces/glass_surface.dart';
import '../../../design_system/tokens/geometry.dart';
import '../../../design_system/tokens/overview_tokens.dart';
import '../../../design_system/tokens/workspace_colors.dart';
import '../../execution/application/execution_repository.dart';
import '../../execution/domain/execution_data.dart';
import '../application/overview_repository.dart';
import '../application/today_repository.dart';
import '../domain/overview_data.dart';
import '../domain/today_snapshot.dart';
import 'today_components.dart';
import 'today_details.dart';
import 'evidence_glass.dart';

enum EvidenceSection { overview, completed, due, focus }

final evidenceHistoryProvider = FutureProvider.autoDispose
    .family<List<FocusSession>, TodayLoad>((ref, load) async {
      final execution = ref.watch(executionRepositoryProvider);

      if (!identical(load.repository, ref.watch(todayRepositoryProvider)) ||
          !execution.supports('focus.list')) {
        throw StateError('focus.list');
      }

      final sessions = [...await execution.sessions()]
        ..sort((a, b) => b.startedAt.compareTo(a.startedAt));

      return sessions;
    }, retry: (_, _) => null);

class TodayScreen extends ConsumerStatefulWidget {
  const TodayScreen({
    super.key,
    this.initial = EvidenceSection.overview,
    this.zone = 'UTC',
  });

  final EvidenceSection initial;
  final String zone;

  @override
  ConsumerState<TodayScreen> createState() {
    return _TodayScreenState();
  }
}

class _TodayScreenState extends ConsumerState<TodayScreen>
    with WidgetsBindingObserver {
  late final Timer _timer;

  late EvidenceSection _section;

  final _scroll = ScrollController();

  bool _visible = false;
  bool _known = false;
  bool _foreground = true;

  @override
  void initState() {
    super.initState();

    _section = widget.initial;

    WidgetsBinding.instance.addObserver(this);

    _timer = Timer.periodic(TodayPolicy.freshnessInterval, (_) {
      if (!mounted || !_visible || !_foreground) {
        return;
      }

      final state = ref.read(todaySnapshotProvider);

      final load = state.hasValue ? state.requireValue : null;

      if (load != null &&
          !state.hasError &&
          identical(load.repository, ref.read(todayRepositoryProvider)) &&
          load.snapshot.dashboard.isStaleAt(load.repository.now())) {
        _refresh();
      }

      setState(() {});
    });
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();

    final visible = TickerMode.of(context);

    if (_known && !_visible && visible) {
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (mounted && _visible) {
          _refresh();
        }
      });
    }

    _known = true;
    _visible = visible;
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    _foreground = state == AppLifecycleState.resumed;

    if (mounted && _foreground && _visible) {
      _refresh();
    }
  }

  @override
  void dispose() {
    _timer.cancel();

    _scroll.dispose();

    WidgetsBinding.instance.removeObserver(this);

    super.dispose();
  }

  void _refresh() {
    if (!ref.read(todaySnapshotProvider).isLoading) {
      ref.invalidate(todaySnapshotProvider);
    }
  }

  void _choose(EvidenceSection next) {
    if (_scroll.hasClients) {
      _scroll.jumpTo(0);
    }

    setState(() {
      _section = next;
    });
  }

  @override
  Widget build(BuildContext context) {
    final c = context;

    final l = c.l10n;

    final palette = WorkspaceColors.of(c);

    final repo = ref.watch(todayRepositoryProvider);

    final state = ref.watch(todaySnapshotProvider);

    final candidate = state.hasValue ? state.requireValue : null;

    final load = identical(candidate?.repository, repo) ? candidate : null;

    final dashboard = load?.snapshot.dashboard;

    final stale =
        dashboard != null &&
        (state.hasError || dashboard.isStaleAt(repo.now()));

    final gap = OverviewGeometry.gap(c);

    final tabs = {
      EvidenceSection.overview: (l.overview, Theme.of(c).colorScheme.primary),
      EvidenceSection.completed: (l.completed, palette.green),
      EvidenceSection.due: (l.overviewDueSoon, palette.amber),
      EvidenceSection.focus: (
        l.overviewFocusTime,
        Theme.of(c).colorScheme.primary,
      ),
    };

    return Scaffold(
      body: AmbientBackdrop(
        child: SafeArea(
          child: Center(
            child: ConstrainedBox(
              constraints: const BoxConstraints(
                maxWidth: OverviewGeometry.maximumWidth,
              ),
              child: Padding(
                padding: EdgeInsets.symmetric(
                  horizontal: gap,
                  vertical: gap / 2,
                ),
                child: Column(
                  children: [
                    GlassSurface(
                      role: GlassRole.elevated,
                      blur: true,
                      padding: const EdgeInsets.symmetric(
                        horizontal: AppSpace.xxs,
                      ),
                      child: Row(
                        children: [
                          if (Navigator.canPop(c))
                            evidenceIcon(
                              c,
                              l.back,
                              Icons.arrow_back,
                              () => Navigator.of(c).maybePop(),
                            ),
                          Expanded(child: heading(c, l.overviewOpenEvidence)),
                          evidenceIcon(
                            c,
                            l.refreshOverview,
                            Icons.refresh,
                            state.isLoading ? null : _refresh,
                          ),
                        ],
                      ),
                    ),
                    Expanded(
                      child: SingleChildScrollView(
                        key: const ValueKey('today-workspace'),
                        controller: _scroll,
                        padding: EdgeInsets.symmetric(vertical: gap),
                        child: stackItems(c, [
                          Wrap(
                            spacing: gap / 2,
                            runSpacing: gap / 2,
                            children: [
                              for (final item in tabs.entries)
                                EvidenceGlassFilter(
                                  key: ValueKey<String>(
                                    'evidence-tab-${item.key.name}',
                                  ),
                                  label: item.value.$1,
                                  color: item.value.$2,
                                  selected: item.key == _section,
                                  onPressed: () => _choose(item.key),
                                ),
                            ],
                          ),
                          if (load == null || dashboard == null)
                            OverviewSurface(
                              child: state.isLoading
                                  ? note(c, l.loading)
                                  : stackItems(c, [
                                      heading(c, l.evDashboard),
                                      note(c, l.overviewLoadFailed),
                                      Align(
                                        alignment:
                                            AlignmentDirectional.centerStart,
                                        child: evidenceAction(
                                          c,
                                          l.retry,
                                          Icons.refresh,
                                          _refresh,
                                        ),
                                      ),
                                    ]),
                            )
                          else ...[
                            note(
                              c,
                              '${l.evidenceUpdated(evidenceTime(c, OverviewDay.from(dashboard.asOf, widget.zone).now))} · ${widget.zone}',
                            ),
                            if (state.isLoading) note(c, l.loading),
                            if (stale) ...[
                              accentText(
                                c,
                                l.overviewPreviousEvidence,
                                palette.amber,
                              ),
                              note(c, l.overviewRefreshRequired),
                            ],
                            _Body(
                              key: ObjectKey(repo),
                              load: load,
                              section: _section,
                              stale: stale,
                              zone: widget.zone,
                            ),
                          ],
                        ]),
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}

class _Body extends ConsumerWidget {
  const _Body({
    super.key,
    required this.load,
    required this.section,
    required this.stale,
    required this.zone,
  });

  final TodayLoad load;
  final EvidenceSection section;
  final bool stale;
  final String zone;

  TodayRepository get repo => load.repository;

  TodayDashboard get d => load.snapshot.dashboard;

  String _time(BuildContext c, DateTime? instant) {
    return evidenceTime(
      c,
      instant == null ? null : OverviewDay.from(instant, zone).now,
    );
  }

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final c = context;

    final l = c.l10n;

    final p = WorkspaceColors.of(c);

    final gap = OverviewGeometry.gap(c);

    final extra =
        section == EvidenceSection.due || section == EvidenceSection.focus
        ? ref.watch(overviewDataProvider((load: load, zone: zone)))
        : null;

    final data = extra != null && extra.hasValue ? extra.requireValue : null;

    final primary = switch (section) {
      EvidenceSection.overview => _recommendation(c),

      EvidenceSection.completed => _workload(c, hero: true),

      EvidenceSection.due => panel(
        c,
        l.overviewDueSoon,
        Icons.schedule,
        p.amber,
        [
          note(c, l.evWindow),
          note(c, zone),
          if (data == null)
            note(c, extra?.isLoading == true ? l.loading : l.evUnavailable)
          else ...[
            if (!data.tasksComplete) note(c, l.overviewPartialTasks),
            if (data.dueTasks.isEmpty && data.tasksComplete) note(c, l.evNoDue),
            for (final task in data.dueTasks)
              evidenceRow(
                c,
                task.title,
                () => TodayDetails.task(c, repo, task.id),
                key: ValueKey('evidence-due-${task.id}'),
                subtitle: task.dueInstant == null
                    ? MaterialLocalizations.of(c).formatShortDate(task.dueDate!)
                    : evidenceTime(c, data.day.local(task.dueInstant!)),
                color: p.amber,
              ),
          ],
        ],
        hero: true,
      ),

      EvidenceSection.focus => _history(c, ref, data),
    };

    final main = [
      if (section == EvidenceSection.completed ||
          section == EvidenceSection.focus)
        _projects(c),
      _commitments(c),
      if (section != EvidenceSection.completed &&
          section != EvidenceSection.focus)
        _projects(c),
    ];

    final side = [
      if (section != EvidenceSection.completed) _workload(c),
      if (section != EvidenceSection.overview) _recommendation(c, hero: false),
      _capacity(c),
      _goals(c),
      disclosure(
        c,
        'today-diagnostics-disclosure',
        l.evMethod,
        Icons.info_outline,
        p.plum,
        (c) => stackItems(c, [
          facts(c, {
            l.evVersion: d.evidence.count('rules_version'),
            l.planStart: _time(c, d.lookbackStart),
            l.evThrough: _time(c, d.capacityThrough),
          }),
          note(c, l.evSnapshot),
          for (final line in d.interpretation)
            diagnosticEvidence(c, line, caption: true),
        ]),
      ),
    ];

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        KeyedSubtree(
          key: ValueKey('evidence-primary-${section.name}'),
          child: primary,
        ),
        SizedBox(height: gap),
        LayoutBuilder(
          builder: (context, box) {
            final labelStyle = OverviewTypography.body(c);

            final labels = [
              l.capacityAvailability,
              l.goalsProgress,
              l.projectHealth,
              l.workload,
              l.nextSuggestedAction,
              l.evMethod,
            ];

            var longestLabel = 0.0;

            for (final label in labels) {
              final painter = TextPainter(
                text: TextSpan(text: label, style: labelStyle),
                textDirection: Directionality.of(c),
                textScaler: MediaQuery.textScalerOf(c),
                locale: Localizations.localeOf(c),
                maxLines: 1,
              );

              try {
                painter.layout();

                if (painter.width > longestLabel) {
                  longestLabel = painter.width;
                }
              } finally {
                painter.dispose();
              }
            }

            final sideMinimum =
                longestLabel +
                OverviewGeometry.panelPadding(c).horizontal +
                AppSize.icon +
                AppSize.minimumTouchTarget +
                gap;

            final mainMinimum =
                sideMinimum + OverviewGeometry.buttonWidth(c, emphasized: true);

            final available = box.maxWidth - gap;

            final sideWidth = available * 2 / 5;
            final mainWidth = available * 3 / 5;

            if (!OverviewGeometry.desktop(c) ||
                sideWidth < sideMinimum ||
                mainWidth < mainMinimum) {
              return stackItems(c, [
                if (section == EvidenceSection.due) main.first,
                ...side,
                ...main.skip(section == EvidenceSection.due ? 1 : 0),
              ]);
            }

            return Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Expanded(flex: 3, child: stackItems(c, main)),
                SizedBox(width: gap),
                Expanded(flex: 2, child: stackItems(c, side)),
              ],
            );
          },
        ),
      ],
    );
  }

  Widget _recommendation(BuildContext c, {bool hero = true}) {
    final l = c.l10n;

    final p = WorkspaceColors.of(c);

    final focus = d.activeFocus;

    final project = d.firstSuggestedProject;

    final a = project?.recommendation;

    if (focus != null) {
      return panel(c, l.currentFocus, Icons.track_changes, p.mint, [
        accentText(c, evidenceLabel(c, focus.text('status')), p.mint),
        facts(c, {l.evLease: _time(c, focus.instant('lease_expires_at'))}),
        Align(
          alignment: AlignmentDirectional.centerStart,
          child: evidenceAction(
            c,
            l.overviewReviewTask,
            Icons.task_alt,
            () => TodayDetails.task(c, repo, focus.requireText('task_id')),
            primary: true,
          ),
        ),
      ], hero: hero);
    }

    if (a == null || project == null) {
      return panel(
        c,
        l.nextAction,
        Icons.explore_outlined,
        Theme.of(c).colorScheme.primary,
        [
          heading(c, d.isEmpty ? l.workspaceReady : l.overviewNoRecommendation),
          note(
            c,
            d.isEmpty
                ? l.workspaceReadyDescription
                : l.overviewNoRecommendationDescription,
          ),
        ],
        hero: hero,
      );
    }

    final influence = a.instant('deadline_influence');

    return panel(
      c,
      l.nextSuggestedAction,
      Icons.track_changes,
      Theme.of(c).colorScheme.primary,
      [
        note(c, project.title),
        Text(
          a.requireText('title'),
          style: hero
              ? OverviewTypography.heroTitle(c)
              : OverviewTypography.section(c),
        ),
        diagnosticEvidence(c, a.text('instruction')),
        facts(c, {
          l.evRemaining: evidenceMinutes(c, a.count('remaining_minutes')),
          l.evDependents: a.count('directly_blocked_dependents'),
          if (influence != null) l.evInfluence: _time(c, influence),
        }),
        Wrap(
          spacing: AppSpace.sm,
          runSpacing: AppSpace.xs,
          children: [
            evidenceAction(
              c,
              l.overviewReviewTask,
              Icons.arrow_forward,
              () => TodayDetails.task(c, repo, a.requireText('task_id')),
              primary: true,
              key: const ValueKey('evidence-review'),
            ),
            evidenceAction(
              c,
              l.evWhy,
              Icons.help_outline,
              () => TodayDetails.project(c, repo, project),
              key: const ValueKey('evidence-why'),
            ),
          ],
        ),
        if (!stale) note(c, l.evOrder),
      ],
      hero: hero,
    );
  }

  Widget _workload(BuildContext c, {bool hero = false}) {
    final l = c.l10n;

    final p = WorkspaceColors.of(c);

    final counts = d.taskCounts;

    final done = counts.requireCount('completed');

    final total =
        done +
        counts.requireCount('ready') +
        counts.requireCount('in_progress') +
        counts.requireCount('on_hold');

    return panel(c, l.workload, Icons.task_alt, p.green, [
      accentText(c, l.completedTasks(done, total), p.green),
      if (total > 0) meter(c, done, total, p.green),
      facts(c, {
        l.inbox: d.inbox,
        l.ready: counts.count('ready'),
        l.inProgress: counts.count('in_progress'),
        l.onHold: counts.count('on_hold'),
        l.completed: done,
        l.evStandalone: counts.count('standalone_open'),
      }),
      note(c, l.evWorkHint),
    ], hero: hero);
  }

  Widget _history(BuildContext c, WidgetRef ref, OverviewData? data) {
    final l = c.l10n;

    final p = WorkspaceColors.of(c);

    final history = ref.watch(evidenceHistoryProvider(load));

    final rows = history.hasValue ? history.requireValue : null;

    return panel(c, l.evRecent, Icons.history, p.mint, [
      facts(c, {
        l.evFocusTotal: evidenceMinutes(c, data?.focusMinutes),
        l.timeZone: zone,
      }),
      note(c, l.evHistoryHint),
      if (rows == null)
        note(c, history.isLoading ? l.loading : l.evUnavailable)
      else ...[
        if (rows.isEmpty) note(c, l.evNoHistory),
        for (final s in rows.take(TodayPolicy.inspectorRows))
          evidenceRow(
            c,
            evidenceTime(c, OverviewDay.from(s.startedAt, zone).now),
            () => TodayDetails.task(c, repo, s.taskId),
            key: ValueKey('session-${s.id}'),
            subtitle: evidenceMillis(c, s.activeMillis),
            badge: evidenceLabel(c, s.status.name),
            color: p.mint,
          ),
        if (rows.length > TodayPolicy.inspectorRows ||
            rows.length >= ExecutionLimits.historyLimit)
          note(c, l.evLimited),
      ],
    ], hero: true);
  }

  Widget _commitments(BuildContext c) {
    final l = c.l10n;

    final p = WorkspaceColors.of(c);

    final list = load.snapshot.commitments.value;

    return panel(c, l.commitments, Icons.event_available_outlined, p.amber, [
      if (list == null)
        note(c, l.evUnavailable)
      else ...[
        facts(c, {
          l.evElapsed: list.elapsed,
          l.evMissed: list.missed,
          l.upcoming: list.upcoming,
        }),
        if (list.items.isEmpty) note(c, l.evNoCommitments),
        for (final item in list.items)
          evidenceRow(
            c,
            item.taskTitle ?? l.overviewScheduledTask,
            () => TodayDetails.task(c, repo, item.taskId),
            subtitle: '${_time(c, item.start)} – ${_time(c, item.end)}',
            badge: switch (item.attention) {
              CommitmentAttention.missed => l.evMissed,
              CommitmentAttention.elapsed => l.evElapsed,
              CommitmentAttention.upcoming => l.upcoming,
            },
            color: item.attention == CommitmentAttention.missed
                ? p.coral
                : p.amber,
          ),
        if (list.matchingCount > list.items.length)
          facts(c, {
            l.evShown: l.overviewCompletionCount(
              list.items.length,
              list.matchingCount,
            ),
          }),
        if (list.sourceLimitReached) note(c, l.evLimited),
        note(c, l.evPeriod),
      ],
    ]);
  }

  Widget _projects(BuildContext c) {
    final l = c.l10n;

    final p = WorkspaceColors.of(c);

    return stackItems(c, [
      heading(c, l.projectHealth),
      if (d.projects.isEmpty) note(c, l.overviewNoProjects),
      for (final project in d.projects)
        disclosure(
          c,
          'health-${project.id}',
          project.title,
          Icons.folder_outlined,
          switch (project.state) {
            'no_detected_risk' => p.green,
            'attention' => p.amber,
            _ => p.lavender,
          },
          (context) => _project(context, project),
          subtitle: [
            evidenceLabel(c, project.status),
            evidenceLabel(c, project.state),
            l.overviewCompletionCount(
              project.evidence.requireCount('completed'),
              project.evidence.requireCount('completed') +
                  project.evidence.requireCount('open'),
            ),
          ].join(' · '),
        ),
      if (d.omittedProjects > 0)
        note(c, l.overviewCompletionCount(d.projects.length, d.totalProjects)),
    ]);
  }

  Widget _project(BuildContext c, TodayProject project) {
    final l = c.l10n;

    final p = WorkspaceColors.of(c);

    final e = project.evidence;

    final outcomes = e.requireObject('outcomes');

    final action = project.recommendation;

    final done = e.requireCount('completed');

    final open = e.requireCount('open');

    return stackItems(c, [
      if (done + open > 0) meter(c, done, done + open, p.green),
      facts(c, {
        l.evOpen: open,
        l.completed: done,
        l.evEligible: e.count('graph_eligible'),
        l.evStartBlocked: e.count('start_blocked'),
        l.evFinishBlocked: e.count('finish_blocked'),
        l.evTiming: e.count('timing_unverified'),
        l.evLeaf: evidenceMinutes(c, e.count('known_leaf_minutes')),
        l.criticalPath: evidenceMinutes(
          c,
          e.count('remaining_critical_path_minutes'),
        ),
        l.targetDate: _time(c, e.instant('target_at')),
        if ((outcomes.count('overdue_milestones') ?? 0) > 0)
          l.evOverdueMilestones: outcomes.count('overdue_milestones'),
        if ((outcomes.count('missed_milestones') ?? 0) > 0)
          l.evMissedMilestones: outcomes.count('missed_milestones'),
        if ((outcomes.count('rejected_deliverables') ?? 0) > 0)
          l.evRejected: outcomes.count('rejected_deliverables'),
      }),
      if (e.text('target_assessment') != 'not_set')
        note(c, evidenceLabel(c, e.text('target_assessment'))),
      if (!project.workloadComplete) ...[
        accentText(c, l.evIncomplete, p.amber),
        facts(c, {
          l.evUnknownEffort: e.count('unknown_effort_tasks'),
          l.evContainers: e.count('container_tasks'),
        }),
      ],
      if (action != null)
        evidenceRow(
          c,
          action.requireText('title'),
          () => TodayDetails.task(c, repo, action.requireText('task_id')),
          subtitle: evidenceLabel(c, action.text('instruction')),
        ),
      for (final f in project.findings.take(TodayPolicy.visibleFindings))
        findingView(c, f),
      Wrap(
        spacing: AppSpace.xs,
        runSpacing: AppSpace.xs,
        children: [
          evidenceAction(
            c,
            l.evFindings,
            Icons.manage_search,
            () => TodayDetails.project(c, repo, project),
          ),
          TodayDetails.previewButton(c, repo, project.id),
        ],
      ),
    ]);
  }

  Widget _capacity(BuildContext c) {
    final p = WorkspaceColors.of(c);

    final l = c.l10n;

    final free = d.capacity.count('calendar_free_minutes');

    final available = d.capacity.count('unreserved_minutes');

    return disclosure(
      c,
      'today-capacity-disclosure',
      l.capacityAvailability,
      Icons.calendar_month_outlined,
      p.mint,
      (c) => stackItems(c, [
        if (!d.capacity.requireFlag('configured') ||
            free == null ||
            available == null)
          note(c, l.evUnconfigured)
        else ...[
          facts(c, {
            l.evFree: evidenceMinutes(c, free),
            l.evAvailable: evidenceMinutes(c, available),
          }),
          if (free > 0) meter(c, available, free, p.mint),
        ],
        facts(c, {l.evThrough: _time(c, d.capacityThrough)}),
        note(c, l.evShared),
      ]),
    );
  }

  Widget _goals(BuildContext c) {
    final p = WorkspaceColors.of(c);

    final l = c.l10n;

    final goals = load.snapshot.goals.value;

    return disclosure(
      c,
      'today-goals-disclosure',
      l.goalsProgress,
      Icons.flag_outlined,
      p.coral,
      (c) => stackItems(c, [
        if (goals == null)
          note(c, l.evUnavailable)
        else ...[
          if (goals.isEmpty) note(c, l.evNoGoals),
          for (final g in goals) ...[
            evidenceRow(
              c,
              g.title,
              () => TodayDetails.goal(c, repo, g.id),
              subtitle: evidenceLabel(c, g.evidence.text('status')),
              color: p.coral,
            ),
            if (g.metrics.value case final metrics?) ...[
              if (metrics.isEmpty) note(c, l.evNoMetrics),
              for (final m in metrics.take(TodayPolicy.visibleMetrics))
                metricView(c, m),
              if (metrics.length > TodayPolicy.visibleMetrics)
                note(c, l.evLimited),
            ] else
              note(c, l.evUnavailable),
          ],
          if (goals.length >= TodayPolicy.goalLimit) note(c, l.evLimited),
        ],
      ]),
    );
  }
}
