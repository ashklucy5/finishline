import 'package:flutter/material.dart';

import '../../../design_system/components/feedback.dart';
import '../../../design_system/surfaces/glass_surface.dart';
import '../../../design_system/tokens/colors.dart';
import '../../../design_system/tokens/geometry.dart';
import '../../../design_system/tokens/workspace_colors.dart';
import '../domain/today_snapshot.dart';

String todayLabel(String? value) {
  if (value == null || value.isEmpty) {
    return 'Unknown';
  }

  final words = value.replaceAll('_', ' ').split(' ');

  return words
      .where((word) => word.isNotEmpty)
      .map((word) => '${word[0].toUpperCase()}${word.substring(1)}')
      .join(' ');
}

String todayMinutes(int? minutes) {
  if (minutes == null) {
    return 'Unknown';
  }

  final hours = minutes ~/ 60;
  final remainder = minutes % 60;

  if (hours == 0) {
    return '$remainder min';
  }

  if (remainder == 0) {
    return '$hours h';
  }

  return '$hours h $remainder min';
}

String todayDurationMillis(int? milliseconds) {
  if (milliseconds == null) {
    return 'Unknown';
  }

  if (milliseconds > 0 && milliseconds < 60000) {
    return 'Less than 1 min';
  }

  return todayMinutes(milliseconds ~/ 60000);
}

String todayTimestamp(BuildContext context, DateTime? value) {
  if (value == null) {
    return 'Not set';
  }

  final local = value.toLocal();

  final localization = MaterialLocalizations.of(context);

  final date = localization.formatShortDate(local);

  final time = localization.formatTimeOfDay(
    TimeOfDay.fromDateTime(local),
    alwaysUse24HourFormat: MediaQuery.alwaysUse24HourFormatOf(context),
  );

  return '$date · $time';
}

String todayNumber(num? value) {
  if (value == null) {
    return 'Unknown';
  }

  if (value == value.roundToDouble()) {
    return value.toInt().toString();
  }

  return value.toStringAsFixed(2);
}

StatusTone todayHealthTone(String state) {
  return switch (state) {
    'attention' => StatusTone.warning,
    'evidence_needed' => StatusTone.warning,
    'no_detected_risk' => StatusTone.success,
    'on_hold' => StatusTone.blocked,
    _ => StatusTone.neutral,
  };
}

class TodayMuted extends StatelessWidget {
  const TodayMuted(this.text, {super.key});

  final String text;

  @override
  Widget build(BuildContext context) {
    return Text(
      text,
      style: Theme.of(
        context,
      ).textTheme.bodySmall?.copyWith(color: AppColors.of(context).muted),
    );
  }
}

class TodaySection extends StatelessWidget {
  const TodaySection({
    super.key,
    required this.title,
    required this.child,
    this.icon,
    this.elevated = false,
  });

  final String title;
  final Widget child;

  final IconData? icon;
  final bool elevated;

  @override
  Widget build(BuildContext context) {
    return GlassSurface(
      role: elevated ? GlassRole.elevated : GlassRole.surface,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              if (icon != null) ...[
                Icon(
                  icon,
                  size: AppSize.icon,
                  color: WorkspaceColors.of(context).sectionIcon(icon),
                ),
                const SizedBox(width: AppSpace.xs),
              ],
              Expanded(
                child: Text(
                  title,
                  style: Theme.of(context).textTheme.titleMedium,
                ),
              ),
            ],
          ),
          const SizedBox(height: AppSpace.md),
          child,
        ],
      ),
    );
  }
}

class TodayFacts extends StatelessWidget {
  const TodayFacts({super.key, required this.values});

  final List<({String label, String value})> values;

  @override
  Widget build(BuildContext context) {
    return Wrap(
      spacing: AppSpace.xl,
      runSpacing: AppSpace.md,
      children: [
        for (final item in values)
          ConstrainedBox(
            constraints: const BoxConstraints(
              maxWidth: AppSize.preferenceWidth,
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              mainAxisSize: MainAxisSize.min,
              children: [
                TodayMuted(item.label),
                const SizedBox(height: AppSpace.xxs),
                Text(
                  item.value,
                  style: Theme.of(context).textTheme.titleMedium,
                ),
              ],
            ),
          ),
      ],
    );
  }
}

class TodayLink extends StatelessWidget {
  const TodayLink({
    super.key,
    required this.title,
    required this.onPressed,
    this.subtitle,
    this.status,
  });

  final String title;
  final String? subtitle;
  final Widget? status;
  final VoidCallback onPressed;

  @override
  Widget build(BuildContext context) {
    return Material(
      color: Colors.transparent,
      child: InkWell(
        borderRadius: AppRadius.controlBorder,
        onTap: onPressed,
        child: Padding(
          padding: const EdgeInsets.symmetric(vertical: AppSpace.sm),
          child: Row(
            children: [
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(title, style: Theme.of(context).textTheme.titleSmall),
                    if (subtitle != null) ...[
                      const SizedBox(height: AppSpace.xxs),
                      TodayMuted(subtitle!),
                    ],
                    if (status != null) ...[
                      const SizedBox(height: AppSpace.xs),
                      status!,
                    ],
                  ],
                ),
              ),
              const SizedBox(width: AppSpace.xs),
              Icon(
                Icons.chevron_right,
                size: AppSize.icon,
                color: AppColors.of(context).muted,
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class TodayMetric extends StatelessWidget {
  const TodayMetric({super.key, required this.metric});

  final TodayEvidence metric;

  @override
  Widget build(BuildContext context) {
    final percentage = metric.number('progress_percentage');

    final configured = metric.flag('needs_configuration') == false;

    final satisfied = metric.flag('satisfied') == true;

    final unit = metric.text('unit') ?? '';

    String amount(String key) {
      final value = todayNumber(metric.number(key));

      return unit.isEmpty ? value : '$value $unit';
    }

    final maintain = metric.text('direction') == 'maintain';

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          metric.requireText('name'),
          style: Theme.of(context).textTheme.titleSmall,
        ),
        const SizedBox(height: AppSpace.xs),
        TodayMuted('Current: ${amount('current_value')}'),
        if (maintain) ...[
          TodayMuted(
            'Range: '
            '${metric.number('maintain_min_value') == null ? 'No minimum' : amount('maintain_min_value')}'
            ' – '
            '${metric.number('maintain_max_value') == null ? 'No maximum' : amount('maintain_max_value')}',
          ),
        ] else ...[
          TodayMuted('Target: ${amount('target_value')}'),
        ],
        const SizedBox(height: AppSpace.xs),
        if (!configured)
          const AppStatus(
            label: 'Configuration needed',
            tone: StatusTone.warning,
          )
        else if (maintain)
          AppStatus(
            label: todayLabel(metric.text('maintain_state')),
            tone: satisfied ? StatusTone.success : StatusTone.warning,
          )
        else if (percentage != null) ...[
          TodayMuted('${todayNumber(percentage)}% of metric target'),
          const SizedBox(height: AppSpace.xs),
          Semantics(
            label: '${metric.requireText('name')} progress',
            child: LinearProgressIndicator(
              value: percentage.toDouble() / 100,
              color: AppColors.of(context).action,
            ),
          ),
        ] else
          const TodayMuted('Progress evidence unavailable.'),
      ],
    );
  }
}

class TodayFinding extends StatelessWidget {
  const TodayFinding({super.key, required this.finding, this.showCode = false});

  final TodayEvidence finding;
  final bool showCode;

  @override
  Widget build(BuildContext context) {
    final instruction = finding.text('next_action');

    return Padding(
      padding: const EdgeInsets.symmetric(vertical: AppSpace.xs),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(finding.requireText('explanation')),
          if (instruction != null) ...[
            const SizedBox(height: AppSpace.xs),
            TodayMuted(instruction),
          ],
          if (showCode) ...[
            const SizedBox(height: AppSpace.xs),
            TodayMuted('Rule: ${finding.requireText('rule_id')}'),
            if (finding.count('estimated_minutes') != null)
              TodayMuted(
                'Estimated: '
                '${todayMinutes(finding.count('estimated_minutes'))}',
              ),
            if (finding.count('available_minutes') != null)
              TodayMuted(
                'Available: '
                '${todayMinutes(finding.count('available_minutes'))}',
              ),
            if (finding.instant('due_at') != null)
              TodayMuted(
                'Deadline: '
                '${todayTimestamp(context, finding.instant('due_at'))}',
              ),
          ],
        ],
      ),
    );
  }
}
