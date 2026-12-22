import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/native/workspace_api.dart';
import '../domain/planning_data.dart';

abstract interface class PlanningRepository {
  Future<PlanningMap> request(String action, PlanningMap parameters);
}

class NativePlanningRepository implements PlanningRepository {
  const NativePlanningRepository(this.api);

  final WorkspaceApi api;

  @override
  Future<PlanningMap> request(String action, PlanningMap parameters) async {
    if (!api.supports(action)) {
      throw StateError(
        'The installed native runtime does not support $action. '
        'Rebuild the native library before using planning.',
      );
    }

    final response = await api.call(action, parameters);

    return readPlanningMap(response);
  }
}

final planningRepositoryProvider = Provider<PlanningRepository>((ref) {
  return NativePlanningRepository(ref.watch(workspaceApiProvider));
});
