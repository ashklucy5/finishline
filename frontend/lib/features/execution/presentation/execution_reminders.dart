import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/native/workspace_api.dart';
import '../../../design_system/components/controls.dart';
import '../../../design_system/components/feedback.dart';
import '../../../design_system/tokens/geometry.dart';
import '../../planning/presentation/planning_dialog.dart';
import '../../workspace/presentation/workspace_screen.dart'
    show workspaceChangesProvider;
import '../application/execution_repository.dart';
import '../application/notification_access.dart';
import '../domain/execution_data.dart';
import 'execution_components.dart';

Future<bool> createExecutionReminder(
  BuildContext context,
  ExecutionRepository repository,
  String taskId, {
  String? commitmentId,
}) async {
  final values = await showPlanningDialog(
    context,
    title: 'Create reminder',
    message: commitmentId == null
        ? 'Choose an explicit reminder time.'
        : 'Choose how long before this commitment '
              'the reminder should become eligible.',
    confirmLabel: 'Save reminder',
    fields: [
      if (commitmentId == null) ...[
        const PlanningField(
          key: 'due_at',
          label: 'Reminder time',
          hint: 'RFC3339 with offset',
        ),
        const PlanningField(
          key: 'timezone',
          label: 'IANA time zone',
          hint: 'Asia/Tokyo',
        ),
      ] else
        const PlanningField(
          key: 'offset_minutes',
          label: 'Minutes before commitment',
          initial: '15',
        ),

      const PlanningField(
        key: 'quiet_start',
        label: 'Quiet hours start',
        hint: 'HH:mm or empty',
        required: false,
      ),
      const PlanningField(
        key: 'quiet_end',
        label: 'Quiet hours end',
        hint: 'HH:mm or empty',
        required: false,
      ),
      const PlanningField(
        key: 'max_retries',
        label: 'Maximum delivery retries',
        initial: '3',
      ),
      const PlanningField(
        key: 'max_escalations',
        label: 'Maximum follow-up reminders',
        initial: '0',
      ),
      const PlanningField(
        key: 'escalation_minutes',
        label: 'Follow-up interval in minutes',
        required: false,
      ),
    ],
  );

  if (values == null || !context.mounted) {
    return false;
  }

  final quietStart = executionQuietMinute(values['quiet_start']);

  final quietEnd = executionQuietMinute(values['quiet_end']);

  if ((quietStart == null) != (quietEnd == null) ||
      (quietStart != null && quietStart == quietEnd)) {
    throw const FormatException('Quiet hours require two different times.');
  }

  int boundedCount(String key) {
    final value = int.tryParse(values[key] ?? '');

    if (value == null || value < 0 || value > 10) {
      throw const FormatException(
        'Retry and escalation limits must be between 0 and 10.',
      );
    }

    return value;
  }

  final retries = boundedCount('max_retries');

  final escalations = boundedCount('max_escalations');

  final escalationMinutes = optionalExecutionMinutes(
    values['escalation_minutes'],
    minimum: 1,
  );

  if (escalations > 0 && escalationMinutes == null) {
    throw const FormatException('Follow-up reminders require an interval.');
  }

  await repository.request(ExecutionActions.reminderCreate, {
    'task_id': taskId,
    'kind': commitmentId == null ? 'custom' : 'commitment_before',

    if (commitmentId == null) ...{
      'due_at': executionExplicitInstant(values['due_at']!),
      'timezone': values['timezone'],
    } else ...{
      'commitment_id': commitmentId,
      'offset_minutes': optionalExecutionMinutes(values['offset_minutes']),
    },

    'quiet_start': ?quietStart,
    'quiet_end': ?quietEnd,
    'max_retries': retries,
    'max_escalations': escalations,
    'escalation_minutes': ?escalationMinutes,
  });

  return true;
}

class ExecutionReminders extends ConsumerStatefulWidget {
  const ExecutionReminders({super.key});

  @override
  ConsumerState<ExecutionReminders> createState() => _ExecutionRemindersState();
}

class _ExecutionRemindersState extends ConsumerState<ExecutionReminders> {
  bool _busy = false;

  Object? _error;

  NotificationAccessStatus? _access;

  void _changed() {
    ref.read(workspaceChangesProvider.notifier).changed();
  }

  Future<void> _run(
    Future<void> Function(ExecutionRepository repository) operation,
  ) async {
    if (_busy) {
      return;
    }

    setState(() {
      _busy = true;
      _error = null;
    });

    try {
      await operation(ref.read(executionRepositoryProvider));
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

  Future<void> _permission({required bool request}) async {
    await _run((_) async {
      final access = ref.read(notificationAccessProvider);

      final status = request ? await access.request() : await access.status();

      if (mounted) {
        setState(() {
          _access = status;
        });
      }
    });
  }

  Future<void> _checkNotifications() async {
    await _run((_) async {
      await ref.read(notificationAccessProvider).check();

      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          const SnackBar(
            content: Text(
              'Reminder check scheduled. Refresh the inbox '
              'after the background worker runs.',
            ),
          ),
        );
      }
    });
  }

  Future<void> _changeRule(ExecutionMap rule) async {
    final enabled = rule.flag('enabled');

    final decision = await showPlanningDialog(
      context,
      title: enabled ? 'Disable reminder rule?' : 'Enable reminder rule?',
      message:
          'The local engine will reconcile '
          'future reminder occurrences.',
      fields: const [],
      confirmLabel: enabled ? 'Disable' : 'Enable',
    );

    if (decision == null || !mounted) {
      return;
    }

    await _run((repository) async {
      await repository.request(ExecutionActions.reminderRuleChange, {
        ...rule.identity,
        'enabled': !enabled,
        'confirmed': true,
      });

      if (mounted) {
        _changed();
      }
    });
  }

  Future<void> _respond(ExecutionMap reminder, String action) async {
    final result = await showPlanningDialog(
      context,
      title: '${executionLabel(action)} reminder',
      message: action == 'acknowledge'
          ? 'Confirm that you have read this reminder.'
          : action == 'snooze'
          ? 'Choose when the reminder should become '
                'eligible again.'
          : 'Dismiss this reminder without changing '
                'its associated task.',
      confirmLabel: executionLabel(action),
      fields: [
        if (action == 'snooze')
          const PlanningField(
            key: 'until',
            label: 'Snooze until',
            hint: 'RFC3339 with offset',
          ),
      ],
    );

    if (result == null || !mounted) {
      return;
    }

    await _run((repository) async {
      await repository.object(ExecutionActions.reminderResponse, {
        ...reminder.identity,
        'action': action,
        if (action == 'snooze')
          'until': executionExplicitInstant(result['until']!),
        'confirmed': true,
      });

      if (mounted) {
        _changed();
      }
    });
  }

  Future<void> _readDueReminder() async {
    await _run((repository) async {
      final reminders = await repository.rows(ExecutionActions.reminderClaim, {
        'limit': 1,
      });

      if (!mounted) {
        return;
      }

      if (reminders.isEmpty) {
        ScaffoldMessenger.of(context).showSnackBar(
          const SnackBar(content: Text('No reminders are currently eligible.')),
        );

        return;
      }

      final reminder = reminders.single;

      final token = reminder.optionalText('lease_token');

      if (token == null || token.isEmpty) {
        throw const FormatException(
          'The claimed reminder is missing its delivery lease.',
        );
      }

      final dismissed = showDialog<void>(
        context: context,
        builder: (context) {
          return AlertDialog(
            title: const Text('Due reminder'),
            content: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                ExecutionTaskTitle(taskId: reminder.text('task_id')),

                const SizedBox(height: AppSpace.sm),

                const Text('Review this task in your execution workspace.'),

                const SizedBox(height: AppSpace.sm),

                Text(
                  executionTimestamp(reminder.instant('due_at')),
                  style: Theme.of(context).textTheme.bodySmall,
                ),
              ],
            ),
            actions: [
              AppButton(
                label: 'Close',
                onPressed: () => Navigator.of(context).pop(),
              ),
            ],
          );
        },
      );

      await WidgetsBinding.instance.endOfFrame;

      try {
        if (mounted) {
          await repository.object(ExecutionActions.reminderDelivery, {
            ...reminder.identity,
            'token': token,
            'action': 'delivered',
          });

          if (mounted) {
            _changed();
          }
        }
      } finally {
        await dismissed;
      }
    });
  }

  Widget _ruleTile(ExecutionMap rule) {
    final enabled = rule.flag('enabled');

    final dueAt = rule.optionalInstant('due_at');

    final offset = rule.optionalNumber('offset_minutes');

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ExecutionTaskTitle(taskId: rule.text('task_id')),

        const SizedBox(height: AppSpace.xs),

        Wrap(
          spacing: AppSpace.sm,
          runSpacing: AppSpace.xs,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            Text(executionLabel(rule.text('kind'))),
            AppStatus(
              label: enabled ? 'Enabled' : 'Disabled',
              tone: enabled ? StatusTone.active : StatusTone.neutral,
            ),
          ],
        ),

        if (dueAt != null) Text(executionTimestamp(dueAt)),

        if (offset != null) Text('$offset min before commitment'),

        const SizedBox(height: AppSpace.sm),

        Align(
          alignment: Alignment.centerLeft,
          child: AppButton(
            label: enabled ? 'Disable' : 'Enable',
            variant: AppButtonVariant.secondary,
            onPressed: _busy ? null : () => _changeRule(rule),
          ),
        ),

        const Divider(),
      ],
    );
  }

  Widget _reminderTile(ExecutionMap reminder) {
    final status = reminder.text('status');

    final due = reminder.instant('due_at');

    final canRespond = const {
      'pending',
      'registered',
      'delivered',
      'retry',
      'snoozed',
    }.contains(status);

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ExecutionTaskTitle(taskId: reminder.text('task_id')),

        const SizedBox(height: AppSpace.xs),

        Wrap(
          spacing: AppSpace.sm,
          runSpacing: AppSpace.xs,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            ExecutionStatus(status: status),

            Text(executionTimestamp(due)),
          ],
        ),

        if (canRespond) ...[
          const SizedBox(height: AppSpace.sm),

          Wrap(
            spacing: AppSpace.sm,
            runSpacing: AppSpace.xs,
            children: [
              if (status == 'delivered')
                AppButton(
                  label: 'Acknowledge',
                  onPressed: _busy
                      ? null
                      : () => _respond(reminder, 'acknowledge'),
                ),

              AppButton(
                label: 'Snooze',
                variant: AppButtonVariant.secondary,
                onPressed: _busy ? null : () => _respond(reminder, 'snooze'),
              ),

              AppButton(
                label: 'Dismiss',
                variant: AppButtonVariant.secondary,
                onPressed: _busy ? null : () => _respond(reminder, 'dismiss'),
              ),
            ],
          ),
        ],

        const Divider(),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final access = ref.watch(notificationAccessProvider);

    final rules = ref.watch(
      executionFeedProvider(ExecutionActions.reminderRules),
    );

    final reminders = ref.watch(
      executionFeedProvider(ExecutionActions.reminders),
    );

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ExecutionPanel(
          title: 'Notification delivery',
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (access.supported) ...[
                Text(switch (_access) {
                  NotificationAccessStatus.allowed =>
                    'Android notifications enabled.',
                  NotificationAccessStatus.denied =>
                    'Android notifications disabled.',
                  _ => 'Check Android notification permission.',
                }),

                const SizedBox(height: AppSpace.md),

                Wrap(
                  spacing: AppSpace.sm,
                  runSpacing: AppSpace.sm,
                  children: [
                    AppButton(
                      label: 'Check permission',
                      variant: AppButtonVariant.secondary,
                      onPressed: _busy
                          ? null
                          : () => _permission(request: false),
                    ),

                    if (_access != NotificationAccessStatus.allowed)
                      AppButton(
                        label: 'Enable notifications',
                        onPressed: _busy
                            ? null
                            : () => _permission(request: true),
                      ),

                    if (_access == NotificationAccessStatus.allowed)
                      AppButton(
                        label: 'Check due reminders',
                        onPressed: _busy ? null : _checkNotifications,
                      ),
                  ],
                ),
              ] else
                const Text(
                  'Reminders are available in the local in-app inbox.',
                ),

              const SizedBox(height: AppSpace.md),

              AppButton(
                label: 'Read next due reminder',
                icon: Icons.notifications_outlined,
                onPressed: _busy ? null : _readDueReminder,
              ),
            ],
          ),
        ),

        if (_error case final error?) ...[
          const SizedBox(height: AppSpace.md),

          AppNotice(
            title: 'Reminder operation unavailable',
            message: workspaceErrorMessage(error),
            icon: Icons.error_outline,
          ),
        ],

        const SizedBox(height: AppSpace.md),

        ExecutionPanel(
          title: 'Reminder rules',
          child: rules.when(
            data: (items) => items.isEmpty
                ? const Text('No reminder rules.')
                : Column(children: [for (final rule in items) _ruleTile(rule)]),
            loading: () => const AppLoading(label: 'Loading reminder rules…'),
            error: (error, _) => ExecutionError(
              error: error,
              onRetry: () {
                ref.invalidate(
                  executionFeedProvider(ExecutionActions.reminderRules),
                );
              },
            ),
          ),
        ),

        const SizedBox(height: AppSpace.md),

        ExecutionPanel(
          title: 'Reminder inbox',
          action: AppIconButton(
            icon: Icons.refresh,
            label: 'Refresh reminders',
            onPressed: _busy ? null : _changed,
          ),
          child: reminders.when(
            data: (items) => items.isEmpty
                ? const Text('No recorded reminders.')
                : Column(
                    children: [
                      for (final reminder in items) _reminderTile(reminder),
                    ],
                  ),
            loading: () => const AppLoading(label: 'Loading reminders…'),
            error: (error, _) => ExecutionError(
              error: error,
              onRetry: () {
                ref.invalidate(
                  executionFeedProvider(ExecutionActions.reminders),
                );
              },
            ),
          ),
        ),
      ],
    );
  }
}
