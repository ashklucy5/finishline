// ignore: unused_import
import 'package:intl/intl.dart' as intl;
import 'app_localizations.dart';

// ignore_for_file: type=lint

/// The translations for Chinese (`zh`).
class AppLocalizationsZh extends AppLocalizations {
  AppLocalizationsZh([String locale = 'zh']) : super(locale);

  @override
  String get paletteSelected => '已选择';

  @override
  String get paletteApply => '应用主题';

  @override
  String get paletteGlacierLime => '冰川青柠';

  @override
  String get paletteArcticBlue => '北极蓝';

  @override
  String get paletteIrisViolet => '鸢尾紫';

  @override
  String get paletteTitanium => '钛银';

  @override
  String get recExportTitle => '导出加密备份';

  @override
  String get recRestoreTitle => '恢复便携式备份';

  @override
  String get recSwitchProfile => '切换配置文件';

  @override
  String get recPassword => '备份密码';

  @override
  String get recKey => '恢复密钥';

  @override
  String get recHideCredential => '隐藏凭据';

  @override
  String get recShowCredential => '显示凭据';

  @override
  String get recGeneratePassword => '生成密码';

  @override
  String get recCopyPassword => '复制密码';

  @override
  String get recConfirmPassword => '确认备份密码';

  @override
  String get recPasswordMismatch => '两次输入的密码不一致。';

  @override
  String get recInvalidPassword => '请输入长度为 12 至 1024 个 UTF-8 字节的备份密码。';

  @override
  String get recInvalidKey => '请输入长度为 1 至 1024 个 UTF-8 字节的恢复密钥。';

  @override
  String get recPasswordAdvice =>
      '请使用独立的备份密码，并将密码与备份文件分开保存。FINISHLINE 无法找回遗忘的备份密码。';

  @override
  String get recPasswordGenerationFailed => '暂时无法生成密码，请手动输入备份密码。';

  @override
  String get recPasswordCopied => '密码已复制。请妥善保存并清空剪贴板。';

  @override
  String get recClipboardFailed => '剪贴板暂不可用，请手动保存密码。';

  @override
  String get recProfileLoadFailed => '无法打开配置文件列表。';

  @override
  String get recNoProfiles => '未找到现有配置文件。';

  @override
  String get recOriginalProfile => '原始配置文件';

  @override
  String get recRecoveredProfile => '已恢复的配置文件';

  @override
  String get recActiveProfile => '当前正在使用';

  @override
  String get recExportDescription => '创建包含当前数据库及附件的便携式加密备份。';

  @override
  String get recRestoreDescription => '当前配置文件将被保留。完成操作后必须重新启动 FINISHLINE。';

  @override
  String get recExportConsent => '我已了解，恢复备份时必须提供备份密码。';

  @override
  String get recRestoreConsent => '我已了解，重新启动后 FINISHLINE 将打开所选配置文件。';

  @override
  String get recVerifying => '正在验证本地数据，请勿关闭应用。';

  @override
  String get recUnavailable => '操作暂不可用';

  @override
  String get recNotice => '恢复与备份';

  @override
  String get recRestartRequired => '请完全关闭 FINISHLINE 后重新启动。切换配置文件时请勿使用热重启。';

  @override
  String get recCloseApplication => '关闭 FINISHLINE';

  @override
  String get recCreateBackup => '创建备份';

  @override
  String get recChooseRestore => '选择备份并恢复';

  @override
  String get recExportSuccess => '加密备份已导出并通过验证。';

  @override
  String get recExportCancelled => '已取消导出，当前配置文件未发生变化。';

  @override
  String get recCleanupFailed => '无法删除本地加密临时副本。';

  @override
  String get recCancelled => '已取消恢复。';

  @override
  String get recDisconnectFailed => '无法安全停止本地运行环境，请关闭 FINISHLINE 后重试。';

  @override
  String get recRestoreSuccess => '备份已恢复并通过验证，原配置文件已保留。';

  @override
  String get recActivationSuccess => '所选配置文件已通过验证并启用。';

  @override
  String get recInvalidExport => '备份服务返回了无效的导出结果。';

  @override
  String get recDestinationExists => '请选择新的备份文件名，现有文件不会被覆盖。';

  @override
  String get recWorkspaceUnavailable => '专用恢复工作区暂不可用。';

  @override
  String get recRestoreFailed => '无法恢复所选备份。';

  @override
  String get recActivationFailed => '无法打开所选配置文件。';

  @override
  String get recProfileBusy => '本地配置文件正在使用中。';

  @override
  String get recVerificationFailed => '恢复或配置文件验证失败。';

  @override
  String get recActivationSaveFailed => '无法保存配置文件的启用状态。';

  @override
  String get recProfileFailed => '配置文件操作失败。';

  @override
  String get recInvalidInput => '恢复信息无效。';

  @override
  String get recUnsupported => '当前平台暂不支持配置文件恢复。';

  @override
  String get objTitle => 'AI 辅助目标规划';

  @override
  String get objDescription => '创建本地草稿，检查即将共享的信息，并明确批准拟议的工作内容。';

  @override
  String get objRuntimeRequired => '请连接更新后的本地运行环境以使用目标评估功能。';

  @override
  String get objCreate => '创建目标草稿';

  @override
  String get objOutcome => '预期成果';

  @override
  String get objContext => '补充背景信息';

  @override
  String get objShareContext => '允许共享补充背景信息';

  @override
  String get objShareContextDescription =>
      '关闭后，补充背景信息仅保存在本地。之后请求 AI 服务时仍会包含目标标题。';

  @override
  String objTimeZone(String zone) {
    return '时区：$zone';
  }

  @override
  String get objSaveDraft => '保存本地草稿';

  @override
  String get objOutcomeRequired => '请输入预期成果。';

  @override
  String get objConfirmApi => '确认 API 请求';

  @override
  String get objApiDescription => '继续前请检查服务商账户的实际状态。仅持有 API 密钥并不代表可以免费调用模型。';

  @override
  String get objProvider => '服务商';

  @override
  String get objModel => '已验证的免费模型标识符';

  @override
  String get objRequests => '已确认的剩余免费请求次数';

  @override
  String get objValidity => '已确认的剩余有效时间';

  @override
  String get objMaximumValidity => '最长 15 分钟';

  @override
  String get objConsent => '我刚刚核实了当前免费额度及模型资格，确认不会产生超额费用，并同意发送已经检查的目标数据。';

  @override
  String get objEvaluate => '确认并评估';

  @override
  String get objInvalidAllocation => '请输入当前有效且已验证的免费额度。';

  @override
  String get objInvalidOpenRouter => '请选择经过验证且以 :free 结尾的 OpenRouter 模型。';

  @override
  String get objRejectTitle => '拒绝目标草稿';

  @override
  String get objRejectDescription => '此草稿将被拒绝，不会创建正式项目或任务。';

  @override
  String get objReason => '原因';

  @override
  String get objConfirmRejection => '确认拒绝';

  @override
  String get objSaved => '目标已保存到本地。';

  @override
  String get objProviderRequired => '请先添加 API 密钥并启用服务商。';

  @override
  String get objEvaluationReceived => '已收到评估结果，请审查方案。';

  @override
  String objApproveTitle(String route) {
    return '批准“$route”吗？';
  }

  @override
  String get objApprovalDescription =>
      '本地引擎将在创建正式项目工作前验证已审查的方案、修订版本及所选路径。批准操作不会再次发起 AI 请求。';

  @override
  String get objApprove => '批准方案';

  @override
  String get objApproved => '方案已批准并提交。';

  @override
  String get objRejected => '目标已拒绝。';

  @override
  String get objReviewSharing => '共享前检查数据';

  @override
  String get objReviewSharingDescription =>
      '本次目标评估仅会发送此处显示的服务商请求数据。API 评估为可选操作。';

  @override
  String get objSharedData => '即将共享的数据';

  @override
  String get objProposedOutcome => '建议成果';

  @override
  String objEvidence(String evidence) {
    return '完成依据：$evidence';
  }

  @override
  String get objActions => '建议行动';

  @override
  String get objRisks => '风险';

  @override
  String get objRoutes => '可选执行路径';

  @override
  String get objApproveRoute => '批准此路径';

  @override
  String get objProposalDetails => '完整方案详情';

  @override
  String get objBack => '返回目标列表';

  @override
  String objRevision(String revision) {
    return '修订版本 $revision';
  }

  @override
  String get objReviewAllowance => '检查 API 额度并评估';

  @override
  String get objRejectDraft => '拒绝草稿';

  @override
  String get objProjectCreated => '项目工作已创建';

  @override
  String get objProjectDescription => '请打开项目图谱或工作区查看已批准的工作。';

  @override
  String get objLoading => '正在加载本地目标';

  @override
  String get objUnavailable => '目标暂不可用';

  @override
  String get objEmpty => '暂无已保存的目标';

  @override
  String get objEmptyDescription => '需要 AI 辅助规划时，可以先创建一个目标。';

  @override
  String get objPreviousPage => '上一页';

  @override
  String get objNextPage => '下一页';

  @override
  String objPage(int number) {
    return '第 $number 页';
  }

  @override
  String get objProcessing => '正在处理目标操作';

  @override
  String get objReload => '重新加载当前状态';

  @override
  String get objStatusOpen => '待处理';

  @override
  String get objStatusApproved => '已批准';

  @override
  String get objStatusRejected => '已拒绝';

  @override
  String get objStatusDraft => '草稿';

  @override
  String objTradeoff(String label, String value) {
    return '$label：$value';
  }

  @override
  String get objTradeoffTime => '时间';

  @override
  String get objTradeoffCost => '成本';

  @override
  String get objTradeoffRisk => '风险';

  @override
  String get objTradeoffEffort => '工作量';

  @override
  String get objTradeoffQuality => '质量';

  @override
  String get objTradeoffComplexity => '复杂度';

  @override
  String get objTradeoffSpeed => '速度';

  @override
  String get reassessTitle => '目标重新评估';

  @override
  String get reassessDescription => '检查符合条件的项目变更或即将到来的截止日期。AI 建议不会自动修改已批准的项目。';

  @override
  String get reassessReview => '查看已批准的目标';

  @override
  String get reassessSharingSaved => '共享偏好已保存。';

  @override
  String get reassessReceived => '已收到建议，已批准的项目未发生变化。';

  @override
  String get reassessEmpty => '暂无已批准的目标。';

  @override
  String get reassessModel => '符合条件的免费模型';

  @override
  String get reassessRemaining => '剩余免费请求次数';

  @override
  String get reassessConsent => '我已检查上述信息、所选模型和可用的免费额度，并授权此次服务商请求。';

  @override
  String get reassessRequest => '请求建议';

  @override
  String get reassessShareTasks => '共享手动修改的任务信息';

  @override
  String get reassessShareDeadline => '共享目标截止日期';

  @override
  String get reassessSaveSharing => '保存共享偏好';

  @override
  String get reassessManual => '检查手动变更';

  @override
  String get reassessDeadline => '检查截止日期';

  @override
  String get reassessRefresh => '刷新评估资格';

  @override
  String get reassessUnavailable => '当前没有符合条件的变更或即将到来的截止日期。';

  @override
  String get reassessInformation => '即将发送的信息';

  @override
  String get reassessPrevious => '上次建议';

  @override
  String get reassessPreviousDescription => '仅作为建议保存，不会更新已批准的项目。';

  @override
  String get reassessInvalidResponse => '目标服务返回了无效的响应。';

  @override
  String get reassessInvalidAllocation => '请提供有效且已确认的免费额度。';

  @override
  String get reassessInvalidModel => '请选择以 :free 结尾的 OpenRouter 模型。';

  @override
  String get settingsDateTime => '日期与时间';

  @override
  String get settingsDefaultTimeZone => '默认时区';

  @override
  String get settingsDeviceTimeZone => '使用设备时区';

  @override
  String get settingsManualTimeZone => '手动选择';

  @override
  String get settingsRefreshTimeZone => '刷新设备时区';

  @override
  String get settingsCheckingTimeZone => '正在检测设备时区…';

  @override
  String get settingsTimeZoneUnavailable => '无法获取设备时区';

  @override
  String get settingsTimeZoneFallback => '当前使用 UTC 时区。如有需要，请手动选择时区。';

  @override
  String get settingsPreferredTimeZone => '首选时区';

  @override
  String get settingsTimeZoneDescription => '新建项目将使用此时区。现有项目的时间安排和截止日期保持不变。';

  @override
  String get settingsTimeZoneSaving => '正在保存时区设置…';

  @override
  String get settingsTimeZoneSaved => '时区设置已保存';

  @override
  String get settingsTimeZoneStorageUnavailable => '时区设置存储暂不可用';

  @override
  String get settingsTimeZoneReadFailed => '无法读取已保存的时区设置，当前使用自动检测。';

  @override
  String get settingsTimeZoneWriteFailed => '本次时区设置已生效，但未能保存。';

  @override
  String get settingsSaveCurrentTimeZone => '保存当前设置';

  @override
  String get settingsSelectTimeZone => '选择时区';

  @override
  String get settingsSearchTimeZones => '搜索时区';

  @override
  String get settingsSearchTimeZoneHint => '城市、地区或 UTC+8';

  @override
  String get settingsNoTimeZones => '未找到匹配的时区。';

  @override
  String settingsCurrentOffset(String offset) {
    return '当前时差为 $offset';
  }

  @override
  String get settingsPlanningDefaults => '默认计划设置';

  @override
  String get settingsPlanningDescription => '打开新的计划工作区时应用以下设置。设为 0 表示不指定该项。';

  @override
  String get settingsMaximumFocus => '单次最长专注时长';

  @override
  String get settingsPreparationBuffer => '准备时间';

  @override
  String get settingsRecoveryBreak => '休息时间';

  @override
  String get settingsMinuteUnit => '分钟';

  @override
  String get settingsPlanningSaved => '计划设置已保存';

  @override
  String get settingsPlanningLoadFailed => '无法读取已保存的计划设置。';

  @override
  String get settingsPlanningSaveFailed => '无法保存计划设置。';

  @override
  String get settingsPlanningSave => '保存默认计划设置';

  @override
  String get settingsPlanningReset => '重置字段';

  @override
  String get settingsPleaseWait => '请稍候…';

  @override
  String settingsMinuteRange(int minimum, int maximum) {
    return '请输入 $minimum 至 $maximum 之间的分钟数。';
  }

  @override
  String get settingsNotificationCheckFailed => '无法检查通知权限。';

  @override
  String get settingsNotificationsAllowed => '已允许通知';

  @override
  String get settingsNotificationsDenied => '已拒绝通知';

  @override
  String get settingsPlatformUnsupported => '当前平台暂不支持';

  @override
  String get settingsPermissionUnchecked => '尚未检查通知权限';

  @override
  String get settingsNotificationUnsupported =>
      '当前平台暂不支持通过 FINISHLINE 管理系统通知权限。你仍可在 FINISHLINE 中使用本地提醒。';

  @override
  String get settingsNotificationDescription => '允许 Android 为已安排的任务和任务承诺发送提醒。';

  @override
  String get settingsCheckPermission => '检查权限';

  @override
  String get settingsAllowNotifications => '允许通知';

  @override
  String get settingsOptionalProviders => '可选 AI 服务商';

  @override
  String get settingsProvidersDescription =>
      '无需配置 AI 服务商也可以使用 FINISHLINE。手动输入的凭据将保存在本地加密凭据存储中。';

  @override
  String get settingsCredentialSaved => '凭据已保存';

  @override
  String get settingsNotConfigured => '尚未配置';

  @override
  String get settingsReplaceKey => '更换密钥';

  @override
  String get settingsAddApiKey => '添加 API 密钥';

  @override
  String get settingsVerify => '验证';

  @override
  String get settingsRemoveKey => '移除密钥';

  @override
  String get settingsProviderRuntimeRequired => '请连接更新后的本地运行引擎以配置 AI 服务商。';

  @override
  String get settingsProvidersLoading => '正在加载服务商设置…';

  @override
  String get settingsProvidersUnavailable => '服务商设置暂不可用';

  @override
  String get settingsProviderFallbackOrder => '服务商备用顺序';

  @override
  String get settingsProviderFallbackDescription =>
      '服务商需要已保存的密钥和有效的免费额度才能进行评估。本地引擎将继续根据具体操作使用相应的服务商策略。';

  @override
  String get settingsManageProviderOrder => '管理服务商顺序';

  @override
  String get settingsProviderOperation => '正在处理服务商操作…';

  @override
  String get settingsProviderAuthenticationFailed => '服务商未能确认身份验证。';

  @override
  String settingsVerifyProvider(String provider) {
    return '验证 $provider 的凭据？';
  }

  @override
  String settingsProviderVerified(String provider) {
    return '$provider 身份验证成功。';
  }

  @override
  String get settingsVerifyProviderDescription =>
      'FINISHLINE 将使用已保存的凭据连接该服务商并验证身份。不会提交目标或任务内容，也不会发起 AI 推理请求。';

  @override
  String get settingsVerifyCredential => '验证凭据';

  @override
  String settingsRemoveProviderKey(String provider) {
    return '移除 $provider 的密钥？';
  }

  @override
  String get settingsRemoveProviderDescription => '将删除保存在本地的凭据。现有项目和任务不会受到影响。';

  @override
  String get settingsProviderRemoved => '服务商凭据已移除。';

  @override
  String get settingsProviderOrderSaved => '服务商顺序已保存。';

  @override
  String get settingsEnterApiKey => '请输入 API 密钥。';

  @override
  String get settingsApiKey => 'API 密钥';

  @override
  String settingsAddProviderKey(String provider) {
    return '添加 $provider 密钥';
  }

  @override
  String settingsReplaceProviderKey(String provider) {
    return '更换 $provider 密钥';
  }

  @override
  String get settingsCredentialDescription => '保存密钥时不会连接服务商。保存后，此界面将不再显示该密钥。';

  @override
  String get settingsSaving => '正在保存…';

  @override
  String get settingsSaveEncryptedKey => '加密保存密钥';

  @override
  String get settingsProviderOrder => '服务商顺序';

  @override
  String get settingsMoveUp => '上移';

  @override
  String get settingsMoveDown => '下移';

  @override
  String get settingsExcludeProvider => '从列表中移除服务商';

  @override
  String get settingsProviderOrderDescription =>
      '从此列表中移除服务商不会删除其密钥。如需保持离线使用，请拒绝 AI 评估请求或移除已保存的凭据。';

  @override
  String get settingsRestoreProviderOrder => '恢复默认顺序';

  @override
  String get settingsSaveProviderOrder => '保存服务商顺序';

  @override
  String get settingsSecurityRecovery => '安全与恢复';

  @override
  String get settingsSecurityRuntimeRequired => '请连接更新后的本地运行引擎以管理本地安全设置。';

  @override
  String get settingsCheckingServices => '正在检查本地服务…';

  @override
  String get settingsSecurityUnavailable => '安全状态暂不可用';

  @override
  String get settingsLocalRuntimeConnected => '本地运行引擎已连接';

  @override
  String get settingsCredentialStorageAvailable => '服务商凭据存储可用';

  @override
  String get settingsCredentialStorageUnavailable => '服务商凭据存储不可用';

  @override
  String get settingsAutomaticBackupAvailable => '自动备份可用';

  @override
  String get settingsAutomaticBackupUnavailable => '自动备份不可用';

  @override
  String get settingsRecoveryPointsDescription => '本地恢复点由本地备份引擎管理。';

  @override
  String get settingsCheckingBackup => '正在检查备份…';

  @override
  String get settingsCheckLocalBackup => '检查本地备份';

  @override
  String get settingsCheckBackupTitle => '检查本地备份？';

  @override
  String get settingsCheckBackupDescription =>
      'FINISHLINE 将按照现有自动备份策略进行检查。如需新的恢复点，系统将先创建并验证恢复点，再执行已配置的备份保留策略。';

  @override
  String get settingsCheckBackup => '检查备份';

  @override
  String get settingsBackupCreated => '已创建并验证新的本地备份。';

  @override
  String get settingsBackupNotRequired => '今天无需创建新的备份。';

  @override
  String get settingsPortableRecovery => '便携式备份恢复';

  @override
  String get settingsPortableRecoveryDescription =>
      '导入便携式备份和启用配置文件需要专门的安全恢复流程。当前页面暂不支持这些操作。';

  @override
  String get settingsBackupRecovery => '备份与恢复';

  @override
  String get settingsBackupDescription =>
      '通过可导出的加密备份保护工作数据。恢复时将创建独立的配置文件，保留现有数据库。';

  @override
  String get settingsExportBackup => '导出备份';

  @override
  String get settingsRestoreBackup => '恢复备份';

  @override
  String get settingsManageProfiles => '管理配置文件';

  @override
  String get settingsBackupDisconnected => '请连接本地数据保管库以创建备份。断开连接时仍可进行恢复。';

  @override
  String get settingsNativeRuntime => '本地运行引擎';

  @override
  String get settingsRuntimeOpening => '正在打开本地工作区…';

  @override
  String get settingsRuntimeClosing => '正在安全关闭本地工作区…';

  @override
  String get settingsRuntimeDisconnected => '工作区已断开连接';

  @override
  String get settingsRuntimeConnectDescription => '连接本地 FINISHLINE 运行引擎。';

  @override
  String get settingsConnectRuntime => '连接本地运行引擎';

  @override
  String get settingsConnectionFailed => '连接失败';

  @override
  String get settingsWorkspaceOpenFailed => '无法打开本地工作区。';

  @override
  String get settingsRuntimeCleanup => '必须先完成运行环境清理，才能重新连接。';

  @override
  String get settingsRetryConnection => '重新连接';

  @override
  String get settingsResetConnection => '重置连接';

  @override
  String get settingsNativeRuntimeConnected => '本地运行引擎已连接';

  @override
  String get settingsProtocolVersion => '协议版本';

  @override
  String get settingsSupportedOperations => '支持的操作数量';

  @override
  String get settingsConcurrencyLimit => '后端并发上限';

  @override
  String get settingsNativeOperations => '可用的本地操作';

  @override
  String get settingsDisconnect => '断开连接';

  @override
  String get settingsOperationFailed => '操作未能完成。';

  @override
  String get settingsInvalidInput => '输入内容无效，请检查各项内容及限制条件。';

  @override
  String get settingsOperationConflict => '记录已发生变化，请重新加载并确认当前状态后重试。';

  @override
  String get settingsOperationUnavailable => '当前状态下无法执行此操作。';

  @override
  String get settingsRecordUnavailable => '该记录不存在或暂不可用。';

  @override
  String get settingsRuntimeUpdateRequired => '请更新本地 FINISHLINE 运行库后使用此功能。';

  @override
  String get settingsConnectionChanged => '本地连接已发生变化，请重新加载后重试。';

  @override
  String get settingsInvalidApiKey => '请输入有效的 API 密钥。';

  @override
  String get diagnosticClosed => '已关闭';

  @override
  String get diagnosticNoOpenTasks => '没有未完成任务';

  @override
  String get diagnosticElapsedOpen => '目标日期已过，仍有未完成工作';

  @override
  String get diagnosticUnknownAvailability => '可用时间未知';

  @override
  String get diagnosticNoShortfall => '未发现容量不足';

  @override
  String get diagnosticShortfall => '预计可用时间不足';

  @override
  String get diagnosticReservation => '现有任务承诺可能限制可用时间';

  @override
  String get diagnosticBeforeStart => '尚未到达计划开始时间';

  @override
  String get diagnosticNoEligible => '暂无已验证可开始的任务';

  @override
  String get diagnosticScheduled => '已安排';

  @override
  String get diagnosticDependency => '受前置条件限制';

  @override
  String get diagnosticMissingDuration => '缺少用时估算';

  @override
  String get diagnosticZeroDuration => '无需安排时间段';

  @override
  String get diagnosticNoCapacity => '没有连续可用时间';

  @override
  String get diagnosticDeadline => '截止时间限制了日程安排';

  @override
  String get diagnosticPredecessor => '前置任务尚未安排';

  @override
  String get diagnosticExternal => '外部依赖尚未验证';

  @override
  String get diagnosticTiming => '前置任务时间尚未验证';

  @override
  String get diagnosticExplicit => '时间已预留';

  @override
  String get diagnosticPreparation => '仍需完成准备工作';

  @override
  String get diagnosticHorizon => '超出计划时间范围';

  @override
  String get diagnosticRemainingUnknown => '剩余工作量未知';

  @override
  String get diagnosticTaskCompleted => '任务已完成';

  @override
  String get diagnosticTaskCancelled => '任务已取消';

  @override
  String get diagnosticTaskHeld => '任务已暂停';

  @override
  String get diagnosticTaskArchived => '任务已归档';

  @override
  String get diagnosticPriority => '已保存的任务优先级';

  @override
  String get diagnosticImportance => '重要程度';

  @override
  String get diagnosticUrgency => '紧急程度';

  @override
  String get diagnosticGoal => '目标贡献';

  @override
  String get diagnosticRisk => '延期风险';

  @override
  String get diagnosticSlack => '截止时间余量';

  @override
  String get diagnosticEnergy => '精力匹配度';

  @override
  String get diagnosticContext => '情境匹配度';

  @override
  String get diagnosticEnergyMismatch => '精力不匹配';

  @override
  String get diagnosticEnergyNeutral => '精力匹配程度一般';

  @override
  String get diagnosticEnergyMatch => '精力匹配';

  @override
  String get diagnosticContextSwitch => '需要切换工作情境';

  @override
  String get diagnosticContextNeutral => '工作情境匹配程度一般';

  @override
  String get diagnosticContextContinues => '延续当前工作情境';

  @override
  String get diagnosticDeadlineShortfall => '截止时间前可用时间不足';

  @override
  String get diagnosticNoSlack => '截止时间没有余量';

  @override
  String get diagnosticWithinHour => '时间余量不足一小时';

  @override
  String get diagnosticWithinFour => '时间余量在四小时内';

  @override
  String get diagnosticAboveFour => '时间余量超过四小时';

  @override
  String get diagnosticWithinRange => '处于目标范围内';

  @override
  String get diagnosticBelowRange => '低于目标范围';

  @override
  String get diagnosticAboveRange => '高于目标范围';

  @override
  String get diagnosticUntranslated => '此诊断信息目前仅提供原始语言版本。';

  @override
  String get diagnosticOriginal => '查看原始依据';

  @override
  String get diagnosticContinue => '请确认当前前置条件，然后继续此任务。';

  @override
  String get diagnosticZeroReview => '请检查完成条件，剩余工作量为零并不代表任务自动完成。';

  @override
  String get diagnosticRecoverFocus => '开始其他工作前，请恢复已过期的专注会话并检查已记录的工作量。';

  @override
  String get diagnosticActiveFocus => '请检查当前专注会话，并根据实际进度继续或结束会话。';

  @override
  String get diagnosticSwitchFocus => '切换到此任务前，请先处理当前专注会话。';

  @override
  String get diagnosticConfirmWork => '请确认尚未开始工作的估时，以及已开始工作的实际剩余工作量。';

  @override
  String get diagnosticMilestones => '部分里程碑已超过目标日期或已记录为未按时完成。';

  @override
  String get diagnosticMilestonesReview => '请检查里程碑依据及相关未完成工作。';

  @override
  String get diagnosticDeliverables => '存在已被拒绝的交付物。';

  @override
  String get diagnosticDeliverablesReview => '请检查验收标准并确定所需的改进工作。';

  @override
  String get diagnosticOutcomes => '所有任务均已完成，但项目成果仍需验证。';

  @override
  String get diagnosticOutcomesReview => '完成项目前，请检查里程碑完成情况及交付物验收情况。';

  @override
  String get diagnosticTargetPassed => '项目目标日期已过，仍有未完成任务。';

  @override
  String get diagnosticTargetReview => '请检查剩余工作，并明确调整或关闭项目。';

  @override
  String get diagnosticCapacityExceeded =>
      '即使不考虑其他项目，已知的末级任务估时也超过了目标日期前的日历空闲时间。';

  @override
  String get diagnosticCapacityReview => '请检查估时、工作范围、可用时间或目标日期。';

  @override
  String get diagnosticReserved => '已知的末级任务估时超过未预留时间，但现有承诺可能已涵盖部分工作。';

  @override
  String get diagnosticReservedReview => '添加或移动工作前，请检查任务承诺的时间分配。';

  @override
  String get diagnosticParent => '未完成的父任务可能包含独立工作，其估时不计入末级任务总量。';

  @override
  String get diagnosticParentReview => '请明确哪些工作属于子任务，哪些属于父任务。';

  @override
  String get diagnosticExternalTiming => '仅凭本地依赖状态无法验证外部前置条件或带有延迟的前置条件。';

  @override
  String get diagnosticExternalReview => '开始或完成依赖任务前，请确认前置条件状态和等待时间。';

  @override
  String get diagnosticNoLeaf => '当前没有满足已验证开始条件的末级任务。';

  @override
  String get diagnosticNoLeafReview => '请检查受阻依赖、暂停任务或父任务完成条件。';

  @override
  String get diagnosticAvailability => '尚未记录有效的可用时间规则。';

  @override
  String get diagnosticAvailabilityReview => '评估日程可行性前，请先设置工作可用时间。';

  @override
  String get diagnosticCancelledDependency => '已取消的前置任务仍在阻塞此任务。';

  @override
  String get diagnosticCancelledReview => '请检查依赖关系，确认不再需要该前置条件后再进行调整。';

  @override
  String get diagnosticFlexibleExpired => '任务仍未完成，且已超过记录的最晚调整时间。';

  @override
  String get diagnosticFlexibleReview => '请检查剩余工作，必要时重新协商调整时间。';

  @override
  String get diagnosticHardCapacity => '任务预计用时超过固定截止时间前的所有日历空闲时间。';

  @override
  String get diagnosticHardReview => '请检查工作范围、估时、截止时间和前置工作。';

  @override
  String get diagnosticDueCommitments => '存在尚未处理的到期任务承诺。';

  @override
  String get diagnosticDueReview => '请检查关联的专注会话，并处理符合条件的过期承诺。';

  @override
  String get diagnosticSetbacks => '最近一次履约回顾后，回顾期间出现多次未履约或延期情况。';

  @override
  String get diagnosticSetbacksReview => '再次作出承诺前，请检查限制条件并确认剩余工作量。';

  @override
  String get diagnosticObstacles => '最近多次专注回顾均报告工作受阻。';

  @override
  String get diagnosticObstaclesReview => '请检查已记录的障碍并确认其是否仍然存在。';

  @override
  String get diagnosticReviewGap => '最近结束的专注会话尚未进行明确回顾。';

  @override
  String get diagnosticReviewGapAction => '请记录已确认的工作量、成果和剩余工作。';

  @override
  String get diagnosticCritical => '剩余依赖工作的乐观预计时长已超过目标日期前的可用时长。';

  @override
  String get diagnosticCriticalReview => '请检查依赖顺序、用时和目标可行性。';

  @override
  String get diagnosticPortfolio =>
      '项目组合包括未归档的计划中、进行中和已暂停项目，按已保存的优先级和 UUID 排序。单个项目详情可能包含已关闭的项目。';

  @override
  String get diagnosticGlobalCounts => '任务和收集记录按全局统计，包括所选项目之外的任务。';

  @override
  String get diagnosticWorkloadMethod =>
      '工作量仅汇总已知的末级任务估时。未完成的父任务、未经验证的剩余工作量和缺失的估时都会导致总量不完整。';

  @override
  String get diagnosticEffortMethod =>
      '剩余工作量来自最近一次可靠的专注回顾，或尚未开始的就绪任务所保存的估时，不会根据已用时间推断。';

  @override
  String get diagnosticGraphMethod => '依赖图仅验证已保存的本地依赖状态，外部前置条件和延迟时间仍需另行确认。';

  @override
  String get diagnosticDeadlineMethod =>
      '截止时间影响沿当前阻塞的本地依赖链向前传递，仅供参考，不能视为已批准的日程。';

  @override
  String get diagnosticCapacityMethod =>
      '日历空闲时间由各项目共享，未预留时间还会扣除已明确安排的承诺。两者均不代表项目分配或完成保证。';

  @override
  String get diagnosticCriticalMethod => '关键路径仅根据依赖关系估算剩余工作的乐观时长，不能作为个人日程预测。';

  @override
  String get diagnosticIntervalMethod =>
      '回顾和计划范围按每24小时计算，仅包含日期的截止时间在项目时区的次日零点结束。';

  @override
  String get diagnosticAdvisoryMethod =>
      '所有建议仅供参考，不使用人工智能模型，不自动写入数据，也不生成虚构的效率评分。';

  @override
  String get diagnosticMissingEstimate => '此任务没有可用的用时估算。';

  @override
  String get diagnosticMissingEstimateReview => '请填写预计用时，或填写最短、预计和最长用时。';

  @override
  String get diagnosticStartedUnknown => '工作已经开始，但剩余工作量未知。';

  @override
  String get diagnosticStartedReview => '请检查已完成的内容并估算剩余工作量。';

  @override
  String get diagnosticPrerequisite => '前置条件阻止了此项安排。';

  @override
  String get diagnosticPrerequisiteReview => '请处理前置条件，或考虑其他分支中可开始的工作。';

  @override
  String get diagnosticNoWindow => '当前计划范围内没有适用的工作时段。';

  @override
  String get diagnosticNoWindowReview => '请选择可用时间规则覆盖的日期，或检查工作时间。';

  @override
  String get diagnosticBusyWindow => '此计划范围内的工作时间已被日历日程占满。';

  @override
  String get diagnosticBusyReview => '请选择其他工作时段或检查日历中的任务承诺。';

  @override
  String get diagnosticAllocated => '之前的安排已用完所有可用工作时间。';

  @override
  String get diagnosticAllocatedReview => '请检查分配顺序或延长计划范围。';

  @override
  String get diagnosticPreviewDeadline => '按照当前限制条件，最早可安排的完成时间仍晚于截止时间。';

  @override
  String get diagnosticPreviewDeadlineReview => '请寻找更早的可用时间、减少工作范围或检查能否调整截止时间。';

  @override
  String get diagnosticPendingPreparation => '必要的准备工作尚未完成。';

  @override
  String get diagnosticPendingPreparationReview => '请检查任务要求并完成或确认尚未满足的前置条件。';

  @override
  String get diagnosticOutsideWindow => '最早允许的时间超出了当前计划范围。';

  @override
  String get diagnosticOutsideWindowReview => '请预览包含允许时间的计划范围。';

  @override
  String get diagnosticExistingReservation => '此任务已预留明确的执行时间。';

  @override
  String get diagnosticExistingReservationReview => '重新分配时间前，请检查或明确推迟现有承诺。';

  @override
  String get diagnosticUnverifiedTiming => '此项安排所需的前置条件时间尚未验证。';

  @override
  String get diagnosticUnverifiedTimingReview => '确定开始时间前，请核实前置任务的实际时间。';

  @override
  String get evDashboard => '概览暂不可用';

  @override
  String get evWhy => '为什么推荐此任务？';

  @override
  String get evOrder => '按项目顺序显示第一条建议，其他项目可能有更优先的任务。';

  @override
  String get evRemaining => '剩余工作量';

  @override
  String get evDependents => '直接受阻的任务';

  @override
  String get evInfluence => '相关截止时间';

  @override
  String get evLease => '会话租约到期';

  @override
  String get evRecent => '最近的专注记录';

  @override
  String get evNoHistory => '暂无最近的专注记录。';

  @override
  String get evHistoryHint => '今日总时长来自已记录的专注时间。最近记录可能包含前几天的会话。';

  @override
  String get evNoDue => '此期间内没有即将到期的未完成任务。';

  @override
  String get evWindow => '今天及接下来两天内到期，不含已逾期任务。';

  @override
  String get evStandalone => '独立未完成任务';

  @override
  String get evWorkHint => '不含归档任务。就绪的任务仍可能存在依赖。';

  @override
  String get evElapsed => '待确认';

  @override
  String get evMissed => '已记录未履约';

  @override
  String get evNoCommitments => '暂无符合条件的任务承诺。';

  @override
  String get evLimited => '仅显示部分可用数据。';

  @override
  String get evPeriod => '即将开始的承诺按计划时段统计，未履约记录按回顾时段统计。';

  @override
  String get evFree => '日历空闲时间';

  @override
  String get evAvailable => '未预留时间';

  @override
  String get evUnconfigured => '设置可用时间后即可估算容量。目前可用时间未知。';

  @override
  String get evShared => '所有项目共享可用时间，无法保证按时完成。';

  @override
  String get evThrough => '截至';

  @override
  String get evOpen => '未完成';

  @override
  String get evEligible => '可开始';

  @override
  String get evStartBlocked => '开始受阻';

  @override
  String get evFinishBlocked => '完成受阻';

  @override
  String get evTiming => '时间未核实';

  @override
  String get evLeaf => '已知剩余末级任务工作量';

  @override
  String get evIncomplete => '工作量数据不完整';

  @override
  String get evUnknownEffort => '缺少估时的任务';

  @override
  String get evContainers => '未完成的父任务';

  @override
  String get evOverdueMilestones => '逾期里程碑';

  @override
  String get evMissedMilestones => '错过的里程碑';

  @override
  String get evRejected => '未通过的交付物';

  @override
  String get evFindings => '查看相关依据';

  @override
  String get evPreview => '预览日程';

  @override
  String get evNoGoals => '暂无目标。';

  @override
  String get evNoMetrics => '尚未设置量化指标。';

  @override
  String get evMethod => '分析方法';

  @override
  String get evVersion => '规则版本';

  @override
  String get evSnapshot => '任务承诺与目标数据独立于概览快照读取。';

  @override
  String get evUnavailable => '暂无可用依据';

  @override
  String get evClose => '关闭详情';

  @override
  String get evLikely => '最可能耗时';

  @override
  String get evMin => '最短耗时';

  @override
  String get evMax => '最长耗时';

  @override
  String get evRevision => '任务版本';

  @override
  String get evEstimateHint => '已保存的估时可能与剩余工作量不同。';

  @override
  String get evProject => '项目依据';

  @override
  String get evGraph => '当前依赖图版本';

  @override
  String get evOldGraph => '快照依赖图版本';

  @override
  String get evChanged => '项目已更改，请刷新概览以更新评估。';

  @override
  String get evPending => '尚未满足完成条件。';

  @override
  String get evRanked => '可开始的任务及排序';

  @override
  String get evRanking => '本地引擎对可开始的任务排序。请另行确认外部前置条件。';

  @override
  String get evExcluded => '排除的任务';

  @override
  String get evNone => '暂无匹配记录。';

  @override
  String get evReadOnly => '只读日程预览';

  @override
  String get evPreviewHint => '预览使用设备时间，不会更改计划，也不会额外设置专注时限或缓冲时间。';

  @override
  String get evPlanned => '计划工作量';

  @override
  String get evScheduled => '已安排任务';

  @override
  String get evRemainingTime => '剩余容量';

  @override
  String get evSuccess => '成功标准';

  @override
  String get evCurrent => '当前值';

  @override
  String get evTarget => '目标值';

  @override
  String get evRange => '目标范围';

  @override
  String get evConfigure => '需要配置';

  @override
  String get evRule => '规则';

  @override
  String get evEstimate => '预计用时';

  @override
  String get evShort => '不足一分钟';

  @override
  String get evAttention => '需要关注';

  @override
  String get evNeeded => '需要更多依据';

  @override
  String get evHealthy => '未发现风险';

  @override
  String get evOutside => '超出容量评估范围';

  @override
  String get evPlanning => '计划中';

  @override
  String get evRunning => '进行中';

  @override
  String get evPaused => '已暂停';

  @override
  String get evEnded => '已结束';

  @override
  String get evInterrupted => '已中断';

  @override
  String get evShown => '已显示记录';

  @override
  String get evOmitted => '未显示的发现';

  @override
  String get evFocusTotal => '今日专注时长';

  @override
  String get evSource => '原始依据';

  @override
  String get evEstimated => '安排日程前，请确认剩余工作量和前置条件。';

  @override
  String get evVerify => '确认当前前置条件后再开始任务。';

  @override
  String get evLate => '任务已超过硬性截止时间，仍未完成。';

  @override
  String get evReview => '请检查任务、实际剩余工作量和阻塞条件。';

  @override
  String get evMissing => '部分未完成的末级任务缺少可靠估时。';

  @override
  String get evConfirm => '请确认未开始任务的估时和进行中任务的剩余工作量。';

  @override
  String get evAdvisory => '建议仅供参考。';

  @override
  String get evSharedProjects => '可用时间由各项目共享。';

  @override
  String get evUnknownRule => '未知工作量不会按零计算。';

  @override
  String get evUnknownTask => '有一项任务的剩余工作量未知。';

  @override
  String get evReviewEstimate => '请检查任务估时。';

  @override
  String get evRequirements => '开始设计前，请先确认需求。';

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

  @override
  String get deepBack => '返回';

  @override
  String deepCreateRecord(String v0) {
    return '创建$v0';
  }

  @override
  String deepEditRecord(String v0) {
    return '编辑$v0';
  }

  @override
  String get deepChangeStatus => '更改状态';

  @override
  String get deepStatus => '状态';

  @override
  String deepAttachRecord(String v0) {
    return '关联$v0';
  }

  @override
  String get deepAttachTag => '关联标签';

  @override
  String deepRemoveFromTask(String v0) {
    return '从此任务移除“$v0”？';
  }

  @override
  String get deepRemoveTag => '移除标签';

  @override
  String get deepEdit => '编辑';

  @override
  String get deepArchive => '归档';

  @override
  String get deepArchiveThisRecord => '归档此记录？';

  @override
  String get deepRestore => '恢复';

  @override
  String get deepRestoreThisRecord => '恢复此记录？';

  @override
  String get deepTasks => '任务';

  @override
  String get deepMilestones => '里程碑';

  @override
  String get deepDeliverables => '交付成果';

  @override
  String get deepGoals => '目标';

  @override
  String get deepMetrics => '指标';

  @override
  String get deepRecordMeasurement => '记录测量值';

  @override
  String get deepMeasuredValue => '测量值';

  @override
  String get deepSaveMeasurement => '保存测量值';

  @override
  String get deepSubtasks => '子任务';

  @override
  String get deepDependencies => '依赖关系';

  @override
  String get deepDefinitionOfDone => '完成标准';

  @override
  String get deepTags => '标签';

  @override
  String get deepRecurrence => '重复规则';

  @override
  String get deepReviewCompletion => '检查完成情况';

  @override
  String get deepCompleteCriterion => '完成此项';

  @override
  String get deepCompletionEvidence => '完成依据';

  @override
  String get deepWaiveCriterion => '豁免此项';

  @override
  String get deepReasonForWaiver => '豁免原因';

  @override
  String get deepReopenCriterion => '重新打开此项';

  @override
  String get deepReopenThisCriterion => '重新打开此项？';

  @override
  String get deepRemoveDependency => '移除依赖';

  @override
  String get deepRemoveThisDependency => '移除此依赖关系？';

  @override
  String get deepPause => '暂停';

  @override
  String get deepPauseRecurringTasks => '暂停重复任务？';

  @override
  String get deepResume => '继续';

  @override
  String get deepResumeRecurringTasks => '继续重复任务？';

  @override
  String get deepStopSeries => '终止系列';

  @override
  String get deepStopThisRecurrenceSeries => '终止此重复任务系列？';

  @override
  String get deepMarkProcessed => '标记为已处理';

  @override
  String get deepMarkThisCaptureProcessedWithoutCreating => '标记为已处理且不创建项目？';

  @override
  String deepBackToRecords(String v0) {
    return '返回$v0';
  }

  @override
  String get deepStandaloneNoProjectMap => '独立任务 · 无项目图谱';

  @override
  String deepCurrentMeasurementWithUnit(String v0, String v1) {
    return '当前值：$v0 $v1';
  }

  @override
  String deepProgressPercent(String v0) {
    return '进度：$v0%';
  }

  @override
  String deepCaptureTimestamp(String v0) {
    return '收集时间：$v0';
  }

  @override
  String deepCaptureSource(String v0) {
    return '来源：$v0';
  }

  @override
  String get deepMoreActions => '更多操作';

  @override
  String get deepNativeOperationUnavailable => '本地功能不可用';

  @override
  String get deepInstallTheUpdatedFINISHLINENativeLibrary =>
      '请安装新版 FINISHLINE 本地运行库。';

  @override
  String get deepRefresh => '刷新';

  @override
  String get deepCaptureIdea => '收集想法';

  @override
  String get deepAllTasks => '全部任务';

  @override
  String get deepReady => '就绪';

  @override
  String get deepInProgress => '进行中';

  @override
  String get deepOnHold => '已暂停';

  @override
  String get deepCompleted => '已完成';

  @override
  String get deepCancelled => '已取消';

  @override
  String get deepIncludeArchived => '包含已归档记录';

  @override
  String get deepLoadingLocalRecords => '正在加载本地记录';

  @override
  String get deepUnableToLoadRecords => '无法加载记录';

  @override
  String get deepRetry => '重试';

  @override
  String get deepNothingHereYet => '暂无内容';

  @override
  String get deepCreateARecordToBegin => '创建第一条记录即可开始。';

  @override
  String get deepArchived => '已归档';

  @override
  String get deepPreviousPage => '上一页';

  @override
  String deepPageNumber(String v0) {
    return '第 $v0 页';
  }

  @override
  String get deepNextPage => '下一页';

  @override
  String get deepAnExplanationIsRequired => '请填写说明。';

  @override
  String get deepReviewingCompletionCriteria => '正在检查完成标准';

  @override
  String get deepCompletionReviewUnavailable => '无法检查完成情况';

  @override
  String deepCompleteTaskPrompt(String v0) {
    return '完成“$v0”？';
  }

  @override
  String deepCompletionProgress(String v0, String v1) {
    return '已完成 $v0/$v1 项必要条件。';
  }

  @override
  String get deepExplainTheCompletionException => '说明例外完成的原因';

  @override
  String get deepCompletionRejected => '未能完成任务';

  @override
  String get deepSavingCompletion => '正在保存完成状态';

  @override
  String get deepConfirmCompletion => '确认完成';

  @override
  String get deepConfirmWithExceptions => '确认例外完成';

  @override
  String get deepCancel => '取消';

  @override
  String get deepSave => '保存';

  @override
  String deepFieldRequired(String v0) {
    return '请填写$v0。';
  }

  @override
  String get deepEnterAWholeNumber => '请输入整数。';

  @override
  String get deepEnterAFiniteNumber => '请输入有限数值。';

  @override
  String get deepWeekdaysMustBeNumbersFrom0 => '请用 0 至 6 的数字表示星期。';

  @override
  String get deepEachWeekdayMayBeSelectedOnly => '每个星期值只能选择一次。';

  @override
  String deepRelationAction(String v0, String v1) {
    return '$v0$v1';
  }

  @override
  String deepChangeRelation(String v0) {
    return '更改$v0';
  }

  @override
  String get deepAnalyzeCaptureLocally => '在本地分析想法';

  @override
  String get deepTimeZone => '时区';

  @override
  String get deepExplicitIANATimeZone => '指定 IANA 时区';

  @override
  String get deepAnalyze => '分析';

  @override
  String get deepReviewProjectObjective => '审核项目目标';

  @override
  String get deepProjectStructure => '项目结构';

  @override
  String get deepScope => '范围';

  @override
  String get deepCurrentProgress => '当前进度';

  @override
  String get deepConstraints => '限制条件';

  @override
  String get deepTargetDate => '目标日期';

  @override
  String get deepCustomOutlineTasks => '自定义大纲任务';

  @override
  String get deepForANewCustomOutlineEnter => '新建自定义大纲时，每行输入一个任务。';

  @override
  String get deepMaximumFocusBlockMinutes => '最长专注时长（分钟）';

  @override
  String get deepPreparationBufferMinutes => '准备时间（分钟）';

  @override
  String get deepRecoveryBreakMinutes => '恢复休息时长（分钟）';

  @override
  String get deepGenerateReviewedPreview => '生成审核预览';

  @override
  String get deepEnterAtLeastOneTaskFor => '请为自定义大纲至少输入一个任务。';

  @override
  String get deepReviewClarificationAnswers => '审核补充回答';

  @override
  String deepExpectedValue(String v0) {
    return '预期类型：$v0';
  }

  @override
  String get deepReviewAnswers => '审核回答';

  @override
  String deepEstimateTask(String v0) {
    return '估算“$v0”';
  }

  @override
  String get deepOptimisticMinutes => '乐观估计（分钟）';

  @override
  String get deepLikelyMinutes => '最可能耗时（分钟）';

  @override
  String get deepPessimisticMinutes => '悲观估计（分钟）';

  @override
  String get deepLifeArea => '生活领域';

  @override
  String get deepReviewEstimate => '审核估算';

  @override
  String get deepADurationRangeRequiresAllThree => '请同时填写三项估算值以确定时长范围。';

  @override
  String get deepEditReviewedProjectOutline => '编辑已审核的项目大纲';

  @override
  String deepKeepTask(String v0) {
    return '保留$v0';
  }

  @override
  String get deepTitle => '标题';

  @override
  String get deepDescription => '描述';

  @override
  String get deepAdditionalTasks => '附加任务';

  @override
  String get deepOneTaskPerLineRemovedTasks => '每行输入一个任务。移除任务也会移除已审核的相关依赖。';

  @override
  String get deepReviewEditedOutline => '审核修改后的大纲';

  @override
  String get deepAddDependency => '添加依赖';

  @override
  String get deepEditDependency => '编辑依赖';

  @override
  String get deepPredecessor => '前置任务';

  @override
  String get deepSuccessor => '后续任务';

  @override
  String get deepRelationship => '依赖类型';

  @override
  String get deepLagMinutes => '延迟时间（分钟）';

  @override
  String get deepReason => '原因';

  @override
  String get deepReviewDependencies => '审核依赖关系';

  @override
  String get deepRemoveDependencyFromTheProposal => '从提案中移除此依赖关系？';

  @override
  String get deepReviewRemoval => '审核移除操作';

  @override
  String get deepApproveCreationOfTheReviewedProject => '确认创建已审核的项目？';

  @override
  String get deepApproveAndCreateProject => '批准并创建项目';

  @override
  String get deepInterpretation => '分析结果';

  @override
  String deepCaptureType(String v0) {
    return '类型：$v0';
  }

  @override
  String deepCaptureConfidence(String v0) {
    return '置信度：$v0';
  }

  @override
  String deepCaptureReason(String v0) {
    return '原因：$v0';
  }

  @override
  String deepSuggestedTitleLabel(String v0) {
    return '建议标题：$v0';
  }

  @override
  String deepExtractedDeadline(String v0) {
    return '提取的截止时间：$v0';
  }

  @override
  String deepExtractedEffort(String v0) {
    return '提取的工作量：$v0 分钟';
  }

  @override
  String get deepSimilarRecords => '相似记录';

  @override
  String get deepNoSimilarRecordsReturned => '未找到相似记录。';

  @override
  String get deepDuplicateSearchWasNotCompleted => '未完成重复记录搜索。';

  @override
  String deepCapacityAssessment(String v0) {
    return '可用时间评估：$v0';
  }

  @override
  String get deepReviewProject => '审核项目';

  @override
  String get deepEditObjective => '编辑目标';

  @override
  String get deepClarification => '补充说明';

  @override
  String get deepRequiredBeforeApproval => '批准前必须填写';

  @override
  String deepEffortRange(String v0, String v1, String v2) {
    return '$v0 至 $v1 分钟（最可能耗时 $v2 分钟）';
  }

  @override
  String deepMinutesLabel(String v0) {
    return '$v0 分钟';
  }

  @override
  String get deepEstimateNotSupplied => '未提供估算';

  @override
  String get deepReviewTaskEstimate => '审核任务估算';

  @override
  String get deepReviewedProposal => '已审核的提案';

  @override
  String get deepPreviewOnlyNoProjectHasBeen => '仅供预览，尚未创建项目。';

  @override
  String get deepClarifyInputs => '补充信息';

  @override
  String get deepEditOutline => '编辑大纲';

  @override
  String get deepTasksAndEstimates => '任务与估算';

  @override
  String deepKnownWorkload(String v0) {
    return '已知工作量：$v0 分钟';
  }

  @override
  String deepDependencyCriticalPath(String v0) {
    return '仅考虑依赖关系的关键路径：$v0 分钟';
  }

  @override
  String deepMissingEstimateCount(String v0) {
    return '未估时任务：$v0';
  }

  @override
  String deepCapacityLabel(String v0) {
    return '可用时间：$v0';
  }

  @override
  String deepScheduleAssessment(String v0) {
    return '排期评估：$v0';
  }

  @override
  String deepPlacedCount(String v0) {
    return '已安排任务：$v0';
  }

  @override
  String deepUnplacedCount(String v0) {
    return '未安排任务：$v0';
  }

  @override
  String get deepApproveReviewedProject => '批准已审核的项目';

  @override
  String get deepNativeCompilerUnavailable => '本地分析引擎不可用';

  @override
  String get deepInstallTheCurrentFINISHLINENativeLibrary =>
      '请安装当前版本的 FINISHLINE 本地运行库。';

  @override
  String get deepIdeaCompiler => '想法整理';

  @override
  String get deepAnalyzeCapture => '分析想法';

  @override
  String get deepAnalyzeAgain => '重新分析';

  @override
  String deepNativeOperationCouldNotBeCompleted(String v0) {
    return '无法完成或验证本地操作。请先刷新再重试。$v0';
  }

  @override
  String get deepTheProjectTimeZoneIsInvalid => '项目时区无效。请在项目设置中选择有效时区。';

  @override
  String get deepPlanningTimeZone => '计划时区';

  @override
  String get deepUseAnExplicitIANATimeZone =>
      '请指定 IANA 时区。本地 Go 运行时将根据该时区计算日历边界和可用时间。';

  @override
  String get deepChangeTimeZone => '更改时区';

  @override
  String get deepAddWorkingHours => '添加工作时间';

  @override
  String get deepEditWorkingHours => '编辑工作时间';

  @override
  String get deepThisRecurringRuleAffectsNativePlanning =>
      '此重复规则会影响可用时间，已有的任务承诺不会移动。';

  @override
  String get deepSaveWorkingHours => '保存工作时间';

  @override
  String get deepWeekday => '星期';

  @override
  String get deepStartTime => '开始时间';

  @override
  String get deepEndTime => '结束时间';

  @override
  String get deepEffectiveFrom => '生效日期';

  @override
  String get deepEffectiveUntil => '失效日期';

  @override
  String get deepYYYYMMDDOrEmpty => 'YYYY-MM-DD 或留空';

  @override
  String get deepWorkingHoursSaved => '工作时间已保存。';

  @override
  String get deepArchiveWorkingHours => '归档工作时间？';

  @override
  String get deepThisRuleWillNoLongerContribute =>
      '此规则将不再计入未来的可用时间。已有的任务承诺保持不变。';

  @override
  String get deepArchiveRule => '归档规则';

  @override
  String get deepWorkingHoursArchived => '工作时间已归档。';

  @override
  String get deepAddCalendarBlock => '添加时间块';

  @override
  String get deepEditCalendarBlock => '编辑时间块';

  @override
  String get deepTimesUseTheDisplayedTimeZone =>
      '时间以当前显示的时区为准。请输入 YYYY-MM-DD HH:mm 或带时区偏移的 RFC3339 时间。已有的任务承诺不会自动移动。';

  @override
  String get deepSaveCalendarBlock => '保存时间块';

  @override
  String get deepType => '类型';

  @override
  String get deepStart => '开始';

  @override
  String get deepEnd => '结束';

  @override
  String get deepCalendarBlockSaved => '时间块已保存。';

  @override
  String get deepArchiveCalendarBlock => '归档时间块？';

  @override
  String deepRemoveBlockMessage(String v0) {
    return '将从当前日历中移除“$v0”。已有的任务承诺保持不变。';
  }

  @override
  String get deepArchiveBlock => '归档时间块';

  @override
  String get deepCalendarBlockArchived => '时间块已归档。';

  @override
  String get deepResolveCommitment => '处理任务承诺';

  @override
  String deepResolveCommitmentMessage(String v0, String v1) {
    return '$v0\n$v1\n\n此操作只更改承诺记录，任务完成状态保持不变。';
  }

  @override
  String get deepConfirmResolution => '确认处理';

  @override
  String get deepOutcome => '结果';

  @override
  String get deepMissed => '已错过';

  @override
  String get deepFulfilled => '已履行';

  @override
  String get deepCommitmentResolutionRecorded => '已记录任务承诺的处理结果。';

  @override
  String get deepPostponeCommitment => '推迟任务承诺';

  @override
  String deepPostponeMessage(String v0) {
    return '当前预留时间：\n$v0\n\n请使用带 UTC 偏移的 RFC3339 格式输入新时间。此次调整由你手动指定。';
  }

  @override
  String get deepConfirmPostponement => '确认推迟';

  @override
  String get deepNewStart => '新的开始时间';

  @override
  String get deepNewEnd => '新的结束时间';

  @override
  String get deepReasonForPostponement => '推迟原因';

  @override
  String get deepEnterValidRFC3339TimestampsWithExplicit =>
      '请输入带明确时区偏移的有效 RFC3339 时间。';

  @override
  String get deepCommitmentPostponedPreviousReservationPreservedIn =>
      '任务承诺已推迟。原预留时间已保存在历史记录中。';

  @override
  String get deepEarliestStart => '最早开始时间';

  @override
  String get deepYYYYMMDDHHMmOr => 'YYYY-MM-DD HH:mm 或留空';

  @override
  String get deepMaximumFocusMinutes => '最长专注时长（分钟）';

  @override
  String get deepPreparationMinutes => '准备时间（分钟）';

  @override
  String get deepRecoveryMinutes => '恢复时间（分钟）';

  @override
  String get deepGenerateSchedulePreview => '生成排期预览';

  @override
  String get deepZeroDisablesEachFocusPreferenceAn =>
      '填写 0 可停用对应的专注偏好。开始时间留空时，将使用所选日期或约 15 分钟后开始。此操作仅保存历史预览，不会创建任务承诺。';

  @override
  String get deepGenerateAndSavePreview => '生成并保存预览';

  @override
  String get deepSchedulePreviewSavedNoCommitmentsChanged =>
      '排期预览已保存。已有的任务承诺保持不变。';

  @override
  String get deepConfirmTaskCommitment => '确认任务承诺';

  @override
  String deepConfirmReservationMessage(String v0, String v1, String v2) {
    return '$v0\n$v1\n\n按排期版本 $v2 预留此工作时段。准备和恢复时间仅供参考，不会单独预留。本地引擎将重新验证该时段。';
  }

  @override
  String get deepConfirmCommitment => '确认承诺';

  @override
  String get deepTaskCommitmentConfirmed => '已确认任务承诺。';

  @override
  String get deepReviewMissedWork => '检查错过的工作';

  @override
  String deepReviewMissedMessage(String v0) {
    return '$v0\n\n请确认原定时段已结束且仍有工作未完成。请自行填写剩余工作量，系统不会根据已用时间推算。';
  }

  @override
  String get deepGenerateAlternatives => '生成备选方案';

  @override
  String get deepConfirmedRemainingMinutes => '确认剩余时间（分钟）';

  @override
  String get deepAPositiveRemainingEffortIsRequired => '剩余工作量必须大于零。';

  @override
  String get deepAlternativesSavedForReviewNoWork => '备选方案已保存，等待审核。工作安排未变动。';

  @override
  String get deepApproveAlternativeSchedule => '批准备选排期';

  @override
  String deepApproveAlternativeMessage(String v0, String v1, String v2) {
    return '策略：$v0\n基准版本：$v1\n\n$v2批准后将创建已接受的排期版本。现有日程和任务承诺保持不变。';
  }

  @override
  String get deepApproveReviewedAlternative => '批准已审核的备选方案';

  @override
  String get deepReasonForSelectingThisAlternative => '选择此方案的原因';

  @override
  String get deepAcceptIncompleteSchedule => '接受未完成的排期';

  @override
  String get deepNo => '否';

  @override
  String get deepYesAcknowledgeUnscheduledWork => '是，确认仍有未排期的工作';

  @override
  String get deepIncompleteWorkMustBeExplicitlyAcknowledged => '请明确确认仍有未完成的排期。';

  @override
  String deepScheduleApproved(String v0) {
    return '已批准排期版本 $v0。现有任务承诺保持不变。';
  }

  @override
  String deepVersionNumber(String v0) {
    return '版本 $v0';
  }

  @override
  String get deepCompareScheduleVersions => '比较排期版本';

  @override
  String get deepCompareExactHistoricalAllocationsWithoutChanging =>
      '比较历史时间分配，当前排期保持不变。';

  @override
  String get deepCompare => '比较';

  @override
  String get deepBaseline => '基准版本';

  @override
  String get deepTarget => '目标版本';

  @override
  String get deepCalendarUnavailable => '日历不可用';

  @override
  String get deepRefreshToLoadTheNativeCalendar => '请刷新以加载本地日历。';

  @override
  String get deepAddBlock => '添加时间块';

  @override
  String get deepNoActiveReservations => '暂无有效预留';

  @override
  String get deepNoCalendarBlocksOrActiveTask => '当天没有时间块或有效的任务承诺。';

  @override
  String get deepAvailability => '可用时间';

  @override
  String get deepNoRecurringWorkingHoursConfigured => '尚未设置重复工作时间。';

  @override
  String get deepReschedulingReview => '重新排期审核';

  @override
  String get deepPreviouslyApproved => '此前已批准';

  @override
  String get deepSavedProposal => '已保存提案';

  @override
  String get deepRemainingWork => '剩余工作量';

  @override
  String get deepAffectedTasks => '受影响的任务';

  @override
  String deepMissedAllocation(String v0) {
    return '错过的时段：$v0';
  }

  @override
  String get deepTheDependencyGraphHasChangedSince => '依赖图自基准版本后已有变更。';

  @override
  String get deepHistoricalDeadlineCannotBeMet => '无法满足原截止时间';

  @override
  String get deepRemainingWorkExceedsHistoricalCapacity => '剩余工作量超过原有可用时间';

  @override
  String deepMissingRiskCount(String v0) {
    return '截止风险评估不完整。仍缺少 $v0 项估算。';
  }

  @override
  String deepRiskSummary(String v0, String v1, String v2) {
    return '$v0：$v1$v2';
  }

  @override
  String get deepDependencyOnlyDeadlineMarginsAreOptimistic =>
      '仅根据依赖关系计算的时间余量是乐观估计，无法保证按日历时间完成。';

  @override
  String get deepCompareAlternatives => '比较备选方案';

  @override
  String get deepSelectAnAlternativeToInspectIts => '选择一个方案查看变更。';

  @override
  String get deepKnownRemaining => '已知剩余工作量';

  @override
  String get deepUnallocatedWork => '未分配的工作量';

  @override
  String get deepUnknownEstimates => '未知估算';

  @override
  String get deepIncompleteAlternative => '方案不完整';

  @override
  String get deepApproveAlternative => '批准备选方案';

  @override
  String get deepCloseReviewWithoutApproval => '关闭审核且不批准';

  @override
  String get deepReviewClosedNoApprovalOrCommitment => '审核已关闭。审批和承诺均未变动。';

  @override
  String get deepSelectAProject => '选择项目';

  @override
  String get deepChooseAProjectInTheProject => '在项目地图中选择项目，然后打开计划生成排期。';

  @override
  String get deepProjectPlanning => '项目计划';

  @override
  String get deepProposalsDoNotReserveTimeConfirm =>
      '提案不会预留时间。请先查看本地可行性报告，再逐项确认工作时段。';

  @override
  String get deepGenerateSchedule => '生成排期';

  @override
  String deepScheduleVersionLabel(String v0) {
    return '排期版本 $v0';
  }

  @override
  String get deepHistoricalAllocationSnapshotAnyNewCommitment =>
      '历史分配快照。新增承诺需要根据当前限制重新进行本地验证。';

  @override
  String get deepNoScheduleSelected => '尚未选择排期';

  @override
  String get deepGenerateANewPreviewOrOpen => '请生成新预览或从历史记录中打开已保存的版本。';

  @override
  String get deepNoProjectHistorySelected => '尚未选择项目历史';

  @override
  String get deepChooseAProjectAndPlanningDate => '请选择项目和计划日期。';

  @override
  String get deepScheduleVersions => '排期版本';

  @override
  String get deepNoSavedScheduleVersionsForThis => '当天没有已保存的排期版本。';

  @override
  String get deepApprovedRescheduling => '已批准的重新排期';

  @override
  String get deepSavedVersion => '已保存版本';

  @override
  String deepScheduledCounts(String v0, String v1) {
    return '已排期 $v0 项 · 未排期 $v1 项';
  }

  @override
  String get deepOpenVersion => '打开版本';

  @override
  String get deepLatestVersions => '最新版本';

  @override
  String get deepOlderVersions => '较早版本';

  @override
  String get deepReschedulingProposals => '重新排期提案';

  @override
  String get deepPartialApprovalHistory => '审批历史不完整';

  @override
  String get deepTheNativeHistoryScanIsBounded => '本地历史扫描范围有限，可能还有更早的记录。';

  @override
  String get deepNoProposalsInTheReturnedHistory => '返回的历史记录中没有提案。';

  @override
  String deepBaselineVersion(String v0) {
    return '基准版本 $v0';
  }

  @override
  String deepApprovedVersion(String v0) {
    return '已批准为版本 $v0';
  }

  @override
  String get deepOpenReview => '打开审核';

  @override
  String get deepBackToWorkspace => '返回工作区';

  @override
  String get deepPlan => '计划';

  @override
  String get deepPlanning => '计划';

  @override
  String get deepRefreshPlanning => '刷新计划';

  @override
  String get deepCalendar => '日历';

  @override
  String get deepSchedule => '日程';

  @override
  String get deepHistory => '历史记录';

  @override
  String get deepPreviousPeriod => '上一时段';

  @override
  String get deepSelectDate => '选择日期';

  @override
  String get deepNextPeriod => '下一时段';

  @override
  String get deepToday => '今天';

  @override
  String get deepDay => '日';

  @override
  String get deep7Days => '7 天';

  @override
  String get deepUpdatingPlanningWorkspace => '正在更新计划工作区';

  @override
  String get deepPlanningNeedsAttention => '计划需要处理';

  @override
  String get deepPlanningUpdated => '计划已更新';

  @override
  String get deepCapacity => '可用时长';

  @override
  String get deepAvailabilityNotConfigured => '尚未设置可用时间';

  @override
  String get deepAddYourWorkingHoursBeforeGenerating =>
      '请先添加工作时间再生成排期。未设置时不预设任何可用时间。';

  @override
  String get deepWorkingTime => '工作时间';

  @override
  String get deepCalendarFree => '日历空闲时间';

  @override
  String get deepUnreserved => '未预留时间';

  @override
  String get deepRemainingToday => '今日剩余时间';

  @override
  String get deepProportionOfWorkingTimeReserved => '已预留工作时间的比例';

  @override
  String deepReservedTime(String v0) {
    return '已占用或预留 $v0';
  }

  @override
  String get deepNoWorkingHoursApplyToThis => '当天未设置工作时间。';

  @override
  String deepFreeTime(String v0) {
    return '空闲 $v0';
  }

  @override
  String get deepCommitted => '已承诺';

  @override
  String get deepOverlappingReservation => '预留时间重叠';

  @override
  String get deepReservationActions => '预留操作';

  @override
  String get deepPostpone => '推迟';

  @override
  String get deepResolve => '处理';

  @override
  String deepEffectiveDates(String v0, String v1) {
    return '$v0 至 $v1';
  }

  @override
  String get deepArchiveWorkingHours2 => '归档工作时间';

  @override
  String deepShowMoreCount(String v0, String v1) {
    return '显示更多（已显示 $v0 项，共 $v1 项）';
  }

  @override
  String get deepFeasibility => '可行性';

  @override
  String get deepUnscheduledWorkRemains => '仍有工作未排期';

  @override
  String get deepNoUnscheduledEligibleWorkReported => '所有符合条件的工作均已排期';

  @override
  String get deepAllocatedWork => '已分配工作量';

  @override
  String get deepFreeCapacity => '剩余可用时间';

  @override
  String get deepPreparation => '准备';

  @override
  String get deepRecovery => '恢复';

  @override
  String get deepRemaining => '剩余';

  @override
  String get deepScheduled => '已排期';

  @override
  String get deepUnscheduled => '未排期';

  @override
  String get deepExcluded => '已排除';

  @override
  String get deepZeroDuration => '零时长';

  @override
  String deepGraphVersion(String v0, String v1) {
    return '图谱修订版 $v0 · $v1';
  }

  @override
  String get deepTaskAllocations => '任务分配';

  @override
  String get deepNoTaskAllocationsInThisSchedule => '此排期中没有任务分配。';

  @override
  String deepPreparationInterval(String v0) {
    return '准备：$v0';
  }

  @override
  String deepRecoveryInterval(String v0) {
    return '恢复：$v0';
  }

  @override
  String deepDeadlineLabel(String v0) {
    return '截止时间：$v0';
  }

  @override
  String get deepFindingsAndAlternatives => '分析结果与备选方案';

  @override
  String get deepTaskNotPresent => '无此任务';

  @override
  String get deepPlanComparison => '计划对比';

  @override
  String deepVersionComparison(String v0, String v1) {
    return '版本 $v0 → $v1';
  }

  @override
  String get deepBefore => '之前';

  @override
  String get deepAfter => '之后';

  @override
  String get deepWorkDifference => '工作量变化';

  @override
  String get deepChangedTasks => '已变更任务';

  @override
  String get deepPreviouslyUnscheduled => '此前未排期';

  @override
  String get deepNowUnscheduled => '当前未排期';

  @override
  String get deepNoTaskLevelAllocationDifferences => '任务分配没有变化。';

  @override
  String deepStartDifference(String v0) {
    return '开始时间变化：$v0';
  }

  @override
  String get deepPriority15 => '优先级（1–5）';

  @override
  String get deepStartDate => '开始日期';

  @override
  String get deepName => '名称';

  @override
  String get deepClassificationColor => '分类颜色';

  @override
  String get deepOptional => '可选';

  @override
  String get deepOrder => '排序';

  @override
  String get deepDesiredOutcome => '预期成果';

  @override
  String get deepSuccessCriteria => '成功标准';

  @override
  String get deepMetricName => '指标名称';

  @override
  String get deepDirection => '方向';

  @override
  String get deepTargetValue => '目标值';

  @override
  String get deepCurrentMeasurement => '当前测量值';

  @override
  String get deepBaselineValue => '基准值';

  @override
  String get deepUnit => '单位';

  @override
  String get deepAcceptableMinimum => '可接受的最小值';

  @override
  String get deepAcceptableMaximum => '可接受的最大值';

  @override
  String get deepTargetDateAndTime => '目标日期和时间';

  @override
  String get deepSequence => '顺序';

  @override
  String get deepAcceptanceCriteria => '验收标准';

  @override
  String get deepMilestone => '里程碑';

  @override
  String get deepTaskType => '任务类型';

  @override
  String get deepProject => '项目';

  @override
  String get deepParentTask => '父任务';

  @override
  String get deepMinimumEffortMinutes => '最少耗时（分钟）';

  @override
  String get deepLikelyEffortMinutes => '最可能耗时（分钟）';

  @override
  String get deepMaximumEffortMinutes => '最长耗时（分钟）';

  @override
  String get deepDeadlineType => '截止类型';

  @override
  String get deepDueDate => '截止日期';

  @override
  String get deepDueDateAndTime => '截止日期和时间';

  @override
  String get deepFlexibleUntil => '可灵活调整至';

  @override
  String get deepRequiredForCompletion => '完成所需';

  @override
  String get deepPosition => '位置';

  @override
  String get deepPredecessorTask => '前置任务';

  @override
  String get deepSuccessorTask => '后续任务';

  @override
  String get deepTagName => '标签名称';

  @override
  String get deepFrequency => '频率';

  @override
  String get deepInterval => '间隔';

  @override
  String get deepWeekdays => '星期';

  @override
  String get deepWeeklyRules0Sun1Mon => '每周重复：0 表示周日，1 表示周一，依此类推，6 表示周六';

  @override
  String get deepDayOfMonth => '每月日期';

  @override
  String get deepMonthlyRulesOnly => '仅适用于每月重复';

  @override
  String get deepLocalTime => '当地时间';

  @override
  String get deepEndDate => '结束日期';

  @override
  String get deepMaximumOccurrences => '最大重复次数';

  @override
  String get deepIdeaOrThought => '想法或灵感';

  @override
  String get deepProjects => '项目';

  @override
  String get deepLifeAreas => '生活领域';

  @override
  String get deepInbox => '收件箱';

  @override
  String get deepTaskDependency => '任务依赖';

  @override
  String get deepRecurring => '定期重复';

  @override
  String get deepProject2 => '项目';

  @override
  String get deepLifeArea2 => '生活领域';

  @override
  String get deepTask => '任务';

  @override
  String get deepMilestone2 => '里程碑';

  @override
  String get deepTag => '标签';

  @override
  String get deepGoals2 => '目标';

  @override
  String get deepMetrics2 => '指标';

  @override
  String get deepMilestones2 => '里程碑';

  @override
  String get deepDeliverables2 => '交付成果';

  @override
  String get deepInbox2 => '收件箱';

  @override
  String get deepDefinitionOfDone2 => '完成标准';

  @override
  String get deepDependencies2 => '依赖关系';

  @override
  String get deepRecurrence2 => '重复规则';

  @override
  String get deepMinimumEffort => '最少耗时';

  @override
  String get deepLikelyEffort => '最可能耗时';

  @override
  String get deepMaximumEffort => '最长耗时';

  @override
  String get deepSelect => '选择';

  @override
  String get deepSelectOrCreate => '选择或创建';

  @override
  String get deepOngoing => '持续有效';

  @override
  String get deepSunday => '星期日';

  @override
  String get deepMonday => '星期一';

  @override
  String get deepTuesday => '星期二';

  @override
  String get deepWednesday => '星期三';

  @override
  String get deepThursday => '星期四';

  @override
  String get deepFriday => '星期五';

  @override
  String get deepSaturday => '星期六';

  @override
  String get deepAppointment => '日程';

  @override
  String get deepProtectedTime => '受保护时段';

  @override
  String get deepBreak => '休息';

  @override
  String get deepUnavailable => '不可用';

  @override
  String get deepNotAllocated => '未分配';

  @override
  String get deepAllocated => '已分配';

  @override
  String get deepAlreadyCommitted => '已承诺';

  @override
  String get deepRemainingEffortUnknown => '剩余工作量未知';

  @override
  String get deepPreparationRequired => '需要准备';

  @override
  String get deepEstimateRequired => '需要估算';

  @override
  String get deepBlockedByDependencies => '受依赖阻塞';

  @override
  String get deepExceedsFocusDurationLimit => '超出专注时长限制';

  @override
  String get deepInsufficientPreparationOrRecoveryTime => '准备或恢复时间不足';

  @override
  String get deepInsufficientCapacity => '可用时间不足';

  @override
  String get deepPriorityFirst => '优先级优先';

  @override
  String get deepDeadlineFirst => '截止日期优先';

  @override
  String get deepAffectedWorkFirst => '受影响的工作优先';

  @override
  String get deepActive => '进行中';

  @override
  String get deepDraft => '草稿';

  @override
  String get deepPlanned => '已计划';

  @override
  String get deepPaused => '已暂停';

  @override
  String get deepAccepted => '已接受';

  @override
  String get deepRejected => '已拒绝';

  @override
  String get deepProcessed => '已处理';

  @override
  String get deepWaived => '已豁免';

  @override
  String get deepOpen => '未完成';

  @override
  String get deepHard => '硬性截止';

  @override
  String get deepFlexible => '弹性截止';

  @override
  String get deepTask2 => '任务';

  @override
  String get deepHabit => '习惯';

  @override
  String get deepEvent => '事件';

  @override
  String get deepIncrease => '增加';

  @override
  String get deepDecrease => '减少';

  @override
  String get deepMaintain => '保持';

  @override
  String get deepDaily => '每天';

  @override
  String get deepWeekly => '每周';

  @override
  String get deepMonthly => '每月';

  @override
  String get deepFinishToStart => '完成后开始';

  @override
  String get deepStartToStart => '同时开始';

  @override
  String get deepFinishToFinish => '同时完成';

  @override
  String get deepStartToFinish => '开始后完成';

  @override
  String get deepThesisProject => '论文项目';

  @override
  String get deepSoftwareProject => '软件项目';

  @override
  String get deepJobSearch => '求职';

  @override
  String get deepCustom => '自定义';

  @override
  String get deepComplete => '完成';

  @override
  String get deepWaive => '豁免';

  @override
  String get deepReopen => '重新打开';

  @override
  String get deepRemove => '移除';

  @override
  String get deepStop => '停止';

  @override
  String get deepProcess => '处理';

  @override
  String get deepManual => '手动';

  @override
  String get deepWithinRange => '范围内';

  @override
  String get deepAboveRange => '高于范围';

  @override
  String get deepBelowRange => '低于范围';

  @override
  String get deepAtRisk => '有风险';

  @override
  String get deepBlocked => '已阻塞';

  @override
  String get deepUnknown => '未知';

  @override
  String get deepRisk => '风险';

  @override
  String get deepCritical => '关键';

  @override
  String get deepLate => '已逾期';

  @override
  String get deepFeasible => '可行';

  @override
  String get deepInfeasible => '不可行';

  @override
  String get deepPartial => '部分完成';

  @override
  String get deepUnallocated => '未分配';

  @override
  String get deepUnchanged => '未变化';

  @override
  String get deepAdded => '已添加';

  @override
  String get deepRemoved => '已移除';

  @override
  String get deepChanged => '已变更';

  @override
  String get deepPending => '待处理';

  @override
  String get deepNotConfigured => '尚未配置';

  @override
  String get deepConfigured => '已配置';

  @override
  String get deepNotAssessed => '未评估';

  @override
  String get deepAvailable => '可用';

  @override
  String get deepYes => '是';

  @override
  String get deepGoal => '目标';

  @override
  String get deepIdea => '想法';

  @override
  String get deepNote => '笔记';

  @override
  String get deepCapture => '收集项';

  @override
  String get deepText => '文本';

  @override
  String get deepNumber => '数字';

  @override
  String get deepDate => '日期';

  @override
  String get deepString => '文本';

  @override
  String get deepBoolean => '布尔值';

  @override
  String get deepSelectATimeZone => '请选择时区。';

  @override
  String get deepSelectASupportedTimeZone => '请选择支持的时区。';

  @override
  String get deepEnterADateInYearMonth => '请按年、月、日的顺序输入日期。';

  @override
  String get deepEnterAValidCalendarDate => '请输入有效日期。';

  @override
  String get deepThisCalendarDateDoesNotExist => '此日期不存在。';

  @override
  String get deepEnterADateOptionallyFollowedBy => '请输入日期，可在后面添加时间，例如09:30。';

  @override
  String get deepEnterAValidTime => '请输入有效时间。';

  @override
  String get deepTheTimeOffsetIsInvalid => '时间偏移无效。';

  @override
  String get deepChooseASpecificTime => '请选择具体时间。';

  @override
  String get deepTheSelectedDateAndTimeAre => '所选日期和时间无效。';

  @override
  String get deepThisTimeDoesNotExistBecause => '由于夏令时切换，此时间不存在。请选择其他时间。';

  @override
  String get deepThisTimeOccursTwiceBecauseThe =>
      '由于夏令时切换，此时间出现两次。请选择其他时间或指定时区偏移。';

  @override
  String get deepTheSelectedTimeIsOutsideThe => '所选时间超出支持范围。';

  @override
  String get deepEffortCannotBeNegative => '工作量不能为负数。';

  @override
  String get deepProvideAllThreeEffortEstimatesOr => '请填写全部三项估算值，或仅填写最可能耗时。';

  @override
  String get deepEffortMustBeOrderedMinimumLikely => '估算值必须满足最少耗时≤最可能耗时≤最长耗时。';

  @override
  String get deepChooseEitherADateOnlyDeadline => '请选择截止日期或具体截止时间。';

  @override
  String get deepSetADueDateOrClear => '请设置截止日期或清空截止字段。';

  @override
  String get deepAHardDeadlineCannotHaveA => '硬性截止时间不能设置弹性调整范围。';

  @override
  String get deepFlexibleUntilCannotBeEarlierThan => '弹性调整期限不能早于截止日期。';

  @override
  String get deepPlanningDurationsMustBeBetween0 => '计划时长必须在0到1440分钟之间。';

  @override
  String get deepTheRecordChangedOrConflictsWith => '记录已变化或存在冲突。请重新加载并检查后重试。';

  @override
  String get deepTheSubmittedValuesAreInvalidReview => '提交的值无效，请检查字段及限制条件。';

  @override
  String get deepTheCurrentStateDoesNotAllow => '当前状态不允许此操作。';

  @override
  String get deepTheRecordNoLongerExistsOr => '记录已不存在或暂不可用。';

  @override
  String get deepUpdateTheNativeFINISHLINELibraryTo =>
      '请更新FINISHLINE本地运行库后使用此功能。';

  @override
  String get deepTheLocalConnectionChangedReloadBefore => '本地连接已变化，请重新加载后重试。';

  @override
  String get deepTheOperationCouldNotBeCompleted => '操作未能完成。';

  @override
  String get deepEnterNonNegativeWholeMinutesOr =>
      '请输入非负整数分钟数或准确的小时数，例如1.5或1h30m。';

  @override
  String get deepSomeWorkRemainsUnscheduledExplicitAcknowledgement =>
      '仍有工作未排期，请明确确认。\n\n';

  @override
  String deepSlackTime(String v0) {
    return ' · 余量 $v0';
  }

  @override
  String get deepChooseTime => '选择时间';

  @override
  String get deepChooseDate => '选择日期';

  @override
  String get deepChooseADateAndTime => '请选择日期和时间。';

  @override
  String get deepDateOnlyMeansEndOfDay => '只选日期时，以当天结束为准。';

  @override
  String get deepDateOnlyMeansStartOfDay => '只选日期时，以当天开始为准。';

  @override
  String get deepMin => '分钟';

  @override
  String get deepHr => '小时';

  @override
  String get deep15Or1h30m => '1.5 或 1h 30m';

  @override
  String get deepStartStart => '开始 → 开始';

  @override
  String get deepStartFinish => '开始 → 完成';

  @override
  String get deepFinishFinish => '完成 → 完成';

  @override
  String get deepFinishStart => '完成 → 开始';

  @override
  String get deepLocallyEligible => '可以开始';

  @override
  String get deepStartBlocked => '开始受阻';

  @override
  String get deepTimingUnverified => '时间待验证';

  @override
  String get deepNoTasksToAnalyse => '暂无可分析的任务';

  @override
  String get deepCriticalPathNeedsEffortEstimates => '关键路径需要工作量估算';

  @override
  String get deepParentTaskEffortNeedsClarification => '请核实父任务工作量';

  @override
  String get deepCriticalPathUnavailable => '关键路径不可用';

  @override
  String get deepViewAllDependencies => '查看全部依赖';

  @override
  String get deepClose => '关闭';

  @override
  String deepLinkLag(String v0, String v1) {
    return '$v0 · 延迟 $v1 分钟';
  }

  @override
  String get deepLocalDependencyEvidenceOnlyExternalPrerequisites =>
      '仅显示本地依赖信息。图谱未验证外部前置条件和日历可用时间。';

  @override
  String get deepRestoreAutomaticPosition => '恢复自动布局';

  @override
  String get deepMoveNode => '移动节点';

  @override
  String get deepSelectingPosition => '正在选择位置';

  @override
  String get deepNoLocalDependents => '暂无本地后续任务';

  @override
  String get deepDependents => '后续任务';

  @override
  String get deepNoLocalPrerequisites => '暂无本地前置任务';

  @override
  String get deepPrerequisites => '前置任务';

  @override
  String deepDependencyCount(String v0) {
    return '依赖关系（$v0）';
  }

  @override
  String get deepDependencyLagTimingIsUnverified => '依赖延迟时间尚未验证';

  @override
  String get deepCompletionIsDependencyBlocked => '依赖关系阻止任务完成';

  @override
  String deepBaselineFloat(String v0) {
    return '基准浮动时间 $v0 分钟';
  }

  @override
  String get deepCriticalTask => '关键任务';

  @override
  String get deepTaskDetails => '任务详情';

  @override
  String get deepEditTask => '编辑任务';

  @override
  String get deepStartFocus => '开始专注';

  @override
  String deepEstimatedEffort(String v0) {
    return '预计 $v0';
  }

  @override
  String get deepEstimateNotProvided => '未提供估算';

  @override
  String get deepRenameTask => '重命名任务';

  @override
  String get deepProjectMap => '项目地图';

  @override
  String get deepCreateProject => '创建项目';

  @override
  String get deepCreateTask => '创建任务';

  @override
  String get deepNoProjectsYet => '暂无项目';

  @override
  String get deepCreateAProjectThenAddOr => '创建项目，然后添加任务或将现有任务分配到项目。';

  @override
  String get deepNoTasksYet => '暂无任务';

  @override
  String get deepAddATaskToBeginThis => '添加任务，开始构建项目地图。';

  @override
  String get deepLoadingProjects => '正在加载项目';

  @override
  String get deepLoadingProjectMap => '正在加载项目地图';

  @override
  String get deepProjectsUnavailable => '项目列表不可用';

  @override
  String get deepTheLocalProjectListCouldNot => '无法读取本地项目列表。';

  @override
  String get deepProjectMapUnavailable => '项目地图不可用';

  @override
  String get deepTheProjectDependenciesCouldNotBe => '无法加载项目依赖关系，请刷新后重试。';

  @override
  String get deepRefreshMap => '刷新地图';

  @override
  String get deepChangeProject => '切换项目';

  @override
  String get deepPreviousProjects => '上一页';

  @override
  String get deepMoreProjects => '下一页';

  @override
  String get deepFindTask => '查找任务';

  @override
  String get deepSearchTasks => '搜索任务';

  @override
  String get deepNoMatchingTasks => '没有匹配的任务';

  @override
  String get deepMapOptions => '地图选项';

  @override
  String get deepFitGraph => '适应画布';

  @override
  String get deepCenterSelectedTask => '居中所选任务';

  @override
  String get deepZoomIn => '放大';

  @override
  String get deepZoomOut => '缩小';

  @override
  String get deepResetZoom => '重置缩放';

  @override
  String get deepManageWorkspace => '管理工作区';

  @override
  String get deepShowMap => '显示地图';

  @override
  String get deepProjectMilestones => '项目里程碑';

  @override
  String get deepNoMilestones => '暂无里程碑';

  @override
  String get deepCriticalPath => '关键路径';

  @override
  String get deepCriticalPathOnly => '仅显示关键路径';

  @override
  String get deepShowAllTasks => '显示全部任务';

  @override
  String get deepTheCriticalPathIsUnavailableFor => '当前项目没有可用的关键路径。';

  @override
  String get deepSomeEquivalentPathsWereOmitted => '部分等效路径已省略。';

  @override
  String get deepSavePosition => '保存位置';

  @override
  String get deepChooseANewNodePosition => '选择新的节点位置';

  @override
  String get deepChooseAPositionAwayFromOther => '请选择远离其他节点的位置。';

  @override
  String get deepGraphPositionSaved => '节点位置已保存';

  @override
  String get deepAutomaticLayoutRestored => '已恢复自动布局';

  @override
  String get deepPositionCouldNotBeSavedLayout => '无法保存位置，地图已刷新。';

  @override
  String get deepCreationIsNotAvailableInThis => '当前运行环境不支持创建操作。';

  @override
  String get deepTaskSavedWithoutAProjectFind => '任务已保存，可在任务页面查看。';

  @override
  String get deepTaskEditingRequiresAnUpdatedLocal => '当前运行环境不支持编辑任务。';

  @override
  String get deepTheTaskChangedReviewTheUpdated => '任务已发生变化，请刷新地图后重试。';

  @override
  String get deepTaskRenamed => '任务已重命名';

  @override
  String get deepTaskUpdated => '任务已更新';

  @override
  String get deepFocusIsUnavailableReviewTheCurrent => '暂时无法开始专注，请检查当前专注会话。';

  @override
  String get deepPlannedFocusMinutes => '计划专注分钟数';

  @override
  String get deepProjectDependencyGraphUseTaskSearch =>
      '项目依赖图。通过搜索选择任务，使用方向键移动画布。';

  @override
  String deepMinuteDuration(String v0) {
    return '$v0 分钟';
  }

  @override
  String deepFocusTaskMessage(String v0) {
    return '专注于“$v0”。结束专注不会自动完成任务。';
  }

  @override
  String deepCriticalMinutes(String v0) {
    return '基准依赖路径需要 $v0 分钟';
  }

  @override
  String get deepPathUpdated => '路径已更新。';

  @override
  String get deepCouldNotSaveThisPath => '无法保存此路径。';

  @override
  String get deepTheProjectChangedPleaseTryAgain => '项目已更改，请重试。';

  @override
  String get deepEditProgressPath => '编辑进度路径';

  @override
  String get deepTheseTasksWouldFormALoop => '这些任务会形成循环，请选择其他任务。';

  @override
  String get deepThisPathWouldFormALoop => '此路径会形成循环。';

  @override
  String get deepProgressPath => '进度路径';

  @override
  String get deepWhichTaskDidYouWorkOn => '在此任务之前，你处理的是哪个任务？';

  @override
  String deepPreviousTask(String v0) {
    return '上一个任务 · $v0';
  }

  @override
  String get deepAutomatic => '自动';

  @override
  String get deepDisconnect => '断开';

  @override
  String get deepTheseTasksAreAlreadyLinked => '这两个任务已连接。';

  @override
  String get deepThisWouldCreateADependencyCycle => '此连接将形成循环依赖。';

  @override
  String get deepChooseADifferentTask => '请选择其他任务。';

  @override
  String get deepDisconnectTasks => '断开任务连接？';

  @override
  String get deepBothTasksWillRemainThisRemoves => '保留两个任务。移除此依赖可能会改变任务的可开始状态。';

  @override
  String get deepHighlightPath => '高亮路径';

  @override
  String get deepAutomaticRoute => '自动选择路径';

  @override
  String get deepVia => '经过 ';

  @override
  String get deepConnectOrEditLinks => '连接或编辑依赖';

  @override
  String get deepAddPrerequisite => '添加前置任务';

  @override
  String get deepAddSuccessor => '添加后续任务';

  @override
  String get deepDisconnectTasks2 => '断开任务连接';

  @override
  String get deepConnectTasks => '连接任务';

  @override
  String get deepLagInMinutes => '延迟时间（分钟）';

  @override
  String get deepEnterZeroOrAPositiveWhole => '请输入非负整数';

  @override
  String deepHourDuration(String v0) {
    return '$v0 小时';
  }

  @override
  String deepMixedDuration(String v0, String v1) {
    return '$v0 小时 $v1 分钟';
  }

  @override
  String deepWholeHourEstimate(String v0, String v1) {
    return '$v0 小时（$v1 分钟）';
  }

  @override
  String deepMixedEstimate(String v0, String v1, String v2) {
    return '$v0 小时 $v1 分钟（$v2 分钟）';
  }

  @override
  String deepRecurrenceSeries(String v0) {
    return '$v0系列';
  }

  @override
  String deepChildSection(String v0, String v1) {
    return '$v0 · $v1';
  }

  @override
  String get deepReopened => '已重新打开';

  @override
  String get deepNotStarted => '尚未开始';

  @override
  String get deepNotSet => '未设置';

  @override
  String get deepDismissed => '已忽略';

  @override
  String get deepConfirmed => '已确认';

  @override
  String get deepDeliverable => '交付成果';

  @override
  String get deepUncertain => '不确定';

  @override
  String get deepOverdue => '已逾期';

  @override
  String get deepOnTrack => '进展正常';

  @override
  String get deepWithinCapacity => '未超出可用时间';

  @override
  String get deepInsufficient => '不足';

  @override
  String get deepNotEvaluated => '未评估';

  @override
  String get deepPartialAllocation => '部分分配';

  @override
  String get deepDeadlineMissed => '错过截止时间';

  @override
  String get deepNotApplicable => '不适用';

  @override
  String get guideTitle => '工作区导览';

  @override
  String get guideStart => '开始导览';

  @override
  String get guideReplay => '重新开始导览';

  @override
  String get guideResume => '继续导览';

  @override
  String get guideSkip => '跳过';

  @override
  String get guideNext => '下一步';

  @override
  String get guideFinish => '完成';

  @override
  String guideProgress(int step, int total) {
    return '第 $step 步，共 $total 步';
  }

  @override
  String guideOpen(String page) {
    return '打开$page';
  }

  @override
  String get guideHints => '显示页面提示';

  @override
  String get guideReset => '重新显示已关闭的提示';

  @override
  String get guideDismiss => '关闭提示';

  @override
  String get guideStorage => '无法在此设备上保存导览偏好。更改仅在本次使用期间有效。';

  @override
  String get guideToday => '决定下一步做什么';

  @override
  String get guideTodayBody => '选择“新建任务”记录待办事项。选择“已完成”“即将到期”或“专注时长”，查看数字背后的明细。';

  @override
  String get guideMap => '查看任务依赖关系';

  @override
  String get guideMapBody => '创建项目或打开已有项目。选择任务节点，查看它依赖的前置任务。无论使用哪种配色，绿色路径都表示已完成的工作。';

  @override
  String get guideTasks => '编辑或完成任务';

  @override
  String get guideTasksBody => '选择任务标题查看详情，编辑截止日期或预估用时。要将任务标记为已完成时，再勾选复选框。';

  @override
  String get guidePlan => '为任务安排时间';

  @override
  String get guidePlanBody => '打开待安排列表，选择任务。选定日期和时间后，将任务加入日历。保存前请确认时区。';

  @override
  String get guideFocus => '一次专注于一个任务';

  @override
  String get guideFocusBody => '选择任务并开始专注。暂时离开时可暂停，回来后继续。停止工作时，请结束本次专注。';

  @override
  String get guideSearch => '快速查找工作内容';

  @override
  String get guideSearchBody => '使用搜索图标查找任务、项目和笔记。若没有匹配结果，可以用搜索内容创建任务。';

  @override
  String get guideShortcut => '在 Windows 上按 Ctrl+K 即可打开搜索。';

  @override
  String get guideSettings => '个性化设置 FINISHLINE';

  @override
  String get guideSettingsBody => '在“外观”中选择主题和配色，在“偏好设置”中切换语言。可随时回到“帮助”重新查看导览或管理页面提示。';
}
