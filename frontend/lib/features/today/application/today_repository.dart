import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/native/native_protocol.dart';
import '../../../core/native/workspace_api.dart';
import '../../workspace/presentation/workspace_screen.dart';
import '../domain/today_snapshot.dart';

typedef TodayNativeRead =
    Future<Object?> Function(String action, Map<String, Object?> params);

typedef TodayCapabilityCheck = bool Function(String action);

typedef TodayClock = DateTime Function();

final todayRepositoryProvider = Provider<TodayRepository>((ref) {
  final api = ref.watch(workspaceApiProvider);

  return TodayRepository(read: api.call, supports: api.supports);
});

final todaySnapshotProvider = FutureProvider.autoDispose<TodayLoad>((
  ref,
) async {
  final repository = ref.watch(todayRepositoryProvider);

  ref.watch(workspaceChangesProvider);

  var disposed = false;

  ref.onDispose(() {
    disposed = true;
  });

  final snapshot = await repository.load(isCurrent: () => !disposed);

  return TodayLoad(repository: repository, snapshot: snapshot);
}, retry: (_, _) => null);

final class TodayLoad {
  const TodayLoad({required this.repository, required this.snapshot});

  final TodayRepository repository;
  final TodaySnapshot snapshot;
}

final class TodayReadCancelled implements Exception {
  const TodayReadCancelled();
}

final class TodayRepository {
  TodayRepository({
    required TodayNativeRead read,
    required TodayCapabilityCheck supports,
    TodayClock? clock,
  }) : _read = read,
       _supports = supports,
       _clock = clock ?? DateTime.now;

  final TodayNativeRead _read;
  final TodayCapabilityCheck _supports;
  final TodayClock _clock;

  DateTime now() => _clock().toUtc();

  bool supports(String action) => _supports(action);

  static String errorMessage(Object error) {
    if (error is NativeFailure) {
      return error.message;
    }

    if (error is FormatException) {
      return 'The local engine returned incomplete or invalid evidence.';
    }

    return 'The local evidence could not be loaded. Please retry.';
  }

  void _checkCurrent(bool Function()? isCurrent) {
    if (isCurrent != null && !isCurrent()) {
      throw const TodayReadCancelled();
    }
  }

  Future<Object?> _request(
    String action,
    Map<String, Object?> params, {
    bool Function()? isCurrent,
  }) async {
    _checkCurrent(isCurrent);

    if (!_supports(action)) {
      throw const NativeFailure(
        'unavailable',
        'This operation is not available in the connected local engine.',
      );
    }

    final value = await _read(action, params);

    _checkCurrent(isCurrent);

    return value;
  }

  Future<TodaySectionResult<T>> _optional<T>(
    Future<T> Function() operation,
  ) async {
    try {
      return TodaySectionResult.available(await operation());
    } on TodayReadCancelled {
      rethrow;
    } catch (error) {
      return TodaySectionResult.unavailable(errorMessage(error));
    }
  }

  Future<TodaySnapshot> load({bool Function()? isCurrent}) async {
    final dashboard = TodayDashboard(
      TodayEvidence.from(
        await _request('dashboard.get', const {
          'limit': TodayPolicy.projectLimit,
          'horizon_days': TodayPolicy.horizonDays,
          'lookback_days': TodayPolicy.lookbackDays,
        }, isCurrent: isCurrent),
      ),
    );

    final commitments = await _optional(
      () => _loadCommitments(dashboard, isCurrent),
    );

    final goals = await _optional(() => _loadGoals(isCurrent));

    _checkCurrent(isCurrent);

    return TodaySnapshot(
      dashboard: dashboard,
      commitments: commitments,
      goals: goals,
    );
  }

  Future<TodayCommitments> _loadCommitments(
    TodayDashboard dashboard,
    bool Function()? isCurrent,
  ) async {
    final rows = TodayEvidence.decodeList(
      await _request('commitment.list', const {
        'limit': TodayPolicy.commitmentLimit,
      }, isCurrent: isCurrent),
    );

    final matching =
        <({TodayEvidence evidence, CommitmentAttention attention})>[];

    var elapsed = 0;
    var missed = 0;
    var upcoming = 0;

    for (final row in rows) {
      row.requireText('id');
      row.requireText('task_id');

      final status = row.requireText('status');
      final start = row.requireInstant('start');
      final end = row.requireInstant('end');

      if (!end.isAfter(start)) {
        throw const FormatException('Invalid commitment interval.');
      }

      CommitmentAttention? attention;

      if (status == 'committed') {
        if (!end.isAfter(dashboard.asOf)) {
          elapsed++;
          attention = CommitmentAttention.elapsed;
        } else if (start.isBefore(dashboard.capacityThrough)) {
          upcoming++;
          attention = CommitmentAttention.upcoming;
        }
      } else if (status == 'missed' &&
          !end.isBefore(dashboard.lookbackStart) &&
          !end.isAfter(dashboard.asOf)) {
        missed++;
        attention = CommitmentAttention.missed;
      }

      if (attention != null) {
        matching.add((evidence: row, attention: attention));
      }
    }

    matching.sort((left, right) {
      final kind = left.attention.index.compareTo(right.attention.index);

      if (kind != 0) {
        return kind;
      }

      final leftStart = left.evidence.requireInstant('start');
      final rightStart = right.evidence.requireInstant('start');

      final dateOrder = left.attention == CommitmentAttention.upcoming
          ? leftStart.compareTo(rightStart)
          : rightStart.compareTo(leftStart);

      if (dateOrder != 0) {
        return dateOrder;
      }

      return left.evidence
          .requireText('id')
          .compareTo(right.evidence.requireText('id'));
    });

    final titles = <String, String?>{};

    for (final project in dashboard.projects) {
      final action = project.recommendation;

      if (action != null) {
        titles[action.requireText('task_id')] = action.text('title');
      }

      for (final finding in project.findings) {
        final taskId = finding.text('task_id');
        final title = finding.text('task_title');

        if (taskId != null && title != null) {
          titles[taskId] = title;
        }
      }
    }

    final items = <TodayCommitment>[];

    for (final item in matching.take(TodayPolicy.visibleCommitments)) {
      final taskId = item.evidence.requireText('task_id');

      if (!titles.containsKey(taskId) && supports('task.get')) {
        try {
          final task = await _getTask(taskId, isCurrent: isCurrent);

          titles[taskId] = task.text('title');
        } on TodayReadCancelled {
          rethrow;
        } catch (_) {
          titles[taskId] = null;
        }
      }

      items.add(
        TodayCommitment(
          evidence: item.evidence,
          attention: item.attention,
          taskTitle: titles[taskId],
        ),
      );
    }

    return TodayCommitments(
      items: List.unmodifiable(items),
      elapsed: elapsed,
      missed: missed,
      upcoming: upcoming,
      sourceLimitReached: rows.length >= TodayPolicy.commitmentLimit,
    );
  }

  Future<List<TodayGoal>> _loadGoals(bool Function()? isCurrent) async {
    final rows = TodayEvidence.decodeList(
      await _request('goal.list', const {
        'limit': TodayPolicy.goalLimit,
        'offset': 0,
        'include_archived': false,
      }, isCurrent: isCurrent),
    );

    final goals = <TodayGoal>[];

    for (final row in rows) {
      final goalId = row.requireText('id');

      row.requireText('title');
      row.requireText('status');

      final metrics = await _optional(
        () => _goalMetrics(goalId, isCurrent: isCurrent),
      );

      goals.add(TodayGoal(evidence: row, metrics: metrics));
    }

    return List.unmodifiable(goals);
  }

  Future<List<TodayEvidence>> _goalMetrics(
    String goalId, {
    bool Function()? isCurrent,
  }) async {
    final rows = TodayEvidence.decodeList(
      await _request('goal_metric.list', {
        'parent_id': goalId,
        'limit': TodayPolicy.metricLimit,
        'offset': 0,
      }, isCurrent: isCurrent),
    );

    for (final row in rows) {
      row.requireText('id');
      row.requireText('name');
      row.requireText('direction');
      row.requireFlag('satisfied');
      row.requireFlag('needs_configuration');

      if (row.requireText('goal_id') != goalId) {
        throw const FormatException('Goal metric ownership mismatch.');
      }

      final percentage = row.number('progress_percentage');

      if (percentage != null && (percentage < 0 || percentage > 100)) {
        throw const FormatException('Invalid goal metric percentage.');
      }
    }

    return rows;
  }

  Future<TodayEvidence> _getTask(
    String taskId, {
    bool Function()? isCurrent,
  }) async {
    final task = TodayEvidence.from(
      await _request('task.get', {'id': taskId}, isCurrent: isCurrent),
    );

    if (task.requireText('id') != taskId) {
      throw const FormatException('Task identity mismatch.');
    }

    task.requireText('title');
    task.requireText('status');
    task.requireCount('revision');

    return task;
  }

  Future<TodayEvidence> task(String taskId) {
    return _getTask(taskId);
  }

  Future<TodayGoal> goal(String goalId) async {
    final goal = TodayEvidence.from(await _request('goal.get', {'id': goalId}));

    if (goal.requireText('id') != goalId) {
      throw const FormatException('Goal identity mismatch.');
    }

    goal.requireText('title');
    goal.requireText('status');

    return TodayGoal(
      evidence: goal,
      metrics: await _optional(() => _goalMetrics(goalId)),
    );
  }

  Future<TodayProjectDetails> project(String projectId) async {
    final graph = TodayEvidence.from(
      await _request('graph.get', {'project_id': projectId}),
    );

    final recommendations = TodayEvidence.from(
      await _request('project.next_action', {'project_id': projectId}),
    );

    if (graph.requireText('project_id') != projectId ||
        recommendations.requireText('project_id') != projectId) {
      throw const FormatException('Project evidence identity mismatch.');
    }

    if (!recommendations.requireFlag('read_only')) {
      throw const FormatException('Expected read-only recommendations.');
    }

    if (graph.requireCount('graph_revision') !=
        recommendations.requireCount('graph_revision')) {
      throw const NativeFailure(
        'stale_evidence',
        'The project changed while its evidence was being loaded. Retry.',
      );
    }

    final details = TodayProjectDetails(
      graph: graph,
      recommendations: recommendations,
    );

    if (details.project.requireText('id') != projectId) {
      throw const FormatException('Project identity mismatch.');
    }

    details.project.requireText('title');

    for (final task in details.tasks) {
      task.requireText('id');
      task.requireText('title');
    }

    for (final ranked in details.ranked) {
      ranked.requireText('task_id');
      ranked.records('reasons');
    }

    for (final excluded in details.excluded) {
      excluded.requireText('task_id');
      excluded.requireText('title');
      excluded.strings('codes');
    }

    return details;
  }

  Future<TodaySchedule> schedule(String projectId) async {
    final project = TodayEvidence.from(
      await _request('project.get', {'id': projectId}),
    );

    if (project.requireText('id') != projectId) {
      throw const FormatException('Project identity mismatch.');
    }

    final timezone = project.requireText('timezone');

    if (timezone == 'Local') {
      throw const FormatException('An explicit project timezone is required.');
    }

    final start = now();

    final end = start.add(const Duration(days: TodayPolicy.horizonDays));

    final result = TodayEvidence.from(
      await _request('schedule.preview', {
        'project_id': projectId,
        'timezone': timezone,
        'start': start.toIso8601String(),
        'end': end.toIso8601String(),
        'max_focus_minutes': 0,
        'buffer_before_minutes': 0,
        'break_after_minutes': 0,
      }),
    );

    if (result.requireText('project_id') != projectId ||
        !result.requireFlag('read_only')) {
      throw const FormatException('Invalid read-only schedule response.');
    }

    result.requireCount('graph_revision');

    final feasibility = result.requireObject('feasibility');

    for (final key in const [
      'working_ms',
      'available_ms',
      'calendar_busy_ms',
      'work_ms',
      'preparation_ms',
      'recovery_ms',
      'remaining_ms',
      'scheduled',
      'zero_duration',
      'excluded',
      'unscheduled',
    ]) {
      feasibility.requireCount(key);
    }

    feasibility.records('findings');

    for (final decision in result.records('decisions')) {
      decision.requireText('task_id');
      decision.requireText('title');
      decision.requireText('reason');

      for (final key in const ['block', 'preparation', 'recovery']) {
        final interval = decision.object(key);

        if (interval != null &&
            !interval
                .requireInstant('end')
                .isAfter(interval.requireInstant('start'))) {
          throw const FormatException('Invalid schedule interval.');
        }
      }
    }

    return TodaySchedule(
      evidence: result,
      start: start,
      end: end,
      timezone: timezone,
    );
  }
}
