import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import 'evidence_glass.dart';
import '../../../design_system/localization/localization_extension.dart';
import '../../../design_system/tokens/workspace_colors.dart';
import '../application/today_repository.dart';
import '../domain/today_snapshot.dart';
import 'today_components.dart';

abstract final class TodayDetails {
    static Future<void> _show<T extends Object>(
    BuildContext c,
    TodayRepository repo,
    String title,
    Future<T> Function() load,
    Widget Function(BuildContext, T) render,
  ) async {
    final inspector = _Inspector<T>(
      repo,
      title,
      load,
      render,
    );

    await EvidenceGlassOverlay.show(
      context: c,
      child: inspector,
    );
  }

  static Future<void> task(
    BuildContext context,
    TodayRepository repo,
    String taskId,
  ) {
    return _show<TodayEvidence>(
      context,
      repo,
      context.l10n.taskDetails,
      () => repo.task(taskId),
      (c, t) {
        final l = c.l10n;

        final estimate = t.object('estimate');

        final deadline = t.object('deadline');

        final due =
            deadline?.instant('due_at') ?? deadline?.instant('flexible_until');

        final date = DateTime.tryParse(deadline?.text('due_date') ?? '');

        return stackItems(c, [
          heading(c, t.requireText('title')),
          accentText(
            c,
            evidenceLabel(c, t.text('status')),
            WorkspaceColors.of(c).mint,
          ),
          if (t.text('description') case final description?) Text(description),
          facts(c, {
            l.taskEditorPriority: t.integer('priority'),
            l.evLikely: evidenceMinutes(c, estimate?.count('likely_minutes')),
            l.evMin: evidenceMinutes(c, estimate?.count('minimum_minutes')),
            l.evMax: evidenceMinutes(c, estimate?.count('maximum_minutes')),
            if (deadline != null) ...{
              l.taskEditorDeadlineType: evidenceLabel(c, deadline.text('kind')),
              l.dueDate: date == null
                  ? evidenceTime(c, due?.toLocal())
                  : MaterialLocalizations.of(c).formatShortDate(date),
            },
            l.evRevision: t.requireCount('revision'),
          }),
          note(c, l.evEstimateHint),
        ]);
      },
    );
  }

  static Future<void> project(
    BuildContext context,
    TodayRepository repo,
    TodayProject summary,
  ) {
    return _show<TodayProjectDetails>(
      context,
      repo,
      context.l10n.evProject,
      () => repo.project(summary.id),
      (c, d) {
        final l = c.l10n;

        final rev = d.graph.requireCount('graph_revision');

        final next = d.suggestion;

        final names = {
          for (final row in d.tasks) row.text('id'): row.text('title'),
        };

        final omitted = summary.evidence.requireCount('omitted_findings');

        final color = WorkspaceColors.of(c);

        return stackItems(c, [
          heading(c, d.project.requireText('title')),
          facts(c, {l.evGraph: rev, l.evOldGraph: summary.graphRevision}),
          if (rev != summary.graphRevision)
            accentText(c, l.evChanged, color.amber),
          if (next == null)
            note(c, l.overviewNoRecommendation)
          else ...[
            heading(c, l.nextSuggestedAction),
            if (next.text('instruction') case final text?)
              diagnosticEvidence(c, text),
            for (final reason in next.strings('reasons'))
              diagnosticEvidence(c, reason, caption: true),
            if (next.flag('finish_pending') == true) note(c, l.evPending),
            if (next.text('task_id') case final id?)
              Align(
                alignment: AlignmentDirectional.centerStart,
                child: evidenceAction(
                  c,
                  l.overviewReviewTask,
                  Icons.task_alt,
                  () => task(c, repo, id),
                  primary: true,
                ),
              ),
          ],
          const Divider(),
          heading(c, l.evRanked),
          note(c, l.evRanking),
          if (d.ranked.isEmpty) note(c, l.evNone),
          for (final row in d.ranked.take(TodayPolicy.inspectorRows)) ...[
            evidenceRow(
              c,
              names[row.text('task_id')] ?? l.taskDetails,
              () => task(c, repo, row.requireText('task_id')),
              subtitle: row.text('policy_version'),
            ),
            for (final r in row.records('reasons'))
              note(
                c,
                [
                  evidenceLabel(c, r.text('code') ?? r.text('factor')),
                  if (r.flag('known') == true)
                    evidenceLabel(c, r.text('evidence') ?? l.evSource)
                  else
                    l.unknown,
                ].join(' · '),
              ),
          ],
          if (d.ranked.length > TodayPolicy.inspectorRows)
            note(
              c,
              l.overviewCompletionCount(
                TodayPolicy.inspectorRows,
                d.ranked.length,
              ),
            ),
          heading(c, l.evExcluded),
          if (d.excluded.isEmpty) note(c, l.evNone),
          for (final row in d.excluded.take(TodayPolicy.inspectorRows))
            evidenceRow(
              c,
              row.requireText('title'),
              () => task(c, repo, row.requireText('task_id')),
              subtitle: row
                  .strings('codes')
                  .map((x) => evidenceLabel(c, x))
                  .join(' · '),
              color: color.amber,
            ),
          if (d.excluded.length > TodayPolicy.inspectorRows)
            note(
              c,
              l.overviewCompletionCount(
                TodayPolicy.inspectorRows,
                d.excluded.length,
              ),
            ),
          heading(c, l.taskEditorEvidence),
          if (summary.findings.isEmpty) note(c, l.evNone),
          for (final f in summary.findings) findingView(c, f, full: true),
          if (omitted > 0) facts(c, {l.evOmitted: omitted}),
          Align(
            alignment: AlignmentDirectional.centerStart,
            child: previewButton(c, repo, summary.id),
          ),
        ]);
      },
    );
  }

  static Widget previewButton(BuildContext c, TodayRepository repo, String id) {
    return evidenceAction(
      c,
      c.l10n.evPreview,
      Icons.calendar_month_outlined,
      repo.supports('schedule.preview') && repo.supports('project.get')
          ? () => schedule(c, repo, id)
          : null,
    );
  }

  static Future<void> schedule(
    BuildContext context,
    TodayRepository repo,
    String projectId,
  ) {
    return _show<TodaySchedule>(
      context,
      repo,
      context.l10n.evPreview,
      () => repo.schedule(projectId),
      (c, p) {
        final l = c.l10n;

        final f = p.feasibility;

        final findings = f.records('findings');

        String local(DateTime? time) {
          return evidenceTime(c, time?.toLocal());
        }

        return stackItems(c, [
          accentText(c, l.evReadOnly, WorkspaceColors.of(c).mint),
          note(c, l.evPreviewHint),
          facts(c, {
            l.timeZone: p.timezone,
            l.planStart: local(p.start),
            l.planEnd: local(p.end),
            l.evFree: evidenceMillis(c, f.count('available_ms')),
            l.evPlanned: evidenceMillis(c, f.count('work_ms')),
            l.evRemainingTime: evidenceMillis(c, f.count('remaining_ms')),
            l.evScheduled: f.count('scheduled'),
            l.planUnscheduled: f.count('unscheduled'),
            l.evExcluded: f.count('excluded'),
            l.evGraph: p.evidence.count('graph_revision'),
          }),
          for (final row in p.decisions.take(TodayPolicy.inspectorRows)) ...[
            evidenceRow(
              c,
              row.requireText('title'),
              () => task(c, repo, row.requireText('task_id')),
              subtitle: evidenceLabel(c, row.text('reason')),
            ),
            if (row.object('block') case final b?)
              note(
                c,
                "${local(b.instant('start'))} – ${local(b.instant('end'))}",
              ),
          ],
          if (p.decisions.length > TodayPolicy.inspectorRows)
            note(
              c,
              l.overviewCompletionCount(
                TodayPolicy.inspectorRows,
                p.decisions.length,
              ),
            ),
          for (final row in findings.take(TodayPolicy.inspectorRows)) ...[
            heading(c, row.text('title') ?? l.taskEditorEvidence),
            diagnosticEvidence(
              c,
              row.text('detail') ?? row.text('reason'),
              caption: true,
            ),
            if (row.text('suggestion') case final suggestion?)
              diagnosticEvidence(c, suggestion, caption: true),
          ],
          if (findings.length > TodayPolicy.inspectorRows) note(c, l.evLimited),
        ]);
      },
    );
  }

  static Future<void> goal(
    BuildContext context,
    TodayRepository repo,
    String goalId,
  ) {
    return _show<TodayGoal>(
      context,
      repo,
      context.l10n.goalsProgress,
      () => repo.goal(goalId),
      (c, g) {
        final l = c.l10n;

        final metrics = g.metrics.value;

        return stackItems(c, [
          heading(c, g.title),
          note(c, evidenceLabel(c, g.evidence.text('status'))),
          if (g.evidence.text('outcome') case final outcome?) Text(outcome),
          if (g.evidence.text('success_criteria') case final criteria?) ...[
            heading(c, l.evSuccess),
            Text(criteria),
          ],
          if (metrics == null)
            note(c, l.evUnavailable)
          else ...[
            if (metrics.isEmpty) note(c, l.evNoMetrics),
            for (final m in metrics) metricView(c, m),
            if (metrics.length >= TodayPolicy.metricLimit) note(c, l.evLimited),
          ],
        ]);
      },
    );
  }
}

class _Inspector<T extends Object> extends ConsumerStatefulWidget {
  const _Inspector(this.repo, this.title, this.load, this.render);

  final TodayRepository repo;
  final String title;
  final Future<T> Function() load;
  final Widget Function(BuildContext, T) render;

  @override
  ConsumerState<_Inspector<T>> createState() {
    return _InspectorState<T>();
  }
}

class _InspectorState<T extends Object> extends ConsumerState<_Inspector<T>> {
  late Future<T> _future;

  @override
  void initState() {
    super.initState();

    _future = Future.sync(widget.load);
  }

  @override
  Widget build(BuildContext context) {
    final c = context;

    final l = c.l10n;

    final current = identical(widget.repo, ref.watch(todayRepositoryProvider));

    return stackItems(c, [
      Row(
        children: [
          Expanded(child: heading(c, widget.title)),
          evidenceIcon(c, l.evClose, Icons.close, () => Navigator.of(c).pop()),
        ],
      ),
      const Divider(),
      if (!current)
        note(c, l.evUnavailable)
      else
        FutureBuilder<T>(
          future: _future,
          builder: (context, s) {
            if (s.connectionState != ConnectionState.done) {
              return note(c, l.loading);
            }

            final value = s.data;

            if (value == null || s.hasError) {
              return stackItems(c, [
                note(c, l.evUnavailable),
                Align(
                  alignment: AlignmentDirectional.centerStart,
                  child: evidenceAction(c, l.retry, Icons.refresh, () {
                    setState(() {
                      _future = Future.sync(widget.load);
                    });
                  }),
                ),
              ]);
            }

            return widget.render(context, value);
          },
        ),
    ]);
  }
}
