// ignore: unused_import
import 'package:intl/intl.dart' as intl;
import 'app_localizations.dart';

// ignore_for_file: type=lint

/// The translations for Chinese (`zh`).
class AppLocalizationsZh extends AppLocalizations {
  AppLocalizationsZh([String locale = 'zh']) : super(locale);

  @override
  String get workspacePickerEmptyCreateHint => '使用上方按钮创建新记录。';

  @override
  String get taskEditorDetails => '任务详情';

  @override
  String get taskEditorSchedule => '日程安排';

  @override
  String get taskEditorEffort => '预计用时';

  @override
  String get taskEditorAdvanced => '高级选项';

  @override
  String get taskEditorAdvancedDescription => '类型、生活领域、里程碑和父任务';

  @override
  String get taskEditorTitleHint => '需要完成什么？';

  @override
  String get taskEditorNotesHint => '添加备注、背景信息或说明';

  @override
  String get taskEditorType => '任务类型';

  @override
  String get taskEditorStandard => '任务';

  @override
  String get taskEditorHabit => '习惯';

  @override
  String get taskEditorEvent => '事件';

  @override
  String get taskEditorPriority => '优先级';

  @override
  String get taskEditorPriorityLowest => '最低';

  @override
  String get taskEditorPriorityLow => '低';

  @override
  String get taskEditorPriorityNormal => '普通';

  @override
  String get taskEditorPriorityHigh => '高';

  @override
  String get taskEditorPriorityHighest => '最高';

  @override
  String get taskEditorProjectHint => '选择所属项目，或将此任务保留为独立任务。';

  @override
  String get taskEditorLifeArea => '生活领域';

  @override
  String get taskEditorMilestone => '里程碑';

  @override
  String get taskEditorParent => '父任务';

  @override
  String get taskEditorMinimum => '最短用时';

  @override
  String get taskEditorLikely => '预计用时';

  @override
  String get taskEditorMaximum => '最长用时';

  @override
  String get taskEditorEffortRange => '添加用时范围';

  @override
  String get taskEditorEffortHint => '可仅填写预计用时，或填写全部三项时间估算。';

  @override
  String get taskEditorDeadlineType => '截止类型';

  @override
  String get taskEditorHard => '固定截止时间';

  @override
  String get taskEditorFlexible => '灵活截止时间';

  @override
  String get taskEditorSpecificTime => '设置具体时间';

  @override
  String get taskEditorDueAt => '截止日期和时间';

  @override
  String get taskEditorFlexibleUntil => '最晚调整时间';

  @override
  String get taskEditorClearDeadline => '清除截止时间';

  @override
  String get taskEditorScheduledZone => '日程使用的时区';

  @override
  String get taskEditorSaving => '正在保存任务…';

  @override
  String get taskEditorReview => '检查任务信息';

  @override
  String get taskEditorNoNotes => '暂无备注';

  @override
  String get taskEditorCriteria => '完成条件';

  @override
  String get taskEditorMore => '更多操作';

  @override
  String get taskEditorStatus => '状态';

  @override
  String get taskEditorReopen => '重新打开任务';

  @override
  String get taskEditorCancelled => '已取消';

  @override
  String get taskEditorArchived => '已归档';

  @override
  String get taskEditorCompleteCriterion => '完成此条件';

  @override
  String get taskEditorReopenCriterion => '重新打开此条件';

  @override
  String get taskEditorEvidence => '完成凭证';

  @override
  String get taskEditorInvalidEffort => '请仅填写预计用时，或填写全部三项时间估算。';

  @override
  String get taskEditorEffortOrder => '最短用时不能超过预计用时，预计用时不能超过最长用时。';

  @override
  String get taskEditorInvalidPriority => '请选择 1 到 5 之间的优先级。';

  @override
  String get taskEditorInvalidDeadline => '请设置有效的截止时间，或清除截止时间字段。';

  @override
  String get taskEditorInvalidBoundary => '最晚调整时间不能早于截止时间。';

  @override
  String get taskEditorProjectRequired => '请先选择项目。';

  @override
  String get taskEditorProjectChanged => '项目已更改，请检查里程碑和父任务。';

  @override
  String get taskEditorZoneLoading => '正在加载项目时区…';

  @override
  String get taskEditorZoneInherited => '继承自项目';

  @override
  String get taskEditorZoneDefault => '使用应用默认时区。';

  @override
  String get taskEditorZoneManual => '当前表单使用手动选择的时区。';

  @override
  String get taskEditorZoneRetained => '已输入的时间保留原来的时区。';

  @override
  String get taskEditorZoneUnavailable => '保存日程时间前，请先选择时区。';

  @override
  String get taskEditorUseProjectZone => '使用项目时区';

  @override
  String get taskEditorUseDefaultZone => '使用应用默认时区';

  @override
  String get taskEditorDiscardTitle => '放弃更改？';

  @override
  String get taskEditorDiscardMessage => '尚未保存的任务更改将会丢失。';

  @override
  String get taskEditorDiscard => '放弃更改';

  @override
  String get taskEditorKeepEditing => '继续编辑';

  @override
  String taskEditorSelectRelation(String name) {
    return '选择$name';
  }

  @override
  String taskEditorChangeRelation(String name) {
    return '更改$name';
  }

  @override
  String taskEditorClearRelation(String name) {
    return '清除$name';
  }

  @override
  String taskEditorCriteriaProgress(int done, int total) {
    return '已完成 $done/$total 项';
  }

  @override
  String get settingsIntro => '自定义此设备上 FINISHLINE 的外观和使用体验。';

  @override
  String get settingsSections => '设置分类';

  @override
  String get settingsGlass => '玻璃透明效果';

  @override
  String get settingsGlassHint => '为主要控件和导航启用通透的玻璃效果。';

  @override
  String get settingsMotionHint => '在界面中使用轻柔的过渡动画。';

  @override
  String get settingsCompact => '紧凑布局';

  @override
  String get settingsCompactHint => '缩小间距，在同一屏幕内显示更多内容。';

  @override
  String get settingsScale => '字体缩放';

  @override
  String get settingsScaleHint => '在设备字体大小的基础上调整文字大小。';

  @override
  String settingsPercent(int value) {
    return '$value%';
  }

  @override
  String get settingsPalette => '配色方案';

  @override
  String get settingsMore => '更多外观选项';

  @override
  String get settingsHelpSearch => '如何搜索工作区？';

  @override
  String get settingsHelpSearchHint => '点击顶部的搜索图标。在 Windows 上也可以按 Ctrl+K。';

  @override
  String get settingsHelpBackup => '在哪里管理备份？';

  @override
  String get settingsHelpBackupHint => '在设置中打开“备份”，查看恢复选项。';

  @override
  String get globalSearchHint => '搜索任务、项目和笔记';

  @override
  String get globalSearchTitle => '搜索工作区';

  @override
  String get globalSearchDescription => '查找任务、项目、笔记和决策。';

  @override
  String get globalSearchNotes => '笔记';

  @override
  String get globalSearchDecisions => '决策';

  @override
  String get globalSearchAction => '操作';

  @override
  String get globalSearchClear => '清除搜索';

  @override
  String get globalSearchClose => '关闭搜索';

  @override
  String get globalSearchNoResults => '没有匹配的结果';

  @override
  String get globalSearchNoResultsDescription => '请尝试其他关键词或创建新任务。';

  @override
  String get globalSearchUnavailable => '搜索功能暂时不可用。';

  @override
  String get globalSearchFailed => '无法搜索工作区。';

  @override
  String get globalSearchOpenFailed => '无法打开此结果。';

  @override
  String get globalSearchShowMore => '显示更多结果';

  @override
  String get globalSearchEnter => '回车';

  @override
  String get globalSearchShortcut => 'Ctrl K';

  @override
  String get globalSearchSearching => '正在搜索';

  @override
  String get globalSearchNoProject => '无项目';

  @override
  String get globalSearchDue => '截止';

  @override
  String get globalSearchActive => '进行中';

  @override
  String get globalSearchPreview => '预览';

  @override
  String get globalSearchInvalidQuery => '请至少输入一个字母、汉字或数字。';

  @override
  String get globalSearchQueryTooLong => '搜索内容最多支持200个字符。';

  @override
  String get globalSearchTaskCreated => '任务已创建';

  @override
  String globalSearchResults(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count 个结果',
      zero: '暂无结果',
    );
    return '$_temp0';
  }

  @override
  String globalSearchTaskCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count 个任务',
      zero: '暂无任务',
    );
    return '$_temp0';
  }

  @override
  String globalSearchCreateTask(String title) {
    return '创建任务“$title”';
  }

  @override
  String globalSearchDueLabel(String date) {
    return '截止 $date';
  }

  @override
  String get planUnscheduled => '待安排';

  @override
  String planUnscheduledCount(String count) {
    return '待安排（$count）';
  }

  @override
  String planTaskCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count 个任务',
      zero: '暂无任务',
    );
    return '$_temp0';
  }

  @override
  String planMoreTasks(int count) {
    return '$count+ 个任务';
  }

  @override
  String planWithoutEstimate(int count) {
    return '$count 个未估时';
  }

  @override
  String get planNoUnscheduled => '本周没有待安排的任务。';

  @override
  String get planTasksUnavailable => '无法加载任务，请重试。';

  @override
  String get planCalendarUnavailable => '无法加载日历。';

  @override
  String get planUnavailable => '暂不可用';

  @override
  String get planCalendarOptions => '日历选项';

  @override
  String get planChooseDate => '选择日期';

  @override
  String get planChooseTime => '选择时间';

  @override
  String get planPreviousWeek => '上周';

  @override
  String get planNextWeek => '下周';

  @override
  String get planPrevious => '上一页';

  @override
  String get planNext => '下一页';

  @override
  String get planAddAppointment => '添加日程';

  @override
  String get planEditAppointment => '编辑日程';

  @override
  String get planRemoveAppointment => '移除日程？';

  @override
  String get planAppointmentSaved => '日程已保存。';

  @override
  String get planAppointmentRemoved => '日程已移除。';

  @override
  String get planAppointment => '预约';

  @override
  String get planProtectedTime => '专注时间';

  @override
  String get planBreak => '休息';

  @override
  String get planTitle => '标题';

  @override
  String get planNotes => '备注';

  @override
  String get planType => '类型';

  @override
  String get planStart => '开始';

  @override
  String get planEnd => '结束';

  @override
  String get planDate => '日期';

  @override
  String get planTime => '时间';

  @override
  String get planRemove => '移除';

  @override
  String get planClear => '清除';

  @override
  String get planApply => '应用';

  @override
  String get planReason => '原因';

  @override
  String get planTimeZoneDescription => '在此时区显示日程。';

  @override
  String planTimesShownIn(String zone) {
    return '当前时区为 $zone。';
  }

  @override
  String get planScheduleTask => '安排任务';

  @override
  String get planScheduleDescription => '请选择处理此任务的时间。';

  @override
  String get planAddToCalendar => '添加到日历';

  @override
  String get planTaskAdded => '任务已添加到日历。';

  @override
  String get planTaskCompleted => '任务已完成。';

  @override
  String get planCompletionUnavailable => '暂时无法完成任务。';

  @override
  String get planMove => '调整时间';

  @override
  String get planMoveTask => '调整任务时间';

  @override
  String get planMoveDescription => '请选择新时间并说明原因。';

  @override
  String get planTaskMoved => '任务时间已调整。';

  @override
  String get planRemoveFromCalendar => '从日历中移除？';

  @override
  String get planKeepTask => '任务仍会保留在任务列表中。';

  @override
  String get planRemovedFromCalendar => '已从日历中移除。';

  @override
  String get planOverlap => '此时间与其他日程重叠。';

  @override
  String get planTools => '计划工具';

  @override
  String get planOpenTools => '打开计划工具';

  @override
  String get planShowUnscheduled => '显示待安排任务';

  @override
  String get planRequired => '请填写此项。';

  @override
  String get planChooseBoth => '请选择日期和时间。';

  @override
  String get planInvalidTimeZone => '请选择有效的时区。';

  @override
  String get planInvalidTime => '请选择有效的日期和时间。';

  @override
  String get planEndAfterStart => '结束时间必须晚于开始时间。';

  @override
  String get planEndDateAfterStart => '结束日期不能早于开始日期。';

  @override
  String get planSaveFailed => '无法保存更改，请重试。';

  @override
  String get planDatePattern => 'yyyy年M月d日';

  @override
  String get planDayPattern => 'yyyy年M月d日 EEE';

  @override
  String get planWeekdayPattern => 'EEE';

  @override
  String get planMonthPattern => 'M月';

  @override
  String get planWeekHeaderPattern => 'EEE d日';

  @override
  String get planWeekEndPattern => 'yyyy年M月d日';

  @override
  String get planWeekStartPattern => 'M月d日';

  @override
  String planDateRange(String start, String end) {
    return '$start 至 $end';
  }

  @override
  String planDurationGroup(int count, String duration) {
    return '$count × $duration';
  }

  @override
  String get overviewDueSoon => '即将到期';

  @override
  String get overviewFocusTime => '专注时长';

  @override
  String get overviewCompletedLabel => '已完成';

  @override
  String get overviewDueSoonLabel => '即将到期';

  @override
  String get overviewFocusLabel => '专注';

  @override
  String get overviewNoPriorities => '暂无待处理的优先事项';

  @override
  String get overviewNoProjects => '暂无进行中的项目';

  @override
  String get overviewNoSchedule => '今日暂无日程';

  @override
  String get overviewUnavailable => '概览暂不可用';

  @override
  String get overviewLoadFailed => '无法加载工作区数据。';

  @override
  String get overviewPreviousEvidence => '正在显示上次的数据';

  @override
  String get overviewRefreshRequired => '请先刷新，再使用之前的建议。';

  @override
  String get overviewNoRecommendation => '暂无已确认的下一步行动';

  @override
  String get overviewNoRecommendationDescription => '检查任务或项目依赖关系，了解当前可以执行的工作。';

  @override
  String get overviewReviewTask => '查看任务';

  @override
  String get overviewOpenFocus => '进入专注';

  @override
  String get overviewOpenEvidence => '依据与诊断';

  @override
  String get overviewTaskChanged => '任务已发生变化，请刷新后重新查看。';

  @override
  String get overviewFocusFailed => '无法开始专注，请前往专注页面查看当前会话。';

  @override
  String get overviewActionFailed => '操作未完成，请重试。';

  @override
  String get overviewPartialTasks => '部分任务信息暂不可用。';

  @override
  String get overviewPartialSchedule => '部分日程信息暂不可用。';

  @override
  String get overviewCompleteTask => '完成任务';

  @override
  String get overviewConfirmCompletion => '确认完成';

  @override
  String get overviewCompleteWithExceptions => '确认例外完成';

  @override
  String get overviewExceptionReason => '请说明例外完成的原因';

  @override
  String get overviewExceptionRequired => '必须填写原因。';

  @override
  String get overviewCompletionUnavailable => '尚未满足任务完成条件。';

  @override
  String get overviewUnavailableValue => '—';

  @override
  String get overviewDatePattern => 'M月d日 EEEE';

  @override
  String get overviewShortDatePattern => 'M月d日';

  @override
  String get overviewProjectEmpty => '暂无任务';

  @override
  String get overviewScheduledTask => '已安排的任务';

  @override
  String overviewCompletionCount(int done, int total) {
    return '$done/$total';
  }

  @override
  String overviewCriteria(int done, int total) {
    return '已完成 $done/$total 项必要条件。';
  }

  @override
  String overviewCompactDuration(int hours, int minutes) {
    return '$hours小时$minutes分钟';
  }

  @override
  String overviewCompactMinutes(int minutes) {
    return '$minutes分钟';
  }

  @override
  String overviewCompactHours(int hours) {
    return '$hours小时';
  }

  @override
  String get appName => 'FINISHLINE';

  @override
  String get overview => '概览';

  @override
  String get map => '图谱';

  @override
  String get tasks => '任务';

  @override
  String get plan => '计划';

  @override
  String get focus => '专注';

  @override
  String get search => '搜索';

  @override
  String get settings => '设置';

  @override
  String get appearance => '外观';

  @override
  String get preferences => '偏好设置';

  @override
  String get language => '语言';

  @override
  String get followSystem => '跟随系统';

  @override
  String get english => 'English';

  @override
  String get simplifiedChinese => '简体中文';

  @override
  String get languageDescription => '选择 FINISHLINE 的界面语言。';

  @override
  String get languageSaved => '语言设置已保存';

  @override
  String get languageSaving => '正在保存语言设置…';

  @override
  String get languageReadFailed => '无法加载已保存的语言设置，当前使用系统语言。';

  @override
  String get languageWriteFailed => '语言已切换，但无法保存本次设置。';

  @override
  String get languageStorageUnavailable => '语言设置暂不可用';

  @override
  String get retrySave => '重新保存';

  @override
  String get theme => '主题';

  @override
  String get champagneGold => '香槟金';

  @override
  String get sunriseCoral => '晨曦珊瑚';

  @override
  String get light => '浅色';

  @override
  String get dark => '深色';

  @override
  String get system => '跟随系统';

  @override
  String get motion => '动效';

  @override
  String get reduced => '减少动效';

  @override
  String get off => '关闭';

  @override
  String get ambientReflections => '环境光影';

  @override
  String get ambientReflectionsDescription => '使用工作区时显示柔和的动态光影。';

  @override
  String get reduceTransparency => '降低透明度';

  @override
  String get reduceTransparencyDescription => '提高界面背景的不透明度，增强可读性。';

  @override
  String get restoreDefaultAppearance => '恢复默认外观';

  @override
  String get savingAppearance => '正在保存外观设置…';

  @override
  String get appearanceSaved => '外观设置已保存';

  @override
  String get appearanceReadFailed => '无法加载已保存的外观设置，当前使用默认外观。';

  @override
  String get appearanceWriteFailed => '外观已更改，但无法保存本次设置。';

  @override
  String get appearanceStorageUnavailable => '外观设置暂不可用';

  @override
  String get saveCurrentAppearance => '保存当前外观';

  @override
  String get planningNotifications => '计划与通知';

  @override
  String get aiProviders => 'AI 服务商';

  @override
  String get backupSecurity => '备份与安全';

  @override
  String get runtime => '运行状态';

  @override
  String get workspace => '工作区';

  @override
  String get notifications => '通知';

  @override
  String get intelligence => '智能助手';

  @override
  String get security => '安全';

  @override
  String get backup => '备份';

  @override
  String get help => '帮助';

  @override
  String get searchWorkspace => '搜索工作区';

  @override
  String get searchUnavailable => '此页面的搜索功能尚未接入。';

  @override
  String get searchHint => '搜索项目、任务和笔记';

  @override
  String get refreshOverview => '刷新概览';

  @override
  String get refresh => '刷新';

  @override
  String get retry => '重试';

  @override
  String get cancel => '取消';

  @override
  String get save => '保存';

  @override
  String get deleteAction => '删除';

  @override
  String get edit => '编辑';

  @override
  String get close => '关闭';

  @override
  String get confirm => '确认';

  @override
  String get back => '返回';

  @override
  String get add => '添加';

  @override
  String get create => '创建';

  @override
  String get select => '选择';

  @override
  String get clearSelection => '清除选择';

  @override
  String get loading => '加载中…';

  @override
  String get nextAction => '下一步行动';

  @override
  String get nextSuggestedAction => '建议的下一步行动';

  @override
  String get workspaceReady => '工作区已准备就绪';

  @override
  String get workspaceReadyDescription => '创建或记录任务，即可获取本地智能建议。';

  @override
  String get commitments => '任务承诺';

  @override
  String get projectHealth => '项目状态';

  @override
  String get workload => '工作量';

  @override
  String get capacityAvailability => '工作容量与可用时间';

  @override
  String get goalsProgress => '目标与进度';

  @override
  String get evidenceDiagnostics => '依据与诊断';

  @override
  String get currentFocus => '当前专注';

  @override
  String get startFocus => '开始专注';

  @override
  String get pauseFocus => '暂停';

  @override
  String get resumeFocus => '继续';

  @override
  String get endFocus => '结束专注';

  @override
  String get priorities => '优先事项';

  @override
  String get projects => '项目';

  @override
  String get project => '项目';

  @override
  String get todaySchedule => '今日日程';

  @override
  String get newTask => '新建任务';

  @override
  String get createTask => '创建任务';

  @override
  String get createProject => '创建项目';

  @override
  String get editTask => '编辑任务';

  @override
  String get taskDetails => '任务详情';

  @override
  String get allTasks => '全部任务';

  @override
  String get criticalPath => '关键路径';

  @override
  String get inbox => '收件箱';

  @override
  String get ready => '就绪';

  @override
  String get inProgress => '进行中';

  @override
  String get onHold => '已暂停';

  @override
  String get completed => '已完成';

  @override
  String get blocked => '受阻';

  @override
  String get atRisk => '有风险';

  @override
  String get overdue => '已逾期';

  @override
  String get upcoming => '即将开始';

  @override
  String get today => '今天';

  @override
  String get tomorrow => '明天';

  @override
  String get calendar => '日历';

  @override
  String get schedule => '日程';

  @override
  String get history => '历史记录';

  @override
  String get day => '日';

  @override
  String get week => '周';

  @override
  String get timeZone => '时区';

  @override
  String get dueDate => '截止日期';

  @override
  String get startDate => '开始日期';

  @override
  String get targetDate => '目标日期';

  @override
  String get unknown => '未知';

  @override
  String get notSet => '未设置';

  @override
  String completedTasks(int completed, int total) {
    return '已完成 $completed/$total 项';
  }

  @override
  String remainingTasks(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '剩余 $count 项任务',
      zero: '所有任务均已完成',
    );
    return '$_temp0';
  }

  @override
  String minutes(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count 分钟',
    );
    return '$_temp0';
  }

  @override
  String hours(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count 小时',
    );
    return '$_temp0';
  }

  @override
  String shortMinutes(int count) {
    return '$count 分钟';
  }

  @override
  String shortHours(int count) {
    return '$count 小时';
  }

  @override
  String hoursAndMinutes(int hours, int minutes) {
    return '$hours 小时 $minutes 分钟';
  }

  @override
  String updatedAt(String value) {
    return '更新于 $value';
  }

  @override
  String evidenceUpdated(String value) {
    return '数据更新于 $value';
  }

  @override
  String taskProgress(int value) {
    return '已完成 $value%';
  }
}
