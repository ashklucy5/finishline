import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../../core/native/workspace_api.dart';
import '../../../design_system/tokens/graph.dart';
import '../../workspace/presentation/workspace_screen.dart'
    show workspaceChangesProvider;
import '../domain/project_graph.dart';

abstract interface class ProjectMapGateway {
  Future<List<MapProject>> projects(int page);

  Future<ProjectGraph> load(String projectId);

  Future<void> savePosition({
    required String projectId,
    required GraphTask task,
    required Offset position,
    required bool pinned,
  });
}

class NativeProjectMapGateway implements ProjectMapGateway {
  const NativeProjectMapGateway(this.api);

  final WorkspaceApi api;

  @override
  Future<List<MapProject>> projects(int page) async {
    final response = await api.call('project.list', {
      'limit': GraphMetrics.projectPageSize,
      'offset': page * GraphMetrics.projectPageSize,
      'include_archived': false,
    });

    return graphList(response).map(MapProject.fromJson).toList(growable: false);
  }

  @override
  Future<ProjectGraph> load(String projectId) async {
    final response = await api.call('graph.map', {'project_id': projectId});

    final graph = ProjectGraph.fromJson(response);

    if (graph.projectId != projectId) {
      throw const FormatException('Graph project identity mismatch');
    }

    return graph;
  }

  @override
  Future<void> savePosition({
    required String projectId,
    required GraphTask task,
    required Offset position,
    required bool pinned,
  }) async {
    if (!position.dx.isFinite ||
        !position.dy.isFinite ||
        position.dx.abs() > GraphMetrics.maximumSavedCoordinate ||
        position.dy.abs() > GraphMetrics.maximumSavedCoordinate) {
      throw const FormatException('Position outside supported bounds');
    }

    final result = await api.call('graph.layout.save', {
      'project_id': projectId,
      'node_id': task.id,
      'x': position.dx,
      'y': position.dy,
      'pinned': pinned,
      'revision': task.layoutRevision,
    });

    if (!graphBool(graphObject(result), 'saved')) {
      throw const FormatException('Layout save was not acknowledged');
    }
  }
}

final projectMapGatewayProvider = Provider<ProjectMapGateway>((ref) {
  return NativeProjectMapGateway(ref.watch(workspaceApiProvider));
});

final mapProjectsProvider = FutureProvider.autoDispose
    .family<List<MapProject>, int>((ref, page) {
      ref.watch(workspaceChangesProvider);

      return ref.watch(projectMapGatewayProvider).projects(page);
    }, retry: (_, _) => null);

final projectGraphProvider = FutureProvider.autoDispose
    .family<ProjectGraph, String>((ref, projectId) {
      ref.watch(workspaceChangesProvider);

      return ref.watch(projectMapGatewayProvider).load(projectId);
    }, retry: (_, _) => null);
