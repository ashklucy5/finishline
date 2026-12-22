import 'package:finishline/core/native/native_protocol.dart';
import 'package:finishline/features/today/application/today_repository.dart';

final todayFixtureTime = DateTime.utc(2026, 12, 22, 9);

const todayProjectId = '01a256a9-63da-75a4-b7de-ce1b080e07e5';
const todayTaskId = '01a256a9-63da-75a4-b7de-ce1b080e07e6';
const todayGoalId = '01a256a9-63da-75a4-b7de-ce1b080e07e7';
const todayMetricId = '01a256a9-63da-75a4-b7de-ce1b080e07e8';
const todayCommitmentId = '01a256a9-63da-75a4-b7de-ce1b080e07e9';

Map<String, Object?> todayDashboardFixture({
  bool empty = false,
  bool configured = true,
}) {
  return {
    'rules_version': 1,
    'as_of': todayFixtureTime.toIso8601String(),
    'lookback_start': todayFixtureTime
        .subtract(const Duration(days: 30))
        .toIso8601String(),
    'capacity_through': todayFixtureTime
        .add(const Duration(days: 14))
        .toIso8601String(),
    'total_projects': empty ? 0 : 1,
    'omitted_projects': 0,
    'inbox': empty ? 0 : 2,
    'active_focus': null,
    'interpretation': [
      'Recommendations are advisory.',
      'Capacity is shared across projects.',
      'Unknown effort is not treated as zero.',
    ],
    'shared_capacity': {
      'configured': configured,
      'calendar_free_minutes': configured ? 960 : null,
      'unreserved_minutes': configured ? 900 : null,
    },
    'non_archived_task_counts': {
      'ready': empty ? 0 : 4,
      'in_progress': 0,
      'on_hold': 0,
      'completed': empty ? 0 : 1,
      'cancelled': 0,
      'standalone_open': 0,
    },
    'projects': empty
        ? <Object?>[]
        : [
            {
              'project_id': todayProjectId,
              'title': 'Product launch',
              'status': 'active',
              'state': 'evidence_needed',
              'priority': 2,
              'project_revision': 3,
              'graph_revision': 4,
              'start_at': null,
              'target_at': null,
              'target_assessment': 'evidence_incomplete',
              'open': 4,
              'completed': 1,
              'cancelled': 0,
              'on_hold': 0,
              'graph_eligible': 1,
              'start_blocked': 2,
              'finish_blocked': 0,
              'timing_unverified': 1,
              'container_tasks': 0,
              'unknown_effort_tasks': 1,
              'known_leaf_minutes': 120,
              'workload_complete': false,
              'remaining_critical_path_minutes': null,
              'calendar_free_before_target': null,
              'unreserved_before_target': null,
              'next_action': {
                'task_id': todayTaskId,
                'title': 'Review design specification',
                'instruction': 'Verify the requirements before design begins.',
                'directly_blocked_dependents': 2,
                'deadline_influence': null,
                'remaining_minutes': 25,
              },
              'action_state': 'suggestion',
              'findings': [
                {
                  'rule_id': 'missing_effort',
                  'priority': 2,
                  'task_id': null,
                  'task_title': '',
                  'count': 1,
                  'due_at': null,
                  'estimated_minutes': null,
                  'available_minutes': null,
                  'explanation': 'One task has unknown remaining effort.',
                  'next_action': 'Review the task estimate.',
                },
              ],
              'omitted_findings': 0,
              'outcomes': {
                'open_milestones': 1,
                'overdue_milestones': 0,
                'missed_milestones': 0,
                'pending_deliverables': 1,
                'rejected_deliverables': 0,
              },
            },
          ],
  };
}

Map<String, Object?> todayGoalFixture() {
  return {
    'id': todayGoalId,
    'title': 'Complete launch preparation',
    'status': 'active',
    'outcome': 'Complete the required launch work.',
    'success_criteria': 'All required deliverables are verified.',
    'revision': 1,
  };
}

Map<String, Object?> todayMetricFixture() {
  return {
    'id': todayMetricId,
    'goal_id': todayGoalId,
    'name': 'Verified deliverables',
    'direction': 'increase',
    'unit': 'items',
    'current_value': 2,
    'baseline_value': 0,
    'target_value': 4,
    'progress_percentage': 50,
    'satisfied': false,
    'maintain_state': '',
    'needs_configuration': false,
  };
}

Map<String, Object?> todayTaskFixture() {
  return {
    'id': todayTaskId,
    'title': 'Review design specification',
    'description': 'Review the stored product requirements.',
    'status': 'ready',
    'priority': 2,
    'revision': 3,
    'estimate': {
      'minimum_minutes': 20,
      'likely_minutes': 25,
      'maximum_minutes': 40,
    },
    'deadline': null,
  };
}

Map<String, Object?> todayCommitmentFixture({String status = 'committed'}) {
  return {
    'id': todayCommitmentId,
    'task_id': todayTaskId,
    'start': todayFixtureTime
        .subtract(const Duration(hours: 2))
        .toIso8601String(),
    'end': todayFixtureTime
        .subtract(const Duration(hours: 1))
        .toIso8601String(),
    'status': status,
    'revision': 1,
  };
}

TodayRepository fakeTodayRepository({
  bool empty = false,
  bool configured = true,
  bool Function(String action)? shouldFail,
  void Function(String action, Map<String, Object?> params)? onRequest,
}) {
  const actions = {
    'dashboard.get',
    'commitment.list',
    'goal.list',
    'goal.get',
    'goal_metric.list',
    'task.get',
  };

  return TodayRepository(
    supports: actions.contains,
    clock: () => todayFixtureTime,
    read: (action, params) async {
      onRequest?.call(action, params);

      if (shouldFail?.call(action) == true) {
        throw const NativeFailure(
          'unavailable',
          'Temporary local evidence failure.',
        );
      }

      return switch (action) {
        'dashboard.get' => todayDashboardFixture(
          empty: empty,
          configured: configured,
        ),
        'commitment.list' => empty ? <Object?>[] : [todayCommitmentFixture()],
        'goal.list' => empty ? <Object?>[] : [todayGoalFixture()],
        'goal.get' => todayGoalFixture(),
        'goal_metric.list' => [todayMetricFixture()],
        'task.get' => todayTaskFixture(),
        _ => throw StateError('Unexpected read action: $action'),
      };
    },
  );
}
