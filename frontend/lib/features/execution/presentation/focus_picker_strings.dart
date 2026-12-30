import 'package:flutter/material.dart';

import '../../../design_system/localization/localization_extension.dart';

@immutable
class FocusPickerStrings {
  const FocusPickerStrings({
    required this.chinese,
  });

  final bool chinese;

  static FocusPickerStrings of(BuildContext context) {
    return FocusPickerStrings(
      chinese: context.l10n.localeName
          .toLowerCase()
          .startsWith('zh'),
    );
  }

  String _text(
    String english,
    String simplifiedChinese,
  ) {
    return chinese ? simplifiedChinese : english;
  }

  String get search => _text(
        'Search tasks or projects',
        '搜索任务或项目',
      );

  String get clearSearch => _text(
        'Clear search',
        '清除搜索',
      );

  String get all => _text(
        'All',
        '全部',
      );

  String get ready => _text(
        'Ready',
        '待开始',
      );

  String get inProgress => _text(
        'In progress',
        '进行中',
      );

  String get allProjects => _text(
        'All projects',
        '所有项目',
      );

  String get noProject => _text(
        'No project',
        '无项目',
      );

  String get filterProjects => _text(
        'Filter by project',
        '按项目筛选',
      );

  String get selected => _text(
        'Selected',
        '已选择',
      );

  String get noResults => _text(
        'No matching tasks',
        '没有匹配的任务',
      );

  String get noResultsDescription => _text(
        'Try another search or change your filters.',
        '请尝试其他搜索内容或更改筛选条件。',
      );

  String get clearFilters => _text(
        'Clear filters',
        '清除筛选',
      );

  String get noEstimate => _text(
        'No estimate',
        '未估时',
      );

  String get due => _text(
        'Due',
        '截止日期',
      );

  String get taskReference => _text(
        'Task reference',
        '任务编号',
      );

  String get close => _text(
        'Close',
        '关闭',
      );

  String get nextTask => _text(
        'Choose next task',
        '选择下一个任务',
      );

  String get chooseTask => _text(
        'Choose a task',
        '选择任务',
      );

  String get project => _text(
        'Project',
        '项目',
      );

  String get status => _text(
        'Status',
        '状态',
      );

  String get duration => _text(
        'Duration',
        '时长',
      );

  String get priority => _text(
        'Priority',
        '优先级',
      );

  String taskCount(int count) {
    if (chinese) {
      return '$count 个任务';
    }

    return count == 1 ? '1 task' : '$count tasks';
  }

  String resultCount(
    int visible,
    int total,
  ) {
    if (chinese) {
      return '$visible / $total 个任务';
    }

    return '$visible of $total tasks';
  }

  String statusLabel(String? value) {
    return switch (value) {
      'ready' => ready,
      'in_progress' => inProgress,
      _ => '—',
    };
  }
}
