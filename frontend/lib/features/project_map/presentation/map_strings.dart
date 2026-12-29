import 'package:flutter/material.dart';

import '../domain/project_graph.dart';

@immutable
class MapStrings {
  const MapStrings._(this.chinese);

  final bool chinese;

  static MapStrings of(BuildContext context) {
    return MapStrings._(
      Localizations.localeOf(context).languageCode == 'zh',
    );
  }

  String get projectMap =>
      chinese ? '项目地图' : 'Project map';

  String get projects =>
      chinese ? '项目' : 'Projects';

  String get createProject =>
      chinese ? '创建项目' : 'Create project';

  String get createTask =>
      chinese ? '创建任务' : 'Create task';

  String get noProjects =>
      chinese ? '暂无项目' : 'No projects yet';

  String get noProjectsDescription => chinese
      ? '创建项目，然后添加任务或将现有任务分配到项目。'
      : 'Create a project, then add or assign tasks to it.';

  String get noTasks =>
      chinese ? '暂无任务' : 'No tasks yet';

  String get noTasksDescription => chinese
      ? '添加任务，开始构建项目地图。'
      : 'Add a task to begin this project map.';

  String get loadingProjects =>
      chinese ? '正在加载项目' : 'Loading projects';

  String get loadingMap =>
      chinese ? '正在加载项目地图' : 'Loading project map';

  String get projectsUnavailable =>
      chinese ? '项目列表不可用' : 'Projects unavailable';

  String get projectsUnavailableDescription => chinese
      ? '无法读取本地项目列表。'
      : 'The local project list could not be loaded.';

  String get mapUnavailable =>
      chinese ? '项目地图不可用' : 'Project map unavailable';

  String get mapUnavailableDescription => chinese
      ? '无法加载项目依赖关系，请刷新后重试。'
      : 'The project dependencies could not be loaded.';

  String get retry =>
      chinese ? '重试' : 'Retry';

  String get refresh =>
      chinese ? '刷新地图' : 'Refresh map';

  String get changeProject =>
      chinese ? '切换项目' : 'Change project';

  String get previous =>
      chinese ? '上一页' : 'Previous projects';

  String get more =>
      chinese ? '下一页' : 'More projects';

  String get findTask =>
      chinese ? '查找任务' : 'Find task';

  String get searchHint =>
      chinese ? '搜索任务' : 'Search tasks';

  String get noResults =>
      chinese ? '没有匹配的任务' : 'No matching tasks';

  String get filters =>
      chinese ? '地图选项' : 'Map options';

  String get fit =>
      chinese ? '适应画布' : 'Fit graph';

  String get center =>
      chinese ? '居中所选任务' : 'Center selected task';

  String get zoomIn =>
      chinese ? '放大' : 'Zoom in';

  String get zoomOut =>
      chinese ? '缩小' : 'Zoom out';

  String get resetZoom =>
      chinese ? '重置缩放' : 'Reset zoom';

  String get startFocus =>
      chinese ? '开始专注' : 'Start focus';

  String get edit =>
      chinese ? '编辑任务' : 'Edit task';

  String get rename =>
      chinese ? '重命名任务' : 'Rename task';

  String get details =>
      chinese ? '任务详情' : 'Task details';

  String get planning =>
      chinese ? '计划' : 'Planning';

  String get manage =>
      chinese ? '管理工作区' : 'Manage workspace';

  String get showMap =>
      chinese ? '显示地图' : 'Show map';

  String get milestones =>
      chinese ? '项目里程碑' : 'Project milestones';

  String get noMilestones =>
      chinese ? '暂无里程碑' : 'No milestones';

  String get criticalPath =>
      chinese ? '关键路径' : 'Critical path';

  String get criticalOnly =>
      chinese ? '仅显示关键路径' : 'Critical path only';

  String get allTasks =>
      chinese ? '显示全部任务' : 'Show all tasks';

  String get criticalUnavailable => chinese
      ? '当前项目没有可用的关键路径。'
      : 'The critical path is unavailable for this project.';

  String get truncated => chinese
      ? '部分等效路径已省略。'
      : 'Some equivalent paths were omitted.';

  String get cancel =>
      chinese ? '取消' : 'Cancel';

  String get close =>
      chinese ? '关闭' : 'Close';

  String get savePosition =>
      chinese ? '保存位置' : 'Save position';

  String get moveHint =>
      chinese ? '选择新的节点位置' : 'Choose a new node position';

  String get invalidPosition => chinese
      ? '请选择远离其他节点的位置。'
      : 'Choose a position away from other nodes.';

  String get positionSaved =>
      chinese ? '节点位置已保存' : 'Graph position saved';

  String get positionRestored =>
      chinese ? '已恢复自动布局' : 'Automatic layout restored';

  String get positionFailed => chinese
      ? '无法保存位置，地图已刷新。'
      : 'Position could not be saved. Layout refreshed.';

  String get createUnavailable => chinese
      ? '当前运行环境不支持创建操作。'
      : 'Creation is not available in this runtime.';

  String get standaloneCreated => chinese
      ? '任务已保存，可在任务页面查看。'
      : 'Task saved without a project. Find it in Tasks.';

  String get editUnavailable => chinese
      ? '当前运行环境不支持编辑任务。'
      : 'Task editing requires an updated local runtime.';

  String get changed => chinese
      ? '任务已发生变化，请刷新地图后重试。'
      : 'The task changed. Review the updated map.';

  String get renamed =>
      chinese ? '任务已重命名' : 'Task renamed';

  String get updated =>
      chinese ? '任务已更新' : 'Task updated';

  String get focusUnavailable => chinese
      ? '暂时无法开始专注，请检查当前专注会话。'
      : 'Focus is unavailable. Review the current session.';

  String get plannedMinutes =>
      chinese ? '计划专注分钟数' : 'Planned focus minutes';

  String get graphSemantics => chinese
      ? '项目依赖图。通过搜索选择任务，使用方向键移动画布。'
      : 'Project dependency graph. Use task search to select '
          'a task. Arrow keys pan, Home centers the task '
          'and F fits the graph.';

  String get unavailable =>
      chinese ? '不可用' : 'Unavailable';

  String page(int value) {
    return chinese ? '第 $value 页' : 'Page $value';
  }

  String minutes(int value) {
    return chinese ? '$value 分钟' : '$value min';
  }

  String focusMessage(String title) {
    return chinese
        ? '专注于“$title”。结束专注不会自动完成任务。'
        : 'Focus on $title. Ending a session does not '
            'complete the task.';
  }

  String criticalDuration(int value) {
    return chinese
        ? '基准依赖路径需要 $value 分钟'
        : 'Baseline dependency path: $value min';
  }

  String state(GraphTask task) {
    if (!chinese) {
      return task.stateLabel;
    }

    return switch (task.state) {
      GraphNodeState.completed => '已完成',
      GraphNodeState.active => '进行中',
      GraphNodeState.ready => '可以开始',
      GraphNodeState.blocked => '开始受阻',
      GraphNodeState.held => '已暂停',
      GraphNodeState.unavailable => '不可用',
      GraphNodeState.uncertain => '时间待验证',
    };
  }
}
