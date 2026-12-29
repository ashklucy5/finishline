import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/time/calendar_time.dart';
import '../../execution/application/execution_repository.dart';
import '../../execution/domain/execution_data.dart';
import '../../workspace/application/workspace_repository.dart';
import '../../workspace/domain/workspace_record.dart';
import '../domain/overview_data.dart';
import '../domain/today_snapshot.dart';
import 'today_repository.dart';

typedef OverviewRequest = ({
  TodayLoad load,
  String zone,
});

final overviewDataProvider = FutureProvider.autoDispose
    .family<OverviewData, OverviewRequest>(
  (ref, request) async {
    final workspace = ref.watch(workspaceRepositoryProvider);

    final execution = ref.watch(executionRepositoryProvider);

    final repository = OverviewRepository(
      workspace: workspace,
      execution: execution,
      today: request.load.repository,
    );

    var disposed = false;

    ref.onDispose(() {
      disposed = true;
    });

    return repository.load(
      snapshot: request.load.snapshot,
      zone: request.zone,
      current: () => !disposed,
    );
  },
  retry: (_, _) => null,
);

class OverviewRepository {
  const OverviewRepository({
    required this.workspace,
    required this.execution,
    required this.today,
  });

  final WorkspaceRepository workspace;

  final ExecutionRepository execution;

  final TodayRepository today;

  void _check(bool Function() current) {
    if (!current()) {
      throw const TodayReadCancelled();
    }
  }

  Future<OverviewData> load({
    required TodaySnapshot snapshot,
    required String zone,
    required bool Function() current,
  }) async {
    final day = OverviewDay.from(
      today.now(),
      zone,
    );

    final dashboard = snapshot.dashboard;

    final expectedOpen =
        dashboard.taskCounts.requireCount('ready') +
        dashboard.taskCounts.requireCount('in_progress') +
        dashboard.taskCounts.requireCount('on_hold');

    final tasks = <String, WorkspaceRecord>{};

    var complete = expectedOpen == 0;

    _check(current);

    if (expectedOpen > 0 && workspace.supports('task.list')) {
      try {
        var exhausted = false;

        for (
          var page = 0;
          page < OverviewPolicy.maximumTaskPages;
          page++
        ) {
          _check(current);

          final result = await workspace.list(
            const WorkspaceLocation(WorkspaceKind.task),
            page: page,
          );

          _check(current);

          for (final record in result.records) {
            if (!record.archived &&
                OverviewPolicy.openStatuses.contains(record.status)) {
              tasks[record.id] = record;
            }
          }

          if (!result.hasMore) {
            exhausted = true;
            break;
          }

          if (tasks.length == expectedOpen) {
            exhausted = true;
            break;
          }
        }

        complete = exhausted && tasks.length == expectedOpen;
      } on TodayReadCancelled {
        rethrow;
      } catch (_) {
        complete = false;
      }
    }

    final suggested = dashboard.firstSuggestedProject
        ?.recommendation
        ?.text('task_id');

    if (suggested != null &&
        !tasks.containsKey(suggested) &&
        today.supports('task.get')) {
      try {
        _check(current);

        final evidence = await today.task(suggested);

        _check(current);

        final task = WorkspaceRecord.fromJson(
          WorkspaceKind.task,
          evidence.values,
        );

        if (!task.archived &&
            OverviewPolicy.openStatuses.contains(task.status)) {
          tasks[task.id] = task;
        }
      } on TodayReadCancelled {
        rethrow;
      } catch (_) {
        complete = false;
      }
    }

    String? activeTitle;

    final activeId = dashboard.activeFocus?.text('task_id');

    if (activeId != null) {
      activeTitle = tasks[activeId]?.title;

      if (activeTitle == null && today.supports('task.get')) {
        try {
          _check(current);

          final active = await today.task(activeId);

          _check(current);

          activeTitle = active.text('title');
        } on TodayReadCancelled {
          rethrow;
        } catch (_) {
          activeTitle = null;
        }
      }
    }

    int? focusMinutes;

    if (execution.supports(ExecutionActions.insights)) {
      try {
        _check(current);

        final report = await execution.insights(
          InsightsQuery(
            from: calendarDateText(day.date),
            until: calendarDateText(day.tomorrow),
            zone: day.zone,
          ),
        );

        _check(current);

        final milliseconds = report
            .object('Total')
            .number('ObservedFocusMillis');

        if (milliseconds >= 0) {
          focusMinutes = milliseconds ~/ Duration.millisecondsPerMinute;
        }
      } on TodayReadCancelled {
        rethrow;
      } catch (_) {
        focusMinutes = null;
      }
    }

    final source = snapshot.commitments.value;

    var commitments = source?.items ?? const <TodayCommitment>[];

    var scheduleComplete = source != null &&
        !source.sourceLimitReached &&
        source.matchingCount <= source.items.length;

    if (source != null &&
        source.matchingCount > source.items.length &&
        workspace.supports('commitment.list')) {
      try {
        _check(current);

        final rows = TodayEvidence.decodeList(
          await workspace.api.call(
            'commitment.list',
            const {
              'limit': TodayPolicy.commitmentLimit,
            },
          ),
        );

        _check(current);

        final all = <TodayCommitment>[];

        final knownTitles = {
          for (final task in tasks.values) task.id: task.title,
          for (final item in source.items)
            if (item.taskTitle != null)
              item.taskId: item.taskTitle!,
        };

        for (final row in rows) {
          if (row.text('status') != 'committed') {
            continue;
          }

          final start = row.requireInstant('start');
          final end = row.requireInstant('end');

          if (!day.contains(start) || !end.isAfter(start)) {
            continue;
          }

          final id = row.requireText('task_id');

          all.add(
            TodayCommitment(
              evidence: row,
              taskTitle: knownTitles[id],
              attention: end.isAfter(dashboard.asOf)
                  ? CommitmentAttention.upcoming
                  : CommitmentAttention.elapsed,
            ),
          );
        }

        commitments = all;

        scheduleComplete = rows.length < TodayPolicy.commitmentLimit;
      } on TodayReadCancelled {
        rethrow;
      } catch (_) {
        scheduleComplete = false;
      }
    }

    _check(current);

    return OverviewData.compose(
      snapshot: snapshot,
      day: day,
      records: tasks.values.toList(growable: false),
      tasksComplete: complete,
      focusMinutes: focusMinutes,
      commitments: commitments,
      scheduleComplete: scheduleComplete,
      activeTaskTitle: activeTitle,
    );
  }
}
