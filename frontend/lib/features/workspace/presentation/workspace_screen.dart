import 'package:flutter/material.dart';

import '../../tasks/presentation/tasks_screen.dart';
import '../domain/workspace_record.dart';
import 'workspace_browser.dart' as browser;

export '../application/workspace_changes.dart';

class WorkspaceScreen extends StatelessWidget {
  const WorkspaceScreen({
    super.key,
    this.initialKind = WorkspaceKind.project,
    this.tasksOnly = false,
    this.initialRecord,
  });

  final WorkspaceKind initialKind;

  final bool tasksOnly;

  final WorkspaceRecord? initialRecord;

  @override
  Widget build(BuildContext context) {
    if (tasksOnly &&
        initialKind == WorkspaceKind.task &&
        initialRecord == null) {
      return const TasksScreen();
    }

    return browser.WorkspaceScreen(
      initialKind: initialKind,
      tasksOnly: tasksOnly,
      initialRecord: initialRecord,
    );
  }
}
