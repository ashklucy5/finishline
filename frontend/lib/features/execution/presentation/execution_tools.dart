import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/native/workspace_api.dart';
import '../../../design_system/components/controls.dart';
import '../../../design_system/components/feedback.dart';
import '../../../design_system/components/section_navigation.dart';
import '../../../design_system/motion/motion_policy.dart';
import '../../../design_system/tokens/geometry.dart';
import '../../../design_system/tokens/icons.dart';
import '../../planning/presentation/planning_dialog.dart';
import '../../workspace/presentation/workspace_screen.dart'
    show workspaceChangesProvider;
import '../application/execution_repository.dart';
import '../application/focus_controller.dart';
import '../domain/execution_data.dart';
import 'execution_components.dart';
import 'execution_insights.dart';
import 'execution_reminders.dart';
import 'execution_review.dart';

enum ExecutionSection {
  focus('Focus'),
  history('History'),
  commitments('Commitments'),
  reminders('Reminders'),
  insights('Insights');

  const ExecutionSection(this.label);

  final String label;
}

class FocusScreen extends ConsumerStatefulWidget {
  const FocusScreen({super.key});

  @override
  ConsumerState<FocusScreen> createState() => _FocusScreenState();
}

class _FocusScreenState extends ConsumerState<FocusScreen> {
  ExecutionSection _section = ExecutionSection.focus;

  bool _visible = false;
  bool _busy = false;

  Object? _error;

  String _taskStatus = 'ready';
  String? _observedActiveSession;

  int _page = 0;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();

    final visible = TickerMode.of(context);

    if (visible && !_visible) {
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (!mounted || !TickerMode.of(context)) {
          return;
        }

        final controller = ref.read(focusControllerProvider);

        if (!controller.busy) {
          controller.refresh();
        }
      });
    }

    _visible = visible;
  }

  Future<void> _run(
    Future<bool> Function(ExecutionRepository repository) operation,
  ) async {
    if (_busy) {
      return;
    }

    setState(() {
      _busy = true;
      _error = null;
    });

    try {
      final changed = await operation(ref.read(executionRepositoryProvider));

      if (changed && mounted) {
        ref.read(workspaceChangesProvider.notifier).changed();

        await ref.read(focusControllerProvider).refresh();
      }
    } catch (error) {
      if (mounted) {
        setState(() {
          _error = error;
        });
      }
    } finally {
      if (mounted) {
        setState(() {
          _busy = false;
        });
      }
    }
  }

  Future<void> _start(ExecutionMap task, {String? commitmentId}) async {
    final estimate = task.optionalObject('estimate');

    final values = await showPlanningDialog(
      context,
      title: 'Start focus',
      message:
          'Focus on ${task.text('title')}.\n\n'
          'Active effort is recorded by the local engine. '
          'Ending this session does not automatically '
          'complete the task.',
      confirmLabel: 'Start focus',
      fields: [
        PlanningField(
          key: 'planned_minutes',
          label: 'Planned focus minutes',
          initial: estimate?.optionalNumber('likely_minutes')?.toString() ?? '',
          required: false,
        ),
      ],
    );

    if (values == null || !mounted) {
      return;
    }

    await _run((_) async {
      final minutes = optionalExecutionMinutes(
        values['planned_minutes'],
        minimum: 1,
      );

      return ref
          .read(focusControllerProvider)
          .start(
            taskId: task.text('id'),
            taskRevision: task.number('revision'),
            commitmentId: commitmentId,
            plannedMinutes: minutes,
          );
    });
  }

  Future<void> _startCommitment(ExecutionMap commitment) async {
    await _run((repository) async {
      final task = await repository.task(commitment.text('task_id'));

      if (!mounted) {
        return false;
      }

      // Starting focus opens its own explicit review.
      // Release this UI operation before opening it.
      setState(() {
        _busy = false;
      });

      await _start(task, commitmentId: commitment.text('id'));

      return false;
    });
  }

  Future<void> _finishFocus(FocusController controller) async {
    final result = await showPlanningDialog(
      context,
      title: 'End focus session?',
      message:
          'The native engine will close this session '
          'and preserve recorded active effort. '
          'Review the outcome afterward.',
      confirmLabel: 'End session',
      fields: const [],
    );

    if (result == null || !mounted) {
      return;
    }

    final ended = await controller.change('end');

    if (ended && mounted) {
      setState(() {
        _section = ExecutionSection.history;
      });
    }
  }

  Widget _activeSession(FocusController controller) {
    final session = controller.session!;

    return ExecutionPanel(
      title: 'Current focus',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ExecutionTaskTitle(taskId: session.taskId, prominent: true),

          const SizedBox(height: AppSpace.sm),

          Align(
            alignment: Alignment.centerLeft,
            child: ExecutionStatus(status: session.status.name),
          ),

          const SizedBox(height: AppSpace.xxl),

          FocusClock(controller: controller),

          const SizedBox(height: AppSpace.xxl),

          if (!controller.ownsLease)
            const AppNotice(
              title: 'Session ownership unavailable',
              message:
                  'This session is not controlled '
                  'by the current runtime connection. '
                  'Reload after native recovery.',
              icon: Icons.lock_outline,
            )
          else
            Wrap(
              alignment: WrapAlignment.center,
              spacing: AppSpace.sm,
              runSpacing: AppSpace.sm,
              children: [
                if (session.status == FocusSessionStatus.running)
                  AppButton(
                    label: 'Pause',
                    icon: Icons.pause,
                    onPressed: _busy || !controller.canControl
                        ? null
                        : () {
                            controller.change('pause');
                          },
                  ),

                if (session.status == FocusSessionStatus.paused)
                  AppButton(
                    label: 'Resume',
                    icon: Icons.play_arrow,
                    onPressed: _busy || !controller.canControl
                        ? null
                        : () {
                            controller.change('resume');
                          },
                  ),

                AppButton(
                  label: 'End session',
                  icon: Icons.stop_outlined,
                  variant: AppButtonVariant.secondary,
                  onPressed: _busy || !controller.canControl
                      ? null
                      : () => _finishFocus(controller),
                ),
              ],
            ),
        ],
      ),
    );
  }

  Widget _taskTile(ExecutionMap task, FocusController controller) {
    final estimate = task.optionalObject('estimate');

    final minutes = estimate?.optionalNumber('likely_minutes');

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          task.text('title'),
          style: Theme.of(context).textTheme.titleMedium,
        ),

        const SizedBox(height: AppSpace.xs),

        Wrap(
          spacing: AppSpace.sm,
          runSpacing: AppSpace.xs,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            ExecutionStatus(status: task.text('status')),

            Text(
              minutes == null
                  ? 'Estimate unavailable'
                  : '$minutes min estimated',
            ),
          ],
        ),

        const SizedBox(height: AppSpace.sm),

        Wrap(
          spacing: AppSpace.sm,
          runSpacing: AppSpace.xs,
          children: [
            AppButton(
              label: 'Start focus',
              emphasized: true,
              icon: AppIcons.play,
              onPressed:
                  _busy ||
                      controller.busy ||
                      !controller.loaded ||
                      !controller.foreground ||
                      controller.session != null
                  ? null
                  : () => _start(task),
            ),

            AppButton(
              label: 'Estimate',
              variant: AppButtonVariant.secondary,
              onPressed: _busy
                  ? null
                  : () => _run((repository) async {
                      await showExecutionEstimate(
                        context,
                        repository,
                        task.text('id'),
                      );

                      return false;
                    }),
            ),

            AppButton(
              label: 'Remind',
              variant: AppButtonVariant.secondary,
              icon: Icons.notifications_outlined,
              onPressed: _busy
                  ? null
                  : () => _run(
                      (repository) => createExecutionReminder(
                        context,
                        repository,
                        task.text('id'),
                      ),
                    ),
            ),
          ],
        ),

        const Divider(),
      ],
    );
  }

  Widget _taskPicker(FocusController controller) {
    final query = ExecutionTaskQuery(status: _taskStatus, page: _page);

    final tasks = ref.watch(executionTasksProvider(query));

    return ExecutionPanel(
      title: 'Choose next task',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Wrap(
            spacing: AppSpace.xs,
            runSpacing: AppSpace.xs,
            children: [
              for (final option in const {
                'ready': 'Ready',
                'in_progress': 'In progress',
              }.entries)
                ChoiceChip(
                  label: Text(option.value),
                  selected: _taskStatus == option.key,
                  onSelected: _busy
                      ? null
                      : (_) {
                          setState(() {
                            _taskStatus = option.key;
                            _page = 0;
                          });
                        },
                ),
            ],
          ),

          const SizedBox(height: AppSpace.md),

          tasks.when(
            data: (items) {
              if (items.isEmpty && _page == 0) {
                return const AppNotice(
                  title: 'No tasks available',
                  message:
                      'Create or prepare executable work '
                      'from the Tasks workspace.',
                  icon: Icons.task_alt,
                );
              }

              return Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  for (final task in items) _taskTile(task, controller),

                  Wrap(
                    alignment: WrapAlignment.end,
                    crossAxisAlignment: WrapCrossAlignment.center,
                    spacing: AppSpace.sm,
                    runSpacing: AppSpace.xs,
                    children: [
                      AppIconButton(
                        icon: Icons.chevron_left,
                        label: 'Previous task page',
                        onPressed: _page > 0 && !_busy
                            ? () {
                                setState(() {
                                  _page--;
                                });
                              }
                            : null,
                      ),

                      Text('Page ${_page + 1}'),

                      AppIconButton(
                        icon: Icons.chevron_right,
                        label: 'Next task page',
                        onPressed:
                            items.length == ExecutionLimits.pageSize && !_busy
                            ? () {
                                setState(() {
                                  _page++;
                                });
                              }
                            : null,
                      ),
                    ],
                  ),
                ],
              );
            },

            loading: () => const AppLoading(label: 'Loading executable tasks…'),

            error: (error, _) => ExecutionError(
              error: error,
              onRetry: () {
                ref.invalidate(executionTasksProvider(query));
              },
            ),
          ),
        ],
      ),
    );
  }

  Widget _focus(FocusController controller) {
    if (controller.session != null) {
      return _activeSession(controller);
    }

    if (!controller.loaded) {
      if (controller.error case final error?) {
        return ExecutionError(error: error, onRetry: controller.refresh);
      }

      return const AppLoading(label: 'Loading focus workspace…');
    }

    return _taskPicker(controller);
  }

  Widget _history(FocusController controller) {
    if (!controller.loaded && controller.history.isEmpty) {
      if (controller.error case final error?) {
        return ExecutionError(error: error, onRetry: controller.refresh);
      }

      return const AppLoading(label: 'Loading session history…');
    }

    final history = controller.history
        .where((session) => !session.status.active)
        .toList();

    return ExecutionPanel(
      title: 'Focus history',
      child: history.isEmpty
          ? const AppNotice(
              title: 'No completed sessions',
              message:
                  'Your recorded focus sessions will '
                  'appear here after they end.',
              icon: Icons.history,
            )
          : Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                for (final session in history) ...[
                  ExecutionTaskTitle(taskId: session.taskId),

                  const SizedBox(height: AppSpace.xs),

                  Wrap(
                    spacing: AppSpace.sm,
                    runSpacing: AppSpace.xs,
                    crossAxisAlignment: WrapCrossAlignment.center,
                    children: [
                      ExecutionStatus(status: session.status.name),
                      Text(executionDuration(session.activeMillis)),
                      Text(executionTimestamp(session.startedAt)),
                    ],
                  ),

                  const SizedBox(height: AppSpace.sm),

                  Wrap(
                    spacing: AppSpace.sm,
                    runSpacing: AppSpace.xs,
                    children: [
                      AppButton(
                        label: 'Review session',
                        onPressed: _busy
                            ? null
                            : () => _run(
                                (repository) => reviewFocusSession(
                                  context,
                                  repository,
                                  session,
                                ),
                              ),
                      ),

                      AppButton(
                        label: 'Review accountability',
                        variant: AppButtonVariant.secondary,
                        onPressed: _busy
                            ? null
                            : () => _run(
                                (repository) => reviewExecutionAccountability(
                                  context,
                                  repository,
                                  session.taskId,
                                  commitmentId: session.commitmentId,
                                ),
                              ),
                      ),
                    ],
                  ),

                  const Divider(),
                ],
              ],
            ),
    );
  }

  Widget _commitmentTile(ExecutionMap item, FocusController controller) {
    final status = item.text('status');

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ExecutionTaskTitle(taskId: item.text('task_id')),

        const SizedBox(height: AppSpace.xs),

        Wrap(
          spacing: AppSpace.sm,
          runSpacing: AppSpace.xs,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            ExecutionStatus(status: status),

            Text(
              '${executionTimestamp(item.instant('start'))}'
              ' – '
              '${executionTimestamp(item.instant('end'))}',
            ),
          ],
        ),

        if (item.optionalText('reason') case final reason?)
          if (reason.isNotEmpty)
            Padding(
              padding: const EdgeInsets.only(top: AppSpace.xs),
              child: Text(reason),
            ),

        const SizedBox(height: AppSpace.sm),

        Wrap(
          spacing: AppSpace.sm,
          runSpacing: AppSpace.xs,
          children: [
            if (status == 'committed') ...[
              AppButton(
                label: 'Start focus',
                emphasized: true,
                icon: AppIcons.play,
                onPressed:
                    _busy ||
                        controller.busy ||
                        !controller.loaded ||
                        controller.session != null
                    ? null
                    : () => _startCommitment(item),
              ),

              AppButton(
                label: 'Resolve',
                variant: AppButtonVariant.secondary,
                onPressed: _busy
                    ? null
                    : () => _run(
                        (repository) => resolveExecutionCommitment(
                          context,
                          repository,
                          item,
                        ),
                      ),
              ),

              AppButton(
                label: 'Postpone',
                variant: AppButtonVariant.secondary,
                onPressed: _busy
                    ? null
                    : () => _run(
                        (repository) => postponeExecutionCommitment(
                          context,
                          repository,
                          item,
                        ),
                      ),
              ),

              AppButton(
                label: 'Remind',
                variant: AppButtonVariant.secondary,
                onPressed: _busy
                    ? null
                    : () => _run(
                        (repository) => createExecutionReminder(
                          context,
                          repository,
                          item.text('task_id'),
                          commitmentId: item.text('id'),
                        ),
                      ),
              ),
            ],

            if (status == 'missed' && item.optionalObject('plan') != null)
              AppButton(
                label: 'Plan recovery',
                onPressed: _busy
                    ? null
                    : () => _run(
                        (repository) =>
                            proposeExecutionRecovery(context, repository, item),
                      ),
              ),

            AppButton(
              label: 'Accountability',
              variant: AppButtonVariant.secondary,
              onPressed: _busy
                  ? null
                  : () => _run(
                      (repository) => reviewExecutionAccountability(
                        context,
                        repository,
                        item.text('task_id'),
                        commitmentId: item.text('id'),
                      ),
                    ),
            ),
          ],
        ),

        const Divider(),
      ],
    );
  }

  Widget _commitments(FocusController controller) {
    final data = ref.watch(executionFeedProvider('commitment.list'));

    return ExecutionPanel(
      title: 'Execution commitments',
      child: data.when(
        data: (items) => items.isEmpty
            ? const AppNotice(
                title: 'No commitments',
                message:
                    'Confirm scheduled work from '
                    'the Planning workspace.',
                icon: Icons.event_available,
              )
            : Column(
                children: [
                  for (final commitment in items)
                    _commitmentTile(commitment, controller),
                ],
              ),

        loading: () => const AppLoading(label: 'Loading commitments…'),

        error: (error, _) => ExecutionError(
          error: error,
          onRetry: () {
            ref.invalidate(executionFeedProvider('commitment.list'));
          },
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    if (!TickerMode.of(context)) {
      return const SizedBox.shrink();
    }

    final controller = ref.watch(focusControllerProvider);

    final repository = ref.watch(executionRepositoryProvider);

    if (!repository.supports('focus.list')) {
      return const AppNotice(
        title: 'Native execution unavailable',
        message:
            'Install an updated FINISHLINE native library '
            'to use the Focus workspace.',
        icon: Icons.extension_off_outlined,
      );
    }

    final activeId = controller.session?.id;

    if (activeId != _observedActiveSession) {
      _observedActiveSession = activeId;

      if (activeId != null) {
        _section = ExecutionSection.focus;
      }
    }

    final body = switch (_section) {
      ExecutionSection.focus => _focus(controller),
      ExecutionSection.history => _history(controller),
      ExecutionSection.commitments => _commitments(controller),
      ExecutionSection.reminders => const ExecutionReminders(),
      ExecutionSection.insights => const ExecutionInsights(),
    };

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Wrap(
          alignment: WrapAlignment.spaceBetween,
          crossAxisAlignment: WrapCrossAlignment.center,
          spacing: AppSpace.sm,
          runSpacing: AppSpace.xs,
          children: [
            Text('Focus', style: Theme.of(context).textTheme.headlineMedium),

            AppIconButton(
              icon: Icons.refresh,
              label: 'Refresh execution',
              onPressed: _busy || controller.busy
                  ? null
                  : () {
                      ref.read(workspaceChangesProvider.notifier).changed();

                      controller.refresh();
                    },
            ),
          ],
        ),

        AppSectionTabs<ExecutionSection>(
          options: {
            for (final section in ExecutionSection.values)
              section: section.label,
          },
          selected: _section,
          onSelected: _busy
              ? null
              : (section) => setState(() => _section = section),
        ),

        const SizedBox(height: AppSpace.sm),

        if (_error case final error?) ...[
          AppNotice(
            title: 'Execution operation unavailable',
            message: workspaceErrorMessage(error),
            icon: Icons.error_outline,
          ),

          const SizedBox(height: AppSpace.sm),
        ],

        Expanded(
          child: SingleChildScrollView(
            key: PageStorageKey('execution-${_section.name}'),
            child: Align(
              alignment: Alignment.topCenter,
              child: ConstrainedBox(
                constraints: BoxConstraints(
                  maxWidth: _section == ExecutionSection.focus
                      ? AppSize.readingWidth
                      : AppSize.workspaceWidth,
                ),
                child: SizedBox(
                  width: double.infinity,
                  child: AppContentTransition(
                    child: KeyedSubtree(key: ValueKey(_section), child: body),
                  ),
                ),
              ),
            ),
          ),
        ),
      ],
    );
  }
}
