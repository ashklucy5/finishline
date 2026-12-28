import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/native/workspace_api.dart';
import '../domain/workspace_record.dart';

final workspaceRepositoryProvider = Provider<WorkspaceRepository>((ref) {
  return WorkspaceRepository(ref.watch(workspaceApiProvider));
});

class WorkspaceRepository {
  WorkspaceRepository(this.api);

  final WorkspaceApi api;

  static const pageSize = 50;

  bool supports(String action) => api.supports(action);

  Future<WorkspacePage> list(
    WorkspaceLocation location, {
    int page = 0,
    bool includeArchived = false,
    String? taskStatus,
  }) async {
    final kind = location.kind;
    final parent = location.parentId;

    final localPaging =
        kind == WorkspaceKind.definition ||
        kind == WorkspaceKind.dependency ||
        location.attachedTags;

    final action = location.attachedTags
        ? 'tag.task_list'
        : '${kind.action}.list';

    final params = <String, Object?>{
      if (localPaging) 'id': parent,
      if (!localPaging) ...{
        'limit': pageSize,
        'offset': page * pageSize,
        'include_archived': includeArchived,
        if (kind == WorkspaceKind.task && taskStatus != null)
          'status': taskStatus,
      },
    };

    if (parent != null && !localPaging) {
      if (kind == WorkspaceKind.task) {
        params[location.taskFilter ?? 'project_id'] = parent;
      } else {
        params['parent_id'] = parent;
      }
    }

    final result = jsonObjects(await api.call(action, params));

    final records = localPaging
        ? result.skip(page * pageSize).take(pageSize).toList()
        : result;

    return WorkspacePage(
      records: records
          .map((record) => WorkspaceRecord.fromJson(kind, record))
          .toList(growable: false),
      hasMore: localPaging
          ? result.length > (page + 1) * pageSize
          : records.length == pageSize,
    );
  }

  Future<WorkspaceRecord> get(WorkspaceKind kind, String id) async {
    return WorkspaceRecord.fromJson(
      kind,
      jsonObject(await api.call('${kind.action}.get', {'id': id})),
    );
  }

  Future<WorkspaceRecord> create(WorkspaceKind kind, JsonObject fields) async {
    final action = kind == WorkspaceKind.dependency
        ? 'dependency.add'
        : '${kind.action}.create';

    return WorkspaceRecord.fromJson(
      kind,
      jsonObject(await api.call(action, fields)),
    );
  }

  Future<WorkspaceRecord> update(
    WorkspaceRecord record,
    JsonObject fields,
  ) async {
    return WorkspaceRecord.fromJson(
      record.kind,
      jsonObject(
        await api.call('${record.kind.action}.update', {
          ...fields,
          ...record.mutationIdentity,
        }),
      ),
    );
  }

  Future<WorkspaceRecord> changeStatus(
    WorkspaceRecord record,
    String status,
  ) async {
    return WorkspaceRecord.fromJson(
      record.kind,
      jsonObject(
        await api.call('${record.kind.action}.change_status', {
          ...record.mutationIdentity,
          'status': status,
        }),
      ),
    );
  }

  Future<void> perform(
    WorkspaceRecord record,
    String operation, [
    JsonObject fields = const {},
  ]) async {
    await api.call('${record.kind.action}.$operation', {
      ...record.mutationIdentity,
      ...fields,
    });
  }

  Future<JsonObject> analyzeCapture(String captureId, String timeZone) async {
    return jsonObject(
      await api.call('capture.analyze', {
        'id': captureId,
        'timezone': timeZone,
      }),
    );
  }

  Future<ReviewedCapture> reviewCapture(
    String captureId,
    String timeZone,
    JsonObject input,
  ) async {
    final result = jsonObject(
      await api.call('capture.review', {
        'id': captureId,
        'timezone': timeZone,
        'input': input,
      }),
    );

    return ReviewedCapture(
      captureId: captureId,
      timeZone: timeZone,
      report: result,
    );
  }

  Future<JsonObject> approveCapture(ReviewedCapture reviewed) async {
    return jsonObject(
      await api.call('capture.approve', {
        'id': reviewed.captureId,
        'timezone': reviewed.timeZone,
        'input': reviewed.input,
        'proposal_id': reviewed.proposalId,
        'revision': reviewed.revision,
        'digest': reviewed.digest,
        'confirmed': true,
      }),
    );
  }
}

class ReviewedCapture {
  ReviewedCapture({
    required this.captureId,
    required this.timeZone,
    required this.report,
  }) {
    final source = jsonObject(plan['source']);

    if (requiredString(source, 'id') != captureId ||
        requiredString(plan, 'timezone') != timeZone) {
      throw StateError('The reviewed capture identity does not match.');
    }
  }

  final String captureId;
  final String timeZone;
  final JsonObject report;

  JsonObject get plan => jsonObject(report['plan']);

  JsonObject get proposal => jsonObject(plan['proposal']);

  JsonObject get input => jsonObject(plan['review']);

  String get proposalId => requiredString(proposal, 'id');

  int get revision => requiredRevision(proposal);

  String get digest => requiredString(plan, 'digest');

  List<JsonObject> get tasks => jsonObjects(proposal['tasks']);

  List<JsonObject> get questions {
    final clarification = jsonObject(proposal['clarification']);
    return jsonObjects(clarification['questions']);
  }

  bool get needsClarification =>
      questions.any((question) => question['blocks_scope'] == true);
}
