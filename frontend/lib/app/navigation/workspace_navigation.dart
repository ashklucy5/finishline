import 'package:flutter/material.dart';

import '../../design_system/localization/localization_extension.dart';
import '../../design_system/tokens/icons.dart';
import '../../design_system/tokens/workspace_colors.dart';

enum WorkspaceDestination {
  today,
  map,
  tasks,
  focus,
  search,
  settings,
  plan;

  String label(BuildContext context) {
    final strings = context.l10n;

    return switch (this) {
      today => strings.overview,
      map => strings.map,
      tasks => strings.tasks,
      plan => strings.plan,
      focus => strings.focus,
      search => strings.search,
      settings => strings.settings,
    };
  }

  IconData get icon => switch (this) {
    today => AppIcons.overview,
    map => AppIcons.map,
    tasks => AppIcons.tasks,
    plan => AppIcons.plan,
    focus => AppIcons.focus,
    search => AppIcons.search,
    settings => AppIcons.settings,
  };

  IconData get selectedIcon => switch (this) {
    today => AppIcons.overviewSelected,
    map => AppIcons.mapSelected,
    tasks => AppIcons.tasksSelected,
    plan => AppIcons.planSelected,
    focus => AppIcons.focusSelected,
    search => AppIcons.search,
    settings => AppIcons.settingsSelected,
  };

  bool get isPrimary => primary.contains(this);

  Color accent(BuildContext context) {
    final colors = WorkspaceColors.of(context);

    return switch (this) {
      today => colors.green,
      map => colors.lavender,
      tasks => colors.green,
      plan => colors.mint,
      focus => colors.amber,
      search => colors.plum,
      settings => colors.lavender,
    };
  }

  static const primary = <WorkspaceDestination>[today, map, tasks, plan, focus];
}

final class WorkspaceNavigation extends ChangeNotifier {
  static const int historyLimit = 64;

  final List<WorkspaceDestination> _history = [WorkspaceDestination.today];

  WorkspaceDestination get current => _history.last;

  bool get canGoBack => _history.length > 1;

  int get historyLength => _history.length;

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

  void reset() {
    if (_history.length == 1 && current == WorkspaceDestination.today) {
      return;
    }

    _history
      ..clear()
      ..add(WorkspaceDestination.today);

    notifyListeners();
  }
}
