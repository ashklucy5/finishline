import 'package:flutter/material.dart';

import '../../../design_system/localization/localization_extension.dart';
import '../../../design_system/surfaces/electric_border.dart';
import '../../../design_system/surfaces/overview_surface.dart';
import '../../../design_system/surfaces/glass_surface.dart';
import '../../../design_system/tokens/colors.dart';
import '../../../design_system/tokens/geometry.dart';
import '../../../design_system/tokens/overview_tokens.dart';
import '../../../design_system/tokens/workspace_colors.dart';
import '../../../l10n/generated/app_localizations_en.dart';
import '../domain/today_snapshot.dart';
import 'evidence_glass.dart';

final _original = AppLocalizationsEn();

String _translatedSource(BuildContext c, String source) {
  final l = c.l10n;

  final translations = <String, String>{
    _original.evEstimated: l.evEstimated,
    _original.evVerify: l.evVerify,
    _original.evLate: l.evLate,
    _original.evReview: l.evReview,
    _original.evMissing: l.evMissing,
    _original.evConfirm: l.evConfirm,
    _original.evAdvisory: l.evAdvisory,
    _original.evSharedProjects: l.evSharedProjects,
    _original.evUnknownRule: l.evUnknownRule,
    _original.evUnknownTask: l.evUnknownTask,
    _original.evReviewEstimate: l.evReviewEstimate,
    _original.evRequirements: l.evRequirements,
    _original.diagnosticClosed: l.diagnosticClosed,
    _original.diagnosticNoOpenTasks: l.diagnosticNoOpenTasks,
    _original.diagnosticElapsedOpen: l.diagnosticElapsedOpen,
    _original.diagnosticUnknownAvailability: l.diagnosticUnknownAvailability,
    _original.diagnosticNoShortfall: l.diagnosticNoShortfall,
    _original.diagnosticShortfall: l.diagnosticShortfall,
    _original.diagnosticReservation: l.diagnosticReservation,
    _original.diagnosticBeforeStart: l.diagnosticBeforeStart,
    _original.diagnosticNoEligible: l.diagnosticNoEligible,
    _original.diagnosticScheduled: l.diagnosticScheduled,
    _original.diagnosticDependency: l.diagnosticDependency,
    _original.diagnosticMissingDuration: l.diagnosticMissingDuration,
    _original.diagnosticZeroDuration: l.diagnosticZeroDuration,
    _original.diagnosticNoCapacity: l.diagnosticNoCapacity,
    _original.diagnosticDeadline: l.diagnosticDeadline,
    _original.diagnosticPredecessor: l.diagnosticPredecessor,
    _original.diagnosticExternal: l.diagnosticExternal,
    _original.diagnosticTiming: l.diagnosticTiming,
    _original.diagnosticExplicit: l.diagnosticExplicit,
    _original.diagnosticPreparation: l.diagnosticPreparation,
    _original.diagnosticHorizon: l.diagnosticHorizon,
    _original.diagnosticRemainingUnknown: l.diagnosticRemainingUnknown,
    _original.diagnosticTaskCompleted: l.diagnosticTaskCompleted,
    _original.diagnosticTaskCancelled: l.diagnosticTaskCancelled,
    _original.diagnosticTaskHeld: l.diagnosticTaskHeld,
    _original.diagnosticTaskArchived: l.diagnosticTaskArchived,
    _original.diagnosticPriority: l.diagnosticPriority,
    _original.diagnosticImportance: l.diagnosticImportance,
    _original.diagnosticUrgency: l.diagnosticUrgency,
    _original.diagnosticGoal: l.diagnosticGoal,
    _original.diagnosticRisk: l.diagnosticRisk,
    _original.diagnosticSlack: l.diagnosticSlack,
    _original.diagnosticEnergy: l.diagnosticEnergy,
    _original.diagnosticContext: l.diagnosticContext,
    _original.diagnosticEnergyMismatch: l.diagnosticEnergyMismatch,
    _original.diagnosticEnergyNeutral: l.diagnosticEnergyNeutral,
    _original.diagnosticEnergyMatch: l.diagnosticEnergyMatch,
    _original.diagnosticContextSwitch: l.diagnosticContextSwitch,
    _original.diagnosticContextNeutral: l.diagnosticContextNeutral,
    _original.diagnosticContextContinues: l.diagnosticContextContinues,
    _original.diagnosticDeadlineShortfall: l.diagnosticDeadlineShortfall,
    _original.diagnosticNoSlack: l.diagnosticNoSlack,
    _original.diagnosticWithinHour: l.diagnosticWithinHour,
    _original.diagnosticWithinFour: l.diagnosticWithinFour,
    _original.diagnosticAboveFour: l.diagnosticAboveFour,
    _original.diagnosticWithinRange: l.diagnosticWithinRange,
    _original.diagnosticBelowRange: l.diagnosticBelowRange,
    _original.diagnosticAboveRange: l.diagnosticAboveRange,
    _original.diagnosticUntranslated: l.diagnosticUntranslated,
    _original.diagnosticOriginal: l.diagnosticOriginal,
    _original.diagnosticContinue: l.diagnosticContinue,
    _original.diagnosticZeroReview: l.diagnosticZeroReview,
    _original.diagnosticRecoverFocus: l.diagnosticRecoverFocus,
    _original.diagnosticActiveFocus: l.diagnosticActiveFocus,
    _original.diagnosticSwitchFocus: l.diagnosticSwitchFocus,
    _original.diagnosticConfirmWork: l.diagnosticConfirmWork,
    _original.diagnosticMilestones: l.diagnosticMilestones,
    _original.diagnosticMilestonesReview: l.diagnosticMilestonesReview,
    _original.diagnosticDeliverables: l.diagnosticDeliverables,
    _original.diagnosticDeliverablesReview: l.diagnosticDeliverablesReview,
    _original.diagnosticOutcomes: l.diagnosticOutcomes,
    _original.diagnosticOutcomesReview: l.diagnosticOutcomesReview,
    _original.diagnosticTargetPassed: l.diagnosticTargetPassed,
    _original.diagnosticTargetReview: l.diagnosticTargetReview,
    _original.diagnosticCapacityExceeded: l.diagnosticCapacityExceeded,
    _original.diagnosticCapacityReview: l.diagnosticCapacityReview,
    _original.diagnosticReserved: l.diagnosticReserved,
    _original.diagnosticReservedReview: l.diagnosticReservedReview,
    _original.diagnosticParent: l.diagnosticParent,
    _original.diagnosticParentReview: l.diagnosticParentReview,
    _original.diagnosticExternalTiming: l.diagnosticExternalTiming,
    _original.diagnosticExternalReview: l.diagnosticExternalReview,
    _original.diagnosticNoLeaf: l.diagnosticNoLeaf,
    _original.diagnosticNoLeafReview: l.diagnosticNoLeafReview,
    _original.diagnosticAvailability: l.diagnosticAvailability,
    _original.diagnosticAvailabilityReview: l.diagnosticAvailabilityReview,
    _original.diagnosticCancelledDependency: l.diagnosticCancelledDependency,
    _original.diagnosticCancelledReview: l.diagnosticCancelledReview,
    _original.diagnosticFlexibleExpired: l.diagnosticFlexibleExpired,
    _original.diagnosticFlexibleReview: l.diagnosticFlexibleReview,
    _original.diagnosticHardCapacity: l.diagnosticHardCapacity,
    _original.diagnosticHardReview: l.diagnosticHardReview,
    _original.diagnosticDueCommitments: l.diagnosticDueCommitments,
    _original.diagnosticDueReview: l.diagnosticDueReview,
    _original.diagnosticSetbacks: l.diagnosticSetbacks,
    _original.diagnosticSetbacksReview: l.diagnosticSetbacksReview,
    _original.diagnosticObstacles: l.diagnosticObstacles,
    _original.diagnosticObstaclesReview: l.diagnosticObstaclesReview,
    _original.diagnosticReviewGap: l.diagnosticReviewGap,
    _original.diagnosticReviewGapAction: l.diagnosticReviewGapAction,
    _original.diagnosticCritical: l.diagnosticCritical,
    _original.diagnosticCriticalReview: l.diagnosticCriticalReview,
    _original.diagnosticPortfolio: l.diagnosticPortfolio,
    _original.diagnosticGlobalCounts: l.diagnosticGlobalCounts,
    _original.diagnosticWorkloadMethod: l.diagnosticWorkloadMethod,
    _original.diagnosticEffortMethod: l.diagnosticEffortMethod,
    _original.diagnosticGraphMethod: l.diagnosticGraphMethod,
    _original.diagnosticDeadlineMethod: l.diagnosticDeadlineMethod,
    _original.diagnosticCapacityMethod: l.diagnosticCapacityMethod,
    _original.diagnosticCriticalMethod: l.diagnosticCriticalMethod,
    _original.diagnosticIntervalMethod: l.diagnosticIntervalMethod,
    _original.diagnosticAdvisoryMethod: l.diagnosticAdvisoryMethod,
    _original.diagnosticMissingEstimate: l.diagnosticMissingEstimate,
    _original.diagnosticMissingEstimateReview:
        l.diagnosticMissingEstimateReview,
    _original.diagnosticStartedUnknown: l.diagnosticStartedUnknown,
    _original.diagnosticStartedReview: l.diagnosticStartedReview,
    _original.diagnosticPrerequisite: l.diagnosticPrerequisite,
    _original.diagnosticPrerequisiteReview: l.diagnosticPrerequisiteReview,
    _original.diagnosticNoWindow: l.diagnosticNoWindow,
    _original.diagnosticNoWindowReview: l.diagnosticNoWindowReview,
    _original.diagnosticBusyWindow: l.diagnosticBusyWindow,
    _original.diagnosticBusyReview: l.diagnosticBusyReview,
    _original.diagnosticAllocated: l.diagnosticAllocated,
    _original.diagnosticAllocatedReview: l.diagnosticAllocatedReview,
    _original.diagnosticPreviewDeadline: l.diagnosticPreviewDeadline,
    _original.diagnosticPreviewDeadlineReview:
        l.diagnosticPreviewDeadlineReview,
    _original.diagnosticPendingPreparation: l.diagnosticPendingPreparation,
    _original.diagnosticPendingPreparationReview:
        l.diagnosticPendingPreparationReview,
    _original.diagnosticOutsideWindow: l.diagnosticOutsideWindow,
    _original.diagnosticOutsideWindowReview: l.diagnosticOutsideWindowReview,
    _original.diagnosticExistingReservation: l.diagnosticExistingReservation,
    _original.diagnosticExistingReservationReview:
        l.diagnosticExistingReservationReview,
    _original.diagnosticUnverifiedTiming: l.diagnosticUnverifiedTiming,
    _original.diagnosticUnverifiedTimingReview:
        l.diagnosticUnverifiedTimingReview,
  };

  final normalized = source.trim();

  final translated = translations[normalized];

  if (translated != null) {
    return translated;
  }

  final prefix = _original.diagnosticSwitchFocus;

  if (normalized.startsWith('$prefix ')) {
    final remainder = normalized.substring(prefix.length).trim();

    final continuation = translations[remainder];

    if (continuation != null) {
      return '${l.diagnosticSwitchFocus} $continuation';
    }
  }

  if (RegExp(r'^-?\d+(?:\.\d+)?$').hasMatch(normalized)) {
    return normalized;
  }

  if (Localizations.localeOf(c).languageCode == 'en' &&
      !RegExp(r'^[a-z][a-z0-9_.]*$').hasMatch(normalized)) {
    return normalized;
  }

  return l.diagnosticUntranslated;
}

String evidenceLabel(BuildContext context, String? code) {
  final l = context.l10n;

  if (code == null || code.trim().isEmpty) {
    return l.unknown;
  }

  return switch (code.trim()) {
    'ready' => l.ready,
    'active' => l.globalSearchActive,
    'on_hold' || 'project_on_hold' => l.onHold,
    'completed' => l.completed,
    'in_progress' => l.inProgress,
    'cancelled' => l.taskEditorCancelled,
    'archived' => l.taskEditorArchived,
    'blocked' => l.blocked,
    'overdue' => l.overdue,
    'upcoming' => l.upcoming,
    'hard' => l.taskEditorHard,
    'flexible' => l.taskEditorFlexible,
    'not_set' => l.notSet,
    'unknown' => l.unknown,
    'attention' => l.evAttention,
    'evidence_needed' || 'evidence_incomplete' => l.evNeeded,
    'no_detected_risk' => l.evHealthy,
    'outside_capacity_horizon' => l.evOutside,
    'planning' => l.evPlanning,
    'running' => l.evRunning,
    'paused' => l.evPaused,
    'ended' => l.evEnded,
    'interrupted' => l.evInterrupted,
    'closed' || 'project_closed' => l.diagnosticClosed,
    'no_open_tasks' => l.diagnosticNoOpenTasks,
    'elapsed_with_open_work' => l.diagnosticElapsedOpen,
    'availability_unknown' => l.diagnosticUnknownAvailability,
    'no_shortfall_detected' => l.diagnosticNoShortfall,
    'estimated_capacity_shortfall' => l.diagnosticShortfall,
    'reservation_pressure' => l.diagnosticReservation,
    'before_planned_start' => l.diagnosticBeforeStart,
    'no_verified_leaf' => l.diagnosticNoEligible,
    'suggestion' => l.nextSuggestedAction,
    'scheduled' => l.diagnosticScheduled,
    'dependency_blocked' => l.diagnosticDependency,
    'missing_duration_estimate' => l.diagnosticMissingDuration,
    'zero_duration_no_block_required' => l.diagnosticZeroDuration,
    'no_contiguous_capacity' => l.diagnosticNoCapacity,
    'deadline_prevents_placement' => l.diagnosticDeadline,
    'predecessor_unplaced' => l.diagnosticPredecessor,
    'external_dependency_unverified' => l.diagnosticExternal,
    'predecessor_timing_unverified' => l.diagnosticTiming,
    'explicit_commitment' => l.diagnosticExplicit,
    'required_preparation_pending' => l.diagnosticPreparation,
    'outside_planning_horizon' => l.diagnosticHorizon,
    'remaining_effort_unknown' => l.diagnosticRemainingUnknown,
    'task_completed' => l.diagnosticTaskCompleted,
    'task_cancelled' => l.diagnosticTaskCancelled,
    'task_on_hold' => l.diagnosticTaskHeld,
    'task_archived' => l.diagnosticTaskArchived,
    'stored_task_priority' || 'task_priority' => l.diagnosticPriority,
    'importance' || 'importance_level' => l.diagnosticImportance,
    'urgency' || 'urgency_level' => l.diagnosticUrgency,
    'goal_contribution' || 'goal_contribution_level' => l.diagnosticGoal,
    'delay_risk' || 'delay_risk_level' => l.diagnosticRisk,
    'deadline_slack' => l.diagnosticSlack,
    'energy_fit' => l.diagnosticEnergy,
    'context_fit' => l.diagnosticContext,
    'energy_mismatch' => l.diagnosticEnergyMismatch,
    'energy_neutral' => l.diagnosticEnergyNeutral,
    'energy_match' => l.diagnosticEnergyMatch,
    'context_switch' => l.diagnosticContextSwitch,
    'context_neutral' => l.diagnosticContextNeutral,
    'context_continues' => l.diagnosticContextContinues,
    'deadline_capacity_shortfall' => l.diagnosticDeadlineShortfall,
    'deadline_no_slack' => l.diagnosticNoSlack,
    'deadline_slack_within_hour' => l.diagnosticWithinHour,
    'deadline_slack_within_four_hours' => l.diagnosticWithinFour,
    'deadline_slack_above_four_hours' => l.diagnosticAboveFour,
    'within_range' => l.diagnosticWithinRange,
    'below_range' => l.diagnosticBelowRange,
    'above_range' => l.diagnosticAboveRange,
    _ => _translatedSource(context, code),
  };
}

Widget diagnosticEvidence(
  BuildContext context,
  String? source, {
  bool caption = false,
}) {
  final l = context.l10n;

  final label = evidenceLabel(context, source);

  final content = caption
      ? note(context, label)
      : Text(label, style: OverviewTypography.body(context));

  if (source == null ||
      source.trim().isEmpty ||
      label != l.diagnosticUntranslated) {
    return content;
  }

  return Column(
    crossAxisAlignment: CrossAxisAlignment.start,
    mainAxisSize: MainAxisSize.min,
    children: [
      content,
      Theme(
        data: Theme.of(context).copyWith(dividerColor: Colors.transparent),
        child: ExpansionTile(
          tilePadding: EdgeInsets.zero,
          childrenPadding: EdgeInsets.zero,
          title: Text(
            l.diagnosticOriginal,
            style: OverviewTypography.caption(context),
          ),
          children: [
            Align(
              alignment: AlignmentDirectional.centerStart,
              child: SelectableText(
                source,
                style: OverviewTypography.caption(context),
              ),
            ),
          ],
        ),
      ),
    ],
  );
}

String evidenceTime(BuildContext c, DateTime? value) {
  if (value == null) {
    return c.l10n.notSet;
  }

  final m = MaterialLocalizations.of(c);

  final time = m.formatTimeOfDay(
    TimeOfDay.fromDateTime(value),
    alwaysUse24HourFormat: MediaQuery.alwaysUse24HourFormatOf(c),
  );

  return '${m.formatShortDate(value)} · $time';
}

String evidenceMinutes(BuildContext c, int? n) {
  final l = c.l10n;

  if (n == null) {
    return l.unknown;
  }

  final h = n ~/ Duration.minutesPerHour;

  final m = n % Duration.minutesPerHour;

  if (h == 0) {
    return l.shortMinutes(m);
  }

  return m == 0 ? l.shortHours(h) : l.hoursAndMinutes(h, m);
}

String evidenceMillis(BuildContext c, int? n) {
  if (n == null) {
    return c.l10n.unknown;
  }

  if (n > 0 && n < Duration.millisecondsPerMinute) {
    return c.l10n.evShort;
  }

  return evidenceMinutes(c, n ~/ Duration.millisecondsPerMinute);
}

Widget note(BuildContext c, String text) {
  return Text(text, style: OverviewTypography.caption(c));
}

Widget heading(BuildContext c, String text) {
  return Text(text, style: OverviewTypography.section(c));
}

Widget stackItems(BuildContext c, List<Widget> children) {
  return Column(
    mainAxisSize: MainAxisSize.min,
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      for (var i = 0; i < children.length; i++) ...[
        if (i > 0) SizedBox(height: OverviewGeometry.gap(c) / 2),
        children[i],
      ],
    ],
  );
}

Widget accentText(BuildContext c, String text, Color color) {
  return Text(
    text,
    style: OverviewTypography.body(
      c,
    ).copyWith(color: color, fontWeight: FontWeight.w600),
  );
}

Widget evidenceAction(
  BuildContext c,
  String label,
  IconData icon,
  VoidCallback? tap, {
  bool primary = false,
  Key? key,
}) {
  final radius = BorderRadius.circular(OverviewGeometry.buttonRadius(c));

  return ElectricBorder(
    key: key,
    enabled: tap != null,
    borderRadius: radius,
    color: WorkspaceColors.of(c).green,
    child: OverviewGlassButton(
      label: label,
      icon: icon,
      onPressed: tap,
      emphasized: primary,
    ),
  );
}

Widget evidenceIcon(
  BuildContext c,
  String label,
  IconData icon,
  VoidCallback? tap,
) {
  return ElectricBorder(
    borderRadius: BorderRadius.circular(AppRadius.pill),
    enabled: tap != null,
    color: WorkspaceColors.of(c).mint,
    child: IconButton(tooltip: label, onPressed: tap, icon: Icon(icon)),
  );
}

Widget evidenceRow(
  BuildContext c,
  String title,
  VoidCallback tap, {
  String? subtitle,
  String? badge,
  Color? color,
  Key? key,
}) {
  final tone = color ?? WorkspaceColors.of(c).green;

  return ElectricBorder(
    key: key,
    color: tone,
    borderRadius: AppRadius.controlBorder,
    child: Material(
      type: MaterialType.transparency,
      child: InkWell(
        onTap: tap,
        borderRadius: AppRadius.controlBorder,
        focusColor: tone.withValues(alpha: .16),
        child: ConstrainedBox(
          constraints: const BoxConstraints(
            minHeight: AppSize.minimumTouchTarget,
          ),
          child: Padding(
            padding: const EdgeInsets.all(AppSpace.xs),
            child: Row(
              children: [
                Icon(Icons.circle, size: AppSpace.xs, color: tone),
                const SizedBox(width: AppSpace.sm),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        title,
                        style: OverviewTypography.body(
                          c,
                        ).copyWith(fontWeight: FontWeight.w600),
                      ),
                      if (subtitle != null) note(c, subtitle),
                      if (badge != null) accentText(c, badge, tone),
                    ],
                  ),
                ),
                Icon(Icons.chevron_right, color: AppColors.of(c).muted),
              ],
            ),
          ),
        ),
      ),
    ),
  );
}

Widget facts(BuildContext c, Map<String, Object?> values, {Color? color}) {
  final gap = OverviewGeometry.gap(c);

  final style = OverviewTypography.body(c);

  final scale = MediaQuery.textScalerOf(c);

  return LayoutBuilder(
    builder: (context, box) {
      var preferred = 0.0;

      for (final entry in values.entries) {
        final samples = [
          (entry.key, OverviewTypography.caption(c)),
          (
            entry.value?.toString() ?? c.l10n.unknown,
            style.copyWith(fontWeight: FontWeight.w700),
          ),
        ];

        for (final sample in samples) {
          final painter = TextPainter(
            text: TextSpan(text: sample.$1, style: sample.$2),
            textDirection: Directionality.of(c),
            textScaler: scale,
            locale: Localizations.localeOf(c),
            maxLines: 1,
          );

          try {
            painter.layout();
            if (painter.width > preferred) {
              preferred = painter.width;
            }
          } finally {
            painter.dispose();
          }
        }
      }

      preferred = (preferred + gap)
          .clamp(
            AppSize.minimumTouchTarget,
            box.maxWidth < AppSize.minimumTouchTarget
                ? AppSize.minimumTouchTarget
                : box.maxWidth,
          )
          .toDouble();

      final cols = ((box.maxWidth + gap) / (preferred + gap)).floor().clamp(
        1,
        values.isEmpty ? 1 : values.length,
      );

      final width = (box.maxWidth - gap * (cols - 1)) / cols;

      return Wrap(
        spacing: gap,
        runSpacing: gap / 2,
        children: [
          for (final item in values.entries)
            SizedBox(
              width: width,
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  note(c, item.key),
                  Text(
                    item.value?.toString() ?? c.l10n.unknown,
                    style: style.copyWith(
                      fontWeight: FontWeight.w700,
                      color: color ?? AppColors.of(c).text,
                    ),
                  ),
                ],
              ),
            ),
        ],
      );
    },
  );
}

Widget meter(BuildContext c, int done, int total, Color tone) {
  if (total <= 0) {
    return note(c, c.l10n.overviewUnavailableValue);
  }

  return ClipRRect(
    borderRadius: AppRadius.controlBorder,
    child: LinearProgressIndicator(
      value: (done / total).clamp(0.0, 1.0).toDouble(),
      minHeight: OverviewGeometry.progressHeight(c),
      backgroundColor: WorkspaceColors.of(c).separator,
      color: tone,
      semanticsValue: c.l10n.overviewCompletionCount(done, total),
    ),
  );
}

Widget panel(
  BuildContext c,
  String title,
  IconData icon,
  Color tone,
  List<Widget> children, {
  bool hero = false,
  Key? key,
}) {
  final content = stackItems(c, [
    Row(
      children: [
        Icon(icon, color: tone, size: OverviewGeometry.projectIcon(c)),
        const SizedBox(width: AppSpace.xs),
        Expanded(child: heading(c, title)),
      ],
    ),
    ...children,
  ]);

  if (hero) {
    return OverviewSurface(key: key, hero: true, child: content);
  }

  return GlassSurface(
    key: key,
    padding: OverviewGeometry.panelPadding(c),
    child: content,
  );
}

Widget disclosure(
  BuildContext c,
  String id,
  String title,
  IconData icon,
  Color color,
  Widget Function(BuildContext) content, {
  String? subtitle,
}) {
  return EvidenceGlassDisclosure(
    key: ValueKey<String>('evidence-disclosure-$id'),
    id: id,
    title: title,
    icon: icon,
    color: color,
    subtitle: subtitle,
    content: content,
  );
}

Widget metricView(BuildContext c, TodayEvidence m) {
  final l = c.l10n;

  final colors = WorkspaceColors.of(c);

  final unit = m.text('unit') ?? '';

  String amount(String key) {
    final value = m.number(key);

    if (value == null) {
      return l.notSet;
    }

    return '$value $unit'.trim();
  }

  final maintain = m.text('direction') == 'maintain';

  final pct = m.number('progress_percentage');

  return stackItems(c, [
    heading(c, m.requireText('name')),
    facts(c, {
      l.evCurrent: amount('current_value'),
      if (maintain)
        l.evRange:
            "${amount('maintain_min_value')} – ${amount('maintain_max_value')}"
      else
        l.evTarget: amount('target_value'),
    }),
    if (m.flag('needs_configuration') != false)
      accentText(c, l.evConfigure, colors.amber)
    else if (maintain)
      accentText(
        c,
        evidenceLabel(c, m.text('maintain_state')),
        m.flag('satisfied') == true ? colors.green : colors.amber,
      )
    else if (pct != null) ...[
      note(c, l.taskProgress(pct.round())),
      meter(c, pct.round(), 100, colors.green),
    ] else
      note(c, l.evUnavailable),
  ]);
}

Widget findingView(BuildContext c, TodayEvidence f, {bool full = false}) {
  final l = c.l10n;

  return stackItems(c, [
    diagnosticEvidence(c, f.text('explanation')),
    if (f.text('next_action') case final action?)
      diagnosticEvidence(c, action, caption: true),
    if (full)
      facts(c, {
        l.evRule: f.text('rule_id'),
        if (f.count('estimated_minutes') case final n?)
          l.evEstimate: evidenceMinutes(c, n),
        if (f.count('available_minutes') case final n?)
          l.evAvailable: evidenceMinutes(c, n),
        if (f.instant('due_at') case final d?)
          l.dueDate: evidenceTime(c, d.toLocal()),
      }),
  ]);
}
