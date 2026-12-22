import 'package:flutter/material.dart';

enum WorkspaceDestination {
  today,
  map,
  tasks,
  focus,
  search,
  settings;

  String get label => switch (this) {
    today => 'Today',
    map => 'Map',
    tasks => 'Tasks',
    focus => 'Focus',
    search => 'Search',
    settings => 'Settings',
  };

  IconData get icon => switch (this) {
    today => Icons.calendar_today_outlined,
    map => Icons.account_tree_outlined,
    tasks => Icons.checklist_rounded,
    focus => Icons.center_focus_strong_outlined,
    search => Icons.search_rounded,
    settings => Icons.settings_outlined,
  };

  static const primary = <WorkspaceDestination>[today, map, tasks, focus];
}

final class WorkspaceNavigation extends ChangeNotifier {
  static const int historyLimit = 64;

  final List<WorkspaceDestination> _history = [WorkspaceDestination.today];

  WorkspaceDestination get current => _history.last;

  bool get canGoBack => _history.length > 1;

  void open(WorkspaceDestination destination) {
    if (destination == current) {
      return;
    }

    _history.add(destination);

    if (_history.length > historyLimit) {
      _history.removeAt(0);
    }

    notifyListeners();
  }

  bool goBack() {
    if (!canGoBack) {
      return false;
    }

    _history.removeLast();

    notifyListeners();

    return true;
  }
}
