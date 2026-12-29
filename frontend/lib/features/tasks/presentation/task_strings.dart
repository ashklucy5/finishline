import 'package:flutter/material.dart';

@immutable
class TaskStrings {
  const TaskStrings({
    required this.chinese,
  });

  final bool chinese;

  static TaskStrings of(BuildContext context) {
    return TaskStrings(
      chinese:
          Localizations.localeOf(context).languageCode == 'zh',
    );
  }

  String text(String english, String chineseText) {
    return chinese ? chineseText : english;
  }

  String get tasks => text('Tasks', '任务');

  String get task => text('Task', '任务');

  String get inbox => text('Inbox', '收件箱');

  String get all => text('All', '全部');

  String get ready => text('Ready', '待开始');

  String get progress => text('In progress', '进行中');

  String get completed => text('Completed', '已完成');

  String get suspended => text('On hold', '已暂停');

  String get cancelled => text('Cancelled', '已取消');

  String get archived => text('Archived', '已归档');

  String get project => text('Project', '项目');

  String get projects => text('All projects', '所有项目');

  String get standalone => text('No project', '无项目');

  String get effort => text('Effort', '预计用时');

  String get due => text('Due', '截止日期');

  String get notes => text('Notes', '备注');

  String get noNotes => text('No notes', '暂无备注');

  String get list => text('List', '列表');

  String get board => text('Board', '看板');

  String get filter => text('Filters', '筛选');

  String get newTask => text('New task', '新建任务');

  String get edit => text('Edit task', '编辑任务');

  String get advanced => text('Advanced details', '高级详情');

  String get save => text('Save', '保存');

  String get close => text('Close', '关闭');

  String get cancel => text('Cancel', '取消');

  String get confirm => text('Confirm', '确认');

  String get refresh => text('Refresh', '刷新');

  String get retry => text('Retry', '重试');

  String get today => text('Today', '今天');

  String get tomorrow => text('Tomorrow', '明天');

  String get yesterday => text('Yesterday', '昨天');

  String get priority => text('Priority', '优先级');

  String get status => text('Status', '状态');

  String get complete => text('Complete task', '完成任务');

  String get reopen => text('Reopen task', '重新打开任务');

  String get more => text('More actions', '更多操作');

  String get loading => text('Loading tasks…', '正在加载任务…');

  String get unavailable => text(
        'Tasks are currently unavailable.',
        '任务暂时不可用。',
      );

  String get empty => text(
        'No tasks match these filters.',
        '没有符合筛选条件的任务。',
      );

  String get emptyInbox => text(
        'Your inbox is empty.',
        '收件箱为空。',
      );

  String get selectTask => text(
        'Select a task to view its details.',
        '选择任务以查看详情。',
      );

  String get actionFailed => text(
        'The action could not be completed.',
        '操作未能完成。',
      );

  String get criteria => text(
        'Definition of done',
        '完成条件',
      );

  String get completeCriterion => text(
        'Complete criterion',
        '完成此条件',
      );

  String get reopenCriterion => text(
        'Reopen criterion',
        '重新打开此条件',
      );

  String get evidence => text(
        'Completion evidence',
        '完成凭证',
      );

  String get openInbox => text(
        'Open inbox',
        '打开收件箱',
      );

  String get reset => text(
        'Reset filters',
        '重置筛选',
      );

  String get additional => text(
        'Additional task management',
        '更多任务管理',
      );

  String get noDescription => text(
        'No description',
        '暂无描述',
      );

  String statusLabel(String? value) {
    return switch (value) {
      'ready' => ready,
      'in_progress' => progress,
      'on_hold' => suspended,
      'completed' => completed,
      'cancelled' => cancelled,
      'archived' => archived,
      'inbox' => inbox,
      _ => value ?? '—',
    };
  }

  String duration(int? minutes) {
    if (minutes == null || minutes <= 0) {
      return '—';
    }

    final hours = minutes ~/ 60;

    final remainder = minutes % 60;

    if (hours == 0) {
      return chinese
          ? '$minutes分钟'
          : '${minutes}m';
    }

    if (remainder == 0) {
      return chinese
          ? '$hours小时'
          : '${hours}h';
    }

    return chinese
        ? '$hours小时$remainder分钟'
        : '${hours}h ${remainder}m';
  }

  String changeStatus(String value) {
    final label = statusLabel(value);

    return chinese
        ? '将任务状态更改为“$label”？'
        : 'Change task status to $label?';
  }
}
