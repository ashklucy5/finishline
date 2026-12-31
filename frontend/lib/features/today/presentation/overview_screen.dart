import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/configuration/time_zone_preferences.dart';
import '../../../design_system/components/feedback.dart';
import '../../../design_system/localization/localization_extension.dart';
import '../../../design_system/surfaces/overview_surface.dart';
import '../../../design_system/tokens/geometry.dart';
import '../../../design_system/tokens/overview_tokens.dart';
import '../../execution/application/focus_controller.dart';
import '../../workspace/application/workspace_changes.dart';
import '../../workspace/application/workspace_repository.dart';
import '../../workspace/domain/workspace_record.dart';
import '../../workspace/presentation/workspace_fields.dart';
import '../../workspace/presentation/workspace_form.dart';
import '../application/overview_repository.dart';
import '../application/today_repository.dart';
import '../domain/overview_data.dart';
import '../domain/today_snapshot.dart';
import 'overview_completion.dart';
import 'overview_components.dart';
import 'today_details.dart';
import 'today_screen.dart';

class OverviewScreen extends ConsumerStatefulWidget {
  const OverviewScreen({
    super.key,
    required this.onFocus,
  });

  final VoidCallback onFocus;

  @override
  ConsumerState<OverviewScreen> createState() {
    return _OverviewScreenState();
  }
}

class _OverviewScreenState extends ConsumerState<OverviewScreen>
    with WidgetsBindingObserver {
  Timer? _timer;

  bool _visible = false;
  bool _visibilityKnown = false;
  bool _busy = false;
  bool _foreground = true;

  DateTime? _lastCalendarDate;

  @override
  void initState() {
    super.initState();

    WidgetsBinding.instance.addObserver(this);

    _timer = Timer.periodic(
      OverviewPolicy.refreshInterval,
      (_) {
        if (!mounted || !_visible || !_foreground) {
          return;
        }

        final repository = ref.read(todayRepositoryProvider);

        final zone = TimeZoneScope.defaultOf(context);

        final day = OverviewDay.from(
          repository.now(),
          zone,
        );

        final previous = _lastCalendarDate;

        _lastCalendarDate = day.date;

        if (previous != null && previous != day.date) {
          _refresh();
          return;
        }

        final state = ref.read(todaySnapshotProvider);

        if (state.hasValue &&
            !state.isLoading &&
            state.requireValue.snapshot.dashboard.isStaleAt(
              repository.now(),
            )) {
          _refresh();
          return;
        }

        setState(() {});
      },
    );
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
    _foreground = state == AppLifecycleState.resumed;

    if (_foreground && mounted && _visible) {
      _refresh();
    }
  }

  @override
  void dispose() {
    _timer?.cancel();

    WidgetsBinding.instance.removeObserver(this);

    super.dispose();
  }

  void _refresh() {
    if (!mounted || _busy) {
      return;
    }

    if (!ref.read(todaySnapshotProvider).isLoading) {
      ref.invalidate(todaySnapshotProvider);
    }
  }

  void _message(String text) {
    if (!mounted) {
      return;
    }

    ScaffoldMessenger.of(context)
      ..hideCurrentSnackBar()
      ..showSnackBar(
        SnackBar(content: Text(text)),
      );
  }

  bool _sessionCurrent(TodayRepository repository) {
    return mounted &&
        identical(
          repository,
          ref.read(todayRepositoryProvider),
        );
  }

  Future<void> _openEvidence([
    EvidenceSection section = EvidenceSection.overview,
  ]) async {
    if (_busy) {
      return;
    }

    final zone = TimeZoneScope.defaultOf(context);

    await Navigator.of(context).push<void>(
      MaterialPageRoute<void>(
        builder: (_) => TodayScreen(
          initial: section,
          zone: zone,
        ),
      ),
    );

    if (mounted) {
      _refresh();
    }
  }

  Future<void> _create(WorkspaceKind kind) async {
    if (_busy) {
      return;
    }

    final repository = ref.read(workspaceRepositoryProvider);

    final today = ref.read(todayRepositoryProvider);

    final strings = context.l10n;

    final location = WorkspaceLocation(kind);

    final title = kind == WorkspaceKind.project
        ? strings.createProject
        : strings.createTask;

    if (!repository.supports('${kind.action}.create')) {
      _message(strings.overviewActionFailed);
      return;
    }

    setState(() {
      _busy = true;
    });

    try {
      await workspaceOverlay<bool>(
        context,
        WorkspaceForm(
          title: title,
          repository: repository,
          fields: fieldsFor(kind),
          initial: initialFields(location, null),
          submitLabel: title,
          onSave: (values) async {
            await repository.create(
              kind,
              buildWorkspacePayload(
                location,
                null,
                values,
              ),
            );

            if (_sessionCurrent(today)) {
              ref.read(workspaceChangesProvider.notifier).changed();
            }
          },
        ),
      );
    } catch (_) {
      if (mounted) {
        _message(strings.overviewActionFailed);
      }
    } finally {
      if (mounted) {
        setState(() {
          _busy = false;
        });
      }
    }
  }

  Future<void> _reviewTask(String id) async {
    if (_busy) {
      return;
    }

    final repository = ref.read(todayRepositoryProvider);

    await TodayDetails.task(
      context,
      repository,
      id,
    );
  }

  Future<void> _reviewProject(TodayProject project) async {
    if (_busy) {
      return;
    }

    final repository = ref.read(todayRepositoryProvider);

    await TodayDetails.project(
      context,
      repository,
      project,
    );
  }

  Future<void> _complete(OverviewTask task) async {
    if (_busy) {
      return;
    }

    final repository = ref.read(workspaceRepositoryProvider);

    final today = ref.read(todayRepositoryProvider);

    final strings = context.l10n;

    setState(() {
      _busy = true;
    });

    try {
      final current = await repository.get(
        WorkspaceKind.task,
        task.id,
      );

      if (!_sessionCurrent(today)) {
        return;
      }

      if (current.archived ||
          current.id != task.id ||
          current.revision != task.record.revision ||
          !OverviewPolicy.openStatuses.contains(current.status)) {
        _message(strings.overviewTaskChanged);

        ref.invalidate(todaySnapshotProvider);

        return;
      }

      if (!mounted) {
        return;
      }

      final done = await workspaceOverlay<bool>(
        context,
        OverviewCompletion(
          repository: repository,
          task: current,
        ),
      );

      if (done == true && _sessionCurrent(today)) {
        ref.read(workspaceChangesProvider.notifier).changed();
      }
    } catch (_) {
      if (mounted) {
        _message(strings.overviewActionFailed);
      }
    } finally {
      if (mounted) {
        setState(() {
          _busy = false;
        });
      }
    }
  }

  Future<void> _startFocus(
    TodayLoad load,
    OverviewData data,
  ) async {
    if (_busy) {
      return;
    }

    final strings = context.l10n;

    final repository = load.repository;

    final dashboard = load.snapshot.dashboard;

    final project = dashboard.firstSuggestedProject;

    final action = project?.recommendation;

    if (project == null ||
        action == null ||
        dashboard.isStaleAt(repository.now())) {
      _refresh();
      return;
    }

    final id = action.requireText('task_id');

    final workspace = ref.read(workspaceRepositoryProvider);

    final controller = ref.read(focusControllerProvider);

    setState(() {
      _busy = true;
    });

    try {
      await controller.refresh();

      if (!_sessionCurrent(repository)) {
        return;
      }

      if (controller.session != null) {
        widget.onFocus();
        return;
      }

      if (!controller.loaded ||
          controller.busy ||
          !controller.foreground ||
          controller.error != null) {
        _message(strings.overviewFocusFailed);
        return;
      }

      final current = await workspace.get(
        WorkspaceKind.task,
        id,
      );

      if (!_sessionCurrent(repository)) {
        return;
      }

      OverviewTask? shown;

      for (final task in data.priorities) {
        if (task.id == id) {
          shown = task;
          break;
        }
      }

      if (current.archived ||
          current.id != id ||
          current.revision == null ||
          current.value('project_id') != project.id ||
          (current.status != 'ready' &&
              current.status != 'in_progress') ||
          (shown != null &&
              shown.record.revision != current.revision)) {
        _message(strings.overviewTaskChanged);

        ref.invalidate(todaySnapshotProvider);

        return;
      }

      final details = await repository.project(project.id);

      if (!_sessionCurrent(repository)) {
        return;
      }

      if (details.graph.requireCount('graph_revision') !=
              project.graphRevision ||
          details.suggestion?.text('task_id') != id) {
        _message(strings.overviewTaskChanged);

        ref.invalidate(todaySnapshotProvider);

        return;
      }

      final remaining = action.count('remaining_minutes');

      final planned = remaining != null && remaining > 0
          ? remaining
          : shown?.estimateMinutes;

      final started = await controller.start(
        taskId: id,
        taskRevision: current.revision!,
        plannedMinutes: planned,
      );

      if (!_sessionCurrent(repository)) {
        return;
      }

      if (started) {
        widget.onFocus();
      } else {
        _message(strings.overviewFocusFailed);
      }
    } catch (_) {
      if (mounted) {
        _message(strings.overviewFocusFailed);
      }
    } finally {
      if (mounted) {
        setState(() {
          _busy = false;
        });
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final strings = context.l10n;

    final repository = ref.watch(todayRepositoryProvider);

    final workspace = ref.watch(workspaceRepositoryProvider);

    final state = ref.watch(todaySnapshotProvider);

    final zone = TimeZoneScope.defaultOf(context);

    final day = OverviewDay.from(
      repository.now(),
      zone,
    );

    _lastCalendarDate ??= day.date;

    final candidate = state.hasValue ? state.requireValue : null;

    final load = candidate != null &&
            identical(candidate.repository, repository)
        ? candidate
        : null;

    final snapshot = load?.snapshot;

    final dashboard = snapshot?.dashboard;

    final stale = dashboard != null &&
        (state.hasError || dashboard.isStaleAt(repository.now()));

    final desktop = OverviewGeometry.desktop(context);

    final dark = Theme.of(context).brightness == Brightness.dark;

    final gap = OverviewGeometry.gap(context);

    final canCreate = !_busy && workspace.supports('task.create');

    final canCreateProject =
        !_busy && workspace.supports('project.create');

    final canComplete = !_busy &&
        !stale &&
        !state.isLoading &&
        workspace.supports('task.get') &&
        workspace.supports('task.completion_review') &&
        workspace.supports('task.complete');

    final canFocus = repository.supports('focus.start') &&
        repository.supports('focus.list') &&
        repository.supports('task.get') &&
        repository.supports('graph.get') &&
        repository.supports('project.next_action');

    OverviewData? data;

    if (load != null && snapshot != null) {
      final extra = ref.watch(
        overviewDataProvider(
          (load: load, zone: zone),
        ),
      );

      data = extra.hasValue
          ? extra.requireValue
          : OverviewData.compose(
              snapshot: snapshot,
              day: day,
              records: const [],
              tasksComplete:
                  snapshot.dashboard.taskCounts.requireCount('ready') ==
                          0 &&
                      snapshot.dashboard.taskCounts
                              .requireCount('in_progress') ==
                          0 &&
                      snapshot.dashboard.taskCounts
                              .requireCount('on_hold') ==
                          0,
              focusMinutes: null,
            );
    }

    final currentData = data;

    final activeId = dashboard?.activeFocus?.text('task_id');

    final suggestedId = dashboard
        ?.firstSuggestedProject
        ?.recommendation
        ?.text('task_id');

    final reviewId = activeId ?? suggestedId;

    return SingleChildScrollView(
      key: const ValueKey('today-workspace'),
      keyboardDismissBehavior:
          ScrollViewKeyboardDismissBehavior.onDrag,
      child: Center(
        child: ConstrainedBox(
          constraints: const BoxConstraints(
            maxWidth: OverviewGeometry.maximumWidth,
          ),
          child: Padding(
            padding: EdgeInsets.symmetric(
              horizontal: desktop
                  ? OverviewGeometry.desktopHorizontalPadding
                  : OverviewGeometry.mobileHorizontalPadding,
              vertical: desktop ? AppSpace.md : AppSpace.xxs,
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                OverviewHeader(
                  day: day,
                  onCreate: canCreate
                      ? () => _create(WorkspaceKind.task)
                      : null,
                  onRefresh: state.isLoading ? null : _refresh,
                  onEvidence: _openEvidence,
                ),
                SizedBox(height: gap),
                if (load == null ||
                    dashboard == null ||
                    currentData == null)
                  OverviewSurface(
                    child: state.isLoading
                        ? AppLoading(label: strings.loading)
                        : AppNotice(
                            title: strings.overviewUnavailable,
                            message: strings.overviewLoadFailed,
                            actionLabel: strings.retry,
                            onAction: _refresh,
                          ),
                  )
                else ...[
                  if (stale) ...[
                    OverviewSurface(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          AppStatus(
                            label: strings.overviewPreviousEvidence,
                            tone: StatusTone.warning,
                          ),
                          const SizedBox(height: AppSpace.xs),
                          Text(
                            strings.overviewRefreshRequired,
                            style: OverviewTypography.caption(context),
                          ),
                        ],
                      ),
                    ),
                    SizedBox(height: gap),
                  ],
                  _OverviewLayout(
                    desktop: desktop,
                    dark: dark,
                    gap: gap,
                    hero: OverviewHero(
                      dashboard: dashboard,
                      data: currentData,
                      canStart: canFocus,
                      busy: _busy,
                      onStart: stale || state.isLoading
                          ? null
                          : () => _startFocus(load, currentData),
                      onReview: reviewId == null
                          ? null
                          : () => _reviewTask(reviewId),
                      onOpenFocus: widget.onFocus,
                      onCreate: canCreate
                          ? () => _create(WorkspaceKind.task)
                          : null,
                    ),
                    summary: OverviewSummary(
                      data: currentData,
                      onEvidence: _openEvidence,
                      onCompleted: () => _openEvidence(
                        EvidenceSection.completed,
                      ),
                      onDue: () => _openEvidence(
                        EvidenceSection.due,
                      ),
                      onHistory: () => _openEvidence(
                        EvidenceSection.focus,
                      ),
                    ),
                    priorities: OverviewPriorities(
                      data: currentData,
                      onReview: (task) => _reviewTask(task.id),
                      onComplete: canComplete ? _complete : null,
                    ),
                    projects: OverviewProjects(
                      data: currentData,
                      onProject: _reviewProject,
                      onCreate: canCreateProject
                          ? () => _create(WorkspaceKind.project)
                          : null,
                    ),
                    schedule: OverviewSchedule(
                      data: currentData,
                      onTask: _reviewTask,
                    ),
                  ),
                ],
                SizedBox(height: gap),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class _OverviewLayout extends StatelessWidget {
  const _OverviewLayout({
    required this.desktop,
    required this.dark,
    required this.gap,
    required this.hero,
    required this.summary,
    required this.priorities,
    required this.projects,
    required this.schedule,
  });

  final bool desktop;
  final bool dark;
  final double gap;

  final Widget hero;
  final Widget summary;
  final Widget priorities;
  final Widget projects;
  final Widget schedule;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (desktop && dark)
          Row(
            key: const ValueKey('overview-dark-desktop-layout'),
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(flex: 51, child: hero),
              SizedBox(width: gap),
              Expanded(flex: 49, child: summary),
            ],
          )
        else ...[
          hero,
          SizedBox(height: gap),
          summary,
        ],
        SizedBox(height: gap),
        if (desktop)
          Row(
            key: const ValueKey('overview-desktop-panels'),
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(child: priorities),
              SizedBox(width: gap),
              Expanded(child: projects),
            ],
          )
        else ...[
          priorities,
          SizedBox(height: gap),
          projects,
        ],
        SizedBox(height: gap),
        schedule,
      ],
    );
  }
}
