import 'package:finishline/features/today/domain/overview_data.dart';
import 'package:finishline/features/today/domain/today_snapshot.dart';
import 'package:finishline/features/workspace/domain/workspace_record.dart';

import 'today_fixtures.dart';

final overviewFixtureTime = DateTime.utc(
  2026,
  12,
  28,
  1,
);

const overviewTaskOne = '01a256a9-63da-75a4-b7de-ce1b080e0711';

const overviewTaskTwo = '01a256a9-63da-75a4-b7de-ce1b080e0712';

const overviewTaskThree = '01a256a9-63da-75a4-b7de-ce1b080e0713';

const overviewTaskFour = '01a256a9-63da-75a4-b7de-ce1b080e0714';

const overviewProjectOne = '01a256a9-63da-75a4-b7de-ce1b080e0721';

const overviewProjectTwo = '01a256a9-63da-75a4-b7de-ce1b080e0722';

const overviewProjectThree = '01a256a9-63da-75a4-b7de-ce1b080e0723';

Map<String, Object?> overviewDashboardFixture() {
  final original = todayDashboardFixture();

  final existing = TodayEvidence.from(original);

  final template = existing.records('projects').first.values;

  Map<String, Object?> project({
    required String id,
    required String title,
    required int completed,
    required int open,
    required bool suggested,
  }) {
    return {
      ...template,
      'project_id': id,
      'title': title,
      'completed': completed,
      'open': open,
      'findings': <Object?>[],
      'action_state': suggested ? 'suggestion' : 'none',
      'next_action': suggested
          ? {
              'task_id': overviewTaskOne,
              'title': 'Finalize product design',
              'instruction': 'Complete the final product design.',
              'remaining_minutes': 45,
              'directly_blocked_dependents': 2,
              'deadline_influence': null,
            }
          : null,
    };
  }

  return {
    ...original,
    'as_of': overviewFixtureTime.toIso8601String(),
    'capacity_through': overviewFixtureTime
        .add(const Duration(days: 14))
        .toIso8601String(),
    'lookback_start': overviewFixtureTime
        .subtract(const Duration(days: 30))
        .toIso8601String(),
    'total_projects': 3,
    'omitted_projects': 0,
    'inbox': 0,
    'non_archived_task_counts': {
      'ready': 3,
      'in_progress': 0,
      'on_hold': 0,
      'completed': 6,
      'cancelled': 0,
      'standalone_open': 0,
    },
    'projects': [
      project(
        id: overviewProjectOne,
        title: 'Product launch',
        completed: 18,
        open: 7,
        suggested: true,
      ),
      project(
        id: overviewProjectTwo,
        title: 'Marketing site',
        completed: 12,
        open: 13,
        suggested: false,
      ),
      project(
        id: overviewProjectThree,
        title: 'User research',
        completed: 83,
        open: 17,
        suggested: false,
      ),
    ],
  };
}

List<WorkspaceRecord> overviewTaskFixtures() {
  WorkspaceRecord task({
    required String id,
    required String projectId,
    required String title,
    required String dueDate,
    required int priority,
  }) {
    return WorkspaceRecord.fromJson(
      WorkspaceKind.task,
      {
        'id': id,
        'project_id': projectId,
        'title': title,
        'revision': 1,
        'priority': priority,
        'status': 'ready',
        'type': 'task',
        'deadline': {
          'kind': 'hard',
          'due_date': dueDate,
        },
        'estimate': {
          'minimum_minutes': 30,
          'likely_minutes': 45,
          'maximum_minutes': 60,
        },
      },
    );
  }

  return [
    task(
      id: overviewTaskOne,
      projectId: overviewProjectOne,
      title: 'Finalize product design',
      dueDate: '2026-12-28',
      priority: 1,
    ),
    task(
      id: overviewTaskTwo,
      projectId: overviewProjectOne,
      title: 'Review launch checklist',
      dueDate: '2026-12-29',
      priority: 2,
    ),
    task(
      id: overviewTaskThree,
      projectId: overviewProjectTwo,
      title: 'Prepare demo assets',
      dueDate: '2026-12-30',
      priority: 3,
    ),
  ];
}

List<TodayCommitment> overviewCommitmentFixtures() {
  TodayCommitment commitment({
    required String id,
    required String taskId,
    required String title,
    required int hour,
  }) {
    final start = DateTime.utc(
      2026,
      12,
      28,
      hour - 8,
    );

    final end = start.add(
      const Duration(minutes: 45),
    );

    return TodayCommitment(
      evidence: TodayEvidence.from({
        'id': id,
        'task_id': taskId,
        'status': 'committed',
        'revision': 1,
        'start': start.toIso8601String(),
        'end': end.toIso8601String(),
      }),
      attention: CommitmentAttention.upcoming,
      taskTitle: title,
    );
  }

  return [
    commitment(
      id: 'commitment-1',
      taskId: overviewTaskOne,
      title: 'Finalize product design',
      hour: 10,
    ),
    commitment(
      id: 'commitment-2',
      taskId: overviewTaskTwo,
      title: 'Review launch checklist',
      hour: 11,
    ),
    commitment(
      id: 'commitment-3',
      taskId: overviewTaskFour,
      title: 'Team sync',
      hour: 14,
    ),
  ];
}

TodaySnapshot overviewSnapshotFixture() {
  return TodaySnapshot(
    dashboard: TodayDashboard(
      TodayEvidence.from(
        overviewDashboardFixture(),
      ),
    ),
    commitments: TodaySectionResult.available(
      TodayCommitments(
        items: overviewCommitmentFixtures(),
        elapsed: 0,
        missed: 0,
        upcoming: 3,
        sourceLimitReached: false,
      ),
    ),
    goals: const TodaySectionResult.available(
      <TodayGoal>[],
    ),
  );
}

OverviewData populatedOverviewFixture() {
  final snapshot = overviewSnapshotFixture();

  return OverviewData.compose(
    snapshot: snapshot,
    day: OverviewDay.from(
      overviewFixtureTime,
      'Asia/Shanghai',
    ),
    records: overviewTaskFixtures(),
    tasksComplete: true,
    focusMinutes: 135,
  );
}
