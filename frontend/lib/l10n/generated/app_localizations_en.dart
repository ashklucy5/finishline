// ignore: unused_import
import 'package:intl/intl.dart' as intl;
import 'app_localizations.dart';

// ignore_for_file: type=lint

/// The translations for English (`en`).
class AppLocalizationsEn extends AppLocalizations {
  AppLocalizationsEn([String locale = 'en']) : super(locale);

  @override
  String get paletteSelected => 'Selected';

  @override
  String get paletteApply => 'Use theme';

  @override
  String get paletteGlacierLime => 'Glacier Lime';

  @override
  String get paletteArcticBlue => 'Arctic Blue';

  @override
  String get paletteIrisViolet => 'Iris Violet';

  @override
  String get paletteTitanium => 'Titanium';

  @override
  String get recExportTitle => 'Export encrypted backup';

  @override
  String get recRestoreTitle => 'Restore portable backup';

  @override
  String get recSwitchProfile => 'Switch profile';

  @override
  String get recPassword => 'Backup password';

  @override
  String get recKey => 'Recovery key';

  @override
  String get recHideCredential => 'Hide credential';

  @override
  String get recShowCredential => 'Show credential';

  @override
  String get recGeneratePassword => 'Generate password';

  @override
  String get recCopyPassword => 'Copy password';

  @override
  String get recConfirmPassword => 'Confirm backup password';

  @override
  String get recPasswordMismatch => 'The passwords do not match.';

  @override
  String get recInvalidPassword =>
      'Enter a backup password containing 12 to 1024 UTF-8 bytes.';

  @override
  String get recInvalidKey =>
      'Enter a recovery key containing 1 to 1024 UTF-8 bytes.';

  @override
  String get recPasswordAdvice =>
      'Use an independent backup password. Keep it separately from the archive. FINISHLINE cannot recover a forgotten backup password.';

  @override
  String get recPasswordGenerationFailed =>
      'Password generation unavailable. Enter your own backup password.';

  @override
  String get recPasswordCopied =>
      'Password copied. Save it securely and clear your clipboard.';

  @override
  String get recClipboardFailed =>
      'Clipboard unavailable. Save the password manually.';

  @override
  String get recProfileLoadFailed =>
      'The profile catalogue could not be opened.';

  @override
  String get recNoProfiles => 'No existing profiles were found.';

  @override
  String get recOriginalProfile => 'Original profile';

  @override
  String get recRecoveredProfile => 'Recovered profile';

  @override
  String get recActiveProfile => 'Currently active';

  @override
  String get recExportDescription =>
      'Create a portable encrypted archive of the current database and attachments.';

  @override
  String get recRestoreDescription =>
      'The current profile will be retained. FINISHLINE must restart after this operation.';

  @override
  String get recExportConsent =>
      'I understand the backup password is required for recovery.';

  @override
  String get recRestoreConsent =>
      'I understand that FINISHLINE will open the selected profile after restarting.';

  @override
  String get recVerifying =>
      'Verifying local data. Do not close the application.';

  @override
  String get recUnavailable => 'Operation unavailable';

  @override
  String get recNotice => 'Recovery and backup';

  @override
  String get recRestartRequired =>
      'Close FINISHLINE completely and launch it again. Do not use hot restart to change profiles.';

  @override
  String get recCloseApplication => 'Close FINISHLINE';

  @override
  String get recCreateBackup => 'Create backup';

  @override
  String get recChooseRestore => 'Choose backup and restore';

  @override
  String get recExportSuccess =>
      'The encrypted backup was exported and verified.';

  @override
  String get recExportCancelled =>
      'Export cancelled. The current profile was unchanged.';

  @override
  String get recCleanupFailed =>
      'A private encrypted staging copy could not be removed.';

  @override
  String get recCancelled => 'Recovery cancelled.';

  @override
  String get recDisconnectFailed =>
      'The local runtime could not be stopped safely. Close FINISHLINE and try again.';

  @override
  String get recRestoreSuccess =>
      'Backup restored and verified. The previous profile has been preserved.';

  @override
  String get recActivationSuccess =>
      'The selected profile was verified and activated.';

  @override
  String get recInvalidExport =>
      'The backup service returned an invalid export.';

  @override
  String get recDestinationExists =>
      'Choose a new backup filename. Existing files will not be overwritten.';

  @override
  String get recWorkspaceUnavailable =>
      'The private recovery workspace is unavailable.';

  @override
  String get recRestoreFailed => 'The selected backup could not be restored.';

  @override
  String get recActivationFailed => 'The selected profile could not be opened.';

  @override
  String get recProfileBusy => 'The local profile is currently in use.';

  @override
  String get recVerificationFailed =>
      'Recovery or profile verification failed.';

  @override
  String get recActivationSaveFailed =>
      'Profile activation could not be saved.';

  @override
  String get recProfileFailed => 'The profile operation failed.';

  @override
  String get recInvalidInput => 'The recovery input is invalid.';

  @override
  String get recUnsupported =>
      'Profile recovery is unavailable on this platform.';

  @override
  String get objTitle => 'AI-assisted objectives';

  @override
  String get objDescription =>
      'Create a local draft, review the information to be shared, and explicitly approve any proposed work.';

  @override
  String get objRuntimeRequired =>
      'Connect the updated native runtime to access objective evaluation.';

  @override
  String get objCreate => 'Create objective draft';

  @override
  String get objOutcome => 'Intended outcome';

  @override
  String get objContext => 'Additional context';

  @override
  String get objShareContext => 'Allow sharing additional context';

  @override
  String get objShareContextDescription =>
      'Off keeps the additional context local. The objective title is included if you later request AI.';

  @override
  String objTimeZone(String zone) {
    return 'Time zone: $zone';
  }

  @override
  String get objSaveDraft => 'Save local draft';

  @override
  String get objOutcomeRequired => 'Enter the intended outcome.';

  @override
  String get objConfirmApi => 'Confirm API request';

  @override
  String get objApiDescription =>
      'Check your actual provider account before continuing. An API key alone does not establish free inference eligibility.';

  @override
  String get objProvider => 'Provider';

  @override
  String get objModel => 'Verified free model identifier';

  @override
  String get objRequests => 'Confirmed remaining free requests';

  @override
  String get objValidity => 'Confirmed remaining validity';

  @override
  String get objMaximumValidity => 'Maximum 15 minutes';

  @override
  String get objConsent =>
      'I checked the current free allowance and model eligibility just now, confirmed there is no paid overage, and consent to sending the reviewed objective data.';

  @override
  String get objEvaluate => 'Confirm and evaluate';

  @override
  String get objInvalidAllocation =>
      'Enter a current, verified free allocation.';

  @override
  String get objInvalidOpenRouter =>
      'Select a verified OpenRouter :free model.';

  @override
  String get objRejectTitle => 'Reject objective draft';

  @override
  String get objRejectDescription =>
      'The draft will be rejected. No new canonical project or tasks will be created.';

  @override
  String get objReason => 'Reason';

  @override
  String get objConfirmRejection => 'Confirm rejection';

  @override
  String get objSaved => 'Objective saved locally.';

  @override
  String get objProviderRequired =>
      'Add an API key and enable a provider first.';

  @override
  String get objEvaluationReceived =>
      'Evaluation received. Review the proposal.';

  @override
  String objApproveTitle(String route) {
    return 'Approve $route?';
  }

  @override
  String get objApprovalDescription =>
      'The native engine will validate the reviewed proposal, revision and selected route before creating canonical project work. Approval does not make another AI request.';

  @override
  String get objApprove => 'Approve proposal';

  @override
  String get objApproved => 'Proposal approved and committed.';

  @override
  String get objRejected => 'Objective rejected.';

  @override
  String get objReviewSharing => 'Review data before sharing';

  @override
  String get objReviewSharingDescription =>
      'Only the provider-facing data shown here will be included from this reviewed objective. API evaluation is optional.';

  @override
  String get objSharedData => 'Data to be shared';

  @override
  String get objProposedOutcome => 'Proposed outcome';

  @override
  String objEvidence(String evidence) {
    return 'Completion evidence: $evidence';
  }

  @override
  String get objActions => 'Proposed actions';

  @override
  String get objRisks => 'Risks';

  @override
  String get objRoutes => 'Available routes';

  @override
  String get objApproveRoute => 'Approve this route';

  @override
  String get objProposalDetails => 'Complete proposal details';

  @override
  String get objBack => 'Back to objectives';

  @override
  String objRevision(String revision) {
    return 'Revision $revision';
  }

  @override
  String get objReviewAllowance => 'Review API allowance and evaluate';

  @override
  String get objRejectDraft => 'Reject draft';

  @override
  String get objProjectCreated => 'Project work created';

  @override
  String get objProjectDescription =>
      'Open the project map or workspace to review the approved work.';

  @override
  String get objLoading => 'Loading local objectives';

  @override
  String get objUnavailable => 'Objectives unavailable';

  @override
  String get objEmpty => 'No saved objectives';

  @override
  String get objEmptyDescription =>
      'Create an objective when you want optional AI-assisted planning.';

  @override
  String get objPreviousPage => 'Previous page';

  @override
  String get objNextPage => 'Next page';

  @override
  String objPage(int number) {
    return 'Page $number';
  }

  @override
  String get objProcessing => 'Completing objective operation';

  @override
  String get objReload => 'Reload current state';

  @override
  String get objStatusOpen => 'Open';

  @override
  String get objStatusApproved => 'Approved';

  @override
  String get objStatusRejected => 'Rejected';

  @override
  String get objStatusDraft => 'Draft';

  @override
  String objTradeoff(String label, String value) {
    return '$label: $value';
  }

  @override
  String get objTradeoffTime => 'Time';

  @override
  String get objTradeoffCost => 'Cost';

  @override
  String get objTradeoffRisk => 'Risk';

  @override
  String get objTradeoffEffort => 'Effort';

  @override
  String get objTradeoffQuality => 'Quality';

  @override
  String get objTradeoffComplexity => 'Complexity';

  @override
  String get objTradeoffSpeed => 'Speed';

  @override
  String get reassessTitle => 'Objective reassessment';

  @override
  String get reassessDescription =>
      'Review eligible project changes or approaching deadlines. AI suggestions never modify approved projects automatically.';

  @override
  String get reassessReview => 'Review approved objectives';

  @override
  String get reassessSharingSaved => 'Sharing preferences saved.';

  @override
  String get reassessReceived =>
      'Suggestion received. The approved project has not been changed.';

  @override
  String get reassessEmpty => 'No approved objectives are available.';

  @override
  String get reassessModel => 'Eligible free model';

  @override
  String get reassessRemaining => 'Remaining free requests';

  @override
  String get reassessConsent =>
      'I reviewed the information above, checked the selected model and my available free allocation, and authorize this provider request.';

  @override
  String get reassessRequest => 'Request suggestion';

  @override
  String get reassessShareTasks => 'Share manually changed task facts';

  @override
  String get reassessShareDeadline => 'Share the objective deadline';

  @override
  String get reassessSaveSharing => 'Save sharing preferences';

  @override
  String get reassessManual => 'Review manual changes';

  @override
  String get reassessDeadline => 'Review deadline';

  @override
  String get reassessRefresh => 'Refresh eligibility';

  @override
  String get reassessUnavailable =>
      'No eligible changes or approaching deadlines are currently available.';

  @override
  String get reassessInformation => 'Information to be sent';

  @override
  String get reassessPrevious => 'Previous suggestion';

  @override
  String get reassessPreviousDescription =>
      'Saved as a suggestion only. This does not update the approved project.';

  @override
  String get reassessInvalidResponse =>
      'The objective service returned an invalid response.';

  @override
  String get reassessInvalidAllocation =>
      'Provide a valid confirmed free allocation.';

  @override
  String get reassessInvalidModel =>
      'Select an OpenRouter model ending in :free.';

  @override
  String get settingsDateTime => 'Date & time';

  @override
  String get settingsDefaultTimeZone => 'Default time zone';

  @override
  String get settingsDeviceTimeZone => 'Use device time zone';

  @override
  String get settingsManualTimeZone => 'Choose manually';

  @override
  String get settingsRefreshTimeZone => 'Refresh device time zone';

  @override
  String get settingsCheckingTimeZone => 'Checking device time zone';

  @override
  String get settingsTimeZoneUnavailable => 'Device time zone unavailable';

  @override
  String get settingsTimeZoneFallback =>
      'UTC is being used. Select your preferred time zone manually if needed.';

  @override
  String get settingsPreferredTimeZone => 'Preferred time zone';

  @override
  String get settingsTimeZoneDescription =>
      'New projects inherit this setting. Existing project times and deadlines are preserved.';

  @override
  String get settingsTimeZoneSaving => 'Saving time zone preference…';

  @override
  String get settingsTimeZoneSaved => 'Time zone preference saved';

  @override
  String get settingsTimeZoneStorageUnavailable =>
      'Time zone storage unavailable';

  @override
  String get settingsTimeZoneReadFailed =>
      'The saved preference could not be loaded. Automatic detection is being used.';

  @override
  String get settingsTimeZoneWriteFailed =>
      'The preference changed for this session but could not be saved.';

  @override
  String get settingsSaveCurrentTimeZone => 'Save current preference';

  @override
  String get settingsSelectTimeZone => 'Select time zone';

  @override
  String get settingsSearchTimeZones => 'Search time zones';

  @override
  String get settingsSearchTimeZoneHint => 'City, region or UTC+8';

  @override
  String get settingsNoTimeZones => 'No matching time zones.';

  @override
  String settingsCurrentOffset(String offset) {
    return '$offset now';
  }

  @override
  String get settingsPlanningDefaults => 'Planning defaults';

  @override
  String get settingsPlanningDescription =>
      'Applied when opening a new planning workspace. Zero leaves the corresponding preference unspecified.';

  @override
  String get settingsMaximumFocus => 'Maximum focus block';

  @override
  String get settingsPreparationBuffer => 'Preparation buffer';

  @override
  String get settingsRecoveryBreak => 'Recovery break';

  @override
  String get settingsMinuteUnit => 'min';

  @override
  String get settingsPlanningSaved => 'Planning preferences saved';

  @override
  String get settingsPlanningLoadFailed =>
      'Saved planning preferences could not be loaded.';

  @override
  String get settingsPlanningSaveFailed =>
      'Planning preferences could not be saved.';

  @override
  String get settingsPlanningSave => 'Save planning defaults';

  @override
  String get settingsPlanningReset => 'Reset fields';

  @override
  String get settingsPleaseWait => 'Please wait…';

  @override
  String settingsMinuteRange(int minimum, int maximum) {
    return 'Enter minutes between $minimum and $maximum.';
  }

  @override
  String get settingsNotificationCheckFailed =>
      'Notification permission could not be checked.';

  @override
  String get settingsNotificationsAllowed => 'Notifications allowed';

  @override
  String get settingsNotificationsDenied => 'Notifications denied';

  @override
  String get settingsPlatformUnsupported => 'Platform unsupported';

  @override
  String get settingsPermissionUnchecked => 'Permission not checked';

  @override
  String get settingsNotificationUnsupported =>
      'Native notification permissions are not available through the current platform integration. Local reminders remain available in FINISHLINE.';

  @override
  String get settingsNotificationDescription =>
      'Allow Android to show reminders for scheduled commitments and tasks.';

  @override
  String get settingsCheckPermission => 'Check permission';

  @override
  String get settingsAllowNotifications => 'Allow notifications';

  @override
  String get settingsOptionalProviders => 'Optional AI providers';

  @override
  String get settingsProvidersDescription =>
      'FINISHLINE works without an AI provider. Credentials are entered manually and saved by the native encrypted credential store.';

  @override
  String get settingsCredentialSaved => 'Credential saved';

  @override
  String get settingsNotConfigured => 'Not configured';

  @override
  String get settingsReplaceKey => 'Replace key';

  @override
  String get settingsAddApiKey => 'Add API key';

  @override
  String get settingsVerify => 'Verify';

  @override
  String get settingsRemoveKey => 'Remove key';

  @override
  String get settingsProviderRuntimeRequired =>
      'Connect the updated native runtime to configure providers.';

  @override
  String get settingsProvidersLoading => 'Loading provider settings';

  @override
  String get settingsProvidersUnavailable => 'Provider settings unavailable';

  @override
  String get settingsProviderFallbackOrder => 'Provider fallback order';

  @override
  String get settingsProviderFallbackDescription =>
      'A provider must have a saved key and a valid free-account allocation before evaluation. The native engine retains its existing operation-specific provider policy.';

  @override
  String get settingsManageProviderOrder => 'Manage provider order';

  @override
  String get settingsProviderOperation => 'Completing provider operation';

  @override
  String get settingsProviderAuthenticationFailed =>
      'The provider did not confirm authentication.';

  @override
  String settingsVerifyProvider(String provider) {
    return 'Verify $provider?';
  }

  @override
  String settingsProviderVerified(String provider) {
    return '$provider authentication verified.';
  }

  @override
  String get settingsVerifyProviderDescription =>
      'FINISHLINE will contact this provider using the saved credential to check authentication. No objective or task content will be submitted, and no inference request will be made.';

  @override
  String get settingsVerifyCredential => 'Verify credential';

  @override
  String settingsRemoveProviderKey(String provider) {
    return 'Remove $provider key?';
  }

  @override
  String get settingsRemoveProviderDescription =>
      'The locally saved credential will be removed. Existing projects and tasks will not be affected.';

  @override
  String get settingsProviderRemoved => 'Provider credential removed.';

  @override
  String get settingsProviderOrderSaved => 'Provider order saved.';

  @override
  String get settingsEnterApiKey => 'Enter your API key.';

  @override
  String get settingsApiKey => 'API key';

  @override
  String settingsAddProviderKey(String provider) {
    return 'Add $provider key';
  }

  @override
  String settingsReplaceProviderKey(String provider) {
    return 'Replace $provider key';
  }

  @override
  String get settingsCredentialDescription =>
      'Saving a key does not contact the provider. The key will not be displayed again by this interface.';

  @override
  String get settingsSaving => 'Saving…';

  @override
  String get settingsSaveEncryptedKey => 'Save encrypted key';

  @override
  String get settingsProviderOrder => 'Provider order';

  @override
  String get settingsMoveUp => 'Move up';

  @override
  String get settingsMoveDown => 'Move down';

  @override
  String get settingsExcludeProvider => 'Exclude provider';

  @override
  String get settingsProviderOrderDescription =>
      'Removing a provider from this order does not delete its key. To keep FINISHLINE offline, simply decline evaluation requests or remove the saved credentials.';

  @override
  String get settingsRestoreProviderOrder => 'Restore default order';

  @override
  String get settingsSaveProviderOrder => 'Save provider order';

  @override
  String get settingsSecurityRecovery => 'Security and recovery';

  @override
  String get settingsSecurityRuntimeRequired =>
      'Connect the updated native runtime to access local security management.';

  @override
  String get settingsCheckingServices => 'Checking local services';

  @override
  String get settingsSecurityUnavailable => 'Security status unavailable';

  @override
  String get settingsLocalRuntimeConnected => 'Local runtime connected';

  @override
  String get settingsCredentialStorageAvailable =>
      'Provider credential storage available';

  @override
  String get settingsCredentialStorageUnavailable =>
      'Provider credential storage unavailable';

  @override
  String get settingsAutomaticBackupAvailable => 'Automatic backup available';

  @override
  String get settingsAutomaticBackupUnavailable =>
      'Automatic backup unavailable';

  @override
  String get settingsRecoveryPointsDescription =>
      'Local recovery points are managed by the native backup engine.';

  @override
  String get settingsCheckingBackup => 'Checking backup…';

  @override
  String get settingsCheckLocalBackup => 'Check local backup';

  @override
  String get settingsCheckBackupTitle => 'Check local backup?';

  @override
  String get settingsCheckBackupDescription =>
      'FINISHLINE will use its existing automatic backup policy. If a new recovery point is needed, it will create and verify one before applying the configured retention policy.';

  @override
  String get settingsCheckBackup => 'Check backup';

  @override
  String get settingsBackupCreated =>
      'A new verified local backup was created.';

  @override
  String get settingsBackupNotRequired => 'No new daily backup was required.';

  @override
  String get settingsPortableRecovery => 'Portable recovery';

  @override
  String get settingsPortableRecoveryDescription =>
      'Portable archive import and profile activation require a dedicated protected recovery flow. They are not yet available from this screen.';

  @override
  String get settingsBackupRecovery => 'Backup and recovery';

  @override
  String get settingsBackupDescription =>
      'Protect your work with portable encrypted backups. Recover into a separate profile without replacing the existing database.';

  @override
  String get settingsExportBackup => 'Export backup';

  @override
  String get settingsRestoreBackup => 'Restore backup';

  @override
  String get settingsManageProfiles => 'Manage profiles';

  @override
  String get settingsBackupDisconnected =>
      'Connect the local vault to create a backup. Recovery remains available when disconnected.';

  @override
  String get settingsNativeRuntime => 'Native runtime';

  @override
  String get settingsRuntimeOpening => 'Opening local workspace…';

  @override
  String get settingsRuntimeClosing => 'Closing local workspace safely…';

  @override
  String get settingsRuntimeDisconnected => 'Workspace disconnected';

  @override
  String get settingsRuntimeConnectDescription =>
      'Connect to your local FINISHLINE engine.';

  @override
  String get settingsConnectRuntime => 'Connect native runtime';

  @override
  String get settingsConnectionFailed => 'Connection failed';

  @override
  String get settingsWorkspaceOpenFailed =>
      'The local workspace could not be opened.';

  @override
  String get settingsRuntimeCleanup =>
      'Runtime cleanup must succeed before another connection can be attempted.';

  @override
  String get settingsRetryConnection => 'Retry connection';

  @override
  String get settingsResetConnection => 'Reset connection';

  @override
  String get settingsNativeRuntimeConnected => 'Native runtime connected';

  @override
  String get settingsProtocolVersion => 'Protocol version';

  @override
  String get settingsSupportedOperations => 'Supported operations';

  @override
  String get settingsConcurrencyLimit => 'Backend concurrency limit';

  @override
  String get settingsNativeOperations => 'Available native operations';

  @override
  String get settingsDisconnect => 'Disconnect';

  @override
  String get settingsOperationFailed => 'The operation could not be completed.';

  @override
  String get settingsInvalidInput =>
      'The submitted values are invalid. Review the fields and constraints.';

  @override
  String get settingsOperationConflict =>
      'The record changed. Reload and review the current state before trying again.';

  @override
  String get settingsOperationUnavailable =>
      'The current state does not allow this operation.';

  @override
  String get settingsRecordUnavailable =>
      'The record no longer exists or is unavailable.';

  @override
  String get settingsRuntimeUpdateRequired =>
      'Update the native FINISHLINE library to use this operation.';

  @override
  String get settingsConnectionChanged =>
      'The local connection changed. Reload before retrying.';

  @override
  String get settingsInvalidApiKey => 'Enter a valid API key.';

  @override
  String get diagnosticClosed => 'Closed';

  @override
  String get diagnosticNoOpenTasks => 'No open tasks';

  @override
  String get diagnosticElapsedOpen => 'Target passed with unfinished work';

  @override
  String get diagnosticUnknownAvailability => 'Availability unknown';

  @override
  String get diagnosticNoShortfall => 'No capacity shortfall detected';

  @override
  String get diagnosticShortfall => 'Estimated capacity shortfall';

  @override
  String get diagnosticReservation => 'Existing commitments may limit capacity';

  @override
  String get diagnosticBeforeStart => 'Before the planned start';

  @override
  String get diagnosticNoEligible => 'No verified task is eligible to start';

  @override
  String get diagnosticScheduled => 'Scheduled';

  @override
  String get diagnosticDependency => 'Blocked by a prerequisite';

  @override
  String get diagnosticMissingDuration => 'Missing duration estimate';

  @override
  String get diagnosticZeroDuration => 'No time block required';

  @override
  String get diagnosticNoCapacity => 'No continuous time available';

  @override
  String get diagnosticDeadline => 'Deadline prevents scheduling';

  @override
  String get diagnosticPredecessor => 'Prerequisite has not been scheduled';

  @override
  String get diagnosticExternal => 'External dependency is unverified';

  @override
  String get diagnosticTiming => 'Prerequisite timing is unverified';

  @override
  String get diagnosticExplicit => 'Time already reserved';

  @override
  String get diagnosticPreparation => 'Preparation is still required';

  @override
  String get diagnosticHorizon => 'Outside the planning window';

  @override
  String get diagnosticRemainingUnknown => 'Remaining effort is unknown';

  @override
  String get diagnosticTaskCompleted => 'Task completed';

  @override
  String get diagnosticTaskCancelled => 'Task cancelled';

  @override
  String get diagnosticTaskHeld => 'Task on hold';

  @override
  String get diagnosticTaskArchived => 'Task archived';

  @override
  String get diagnosticPriority => 'Stored task priority';

  @override
  String get diagnosticImportance => 'Importance';

  @override
  String get diagnosticUrgency => 'Urgency';

  @override
  String get diagnosticGoal => 'Goal contribution';

  @override
  String get diagnosticRisk => 'Delay risk';

  @override
  String get diagnosticSlack => 'Deadline flexibility';

  @override
  String get diagnosticEnergy => 'Energy suitability';

  @override
  String get diagnosticContext => 'Context suitability';

  @override
  String get diagnosticEnergyMismatch => 'Energy mismatch';

  @override
  String get diagnosticEnergyNeutral => 'Neutral energy fit';

  @override
  String get diagnosticEnergyMatch => 'Energy match';

  @override
  String get diagnosticContextSwitch => 'Context switch required';

  @override
  String get diagnosticContextNeutral => 'Neutral context fit';

  @override
  String get diagnosticContextContinues => 'Current context continues';

  @override
  String get diagnosticDeadlineShortfall =>
      'Insufficient time before the deadline';

  @override
  String get diagnosticNoSlack => 'No deadline flexibility';

  @override
  String get diagnosticWithinHour => 'Less than one hour of flexibility';

  @override
  String get diagnosticWithinFour => 'Within four hours of flexibility';

  @override
  String get diagnosticAboveFour => 'More than four hours of flexibility';

  @override
  String get diagnosticWithinRange => 'Within target range';

  @override
  String get diagnosticBelowRange => 'Below target range';

  @override
  String get diagnosticAboveRange => 'Above target range';

  @override
  String get diagnosticUntranslated =>
      'Additional diagnostic information is available in its original language.';

  @override
  String get diagnosticOriginal => 'View original evidence';

  @override
  String get diagnosticContinue =>
      'Verify current prerequisites, then continue this task.';

  @override
  String get diagnosticZeroReview =>
      'Review completion requirements; zero remaining effort is not automatic task completion.';

  @override
  String get diagnosticRecoverFocus =>
      'Recover the expired focus lease and review recorded effort before starting other work.';

  @override
  String get diagnosticActiveFocus =>
      'Review the active focus session; continue or close it based on actual progress.';

  @override
  String get diagnosticSwitchFocus =>
      'Resolve the existing active focus session before switching to this task.';

  @override
  String get diagnosticConfirmWork =>
      'Confirm estimates for untouched work and explicit remaining effort for started work.';

  @override
  String get diagnosticMilestones =>
      'Milestones have elapsed targets or a recorded missed status.';

  @override
  String get diagnosticMilestonesReview =>
      'Review milestone evidence and the related unfinished work.';

  @override
  String get diagnosticDeliverables =>
      'Deliverables have a recorded rejected status.';

  @override
  String get diagnosticDeliverablesReview =>
      'Inspect their acceptance criteria and determine the required corrective work.';

  @override
  String get diagnosticOutcomes =>
      'No tasks remain open, but project outcomes still need verification.';

  @override
  String get diagnosticOutcomesReview =>
      'Review milestone completion and deliverable acceptance before completing the project.';

  @override
  String get diagnosticTargetPassed =>
      'The project target elapsed while tasks remain open.';

  @override
  String get diagnosticTargetReview =>
      'Review the outstanding work and explicitly revise or close the project.';

  @override
  String get diagnosticCapacityExceeded =>
      'Known leaf estimates exceed all calendar-free time before the target, even before other projects compete for it.';

  @override
  String get diagnosticCapacityReview =>
      'Review estimates, scope, working availability or the target date.';

  @override
  String get diagnosticReserved =>
      'Known leaf estimates exceed unreserved time, but existing commitments may cover some work.';

  @override
  String get diagnosticReservedReview =>
      'Inspect commitment allocations before adding or moving work.';

  @override
  String get diagnosticParent =>
      'Open parent tasks may contain independent work; their estimates are excluded from the leaf total.';

  @override
  String get diagnosticParentReview =>
      'Clarify which work belongs to children and which belongs to the parent.';

  @override
  String get diagnosticExternalTiming =>
      'External or positive-lag prerequisites cannot be verified from the local dependency state alone.';

  @override
  String get diagnosticExternalReview =>
      'Verify the prerequisite states and elapsed lag before starting or finishing dependent work.';

  @override
  String get diagnosticNoLeaf =>
      'No open leaf is currently eligible under the verified start gates.';

  @override
  String get diagnosticNoLeafReview =>
      'Inspect blocked dependencies, held tasks or parent completion requirements.';

  @override
  String get diagnosticAvailability =>
      'No active availability rules are recorded.';

  @override
  String get diagnosticAvailabilityReview =>
      'Define working availability before judging calendar feasibility.';

  @override
  String get diagnosticCancelledDependency =>
      'A cancelled predecessor still blocks this task.';

  @override
  String get diagnosticCancelledReview =>
      'Review the dependency and revise it only after confirming the prerequisite is no longer required.';

  @override
  String get diagnosticFlexibleExpired =>
      'The recorded flexible adjustment boundary elapsed with this task still open.';

  @override
  String get diagnosticFlexibleReview =>
      'Review the remaining work and explicitly renegotiate the boundary if needed.';

  @override
  String get diagnosticHardCapacity =>
      'The task estimate exceeds all calendar-free time before its hard deadline.';

  @override
  String get diagnosticHardReview =>
      'Review scope, estimate and the deadline; inspect any prerequisite work.';

  @override
  String get diagnosticDueCommitments => 'Due commitments remain unresolved.';

  @override
  String get diagnosticDueReview =>
      'Inspect linked active focus; reconcile eligible expired commitments.';

  @override
  String get diagnosticSetbacks =>
      'Repeated missed or postponed commitments occurred in the lookback window after the latest accountability review.';

  @override
  String get diagnosticSetbacksReview =>
      'Review constraints and confirm remaining effort before making another commitment.';

  @override
  String get diagnosticObstacles =>
      'Multiple recent session reviews reported blocked work.';

  @override
  String get diagnosticObstaclesReview =>
      'Inspect recorded obstacles; verify whether they still apply.';

  @override
  String get diagnosticReviewGap =>
      'Recent ended sessions have no explicit review.';

  @override
  String get diagnosticReviewGapAction =>
      'Record confirmed effort, outcome and remaining work.';

  @override
  String get diagnosticCritical =>
      'The optimistic remaining dependency duration exceeds elapsed time before the target.';

  @override
  String get diagnosticCriticalReview =>
      'Review dependency order, durations and target feasibility.';

  @override
  String get diagnosticPortfolio =>
      'Portfolio includes non-archived planning, active and on-hold projects; selected by stored priority then UUID. Individual project detail can include closed projects.';

  @override
  String get diagnosticGlobalCounts =>
      'Task and capture counts are global, including tasks outside selected projects.';

  @override
  String get diagnosticWorkloadMethod =>
      'Workload sums known leaf-task estimates only. Open parent work, unverified remaining effort and missing estimates make the total incomplete.';

  @override
  String get diagnosticEffortMethod =>
      'Remaining effort comes from the latest trustworthy explicit focus review, or an untouched ready task\'s stored estimate. It is never inferred from elapsed time.';

  @override
  String get diagnosticGraphMethod =>
      'Graph eligibility verifies stored local dependency states, not all external requirements. External predecessors and positive lag timing remain unverified.';

  @override
  String get diagnosticDeadlineMethod =>
      'Deadline influence propagates backward through currently blocking local dependency chains. It is not an approved schedule.';

  @override
  String get diagnosticCapacityMethod =>
      'Calendar-free capacity is shared across projects; unreserved capacity also subtracts explicit commitments. Neither is a project allocation or a completion guarantee.';

  @override
  String get diagnosticCriticalMethod =>
      'Critical path is the optimistic dependency-only duration of remaining work, not a personal calendar forecast.';

  @override
  String get diagnosticIntervalMethod =>
      'Intervals use elapsed 24-hour lookback and horizon days; date-only deadlines end at next midnight in the project time zone.';

  @override
  String get diagnosticAdvisoryMethod =>
      'All recommendations are advisory. No AI models, automatic writes or invented productivity scores.';

  @override
  String get diagnosticMissingEstimate =>
      'This Task has no usable duration estimate.';

  @override
  String get diagnosticMissingEstimateReview =>
      'Enter a likely duration, or a minimum, likely, and maximum estimate.';

  @override
  String get diagnosticStartedUnknown =>
      'Work has started and the remaining effort is unknown.';

  @override
  String get diagnosticStartedReview =>
      'Review what is already complete and estimate the remaining work.';

  @override
  String get diagnosticPrerequisite =>
      'A prerequisite prevents this placement.';

  @override
  String get diagnosticPrerequisiteReview =>
      'Resolve the prerequisite or consider eligible work on another branch.';

  @override
  String get diagnosticNoWindow =>
      'No working window applies in this planning horizon.';

  @override
  String get diagnosticNoWindowReview =>
      'Choose a date covered by an availability rule, or review your working hours.';

  @override
  String get diagnosticBusyWindow =>
      'Calendar blocks occupy all working time in this horizon.';

  @override
  String get diagnosticBusyReview =>
      'Choose another working window or review the calendar commitments.';

  @override
  String get diagnosticAllocated =>
      'Earlier placements used all available working time.';

  @override
  String get diagnosticAllocatedReview =>
      'Review the allocation order or extend the planning horizon.';

  @override
  String get diagnosticPreviewDeadline =>
      'The earliest placement found under the current constraints finishes after the deadline.';

  @override
  String get diagnosticPreviewDeadlineReview =>
      'Look for earlier capacity, reduce scope, or review whether the deadline can move.';

  @override
  String get diagnosticPendingPreparation =>
      'Required preparation is still pending.';

  @override
  String get diagnosticPendingPreparationReview =>
      'Review the Task\'s requirements and complete or confirm the outstanding prerequisite.';

  @override
  String get diagnosticOutsideWindow =>
      'The earliest permitted point falls outside this horizon.';

  @override
  String get diagnosticOutsideWindowReview =>
      'Preview a horizon that includes the permitted time.';

  @override
  String get diagnosticExistingReservation =>
      'Explicit execution time is already reserved for this Task.';

  @override
  String get diagnosticExistingReservationReview =>
      'Review or postpone the existing commitment explicitly before allocating it again.';

  @override
  String get diagnosticUnverifiedTiming =>
      'The prerequisite timing needed for this placement is unverified.';

  @override
  String get diagnosticUnverifiedTimingReview =>
      'Verify the predecessor\'s actual timing before committing to a start.';

  @override
  String get evDashboard => 'Dashboard unavailable';

  @override
  String get evWhy => 'Why this task?';

  @override
  String get evOrder =>
      'First suggestion in portfolio order. Other projects may have higher priorities.';

  @override
  String get evRemaining => 'Remaining effort';

  @override
  String get evDependents => 'Directly blocked tasks';

  @override
  String get evInfluence => 'Deadline influence';

  @override
  String get evLease => 'Session lease expires';

  @override
  String get evRecent => 'Recent focus sessions';

  @override
  String get evNoHistory => 'No recent sessions returned.';

  @override
  String get evHistoryHint =>
      'Today’s total uses recorded focus time. Recent sessions can include earlier days.';

  @override
  String get evNoDue => 'No open tasks due in this window.';

  @override
  String get evWindow =>
      'Due today or in the next two days, excluding overdue tasks.';

  @override
  String get evStandalone => 'Standalone open tasks';

  @override
  String get evWorkHint =>
      'Archived tasks are excluded. A ready task may still have dependencies.';

  @override
  String get evElapsed => 'Awaiting resolution';

  @override
  String get evMissed => 'Recorded missed';

  @override
  String get evNoCommitments => 'No matching commitments.';

  @override
  String get evLimited => 'Only part of the available evidence is shown.';

  @override
  String get evPeriod =>
      'Upcoming commitments use the planning window. Missed commitments use the review period.';

  @override
  String get evFree => 'Free calendar time';

  @override
  String get evAvailable => 'Unreserved time';

  @override
  String get evUnconfigured =>
      'Set availability to estimate capacity. Available time is currently unknown.';

  @override
  String get evShared =>
      'Capacity is shared across projects and does not guarantee completion.';

  @override
  String get evThrough => 'Through';

  @override
  String get evOpen => 'Open';

  @override
  String get evEligible => 'Eligible to start';

  @override
  String get evStartBlocked => 'Start blocked';

  @override
  String get evFinishBlocked => 'Finish blocked';

  @override
  String get evTiming => 'Timing unverified';

  @override
  String get evLeaf => 'Known remaining subtask effort';

  @override
  String get evIncomplete => 'Workload incomplete';

  @override
  String get evUnknownEffort => 'Tasks without estimates';

  @override
  String get evContainers => 'Open parent tasks';

  @override
  String get evOverdueMilestones => 'Overdue milestones';

  @override
  String get evMissedMilestones => 'Missed milestones';

  @override
  String get evRejected => 'Rejected deliverables';

  @override
  String get evFindings => 'Review supporting findings';

  @override
  String get evPreview => 'Preview schedule';

  @override
  String get evNoGoals => 'No goals available.';

  @override
  String get evNoMetrics => 'No quantitative metrics configured.';

  @override
  String get evMethod => 'How these insights are calculated';

  @override
  String get evVersion => 'Rules version';

  @override
  String get evSnapshot =>
      'Commitments and goals are read separately from the dashboard snapshot.';

  @override
  String get evUnavailable => 'Evidence unavailable';

  @override
  String get evClose => 'Close inspector';

  @override
  String get evLikely => 'Likely estimate';

  @override
  String get evMin => 'Minimum estimate';

  @override
  String get evMax => 'Maximum estimate';

  @override
  String get evRevision => 'Task revision';

  @override
  String get evEstimateHint =>
      'Stored estimates can differ from remaining effort.';

  @override
  String get evProject => 'Project evidence';

  @override
  String get evGraph => 'Current graph revision';

  @override
  String get evOldGraph => 'Snapshot graph revision';

  @override
  String get evChanged =>
      'The project has changed. Refresh the dashboard to update its assessment.';

  @override
  String get evPending => 'Completion prerequisites are still pending.';

  @override
  String get evRanked => 'Eligible and ranked tasks';

  @override
  String get evRanking =>
      'The local engine ranks eligible tasks. Check external prerequisites separately.';

  @override
  String get evExcluded => 'Excluded tasks';

  @override
  String get evNone => 'No matching records.';

  @override
  String get evReadOnly => 'Read-only schedule preview';

  @override
  String get evPreviewHint =>
      'This preview uses device time. It does not change your plan or add focus limits or buffers.';

  @override
  String get evPlanned => 'Planned work';

  @override
  String get evScheduled => 'Scheduled tasks';

  @override
  String get evRemainingTime => 'Remaining capacity';

  @override
  String get evSuccess => 'Success criteria';

  @override
  String get evCurrent => 'Current';

  @override
  String get evTarget => 'Target';

  @override
  String get evRange => 'Target range';

  @override
  String get evConfigure => 'Configuration needed';

  @override
  String get evRule => 'Rule';

  @override
  String get evEstimate => 'Estimated time';

  @override
  String get evShort => 'Less than a minute';

  @override
  String get evAttention => 'Needs attention';

  @override
  String get evNeeded => 'Evidence needed';

  @override
  String get evHealthy => 'No detected risk';

  @override
  String get evOutside => 'Outside the capacity window';

  @override
  String get evPlanning => 'Planning';

  @override
  String get evRunning => 'Running';

  @override
  String get evPaused => 'Paused';

  @override
  String get evEnded => 'Ended';

  @override
  String get evInterrupted => 'Interrupted';

  @override
  String get evShown => 'Records shown';

  @override
  String get evOmitted => 'Omitted findings';

  @override
  String get evFocusTotal => 'Focus today';

  @override
  String get evSource => 'Original evidence';

  @override
  String get evEstimated =>
      'Confirm current remaining effort and prerequisites before scheduling this task.';

  @override
  String get evVerify => 'Verify current prerequisites, then start this task.';

  @override
  String get evLate => 'A hard task deadline elapsed with the task still open.';

  @override
  String get evReview =>
      'Review the task, actual remaining effort and blocking prerequisites.';

  @override
  String get evMissing =>
      'Open leaf tasks lack a trustworthy current estimate.';

  @override
  String get evConfirm =>
      'Confirm estimates for untouched tasks and explicit remaining effort for started work.';

  @override
  String get evAdvisory => 'Recommendations are advisory.';

  @override
  String get evSharedProjects => 'Capacity is shared across projects.';

  @override
  String get evUnknownRule => 'Unknown effort is not treated as zero.';

  @override
  String get evUnknownTask => 'One task has unknown remaining effort.';

  @override
  String get evReviewEstimate => 'Review the task estimate.';

  @override
  String get evRequirements => 'Verify the requirements before design begins.';

  @override
  String get workspacePickerEmptyCreateHint =>
      'Use the button above to create a new record.';

  @override
  String get taskEditorDetails => 'Task details';

  @override
  String get taskEditorSchedule => 'Schedule';

  @override
  String get taskEditorEffort => 'Effort';

  @override
  String get taskEditorAdvanced => 'Advanced options';

  @override
  String get taskEditorAdvancedDescription =>
      'Type, life area, milestone and parent task';

  @override
  String get taskEditorTitleHint => 'What needs to be done?';

  @override
  String get taskEditorNotesHint => 'Add notes, context or instructions';

  @override
  String get taskEditorType => 'Task type';

  @override
  String get taskEditorStandard => 'Task';

  @override
  String get taskEditorHabit => 'Habit';

  @override
  String get taskEditorEvent => 'Event';

  @override
  String get taskEditorPriority => 'Priority';

  @override
  String get taskEditorPriorityLowest => 'Lowest';

  @override
  String get taskEditorPriorityLow => 'Low';

  @override
  String get taskEditorPriorityNormal => 'Normal';

  @override
  String get taskEditorPriorityHigh => 'High';

  @override
  String get taskEditorPriorityHighest => 'Highest';

  @override
  String get taskEditorProjectHint =>
      'Choose a project or keep this task standalone.';

  @override
  String get taskEditorLifeArea => 'Life area';

  @override
  String get taskEditorMilestone => 'Milestone';

  @override
  String get taskEditorParent => 'Parent task';

  @override
  String get taskEditorMinimum => 'Minimum effort';

  @override
  String get taskEditorLikely => 'Likely effort';

  @override
  String get taskEditorMaximum => 'Maximum effort';

  @override
  String get taskEditorEffortRange => 'Add an effort range';

  @override
  String get taskEditorEffortHint =>
      'Enter the likely effort alone or provide all three estimates.';

  @override
  String get taskEditorDeadlineType => 'Deadline type';

  @override
  String get taskEditorHard => 'Hard deadline';

  @override
  String get taskEditorFlexible => 'Flexible deadline';

  @override
  String get taskEditorSpecificTime => 'Set a specific time';

  @override
  String get taskEditorDueAt => 'Due date and time';

  @override
  String get taskEditorFlexibleUntil => 'Flexible until';

  @override
  String get taskEditorClearDeadline => 'Clear deadline';

  @override
  String get taskEditorScheduledZone => 'Time zone for scheduled times';

  @override
  String get taskEditorSaving => 'Saving task…';

  @override
  String get taskEditorReview => 'Review the task';

  @override
  String get taskEditorNoNotes => 'No notes';

  @override
  String get taskEditorCriteria => 'Definition of done';

  @override
  String get taskEditorMore => 'More actions';

  @override
  String get taskEditorStatus => 'Status';

  @override
  String get taskEditorReopen => 'Reopen task';

  @override
  String get taskEditorCancelled => 'Cancelled';

  @override
  String get taskEditorArchived => 'Archived';

  @override
  String get taskEditorCompleteCriterion => 'Complete criterion';

  @override
  String get taskEditorReopenCriterion => 'Reopen criterion';

  @override
  String get taskEditorEvidence => 'Completion evidence';

  @override
  String get taskEditorInvalidEffort =>
      'Provide the likely effort alone or all three effort estimates.';

  @override
  String get taskEditorEffortOrder =>
      'Minimum effort must not exceed likely effort, and likely effort must not exceed maximum effort.';

  @override
  String get taskEditorInvalidPriority => 'Select a priority between 1 and 5.';

  @override
  String get taskEditorInvalidDeadline =>
      'Set a valid deadline or clear the deadline fields.';

  @override
  String get taskEditorInvalidBoundary =>
      'The flexible boundary cannot be earlier than the deadline.';

  @override
  String get taskEditorProjectRequired => 'Select a project first.';

  @override
  String get taskEditorProjectChanged =>
      'The project changed. Review the milestone and parent task.';

  @override
  String get taskEditorZoneLoading => 'Loading project time zone…';

  @override
  String get taskEditorZoneInherited => 'Inherited from project';

  @override
  String get taskEditorZoneDefault => 'Uses the application default.';

  @override
  String get taskEditorZoneManual => 'This form uses a selected time zone.';

  @override
  String get taskEditorZoneRetained =>
      'Entered times keep their previous time zone.';

  @override
  String get taskEditorZoneUnavailable =>
      'Select a time zone before saving scheduled times.';

  @override
  String get taskEditorUseProjectZone => 'Use project time zone';

  @override
  String get taskEditorUseDefaultZone => 'Use application default';

  @override
  String get taskEditorDiscardTitle => 'Discard changes?';

  @override
  String get taskEditorDiscardMessage =>
      'Your unsaved task changes will be lost.';

  @override
  String get taskEditorDiscard => 'Discard changes';

  @override
  String get taskEditorKeepEditing => 'Keep editing';

  @override
  String taskEditorSelectRelation(String name) {
    return 'Select $name';
  }

  @override
  String taskEditorChangeRelation(String name) {
    return 'Change $name';
  }

  @override
  String taskEditorClearRelation(String name) {
    return 'Clear $name';
  }

  @override
  String taskEditorCriteriaProgress(int done, int total) {
    return '$done of $total completed';
  }

  @override
  String get settingsIntro =>
      'Personalize how FINISHLINE looks and feels on this device.';

  @override
  String get settingsSections => 'Settings sections';

  @override
  String get settingsGlass => 'Glass transparency';

  @override
  String get settingsGlassHint =>
      'Use clear, fluid surfaces for key controls and navigation.';

  @override
  String get settingsMotionHint =>
      'Use subtle, purposeful motion across the interface.';

  @override
  String get settingsCompact => 'Compact density';

  @override
  String get settingsCompactHint =>
      'Show more in less space with a tighter layout.';

  @override
  String get settingsScale => 'Font scale';

  @override
  String get settingsScaleHint =>
      'Adjust text size relative to your device settings.';

  @override
  String settingsPercent(int value) {
    return '$value%';
  }

  @override
  String get settingsPalette => 'Color palette';

  @override
  String get settingsMore => 'More appearance options';

  @override
  String get settingsHelpSearch => 'How do I search my workspace?';

  @override
  String get settingsHelpSearchHint =>
      'Use the search icon in the header. On Windows, you can also press Ctrl+K.';

  @override
  String get settingsHelpBackup => 'Where can I manage backups?';

  @override
  String get settingsHelpBackupHint =>
      'Open Backup in Settings to review recovery options.';

  @override
  String get globalSearchHint => 'Search tasks, projects and notes';

  @override
  String get globalSearchTitle => 'Search your workspace';

  @override
  String get globalSearchDescription =>
      'Find tasks, projects, notes and decisions.';

  @override
  String get globalSearchNotes => 'Notes';

  @override
  String get globalSearchDecisions => 'Decisions';

  @override
  String get globalSearchAction => 'Action';

  @override
  String get globalSearchClear => 'Clear search';

  @override
  String get globalSearchClose => 'Close search';

  @override
  String get globalSearchNoResults => 'No matching results';

  @override
  String get globalSearchNoResultsDescription =>
      'Try another word or create a new task.';

  @override
  String get globalSearchUnavailable => 'Search is currently unavailable.';

  @override
  String get globalSearchFailed => 'Could not search your workspace.';

  @override
  String get globalSearchOpenFailed => 'This result could not be opened.';

  @override
  String get globalSearchShowMore => 'Show more results';

  @override
  String get globalSearchEnter => 'Enter';

  @override
  String get globalSearchShortcut => 'Ctrl K';

  @override
  String get globalSearchSearching => 'Searching';

  @override
  String get globalSearchNoProject => 'No project';

  @override
  String get globalSearchDue => 'Due';

  @override
  String get globalSearchActive => 'Active';

  @override
  String get globalSearchPreview => 'Preview';

  @override
  String get globalSearchInvalidQuery => 'Enter at least one letter or number.';

  @override
  String get globalSearchQueryTooLong =>
      'Search supports up to 200 characters.';

  @override
  String get globalSearchTaskCreated => 'Task created';

  @override
  String globalSearchResults(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count results',
      one: '1 result',
      zero: 'No results',
    );
    return '$_temp0';
  }

  @override
  String globalSearchTaskCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count tasks',
      one: '1 task',
      zero: 'No tasks',
    );
    return '$_temp0';
  }

  @override
  String globalSearchCreateTask(String title) {
    return 'Create task “$title”';
  }

  @override
  String globalSearchDueLabel(String date) {
    return 'Due $date';
  }

  @override
  String get planUnscheduled => 'Unscheduled';

  @override
  String planUnscheduledCount(String count) {
    return 'Unscheduled ($count)';
  }

  @override
  String planTaskCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count tasks',
      one: '1 task',
      zero: 'No tasks',
    );
    return '$_temp0';
  }

  @override
  String planMoreTasks(int count) {
    return '$count+ tasks';
  }

  @override
  String planWithoutEstimate(int count) {
    return '$count without estimates';
  }

  @override
  String get planNoUnscheduled => 'No unscheduled tasks this week.';

  @override
  String get planTasksUnavailable => 'Could not load tasks. Try again.';

  @override
  String get planCalendarUnavailable => 'Could not load your calendar.';

  @override
  String get planUnavailable => 'Unavailable';

  @override
  String get planCalendarOptions => 'Calendar options';

  @override
  String get planChooseDate => 'Choose date';

  @override
  String get planChooseTime => 'Choose time';

  @override
  String get planPreviousWeek => 'Previous week';

  @override
  String get planNextWeek => 'Next week';

  @override
  String get planPrevious => 'Previous';

  @override
  String get planNext => 'Next';

  @override
  String get planAddAppointment => 'Add appointment';

  @override
  String get planEditAppointment => 'Edit appointment';

  @override
  String get planRemoveAppointment => 'Remove appointment?';

  @override
  String get planAppointmentSaved => 'Appointment saved.';

  @override
  String get planAppointmentRemoved => 'Appointment removed.';

  @override
  String get planAppointment => 'Appointment';

  @override
  String get planProtectedTime => 'Protected time';

  @override
  String get planBreak => 'Break';

  @override
  String get planTitle => 'Title';

  @override
  String get planNotes => 'Notes';

  @override
  String get planType => 'Type';

  @override
  String get planStart => 'Start';

  @override
  String get planEnd => 'End';

  @override
  String get planDate => 'Date';

  @override
  String get planTime => 'Time';

  @override
  String get planRemove => 'Remove';

  @override
  String get planClear => 'Clear';

  @override
  String get planApply => 'Apply';

  @override
  String get planReason => 'Reason';

  @override
  String get planTimeZoneDescription => 'Show appointments in this time zone.';

  @override
  String planTimesShownIn(String zone) {
    return 'Times are shown in $zone.';
  }

  @override
  String get planScheduleTask => 'Schedule task';

  @override
  String get planScheduleDescription =>
      'Choose when you want to work on this task.';

  @override
  String get planAddToCalendar => 'Add to calendar';

  @override
  String get planTaskAdded => 'Task added to your calendar.';

  @override
  String get planTaskCompleted => 'Task completed.';

  @override
  String get planCompletionUnavailable => 'Task completion is unavailable.';

  @override
  String get planMove => 'Move';

  @override
  String get planMoveTask => 'Move task';

  @override
  String get planMoveDescription => 'Choose a new time and explain the change.';

  @override
  String get planTaskMoved => 'Task moved.';

  @override
  String get planRemoveFromCalendar => 'Remove from calendar?';

  @override
  String get planKeepTask => 'The task will remain in Tasks.';

  @override
  String get planRemovedFromCalendar => 'Removed from your calendar.';

  @override
  String get planOverlap => 'Another appointment overlaps this time.';

  @override
  String get planTools => 'Planning tools';

  @override
  String get planOpenTools => 'Open planning tools';

  @override
  String get planShowUnscheduled => 'Show unscheduled tasks';

  @override
  String get planRequired => 'Please fill this in.';

  @override
  String get planChooseBoth => 'Choose both a date and a time.';

  @override
  String get planInvalidTimeZone => 'Choose a supported time zone.';

  @override
  String get planInvalidTime => 'Choose a valid date and time.';

  @override
  String get planEndAfterStart => 'Choose an end time after the start time.';

  @override
  String get planEndDateAfterStart =>
      'Choose an end date on or after the start date.';

  @override
  String get planSaveFailed =>
      'Your changes could not be saved. Please try again.';

  @override
  String get planDatePattern => 'MMM d, yyyy';

  @override
  String get planDayPattern => 'EEE, MMM d, yyyy';

  @override
  String get planWeekdayPattern => 'EEE';

  @override
  String get planMonthPattern => 'MMM';

  @override
  String get planWeekHeaderPattern => 'EEE d';

  @override
  String get planWeekEndPattern => 'MMM d, yyyy';

  @override
  String get planWeekStartPattern => 'MMM d';

  @override
  String planDateRange(String start, String end) {
    return '$start – $end';
  }

  @override
  String planDurationGroup(int count, String duration) {
    return '$count × $duration';
  }

  @override
  String get overviewDueSoon => 'Due soon';

  @override
  String get overviewFocusTime => 'Focus time';

  @override
  String get overviewCompletedLabel => 'completed';

  @override
  String get overviewDueSoonLabel => 'due soon';

  @override
  String get overviewFocusLabel => 'focus';

  @override
  String get overviewNoPriorities => 'No open priorities';

  @override
  String get overviewNoProjects => 'No active projects';

  @override
  String get overviewNoSchedule => 'Nothing scheduled for today';

  @override
  String get overviewUnavailable => 'Dashboard unavailable';

  @override
  String get overviewLoadFailed => 'Your workspace data could not be loaded.';

  @override
  String get overviewPreviousEvidence => 'Showing previous evidence';

  @override
  String get overviewRefreshRequired =>
      'Refresh before acting on older recommendations.';

  @override
  String get overviewNoRecommendation => 'No verified next action';

  @override
  String get overviewNoRecommendationDescription =>
      'Review your tasks or project dependencies to find available work.';

  @override
  String get overviewReviewTask => 'Review task';

  @override
  String get overviewOpenFocus => 'Open focus';

  @override
  String get overviewOpenEvidence => 'Evidence and diagnostics';

  @override
  String get overviewTaskChanged =>
      'This task changed. Refresh and review it again.';

  @override
  String get overviewFocusFailed =>
      'Focus could not start. Review the current session in Focus.';

  @override
  String get overviewActionFailed =>
      'The operation could not be completed. Please retry.';

  @override
  String get overviewPartialTasks => 'Some task information is unavailable.';

  @override
  String get overviewPartialSchedule =>
      'Some schedule information is unavailable.';

  @override
  String get overviewCompleteTask => 'Complete task';

  @override
  String get overviewConfirmCompletion => 'Confirm completion';

  @override
  String get overviewCompleteWithExceptions => 'Confirm with exceptions';

  @override
  String get overviewExceptionReason => 'Explain the completion exception';

  @override
  String get overviewExceptionRequired => 'An explanation is required.';

  @override
  String get overviewCompletionUnavailable =>
      'Completion requirements have not been satisfied.';

  @override
  String get overviewUnavailableValue => '—';

  @override
  String get overviewDatePattern => 'EEEE, MMM d';

  @override
  String get overviewShortDatePattern => 'MMM d';

  @override
  String get overviewProjectEmpty => 'No tasks';

  @override
  String get overviewScheduledTask => 'Scheduled task';

  @override
  String overviewCompletionCount(int done, int total) {
    return '$done/$total';
  }

  @override
  String overviewCriteria(int done, int total) {
    return '$done of $total required criteria completed.';
  }

  @override
  String overviewCompactDuration(int hours, int minutes) {
    return '${hours}h ${minutes}m';
  }

  @override
  String overviewCompactMinutes(int minutes) {
    return '${minutes}m';
  }

  @override
  String overviewCompactHours(int hours) {
    return '${hours}h';
  }

  @override
  String get appName => 'FINISHLINE';

  @override
  String get overview => 'Overview';

  @override
  String get map => 'Map';

  @override
  String get tasks => 'Tasks';

  @override
  String get plan => 'Plan';

  @override
  String get focus => 'Focus';

  @override
  String get search => 'Search';

  @override
  String get settings => 'Settings';

  @override
  String get appearance => 'Appearance';

  @override
  String get preferences => 'Preferences';

  @override
  String get language => 'Language';

  @override
  String get followSystem => 'Follow system';

  @override
  String get english => 'English';

  @override
  String get simplifiedChinese => '简体中文';

  @override
  String get languageDescription =>
      'Choose the language used throughout FINISHLINE.';

  @override
  String get languageSaved => 'Language saved';

  @override
  String get languageSaving => 'Saving language…';

  @override
  String get languageReadFailed =>
      'Your saved language could not be loaded. The system language is being used.';

  @override
  String get languageWriteFailed =>
      'Language changed for this session but could not be saved.';

  @override
  String get languageStorageUnavailable => 'Language preferences unavailable';

  @override
  String get retrySave => 'Save again';

  @override
  String get theme => 'Theme';

  @override
  String get champagneGold => 'Champagne Gold';

  @override
  String get sunriseCoral => 'Sunrise Coral';

  @override
  String get light => 'Light';

  @override
  String get dark => 'Dark';

  @override
  String get system => 'System';

  @override
  String get motion => 'Motion';

  @override
  String get reduced => 'Reduced';

  @override
  String get off => 'Off';

  @override
  String get ambientReflections => 'Ambient reflections';

  @override
  String get ambientReflectionsDescription =>
      'Subtle moving light when the workspace is active.';

  @override
  String get reduceTransparency => 'Reduce transparency';

  @override
  String get reduceTransparencyDescription =>
      'Use more opaque surfaces for improved readability.';

  @override
  String get restoreDefaultAppearance => 'Restore default appearance';

  @override
  String get savingAppearance => 'Saving appearance…';

  @override
  String get appearanceSaved => 'Appearance saved';

  @override
  String get appearanceReadFailed =>
      'Saved appearance could not be loaded. The default appearance is being used.';

  @override
  String get appearanceWriteFailed =>
      'Appearance changed for this session, but could not be saved.';

  @override
  String get appearanceStorageUnavailable => 'Appearance storage unavailable';

  @override
  String get saveCurrentAppearance => 'Save current appearance';

  @override
  String get planningNotifications => 'Planning & notifications';

  @override
  String get aiProviders => 'AI providers';

  @override
  String get backupSecurity => 'Backup & security';

  @override
  String get runtime => 'Runtime';

  @override
  String get workspace => 'Workspace';

  @override
  String get notifications => 'Notifications';

  @override
  String get intelligence => 'Intelligence';

  @override
  String get security => 'Security';

  @override
  String get backup => 'Backup';

  @override
  String get help => 'Help';

  @override
  String get searchWorkspace => 'Search workspace';

  @override
  String get searchUnavailable => 'Search is not connected to this screen yet.';

  @override
  String get searchHint => 'Search projects, tasks and notes';

  @override
  String get refreshOverview => 'Refresh Today';

  @override
  String get refresh => 'Refresh';

  @override
  String get retry => 'Retry';

  @override
  String get cancel => 'Cancel';

  @override
  String get save => 'Save';

  @override
  String get deleteAction => 'Delete';

  @override
  String get edit => 'Edit';

  @override
  String get close => 'Close';

  @override
  String get confirm => 'Confirm';

  @override
  String get back => 'Back';

  @override
  String get add => 'Add';

  @override
  String get create => 'Create';

  @override
  String get select => 'Select';

  @override
  String get clearSelection => 'Clear selection';

  @override
  String get loading => 'Loading…';

  @override
  String get nextAction => 'Next action';

  @override
  String get nextSuggestedAction => 'Next suggested action';

  @override
  String get workspaceReady => 'Your workspace is ready';

  @override
  String get workspaceReadyDescription =>
      'Create or capture work to receive local recommendations.';

  @override
  String get commitments => 'Commitments';

  @override
  String get projectHealth => 'Project health';

  @override
  String get workload => 'Your workload';

  @override
  String get capacityAvailability => 'Capacity and availability';

  @override
  String get goalsProgress => 'Goals and progress';

  @override
  String get evidenceDiagnostics => 'Evidence and diagnostics';

  @override
  String get currentFocus => 'Current focus';

  @override
  String get startFocus => 'Start focus';

  @override
  String get pauseFocus => 'Pause';

  @override
  String get resumeFocus => 'Resume';

  @override
  String get endFocus => 'End focus';

  @override
  String get priorities => 'Priorities';

  @override
  String get projects => 'Projects';

  @override
  String get project => 'Project';

  @override
  String get todaySchedule => 'Today\'s schedule';

  @override
  String get newTask => 'New task';

  @override
  String get createTask => 'Create task';

  @override
  String get createProject => 'Create project';

  @override
  String get editTask => 'Edit task';

  @override
  String get taskDetails => 'Task details';

  @override
  String get allTasks => 'All tasks';

  @override
  String get criticalPath => 'Critical path';

  @override
  String get inbox => 'Inbox';

  @override
  String get ready => 'Ready';

  @override
  String get inProgress => 'In progress';

  @override
  String get onHold => 'On hold';

  @override
  String get completed => 'Completed';

  @override
  String get blocked => 'Blocked';

  @override
  String get atRisk => 'At risk';

  @override
  String get overdue => 'Overdue';

  @override
  String get upcoming => 'Upcoming';

  @override
  String get today => 'Today';

  @override
  String get tomorrow => 'Tomorrow';

  @override
  String get calendar => 'Calendar';

  @override
  String get schedule => 'Schedule';

  @override
  String get history => 'History';

  @override
  String get day => 'Day';

  @override
  String get week => 'Week';

  @override
  String get timeZone => 'Time zone';

  @override
  String get dueDate => 'Due date';

  @override
  String get startDate => 'Start date';

  @override
  String get targetDate => 'Target date';

  @override
  String get unknown => 'Unknown';

  @override
  String get notSet => 'Not set';

  @override
  String completedTasks(int completed, int total) {
    return '$completed of $total completed';
  }

  @override
  String remainingTasks(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count tasks remaining',
      one: '1 task remaining',
      zero: 'No tasks remaining',
    );
    return '$_temp0';
  }

  @override
  String minutes(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count minutes',
      one: '1 minute',
    );
    return '$_temp0';
  }

  @override
  String hours(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count hours',
      one: '1 hour',
    );
    return '$_temp0';
  }

  @override
  String shortMinutes(int count) {
    return '$count min';
  }

  @override
  String shortHours(int count) {
    return '$count h';
  }

  @override
  String hoursAndMinutes(int hours, int minutes) {
    return '$hours h $minutes min';
  }

  @override
  String updatedAt(String value) {
    return 'Updated $value';
  }

  @override
  String evidenceUpdated(String value) {
    return 'Evidence updated $value';
  }

  @override
  String taskProgress(int value) {
    return '$value% complete';
  }

  @override
  String get deepBack => 'Back';

  @override
  String deepCreateRecord(String v0) {
    return 'Create $v0';
  }

  @override
  String deepEditRecord(String v0) {
    return 'Edit $v0';
  }

  @override
  String get deepChangeStatus => 'Change status';

  @override
  String get deepStatus => 'Status';

  @override
  String deepAttachRecord(String v0) {
    return 'Attach $v0';
  }

  @override
  String get deepAttachTag => 'Attach tag';

  @override
  String deepRemoveFromTask(String v0) {
    return 'Remove $v0 from this task?';
  }

  @override
  String get deepRemoveTag => 'Remove tag';

  @override
  String get deepEdit => 'Edit';

  @override
  String get deepArchive => 'Archive';

  @override
  String get deepArchiveThisRecord => 'Archive this record?';

  @override
  String get deepRestore => 'Restore';

  @override
  String get deepRestoreThisRecord => 'Restore this record?';

  @override
  String get deepTasks => 'Tasks';

  @override
  String get deepMilestones => 'Milestones';

  @override
  String get deepDeliverables => 'Deliverables';

  @override
  String get deepGoals => 'Goals';

  @override
  String get deepMetrics => 'Metrics';

  @override
  String get deepRecordMeasurement => 'Record measurement';

  @override
  String get deepMeasuredValue => 'Measured value';

  @override
  String get deepSaveMeasurement => 'Save measurement';

  @override
  String get deepSubtasks => 'Subtasks';

  @override
  String get deepDependencies => 'Dependencies';

  @override
  String get deepDefinitionOfDone => 'Definition of done';

  @override
  String get deepTags => 'Tags';

  @override
  String get deepRecurrence => 'Recurrence';

  @override
  String get deepReviewCompletion => 'Review completion';

  @override
  String get deepCompleteCriterion => 'Complete criterion';

  @override
  String get deepCompletionEvidence => 'Completion evidence';

  @override
  String get deepWaiveCriterion => 'Waive criterion';

  @override
  String get deepReasonForWaiver => 'Reason for waiver';

  @override
  String get deepReopenCriterion => 'Reopen criterion';

  @override
  String get deepReopenThisCriterion => 'Reopen this criterion?';

  @override
  String get deepRemoveDependency => 'Remove dependency';

  @override
  String get deepRemoveThisDependency => 'Remove this dependency?';

  @override
  String get deepPause => 'Pause';

  @override
  String get deepPauseRecurringTasks => 'Pause recurring tasks?';

  @override
  String get deepResume => 'Resume';

  @override
  String get deepResumeRecurringTasks => 'Resume recurring tasks?';

  @override
  String get deepStopSeries => 'Stop series';

  @override
  String get deepStopThisRecurrenceSeries => 'Stop this recurrence series?';

  @override
  String get deepMarkProcessed => 'Mark processed';

  @override
  String get deepMarkThisCaptureProcessedWithoutCreating =>
      'Mark this capture processed without creating a project?';

  @override
  String deepBackToRecords(String v0) {
    return 'Back to $v0';
  }

  @override
  String get deepStandaloneNoProjectMap => 'Standalone · No project map';

  @override
  String deepCurrentMeasurementWithUnit(String v0, String v1) {
    return 'Current: $v0 $v1';
  }

  @override
  String deepProgressPercent(String v0) {
    return 'Progress: $v0%';
  }

  @override
  String deepCaptureTimestamp(String v0) {
    return 'Captured: $v0';
  }

  @override
  String deepCaptureSource(String v0) {
    return 'Source: $v0';
  }

  @override
  String get deepMoreActions => 'More actions';

  @override
  String get deepNativeOperationUnavailable => 'Native operation unavailable';

  @override
  String get deepInstallTheUpdatedFINISHLINENativeLibrary =>
      'Install the updated FINISHLINE native library.';

  @override
  String get deepRefresh => 'Refresh';

  @override
  String get deepCaptureIdea => 'Capture idea';

  @override
  String get deepAllTasks => 'All tasks';

  @override
  String get deepReady => 'Ready';

  @override
  String get deepInProgress => 'In progress';

  @override
  String get deepOnHold => 'On hold';

  @override
  String get deepCompleted => 'Completed';

  @override
  String get deepCancelled => 'Cancelled';

  @override
  String get deepIncludeArchived => 'Include archived';

  @override
  String get deepLoadingLocalRecords => 'Loading local records';

  @override
  String get deepUnableToLoadRecords => 'Unable to load records';

  @override
  String get deepRetry => 'Retry';

  @override
  String get deepNothingHereYet => 'Nothing here yet';

  @override
  String get deepCreateARecordToBegin => 'Create a record to begin.';

  @override
  String get deepArchived => 'Archived';

  @override
  String get deepPreviousPage => 'Previous page';

  @override
  String deepPageNumber(String v0) {
    return 'Page $v0';
  }

  @override
  String get deepNextPage => 'Next page';

  @override
  String get deepAnExplanationIsRequired => 'An explanation is required.';

  @override
  String get deepReviewingCompletionCriteria => 'Reviewing completion criteria';

  @override
  String get deepCompletionReviewUnavailable => 'Completion review unavailable';

  @override
  String deepCompleteTaskPrompt(String v0) {
    return 'Complete $v0?';
  }

  @override
  String deepCompletionProgress(String v0, String v1) {
    return '$v0 of $v1 required criteria completed.';
  }

  @override
  String get deepExplainTheCompletionException =>
      'Explain the completion exception';

  @override
  String get deepCompletionRejected => 'Completion rejected';

  @override
  String get deepSavingCompletion => 'Saving completion';

  @override
  String get deepConfirmCompletion => 'Confirm completion';

  @override
  String get deepConfirmWithExceptions => 'Confirm with exceptions';

  @override
  String get deepCancel => 'Cancel';

  @override
  String get deepSave => 'Save';

  @override
  String deepFieldRequired(String v0) {
    return '$v0 is required.';
  }

  @override
  String get deepEnterAWholeNumber => 'Enter a whole number.';

  @override
  String get deepEnterAFiniteNumber => 'Enter a finite number.';

  @override
  String get deepWeekdaysMustBeNumbersFrom0 =>
      'Weekdays must be numbers from 0 to 6.';

  @override
  String get deepEachWeekdayMayBeSelectedOnly =>
      'Each weekday may be selected only once.';

  @override
  String deepRelationAction(String v0, String v1) {
    return '$v0 $v1';
  }

  @override
  String deepChangeRelation(String v0) {
    return 'Change $v0';
  }

  @override
  String get deepAnalyzeCaptureLocally => 'Analyze capture locally';

  @override
  String get deepTimeZone => 'Time zone';

  @override
  String get deepExplicitIANATimeZone => 'Explicit IANA time zone';

  @override
  String get deepAnalyze => 'Analyze';

  @override
  String get deepReviewProjectObjective => 'Review project objective';

  @override
  String get deepProjectStructure => 'Project structure';

  @override
  String get deepScope => 'Scope';

  @override
  String get deepCurrentProgress => 'Current progress';

  @override
  String get deepConstraints => 'Constraints';

  @override
  String get deepTargetDate => 'Target date';

  @override
  String get deepCustomOutlineTasks => 'Custom outline tasks';

  @override
  String get deepForANewCustomOutlineEnter =>
      'For a new custom outline, enter one task per line.';

  @override
  String get deepMaximumFocusBlockMinutes => 'Maximum focus block (minutes)';

  @override
  String get deepPreparationBufferMinutes => 'Preparation buffer (minutes)';

  @override
  String get deepRecoveryBreakMinutes => 'Recovery break (minutes)';

  @override
  String get deepGenerateReviewedPreview => 'Generate reviewed preview';

  @override
  String get deepEnterAtLeastOneTaskFor =>
      'Enter at least one task for the custom outline.';

  @override
  String get deepReviewClarificationAnswers => 'Review clarification answers';

  @override
  String deepExpectedValue(String v0) {
    return 'Expected $v0';
  }

  @override
  String get deepReviewAnswers => 'Review answers';

  @override
  String deepEstimateTask(String v0) {
    return 'Estimate $v0';
  }

  @override
  String get deepOptimisticMinutes => 'Optimistic (minutes)';

  @override
  String get deepLikelyMinutes => 'Likely (minutes)';

  @override
  String get deepPessimisticMinutes => 'Pessimistic (minutes)';

  @override
  String get deepLifeArea => 'Life area';

  @override
  String get deepReviewEstimate => 'Review estimate';

  @override
  String get deepADurationRangeRequiresAllThree =>
      'A duration range requires all three estimates.';

  @override
  String get deepEditReviewedProjectOutline => 'Edit reviewed project outline';

  @override
  String deepKeepTask(String v0) {
    return 'Keep $v0';
  }

  @override
  String get deepTitle => 'Title';

  @override
  String get deepDescription => 'Description';

  @override
  String get deepAdditionalTasks => 'Additional tasks';

  @override
  String get deepOneTaskPerLineRemovedTasks =>
      'One task per line. Removed tasks lose their reviewed edges.';

  @override
  String get deepReviewEditedOutline => 'Review edited outline';

  @override
  String get deepAddDependency => 'Add dependency';

  @override
  String get deepEditDependency => 'Edit dependency';

  @override
  String get deepPredecessor => 'Predecessor';

  @override
  String get deepSuccessor => 'Successor';

  @override
  String get deepRelationship => 'Relationship';

  @override
  String get deepLagMinutes => 'Lag (minutes)';

  @override
  String get deepReason => 'Reason';

  @override
  String get deepReviewDependencies => 'Review dependencies';

  @override
  String get deepRemoveDependencyFromTheProposal =>
      'Remove dependency from the proposal?';

  @override
  String get deepReviewRemoval => 'Review removal';

  @override
  String get deepApproveCreationOfTheReviewedProject =>
      'Approve creation of the reviewed project?';

  @override
  String get deepApproveAndCreateProject => 'Approve and create project';

  @override
  String get deepInterpretation => 'Interpretation';

  @override
  String deepCaptureType(String v0) {
    return 'Type: $v0';
  }

  @override
  String deepCaptureConfidence(String v0) {
    return 'Confidence: $v0';
  }

  @override
  String deepCaptureReason(String v0) {
    return 'Reason: $v0';
  }

  @override
  String deepSuggestedTitleLabel(String v0) {
    return 'Suggested title: $v0';
  }

  @override
  String deepExtractedDeadline(String v0) {
    return 'Extracted deadline: $v0';
  }

  @override
  String deepExtractedEffort(String v0) {
    return 'Extracted effort: $v0 minutes';
  }

  @override
  String get deepSimilarRecords => 'Similar records';

  @override
  String get deepNoSimilarRecordsReturned => 'No similar records returned.';

  @override
  String get deepDuplicateSearchWasNotCompleted =>
      'Duplicate search was not completed.';

  @override
  String deepCapacityAssessment(String v0) {
    return 'Capacity assessment: $v0';
  }

  @override
  String get deepReviewProject => 'Review project';

  @override
  String get deepEditObjective => 'Edit objective';

  @override
  String get deepClarification => 'Clarification';

  @override
  String get deepRequiredBeforeApproval => 'Required before approval';

  @override
  String deepEffortRange(String v0, String v1, String v2) {
    return '$v0–$v1 minutes ($v2 likely)';
  }

  @override
  String deepMinutesLabel(String v0) {
    return '$v0 minutes';
  }

  @override
  String get deepEstimateNotSupplied => 'Estimate not supplied';

  @override
  String get deepReviewTaskEstimate => 'Review task estimate';

  @override
  String get deepReviewedProposal => 'Reviewed proposal';

  @override
  String get deepPreviewOnlyNoProjectHasBeen =>
      'Preview only. No project has been created.';

  @override
  String get deepClarifyInputs => 'Clarify inputs';

  @override
  String get deepEditOutline => 'Edit outline';

  @override
  String get deepTasksAndEstimates => 'Tasks and estimates';

  @override
  String deepKnownWorkload(String v0) {
    return 'Known workload: $v0 minutes';
  }

  @override
  String deepDependencyCriticalPath(String v0) {
    return 'Dependency-only critical path: $v0 minutes';
  }

  @override
  String deepMissingEstimateCount(String v0) {
    return 'Tasks without estimates: $v0';
  }

  @override
  String deepCapacityLabel(String v0) {
    return 'Capacity: $v0';
  }

  @override
  String deepScheduleAssessment(String v0) {
    return 'Schedule assessment: $v0';
  }

  @override
  String deepPlacedCount(String v0) {
    return 'Placed tasks: $v0';
  }

  @override
  String deepUnplacedCount(String v0) {
    return 'Unplaced tasks: $v0';
  }

  @override
  String get deepApproveReviewedProject => 'Approve reviewed project';

  @override
  String get deepNativeCompilerUnavailable => 'Native compiler unavailable';

  @override
  String get deepInstallTheCurrentFINISHLINENativeLibrary =>
      'Install the current FINISHLINE native library.';

  @override
  String get deepIdeaCompiler => 'Idea compiler';

  @override
  String get deepAnalyzeCapture => 'Analyze capture';

  @override
  String get deepAnalyzeAgain => 'Analyze again';

  @override
  String deepNativeOperationCouldNotBeCompleted(String v0) {
    return 'Native operation could not be completed or verified. Refresh before retrying. $v0';
  }

  @override
  String get deepTheProjectTimeZoneIsInvalid =>
      'The project time zone is invalid. Select a valid time zone in the project settings.';

  @override
  String get deepPlanningTimeZone => 'Planning time zone';

  @override
  String get deepUseAnExplicitIANATimeZone =>
      'Use an explicit IANA time zone. Calendar boundaries and availability will be calculated in the Go runtime.';

  @override
  String get deepChangeTimeZone => 'Change time zone';

  @override
  String get deepAddWorkingHours => 'Add working hours';

  @override
  String get deepEditWorkingHours => 'Edit working hours';

  @override
  String get deepThisRecurringRuleAffectsNativePlanning =>
      'This recurring rule affects native planning capacity. Existing commitments will not be moved.';

  @override
  String get deepSaveWorkingHours => 'Save working hours';

  @override
  String get deepWeekday => 'Weekday';

  @override
  String get deepStartTime => 'Start time';

  @override
  String get deepEndTime => 'End time';

  @override
  String get deepEffectiveFrom => 'Effective from';

  @override
  String get deepEffectiveUntil => 'Effective until';

  @override
  String get deepYYYYMMDDOrEmpty => 'YYYY-MM-DD or empty';

  @override
  String get deepWorkingHoursSaved => 'Working hours saved.';

  @override
  String get deepArchiveWorkingHours => 'Archive working hours?';

  @override
  String get deepThisRuleWillNoLongerContribute =>
      'This rule will no longer contribute to future planning capacity. Existing commitments remain unchanged.';

  @override
  String get deepArchiveRule => 'Archive rule';

  @override
  String get deepWorkingHoursArchived => 'Working hours archived.';

  @override
  String get deepAddCalendarBlock => 'Add calendar block';

  @override
  String get deepEditCalendarBlock => 'Edit calendar block';

  @override
  String get deepTimesUseTheDisplayedTimeZone =>
      'Times use the displayed time zone. Enter YYYY-MM-DD HH:mm, or RFC3339 with an explicit offset. Existing commitments will not automatically move.';

  @override
  String get deepSaveCalendarBlock => 'Save calendar block';

  @override
  String get deepType => 'Type';

  @override
  String get deepStart => 'Start';

  @override
  String get deepEnd => 'End';

  @override
  String get deepCalendarBlockSaved => 'Calendar block saved.';

  @override
  String get deepArchiveCalendarBlock => 'Archive calendar block?';

  @override
  String deepRemoveBlockMessage(String v0) {
    return '\"$v0\" will be removed from the active calendar. Existing task commitments will not change.';
  }

  @override
  String get deepArchiveBlock => 'Archive block';

  @override
  String get deepCalendarBlockArchived => 'Calendar block archived.';

  @override
  String get deepResolveCommitment => 'Resolve commitment';

  @override
  String deepResolveCommitmentMessage(String v0, String v1) {
    return '$v0\n$v1\n\nThis changes the commitment record, not the task completion status.';
  }

  @override
  String get deepConfirmResolution => 'Confirm resolution';

  @override
  String get deepOutcome => 'Outcome';

  @override
  String get deepMissed => 'Missed';

  @override
  String get deepFulfilled => 'Fulfilled';

  @override
  String get deepCommitmentResolutionRecorded =>
      'Commitment resolution recorded.';

  @override
  String get deepPostponeCommitment => 'Postpone commitment';

  @override
  String deepPostponeMessage(String v0) {
    return 'Current reservation:\n$v0\n\nEnter the explicitly selected new time using RFC3339 with its UTC offset. This is a manual scheduling decision, not an automatically generated plan.';
  }

  @override
  String get deepConfirmPostponement => 'Confirm postponement';

  @override
  String get deepNewStart => 'New start';

  @override
  String get deepNewEnd => 'New end';

  @override
  String get deepReasonForPostponement => 'Reason for postponement';

  @override
  String get deepEnterValidRFC3339TimestampsWithExplicit =>
      'Enter valid RFC3339 timestamps with explicit offsets.';

  @override
  String get deepCommitmentPostponedPreviousReservationPreservedIn =>
      'Commitment postponed. Previous reservation preserved in history.';

  @override
  String get deepEarliestStart => 'Earliest start';

  @override
  String get deepYYYYMMDDHHMmOr => 'YYYY-MM-DD HH:mm or empty';

  @override
  String get deepMaximumFocusMinutes => 'Maximum focus minutes';

  @override
  String get deepPreparationMinutes => 'Preparation minutes';

  @override
  String get deepRecoveryMinutes => 'Recovery minutes';

  @override
  String get deepGenerateSchedulePreview => 'Generate schedule preview';

  @override
  String get deepZeroDisablesEachFocusPreferenceAn =>
      'Zero disables each focus preference. An empty start uses the selected day or approximately 15 minutes from now. This saves a historical preview only; it does not create commitments.';

  @override
  String get deepGenerateAndSavePreview => 'Generate and save preview';

  @override
  String get deepSchedulePreviewSavedNoCommitmentsChanged =>
      'Schedule preview saved. No commitments changed.';

  @override
  String get deepConfirmTaskCommitment => 'Confirm task commitment';

  @override
  String deepConfirmReservationMessage(String v0, String v1, String v2) {
    return '$v0\n$v1\n\nReserve this work interval from schedule version $v2. Preparation and recovery intervals remain planning guidance, not separate bookings. The native engine will revalidate the saved slot.';
  }

  @override
  String get deepConfirmCommitment => 'Confirm commitment';

  @override
  String get deepTaskCommitmentConfirmed => 'Task commitment confirmed.';

  @override
  String get deepReviewMissedWork => 'Review missed work';

  @override
  String deepReviewMissedMessage(String v0) {
    return '$v0\n\nConfirm that the historical allocation has ended and unfinished work remains. Enter the remaining effort yourself. The system will not infer it from elapsed time.';
  }

  @override
  String get deepGenerateAlternatives => 'Generate alternatives';

  @override
  String get deepConfirmedRemainingMinutes => 'Confirmed remaining minutes';

  @override
  String get deepAPositiveRemainingEffortIsRequired =>
      'A positive remaining effort is required.';

  @override
  String get deepAlternativesSavedForReviewNoWork =>
      'Alternatives saved for review. No work moved.';

  @override
  String get deepApproveAlternativeSchedule => 'Approve alternative schedule';

  @override
  String deepApproveAlternativeMessage(String v0, String v1, String v2) {
    return 'Strategy: $v0\nBaseline: $v1\n\n${v2}Approval creates an accepted schedule version. Existing calendar appointments and task commitments are not moved.';
  }

  @override
  String get deepApproveReviewedAlternative => 'Approve reviewed alternative';

  @override
  String get deepReasonForSelectingThisAlternative =>
      'Reason for selecting this alternative';

  @override
  String get deepAcceptIncompleteSchedule => 'Accept incomplete schedule';

  @override
  String get deepNo => 'No';

  @override
  String get deepYesAcknowledgeUnscheduledWork =>
      'Yes, acknowledge unscheduled work';

  @override
  String get deepIncompleteWorkMustBeExplicitlyAcknowledged =>
      'Incomplete work must be explicitly acknowledged.';

  @override
  String deepScheduleApproved(String v0) {
    return 'Schedule version $v0 approved. No existing commitments were moved.';
  }

  @override
  String deepVersionNumber(String v0) {
    return 'Version $v0';
  }

  @override
  String get deepCompareScheduleVersions => 'Compare schedule versions';

  @override
  String get deepCompareExactHistoricalAllocationsWithoutChanging =>
      'Compare exact historical allocations without changing the current schedule.';

  @override
  String get deepCompare => 'Compare';

  @override
  String get deepBaseline => 'Baseline';

  @override
  String get deepTarget => 'Target';

  @override
  String get deepCalendarUnavailable => 'Calendar unavailable';

  @override
  String get deepRefreshToLoadTheNativeCalendar =>
      'Refresh to load the native calendar.';

  @override
  String get deepAddBlock => 'Add block';

  @override
  String get deepNoActiveReservations => 'No active reservations';

  @override
  String get deepNoCalendarBlocksOrActiveTask =>
      'No calendar blocks or active task commitments were found for this date.';

  @override
  String get deepAvailability => 'Availability';

  @override
  String get deepNoRecurringWorkingHoursConfigured =>
      'No recurring working hours configured.';

  @override
  String get deepReschedulingReview => 'Rescheduling review';

  @override
  String get deepPreviouslyApproved => 'Previously approved';

  @override
  String get deepSavedProposal => 'Saved proposal';

  @override
  String get deepRemainingWork => 'Remaining work';

  @override
  String get deepAffectedTasks => 'Affected tasks';

  @override
  String deepMissedAllocation(String v0) {
    return 'Missed allocation: $v0';
  }

  @override
  String get deepTheDependencyGraphHasChangedSince =>
      'The dependency graph has changed since the baseline.';

  @override
  String get deepHistoricalDeadlineCannotBeMet =>
      'Historical deadline cannot be met';

  @override
  String get deepRemainingWorkExceedsHistoricalCapacity =>
      'Remaining work exceeds historical capacity';

  @override
  String deepMissingRiskCount(String v0) {
    return 'Deadline risk is incomplete. $v0 remaining estimates are missing.';
  }

  @override
  String deepRiskSummary(String v0, String v1, String v2) {
    return '$v0: $v1$v2';
  }

  @override
  String get deepDependencyOnlyDeadlineMarginsAreOptimistic =>
      'Dependency-only deadline margins are optimistic scenarios, not calendar completion guarantees.';

  @override
  String get deepCompareAlternatives => 'Compare alternatives';

  @override
  String get deepSelectAnAlternativeToInspectIts =>
      'Select an alternative to inspect its changes.';

  @override
  String get deepKnownRemaining => 'Known remaining';

  @override
  String get deepUnallocatedWork => 'Unallocated work';

  @override
  String get deepUnknownEstimates => 'Unknown estimates';

  @override
  String get deepIncompleteAlternative => 'Incomplete alternative';

  @override
  String get deepApproveAlternative => 'Approve alternative';

  @override
  String get deepCloseReviewWithoutApproval => 'Close review without approval';

  @override
  String get deepReviewClosedNoApprovalOrCommitment =>
      'Review closed. No approval or commitment change.';

  @override
  String get deepSelectAProject => 'Select a project';

  @override
  String get deepChooseAProjectInTheProject =>
      'Choose a project in the Project Map, then open Planning to generate its schedule.';

  @override
  String get deepProjectPlanning => 'Project planning';

  @override
  String get deepProposalsDoNotReserveTimeConfirm =>
      'Proposals do not reserve time. Confirm individual work allocations after reviewing the native feasibility report.';

  @override
  String get deepGenerateSchedule => 'Generate schedule';

  @override
  String deepScheduleVersionLabel(String v0) {
    return 'Schedule version $v0';
  }

  @override
  String get deepHistoricalAllocationSnapshotAnyNewCommitment =>
      'Historical allocation snapshot. Any new commitment requires native validation against current constraints.';

  @override
  String get deepNoScheduleSelected => 'No schedule selected';

  @override
  String get deepGenerateANewPreviewOrOpen =>
      'Generate a new preview or open a saved version from History.';

  @override
  String get deepNoProjectHistorySelected => 'No project history selected';

  @override
  String get deepChooseAProjectAndPlanningDate =>
      'Choose a project and planning date.';

  @override
  String get deepScheduleVersions => 'Schedule versions';

  @override
  String get deepNoSavedScheduleVersionsForThis =>
      'No saved schedule versions for this date.';

  @override
  String get deepApprovedRescheduling => 'Approved rescheduling';

  @override
  String get deepSavedVersion => 'Saved version';

  @override
  String deepScheduledCounts(String v0, String v1) {
    return '$v0 scheduled · $v1 unscheduled';
  }

  @override
  String get deepOpenVersion => 'Open version';

  @override
  String get deepLatestVersions => 'Latest versions';

  @override
  String get deepOlderVersions => 'Older versions';

  @override
  String get deepReschedulingProposals => 'Rescheduling proposals';

  @override
  String get deepPartialApprovalHistory => 'Partial approval history';

  @override
  String get deepTheNativeHistoryScanIsBounded =>
      'The native history scan is bounded. Additional historical events may exist.';

  @override
  String get deepNoProposalsInTheReturnedHistory =>
      'No proposals in the returned history.';

  @override
  String deepBaselineVersion(String v0) {
    return 'Baseline version $v0';
  }

  @override
  String deepApprovedVersion(String v0) {
    return 'Approved as version $v0';
  }

  @override
  String get deepOpenReview => 'Open review';

  @override
  String get deepBackToWorkspace => 'Back to workspace';

  @override
  String get deepPlan => 'Plan';

  @override
  String get deepPlanning => 'Planning';

  @override
  String get deepRefreshPlanning => 'Refresh planning';

  @override
  String get deepCalendar => 'Calendar';

  @override
  String get deepSchedule => 'Schedule';

  @override
  String get deepHistory => 'History';

  @override
  String get deepPreviousPeriod => 'Previous period';

  @override
  String get deepSelectDate => 'Select date';

  @override
  String get deepNextPeriod => 'Next period';

  @override
  String get deepToday => 'Today';

  @override
  String get deepDay => 'Day';

  @override
  String get deep7Days => '7 days';

  @override
  String get deepUpdatingPlanningWorkspace => 'Updating planning workspace';

  @override
  String get deepPlanningNeedsAttention => 'Planning needs attention';

  @override
  String get deepPlanningUpdated => 'Planning updated';

  @override
  String get deepCapacity => 'Capacity';

  @override
  String get deepAvailabilityNotConfigured => 'Availability not configured';

  @override
  String get deepAddYourWorkingHoursBeforeGenerating =>
      'Add your working hours before generating a schedule. No available time is assumed.';

  @override
  String get deepWorkingTime => 'Working time';

  @override
  String get deepCalendarFree => 'Calendar-free';

  @override
  String get deepUnreserved => 'Unreserved';

  @override
  String get deepRemainingToday => 'Remaining today';

  @override
  String get deepProportionOfWorkingTimeReserved =>
      'Proportion of working time reserved';

  @override
  String deepReservedTime(String v0) {
    return '$v0 occupied or reserved';
  }

  @override
  String get deepNoWorkingHoursApplyToThis =>
      'No working hours apply to this date.';

  @override
  String deepFreeTime(String v0) {
    return '$v0 free';
  }

  @override
  String get deepCommitted => 'Committed';

  @override
  String get deepOverlappingReservation => 'Overlapping reservation';

  @override
  String get deepReservationActions => 'Reservation actions';

  @override
  String get deepPostpone => 'Postpone';

  @override
  String get deepResolve => 'Resolve';

  @override
  String deepEffectiveDates(String v0, String v1) {
    return '$v0 → $v1';
  }

  @override
  String get deepArchiveWorkingHours2 => 'Archive working hours';

  @override
  String deepShowMoreCount(String v0, String v1) {
    return 'Show more ($v0 of $v1)';
  }

  @override
  String get deepFeasibility => 'Feasibility';

  @override
  String get deepUnscheduledWorkRemains => 'Unscheduled work remains';

  @override
  String get deepNoUnscheduledEligibleWorkReported =>
      'No unscheduled eligible work reported';

  @override
  String get deepAllocatedWork => 'Allocated work';

  @override
  String get deepFreeCapacity => 'Free capacity';

  @override
  String get deepPreparation => 'Preparation';

  @override
  String get deepRecovery => 'Recovery';

  @override
  String get deepRemaining => 'Remaining';

  @override
  String get deepScheduled => 'Scheduled';

  @override
  String get deepUnscheduled => 'Unscheduled';

  @override
  String get deepExcluded => 'Excluded';

  @override
  String get deepZeroDuration => 'Zero duration';

  @override
  String deepGraphVersion(String v0, String v1) {
    return 'Graph revision $v0 · $v1';
  }

  @override
  String get deepTaskAllocations => 'Task allocations';

  @override
  String get deepNoTaskAllocationsInThisSchedule =>
      'No task allocations in this schedule.';

  @override
  String deepPreparationInterval(String v0) {
    return 'Preparation: $v0';
  }

  @override
  String deepRecoveryInterval(String v0) {
    return 'Recovery: $v0';
  }

  @override
  String deepDeadlineLabel(String v0) {
    return 'Deadline: $v0';
  }

  @override
  String get deepFindingsAndAlternatives => 'Findings and alternatives';

  @override
  String get deepTaskNotPresent => 'Task not present';

  @override
  String get deepPlanComparison => 'Plan comparison';

  @override
  String deepVersionComparison(String v0, String v1) {
    return 'Version $v0 → $v1';
  }

  @override
  String get deepBefore => 'Before';

  @override
  String get deepAfter => 'After';

  @override
  String get deepWorkDifference => 'Work difference';

  @override
  String get deepChangedTasks => 'Changed tasks';

  @override
  String get deepPreviouslyUnscheduled => 'Previously unscheduled';

  @override
  String get deepNowUnscheduled => 'Now unscheduled';

  @override
  String get deepNoTaskLevelAllocationDifferences =>
      'No task-level allocation differences.';

  @override
  String deepStartDifference(String v0) {
    return 'Start difference: $v0';
  }

  @override
  String get deepPriority15 => 'Priority (1–5)';

  @override
  String get deepStartDate => 'Start date';

  @override
  String get deepName => 'Name';

  @override
  String get deepClassificationColor => 'Classification color';

  @override
  String get deepOptional => 'Optional';

  @override
  String get deepOrder => 'Order';

  @override
  String get deepDesiredOutcome => 'Desired outcome';

  @override
  String get deepSuccessCriteria => 'Success criteria';

  @override
  String get deepMetricName => 'Metric name';

  @override
  String get deepDirection => 'Direction';

  @override
  String get deepTargetValue => 'Target value';

  @override
  String get deepCurrentMeasurement => 'Current measurement';

  @override
  String get deepBaselineValue => 'Baseline value';

  @override
  String get deepUnit => 'Unit';

  @override
  String get deepAcceptableMinimum => 'Acceptable minimum';

  @override
  String get deepAcceptableMaximum => 'Acceptable maximum';

  @override
  String get deepTargetDateAndTime => 'Target date and time';

  @override
  String get deepSequence => 'Sequence';

  @override
  String get deepAcceptanceCriteria => 'Acceptance criteria';

  @override
  String get deepMilestone => 'Milestone';

  @override
  String get deepTaskType => 'Task type';

  @override
  String get deepProject => 'Project';

  @override
  String get deepParentTask => 'Parent task';

  @override
  String get deepMinimumEffortMinutes => 'Minimum effort (minutes)';

  @override
  String get deepLikelyEffortMinutes => 'Likely effort (minutes)';

  @override
  String get deepMaximumEffortMinutes => 'Maximum effort (minutes)';

  @override
  String get deepDeadlineType => 'Deadline type';

  @override
  String get deepDueDate => 'Due date';

  @override
  String get deepDueDateAndTime => 'Due date and time';

  @override
  String get deepFlexibleUntil => 'Flexible until';

  @override
  String get deepRequiredForCompletion => 'Required for completion';

  @override
  String get deepPosition => 'Position';

  @override
  String get deepPredecessorTask => 'Predecessor task';

  @override
  String get deepSuccessorTask => 'Successor task';

  @override
  String get deepTagName => 'Tag name';

  @override
  String get deepFrequency => 'Frequency';

  @override
  String get deepInterval => 'Interval';

  @override
  String get deepWeekdays => 'Weekdays';

  @override
  String get deepWeeklyRules0Sun1Mon => 'Weekly rules: 0=Sun, 1=Mon, …, 6=Sat';

  @override
  String get deepDayOfMonth => 'Day of month';

  @override
  String get deepMonthlyRulesOnly => 'Monthly rules only';

  @override
  String get deepLocalTime => 'Local time';

  @override
  String get deepEndDate => 'End date';

  @override
  String get deepMaximumOccurrences => 'Maximum occurrences';

  @override
  String get deepIdeaOrThought => 'Idea or thought';

  @override
  String get deepProjects => 'Projects';

  @override
  String get deepLifeAreas => 'Life areas';

  @override
  String get deepInbox => 'Inbox';

  @override
  String get deepTaskDependency => 'Task dependency';

  @override
  String get deepRecurring => 'Recurring';

  @override
  String get deepProject2 => 'project';

  @override
  String get deepLifeArea2 => 'life area';

  @override
  String get deepTask => 'task';

  @override
  String get deepMilestone2 => 'milestone';

  @override
  String get deepTag => 'tag';

  @override
  String get deepGoals2 => 'goals';

  @override
  String get deepMetrics2 => 'metrics';

  @override
  String get deepMilestones2 => 'milestones';

  @override
  String get deepDeliverables2 => 'deliverables';

  @override
  String get deepInbox2 => 'inbox';

  @override
  String get deepDefinitionOfDone2 => 'definition of done';

  @override
  String get deepDependencies2 => 'dependencies';

  @override
  String get deepRecurrence2 => 'recurrence';

  @override
  String get deepMinimumEffort => 'Minimum effort';

  @override
  String get deepLikelyEffort => 'Likely effort';

  @override
  String get deepMaximumEffort => 'Maximum effort';

  @override
  String get deepSelect => 'Select';

  @override
  String get deepSelectOrCreate => 'Select or create';

  @override
  String get deepOngoing => 'Ongoing';

  @override
  String get deepSunday => 'Sunday';

  @override
  String get deepMonday => 'Monday';

  @override
  String get deepTuesday => 'Tuesday';

  @override
  String get deepWednesday => 'Wednesday';

  @override
  String get deepThursday => 'Thursday';

  @override
  String get deepFriday => 'Friday';

  @override
  String get deepSaturday => 'Saturday';

  @override
  String get deepAppointment => 'Appointment';

  @override
  String get deepProtectedTime => 'Protected time';

  @override
  String get deepBreak => 'Break';

  @override
  String get deepUnavailable => 'Unavailable';

  @override
  String get deepNotAllocated => 'Not allocated';

  @override
  String get deepAllocated => 'Allocated';

  @override
  String get deepAlreadyCommitted => 'Already committed';

  @override
  String get deepRemainingEffortUnknown => 'Remaining effort unknown';

  @override
  String get deepPreparationRequired => 'Preparation required';

  @override
  String get deepEstimateRequired => 'Estimate required';

  @override
  String get deepBlockedByDependencies => 'Blocked by dependencies';

  @override
  String get deepExceedsFocusDurationLimit => 'Exceeds focus duration limit';

  @override
  String get deepInsufficientPreparationOrRecoveryTime =>
      'Insufficient preparation or recovery time';

  @override
  String get deepInsufficientCapacity => 'Insufficient capacity';

  @override
  String get deepPriorityFirst => 'Priority first';

  @override
  String get deepDeadlineFirst => 'Deadline first';

  @override
  String get deepAffectedWorkFirst => 'Affected work first';

  @override
  String get deepActive => 'Active';

  @override
  String get deepDraft => 'Draft';

  @override
  String get deepPlanned => 'Planned';

  @override
  String get deepPaused => 'Paused';

  @override
  String get deepAccepted => 'Accepted';

  @override
  String get deepRejected => 'Rejected';

  @override
  String get deepProcessed => 'Processed';

  @override
  String get deepWaived => 'Waived';

  @override
  String get deepOpen => 'Open';

  @override
  String get deepHard => 'Hard';

  @override
  String get deepFlexible => 'Flexible';

  @override
  String get deepTask2 => 'Task';

  @override
  String get deepHabit => 'Habit';

  @override
  String get deepEvent => 'Event';

  @override
  String get deepIncrease => 'Increase';

  @override
  String get deepDecrease => 'Decrease';

  @override
  String get deepMaintain => 'Maintain';

  @override
  String get deepDaily => 'Daily';

  @override
  String get deepWeekly => 'Weekly';

  @override
  String get deepMonthly => 'Monthly';

  @override
  String get deepFinishToStart => 'Finish to start';

  @override
  String get deepStartToStart => 'Start to start';

  @override
  String get deepFinishToFinish => 'Finish to finish';

  @override
  String get deepStartToFinish => 'Start to finish';

  @override
  String get deepThesisProject => 'Thesis-project';

  @override
  String get deepSoftwareProject => 'Software-project';

  @override
  String get deepJobSearch => 'Job-search';

  @override
  String get deepCustom => 'Custom';

  @override
  String get deepComplete => 'Complete';

  @override
  String get deepWaive => 'Waive';

  @override
  String get deepReopen => 'Reopen';

  @override
  String get deepRemove => 'Remove';

  @override
  String get deepStop => 'Stop';

  @override
  String get deepProcess => 'Process';

  @override
  String get deepManual => 'Manual';

  @override
  String get deepWithinRange => 'Within range';

  @override
  String get deepAboveRange => 'Above range';

  @override
  String get deepBelowRange => 'Below range';

  @override
  String get deepAtRisk => 'At risk';

  @override
  String get deepBlocked => 'Blocked';

  @override
  String get deepUnknown => 'Unknown';

  @override
  String get deepRisk => 'Risk';

  @override
  String get deepCritical => 'Critical';

  @override
  String get deepLate => 'Late';

  @override
  String get deepFeasible => 'Feasible';

  @override
  String get deepInfeasible => 'Infeasible';

  @override
  String get deepPartial => 'Partial';

  @override
  String get deepUnallocated => 'Unallocated';

  @override
  String get deepUnchanged => 'Unchanged';

  @override
  String get deepAdded => 'Added';

  @override
  String get deepRemoved => 'Removed';

  @override
  String get deepChanged => 'Changed';

  @override
  String get deepPending => 'Pending';

  @override
  String get deepNotConfigured => 'Not configured';

  @override
  String get deepConfigured => 'Configured';

  @override
  String get deepNotAssessed => 'Not assessed';

  @override
  String get deepAvailable => 'Available';

  @override
  String get deepYes => 'Yes';

  @override
  String get deepGoal => 'Goal';

  @override
  String get deepIdea => 'Idea';

  @override
  String get deepNote => 'Note';

  @override
  String get deepCapture => 'Capture';

  @override
  String get deepText => 'Text';

  @override
  String get deepNumber => 'Number';

  @override
  String get deepDate => 'Date';

  @override
  String get deepString => 'String';

  @override
  String get deepBoolean => 'Boolean';

  @override
  String get deepSelectATimeZone => 'Select a time zone.';

  @override
  String get deepSelectASupportedTimeZone => 'Select a supported time zone.';

  @override
  String get deepEnterADateInYearMonth =>
      'Enter a date in year-month-day order.';

  @override
  String get deepEnterAValidCalendarDate => 'Enter a valid calendar date.';

  @override
  String get deepThisCalendarDateDoesNotExist =>
      'This calendar date does not exist.';

  @override
  String get deepEnterADateOptionallyFollowedBy =>
      'Enter a date, optionally followed by a time such as 09:30.';

  @override
  String get deepEnterAValidTime => 'Enter a valid time.';

  @override
  String get deepTheTimeOffsetIsInvalid => 'The time offset is invalid.';

  @override
  String get deepChooseASpecificTime => 'Choose a specific time.';

  @override
  String get deepTheSelectedDateAndTimeAre =>
      'The selected date and time are invalid.';

  @override
  String get deepThisTimeDoesNotExistBecause =>
      'This time does not exist because the clocks change. Choose another time.';

  @override
  String get deepThisTimeOccursTwiceBecauseThe =>
      'This time occurs twice because the clocks change. Choose another time or provide an explicit offset.';

  @override
  String get deepTheSelectedTimeIsOutsideThe =>
      'The selected time is outside the supported range.';

  @override
  String get deepEffortCannotBeNegative => 'Effort cannot be negative.';

  @override
  String get deepProvideAllThreeEffortEstimatesOr =>
      'Provide all three effort estimates, or only the likely effort.';

  @override
  String get deepEffortMustBeOrderedMinimumLikely =>
      'Effort must be ordered: minimum ≤ likely ≤ maximum.';

  @override
  String get deepChooseEitherADateOnlyDeadline =>
      'Choose either a date-only deadline or a specific time.';

  @override
  String get deepSetADueDateOrClear =>
      'Set a due date or clear the deadline fields.';

  @override
  String get deepAHardDeadlineCannotHaveA =>
      'A hard deadline cannot have a flexible adjustment boundary.';

  @override
  String get deepFlexibleUntilCannotBeEarlierThan =>
      'Flexible until cannot be earlier than the due date.';

  @override
  String get deepPlanningDurationsMustBeBetween0 =>
      'Planning durations must be between 0 and 1440 minutes';

  @override
  String get deepTheRecordChangedOrConflictsWith =>
      'The record changed or conflicts with an existing record. Reload and review the current state before trying again.';

  @override
  String get deepTheSubmittedValuesAreInvalidReview =>
      'The submitted values are invalid. Review the fields and constraints.';

  @override
  String get deepTheCurrentStateDoesNotAllow =>
      'The current state does not allow this operation.';

  @override
  String get deepTheRecordNoLongerExistsOr =>
      'The record no longer exists or is unavailable.';

  @override
  String get deepUpdateTheNativeFINISHLINELibraryTo =>
      'Update the native FINISHLINE library to use this operation.';

  @override
  String get deepTheLocalConnectionChangedReloadBefore =>
      'The local connection changed. Reload before retrying.';

  @override
  String get deepTheOperationCouldNotBeCompleted =>
      'The operation could not be completed.';

  @override
  String get deepEnterNonNegativeWholeMinutesOr =>
      'Enter non-negative whole minutes, or exact hours such as 1.5 or 1h 30m.';

  @override
  String get deepSomeWorkRemainsUnscheduledExplicitAcknowledgement =>
      'Some work remains unscheduled. Explicit acknowledgement is required.\n\n';

  @override
  String deepSlackTime(String v0) {
    return ' · $v0 slack';
  }

  @override
  String get deepChooseTime => 'Choose time';

  @override
  String get deepChooseDate => 'Choose date';

  @override
  String get deepChooseADateAndTime => 'Choose a date and time.';

  @override
  String get deepDateOnlyMeansEndOfDay => 'Date only means end of day.';

  @override
  String get deepDateOnlyMeansStartOfDay => 'Date only means start of day.';

  @override
  String get deepMin => 'min';

  @override
  String get deepHr => 'hr';

  @override
  String get deep15Or1h30m => '1.5 or 1h 30m';

  @override
  String get deepStartStart => 'Start → Start';

  @override
  String get deepStartFinish => 'Start → Finish';

  @override
  String get deepFinishFinish => 'Finish → Finish';

  @override
  String get deepFinishStart => 'Finish → Start';

  @override
  String get deepLocallyEligible => 'Locally eligible';

  @override
  String get deepStartBlocked => 'Start blocked';

  @override
  String get deepTimingUnverified => 'Timing unverified';

  @override
  String get deepNoTasksToAnalyse => 'No tasks to analyse';

  @override
  String get deepCriticalPathNeedsEffortEstimates =>
      'Critical path needs effort estimates';

  @override
  String get deepParentTaskEffortNeedsClarification =>
      'Parent-task effort needs clarification';

  @override
  String get deepCriticalPathUnavailable => 'Critical path unavailable';

  @override
  String get deepViewAllDependencies => 'View all dependencies';

  @override
  String get deepClose => 'Close';

  @override
  String deepLinkLag(String v0, String v1) {
    return '$v0 · $v1 min lag';
  }

  @override
  String get deepLocalDependencyEvidenceOnlyExternalPrerequisites =>
      'Local dependency evidence only. External prerequisites and calendar availability are not verified by this map.';

  @override
  String get deepRestoreAutomaticPosition => 'Restore automatic position';

  @override
  String get deepMoveNode => 'Move node';

  @override
  String get deepSelectingPosition => 'Selecting position';

  @override
  String get deepNoLocalDependents => 'No local dependents';

  @override
  String get deepDependents => 'Dependents';

  @override
  String get deepNoLocalPrerequisites => 'No local prerequisites';

  @override
  String get deepPrerequisites => 'Prerequisites';

  @override
  String deepDependencyCount(String v0) {
    return 'Dependencies ($v0)';
  }

  @override
  String get deepDependencyLagTimingIsUnverified =>
      'Dependency lag timing is unverified';

  @override
  String get deepCompletionIsDependencyBlocked =>
      'Completion is dependency-blocked';

  @override
  String deepBaselineFloat(String v0) {
    return '$v0 min baseline float';
  }

  @override
  String get deepCriticalTask => 'Critical task';

  @override
  String get deepTaskDetails => 'Task details';

  @override
  String get deepEditTask => 'Edit task';

  @override
  String get deepStartFocus => 'Start focus';

  @override
  String deepEstimatedEffort(String v0) {
    return '$v0 estimated';
  }

  @override
  String get deepEstimateNotProvided => 'Estimate not provided';

  @override
  String get deepRenameTask => 'Rename task';

  @override
  String get deepProjectMap => 'Project map';

  @override
  String get deepCreateProject => 'Create project';

  @override
  String get deepCreateTask => 'Create task';

  @override
  String get deepNoProjectsYet => 'No projects yet';

  @override
  String get deepCreateAProjectThenAddOr =>
      'Create a project, then add or assign tasks to it.';

  @override
  String get deepNoTasksYet => 'No tasks yet';

  @override
  String get deepAddATaskToBeginThis => 'Add a task to begin this project map.';

  @override
  String get deepLoadingProjects => 'Loading projects';

  @override
  String get deepLoadingProjectMap => 'Loading project map';

  @override
  String get deepProjectsUnavailable => 'Projects unavailable';

  @override
  String get deepTheLocalProjectListCouldNot =>
      'The local project list could not be loaded.';

  @override
  String get deepProjectMapUnavailable => 'Project map unavailable';

  @override
  String get deepTheProjectDependenciesCouldNotBe =>
      'The project dependencies could not be loaded.';

  @override
  String get deepRefreshMap => 'Refresh map';

  @override
  String get deepChangeProject => 'Change project';

  @override
  String get deepPreviousProjects => 'Previous projects';

  @override
  String get deepMoreProjects => 'More projects';

  @override
  String get deepFindTask => 'Find task';

  @override
  String get deepSearchTasks => 'Search tasks';

  @override
  String get deepNoMatchingTasks => 'No matching tasks';

  @override
  String get deepMapOptions => 'Map options';

  @override
  String get deepFitGraph => 'Fit graph';

  @override
  String get deepCenterSelectedTask => 'Center selected task';

  @override
  String get deepZoomIn => 'Zoom in';

  @override
  String get deepZoomOut => 'Zoom out';

  @override
  String get deepResetZoom => 'Reset zoom';

  @override
  String get deepManageWorkspace => 'Manage workspace';

  @override
  String get deepShowMap => 'Show map';

  @override
  String get deepProjectMilestones => 'Project milestones';

  @override
  String get deepNoMilestones => 'No milestones';

  @override
  String get deepCriticalPath => 'Critical path';

  @override
  String get deepCriticalPathOnly => 'Critical path only';

  @override
  String get deepShowAllTasks => 'Show all tasks';

  @override
  String get deepTheCriticalPathIsUnavailableFor =>
      'The critical path is unavailable for this project.';

  @override
  String get deepSomeEquivalentPathsWereOmitted =>
      'Some equivalent paths were omitted.';

  @override
  String get deepSavePosition => 'Save position';

  @override
  String get deepChooseANewNodePosition => 'Choose a new node position';

  @override
  String get deepChooseAPositionAwayFromOther =>
      'Choose a position away from other nodes.';

  @override
  String get deepGraphPositionSaved => 'Graph position saved';

  @override
  String get deepAutomaticLayoutRestored => 'Automatic layout restored';

  @override
  String get deepPositionCouldNotBeSavedLayout =>
      'Position could not be saved. Layout refreshed.';

  @override
  String get deepCreationIsNotAvailableInThis =>
      'Creation is not available in this runtime.';

  @override
  String get deepTaskSavedWithoutAProjectFind =>
      'Task saved without a project. Find it in Tasks.';

  @override
  String get deepTaskEditingRequiresAnUpdatedLocal =>
      'Task editing requires an updated local runtime.';

  @override
  String get deepTheTaskChangedReviewTheUpdated =>
      'The task changed. Review the updated map.';

  @override
  String get deepTaskRenamed => 'Task renamed';

  @override
  String get deepTaskUpdated => 'Task updated';

  @override
  String get deepFocusIsUnavailableReviewTheCurrent =>
      'Focus is unavailable. Review the current session.';

  @override
  String get deepPlannedFocusMinutes => 'Planned focus minutes';

  @override
  String get deepProjectDependencyGraphUseTaskSearch =>
      'Project dependency graph. Use task search to select a task. Arrow keys pan, Home centers the task and F fits the graph.';

  @override
  String deepMinuteDuration(String v0) {
    return '$v0 min';
  }

  @override
  String deepFocusTaskMessage(String v0) {
    return 'Focus on $v0. Ending a session does not complete the task.';
  }

  @override
  String deepCriticalMinutes(String v0) {
    return 'Baseline dependency path: $v0 min';
  }

  @override
  String get deepPathUpdated => 'Path updated.';

  @override
  String get deepCouldNotSaveThisPath => 'Could not save this path.';

  @override
  String get deepTheProjectChangedPleaseTryAgain =>
      'The project changed. Please try again.';

  @override
  String get deepEditProgressPath => 'Edit progress path';

  @override
  String get deepTheseTasksWouldFormALoop =>
      'These tasks would form a loop. Choose another task.';

  @override
  String get deepThisPathWouldFormALoop => 'This path would form a loop.';

  @override
  String get deepProgressPath => 'Progress path';

  @override
  String get deepWhichTaskDidYouWorkOn =>
      'Which task did you work on before this one?';

  @override
  String deepPreviousTask(String v0) {
    return 'Previous · $v0';
  }

  @override
  String get deepAutomatic => 'Automatic';

  @override
  String get deepDisconnect => 'Disconnect';

  @override
  String get deepTheseTasksAreAlreadyLinked =>
      'These tasks are already linked.';

  @override
  String get deepThisWouldCreateADependencyCycle =>
      'This would create a dependency cycle.';

  @override
  String get deepChooseADifferentTask => 'Choose a different task.';

  @override
  String get deepDisconnectTasks => 'Disconnect tasks?';

  @override
  String get deepBothTasksWillRemainThisRemoves =>
      'Both tasks will remain. This removes the dependency and may change readiness.';

  @override
  String get deepHighlightPath => 'Highlight path';

  @override
  String get deepAutomaticRoute => 'Automatic route';

  @override
  String get deepVia => 'Via ';

  @override
  String get deepConnectOrEditLinks => 'Connect or edit links';

  @override
  String get deepAddPrerequisite => 'Add prerequisite';

  @override
  String get deepAddSuccessor => 'Add successor';

  @override
  String get deepDisconnectTasks2 => 'Disconnect tasks';

  @override
  String get deepConnectTasks => 'Connect tasks';

  @override
  String get deepLagInMinutes => 'Lag in minutes';

  @override
  String get deepEnterZeroOrAPositiveWhole =>
      'Enter zero or a positive whole number';

  @override
  String deepHourDuration(String v0) {
    return '$v0 h';
  }

  @override
  String deepMixedDuration(String v0, String v1) {
    return '$v0 h $v1 min';
  }

  @override
  String deepWholeHourEstimate(String v0, String v1) {
    return '${v0}h ($v1 min)';
  }

  @override
  String deepMixedEstimate(String v0, String v1, String v2) {
    return '${v0}h ${v1}m ($v2 min)';
  }

  @override
  String deepRecurrenceSeries(String v0) {
    return '$v0 series';
  }

  @override
  String deepChildSection(String v0, String v1) {
    return '$v0 · $v1';
  }

  @override
  String get deepReopened => 'Reopened';

  @override
  String get deepNotStarted => 'Not started';

  @override
  String get deepNotSet => 'Not set';

  @override
  String get deepDismissed => 'Dismissed';

  @override
  String get deepConfirmed => 'Confirmed';

  @override
  String get deepDeliverable => 'Deliverable';

  @override
  String get deepUncertain => 'Uncertain';

  @override
  String get deepOverdue => 'Overdue';

  @override
  String get deepOnTrack => 'On track';

  @override
  String get deepWithinCapacity => 'Within capacity';

  @override
  String get deepInsufficient => 'Insufficient';

  @override
  String get deepNotEvaluated => 'Not evaluated';

  @override
  String get deepPartialAllocation => 'Partial allocation';

  @override
  String get deepDeadlineMissed => 'Deadline missed';

  @override
  String get deepNotApplicable => 'Not applicable';

  @override
  String get guideTitle => 'Workspace tour';

  @override
  String get guideStart => 'Start the tour';

  @override
  String get guideReplay => 'Replay tour';

  @override
  String get guideResume => 'Resume tour';

  @override
  String get guideSkip => 'Skip';

  @override
  String get guideNext => 'Next';

  @override
  String get guideFinish => 'Finish';

  @override
  String guideProgress(int step, int total) {
    return 'Step $step of $total';
  }

  @override
  String guideOpen(String page) {
    return 'Open $page';
  }

  @override
  String get guideHints => 'Show page tips';

  @override
  String get guideReset => 'Show dismissed tips again';

  @override
  String get guideDismiss => 'Dismiss tip';

  @override
  String get guideStorage => 'Tour preferences could not be saved on this device. Changes will last for this session only.';

  @override
  String get guideToday => 'Choose what to do next';

  @override
  String get guideTodayBody => 'Choose New task to capture work. Select Completed, Due soon or Focus time to see the details behind each number.';

  @override
  String get guideMap => 'See what depends on what';

  @override
  String get guideMapBody => 'Create a project or open an existing one. Select a task node to inspect its prerequisites. Green paths show completed work in every palette.';

  @override
  String get guideTasks => 'Edit a task or mark it complete';

  @override
  String get guideTasksBody => 'Select a task title to review its details and edit the deadline or estimate. Use the checkbox only when you want to mark the task complete.';

  @override
  String get guidePlan => 'Make time for a task';

  @override
  String get guidePlanBody => 'Open the unscheduled list and choose a task. Pick a date and time, then add it to the calendar. Check the time zone before saving.';

  @override
  String get guideFocus => 'Work on one task at a time';

  @override
  String get guideFocusBody => 'Choose a task and start a focus session. Pause when you step away, resume when you return, and end the session when you stop working.';

  @override
  String get guideSearch => 'Find work quickly';

  @override
  String get guideSearchBody => 'Use the search icon to find tasks, projects and notes. If nothing matches, you can create a task from the search text.';

  @override
  String get guideShortcut => 'On Windows, press Ctrl+K to open search.';

  @override
  String get guideSettings => 'Make FINISHLINE your own';

  @override
  String get guideSettingsBody => 'Choose a theme and palette in Appearance. Change your language in Preferences. Return to Help to replay this tour or manage page tips.';
}
