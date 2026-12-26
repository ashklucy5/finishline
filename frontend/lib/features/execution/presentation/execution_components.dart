import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/native/workspace_api.dart';
import '../../../design_system/components/feedback.dart';
import '../../../design_system/motion/motion_policy.dart';
import '../../../design_system/surfaces/glass_surface.dart';
import '../../../design_system/tokens/colors.dart';
import '../../../design_system/tokens/geometry.dart';
import '../application/execution_repository.dart';
import '../application/focus_controller.dart';
import '../domain/execution_data.dart';

class ExecutionPanel extends StatelessWidget {
  const ExecutionPanel({
    super.key,
    required this.title,
    required this.child,
    this.action,
  });

  final String title;
  final Widget child;
  final Widget? action;

  @override
  Widget build(BuildContext context) {
    return GlassSurface(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Wrap(
            alignment: WrapAlignment.spaceBetween,
            crossAxisAlignment: WrapCrossAlignment.center,
            spacing: AppSpace.sm,
            runSpacing: AppSpace.xs,
            children: [
              Text(title, style: Theme.of(context).textTheme.titleMedium),
              ?action,
            ],
          ),
          const SizedBox(height: AppSpace.md),
          child,
        ],
      ),
    );
  }
}

class ExecutionFact extends StatelessWidget {
  const ExecutionFact({super.key, required this.label, required this.value});

  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context).textTheme;
    final colors = AppColors.of(context);

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      mainAxisSize: MainAxisSize.min,
      children: [
        Text(label, style: theme.bodySmall?.copyWith(color: colors.muted)),
        const SizedBox(height: AppSpace.xxs),
        Text(value, style: theme.titleMedium),
      ],
    );
  }
}

class ExecutionFacts extends StatelessWidget {
  const ExecutionFacts({super.key, required this.facts});

  final Map<String, String> facts;

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (context, constraints) {
        final width = constraints.maxWidth < AppSize.preferenceWidth
            ? constraints.maxWidth
            : AppSize.preferenceWidth;

        return Wrap(
          spacing: AppSpace.xl,
          runSpacing: AppSpace.md,
          children: [
            for (final entry in facts.entries)
              SizedBox(
                width: width,
                child: ExecutionFact(label: entry.key, value: entry.value),
              ),
          ],
        );
      },
    );
  }
}

class ExecutionTaskTitle extends ConsumerWidget {
  const ExecutionTaskTitle({
    super.key,
    required this.taskId,
    this.prominent = false,
  });

  final String taskId;
  final bool prominent;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final task = ref.watch(executionTaskProvider(taskId));

    final theme = Theme.of(context).textTheme;

    return task.when(
      data: (value) => Text(
        value.text('title'),
        style: prominent ? theme.headlineSmall : theme.titleMedium,
      ),
      loading: () => const Text('Loading task…'),
      error: (_, _) => Text('Task unavailable', style: theme.bodySmall),
    );
  }
}

class ExecutionStatus extends StatelessWidget {
  const ExecutionStatus({super.key, required this.status});

  final String status;

  @override
  Widget build(BuildContext context) {
    final tone = switch (status) {
      'running' ||
      'committed' ||
      'delivered' ||
      'registered' => StatusTone.active,

      'ended' || 'fulfilled' || 'acknowledged' => StatusTone.success,

      'paused' ||
      'missed' ||
      'interrupted' ||
      'retry' ||
      'snoozed' ||
      'postponed' => StatusTone.warning,

      'failed' => StatusTone.error,

      'cancelled' || 'dismissed' => StatusTone.blocked,

      _ => StatusTone.neutral,
    };

    return AppStatus(label: executionLabel(status), tone: tone);
  }
}

class ExecutionError extends StatelessWidget {
  const ExecutionError({super.key, required this.error, this.onRetry});

  final Object error;
  final VoidCallback? onRetry;

  @override
  Widget build(BuildContext context) {
    return AppNotice(
      title: 'Execution unavailable',
      message: workspaceErrorMessage(error),
      icon: Icons.error_outline,
      actionLabel: onRetry == null ? null : 'Reload',
      onAction: onRetry,
    );
  }
}

class FocusClock extends StatefulWidget {
  const FocusClock({super.key, required this.controller});

  final FocusController controller;

  @override
  State<FocusClock> createState() => _FocusClockState();
}

class _FocusClockState extends State<FocusClock> {
  Timer? _timer;

  void _configureTimer() {
    _timer?.cancel();
    _timer = null;

    if (!TickerMode.of(context)) {
      return;
    }

    _timer = Timer.periodic(ExecutionLimits.displayRefresh, (_) {
      final controller = widget.controller;

      if (mounted &&
          controller.foreground &&
          controller.ownsLease &&
          controller.session?.status == FocusSessionStatus.running) {
        setState(() {});
      }
    });
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();

    _configureTimer();
  }

  @override
  void dispose() {
    _timer?.cancel();

    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final controller = widget.controller;

    final value = controller.displayMillis;
    final session = controller.session;

    final colors = AppColors.of(context);
    final textTheme = Theme.of(context).textTheme;
    final motion = MotionPolicy.of(
      context,
      focused: true,
      foreground: controller.foreground,
    );

    final goal = session?.plannedMinutes;

    final progress = goal == null || goal < 1
        ? null
        : (value / (goal * Duration.millisecondsPerMinute))
              .clamp(0.0, 1.0)
              .toDouble();

    final clock = Text(
      executionClock(Duration(milliseconds: value)),
      textAlign: TextAlign.center,
      style: textTheme.displayMedium?.copyWith(
        color: colors.text,
        fontFeatures: const [FontFeature.tabularFigures()],
      ),
    );

    return RepaintBoundary(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Center(
            child: motion.transitions
                ? AppContentTransition(
                    child: KeyedSubtree(
                      key: ValueKey(session?.id),
                      child: clock,
                    ),
                  )
                : clock,
          ),

          const SizedBox(height: AppSpace.sm),

          Text(
            controller.ownsLease &&
                    session?.status == FocusSessionStatus.running
                ? 'Live elapsed time'
                : 'Recorded active time',
            textAlign: TextAlign.center,
            style: textTheme.bodySmall?.copyWith(color: colors.muted),
          ),

          if (progress != null) ...[
            const SizedBox(height: AppSpace.lg),

            LinearProgressIndicator(
              value: progress,
              color: colors.accent,
              backgroundColor: colors.surface,
              borderRadius: AppRadius.controlBorder,
              semanticsLabel: 'Planned focus progress',
            ),

            const SizedBox(height: AppSpace.xs),

            Text(
              '$goal min planned',
              textAlign: TextAlign.center,
              style: textTheme.bodySmall,
            ),
          ],

          if (session != null) ...[
            const SizedBox(height: AppSpace.lg),

            ExecutionFacts(
              facts: {
                'Recorded': executionDuration(session.activeMillis),
                'Started': executionTimestamp(session.startedAt),
              },
            ),
          ],
        ],
      ),
    );
  }
}
