import 'dart:async';
import 'dart:math' as math;

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/configuration/time_zone_preferences.dart';
import '../../../design_system/localization/localization_extension.dart';
import '../../../design_system/tokens/workspace_colors.dart';

import '../../planning/presentation/planning_dialog.dart';
import '../../tasks/application/task_workspace_data.dart';
import '../../workspace/application/workspace_changes.dart';
import '../../workspace/domain/workspace_record.dart';

import '../application/execution_repository.dart';
import '../application/focus_controller.dart';
import '../domain/execution_data.dart';

import 'execution_tools.dart' as tools;
import 'focus_controls.dart';
import 'focus_review_dialog.dart';
import 'focus_strings.dart';
import 'focus_timer.dart';

export 'execution_tools.dart' show ExecutionSection;

enum _FocusMenu {
  task,
  duration,
  reset,
  upcoming,
  history,
  tools,
  refresh,
}

class FocusScreen extends ConsumerStatefulWidget {
  const FocusScreen({super.key});

  @override
  ConsumerState<FocusScreen> createState() {
    return _FocusScreenState();
  }
}

class _FocusScreenState extends ConsumerState<FocusScreen> {
  String? _selectedTaskId;
  String? _upcomingTaskId;

  int? _customMinutes;

  bool _customDuration = false;
  bool _busy = false;
  bool _visible = false;

  static const int _defaultMinutes = 25;

  FocusController get _controller {
    return ref.read(focusControllerProvider);
  }

  ExecutionRepository get _repository {
    return ref.read(executionRepositoryProvider);
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();

    final visible = TickerMode.of(context);

    if (visible && !_visible) {
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (!mounted || !TickerMode.of(context)) {
          return;
        }

        final controller = _controller;

        if (!_repository.supports('focus.list')) {
          return;
        }

        if (!controller.busy &&
            !controller.ownsLease) {
          unawaited(controller.refresh());
        }
      });
    }

    _visible = visible;
  }

  void _message(String message) {
    if (!mounted) {
      return;
    }

    final messenger = ScaffoldMessenger.maybeOf(context);

    messenger?.hideCurrentSnackBar();

    messenger?.showSnackBar(
      SnackBar(content: Text(message)),
    );
  }

  Future<void> _refresh() async {
    if (_busy || _controller.busy) {
      return;
    }

    ref.invalidate(taskWorkspaceProvider);

    if (!_controller.ownsLease) {
      await _controller.refresh();
    }

    if (!mounted) {
      return;
    }

    if (_controller.error != null) {
      _message(FocusStrings.of(context).loadingFailed);
    }
  }

  Future<void> _guard(
    Future<void> Function() operation,
  ) async {
    if (_busy || !mounted) {
      return;
    }

    final failure = FocusStrings.of(context).updateFailed;

    setState(() {
      _busy = true;
    });

    try {
      await operation();
    } catch (_) {
      if (mounted) {
        _message(failure);
      }
    } finally {
      if (mounted) {
        setState(() {
          _busy = false;
        });
      }
    }
  }

  List<WorkspaceRecord> _eligible(
    TaskWorkspaceData? data,
  ) {
    if (data == null) {
      return const [];
    }

    final result = data.tasks.where((task) {
      return !task.archived &&
          task.revision != null &&
          (task.status == 'ready' ||
              task.status == 'in_progress');
    }).toList();

    result.sort((a, b) {
      final activeA = a.status == 'in_progress' ? 0 : 1;
      final activeB = b.status == 'in_progress' ? 0 : 1;

      final status = activeA.compareTo(activeB);

      if (status != 0) {
        return status;
      }

      final priority = taskPriority(b).compareTo(
        taskPriority(a),
      );

      if (priority != 0) {
        return priority;
      }

      final title = a.title.toLowerCase().compareTo(
        b.title.toLowerCase(),
      );

      return title != 0
          ? title
          : a.id.compareTo(b.id);
    });

    return result;
  }

  WorkspaceRecord? _find(
    Iterable<WorkspaceRecord> tasks,
    String? id,
  ) {
    if (id == null) {
      return null;
    }

    for (final task in tasks) {
      if (task.id == id) {
        return task;
      }
    }

    return null;
  }

  WorkspaceRecord? _current(
    List<WorkspaceRecord> tasks,
    FocusSession? session,
  ) {
    if (session != null) {
      return _find(tasks, session.taskId);
    }

    return _find(tasks, _selectedTaskId) ??
        (tasks.isEmpty ? null : tasks.first);
  }

  WorkspaceRecord? _upcoming(
    List<WorkspaceRecord> tasks,
    String? currentId,
  ) {
    final alternatives = tasks
        .where((task) => task.id != currentId)
        .toList();

    return _find(alternatives, _upcomingTaskId) ??
        (alternatives.isEmpty ? null : alternatives.first);
  }

  int? _duration(WorkspaceRecord? task) {
    if (_customDuration) {
      return _customMinutes;
    }

    if (task == null) {
      return _defaultMinutes;
    }

    final estimate = taskEffortMinutes(task);

    if (estimate == null ||
        estimate < 1 ||
        estimate > ExecutionLimits.maximumMinutes) {
      return _defaultMinutes;
    }

    return estimate;
  }

  void _resetDuration() {
    setState(() {
      _customDuration = false;
      _customMinutes = null;
    });
  }

  Future<void> _chooseTask(
    TaskWorkspaceData data, {
    required bool upcoming,
  }) async {
    if (_busy) {
      return;
    }

    final controller = _controller;

    if (!upcoming && controller.session != null) {
      _message(
        FocusStrings.of(context).switchAfterEnding,
      );

      return;
    }

    final tasks = _eligible(data);

    final current = _current(
      tasks,
      controller.session,
    );

    final currentId = controller.session?.taskId ??
        current?.id;

    final candidates = tasks.where((task) {
      return !upcoming || task.id != currentId;
    }).toList();

    if (candidates.isEmpty) {
      _message(
        upcoming
            ? FocusStrings.of(context).noUpcoming
            : FocusStrings.of(context).noTasks,
      );

      return;
    }

    final selected = await showModalBottomSheet<String>(
      context: context,
      useSafeArea: true,
      isScrollControlled: true,
      showDragHandle: true,
      builder: (context) {
        final strings = FocusStrings.of(context);

        return SafeArea(
          child: FractionallySizedBox(
            heightFactor: .76,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Padding(
                  padding: const EdgeInsets.fromLTRB(
                    20,
                    0,
                    12,
                    8,
                  ),
                  child: Row(
                    children: [
                      Expanded(
                        child: Text(
                          upcoming
                              ? strings.chooseNext
                              : strings.chooseTask,
                          style: Theme.of(context)
                              .textTheme
                              .titleLarge,
                        ),
                      ),
                      IconButton(
                        tooltip: context.l10n.close,
                        onPressed: () {
                          Navigator.of(context).pop();
                        },
                        icon: const Icon(
                          Icons.close_rounded,
                        ),
                      ),
                    ],
                  ),
                ),
                Expanded(
                  child: ListView.builder(
                    key: const ValueKey('focus-task-list'),
                    padding: const EdgeInsets.fromLTRB(
                      12,
                      0,
                      12,
                      20,
                    ),
                    itemCount: candidates.length,
                    itemBuilder: (context, index) {
                      final task = candidates[index];

                      final project = data.projectName(task);

                      final estimate = taskEffortMinutes(task);

                      final subtitle = [
                        project ?? strings.noProject,
                        if (estimate != null)
                          context.l10n.shortMinutes(estimate),
                        task.status == 'in_progress'
                            ? context.l10n.inProgress
                            : context.l10n.ready,
                      ].join('  ·  ');

                      final selectedId = upcoming
                          ? _upcomingTaskId
                          : currentId;

                      return ListTile(
                        key: ValueKey(
                          'focus-task-${task.id}',
                        ),
                        selected: task.id == selectedId,
                        selectedTileColor:
                            WorkspaceColors.of(context)
                                .greenSoft,
                        shape: RoundedRectangleBorder(
                          borderRadius:
                              BorderRadius.circular(13),
                        ),
                        title: Text(
                          task.title,
                          maxLines: 2,
                          overflow: TextOverflow.ellipsis,
                        ),
                        subtitle: Text(
                          subtitle,
                          maxLines: 2,
                          overflow: TextOverflow.ellipsis,
                        ),
                        trailing: task.id == selectedId
                            ? Icon(
                                Icons.check_rounded,
                                color: WorkspaceColors.of(
                                  context,
                                ).green,
                              )
                            : null,
                        onTap: () {
                          Navigator.of(context).pop(task.id);
                        },
                      );
                    },
                  ),
                ),
              ],
            ),
          ),
        );
      },
    );

    if (!mounted || selected == null) {
      return;
    }

    if (!upcoming && _controller.session != null) {
      return;
    }

    setState(() {
      if (upcoming) {
        _upcomingTaskId = selected;
      } else {
        _selectedTaskId = selected;

        if (_upcomingTaskId == selected) {
          _upcomingTaskId = null;
        }

        _customDuration = false;
        _customMinutes = null;
      }
    });
  }

  Future<void> _chooseDuration(
    WorkspaceRecord? task,
  ) async {
    if (_busy || _controller.session != null) {
      return;
    }

    final strings = FocusStrings.of(context);
    final l10n = context.l10n;

    final current = _duration(task);

    final result = await showPlanningDialog(
      context,
      title: strings.duration,
      message: strings.durationHint,
      confirmLabel: l10n.planApply,
      fields: [
        PlanningField(
          key: 'planned_minutes',
          label: strings.minutes,
          initial: current?.toString() ?? '',
          required: false,
        ),
      ],
    );

    if (!mounted ||
        result == null ||
        _controller.session != null) {
      return;
    }

    try {
      final minutes = optionalExecutionMinutes(
        result['planned_minutes'],
        minimum: 1,
      );

      setState(() {
        _customDuration = true;
        _customMinutes = minutes;
      });
    } on FormatException {
      _message(strings.invalidDuration);
    }
  }

  Future<void> _start(WorkspaceRecord task) async {
    final controller = _controller;

    if (_busy ||
        controller.busy ||
        !controller.loaded ||
        !controller.foreground ||
        controller.session != null) {
      return;
    }

    final l10n = context.l10n;
    final minutes = _duration(task);

    await _guard(() async {
      final current = await _repository.task(task.id);

      if (!mounted) {
        return;
      }

      final status = current.optionalText('status');

      if (current.text('id') != task.id ||
          current.number('revision') != task.revision ||
          current['deleted_at'] != null ||
          current['archived_at'] != null ||
          (status != 'ready' &&
              status != 'in_progress')) {
        ref.invalidate(taskWorkspaceProvider);

        _message(l10n.overviewTaskChanged);

        return;
      }

      if (controller.session != null ||
          !controller.foreground ||
          !controller.loaded ||
          controller.busy) {
        return;
      }

      final started = await controller.start(
        taskId: task.id,
        taskRevision: task.revision!,
        plannedMinutes: minutes,
      );

      if (!mounted) {
        return;
      }

      if (!started) {
        _message(l10n.overviewFocusFailed);
        return;
      }

      setState(() {
        _selectedTaskId = task.id;
      });
    });
  }

  Future<void> _transition(String action) async {
    final controller = _controller;

    if (_busy || !controller.canControl) {
      return;
    }

    final failure = FocusStrings.of(context).updateFailed;

    await _guard(() async {
      final changed = await controller.change(action);

      if (!changed && mounted) {
        _message(failure);
      }
    });
  }

  Future<void> _end() async {
    final controller = _controller;

    final session = controller.session;

    if (_busy ||
        session == null ||
        !controller.canControl) {
      return;
    }

    final strings = FocusStrings.of(context);
    final l10n = context.l10n;

    final confirmation = await showPlanningDialog(
      context,
      title: strings.endTitle,
      message: strings.endDescription,
      confirmLabel: l10n.endFocus,
      fields: const [],
    );

    if (!mounted ||
        confirmation == null ||
        controller.session?.id != session.id ||
        !controller.canControl) {
      return;
    }

    await _guard(() async {
      final ended = await controller.change('end');

      if (!mounted) {
        return;
      }

      if (!ended) {
        _message(strings.updateFailed);
        return;
      }

      FocusSession? closed;

      for (final item in controller.history) {
        if (item.id == session.id &&
            !item.status.active) {
          closed = item;
          break;
        }
      }

      setState(() {
        _selectedTaskId = _upcomingTaskId ??
            session.taskId;

        _upcomingTaskId = null;
        _customDuration = false;
        _customMinutes = null;
      });

      if (closed != null &&
          _repository.supports('focus.reviews') &&
          _repository.supports('focus.review')) {
        await _review(closed);
      }
    });
  }

  Future<void> _review(FocusSession session) async {
    final strings = FocusStrings.of(context);

    try {
      final saved = await showFocusReviewDialog(
        context,
        _repository,
        session,
      );

      if (!mounted || !saved) {
        return;
      }

      ref.read(
        workspaceChangesProvider.notifier,
      ).changed();

      _message(strings.reviewSaved);
    } catch (_) {
      if (mounted) {
        _message(strings.reviewFailed);
      }
    }
  }

  Future<void> _history(
    TaskWorkspaceData? data,
  ) async {
    final controller = _controller;

    final history = controller.history
        .where((entry) => !entry.status.active)
        .toList();

    final selected = await showModalBottomSheet<FocusSession>(
      context: context,
      showDragHandle: true,
      useSafeArea: true,
      isScrollControlled: true,
      builder: (context) {
        final strings = FocusStrings.of(context);

        return SafeArea(
          child: FractionallySizedBox(
            heightFactor: .72,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Padding(
                  padding: const EdgeInsets.fromLTRB(
                    20,
                    0,
                    12,
                    8,
                  ),
                  child: Row(
                    children: [
                      Expanded(
                        child: Text(
                          strings.sessionHistory,
                          style: Theme.of(context)
                              .textTheme
                              .titleLarge,
                        ),
                      ),
                      IconButton(
                        tooltip: context.l10n.close,
                        icon: const Icon(Icons.close_rounded),
                        onPressed: () {
                          Navigator.of(context).pop();
                        },
                      ),
                    ],
                  ),
                ),
                Expanded(
                  child: history.isEmpty
                      ? Center(
                          child: Text(strings.emptyHistory),
                        )
                      : ListView.builder(
                          padding: const EdgeInsets.symmetric(
                            horizontal: 10,
                          ),
                          itemCount: history.length,
                          itemBuilder: (context, index) {
                            final session = history[index];

                            final task = _find(
                              data?.tasks ?? const [],
                              session.taskId,
                            );

                            final date =
                                displayInstantInDefaultZone(
                              context,
                              session.startedAt
                                  .toIso8601String(),
                            );

                            final duration = executionClock(
                              session.recordedEffort,
                            );

                            final state = session.status ==
                                    FocusSessionStatus.ended
                                ? strings.ended
                                : strings.interrupted;

                            return ListTile(
                              key: ValueKey(
                                'focus-history-${session.id}',
                              ),
                              title: Text(
                                task?.title ??
                                    context.l10n.unknown,
                                maxLines: 2,
                                overflow:
                                    TextOverflow.ellipsis,
                              ),
                              subtitle: Text(
                                '$date\n$duration · $state',
                              ),
                              isThreeLine: true,
                              trailing: const Icon(
                                Icons.chevron_right_rounded,
                              ),
                              onTap: () {
                                Navigator.of(context)
                                    .pop(session);
                              },
                            );
                          },
                        ),
                ),
              ],
            ),
          ),
        );
      },
    );

    if (!mounted || selected == null) {
      return;
    }

    await _guard(() => _review(selected));
  }

  Future<void> _advancedTools() async {
    await Navigator.of(context).push<void>(
      MaterialPageRoute<void>(
        builder: (context) {
          return Scaffold(
            appBar: AppBar(
              title: Text(
                FocusStrings.of(context).advanced,
              ),
            ),
            body: const SafeArea(
              child: Padding(
                padding: EdgeInsets.all(16),
                child: tools.FocusScreen(),
              ),
            ),
          );
        },
      ),
    );

    if (mounted) {
      await _refresh();
    }
  }

  Future<void> _more(
    TaskWorkspaceData? data,
    WorkspaceRecord? task,
  ) async {
    if (_busy) {
      return;
    }

    final active = _controller.session != null;

    final selected = await showModalBottomSheet<_FocusMenu>(
      context: context,
      useSafeArea: true,
      showDragHandle: true,
      builder: (context) {
        final strings = FocusStrings.of(context);

        Widget item(
          _FocusMenu value,
          IconData icon,
          String title, {
          String? subtitle,
        }) {
          return ListTile(
            key: ValueKey('focus-menu-${value.name}'),
            leading: Icon(icon),
            title: Text(title),
            subtitle:
                subtitle == null ? null : Text(subtitle),
            onTap: () {
              Navigator.of(context).pop(value);
            },
          );
        }

        return SafeArea(
          child: ListView(
            shrinkWrap: true,
            padding: const EdgeInsets.fromLTRB(
              10,
              0,
              10,
              12,
            ),
            children: [
              if (!active && data != null)
                item(
                  _FocusMenu.task,
                  Icons.task_alt_rounded,
                  strings.chooseTask,
                ),
              if (!active)
                item(
                  _FocusMenu.duration,
                  Icons.timer_outlined,
                  strings.duration,
                ),
              if (!active && _customDuration)
                item(
                  _FocusMenu.reset,
                  Icons.restart_alt_rounded,
                  strings.resetDuration,
                ),
              if (data != null)
                item(
                  _FocusMenu.upcoming,
                  Icons.playlist_play_rounded,
                  strings.chooseNext,
                ),
              item(
                _FocusMenu.history,
                Icons.history_rounded,
                strings.sessionHistory,
              ),
              item(
                _FocusMenu.tools,
                Icons.tune_rounded,
                strings.advanced,
                subtitle: strings.advancedDescription,
              ),
              item(
                _FocusMenu.refresh,
                Icons.refresh_rounded,
                strings.refresh,
              ),
            ],
          ),
        );
      },
    );

    if (!mounted || selected == null) {
      return;
    }

    switch (selected) {
      case _FocusMenu.task:
        if (data != null) {
          await _chooseTask(data, upcoming: false);
        }

      case _FocusMenu.duration:
        await _chooseDuration(task);

      case _FocusMenu.reset:
        _resetDuration();

      case _FocusMenu.upcoming:
        if (data != null) {
          await _chooseTask(data, upcoming: true);
        }

      case _FocusMenu.history:
        await _history(data);

      case _FocusMenu.tools:
        await _advancedTools();

      case _FocusMenu.refresh:
        await _refresh();
    }
  }

  Widget _notice({
    required String title,
    String? description,
    bool retry = false,
    bool toolsAvailable = false,
  }) {
    return Center(
      child: SingleChildScrollView(
        child: Padding(
          padding: const EdgeInsets.all(20),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Icon(
                Icons.adjust_rounded,
                size: 42,
                color: WorkspaceColors.of(context).green,
              ),
              const SizedBox(height: 16),
              Text(
                title,
                textAlign: TextAlign.center,
                style: Theme.of(context).textTheme.titleLarge,
              ),
              if (description != null) ...[
                const SizedBox(height: 10),
                Text(
                  description,
                  textAlign: TextAlign.center,
                  style: Theme.of(context).textTheme.bodyMedium,
                ),
              ],
              const SizedBox(height: 16),
              Wrap(
                alignment: WrapAlignment.center,
                spacing: 10,
                children: [
                  if (retry)
                    TextButton.icon(
                      key: const ValueKey('focus-retry'),
                      onPressed: _refresh,
                      icon: const Icon(Icons.refresh_rounded),
                      label: Text(context.l10n.retry),
                    ),
                  if (toolsAvailable)
                    TextButton.icon(
                      onPressed: () => _more(null, null),
                      icon: const Icon(Icons.more_horiz_rounded),
                      label: Text(
                        FocusStrings.of(context).more,
                      ),
                    ),
                ],
              ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _workspace({
    required FocusController controller,
    required TaskWorkspaceData? data,
    required WorkspaceRecord? task,
    required WorkspaceRecord? upcoming,
    required String title,
  }) {
    final l10n = context.l10n;
    final strings = FocusStrings.of(context);

    final session = controller.session;
    final active = session != null;

    final paused =
        session?.status == FocusSessionStatus.paused;

    final project = task == null
        ? l10n.currentFocus
        : data?.projectName(task) ?? strings.noProject;

    final canStart = !active &&
        task != null &&
        controller.loaded &&
        controller.foreground &&
        !controller.busy &&
        !_busy &&
        _repository.supports('focus.start');

    final canControl = active &&
        controller.canControl &&
        !_busy;

    return LayoutBuilder(
      builder: (context, constraints) {
        final width = constraints.maxWidth;
        final height = constraints.maxHeight;

        if (width <= 0 || height <= 0) {
          return const SizedBox.shrink();
        }

        final desktop = width >= 760;

        final textScale = MediaQuery.textScalerOf(
          context,
        ).scale(16) / 16;

        final scale = math.min(
          1.45,
          math.max(1.0, textScale),
        );

        final usableWidth = width * (desktop ? .86 : .94);

        final heightBudget =
            height / (1 + (scale - 1) * .68);

        final targetDiameter = math.min(
          usableWidth * (desktop ? .50 : .78),
          heightBudget * (desktop ? .54 : .45),
        );

        final minimumDiameter = math.min(
          usableWidth * .72,
          168.0,
        );

        final diameter = targetDiameter
            .clamp(
              minimumDiameter,
              math.max(
                minimumDiameter,
                usableWidth * .92,
              ),
            )
            .toDouble();

        final titleSize = (diameter *
                (desktop ? .105 : .109))
            .clamp(19.0, 42.0)
            .toDouble();

        final projectSize = (diameter * .055)
            .clamp(12.0, 18.0)
            .toDouble();

        final upcomingSize = (diameter * .057)
            .clamp(13.0, 19.0)
            .toDouble();

        final smallGap = (height * .008)
            .clamp(3.0, 10.0)
            .toDouble();

        final largeGap = (height * .032)
            .clamp(12.0, 38.0)
            .toDouble();

        final contentWidth = math.min(
          width,
          math.max(
            diameter * 2.1,
            width * (desktop ? .52 : .95),
          ),
        );

        return SingleChildScrollView(
          key: const ValueKey('focus-scroll'),
          physics: const ClampingScrollPhysics(),
          child: ConstrainedBox(
            constraints: BoxConstraints(
              minHeight: height,
            ),
            child: Center(
              child: SizedBox(
                width: contentWidth,
                child: Padding(
                  padding: EdgeInsets.symmetric(
                    vertical: smallGap,
                  ),
                  child: Column(
                    key: const ValueKey('focus-content'),
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      FocusProjectSelector(
                        title: project,
                        fontSize: projectSize,
                        onPressed: data == null || _busy
                            ? null
                            : () => _chooseTask(
                                  data,
                                  upcoming: active,
                                ),
                      ),

                      Padding(
                        padding: const EdgeInsets.symmetric(
                          horizontal: 12,
                        ),
                        child: Text(
                          title,
                          key: const ValueKey(
                            'focus-task-title',
                          ),
                          textAlign: TextAlign.center,
                          maxLines: 3,
                          overflow: TextOverflow.ellipsis,
                          style: TextStyle(
                            fontSize: titleSize,
                            height: 1.14,
                            fontWeight: FontWeight.w400,
                            letterSpacing: -titleSize * .025,
                            color: Theme.of(context)
                                .colorScheme
                                .onSurface,
                          ),
                        ),
                      ),

                      SizedBox(height: largeGap),

                      FocusTimer(
                        controller: controller,
                        diameter: diameter,
                        plannedMinutes: _duration(task),
                        onConfigure: active || _busy
                            ? null
                            : () => _chooseDuration(task),
                      ),

                      SizedBox(
                        height: math.max(
                          smallGap,
                          diameter * .055,
                        ),
                      ),

                      FocusControls(
                        timerDiameter: diameter,
                        active: active,
                        paused: paused,
                        onPrimary: active
                            ? canControl
                                ? () => _transition(
                                      paused
                                          ? 'resume'
                                          : 'pause',
                                    )
                                : null
                            : canStart
                                ? () => _start(task)
                                : null,
                        onStop: canControl
                            ? _end
                            : null,
                        onMore: _busy
                            ? null
                            : () => _more(data, task),
                        onDuration: active || _busy
                            ? null
                            : () => _chooseDuration(task),
                      ),

                      SizedBox(height: smallGap),

                      if (active && !controller.ownsLease)
                        Padding(
                          key: const ValueKey(
                            'focus-ownership-warning',
                          ),
                          padding: const EdgeInsets.symmetric(
                            horizontal: 18,
                            vertical: 6,
                          ),
                          child: Column(
                            children: [
                              Text(
                                strings.sessionUnavailable,
                                textAlign: TextAlign.center,
                                style: Theme.of(context)
                                    .textTheme
                                    .bodySmall,
                              ),
                              TextButton(
                                onPressed: controller.busy
                                    ? null
                                    : _refresh,
                                child: Text(l10n.refresh),
                              ),
                            ],
                          ),
                        ),

                      FocusUpcoming(
                        title: upcoming?.title,
                        fontSize: upcomingSize,
                        onPressed: upcoming == null ||
                                data == null ||
                                _busy
                            ? null
                            : () => _chooseTask(
                                  data,
                                  upcoming: true,
                                ),
                      ),
                    ],
                  ),
                ),
              ),
            ),
          ),
        );
      },
    );
  }

  @override
  Widget build(BuildContext context) {
    if (!TickerMode.of(context)) {
      return const SizedBox.shrink();
    }

    final strings = FocusStrings.of(context);

    final controller = ref.watch(focusControllerProvider);

    final repository = ref.watch(
      executionRepositoryProvider,
    );

    if (!repository.supports('focus.list')) {
      return _notice(
        title: strings.nativeUnavailable,
      );
    }

    final workspace = ref.watch(taskWorkspaceProvider);

    final data = workspace.asData?.value;

    final session = controller.session;

    if (!controller.loaded && session == null) {
      if (controller.error != null) {
        return _notice(
          title: strings.loadingFailed,
          retry: true,
        );
      }

      return Center(
        child: CircularProgressIndicator(
          semanticsLabel: context.l10n.loading,
        ),
      );
    }

    if (session == null && data == null) {
      if (workspace.hasError) {
        return _notice(
          title: strings.loadingFailed,
          retry: true,
          toolsAvailable: true,
        );
      }

      return Center(
        child: CircularProgressIndicator(
          semanticsLabel: context.l10n.loading,
        ),
      );
    }

    final tasks = _eligible(data);

    final task = _current(tasks, session);

    if (task == null && session == null) {
      return _notice(
        title: strings.noTasks,
        description: strings.noTasksDescription,
        retry: true,
        toolsAvailable: true,
      );
    }

    final upcoming = _upcoming(
      tasks,
      session?.taskId ?? task?.id,
    );

    String title = task?.title ?? context.l10n.currentFocus;

    if (session != null && task == null) {
      final activeTask = ref.watch(
        executionTaskProvider(session.taskId),
      );

      title = activeTask.asData?.value
              .optionalText('title') ??
          context.l10n.currentFocus;
    }

    return _workspace(
      controller: controller,
      data: data,
      task: task,
      upcoming: upcoming,
      title: title,
    );
  }
}
