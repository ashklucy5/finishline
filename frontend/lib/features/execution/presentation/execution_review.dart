import 'package:flutter/material.dart';

import '../../../core/native/workspace_api.dart';
import '../../../design_system/components/controls.dart';
import '../../../design_system/components/feedback.dart';
import '../../../design_system/motion/motion_policy.dart';
import '../../../design_system/surfaces/ambient_backdrop.dart';
import '../../../design_system/tokens/geometry.dart';
import '../../planning/domain/planning_data.dart' show planningReason;
import '../../planning/presentation/planning_components.dart';
import '../../planning/presentation/planning_dialog.dart';
import '../application/execution_repository.dart';
import '../domain/execution_data.dart';
import 'execution_components.dart';

Future<bool> reviewFocusSession(
  BuildContext context,
  ExecutionRepository repository,
  FocusSession session,
) async {
  if (session.status.active) {
    return false;
  }

  final reviews = await repository.rows('focus.reviews', {'id': session.id});

  if (!context.mounted) {
    return false;
  }

  ExecutionMap? latest;

  for (final review in reviews) {
    if (latest == null || review.number('version') > latest.number('version')) {
      latest = review;
    }
  }

  final values = await showPlanningDialog(
    context,
    title: 'Review focus session',
    message:
        'Recorded active effort: '
        '${executionDuration(session.activeMillis)}.\n\n'
        'Confirm only the work actually performed. '
        'This review does not automatically complete the task.',
    confirmLabel: 'Save review',
    fields: [
      PlanningField(
        key: 'outcome',
        label: 'Outcome',
        initial:
            latest?.text('outcome') ??
            (session.status == FocusSessionStatus.interrupted
                ? 'interrupted'
                : 'progressed'),
        options: executionOutcomes,
      ),
      PlanningField(
        key: 'confirmed_seconds',
        label: 'Confirmed active seconds',
        initial:
            '${(latest?.number('confirmed_ms') ?? session.activeMillis) ~/ 1000}',
      ),
      PlanningField(
        key: 'remaining_minutes',
        label: 'Remaining work in minutes',
        initial: latest?.optionalNumber('remaining_minutes')?.toString() ?? '',
        required: false,
      ),
      PlanningField(
        key: 'obstacles',
        label: 'Obstacles',
        initial: latest?.text('obstacles') ?? '',
        required: false,
      ),
      PlanningField(
        key: 'progress_note',
        label: 'Progress',
        initial: latest?.text('progress_note') ?? '',
        required: false,
      ),
      PlanningField(
        key: 'next_action',
        label: 'Next action',
        initial: latest?.text('next_action') ?? '',
        required: false,
      ),
    ],
  );

  if (values == null || !context.mounted) {
    return false;
  }

  final seconds = int.tryParse(values['confirmed_seconds'] ?? '');

  if (seconds == null ||
      seconds < 0 ||
      seconds > session.activeMillis ~/ Duration.millisecondsPerSecond) {
    throw const FormatException(
      'Confirmed effort cannot exceed recorded active effort.',
    );
  }

  await repository.object('focus.review', {
    'session_id': session.id,
    'expected_version': latest?.number('version') ?? 0,
    'outcome': values['outcome'],
    'confirmed_ms': seconds * Duration.millisecondsPerSecond,
    'remaining_minutes': optionalExecutionMinutes(values['remaining_minutes']),
    'obstacles': values['obstacles'] ?? '',
    'progress_note': values['progress_note'] ?? '',
    'next_action': values['next_action'] ?? '',
  });

  return true;
}

Future<bool> reviewExecutionAccountability(
  BuildContext context,
  ExecutionRepository repository,
  String taskId, {
  String? commitmentId,
}) async {
  final summary = await repository.accountability(taskId);

  if (!context.mounted) {
    return false;
  }

  final remaining = summary.optionalNumber('latest_remaining_minutes');

  final values = await showPlanningDialog(
    context,
    title: 'Accountability review',
    message:
        'Fulfilled: ${summary.number('fulfilled')}\n'
        'Missed: ${summary.number('missed')}\n'
        'Postponed: ${summary.number('postponed')}\n'
        'Cancelled: ${summary.number('cancelled')}\n'
        'Remaining effort: '
        '${remaining == null ? 'Unknown' : '$remaining min'}\n\n'
        '${summary.flag('repeated_postponement') ? 'Repeated postponement requires a review of scope and constraints.\n\n' : ''}'
        'Choose how to proceed. This records a decision '
        'without automatically changing the task or schedule.',
    confirmLabel: 'Record decision',
    fields: const [
      PlanningField(
        key: 'decision',
        label: 'Decision',
        initial: 'continue',
        options: accountabilityDecisions,
      ),
      PlanningField(key: 'reason', label: 'Reason'),
      PlanningField(key: 'next_action', label: 'Next action', required: false),
    ],
  );

  if (values == null || !context.mounted) {
    return false;
  }

  await repository.object(ExecutionActions.accountabilityReview, {
    'task_id': taskId,
    'commitment_id': ?commitmentId,
    'decision': values['decision'],
    'reason': values['reason'],
    'next_action': values['next_action'] ?? '',
    'confirmed': true,
  });

  return true;
}

Future<bool> resolveExecutionCommitment(
  BuildContext context,
  ExecutionRepository repository,
  ExecutionMap commitment,
) async {
  final values = await showPlanningDialog(
    context,
    title: 'Resolve commitment',
    message:
        'This records the outcome of the promised work. '
        'It does not automatically change the task status.',
    confirmLabel: 'Confirm resolution',
    fields: const [
      PlanningField(
        key: 'status',
        label: 'Outcome',
        initial: 'fulfilled',
        options: {
          'fulfilled': 'Fulfilled',
          'missed': 'Missed',
          'cancelled': 'Cancelled',
        },
      ),
      PlanningField(key: 'reason', label: 'Reason'),
      PlanningField(
        key: 'remaining_minutes',
        label: 'Remaining work in minutes',
        required: false,
      ),
    ],
  );

  if (values == null || !context.mounted) {
    return false;
  }

  await repository.object('commitment.resolve', {
    ...commitment.identity,
    'status': values['status'],
    'reason': values['reason'],
    'remaining_minutes': optionalExecutionMinutes(values['remaining_minutes']),
    'confirmed': true,
  });

  return true;
}

Future<bool> postponeExecutionCommitment(
  BuildContext context,
  ExecutionRepository repository,
  ExecutionMap commitment,
) async {
  final task = await repository.task(commitment.text('task_id'));

  if (!context.mounted) {
    return false;
  }

  final values = await showPlanningDialog(
    context,
    title: 'Postpone commitment',
    message:
        'Choose an explicit replacement time. '
        'The previous commitment remains in history.',
    confirmLabel: 'Confirm postponement',
    fields: [
      PlanningField(
        key: 'start',
        label: 'New start',
        initial: commitment.text('start'),
        hint: 'RFC3339 with offset',
      ),
      PlanningField(
        key: 'end',
        label: 'New end',
        initial: commitment.text('end'),
        hint: 'RFC3339 with offset',
      ),
      PlanningField(
        key: 'timezone',
        label: 'IANA time zone',
        initial: commitment.text('timezone'),
      ),
      const PlanningField(key: 'reason', label: 'Reason for postponement'),
      const PlanningField(
        key: 'remaining_minutes',
        label: 'Remaining minutes',
        required: false,
      ),
    ],
  );

  if (values == null || !context.mounted) {
    return false;
  }

  final start = executionExplicitInstant(values['start']!);
  final end = executionExplicitInstant(values['end']!);

  if (!DateTime.parse(end).isAfter(DateTime.parse(start))) {
    throw const FormatException('Commitment end must occur after its start.');
  }

  await repository.object('commitment.postpone', {
    ...commitment.identity,
    'task_revision': task.number('revision'),
    'start': start,
    'end': end,
    'timezone': values['timezone'],
    'reason': values['reason'],
    'remaining_minutes': optionalExecutionMinutes(values['remaining_minutes']),
    'confirmed': true,
  });

  return true;
}

Future<void> showExecutionEstimate(
  BuildContext context,
  ExecutionRepository repository,
  String taskId,
) async {
  final report = await repository.estimate(taskId);

  if (!context.mounted) {
    return;
  }

  final estimate = report.optionalObject('estimate');

  String minutes(Object? value) {
    return value is int ? '$value min' : 'Not available';
  }

  await showDialog<void>(
    context: context,
    builder: (context) {
      return AlertDialog(
        scrollable: true,
        title: const Text('Adaptive estimate'),
        content: SizedBox(
          width: AppSize.dialogWidth,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            mainAxisSize: MainAxisSize.min,
            children: [
              ExecutionFacts(
                facts: {
                  'Minimum': minutes(estimate?['minimum_minutes']),
                  'Likely': minutes(estimate?['likely_minutes']),
                  'Maximum': minutes(estimate?['maximum_minutes']),
                  'Source': executionLabel(report.text('source')),
                  'Confidence': executionLabel(report.text('confidence')),
                  'Comparable tasks': '${report.number('history_tasks')}',
                  'Historical median': minutes(
                    report['history_median_minutes'],
                  ),
                  'Historical P75': minutes(report['history_p75_minutes']),
                  'Adaptive estimate': minutes(report['history_ewma_minutes']),
                },
              ),

              const SizedBox(height: AppSpace.lg),

              Text(executionLabel(report.text('reason'))),

              const SizedBox(height: AppSpace.sm),

              const Text(
                'Advisory estimate. '
                'The stored task estimate has not been changed.',
              ),
            ],
          ),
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
}

Future<bool> proposeExecutionRecovery(
  BuildContext context,
  ExecutionRepository repository,
  ExecutionMap commitment,
) async {
  final plan = commitment.optionalObject('plan');

  if (commitment.text('status') != 'missed' || plan == null) {
    throw const FormatException(
      'Recovery requires a missed commitment '
      'linked to a saved schedule.',
    );
  }

  final values = await showPlanningDialog(
    context,
    title: 'Plan recovery',
    message:
        'The local engine will evaluate alternatives '
        'against schedule version ${plan.number('version')}.\n'
        'Plan date: ${plan.text('date')}\n'
        'Time zone: ${plan.text('timezone')}\n\n'
        'A proposal does not move existing commitments.',
    confirmLabel: 'Generate recovery proposal',
    fields: [
      PlanningField(
        key: 'remaining_minutes',
        label: 'Confirmed remaining minutes',
        initial:
            commitment.optionalNumber('remaining_minutes')?.toString() ?? '',
        required: false,
      ),
      const PlanningField(
        key: 'start',
        label: 'Earliest recovery start',
        hint: 'RFC3339 with offset',
        required: false,
      ),
    ],
  );

  if (values == null || !context.mounted) {
    return false;
  }

  final start = values['start'] ?? '';

  final proposal = await repository.object(ExecutionActions.recovery, {
    ...commitment.identity,
    'remaining_minutes': optionalExecutionMinutes(
      values['remaining_minutes'],
      minimum: 1,
    ),
    'start': start.isEmpty ? '' : executionExplicitInstant(start),
    'confirmed': true,
  });

  if (!context.mounted) {
    return true;
  }

  await Navigator.of(context).push<bool>(
    MaterialPageRoute(
      builder: (context) =>
          _RecoveryReviewScreen(repository: repository, proposal: proposal),
    ),
  );

  return true;
}

class _RecoveryReviewScreen extends StatefulWidget {
  const _RecoveryReviewScreen({
    required this.repository,
    required this.proposal,
  });

  final ExecutionRepository repository;
  final ExecutionMap proposal;

  @override
  State<_RecoveryReviewScreen> createState() => _RecoveryReviewScreenState();
}

class _RecoveryReviewScreenState extends State<_RecoveryReviewScreen> {
  String? _strategy;
  Object? _error;
  bool _busy = false;

  List<ExecutionMap> get _candidates => widget.proposal.rows('candidates');

  ExecutionMap? get _selected {
    for (final candidate in _candidates) {
      if (candidate.text('strategy') == _strategy) {
        return candidate;
      }
    }

    return null;
  }

  Future<void> _approve() async {
    final candidate = _selected;

    if (candidate == null || _busy) {
      return;
    }

    final incomplete = candidate.flag('incomplete');

    final values = await showPlanningDialog(
      context,
      title: 'Approve recovery schedule',
      message:
          'Approve the reviewed alternative only. '
          'Existing appointments and commitments '
          'will remain unchanged.',
      confirmLabel: 'Approve alternative',
      fields: [
        const PlanningField(
          key: 'reason',
          label: 'Reason for selecting this schedule',
        ),
        if (incomplete)
          const PlanningField(
            key: 'accept_incomplete',
            label: 'Accept unscheduled work',
            initial: 'no',
            options: {'no': 'No', 'yes': 'Yes, acknowledge incomplete work'},
          ),
      ],
    );

    if (values == null || !mounted) {
      return;
    }

    if (incomplete && values['accept_incomplete'] != 'yes') {
      setState(() {
        _error = const FormatException(
          'Incomplete work must be explicitly acknowledged.',
        );
      });

      return;
    }

    setState(() {
      _busy = true;
      _error = null;
    });

    try {
      await widget.repository.object('planning.proposal.approve', {
        'id': widget.proposal.text('id'),
        'digest': widget.proposal.text('digest'),
        'strategy': candidate.text('strategy'),
        'reason': values['reason'],
        'confirmed': true,
        'accept_incomplete': incomplete,
      });

      if (mounted) {
        Navigator.of(context).pop(true);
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

  @override
  Widget build(BuildContext context) {
    final candidate = _selected;
    final proposal = widget.proposal;
    final impact = proposal.object('impact');

    return Scaffold(
      appBar: AppBar(title: const Text('Recovery proposal')),
      body: AmbientBackdrop(
        child: SafeArea(
          child: SingleChildScrollView(
            padding: AppSpace.content,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                ExecutionPanel(
                  title: 'Impact analysis',
                  child: ExecutionFacts(
                    facts: {
                      'Baseline': '${proposal.number('baseline')}',
                      'Affected tasks': '${impact.number('affected_tasks')}',
                      'Remaining work': executionDuration(
                        impact.number('remaining_ms'),
                      ),
                    },
                  ),
                ),

                const SizedBox(height: AppSpace.md),

                if (!proposal.flag('risk_available'))
                  const AppNotice(
                    title: 'Risk evidence incomplete',
                    message: 'Deadline risk could not be fully assessed.',
                    icon: Icons.warning_amber_rounded,
                  ),

                for (final risk in proposal.rows('risks'))
                  ListTile(
                    leading: const Icon(Icons.warning_amber_rounded),
                    title: Text(risk.text('title')),
                    subtitle: Text(executionLabel(risk.text('status'))),
                  ),

                DropdownButtonFormField<String>(
                  initialValue: _strategy,
                  isExpanded: true,
                  decoration: const InputDecoration(
                    labelText: 'Recovery strategy',
                  ),
                  items: [
                    for (final item in _candidates)
                      DropdownMenuItem(
                        value: item.text('strategy'),
                        child: Text(planningReason(item.text('strategy'))),
                      ),
                  ],
                  onChanged: _busy
                      ? null
                      : (value) {
                          setState(() {
                            _strategy = value;
                          });
                        },
                ),

                const SizedBox(height: AppSpace.md),

                if (candidate != null)
                  AppContentTransition(
                    child: Column(
                      key: ValueKey(_strategy),
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        if (candidate.flag('incomplete'))
                          const AppStatus(
                            label: 'Incomplete alternative',
                            tone: StatusTone.warning,
                          ),

                        PlanningSnapshotView(
                          snapshot: candidate.object('snapshot'),
                        ),

                        const SizedBox(height: AppSpace.md),

                        PlanningComparisonView(
                          comparison: candidate.object('comparison'),
                        ),

                        const SizedBox(height: AppSpace.md),

                        AppButton(
                          label: 'Approve reviewed alternative',
                          onPressed: _busy ? null : _approve,
                        ),
                      ],
                    ),
                  ),

                if (_error case final error?) ...[
                  const SizedBox(height: AppSpace.md),

                  AppNotice(
                    title: 'Approval unavailable',
                    message: workspaceErrorMessage(error),
                    icon: Icons.error_outline,
                  ),
                ],

                if (_busy) const AppLoading(label: 'Validating schedule…'),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
