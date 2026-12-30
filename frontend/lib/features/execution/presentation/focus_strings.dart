import 'package:flutter/material.dart';

import '../../../design_system/localization/localization_extension.dart';

@immutable
class FocusStrings {
  const FocusStrings({
    required this.chinese,
  });

  final bool chinese;

  static FocusStrings of(BuildContext context) {
    return FocusStrings(
      chinese: context.l10n.localeName
          .toLowerCase()
          .startsWith('zh'),
    );
  }

  String _text(String english, String simplifiedChinese) {
    return chinese ? simplifiedChinese : english;
  }

  String get chooseTask => _text(
        'Choose a task',
        '选择任务',
      );

  String get chooseProject => _text(
        'Choose a project',
        '选择项目',
      );

  String get noProject => _text(
        'No project',
        '无所属项目',
      );

  String get noTasks => _text(
        'No tasks ready for focus',
        '暂无可专注的任务',
      );

  String get noTasksDescription => _text(
        'Create a task or move an existing task into Ready or In progress.',
        '请创建任务，或将现有任务设为就绪或进行中。',
      );

  String get noUpcoming => _text(
        'No upcoming tasks',
        '暂无后续任务',
      );

  String get duration => _text(
        'Focus duration',
        '专注时长',
      );

  String get minutes => _text(
        'Minutes',
        '分钟',
      );

  String get untimed => _text(
        'Open-ended focus',
        '自由计时',
      );

  String get customDuration => _text(
        'Custom duration',
        '自定义时长',
      );

  String get durationHint => _text(
        'Enter a positive number of minutes, or leave empty for open-ended focus.',
        '请输入正整数分钟，或留空以使用自由计时。',
      );

  String get invalidDuration => _text(
        'Enter a valid focus duration.',
        '请输入有效的专注时长。',
      );

  String get more => _text(
        'More options',
        '更多选项',
      );

  String get sessionHistory => _text(
        'Focus history',
        '专注历史',
      );

  String get advanced => _text(
        'Execution tools',
        '执行工具',
      );

  String get advancedDescription => _text(
        'Commitments, reminders, accountability and insights',
        '任务承诺、提醒、责任回顾与洞察',
      );

  String get endTitle => _text(
        'End this focus session?',
        '结束本次专注？',
      );

  String get endDescription => _text(
        'Your recorded focus time will be saved. The task will remain open until you complete it separately.',
        '已记录的专注时间将被保存。任务将保持未完成状态，直到你单独确认完成。',
      );

  String get estimatedDuration => _text(
        'Estimated duration',
        '预计时长',
      );

  String get sessionUnavailable => _text(
        'This session is controlled by another connection or is awaiting recovery.',
        '此专注会话由其他连接控制，或正在等待恢复。',
      );

  String get nativeUnavailable => _text(
        'Focus is unavailable in this version of the local runtime.',
        '当前本地运行环境暂不支持专注功能。',
      );

  String get loadingFailed => _text(
        'Unable to load focus data.',
        '无法加载专注数据。',
      );

  String get updateFailed => _text(
        'The session could not be updated. Refresh before continuing.',
        '无法更新专注会话，请刷新后重试。',
      );

  String get paused => _text(
        'Paused',
        '已暂停',
      );

  String get running => _text(
        'Focusing',
        '专注中',
      );

  String get overtime => _text(
        'Overtime',
        '已超时',
      );

  String get elapsed => _text(
        'Elapsed time',
        '已用时间',
      );

  String get remaining => _text(
        'Remaining time',
        '剩余时间',
      );

  String get review => _text(
        'Review session',
        '回顾专注',
      );

  String get emptyHistory => _text(
        'No recorded sessions yet.',
        '暂无专注记录。',
      );

  String get ended => _text(
        'Ended',
        '已结束',
      );

  String get interrupted => _text(
        'Interrupted',
        '已中断',
      );

  String get outcome => _text(
        'Outcome',
        '结果',
      );

  String get progressed => _text(
        'Progress made',
        '取得进展',
      );

  String get blocked => _text(
        'Blocked',
        '受阻',
      );

  String get finished => _text(
        'Work finished',
        '工作已完成',
      );

  String get abandoned => _text(
        'Abandoned',
        '已放弃',
      );

  String get confirmedSeconds => _text(
        'Confirmed active seconds',
        '确认有效专注秒数',
      );

  String get remainingMinutes => _text(
        'Remaining work in minutes',
        '剩余工作分钟数',
      );

  String get obstacles => _text(
        'Obstacles',
        '遇到的障碍',
      );

  String get progress => _text(
        'Progress',
        '工作进展',
      );

  String get reviewSaved => _text(
        'Focus review saved.',
        '专注回顾已保存。',
      );

  String get invalidEffort => _text(
        'Confirmed time cannot exceed recorded focus time.',
        '确认时间不能超过已记录的专注时间。',
      );

  String get reviewFailed => _text(
        'Unable to save the review. Refresh and try again.',
        '无法保存回顾，请刷新后重试。',
      );

  String get chooseNext => _text(
        'Choose next task',
        '选择下一个任务',
      );

  String get nextSelected => _text(
        'Upcoming task updated.',
        '已更新后续任务。',
      );

  String get resetDuration => _text(
        'Reset duration',
        '重置时长',
      );

  String get refresh => _text(
        'Refresh focus',
        '刷新专注',
      );

  String get switchAfterEnding => _text(
        'End the current session before switching tasks.',
        '请先结束当前专注，再切换任务。',
      );

  String recorded(String duration) {
    return _text(
      'Recorded focus time: $duration',
      '已记录专注时间：$duration',
    );
  }

  String upcoming(String task) {
    return _text(
      'Upcoming: $task',
      '即将开始：$task',
    );
  }

  Map<String, String> get outcomes => {
        'progressed': progressed,
        'blocked': blocked,
        'finished_work': finished,
        'abandoned': abandoned,
        'interrupted': interrupted,
      };
}
