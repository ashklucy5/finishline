import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../design_system/components/controls.dart';
import '../../../design_system/components/feedback.dart';
import '../../../design_system/tokens/geometry.dart';
import '../../planning/presentation/planning_dialog.dart';
import '../application/execution_repository.dart';
import '../domain/execution_data.dart';
import 'execution_components.dart';

class ExecutionInsights extends ConsumerStatefulWidget {
  const ExecutionInsights({super.key});

  @override
  ConsumerState<ExecutionInsights> createState() => _ExecutionInsightsState();
}

class _ExecutionInsightsState extends ConsumerState<ExecutionInsights> {
  InsightsQuery? _query;

  Future<void> _selectPeriod() async {
    final now = DateTime.now();

    String date(DateTime value) {
      return value.toIso8601String().substring(0, 10);
    }

    final first = DateTime(now.year, now.month, now.day - 6);

    final tomorrow = DateTime(now.year, now.month, now.day + 1);

    final values = await showPlanningDialog(
      context,
      title: 'Execution reporting period',
      message:
          'The start date is inclusive and the end date '
          'is exclusive. Reports are based on recorded '
          'execution evidence.',
      confirmLabel: 'Load insights',
      fields: [
        PlanningField(
          key: 'from',
          label: 'From',
          initial: _query?.from ?? date(first),
          hint: 'YYYY-MM-DD',
        ),
        PlanningField(
          key: 'until',
          label: 'Until',
          initial: _query?.until ?? date(tomorrow),
          hint: 'YYYY-MM-DD',
        ),
        PlanningField(
          key: 'timezone',
          label: 'IANA time zone',
          initial: _query?.zone ?? '',
          hint: 'Asia/Tokyo',
        ),
      ],
    );

    if (values == null || !mounted) {
      return;
    }

    final from = values['from']!;
    final until = values['until']!;

    final start = DateTime.tryParse('${from}T00:00:00Z');
    final end = DateTime.tryParse('${until}T00:00:00Z');

    if (start == null ||
        end == null ||
        date(start) != from ||
        date(end) != until ||
        !end.isAfter(start) ||
        end.difference(start).inDays > ExecutionLimits.maximumInsightDays) {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(
          content: Text(
            'Choose a valid reporting period '
            'of no more than 90 days.',
          ),
        ),
      );

      return;
    }

    setState(() {
      _query = InsightsQuery(
        from: from,
        until: until,
        zone: values['timezone']!,
      );
    });
  }

  @override
  Widget build(BuildContext context) {
    final query = _query;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ExecutionPanel(
          title: 'Execution insights',
          action: AppButton(
            label: query == null ? 'Choose period' : 'Change period',
            variant: AppButtonVariant.secondary,
            icon: Icons.date_range_outlined,
            onPressed: _selectPeriod,
          ),
          child: Text(
            query == null
                ? 'Select a reporting period and time zone.'
                : '${query.from} – ${query.until} '
                      '(exclusive) · ${query.zone}',
          ),
        ),

        const SizedBox(height: AppSpace.md),

        if (query != null)
          ref
              .watch(executionInsightsProvider(query))
              .when(
                data: (report) => _ExecutionReport(report: report),
                loading: () =>
                    const AppLoading(label: 'Evaluating execution evidence…'),
                error: (error, _) => ExecutionError(
                  error: error,
                  onRetry: () {
                    ref.invalidate(executionInsightsProvider(query));
                  },
                ),
              ),
      ],
    );
  }
}

class _ExecutionReport extends StatelessWidget {
  const _ExecutionReport({required this.report});

  final ExecutionMap report;

  @override
  Widget build(BuildContext context) {
    final total = report.object('Total');

    final ended = total.number('EndedSessions');
    final reviewed = total.number('ReviewedSessions');

    final unreviewed = ended >= reviewed ? ended - reviewed : 0;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ExecutionPanel(
          title: 'Recorded effort',
          child: ExecutionFacts(
            facts: {
              'Observed focus': executionDuration(
                total.number('ObservedFocusMillis'),
              ),
              'Confirmed effort': executionDuration(
                total.number('ConfirmedSessionMillis'),
              ),
              'Ended sessions': '$ended',
              'Pending reviews': '$unreviewed',
            },
          ),
        ),

        const SizedBox(height: AppSpace.md),

        ExecutionPanel(
          title: 'Commitment outcomes',
          child: ExecutionFacts(
            facts: {
              'Due': '${total.number('CommitmentsDue')}',
              'Fulfilled': '${total.number('Fulfilled')}',
              'Missed': '${total.number('Missed')}',
              'Postponed': '${total.number('Postponed')}',
              'Cancelled': '${total.number('Cancelled')}',
              'Unresolved': '${total.number('OverdueOpen')}',
            },
          ),
        ),

        const SizedBox(height: AppSpace.md),

        ExecutionPanel(
          title: 'Recommended actions',
          child: report.rows('Guidance').isEmpty
              ? const Text(
                  'No additional guidance was identified '
                  'from this reporting period.',
                )
              : Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    for (final item in report.rows('Guidance')) ...[
                      if (item.optionalText('TaskTitle')?.isNotEmpty == true)
                        Text(
                          item.text('TaskTitle'),
                          style: Theme.of(context).textTheme.titleSmall,
                        ),

                      Text(item.text('Explanation')),

                      const SizedBox(height: AppSpace.xs),

                      Text(
                        item.text('NextAction'),
                        style: Theme.of(context).textTheme.bodyMedium,
                      ),

                      const SizedBox(height: AppSpace.xs),

                      for (final evidence in item.rows('Evidence'))
                        Text(
                          '${executionLabel(evidence.text('Metric'))}: '
                          '${evidence.number('Count')}',
                          style: Theme.of(context).textTheme.bodySmall,
                        ),

                      const Divider(),
                    ],

                    if (report.number('OmittedGuidance') > 0)
                      Text(
                        '${report.number('OmittedGuidance')} '
                        'additional findings omitted '
                        'by the bounded report.',
                      ),
                  ],
                ),
        ),

        const SizedBox(height: AppSpace.md),

        ExecutionPanel(
          title: 'Weekly execution',
          child: Column(
            children: [
              for (final week in report.rows('Weekly'))
                _ExecutionPeriodTile(
                  title:
                      '${week.text('From')} – '
                      '${week.text('Until')}',
                  metrics: week.object('Metrics'),
                ),
            ],
          ),
        ),

        const SizedBox(height: AppSpace.md),

        ExecutionPanel(
          title: 'Daily evidence',
          child: Column(
            children: [
              for (final day in report.rows('Daily'))
                _ExecutionPeriodTile(
                  title: day.text('Date'),
                  metrics: day.object('Metrics'),
                ),
            ],
          ),
        ),

        const SizedBox(height: AppSpace.md),

        ExecutionPanel(
          title: 'How to interpret this report',
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (report['Interpretation'] case final List values)
                for (final value in values)
                  if (value is String)
                    Padding(
                      padding: const EdgeInsets.only(bottom: AppSpace.xs),
                      child: Text(
                        value,
                        style: Theme.of(context).textTheme.bodySmall,
                      ),
                    ),
            ],
          ),
        ),
      ],
    );
  }
}

class _ExecutionPeriodTile extends StatelessWidget {
  const _ExecutionPeriodTile({required this.title, required this.metrics});

  final String title;
  final ExecutionMap metrics;

  @override
  Widget build(BuildContext context) {
    return ExpansionTile(
      key: PageStorageKey<String>('execution-period-$title'),
      tilePadding: EdgeInsets.zero,
      childrenPadding: const EdgeInsets.only(bottom: AppSpace.md),
      title: Text(title),
      subtitle: Text(executionDuration(metrics.number('ObservedFocusMillis'))),
      children: [
        ExecutionFacts(
          facts: {
            'Confirmed effort': executionDuration(
              metrics.number('ConfirmedSessionMillis'),
            ),
            'Reviewed sessions': '${metrics.number('ReviewedSessions')}',
            'Fulfilled': '${metrics.number('Fulfilled')}',
            'Missed': '${metrics.number('Missed')}',
          },
        ),
      ],
    );
  }
}
