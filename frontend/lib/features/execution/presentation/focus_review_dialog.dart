import 'package:flutter/material.dart';

import '../../../design_system/localization/localization_extension.dart';

import '../../planning/presentation/planning_dialog.dart';

import '../application/execution_repository.dart';
import '../domain/execution_data.dart';

import 'focus_strings.dart';

Future<bool> showFocusReviewDialog(
  BuildContext context,
  ExecutionRepository repository,
  FocusSession session,
) async {
  if (session.status.active) {
    return false;
  }

  final strings = FocusStrings.of(context);
  final l10n = context.l10n;

  final reviews = await repository.rows(
    'focus.reviews',
    {'id': session.id},
  );

  if (!context.mounted) {
    return false;
  }

  ExecutionMap? latest;

  for (final review in reviews) {
    if (latest == null ||
        review.number('version') >
            latest.number('version')) {
      latest = review;
    }
  }

  final recorded = executionClock(
    Duration(milliseconds: session.activeMillis),
  );

  final initialMilliseconds =
      latest?.number('confirmed_ms') ??
          session.activeMillis;

  final values = await showPlanningDialog(
    context,
    title: strings.review,
    message: '${strings.recorded(recorded)}\n\n'
        '${strings.endDescription}',
    confirmLabel: l10n.save,
    fields: [
      PlanningField(
        key: 'outcome',
        label: strings.outcome,
        initial: latest?.text('outcome') ??
            (session.status ==
                    FocusSessionStatus.interrupted
                ? 'interrupted'
                : 'progressed'),
        options: strings.outcomes,
      ),
      PlanningField(
        key: 'confirmed_seconds',
        label: strings.confirmedSeconds,
        initial: '${initialMilliseconds ~/ 1000}',
      ),
      PlanningField(
        key: 'remaining_minutes',
        label: strings.remainingMinutes,
        initial: latest
                ?.optionalNumber('remaining_minutes')
                ?.toString() ??
            '',
        required: false,
      ),
      PlanningField(
        key: 'obstacles',
        label: strings.obstacles,
        initial: latest?.optionalText('obstacles') ?? '',
        required: false,
      ),
      PlanningField(
        key: 'progress_note',
        label: strings.progress,
        initial: latest?.optionalText('progress_note') ?? '',
        required: false,
      ),
      PlanningField(
        key: 'next_action',
        label: l10n.nextAction,
        initial: latest?.optionalText('next_action') ?? '',
        required: false,
      ),
    ],
  );

  if (values == null || !context.mounted) {
    return false;
  }

  final seconds = int.tryParse(
    values['confirmed_seconds'] ?? '',
  );

  if (seconds == null ||
      seconds < 0 ||
      seconds > session.activeMillis ~/ 1000) {
    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(
        content: Text(strings.invalidEffort),
      ),
    );

    return false;
  }

  final remaining = optionalExecutionMinutes(
    values['remaining_minutes'],
  );

  final confirmed = seconds == initialMilliseconds ~/ 1000
      ? initialMilliseconds
      : seconds * 1000;

  if (confirmed > session.activeMillis) {
    return false;
  }

  await repository.object(
    'focus.review',
    {
      'session_id': session.id,
      'expected_version':
          latest?.number('version') ?? 0,
      'outcome': values['outcome'],
      'confirmed_ms': confirmed,
      'remaining_minutes': remaining,
      'obstacles': values['obstacles'] ?? '',
      'progress_note': values['progress_note'] ?? '',
      'next_action': values['next_action'] ?? '',
    },
  );

  return true;
}
