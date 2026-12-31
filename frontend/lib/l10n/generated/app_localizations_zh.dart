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
}
