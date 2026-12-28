import 'package:flutter_riverpod/flutter_riverpod.dart';

final workspaceChangesProvider = NotifierProvider<WorkspaceChanges, int>(
  WorkspaceChanges.new,
);

class WorkspaceChanges extends Notifier<int> {
  @override
  int build() => 0;

  void changed() => state++;
}
