import 'dart:async';

import 'package:flutter/foundation.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:intl/intl.dart' as intl;

import 'app_localizations_en.dart';
import 'app_localizations_zh.dart';

// ignore_for_file: type=lint

/// Callers can lookup localized strings with an instance of AppLocalizations
/// returned by `AppLocalizations.of(context)`.
///
/// Applications need to include `AppLocalizations.delegate()` in their app's
/// `localizationDelegates` list, and the locales they support in the app's
/// `supportedLocales` list. For example:
///
/// ```dart
/// import 'generated/app_localizations.dart';
///
/// return MaterialApp(
///   localizationsDelegates: AppLocalizations.localizationsDelegates,
///   supportedLocales: AppLocalizations.supportedLocales,
///   home: MyApplicationHome(),
/// );
/// ```
///
/// ## Update pubspec.yaml
///
/// Please make sure to update your pubspec.yaml to include the following
/// packages:
///
/// ```yaml
/// dependencies:
///   # Internationalization support.
///   flutter_localizations:
///     sdk: flutter
///   intl: any # Use the pinned version from flutter_localizations
///
///   # Rest of dependencies
/// ```
///
/// ## iOS Applications
///
/// iOS applications define key application metadata, including supported
/// locales, in an Info.plist file that is built into the application bundle.
/// To configure the locales supported by your app, you’ll need to edit this
/// file.
///
/// First, open your project’s ios/Runner.xcworkspace Xcode workspace file.
/// Then, in the Project Navigator, open the Info.plist file under the Runner
/// project’s Runner folder.
///
/// Next, select the Information Property List item, select Add Item from the
/// Editor menu, then select Localizations from the pop-up menu.
///
/// Select and expand the newly-created Localizations item then, for each
/// locale your application supports, add a new item and select the locale
/// you wish to add from the pop-up menu in the Value field. This list should
/// be consistent with the languages listed in the AppLocalizations.supportedLocales
/// property.
abstract class AppLocalizations {
  AppLocalizations(String locale)
    : localeName = intl.Intl.canonicalizedLocale(locale.toString());

  final String localeName;

  static AppLocalizations of(BuildContext context) {
    return Localizations.of<AppLocalizations>(context, AppLocalizations)!;
  }

  static const LocalizationsDelegate<AppLocalizations> delegate =
      _AppLocalizationsDelegate();

  /// A list of this localizations delegate along with the default localizations
  /// delegates.
  ///
  /// Returns a list of localizations delegates containing this delegate along with
  /// GlobalMaterialLocalizations.delegate, GlobalCupertinoLocalizations.delegate,
  /// and GlobalWidgetsLocalizations.delegate.
  ///
  /// Additional delegates can be added by appending to this list in
  /// MaterialApp. This list does not have to be used at all if a custom list
  /// of delegates is preferred or required.
  static const List<LocalizationsDelegate<dynamic>> localizationsDelegates =
      <LocalizationsDelegate<dynamic>>[
        delegate,
        GlobalMaterialLocalizations.delegate,
        GlobalCupertinoLocalizations.delegate,
        GlobalWidgetsLocalizations.delegate,
      ];

  /// A list of this localizations delegate's supported locales.
  static const List<Locale> supportedLocales = <Locale>[
    Locale('en'),
    Locale('zh'),
  ];

  /// No description provided for @paletteSelected.
  ///
  /// In en, this message translates to:
  /// **'Selected'**
  String get paletteSelected;

  /// No description provided for @paletteApply.
  ///
  /// In en, this message translates to:
  /// **'Use theme'**
  String get paletteApply;

  /// No description provided for @paletteGlacierLime.
  ///
  /// In en, this message translates to:
  /// **'Glacier Lime'**
  String get paletteGlacierLime;

  /// No description provided for @paletteArcticBlue.
  ///
  /// In en, this message translates to:
  /// **'Arctic Blue'**
  String get paletteArcticBlue;

  /// No description provided for @paletteIrisViolet.
  ///
  /// In en, this message translates to:
  /// **'Iris Violet'**
  String get paletteIrisViolet;

  /// No description provided for @paletteTitanium.
  ///
  /// In en, this message translates to:
  /// **'Titanium'**
  String get paletteTitanium;

  /// No description provided for @recExportTitle.
  ///
  /// In en, this message translates to:
  /// **'Export encrypted backup'**
  String get recExportTitle;

  /// No description provided for @recRestoreTitle.
  ///
  /// In en, this message translates to:
  /// **'Restore portable backup'**
  String get recRestoreTitle;

  /// No description provided for @recSwitchProfile.
  ///
  /// In en, this message translates to:
  /// **'Switch profile'**
  String get recSwitchProfile;

  /// No description provided for @recPassword.
  ///
  /// In en, this message translates to:
  /// **'Backup password'**
  String get recPassword;

  /// No description provided for @recKey.
  ///
  /// In en, this message translates to:
  /// **'Recovery key'**
  String get recKey;

  /// No description provided for @recHideCredential.
  ///
  /// In en, this message translates to:
  /// **'Hide credential'**
  String get recHideCredential;

  /// No description provided for @recShowCredential.
  ///
  /// In en, this message translates to:
  /// **'Show credential'**
  String get recShowCredential;

  /// No description provided for @recGeneratePassword.
  ///
  /// In en, this message translates to:
  /// **'Generate password'**
  String get recGeneratePassword;

  /// No description provided for @recCopyPassword.
  ///
  /// In en, this message translates to:
  /// **'Copy password'**
  String get recCopyPassword;

  /// No description provided for @recConfirmPassword.
  ///
  /// In en, this message translates to:
  /// **'Confirm backup password'**
  String get recConfirmPassword;

  /// No description provided for @recPasswordMismatch.
  ///
  /// In en, this message translates to:
  /// **'The passwords do not match.'**
  String get recPasswordMismatch;

  /// No description provided for @recInvalidPassword.
  ///
  /// In en, this message translates to:
  /// **'Enter a backup password containing 12 to 1024 UTF-8 bytes.'**
  String get recInvalidPassword;

  /// No description provided for @recInvalidKey.
  ///
  /// In en, this message translates to:
  /// **'Enter a recovery key containing 1 to 1024 UTF-8 bytes.'**
  String get recInvalidKey;

  /// No description provided for @recPasswordAdvice.
  ///
  /// In en, this message translates to:
  /// **'Use an independent backup password. Keep it separately from the archive. FINISHLINE cannot recover a forgotten backup password.'**
  String get recPasswordAdvice;

  /// No description provided for @recPasswordGenerationFailed.
  ///
  /// In en, this message translates to:
  /// **'Password generation unavailable. Enter your own backup password.'**
  String get recPasswordGenerationFailed;

  /// No description provided for @recPasswordCopied.
  ///
  /// In en, this message translates to:
  /// **'Password copied. Save it securely and clear your clipboard.'**
  String get recPasswordCopied;

  /// No description provided for @recClipboardFailed.
  ///
  /// In en, this message translates to:
  /// **'Clipboard unavailable. Save the password manually.'**
  String get recClipboardFailed;

  /// No description provided for @recProfileLoadFailed.
  ///
  /// In en, this message translates to:
  /// **'The profile catalogue could not be opened.'**
  String get recProfileLoadFailed;

  /// No description provided for @recNoProfiles.
  ///
  /// In en, this message translates to:
  /// **'No existing profiles were found.'**
  String get recNoProfiles;

  /// No description provided for @recOriginalProfile.
  ///
  /// In en, this message translates to:
  /// **'Original profile'**
  String get recOriginalProfile;

  /// No description provided for @recRecoveredProfile.
  ///
  /// In en, this message translates to:
  /// **'Recovered profile'**
  String get recRecoveredProfile;

  /// No description provided for @recActiveProfile.
  ///
  /// In en, this message translates to:
  /// **'Currently active'**
  String get recActiveProfile;

  /// No description provided for @recExportDescription.
  ///
  /// In en, this message translates to:
  /// **'Create a portable encrypted archive of the current database and attachments.'**
  String get recExportDescription;

  /// No description provided for @recRestoreDescription.
  ///
  /// In en, this message translates to:
  /// **'The current profile will be retained. FINISHLINE must restart after this operation.'**
  String get recRestoreDescription;

  /// No description provided for @recExportConsent.
  ///
  /// In en, this message translates to:
  /// **'I understand the backup password is required for recovery.'**
  String get recExportConsent;

  /// No description provided for @recRestoreConsent.
  ///
  /// In en, this message translates to:
  /// **'I understand that FINISHLINE will open the selected profile after restarting.'**
  String get recRestoreConsent;

  /// No description provided for @recVerifying.
  ///
  /// In en, this message translates to:
  /// **'Verifying local data. Do not close the application.'**
  String get recVerifying;

  /// No description provided for @recUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Operation unavailable'**
  String get recUnavailable;

  /// No description provided for @recNotice.
  ///
  /// In en, this message translates to:
  /// **'Recovery and backup'**
  String get recNotice;

  /// No description provided for @recRestartRequired.
  ///
  /// In en, this message translates to:
  /// **'Close FINISHLINE completely and launch it again. Do not use hot restart to change profiles.'**
  String get recRestartRequired;

  /// No description provided for @recCloseApplication.
  ///
  /// In en, this message translates to:
  /// **'Close FINISHLINE'**
  String get recCloseApplication;

  /// No description provided for @recCreateBackup.
  ///
  /// In en, this message translates to:
  /// **'Create backup'**
  String get recCreateBackup;

  /// No description provided for @recChooseRestore.
  ///
  /// In en, this message translates to:
  /// **'Choose backup and restore'**
  String get recChooseRestore;

  /// No description provided for @recExportSuccess.
  ///
  /// In en, this message translates to:
  /// **'The encrypted backup was exported and verified.'**
  String get recExportSuccess;

  /// No description provided for @recExportCancelled.
  ///
  /// In en, this message translates to:
  /// **'Export cancelled. The current profile was unchanged.'**
  String get recExportCancelled;

  /// No description provided for @recCleanupFailed.
  ///
  /// In en, this message translates to:
  /// **'A private encrypted staging copy could not be removed.'**
  String get recCleanupFailed;

  /// No description provided for @recCancelled.
  ///
  /// In en, this message translates to:
  /// **'Recovery cancelled.'**
  String get recCancelled;

  /// No description provided for @recDisconnectFailed.
  ///
  /// In en, this message translates to:
  /// **'The local runtime could not be stopped safely. Close FINISHLINE and try again.'**
  String get recDisconnectFailed;

  /// No description provided for @recRestoreSuccess.
  ///
  /// In en, this message translates to:
  /// **'Backup restored and verified. The previous profile has been preserved.'**
  String get recRestoreSuccess;

  /// No description provided for @recActivationSuccess.
  ///
  /// In en, this message translates to:
  /// **'The selected profile was verified and activated.'**
  String get recActivationSuccess;

  /// No description provided for @recInvalidExport.
  ///
  /// In en, this message translates to:
  /// **'The backup service returned an invalid export.'**
  String get recInvalidExport;

  /// No description provided for @recDestinationExists.
  ///
  /// In en, this message translates to:
  /// **'Choose a new backup filename. Existing files will not be overwritten.'**
  String get recDestinationExists;

  /// No description provided for @recWorkspaceUnavailable.
  ///
  /// In en, this message translates to:
  /// **'The private recovery workspace is unavailable.'**
  String get recWorkspaceUnavailable;

  /// No description provided for @recRestoreFailed.
  ///
  /// In en, this message translates to:
  /// **'The selected backup could not be restored.'**
  String get recRestoreFailed;

  /// No description provided for @recActivationFailed.
  ///
  /// In en, this message translates to:
  /// **'The selected profile could not be opened.'**
  String get recActivationFailed;

  /// No description provided for @recProfileBusy.
  ///
  /// In en, this message translates to:
  /// **'The local profile is currently in use.'**
  String get recProfileBusy;

  /// No description provided for @recVerificationFailed.
  ///
  /// In en, this message translates to:
  /// **'Recovery or profile verification failed.'**
  String get recVerificationFailed;

  /// No description provided for @recActivationSaveFailed.
  ///
  /// In en, this message translates to:
  /// **'Profile activation could not be saved.'**
  String get recActivationSaveFailed;

  /// No description provided for @recProfileFailed.
  ///
  /// In en, this message translates to:
  /// **'The profile operation failed.'**
  String get recProfileFailed;

  /// No description provided for @recInvalidInput.
  ///
  /// In en, this message translates to:
  /// **'The recovery input is invalid.'**
  String get recInvalidInput;

  /// No description provided for @recUnsupported.
  ///
  /// In en, this message translates to:
  /// **'Profile recovery is unavailable on this platform.'**
  String get recUnsupported;

  /// No description provided for @objTitle.
  ///
  /// In en, this message translates to:
  /// **'AI-assisted objectives'**
  String get objTitle;

  /// No description provided for @objDescription.
  ///
  /// In en, this message translates to:
  /// **'Create a local draft, review the information to be shared, and explicitly approve any proposed work.'**
  String get objDescription;

  /// No description provided for @objRuntimeRequired.
  ///
  /// In en, this message translates to:
  /// **'Connect the updated native runtime to access objective evaluation.'**
  String get objRuntimeRequired;

  /// No description provided for @objCreate.
  ///
  /// In en, this message translates to:
  /// **'Create objective draft'**
  String get objCreate;

  /// No description provided for @objOutcome.
  ///
  /// In en, this message translates to:
  /// **'Intended outcome'**
  String get objOutcome;

  /// No description provided for @objContext.
  ///
  /// In en, this message translates to:
  /// **'Additional context'**
  String get objContext;

  /// No description provided for @objShareContext.
  ///
  /// In en, this message translates to:
  /// **'Allow sharing additional context'**
  String get objShareContext;

  /// No description provided for @objShareContextDescription.
  ///
  /// In en, this message translates to:
  /// **'Off keeps the additional context local. The objective title is included if you later request AI.'**
  String get objShareContextDescription;

  /// No description provided for @objTimeZone.
  ///
  /// In en, this message translates to:
  /// **'Time zone: {zone}'**
  String objTimeZone(String zone);

  /// No description provided for @objSaveDraft.
  ///
  /// In en, this message translates to:
  /// **'Save local draft'**
  String get objSaveDraft;

  /// No description provided for @objOutcomeRequired.
  ///
  /// In en, this message translates to:
  /// **'Enter the intended outcome.'**
  String get objOutcomeRequired;

  /// No description provided for @objConfirmApi.
  ///
  /// In en, this message translates to:
  /// **'Confirm API request'**
  String get objConfirmApi;

  /// No description provided for @objApiDescription.
  ///
  /// In en, this message translates to:
  /// **'Check your actual provider account before continuing. An API key alone does not establish free inference eligibility.'**
  String get objApiDescription;

  /// No description provided for @objProvider.
  ///
  /// In en, this message translates to:
  /// **'Provider'**
  String get objProvider;

  /// No description provided for @objModel.
  ///
  /// In en, this message translates to:
  /// **'Verified free model identifier'**
  String get objModel;

  /// No description provided for @objRequests.
  ///
  /// In en, this message translates to:
  /// **'Confirmed remaining free requests'**
  String get objRequests;

  /// No description provided for @objValidity.
  ///
  /// In en, this message translates to:
  /// **'Confirmed remaining validity'**
  String get objValidity;

  /// No description provided for @objMaximumValidity.
  ///
  /// In en, this message translates to:
  /// **'Maximum 15 minutes'**
  String get objMaximumValidity;

  /// No description provided for @objConsent.
  ///
  /// In en, this message translates to:
  /// **'I checked the current free allowance and model eligibility just now, confirmed there is no paid overage, and consent to sending the reviewed objective data.'**
  String get objConsent;

  /// No description provided for @objEvaluate.
  ///
  /// In en, this message translates to:
  /// **'Confirm and evaluate'**
  String get objEvaluate;

  /// No description provided for @objInvalidAllocation.
  ///
  /// In en, this message translates to:
  /// **'Enter a current, verified free allocation.'**
  String get objInvalidAllocation;

  /// No description provided for @objInvalidOpenRouter.
  ///
  /// In en, this message translates to:
  /// **'Select a verified OpenRouter :free model.'**
  String get objInvalidOpenRouter;

  /// No description provided for @objRejectTitle.
  ///
  /// In en, this message translates to:
  /// **'Reject objective draft'**
  String get objRejectTitle;

  /// No description provided for @objRejectDescription.
  ///
  /// In en, this message translates to:
  /// **'The draft will be rejected. No new canonical project or tasks will be created.'**
  String get objRejectDescription;

  /// No description provided for @objReason.
  ///
  /// In en, this message translates to:
  /// **'Reason'**
  String get objReason;

  /// No description provided for @objConfirmRejection.
  ///
  /// In en, this message translates to:
  /// **'Confirm rejection'**
  String get objConfirmRejection;

  /// No description provided for @objSaved.
  ///
  /// In en, this message translates to:
  /// **'Objective saved locally.'**
  String get objSaved;

  /// No description provided for @objProviderRequired.
  ///
  /// In en, this message translates to:
  /// **'Add an API key and enable a provider first.'**
  String get objProviderRequired;

  /// No description provided for @objEvaluationReceived.
  ///
  /// In en, this message translates to:
  /// **'Evaluation received. Review the proposal.'**
  String get objEvaluationReceived;

  /// No description provided for @objApproveTitle.
  ///
  /// In en, this message translates to:
  /// **'Approve {route}?'**
  String objApproveTitle(String route);

  /// No description provided for @objApprovalDescription.
  ///
  /// In en, this message translates to:
  /// **'The native engine will validate the reviewed proposal, revision and selected route before creating canonical project work. Approval does not make another AI request.'**
  String get objApprovalDescription;

  /// No description provided for @objApprove.
  ///
  /// In en, this message translates to:
  /// **'Approve proposal'**
  String get objApprove;

  /// No description provided for @objApproved.
  ///
  /// In en, this message translates to:
  /// **'Proposal approved and committed.'**
  String get objApproved;

  /// No description provided for @objRejected.
  ///
  /// In en, this message translates to:
  /// **'Objective rejected.'**
  String get objRejected;

  /// No description provided for @objReviewSharing.
  ///
  /// In en, this message translates to:
  /// **'Review data before sharing'**
  String get objReviewSharing;

  /// No description provided for @objReviewSharingDescription.
  ///
  /// In en, this message translates to:
  /// **'Only the provider-facing data shown here will be included from this reviewed objective. API evaluation is optional.'**
  String get objReviewSharingDescription;

  /// No description provided for @objSharedData.
  ///
  /// In en, this message translates to:
  /// **'Data to be shared'**
  String get objSharedData;

  /// No description provided for @objProposedOutcome.
  ///
  /// In en, this message translates to:
  /// **'Proposed outcome'**
  String get objProposedOutcome;

  /// No description provided for @objEvidence.
  ///
  /// In en, this message translates to:
  /// **'Completion evidence: {evidence}'**
  String objEvidence(String evidence);

  /// No description provided for @objActions.
  ///
  /// In en, this message translates to:
  /// **'Proposed actions'**
  String get objActions;

  /// No description provided for @objRisks.
  ///
  /// In en, this message translates to:
  /// **'Risks'**
  String get objRisks;

  /// No description provided for @objRoutes.
  ///
  /// In en, this message translates to:
  /// **'Available routes'**
  String get objRoutes;

  /// No description provided for @objApproveRoute.
  ///
  /// In en, this message translates to:
  /// **'Approve this route'**
  String get objApproveRoute;

  /// No description provided for @objProposalDetails.
  ///
  /// In en, this message translates to:
  /// **'Complete proposal details'**
  String get objProposalDetails;

  /// No description provided for @objBack.
  ///
  /// In en, this message translates to:
  /// **'Back to objectives'**
  String get objBack;

  /// No description provided for @objRevision.
  ///
  /// In en, this message translates to:
  /// **'Revision {revision}'**
  String objRevision(String revision);

  /// No description provided for @objReviewAllowance.
  ///
  /// In en, this message translates to:
  /// **'Review API allowance and evaluate'**
  String get objReviewAllowance;

  /// No description provided for @objRejectDraft.
  ///
  /// In en, this message translates to:
  /// **'Reject draft'**
  String get objRejectDraft;

  /// No description provided for @objProjectCreated.
  ///
  /// In en, this message translates to:
  /// **'Project work created'**
  String get objProjectCreated;

  /// No description provided for @objProjectDescription.
  ///
  /// In en, this message translates to:
  /// **'Open the project map or workspace to review the approved work.'**
  String get objProjectDescription;

  /// No description provided for @objLoading.
  ///
  /// In en, this message translates to:
  /// **'Loading local objectives'**
  String get objLoading;

  /// No description provided for @objUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Objectives unavailable'**
  String get objUnavailable;

  /// No description provided for @objEmpty.
  ///
  /// In en, this message translates to:
  /// **'No saved objectives'**
  String get objEmpty;

  /// No description provided for @objEmptyDescription.
  ///
  /// In en, this message translates to:
  /// **'Create an objective when you want optional AI-assisted planning.'**
  String get objEmptyDescription;

  /// No description provided for @objPreviousPage.
  ///
  /// In en, this message translates to:
  /// **'Previous page'**
  String get objPreviousPage;

  /// No description provided for @objNextPage.
  ///
  /// In en, this message translates to:
  /// **'Next page'**
  String get objNextPage;

  /// No description provided for @objPage.
  ///
  /// In en, this message translates to:
  /// **'Page {number}'**
  String objPage(int number);

  /// No description provided for @objProcessing.
  ///
  /// In en, this message translates to:
  /// **'Completing objective operation'**
  String get objProcessing;

  /// No description provided for @objReload.
  ///
  /// In en, this message translates to:
  /// **'Reload current state'**
  String get objReload;

  /// No description provided for @objStatusOpen.
  ///
  /// In en, this message translates to:
  /// **'Open'**
  String get objStatusOpen;

  /// No description provided for @objStatusApproved.
  ///
  /// In en, this message translates to:
  /// **'Approved'**
  String get objStatusApproved;

  /// No description provided for @objStatusRejected.
  ///
  /// In en, this message translates to:
  /// **'Rejected'**
  String get objStatusRejected;

  /// No description provided for @objStatusDraft.
  ///
  /// In en, this message translates to:
  /// **'Draft'**
  String get objStatusDraft;

  /// No description provided for @objTradeoff.
  ///
  /// In en, this message translates to:
  /// **'{label}: {value}'**
  String objTradeoff(String label, String value);

  /// No description provided for @objTradeoffTime.
  ///
  /// In en, this message translates to:
  /// **'Time'**
  String get objTradeoffTime;

  /// No description provided for @objTradeoffCost.
  ///
  /// In en, this message translates to:
  /// **'Cost'**
  String get objTradeoffCost;

  /// No description provided for @objTradeoffRisk.
  ///
  /// In en, this message translates to:
  /// **'Risk'**
  String get objTradeoffRisk;

  /// No description provided for @objTradeoffEffort.
  ///
  /// In en, this message translates to:
  /// **'Effort'**
  String get objTradeoffEffort;

  /// No description provided for @objTradeoffQuality.
  ///
  /// In en, this message translates to:
  /// **'Quality'**
  String get objTradeoffQuality;

  /// No description provided for @objTradeoffComplexity.
  ///
  /// In en, this message translates to:
  /// **'Complexity'**
  String get objTradeoffComplexity;

  /// No description provided for @objTradeoffSpeed.
  ///
  /// In en, this message translates to:
  /// **'Speed'**
  String get objTradeoffSpeed;

  /// No description provided for @reassessTitle.
  ///
  /// In en, this message translates to:
  /// **'Objective reassessment'**
  String get reassessTitle;

  /// No description provided for @reassessDescription.
  ///
  /// In en, this message translates to:
  /// **'Review eligible project changes or approaching deadlines. AI suggestions never modify approved projects automatically.'**
  String get reassessDescription;

  /// No description provided for @reassessReview.
  ///
  /// In en, this message translates to:
  /// **'Review approved objectives'**
  String get reassessReview;

  /// No description provided for @reassessSharingSaved.
  ///
  /// In en, this message translates to:
  /// **'Sharing preferences saved.'**
  String get reassessSharingSaved;

  /// No description provided for @reassessReceived.
  ///
  /// In en, this message translates to:
  /// **'Suggestion received. The approved project has not been changed.'**
  String get reassessReceived;

  /// No description provided for @reassessEmpty.
  ///
  /// In en, this message translates to:
  /// **'No approved objectives are available.'**
  String get reassessEmpty;

  /// No description provided for @reassessModel.
  ///
  /// In en, this message translates to:
  /// **'Eligible free model'**
  String get reassessModel;

  /// No description provided for @reassessRemaining.
  ///
  /// In en, this message translates to:
  /// **'Remaining free requests'**
  String get reassessRemaining;

  /// No description provided for @reassessConsent.
  ///
  /// In en, this message translates to:
  /// **'I reviewed the information above, checked the selected model and my available free allocation, and authorize this provider request.'**
  String get reassessConsent;

  /// No description provided for @reassessRequest.
  ///
  /// In en, this message translates to:
  /// **'Request suggestion'**
  String get reassessRequest;

  /// No description provided for @reassessShareTasks.
  ///
  /// In en, this message translates to:
  /// **'Share manually changed task facts'**
  String get reassessShareTasks;

  /// No description provided for @reassessShareDeadline.
  ///
  /// In en, this message translates to:
  /// **'Share the objective deadline'**
  String get reassessShareDeadline;

  /// No description provided for @reassessSaveSharing.
  ///
  /// In en, this message translates to:
  /// **'Save sharing preferences'**
  String get reassessSaveSharing;

  /// No description provided for @reassessManual.
  ///
  /// In en, this message translates to:
  /// **'Review manual changes'**
  String get reassessManual;

  /// No description provided for @reassessDeadline.
  ///
  /// In en, this message translates to:
  /// **'Review deadline'**
  String get reassessDeadline;

  /// No description provided for @reassessRefresh.
  ///
  /// In en, this message translates to:
  /// **'Refresh eligibility'**
  String get reassessRefresh;

  /// No description provided for @reassessUnavailable.
  ///
  /// In en, this message translates to:
  /// **'No eligible changes or approaching deadlines are currently available.'**
  String get reassessUnavailable;

  /// No description provided for @reassessInformation.
  ///
  /// In en, this message translates to:
  /// **'Information to be sent'**
  String get reassessInformation;

  /// No description provided for @reassessPrevious.
  ///
  /// In en, this message translates to:
  /// **'Previous suggestion'**
  String get reassessPrevious;

  /// No description provided for @reassessPreviousDescription.
  ///
  /// In en, this message translates to:
  /// **'Saved as a suggestion only. This does not update the approved project.'**
  String get reassessPreviousDescription;

  /// No description provided for @reassessInvalidResponse.
  ///
  /// In en, this message translates to:
  /// **'The objective service returned an invalid response.'**
  String get reassessInvalidResponse;

  /// No description provided for @reassessInvalidAllocation.
  ///
  /// In en, this message translates to:
  /// **'Provide a valid confirmed free allocation.'**
  String get reassessInvalidAllocation;

  /// No description provided for @reassessInvalidModel.
  ///
  /// In en, this message translates to:
  /// **'Select an OpenRouter model ending in :free.'**
  String get reassessInvalidModel;

  /// No description provided for @settingsDateTime.
  ///
  /// In en, this message translates to:
  /// **'Date & time'**
  String get settingsDateTime;

  /// No description provided for @settingsDefaultTimeZone.
  ///
  /// In en, this message translates to:
  /// **'Default time zone'**
  String get settingsDefaultTimeZone;

  /// No description provided for @settingsDeviceTimeZone.
  ///
  /// In en, this message translates to:
  /// **'Use device time zone'**
  String get settingsDeviceTimeZone;

  /// No description provided for @settingsManualTimeZone.
  ///
  /// In en, this message translates to:
  /// **'Choose manually'**
  String get settingsManualTimeZone;

  /// No description provided for @settingsRefreshTimeZone.
  ///
  /// In en, this message translates to:
  /// **'Refresh device time zone'**
  String get settingsRefreshTimeZone;

  /// No description provided for @settingsCheckingTimeZone.
  ///
  /// In en, this message translates to:
  /// **'Checking device time zone'**
  String get settingsCheckingTimeZone;

  /// No description provided for @settingsTimeZoneUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Device time zone unavailable'**
  String get settingsTimeZoneUnavailable;

  /// No description provided for @settingsTimeZoneFallback.
  ///
  /// In en, this message translates to:
  /// **'UTC is being used. Select your preferred time zone manually if needed.'**
  String get settingsTimeZoneFallback;

  /// No description provided for @settingsPreferredTimeZone.
  ///
  /// In en, this message translates to:
  /// **'Preferred time zone'**
  String get settingsPreferredTimeZone;

  /// No description provided for @settingsTimeZoneDescription.
  ///
  /// In en, this message translates to:
  /// **'New projects inherit this setting. Existing project times and deadlines are preserved.'**
  String get settingsTimeZoneDescription;

  /// No description provided for @settingsTimeZoneSaving.
  ///
  /// In en, this message translates to:
  /// **'Saving time zone preference…'**
  String get settingsTimeZoneSaving;

  /// No description provided for @settingsTimeZoneSaved.
  ///
  /// In en, this message translates to:
  /// **'Time zone preference saved'**
  String get settingsTimeZoneSaved;

  /// No description provided for @settingsTimeZoneStorageUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Time zone storage unavailable'**
  String get settingsTimeZoneStorageUnavailable;

  /// No description provided for @settingsTimeZoneReadFailed.
  ///
  /// In en, this message translates to:
  /// **'The saved preference could not be loaded. Automatic detection is being used.'**
  String get settingsTimeZoneReadFailed;

  /// No description provided for @settingsTimeZoneWriteFailed.
  ///
  /// In en, this message translates to:
  /// **'The preference changed for this session but could not be saved.'**
  String get settingsTimeZoneWriteFailed;

  /// No description provided for @settingsSaveCurrentTimeZone.
  ///
  /// In en, this message translates to:
  /// **'Save current preference'**
  String get settingsSaveCurrentTimeZone;

  /// No description provided for @settingsSelectTimeZone.
  ///
  /// In en, this message translates to:
  /// **'Select time zone'**
  String get settingsSelectTimeZone;

  /// No description provided for @settingsSearchTimeZones.
  ///
  /// In en, this message translates to:
  /// **'Search time zones'**
  String get settingsSearchTimeZones;

  /// No description provided for @settingsSearchTimeZoneHint.
  ///
  /// In en, this message translates to:
  /// **'City, region or UTC+8'**
  String get settingsSearchTimeZoneHint;

  /// No description provided for @settingsNoTimeZones.
  ///
  /// In en, this message translates to:
  /// **'No matching time zones.'**
  String get settingsNoTimeZones;

  /// No description provided for @settingsCurrentOffset.
  ///
  /// In en, this message translates to:
  /// **'{offset} now'**
  String settingsCurrentOffset(String offset);

  /// No description provided for @settingsPlanningDefaults.
  ///
  /// In en, this message translates to:
  /// **'Planning defaults'**
  String get settingsPlanningDefaults;

  /// No description provided for @settingsPlanningDescription.
  ///
  /// In en, this message translates to:
  /// **'Applied when opening a new planning workspace. Zero leaves the corresponding preference unspecified.'**
  String get settingsPlanningDescription;

  /// No description provided for @settingsMaximumFocus.
  ///
  /// In en, this message translates to:
  /// **'Maximum focus block'**
  String get settingsMaximumFocus;

  /// No description provided for @settingsPreparationBuffer.
  ///
  /// In en, this message translates to:
  /// **'Preparation buffer'**
  String get settingsPreparationBuffer;

  /// No description provided for @settingsRecoveryBreak.
  ///
  /// In en, this message translates to:
  /// **'Recovery break'**
  String get settingsRecoveryBreak;

  /// No description provided for @settingsMinuteUnit.
  ///
  /// In en, this message translates to:
  /// **'min'**
  String get settingsMinuteUnit;

  /// No description provided for @settingsPlanningSaved.
  ///
  /// In en, this message translates to:
  /// **'Planning preferences saved'**
  String get settingsPlanningSaved;

  /// No description provided for @settingsPlanningLoadFailed.
  ///
  /// In en, this message translates to:
  /// **'Saved planning preferences could not be loaded.'**
  String get settingsPlanningLoadFailed;

  /// No description provided for @settingsPlanningSaveFailed.
  ///
  /// In en, this message translates to:
  /// **'Planning preferences could not be saved.'**
  String get settingsPlanningSaveFailed;

  /// No description provided for @settingsPlanningSave.
  ///
  /// In en, this message translates to:
  /// **'Save planning defaults'**
  String get settingsPlanningSave;

  /// No description provided for @settingsPlanningReset.
  ///
  /// In en, this message translates to:
  /// **'Reset fields'**
  String get settingsPlanningReset;

  /// No description provided for @settingsPleaseWait.
  ///
  /// In en, this message translates to:
  /// **'Please wait…'**
  String get settingsPleaseWait;

  /// No description provided for @settingsMinuteRange.
  ///
  /// In en, this message translates to:
  /// **'Enter minutes between {minimum} and {maximum}.'**
  String settingsMinuteRange(int minimum, int maximum);

  /// No description provided for @settingsNotificationCheckFailed.
  ///
  /// In en, this message translates to:
  /// **'Notification permission could not be checked.'**
  String get settingsNotificationCheckFailed;

  /// No description provided for @settingsNotificationsAllowed.
  ///
  /// In en, this message translates to:
  /// **'Notifications allowed'**
  String get settingsNotificationsAllowed;

  /// No description provided for @settingsNotificationsDenied.
  ///
  /// In en, this message translates to:
  /// **'Notifications denied'**
  String get settingsNotificationsDenied;

  /// No description provided for @settingsPlatformUnsupported.
  ///
  /// In en, this message translates to:
  /// **'Platform unsupported'**
  String get settingsPlatformUnsupported;

  /// No description provided for @settingsPermissionUnchecked.
  ///
  /// In en, this message translates to:
  /// **'Permission not checked'**
  String get settingsPermissionUnchecked;

  /// No description provided for @settingsNotificationUnsupported.
  ///
  /// In en, this message translates to:
  /// **'Native notification permissions are not available through the current platform integration. Local reminders remain available in FINISHLINE.'**
  String get settingsNotificationUnsupported;

  /// No description provided for @settingsNotificationDescription.
  ///
  /// In en, this message translates to:
  /// **'Allow Android to show reminders for scheduled commitments and tasks.'**
  String get settingsNotificationDescription;

  /// No description provided for @settingsCheckPermission.
  ///
  /// In en, this message translates to:
  /// **'Check permission'**
  String get settingsCheckPermission;

  /// No description provided for @settingsAllowNotifications.
  ///
  /// In en, this message translates to:
  /// **'Allow notifications'**
  String get settingsAllowNotifications;

  /// No description provided for @settingsOptionalProviders.
  ///
  /// In en, this message translates to:
  /// **'Optional AI providers'**
  String get settingsOptionalProviders;

  /// No description provided for @settingsProvidersDescription.
  ///
  /// In en, this message translates to:
  /// **'FINISHLINE works without an AI provider. Credentials are entered manually and saved by the native encrypted credential store.'**
  String get settingsProvidersDescription;

  /// No description provided for @settingsCredentialSaved.
  ///
  /// In en, this message translates to:
  /// **'Credential saved'**
  String get settingsCredentialSaved;

  /// No description provided for @settingsNotConfigured.
  ///
  /// In en, this message translates to:
  /// **'Not configured'**
  String get settingsNotConfigured;

  /// No description provided for @settingsReplaceKey.
  ///
  /// In en, this message translates to:
  /// **'Replace key'**
  String get settingsReplaceKey;

  /// No description provided for @settingsAddApiKey.
  ///
  /// In en, this message translates to:
  /// **'Add API key'**
  String get settingsAddApiKey;

  /// No description provided for @settingsVerify.
  ///
  /// In en, this message translates to:
  /// **'Verify'**
  String get settingsVerify;

  /// No description provided for @settingsRemoveKey.
  ///
  /// In en, this message translates to:
  /// **'Remove key'**
  String get settingsRemoveKey;

  /// No description provided for @settingsProviderRuntimeRequired.
  ///
  /// In en, this message translates to:
  /// **'Connect the updated native runtime to configure providers.'**
  String get settingsProviderRuntimeRequired;

  /// No description provided for @settingsProvidersLoading.
  ///
  /// In en, this message translates to:
  /// **'Loading provider settings'**
  String get settingsProvidersLoading;

  /// No description provided for @settingsProvidersUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Provider settings unavailable'**
  String get settingsProvidersUnavailable;

  /// No description provided for @settingsProviderFallbackOrder.
  ///
  /// In en, this message translates to:
  /// **'Provider fallback order'**
  String get settingsProviderFallbackOrder;

  /// No description provided for @settingsProviderFallbackDescription.
  ///
  /// In en, this message translates to:
  /// **'A provider must have a saved key and a valid free-account allocation before evaluation. The native engine retains its existing operation-specific provider policy.'**
  String get settingsProviderFallbackDescription;

  /// No description provided for @settingsManageProviderOrder.
  ///
  /// In en, this message translates to:
  /// **'Manage provider order'**
  String get settingsManageProviderOrder;

  /// No description provided for @settingsProviderOperation.
  ///
  /// In en, this message translates to:
  /// **'Completing provider operation'**
  String get settingsProviderOperation;

  /// No description provided for @settingsProviderAuthenticationFailed.
  ///
  /// In en, this message translates to:
  /// **'The provider did not confirm authentication.'**
  String get settingsProviderAuthenticationFailed;

  /// No description provided for @settingsVerifyProvider.
  ///
  /// In en, this message translates to:
  /// **'Verify {provider}?'**
  String settingsVerifyProvider(String provider);

  /// No description provided for @settingsProviderVerified.
  ///
  /// In en, this message translates to:
  /// **'{provider} authentication verified.'**
  String settingsProviderVerified(String provider);

  /// No description provided for @settingsVerifyProviderDescription.
  ///
  /// In en, this message translates to:
  /// **'FINISHLINE will contact this provider using the saved credential to check authentication. No objective or task content will be submitted, and no inference request will be made.'**
  String get settingsVerifyProviderDescription;

  /// No description provided for @settingsVerifyCredential.
  ///
  /// In en, this message translates to:
  /// **'Verify credential'**
  String get settingsVerifyCredential;

  /// No description provided for @settingsRemoveProviderKey.
  ///
  /// In en, this message translates to:
  /// **'Remove {provider} key?'**
  String settingsRemoveProviderKey(String provider);

  /// No description provided for @settingsRemoveProviderDescription.
  ///
  /// In en, this message translates to:
  /// **'The locally saved credential will be removed. Existing projects and tasks will not be affected.'**
  String get settingsRemoveProviderDescription;

  /// No description provided for @settingsProviderRemoved.
  ///
  /// In en, this message translates to:
  /// **'Provider credential removed.'**
  String get settingsProviderRemoved;

  /// No description provided for @settingsProviderOrderSaved.
  ///
  /// In en, this message translates to:
  /// **'Provider order saved.'**
  String get settingsProviderOrderSaved;

  /// No description provided for @settingsEnterApiKey.
  ///
  /// In en, this message translates to:
  /// **'Enter your API key.'**
  String get settingsEnterApiKey;

  /// No description provided for @settingsApiKey.
  ///
  /// In en, this message translates to:
  /// **'API key'**
  String get settingsApiKey;

  /// No description provided for @settingsAddProviderKey.
  ///
  /// In en, this message translates to:
  /// **'Add {provider} key'**
  String settingsAddProviderKey(String provider);

  /// No description provided for @settingsReplaceProviderKey.
  ///
  /// In en, this message translates to:
  /// **'Replace {provider} key'**
  String settingsReplaceProviderKey(String provider);

  /// No description provided for @settingsCredentialDescription.
  ///
  /// In en, this message translates to:
  /// **'Saving a key does not contact the provider. The key will not be displayed again by this interface.'**
  String get settingsCredentialDescription;

  /// No description provided for @settingsSaving.
  ///
  /// In en, this message translates to:
  /// **'Saving…'**
  String get settingsSaving;

  /// No description provided for @settingsSaveEncryptedKey.
  ///
  /// In en, this message translates to:
  /// **'Save encrypted key'**
  String get settingsSaveEncryptedKey;

  /// No description provided for @settingsProviderOrder.
  ///
  /// In en, this message translates to:
  /// **'Provider order'**
  String get settingsProviderOrder;

  /// No description provided for @settingsMoveUp.
  ///
  /// In en, this message translates to:
  /// **'Move up'**
  String get settingsMoveUp;

  /// No description provided for @settingsMoveDown.
  ///
  /// In en, this message translates to:
  /// **'Move down'**
  String get settingsMoveDown;

  /// No description provided for @settingsExcludeProvider.
  ///
  /// In en, this message translates to:
  /// **'Exclude provider'**
  String get settingsExcludeProvider;

  /// No description provided for @settingsProviderOrderDescription.
  ///
  /// In en, this message translates to:
  /// **'Removing a provider from this order does not delete its key. To keep FINISHLINE offline, simply decline evaluation requests or remove the saved credentials.'**
  String get settingsProviderOrderDescription;

  /// No description provided for @settingsRestoreProviderOrder.
  ///
  /// In en, this message translates to:
  /// **'Restore default order'**
  String get settingsRestoreProviderOrder;

  /// No description provided for @settingsSaveProviderOrder.
  ///
  /// In en, this message translates to:
  /// **'Save provider order'**
  String get settingsSaveProviderOrder;

  /// No description provided for @settingsSecurityRecovery.
  ///
  /// In en, this message translates to:
  /// **'Security and recovery'**
  String get settingsSecurityRecovery;

  /// No description provided for @settingsSecurityRuntimeRequired.
  ///
  /// In en, this message translates to:
  /// **'Connect the updated native runtime to access local security management.'**
  String get settingsSecurityRuntimeRequired;

  /// No description provided for @settingsCheckingServices.
  ///
  /// In en, this message translates to:
  /// **'Checking local services'**
  String get settingsCheckingServices;

  /// No description provided for @settingsSecurityUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Security status unavailable'**
  String get settingsSecurityUnavailable;

  /// No description provided for @settingsLocalRuntimeConnected.
  ///
  /// In en, this message translates to:
  /// **'Local runtime connected'**
  String get settingsLocalRuntimeConnected;

  /// No description provided for @settingsCredentialStorageAvailable.
  ///
  /// In en, this message translates to:
  /// **'Provider credential storage available'**
  String get settingsCredentialStorageAvailable;

  /// No description provided for @settingsCredentialStorageUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Provider credential storage unavailable'**
  String get settingsCredentialStorageUnavailable;

  /// No description provided for @settingsAutomaticBackupAvailable.
  ///
  /// In en, this message translates to:
  /// **'Automatic backup available'**
  String get settingsAutomaticBackupAvailable;

  /// No description provided for @settingsAutomaticBackupUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Automatic backup unavailable'**
  String get settingsAutomaticBackupUnavailable;

  /// No description provided for @settingsRecoveryPointsDescription.
  ///
  /// In en, this message translates to:
  /// **'Local recovery points are managed by the native backup engine.'**
  String get settingsRecoveryPointsDescription;

  /// No description provided for @settingsCheckingBackup.
  ///
  /// In en, this message translates to:
  /// **'Checking backup…'**
  String get settingsCheckingBackup;

  /// No description provided for @settingsCheckLocalBackup.
  ///
  /// In en, this message translates to:
  /// **'Check local backup'**
  String get settingsCheckLocalBackup;

  /// No description provided for @settingsCheckBackupTitle.
  ///
  /// In en, this message translates to:
  /// **'Check local backup?'**
  String get settingsCheckBackupTitle;

  /// No description provided for @settingsCheckBackupDescription.
  ///
  /// In en, this message translates to:
  /// **'FINISHLINE will use its existing automatic backup policy. If a new recovery point is needed, it will create and verify one before applying the configured retention policy.'**
  String get settingsCheckBackupDescription;

  /// No description provided for @settingsCheckBackup.
  ///
  /// In en, this message translates to:
  /// **'Check backup'**
  String get settingsCheckBackup;

  /// No description provided for @settingsBackupCreated.
  ///
  /// In en, this message translates to:
  /// **'A new verified local backup was created.'**
  String get settingsBackupCreated;

  /// No description provided for @settingsBackupNotRequired.
  ///
  /// In en, this message translates to:
  /// **'No new daily backup was required.'**
  String get settingsBackupNotRequired;

  /// No description provided for @settingsPortableRecovery.
  ///
  /// In en, this message translates to:
  /// **'Portable recovery'**
  String get settingsPortableRecovery;

  /// No description provided for @settingsPortableRecoveryDescription.
  ///
  /// In en, this message translates to:
  /// **'Portable archive import and profile activation require a dedicated protected recovery flow. They are not yet available from this screen.'**
  String get settingsPortableRecoveryDescription;

  /// No description provided for @settingsBackupRecovery.
  ///
  /// In en, this message translates to:
  /// **'Backup and recovery'**
  String get settingsBackupRecovery;

  /// No description provided for @settingsBackupDescription.
  ///
  /// In en, this message translates to:
  /// **'Protect your work with portable encrypted backups. Recover into a separate profile without replacing the existing database.'**
  String get settingsBackupDescription;

  /// No description provided for @settingsExportBackup.
  ///
  /// In en, this message translates to:
  /// **'Export backup'**
  String get settingsExportBackup;

  /// No description provided for @settingsRestoreBackup.
  ///
  /// In en, this message translates to:
  /// **'Restore backup'**
  String get settingsRestoreBackup;

  /// No description provided for @settingsManageProfiles.
  ///
  /// In en, this message translates to:
  /// **'Manage profiles'**
  String get settingsManageProfiles;

  /// No description provided for @settingsBackupDisconnected.
  ///
  /// In en, this message translates to:
  /// **'Connect the local vault to create a backup. Recovery remains available when disconnected.'**
  String get settingsBackupDisconnected;

  /// No description provided for @settingsNativeRuntime.
  ///
  /// In en, this message translates to:
  /// **'Native runtime'**
  String get settingsNativeRuntime;

  /// No description provided for @settingsRuntimeOpening.
  ///
  /// In en, this message translates to:
  /// **'Opening local workspace…'**
  String get settingsRuntimeOpening;

  /// No description provided for @settingsRuntimeClosing.
  ///
  /// In en, this message translates to:
  /// **'Closing local workspace safely…'**
  String get settingsRuntimeClosing;

  /// No description provided for @settingsRuntimeDisconnected.
  ///
  /// In en, this message translates to:
  /// **'Workspace disconnected'**
  String get settingsRuntimeDisconnected;

  /// No description provided for @settingsRuntimeConnectDescription.
  ///
  /// In en, this message translates to:
  /// **'Connect to your local FINISHLINE engine.'**
  String get settingsRuntimeConnectDescription;

  /// No description provided for @settingsConnectRuntime.
  ///
  /// In en, this message translates to:
  /// **'Connect native runtime'**
  String get settingsConnectRuntime;

  /// No description provided for @settingsConnectionFailed.
  ///
  /// In en, this message translates to:
  /// **'Connection failed'**
  String get settingsConnectionFailed;

  /// No description provided for @settingsWorkspaceOpenFailed.
  ///
  /// In en, this message translates to:
  /// **'The local workspace could not be opened.'**
  String get settingsWorkspaceOpenFailed;

  /// No description provided for @settingsRuntimeCleanup.
  ///
  /// In en, this message translates to:
  /// **'Runtime cleanup must succeed before another connection can be attempted.'**
  String get settingsRuntimeCleanup;

  /// No description provided for @settingsRetryConnection.
  ///
  /// In en, this message translates to:
  /// **'Retry connection'**
  String get settingsRetryConnection;

  /// No description provided for @settingsResetConnection.
  ///
  /// In en, this message translates to:
  /// **'Reset connection'**
  String get settingsResetConnection;

  /// No description provided for @settingsNativeRuntimeConnected.
  ///
  /// In en, this message translates to:
  /// **'Native runtime connected'**
  String get settingsNativeRuntimeConnected;

  /// No description provided for @settingsProtocolVersion.
  ///
  /// In en, this message translates to:
  /// **'Protocol version'**
  String get settingsProtocolVersion;

  /// No description provided for @settingsSupportedOperations.
  ///
  /// In en, this message translates to:
  /// **'Supported operations'**
  String get settingsSupportedOperations;

  /// No description provided for @settingsConcurrencyLimit.
  ///
  /// In en, this message translates to:
  /// **'Backend concurrency limit'**
  String get settingsConcurrencyLimit;

  /// No description provided for @settingsNativeOperations.
  ///
  /// In en, this message translates to:
  /// **'Available native operations'**
  String get settingsNativeOperations;

  /// No description provided for @settingsDisconnect.
  ///
  /// In en, this message translates to:
  /// **'Disconnect'**
  String get settingsDisconnect;

  /// No description provided for @settingsOperationFailed.
  ///
  /// In en, this message translates to:
  /// **'The operation could not be completed.'**
  String get settingsOperationFailed;

  /// No description provided for @settingsInvalidInput.
  ///
  /// In en, this message translates to:
  /// **'The submitted values are invalid. Review the fields and constraints.'**
  String get settingsInvalidInput;

  /// No description provided for @settingsOperationConflict.
  ///
  /// In en, this message translates to:
  /// **'The record changed. Reload and review the current state before trying again.'**
  String get settingsOperationConflict;

  /// No description provided for @settingsOperationUnavailable.
  ///
  /// In en, this message translates to:
  /// **'The current state does not allow this operation.'**
  String get settingsOperationUnavailable;

  /// No description provided for @settingsRecordUnavailable.
  ///
  /// In en, this message translates to:
  /// **'The record no longer exists or is unavailable.'**
  String get settingsRecordUnavailable;

  /// No description provided for @settingsRuntimeUpdateRequired.
  ///
  /// In en, this message translates to:
  /// **'Update the native FINISHLINE library to use this operation.'**
  String get settingsRuntimeUpdateRequired;

  /// No description provided for @settingsConnectionChanged.
  ///
  /// In en, this message translates to:
  /// **'The local connection changed. Reload before retrying.'**
  String get settingsConnectionChanged;

  /// No description provided for @settingsInvalidApiKey.
  ///
  /// In en, this message translates to:
  /// **'Enter a valid API key.'**
  String get settingsInvalidApiKey;

  /// No description provided for @diagnosticClosed.
  ///
  /// In en, this message translates to:
  /// **'Closed'**
  String get diagnosticClosed;

  /// No description provided for @diagnosticNoOpenTasks.
  ///
  /// In en, this message translates to:
  /// **'No open tasks'**
  String get diagnosticNoOpenTasks;

  /// No description provided for @diagnosticElapsedOpen.
  ///
  /// In en, this message translates to:
  /// **'Target passed with unfinished work'**
  String get diagnosticElapsedOpen;

  /// No description provided for @diagnosticUnknownAvailability.
  ///
  /// In en, this message translates to:
  /// **'Availability unknown'**
  String get diagnosticUnknownAvailability;

  /// No description provided for @diagnosticNoShortfall.
  ///
  /// In en, this message translates to:
  /// **'No capacity shortfall detected'**
  String get diagnosticNoShortfall;

  /// No description provided for @diagnosticShortfall.
  ///
  /// In en, this message translates to:
  /// **'Estimated capacity shortfall'**
  String get diagnosticShortfall;

  /// No description provided for @diagnosticReservation.
  ///
  /// In en, this message translates to:
  /// **'Existing commitments may limit capacity'**
  String get diagnosticReservation;

  /// No description provided for @diagnosticBeforeStart.
  ///
  /// In en, this message translates to:
  /// **'Before the planned start'**
  String get diagnosticBeforeStart;

  /// No description provided for @diagnosticNoEligible.
  ///
  /// In en, this message translates to:
  /// **'No verified task is eligible to start'**
  String get diagnosticNoEligible;

  /// No description provided for @diagnosticScheduled.
  ///
  /// In en, this message translates to:
  /// **'Scheduled'**
  String get diagnosticScheduled;

  /// No description provided for @diagnosticDependency.
  ///
  /// In en, this message translates to:
  /// **'Blocked by a prerequisite'**
  String get diagnosticDependency;

  /// No description provided for @diagnosticMissingDuration.
  ///
  /// In en, this message translates to:
  /// **'Missing duration estimate'**
  String get diagnosticMissingDuration;

  /// No description provided for @diagnosticZeroDuration.
  ///
  /// In en, this message translates to:
  /// **'No time block required'**
  String get diagnosticZeroDuration;

  /// No description provided for @diagnosticNoCapacity.
  ///
  /// In en, this message translates to:
  /// **'No continuous time available'**
  String get diagnosticNoCapacity;

  /// No description provided for @diagnosticDeadline.
  ///
  /// In en, this message translates to:
  /// **'Deadline prevents scheduling'**
  String get diagnosticDeadline;

  /// No description provided for @diagnosticPredecessor.
  ///
  /// In en, this message translates to:
  /// **'Prerequisite has not been scheduled'**
  String get diagnosticPredecessor;

  /// No description provided for @diagnosticExternal.
  ///
  /// In en, this message translates to:
  /// **'External dependency is unverified'**
  String get diagnosticExternal;

  /// No description provided for @diagnosticTiming.
  ///
  /// In en, this message translates to:
  /// **'Prerequisite timing is unverified'**
  String get diagnosticTiming;

  /// No description provided for @diagnosticExplicit.
  ///
  /// In en, this message translates to:
  /// **'Time already reserved'**
  String get diagnosticExplicit;

  /// No description provided for @diagnosticPreparation.
  ///
  /// In en, this message translates to:
  /// **'Preparation is still required'**
  String get diagnosticPreparation;

  /// No description provided for @diagnosticHorizon.
  ///
  /// In en, this message translates to:
  /// **'Outside the planning window'**
  String get diagnosticHorizon;

  /// No description provided for @diagnosticRemainingUnknown.
  ///
  /// In en, this message translates to:
  /// **'Remaining effort is unknown'**
  String get diagnosticRemainingUnknown;

  /// No description provided for @diagnosticTaskCompleted.
  ///
  /// In en, this message translates to:
  /// **'Task completed'**
  String get diagnosticTaskCompleted;

  /// No description provided for @diagnosticTaskCancelled.
  ///
  /// In en, this message translates to:
  /// **'Task cancelled'**
  String get diagnosticTaskCancelled;

  /// No description provided for @diagnosticTaskHeld.
  ///
  /// In en, this message translates to:
  /// **'Task on hold'**
  String get diagnosticTaskHeld;

  /// No description provided for @diagnosticTaskArchived.
  ///
  /// In en, this message translates to:
  /// **'Task archived'**
  String get diagnosticTaskArchived;

  /// No description provided for @diagnosticPriority.
  ///
  /// In en, this message translates to:
  /// **'Stored task priority'**
  String get diagnosticPriority;

  /// No description provided for @diagnosticImportance.
  ///
  /// In en, this message translates to:
  /// **'Importance'**
  String get diagnosticImportance;

  /// No description provided for @diagnosticUrgency.
  ///
  /// In en, this message translates to:
  /// **'Urgency'**
  String get diagnosticUrgency;

  /// No description provided for @diagnosticGoal.
  ///
  /// In en, this message translates to:
  /// **'Goal contribution'**
  String get diagnosticGoal;

  /// No description provided for @diagnosticRisk.
  ///
  /// In en, this message translates to:
  /// **'Delay risk'**
  String get diagnosticRisk;

  /// No description provided for @diagnosticSlack.
  ///
  /// In en, this message translates to:
  /// **'Deadline flexibility'**
  String get diagnosticSlack;

  /// No description provided for @diagnosticEnergy.
  ///
  /// In en, this message translates to:
  /// **'Energy suitability'**
  String get diagnosticEnergy;

  /// No description provided for @diagnosticContext.
  ///
  /// In en, this message translates to:
  /// **'Context suitability'**
  String get diagnosticContext;

  /// No description provided for @diagnosticEnergyMismatch.
  ///
  /// In en, this message translates to:
  /// **'Energy mismatch'**
  String get diagnosticEnergyMismatch;

  /// No description provided for @diagnosticEnergyNeutral.
  ///
  /// In en, this message translates to:
  /// **'Neutral energy fit'**
  String get diagnosticEnergyNeutral;

  /// No description provided for @diagnosticEnergyMatch.
  ///
  /// In en, this message translates to:
  /// **'Energy match'**
  String get diagnosticEnergyMatch;

  /// No description provided for @diagnosticContextSwitch.
  ///
  /// In en, this message translates to:
  /// **'Context switch required'**
  String get diagnosticContextSwitch;

  /// No description provided for @diagnosticContextNeutral.
  ///
  /// In en, this message translates to:
  /// **'Neutral context fit'**
  String get diagnosticContextNeutral;

  /// No description provided for @diagnosticContextContinues.
  ///
  /// In en, this message translates to:
  /// **'Current context continues'**
  String get diagnosticContextContinues;

  /// No description provided for @diagnosticDeadlineShortfall.
  ///
  /// In en, this message translates to:
  /// **'Insufficient time before the deadline'**
  String get diagnosticDeadlineShortfall;

  /// No description provided for @diagnosticNoSlack.
  ///
  /// In en, this message translates to:
  /// **'No deadline flexibility'**
  String get diagnosticNoSlack;

  /// No description provided for @diagnosticWithinHour.
  ///
  /// In en, this message translates to:
  /// **'Less than one hour of flexibility'**
  String get diagnosticWithinHour;

  /// No description provided for @diagnosticWithinFour.
  ///
  /// In en, this message translates to:
  /// **'Within four hours of flexibility'**
  String get diagnosticWithinFour;

  /// No description provided for @diagnosticAboveFour.
  ///
  /// In en, this message translates to:
  /// **'More than four hours of flexibility'**
  String get diagnosticAboveFour;

  /// No description provided for @diagnosticWithinRange.
  ///
  /// In en, this message translates to:
  /// **'Within target range'**
  String get diagnosticWithinRange;

  /// No description provided for @diagnosticBelowRange.
  ///
  /// In en, this message translates to:
  /// **'Below target range'**
  String get diagnosticBelowRange;

  /// No description provided for @diagnosticAboveRange.
  ///
  /// In en, this message translates to:
  /// **'Above target range'**
  String get diagnosticAboveRange;

  /// No description provided for @diagnosticUntranslated.
  ///
  /// In en, this message translates to:
  /// **'Additional diagnostic information is available in its original language.'**
  String get diagnosticUntranslated;

  /// No description provided for @diagnosticOriginal.
  ///
  /// In en, this message translates to:
  /// **'View original evidence'**
  String get diagnosticOriginal;

  /// No description provided for @diagnosticContinue.
  ///
  /// In en, this message translates to:
  /// **'Verify current prerequisites, then continue this task.'**
  String get diagnosticContinue;

  /// No description provided for @diagnosticZeroReview.
  ///
  /// In en, this message translates to:
  /// **'Review completion requirements; zero remaining effort is not automatic task completion.'**
  String get diagnosticZeroReview;

  /// No description provided for @diagnosticRecoverFocus.
  ///
  /// In en, this message translates to:
  /// **'Recover the expired focus lease and review recorded effort before starting other work.'**
  String get diagnosticRecoverFocus;

  /// No description provided for @diagnosticActiveFocus.
  ///
  /// In en, this message translates to:
  /// **'Review the active focus session; continue or close it based on actual progress.'**
  String get diagnosticActiveFocus;

  /// No description provided for @diagnosticSwitchFocus.
  ///
  /// In en, this message translates to:
  /// **'Resolve the existing active focus session before switching to this task.'**
  String get diagnosticSwitchFocus;

  /// No description provided for @diagnosticConfirmWork.
  ///
  /// In en, this message translates to:
  /// **'Confirm estimates for untouched work and explicit remaining effort for started work.'**
  String get diagnosticConfirmWork;

  /// No description provided for @diagnosticMilestones.
  ///
  /// In en, this message translates to:
  /// **'Milestones have elapsed targets or a recorded missed status.'**
  String get diagnosticMilestones;

  /// No description provided for @diagnosticMilestonesReview.
  ///
  /// In en, this message translates to:
  /// **'Review milestone evidence and the related unfinished work.'**
  String get diagnosticMilestonesReview;

  /// No description provided for @diagnosticDeliverables.
  ///
  /// In en, this message translates to:
  /// **'Deliverables have a recorded rejected status.'**
  String get diagnosticDeliverables;

  /// No description provided for @diagnosticDeliverablesReview.
  ///
  /// In en, this message translates to:
  /// **'Inspect their acceptance criteria and determine the required corrective work.'**
  String get diagnosticDeliverablesReview;

  /// No description provided for @diagnosticOutcomes.
  ///
  /// In en, this message translates to:
  /// **'No tasks remain open, but project outcomes still need verification.'**
  String get diagnosticOutcomes;

  /// No description provided for @diagnosticOutcomesReview.
  ///
  /// In en, this message translates to:
  /// **'Review milestone completion and deliverable acceptance before completing the project.'**
  String get diagnosticOutcomesReview;

  /// No description provided for @diagnosticTargetPassed.
  ///
  /// In en, this message translates to:
  /// **'The project target elapsed while tasks remain open.'**
  String get diagnosticTargetPassed;

  /// No description provided for @diagnosticTargetReview.
  ///
  /// In en, this message translates to:
  /// **'Review the outstanding work and explicitly revise or close the project.'**
  String get diagnosticTargetReview;

  /// No description provided for @diagnosticCapacityExceeded.
  ///
  /// In en, this message translates to:
  /// **'Known leaf estimates exceed all calendar-free time before the target, even before other projects compete for it.'**
  String get diagnosticCapacityExceeded;

  /// No description provided for @diagnosticCapacityReview.
  ///
  /// In en, this message translates to:
  /// **'Review estimates, scope, working availability or the target date.'**
  String get diagnosticCapacityReview;

  /// No description provided for @diagnosticReserved.
  ///
  /// In en, this message translates to:
  /// **'Known leaf estimates exceed unreserved time, but existing commitments may cover some work.'**
  String get diagnosticReserved;

  /// No description provided for @diagnosticReservedReview.
  ///
  /// In en, this message translates to:
  /// **'Inspect commitment allocations before adding or moving work.'**
  String get diagnosticReservedReview;

  /// No description provided for @diagnosticParent.
  ///
  /// In en, this message translates to:
  /// **'Open parent tasks may contain independent work; their estimates are excluded from the leaf total.'**
  String get diagnosticParent;

  /// No description provided for @diagnosticParentReview.
  ///
  /// In en, this message translates to:
  /// **'Clarify which work belongs to children and which belongs to the parent.'**
  String get diagnosticParentReview;

  /// No description provided for @diagnosticExternalTiming.
  ///
  /// In en, this message translates to:
  /// **'External or positive-lag prerequisites cannot be verified from the local dependency state alone.'**
  String get diagnosticExternalTiming;

  /// No description provided for @diagnosticExternalReview.
  ///
  /// In en, this message translates to:
  /// **'Verify the prerequisite states and elapsed lag before starting or finishing dependent work.'**
  String get diagnosticExternalReview;

  /// No description provided for @diagnosticNoLeaf.
  ///
  /// In en, this message translates to:
  /// **'No open leaf is currently eligible under the verified start gates.'**
  String get diagnosticNoLeaf;

  /// No description provided for @diagnosticNoLeafReview.
  ///
  /// In en, this message translates to:
  /// **'Inspect blocked dependencies, held tasks or parent completion requirements.'**
  String get diagnosticNoLeafReview;

  /// No description provided for @diagnosticAvailability.
  ///
  /// In en, this message translates to:
  /// **'No active availability rules are recorded.'**
  String get diagnosticAvailability;

  /// No description provided for @diagnosticAvailabilityReview.
  ///
  /// In en, this message translates to:
  /// **'Define working availability before judging calendar feasibility.'**
  String get diagnosticAvailabilityReview;

  /// No description provided for @diagnosticCancelledDependency.
  ///
  /// In en, this message translates to:
  /// **'A cancelled predecessor still blocks this task.'**
  String get diagnosticCancelledDependency;

  /// No description provided for @diagnosticCancelledReview.
  ///
  /// In en, this message translates to:
  /// **'Review the dependency and revise it only after confirming the prerequisite is no longer required.'**
  String get diagnosticCancelledReview;

  /// No description provided for @diagnosticFlexibleExpired.
  ///
  /// In en, this message translates to:
  /// **'The recorded flexible adjustment boundary elapsed with this task still open.'**
  String get diagnosticFlexibleExpired;

  /// No description provided for @diagnosticFlexibleReview.
  ///
  /// In en, this message translates to:
  /// **'Review the remaining work and explicitly renegotiate the boundary if needed.'**
  String get diagnosticFlexibleReview;

  /// No description provided for @diagnosticHardCapacity.
  ///
  /// In en, this message translates to:
  /// **'The task estimate exceeds all calendar-free time before its hard deadline.'**
  String get diagnosticHardCapacity;

  /// No description provided for @diagnosticHardReview.
  ///
  /// In en, this message translates to:
  /// **'Review scope, estimate and the deadline; inspect any prerequisite work.'**
  String get diagnosticHardReview;

  /// No description provided for @diagnosticDueCommitments.
  ///
  /// In en, this message translates to:
  /// **'Due commitments remain unresolved.'**
  String get diagnosticDueCommitments;

  /// No description provided for @diagnosticDueReview.
  ///
  /// In en, this message translates to:
  /// **'Inspect linked active focus; reconcile eligible expired commitments.'**
  String get diagnosticDueReview;

  /// No description provided for @diagnosticSetbacks.
  ///
  /// In en, this message translates to:
  /// **'Repeated missed or postponed commitments occurred in the lookback window after the latest accountability review.'**
  String get diagnosticSetbacks;

  /// No description provided for @diagnosticSetbacksReview.
  ///
  /// In en, this message translates to:
  /// **'Review constraints and confirm remaining effort before making another commitment.'**
  String get diagnosticSetbacksReview;

  /// No description provided for @diagnosticObstacles.
  ///
  /// In en, this message translates to:
  /// **'Multiple recent session reviews reported blocked work.'**
  String get diagnosticObstacles;

  /// No description provided for @diagnosticObstaclesReview.
  ///
  /// In en, this message translates to:
  /// **'Inspect recorded obstacles; verify whether they still apply.'**
  String get diagnosticObstaclesReview;

  /// No description provided for @diagnosticReviewGap.
  ///
  /// In en, this message translates to:
  /// **'Recent ended sessions have no explicit review.'**
  String get diagnosticReviewGap;

  /// No description provided for @diagnosticReviewGapAction.
  ///
  /// In en, this message translates to:
  /// **'Record confirmed effort, outcome and remaining work.'**
  String get diagnosticReviewGapAction;

  /// No description provided for @diagnosticCritical.
  ///
  /// In en, this message translates to:
  /// **'The optimistic remaining dependency duration exceeds elapsed time before the target.'**
  String get diagnosticCritical;

  /// No description provided for @diagnosticCriticalReview.
  ///
  /// In en, this message translates to:
  /// **'Review dependency order, durations and target feasibility.'**
  String get diagnosticCriticalReview;

  /// No description provided for @diagnosticPortfolio.
  ///
  /// In en, this message translates to:
  /// **'Portfolio includes non-archived planning, active and on-hold projects; selected by stored priority then UUID. Individual project detail can include closed projects.'**
  String get diagnosticPortfolio;

  /// No description provided for @diagnosticGlobalCounts.
  ///
  /// In en, this message translates to:
  /// **'Task and capture counts are global, including tasks outside selected projects.'**
  String get diagnosticGlobalCounts;

  /// No description provided for @diagnosticWorkloadMethod.
  ///
  /// In en, this message translates to:
  /// **'Workload sums known leaf-task estimates only. Open parent work, unverified remaining effort and missing estimates make the total incomplete.'**
  String get diagnosticWorkloadMethod;

  /// No description provided for @diagnosticEffortMethod.
  ///
  /// In en, this message translates to:
  /// **'Remaining effort comes from the latest trustworthy explicit focus review, or an untouched ready task\'s stored estimate. It is never inferred from elapsed time.'**
  String get diagnosticEffortMethod;

  /// No description provided for @diagnosticGraphMethod.
  ///
  /// In en, this message translates to:
  /// **'Graph eligibility verifies stored local dependency states, not all external requirements. External predecessors and positive lag timing remain unverified.'**
  String get diagnosticGraphMethod;

  /// No description provided for @diagnosticDeadlineMethod.
  ///
  /// In en, this message translates to:
  /// **'Deadline influence propagates backward through currently blocking local dependency chains. It is not an approved schedule.'**
  String get diagnosticDeadlineMethod;

  /// No description provided for @diagnosticCapacityMethod.
  ///
  /// In en, this message translates to:
  /// **'Calendar-free capacity is shared across projects; unreserved capacity also subtracts explicit commitments. Neither is a project allocation or a completion guarantee.'**
  String get diagnosticCapacityMethod;

  /// No description provided for @diagnosticCriticalMethod.
  ///
  /// In en, this message translates to:
  /// **'Critical path is the optimistic dependency-only duration of remaining work, not a personal calendar forecast.'**
  String get diagnosticCriticalMethod;

  /// No description provided for @diagnosticIntervalMethod.
  ///
  /// In en, this message translates to:
  /// **'Intervals use elapsed 24-hour lookback and horizon days; date-only deadlines end at next midnight in the project time zone.'**
  String get diagnosticIntervalMethod;

  /// No description provided for @diagnosticAdvisoryMethod.
  ///
  /// In en, this message translates to:
  /// **'All recommendations are advisory. No AI models, automatic writes or invented productivity scores.'**
  String get diagnosticAdvisoryMethod;

  /// No description provided for @diagnosticMissingEstimate.
  ///
  /// In en, this message translates to:
  /// **'This Task has no usable duration estimate.'**
  String get diagnosticMissingEstimate;

  /// No description provided for @diagnosticMissingEstimateReview.
  ///
  /// In en, this message translates to:
  /// **'Enter a likely duration, or a minimum, likely, and maximum estimate.'**
  String get diagnosticMissingEstimateReview;

  /// No description provided for @diagnosticStartedUnknown.
  ///
  /// In en, this message translates to:
  /// **'Work has started and the remaining effort is unknown.'**
  String get diagnosticStartedUnknown;

  /// No description provided for @diagnosticStartedReview.
  ///
  /// In en, this message translates to:
  /// **'Review what is already complete and estimate the remaining work.'**
  String get diagnosticStartedReview;

  /// No description provided for @diagnosticPrerequisite.
  ///
  /// In en, this message translates to:
  /// **'A prerequisite prevents this placement.'**
  String get diagnosticPrerequisite;

  /// No description provided for @diagnosticPrerequisiteReview.
  ///
  /// In en, this message translates to:
  /// **'Resolve the prerequisite or consider eligible work on another branch.'**
  String get diagnosticPrerequisiteReview;

  /// No description provided for @diagnosticNoWindow.
  ///
  /// In en, this message translates to:
  /// **'No working window applies in this planning horizon.'**
  String get diagnosticNoWindow;

  /// No description provided for @diagnosticNoWindowReview.
  ///
  /// In en, this message translates to:
  /// **'Choose a date covered by an availability rule, or review your working hours.'**
  String get diagnosticNoWindowReview;

  /// No description provided for @diagnosticBusyWindow.
  ///
  /// In en, this message translates to:
  /// **'Calendar blocks occupy all working time in this horizon.'**
  String get diagnosticBusyWindow;

  /// No description provided for @diagnosticBusyReview.
  ///
  /// In en, this message translates to:
  /// **'Choose another working window or review the calendar commitments.'**
  String get diagnosticBusyReview;

  /// No description provided for @diagnosticAllocated.
  ///
  /// In en, this message translates to:
  /// **'Earlier placements used all available working time.'**
  String get diagnosticAllocated;

  /// No description provided for @diagnosticAllocatedReview.
  ///
  /// In en, this message translates to:
  /// **'Review the allocation order or extend the planning horizon.'**
  String get diagnosticAllocatedReview;

  /// No description provided for @diagnosticPreviewDeadline.
  ///
  /// In en, this message translates to:
  /// **'The earliest placement found under the current constraints finishes after the deadline.'**
  String get diagnosticPreviewDeadline;

  /// No description provided for @diagnosticPreviewDeadlineReview.
  ///
  /// In en, this message translates to:
  /// **'Look for earlier capacity, reduce scope, or review whether the deadline can move.'**
  String get diagnosticPreviewDeadlineReview;

  /// No description provided for @diagnosticPendingPreparation.
  ///
  /// In en, this message translates to:
  /// **'Required preparation is still pending.'**
  String get diagnosticPendingPreparation;

  /// No description provided for @diagnosticPendingPreparationReview.
  ///
  /// In en, this message translates to:
  /// **'Review the Task\'s requirements and complete or confirm the outstanding prerequisite.'**
  String get diagnosticPendingPreparationReview;

  /// No description provided for @diagnosticOutsideWindow.
  ///
  /// In en, this message translates to:
  /// **'The earliest permitted point falls outside this horizon.'**
  String get diagnosticOutsideWindow;

  /// No description provided for @diagnosticOutsideWindowReview.
  ///
  /// In en, this message translates to:
  /// **'Preview a horizon that includes the permitted time.'**
  String get diagnosticOutsideWindowReview;

  /// No description provided for @diagnosticExistingReservation.
  ///
  /// In en, this message translates to:
  /// **'Explicit execution time is already reserved for this Task.'**
  String get diagnosticExistingReservation;

  /// No description provided for @diagnosticExistingReservationReview.
  ///
  /// In en, this message translates to:
  /// **'Review or postpone the existing commitment explicitly before allocating it again.'**
  String get diagnosticExistingReservationReview;

  /// No description provided for @diagnosticUnverifiedTiming.
  ///
  /// In en, this message translates to:
  /// **'The prerequisite timing needed for this placement is unverified.'**
  String get diagnosticUnverifiedTiming;

  /// No description provided for @diagnosticUnverifiedTimingReview.
  ///
  /// In en, this message translates to:
  /// **'Verify the predecessor\'s actual timing before committing to a start.'**
  String get diagnosticUnverifiedTimingReview;

  /// No description provided for @evDashboard.
  ///
  /// In en, this message translates to:
  /// **'Dashboard unavailable'**
  String get evDashboard;

  /// No description provided for @evWhy.
  ///
  /// In en, this message translates to:
  /// **'Why this task?'**
  String get evWhy;

  /// No description provided for @evOrder.
  ///
  /// In en, this message translates to:
  /// **'First suggestion in portfolio order. Other projects may have higher priorities.'**
  String get evOrder;

  /// No description provided for @evRemaining.
  ///
  /// In en, this message translates to:
  /// **'Remaining effort'**
  String get evRemaining;

  /// No description provided for @evDependents.
  ///
  /// In en, this message translates to:
  /// **'Directly blocked tasks'**
  String get evDependents;

  /// No description provided for @evInfluence.
  ///
  /// In en, this message translates to:
  /// **'Deadline influence'**
  String get evInfluence;

  /// No description provided for @evLease.
  ///
  /// In en, this message translates to:
  /// **'Session lease expires'**
  String get evLease;

  /// No description provided for @evRecent.
  ///
  /// In en, this message translates to:
  /// **'Recent focus sessions'**
  String get evRecent;

  /// No description provided for @evNoHistory.
  ///
  /// In en, this message translates to:
  /// **'No recent sessions returned.'**
  String get evNoHistory;

  /// No description provided for @evHistoryHint.
  ///
  /// In en, this message translates to:
  /// **'Today’s total uses recorded focus time. Recent sessions can include earlier days.'**
  String get evHistoryHint;

  /// No description provided for @evNoDue.
  ///
  /// In en, this message translates to:
  /// **'No open tasks due in this window.'**
  String get evNoDue;

  /// No description provided for @evWindow.
  ///
  /// In en, this message translates to:
  /// **'Due today or in the next two days, excluding overdue tasks.'**
  String get evWindow;

  /// No description provided for @evStandalone.
  ///
  /// In en, this message translates to:
  /// **'Standalone open tasks'**
  String get evStandalone;

  /// No description provided for @evWorkHint.
  ///
  /// In en, this message translates to:
  /// **'Archived tasks are excluded. A ready task may still have dependencies.'**
  String get evWorkHint;

  /// No description provided for @evElapsed.
  ///
  /// In en, this message translates to:
  /// **'Awaiting resolution'**
  String get evElapsed;

  /// No description provided for @evMissed.
  ///
  /// In en, this message translates to:
  /// **'Recorded missed'**
  String get evMissed;

  /// No description provided for @evNoCommitments.
  ///
  /// In en, this message translates to:
  /// **'No matching commitments.'**
  String get evNoCommitments;

  /// No description provided for @evLimited.
  ///
  /// In en, this message translates to:
  /// **'Only part of the available evidence is shown.'**
  String get evLimited;

  /// No description provided for @evPeriod.
  ///
  /// In en, this message translates to:
  /// **'Upcoming commitments use the planning window. Missed commitments use the review period.'**
  String get evPeriod;

  /// No description provided for @evFree.
  ///
  /// In en, this message translates to:
  /// **'Free calendar time'**
  String get evFree;

  /// No description provided for @evAvailable.
  ///
  /// In en, this message translates to:
  /// **'Unreserved time'**
  String get evAvailable;

  /// No description provided for @evUnconfigured.
  ///
  /// In en, this message translates to:
  /// **'Set availability to estimate capacity. Available time is currently unknown.'**
  String get evUnconfigured;

  /// No description provided for @evShared.
  ///
  /// In en, this message translates to:
  /// **'Capacity is shared across projects and does not guarantee completion.'**
  String get evShared;

  /// No description provided for @evThrough.
  ///
  /// In en, this message translates to:
  /// **'Through'**
  String get evThrough;

  /// No description provided for @evOpen.
  ///
  /// In en, this message translates to:
  /// **'Open'**
  String get evOpen;

  /// No description provided for @evEligible.
  ///
  /// In en, this message translates to:
  /// **'Eligible to start'**
  String get evEligible;

  /// No description provided for @evStartBlocked.
  ///
  /// In en, this message translates to:
  /// **'Start blocked'**
  String get evStartBlocked;

  /// No description provided for @evFinishBlocked.
  ///
  /// In en, this message translates to:
  /// **'Finish blocked'**
  String get evFinishBlocked;

  /// No description provided for @evTiming.
  ///
  /// In en, this message translates to:
  /// **'Timing unverified'**
  String get evTiming;

  /// No description provided for @evLeaf.
  ///
  /// In en, this message translates to:
  /// **'Known remaining subtask effort'**
  String get evLeaf;

  /// No description provided for @evIncomplete.
  ///
  /// In en, this message translates to:
  /// **'Workload incomplete'**
  String get evIncomplete;

  /// No description provided for @evUnknownEffort.
  ///
  /// In en, this message translates to:
  /// **'Tasks without estimates'**
  String get evUnknownEffort;

  /// No description provided for @evContainers.
  ///
  /// In en, this message translates to:
  /// **'Open parent tasks'**
  String get evContainers;

  /// No description provided for @evOverdueMilestones.
  ///
  /// In en, this message translates to:
  /// **'Overdue milestones'**
  String get evOverdueMilestones;

  /// No description provided for @evMissedMilestones.
  ///
  /// In en, this message translates to:
  /// **'Missed milestones'**
  String get evMissedMilestones;

  /// No description provided for @evRejected.
  ///
  /// In en, this message translates to:
  /// **'Rejected deliverables'**
  String get evRejected;

  /// No description provided for @evFindings.
  ///
  /// In en, this message translates to:
  /// **'Review supporting findings'**
  String get evFindings;

  /// No description provided for @evPreview.
  ///
  /// In en, this message translates to:
  /// **'Preview schedule'**
  String get evPreview;

  /// No description provided for @evNoGoals.
  ///
  /// In en, this message translates to:
  /// **'No goals available.'**
  String get evNoGoals;

  /// No description provided for @evNoMetrics.
  ///
  /// In en, this message translates to:
  /// **'No quantitative metrics configured.'**
  String get evNoMetrics;

  /// No description provided for @evMethod.
  ///
  /// In en, this message translates to:
  /// **'How these insights are calculated'**
  String get evMethod;

  /// No description provided for @evVersion.
  ///
  /// In en, this message translates to:
  /// **'Rules version'**
  String get evVersion;

  /// No description provided for @evSnapshot.
  ///
  /// In en, this message translates to:
  /// **'Commitments and goals are read separately from the dashboard snapshot.'**
  String get evSnapshot;

  /// No description provided for @evUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Evidence unavailable'**
  String get evUnavailable;

  /// No description provided for @evClose.
  ///
  /// In en, this message translates to:
  /// **'Close inspector'**
  String get evClose;

  /// No description provided for @evLikely.
  ///
  /// In en, this message translates to:
  /// **'Likely estimate'**
  String get evLikely;

  /// No description provided for @evMin.
  ///
  /// In en, this message translates to:
  /// **'Minimum estimate'**
  String get evMin;

  /// No description provided for @evMax.
  ///
  /// In en, this message translates to:
  /// **'Maximum estimate'**
  String get evMax;

  /// No description provided for @evRevision.
  ///
  /// In en, this message translates to:
  /// **'Task revision'**
  String get evRevision;

  /// No description provided for @evEstimateHint.
  ///
  /// In en, this message translates to:
  /// **'Stored estimates can differ from remaining effort.'**
  String get evEstimateHint;

  /// No description provided for @evProject.
  ///
  /// In en, this message translates to:
  /// **'Project evidence'**
  String get evProject;

  /// No description provided for @evGraph.
  ///
  /// In en, this message translates to:
  /// **'Current graph revision'**
  String get evGraph;

  /// No description provided for @evOldGraph.
  ///
  /// In en, this message translates to:
  /// **'Snapshot graph revision'**
  String get evOldGraph;

  /// No description provided for @evChanged.
  ///
  /// In en, this message translates to:
  /// **'The project has changed. Refresh the dashboard to update its assessment.'**
  String get evChanged;

  /// No description provided for @evPending.
  ///
  /// In en, this message translates to:
  /// **'Completion prerequisites are still pending.'**
  String get evPending;

  /// No description provided for @evRanked.
  ///
  /// In en, this message translates to:
  /// **'Eligible and ranked tasks'**
  String get evRanked;

  /// No description provided for @evRanking.
  ///
  /// In en, this message translates to:
  /// **'The local engine ranks eligible tasks. Check external prerequisites separately.'**
  String get evRanking;

  /// No description provided for @evExcluded.
  ///
  /// In en, this message translates to:
  /// **'Excluded tasks'**
  String get evExcluded;

  /// No description provided for @evNone.
  ///
  /// In en, this message translates to:
  /// **'No matching records.'**
  String get evNone;

  /// No description provided for @evReadOnly.
  ///
  /// In en, this message translates to:
  /// **'Read-only schedule preview'**
  String get evReadOnly;

  /// No description provided for @evPreviewHint.
  ///
  /// In en, this message translates to:
  /// **'This preview uses device time. It does not change your plan or add focus limits or buffers.'**
  String get evPreviewHint;

  /// No description provided for @evPlanned.
  ///
  /// In en, this message translates to:
  /// **'Planned work'**
  String get evPlanned;

  /// No description provided for @evScheduled.
  ///
  /// In en, this message translates to:
  /// **'Scheduled tasks'**
  String get evScheduled;

  /// No description provided for @evRemainingTime.
  ///
  /// In en, this message translates to:
  /// **'Remaining capacity'**
  String get evRemainingTime;

  /// No description provided for @evSuccess.
  ///
  /// In en, this message translates to:
  /// **'Success criteria'**
  String get evSuccess;

  /// No description provided for @evCurrent.
  ///
  /// In en, this message translates to:
  /// **'Current'**
  String get evCurrent;

  /// No description provided for @evTarget.
  ///
  /// In en, this message translates to:
  /// **'Target'**
  String get evTarget;

  /// No description provided for @evRange.
  ///
  /// In en, this message translates to:
  /// **'Target range'**
  String get evRange;

  /// No description provided for @evConfigure.
  ///
  /// In en, this message translates to:
  /// **'Configuration needed'**
  String get evConfigure;

  /// No description provided for @evRule.
  ///
  /// In en, this message translates to:
  /// **'Rule'**
  String get evRule;

  /// No description provided for @evEstimate.
  ///
  /// In en, this message translates to:
  /// **'Estimated time'**
  String get evEstimate;

  /// No description provided for @evShort.
  ///
  /// In en, this message translates to:
  /// **'Less than a minute'**
  String get evShort;

  /// No description provided for @evAttention.
  ///
  /// In en, this message translates to:
  /// **'Needs attention'**
  String get evAttention;

  /// No description provided for @evNeeded.
  ///
  /// In en, this message translates to:
  /// **'Evidence needed'**
  String get evNeeded;

  /// No description provided for @evHealthy.
  ///
  /// In en, this message translates to:
  /// **'No detected risk'**
  String get evHealthy;

  /// No description provided for @evOutside.
  ///
  /// In en, this message translates to:
  /// **'Outside the capacity window'**
  String get evOutside;

  /// No description provided for @evPlanning.
  ///
  /// In en, this message translates to:
  /// **'Planning'**
  String get evPlanning;

  /// No description provided for @evRunning.
  ///
  /// In en, this message translates to:
  /// **'Running'**
  String get evRunning;

  /// No description provided for @evPaused.
  ///
  /// In en, this message translates to:
  /// **'Paused'**
  String get evPaused;

  /// No description provided for @evEnded.
  ///
  /// In en, this message translates to:
  /// **'Ended'**
  String get evEnded;

  /// No description provided for @evInterrupted.
  ///
  /// In en, this message translates to:
  /// **'Interrupted'**
  String get evInterrupted;

  /// No description provided for @evShown.
  ///
  /// In en, this message translates to:
  /// **'Records shown'**
  String get evShown;

  /// No description provided for @evOmitted.
  ///
  /// In en, this message translates to:
  /// **'Omitted findings'**
  String get evOmitted;

  /// No description provided for @evFocusTotal.
  ///
  /// In en, this message translates to:
  /// **'Focus today'**
  String get evFocusTotal;

  /// No description provided for @evSource.
  ///
  /// In en, this message translates to:
  /// **'Original evidence'**
  String get evSource;

  /// No description provided for @evEstimated.
  ///
  /// In en, this message translates to:
  /// **'Confirm current remaining effort and prerequisites before scheduling this task.'**
  String get evEstimated;

  /// No description provided for @evVerify.
  ///
  /// In en, this message translates to:
  /// **'Verify current prerequisites, then start this task.'**
  String get evVerify;

  /// No description provided for @evLate.
  ///
  /// In en, this message translates to:
  /// **'A hard task deadline elapsed with the task still open.'**
  String get evLate;

  /// No description provided for @evReview.
  ///
  /// In en, this message translates to:
  /// **'Review the task, actual remaining effort and blocking prerequisites.'**
  String get evReview;

  /// No description provided for @evMissing.
  ///
  /// In en, this message translates to:
  /// **'Open leaf tasks lack a trustworthy current estimate.'**
  String get evMissing;

  /// No description provided for @evConfirm.
  ///
  /// In en, this message translates to:
  /// **'Confirm estimates for untouched tasks and explicit remaining effort for started work.'**
  String get evConfirm;

  /// No description provided for @evAdvisory.
  ///
  /// In en, this message translates to:
  /// **'Recommendations are advisory.'**
  String get evAdvisory;

  /// No description provided for @evSharedProjects.
  ///
  /// In en, this message translates to:
  /// **'Capacity is shared across projects.'**
  String get evSharedProjects;

  /// No description provided for @evUnknownRule.
  ///
  /// In en, this message translates to:
  /// **'Unknown effort is not treated as zero.'**
  String get evUnknownRule;

  /// No description provided for @evUnknownTask.
  ///
  /// In en, this message translates to:
  /// **'One task has unknown remaining effort.'**
  String get evUnknownTask;

  /// No description provided for @evReviewEstimate.
  ///
  /// In en, this message translates to:
  /// **'Review the task estimate.'**
  String get evReviewEstimate;

  /// No description provided for @evRequirements.
  ///
  /// In en, this message translates to:
  /// **'Verify the requirements before design begins.'**
  String get evRequirements;

  /// No description provided for @workspacePickerEmptyCreateHint.
  ///
  /// In en, this message translates to:
  /// **'Use the button above to create a new record.'**
  String get workspacePickerEmptyCreateHint;

  /// No description provided for @taskEditorDetails.
  ///
  /// In en, this message translates to:
  /// **'Task details'**
  String get taskEditorDetails;

  /// No description provided for @taskEditorSchedule.
  ///
  /// In en, this message translates to:
  /// **'Schedule'**
  String get taskEditorSchedule;

  /// No description provided for @taskEditorEffort.
  ///
  /// In en, this message translates to:
  /// **'Effort'**
  String get taskEditorEffort;

  /// No description provided for @taskEditorAdvanced.
  ///
  /// In en, this message translates to:
  /// **'Advanced options'**
  String get taskEditorAdvanced;

  /// No description provided for @taskEditorAdvancedDescription.
  ///
  /// In en, this message translates to:
  /// **'Type, life area, milestone and parent task'**
  String get taskEditorAdvancedDescription;

  /// No description provided for @taskEditorTitleHint.
  ///
  /// In en, this message translates to:
  /// **'What needs to be done?'**
  String get taskEditorTitleHint;

  /// No description provided for @taskEditorNotesHint.
  ///
  /// In en, this message translates to:
  /// **'Add notes, context or instructions'**
  String get taskEditorNotesHint;

  /// No description provided for @taskEditorType.
  ///
  /// In en, this message translates to:
  /// **'Task type'**
  String get taskEditorType;

  /// No description provided for @taskEditorStandard.
  ///
  /// In en, this message translates to:
  /// **'Task'**
  String get taskEditorStandard;

  /// No description provided for @taskEditorHabit.
  ///
  /// In en, this message translates to:
  /// **'Habit'**
  String get taskEditorHabit;

  /// No description provided for @taskEditorEvent.
  ///
  /// In en, this message translates to:
  /// **'Event'**
  String get taskEditorEvent;

  /// No description provided for @taskEditorPriority.
  ///
  /// In en, this message translates to:
  /// **'Priority'**
  String get taskEditorPriority;

  /// No description provided for @taskEditorPriorityLowest.
  ///
  /// In en, this message translates to:
  /// **'Lowest'**
  String get taskEditorPriorityLowest;

  /// No description provided for @taskEditorPriorityLow.
  ///
  /// In en, this message translates to:
  /// **'Low'**
  String get taskEditorPriorityLow;

  /// No description provided for @taskEditorPriorityNormal.
  ///
  /// In en, this message translates to:
  /// **'Normal'**
  String get taskEditorPriorityNormal;

  /// No description provided for @taskEditorPriorityHigh.
  ///
  /// In en, this message translates to:
  /// **'High'**
  String get taskEditorPriorityHigh;

  /// No description provided for @taskEditorPriorityHighest.
  ///
  /// In en, this message translates to:
  /// **'Highest'**
  String get taskEditorPriorityHighest;

  /// No description provided for @taskEditorProjectHint.
  ///
  /// In en, this message translates to:
  /// **'Choose a project or keep this task standalone.'**
  String get taskEditorProjectHint;

  /// No description provided for @taskEditorLifeArea.
  ///
  /// In en, this message translates to:
  /// **'Life area'**
  String get taskEditorLifeArea;

  /// No description provided for @taskEditorMilestone.
  ///
  /// In en, this message translates to:
  /// **'Milestone'**
  String get taskEditorMilestone;

  /// No description provided for @taskEditorParent.
  ///
  /// In en, this message translates to:
  /// **'Parent task'**
  String get taskEditorParent;

  /// No description provided for @taskEditorMinimum.
  ///
  /// In en, this message translates to:
  /// **'Minimum effort'**
  String get taskEditorMinimum;

  /// No description provided for @taskEditorLikely.
  ///
  /// In en, this message translates to:
  /// **'Likely effort'**
  String get taskEditorLikely;

  /// No description provided for @taskEditorMaximum.
  ///
  /// In en, this message translates to:
  /// **'Maximum effort'**
  String get taskEditorMaximum;

  /// No description provided for @taskEditorEffortRange.
  ///
  /// In en, this message translates to:
  /// **'Add an effort range'**
  String get taskEditorEffortRange;

  /// No description provided for @taskEditorEffortHint.
  ///
  /// In en, this message translates to:
  /// **'Enter the likely effort alone or provide all three estimates.'**
  String get taskEditorEffortHint;

  /// No description provided for @taskEditorDeadlineType.
  ///
  /// In en, this message translates to:
  /// **'Deadline type'**
  String get taskEditorDeadlineType;

  /// No description provided for @taskEditorHard.
  ///
  /// In en, this message translates to:
  /// **'Hard deadline'**
  String get taskEditorHard;

  /// No description provided for @taskEditorFlexible.
  ///
  /// In en, this message translates to:
  /// **'Flexible deadline'**
  String get taskEditorFlexible;

  /// No description provided for @taskEditorSpecificTime.
  ///
  /// In en, this message translates to:
  /// **'Set a specific time'**
  String get taskEditorSpecificTime;

  /// No description provided for @taskEditorDueAt.
  ///
  /// In en, this message translates to:
  /// **'Due date and time'**
  String get taskEditorDueAt;

  /// No description provided for @taskEditorFlexibleUntil.
  ///
  /// In en, this message translates to:
  /// **'Flexible until'**
  String get taskEditorFlexibleUntil;

  /// No description provided for @taskEditorClearDeadline.
  ///
  /// In en, this message translates to:
  /// **'Clear deadline'**
  String get taskEditorClearDeadline;

  /// No description provided for @taskEditorScheduledZone.
  ///
  /// In en, this message translates to:
  /// **'Time zone for scheduled times'**
  String get taskEditorScheduledZone;

  /// No description provided for @taskEditorSaving.
  ///
  /// In en, this message translates to:
  /// **'Saving task…'**
  String get taskEditorSaving;

  /// No description provided for @taskEditorReview.
  ///
  /// In en, this message translates to:
  /// **'Review the task'**
  String get taskEditorReview;

  /// No description provided for @taskEditorNoNotes.
  ///
  /// In en, this message translates to:
  /// **'No notes'**
  String get taskEditorNoNotes;

  /// No description provided for @taskEditorCriteria.
  ///
  /// In en, this message translates to:
  /// **'Definition of done'**
  String get taskEditorCriteria;

  /// No description provided for @taskEditorMore.
  ///
  /// In en, this message translates to:
  /// **'More actions'**
  String get taskEditorMore;

  /// No description provided for @taskEditorStatus.
  ///
  /// In en, this message translates to:
  /// **'Status'**
  String get taskEditorStatus;

  /// No description provided for @taskEditorReopen.
  ///
  /// In en, this message translates to:
  /// **'Reopen task'**
  String get taskEditorReopen;

  /// No description provided for @taskEditorCancelled.
  ///
  /// In en, this message translates to:
  /// **'Cancelled'**
  String get taskEditorCancelled;

  /// No description provided for @taskEditorArchived.
  ///
  /// In en, this message translates to:
  /// **'Archived'**
  String get taskEditorArchived;

  /// No description provided for @taskEditorCompleteCriterion.
  ///
  /// In en, this message translates to:
  /// **'Complete criterion'**
  String get taskEditorCompleteCriterion;

  /// No description provided for @taskEditorReopenCriterion.
  ///
  /// In en, this message translates to:
  /// **'Reopen criterion'**
  String get taskEditorReopenCriterion;

  /// No description provided for @taskEditorEvidence.
  ///
  /// In en, this message translates to:
  /// **'Completion evidence'**
  String get taskEditorEvidence;

  /// No description provided for @taskEditorInvalidEffort.
  ///
  /// In en, this message translates to:
  /// **'Provide the likely effort alone or all three effort estimates.'**
  String get taskEditorInvalidEffort;

  /// No description provided for @taskEditorEffortOrder.
  ///
  /// In en, this message translates to:
  /// **'Minimum effort must not exceed likely effort, and likely effort must not exceed maximum effort.'**
  String get taskEditorEffortOrder;

  /// No description provided for @taskEditorInvalidPriority.
  ///
  /// In en, this message translates to:
  /// **'Select a priority between 1 and 5.'**
  String get taskEditorInvalidPriority;

  /// No description provided for @taskEditorInvalidDeadline.
  ///
  /// In en, this message translates to:
  /// **'Set a valid deadline or clear the deadline fields.'**
  String get taskEditorInvalidDeadline;

  /// No description provided for @taskEditorInvalidBoundary.
  ///
  /// In en, this message translates to:
  /// **'The flexible boundary cannot be earlier than the deadline.'**
  String get taskEditorInvalidBoundary;

  /// No description provided for @taskEditorProjectRequired.
  ///
  /// In en, this message translates to:
  /// **'Select a project first.'**
  String get taskEditorProjectRequired;

  /// No description provided for @taskEditorProjectChanged.
  ///
  /// In en, this message translates to:
  /// **'The project changed. Review the milestone and parent task.'**
  String get taskEditorProjectChanged;

  /// No description provided for @taskEditorZoneLoading.
  ///
  /// In en, this message translates to:
  /// **'Loading project time zone…'**
  String get taskEditorZoneLoading;

  /// No description provided for @taskEditorZoneInherited.
  ///
  /// In en, this message translates to:
  /// **'Inherited from project'**
  String get taskEditorZoneInherited;

  /// No description provided for @taskEditorZoneDefault.
  ///
  /// In en, this message translates to:
  /// **'Uses the application default.'**
  String get taskEditorZoneDefault;

  /// No description provided for @taskEditorZoneManual.
  ///
  /// In en, this message translates to:
  /// **'This form uses a selected time zone.'**
  String get taskEditorZoneManual;

  /// No description provided for @taskEditorZoneRetained.
  ///
  /// In en, this message translates to:
  /// **'Entered times keep their previous time zone.'**
  String get taskEditorZoneRetained;

  /// No description provided for @taskEditorZoneUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Select a time zone before saving scheduled times.'**
  String get taskEditorZoneUnavailable;

  /// No description provided for @taskEditorUseProjectZone.
  ///
  /// In en, this message translates to:
  /// **'Use project time zone'**
  String get taskEditorUseProjectZone;

  /// No description provided for @taskEditorUseDefaultZone.
  ///
  /// In en, this message translates to:
  /// **'Use application default'**
  String get taskEditorUseDefaultZone;

  /// No description provided for @taskEditorDiscardTitle.
  ///
  /// In en, this message translates to:
  /// **'Discard changes?'**
  String get taskEditorDiscardTitle;

  /// No description provided for @taskEditorDiscardMessage.
  ///
  /// In en, this message translates to:
  /// **'Your unsaved task changes will be lost.'**
  String get taskEditorDiscardMessage;

  /// No description provided for @taskEditorDiscard.
  ///
  /// In en, this message translates to:
  /// **'Discard changes'**
  String get taskEditorDiscard;

  /// No description provided for @taskEditorKeepEditing.
  ///
  /// In en, this message translates to:
  /// **'Keep editing'**
  String get taskEditorKeepEditing;

  /// No description provided for @taskEditorSelectRelation.
  ///
  /// In en, this message translates to:
  /// **'Select {name}'**
  String taskEditorSelectRelation(String name);

  /// No description provided for @taskEditorChangeRelation.
  ///
  /// In en, this message translates to:
  /// **'Change {name}'**
  String taskEditorChangeRelation(String name);

  /// No description provided for @taskEditorClearRelation.
  ///
  /// In en, this message translates to:
  /// **'Clear {name}'**
  String taskEditorClearRelation(String name);

  /// No description provided for @taskEditorCriteriaProgress.
  ///
  /// In en, this message translates to:
  /// **'{done} of {total} completed'**
  String taskEditorCriteriaProgress(int done, int total);

  /// No description provided for @settingsIntro.
  ///
  /// In en, this message translates to:
  /// **'Personalize how FINISHLINE looks and feels on this device.'**
  String get settingsIntro;

  /// No description provided for @settingsSections.
  ///
  /// In en, this message translates to:
  /// **'Settings sections'**
  String get settingsSections;

  /// No description provided for @settingsGlass.
  ///
  /// In en, this message translates to:
  /// **'Glass transparency'**
  String get settingsGlass;

  /// No description provided for @settingsGlassHint.
  ///
  /// In en, this message translates to:
  /// **'Use clear, fluid surfaces for key controls and navigation.'**
  String get settingsGlassHint;

  /// No description provided for @settingsMotionHint.
  ///
  /// In en, this message translates to:
  /// **'Use subtle, purposeful motion across the interface.'**
  String get settingsMotionHint;

  /// No description provided for @settingsCompact.
  ///
  /// In en, this message translates to:
  /// **'Compact density'**
  String get settingsCompact;

  /// No description provided for @settingsCompactHint.
  ///
  /// In en, this message translates to:
  /// **'Show more in less space with a tighter layout.'**
  String get settingsCompactHint;

  /// No description provided for @settingsScale.
  ///
  /// In en, this message translates to:
  /// **'Font scale'**
  String get settingsScale;

  /// No description provided for @settingsScaleHint.
  ///
  /// In en, this message translates to:
  /// **'Adjust text size relative to your device settings.'**
  String get settingsScaleHint;

  /// No description provided for @settingsPercent.
  ///
  /// In en, this message translates to:
  /// **'{value}%'**
  String settingsPercent(int value);

  /// No description provided for @settingsPalette.
  ///
  /// In en, this message translates to:
  /// **'Color palette'**
  String get settingsPalette;

  /// No description provided for @settingsMore.
  ///
  /// In en, this message translates to:
  /// **'More appearance options'**
  String get settingsMore;

  /// No description provided for @settingsHelpSearch.
  ///
  /// In en, this message translates to:
  /// **'How do I search my workspace?'**
  String get settingsHelpSearch;

  /// No description provided for @settingsHelpSearchHint.
  ///
  /// In en, this message translates to:
  /// **'Use the search icon in the header. On Windows, you can also press Ctrl+K.'**
  String get settingsHelpSearchHint;

  /// No description provided for @settingsHelpBackup.
  ///
  /// In en, this message translates to:
  /// **'Where can I manage backups?'**
  String get settingsHelpBackup;

  /// No description provided for @settingsHelpBackupHint.
  ///
  /// In en, this message translates to:
  /// **'Open Backup in Settings to review recovery options.'**
  String get settingsHelpBackupHint;

  /// No description provided for @globalSearchHint.
  ///
  /// In en, this message translates to:
  /// **'Search tasks, projects and notes'**
  String get globalSearchHint;

  /// No description provided for @globalSearchTitle.
  ///
  /// In en, this message translates to:
  /// **'Search your workspace'**
  String get globalSearchTitle;

  /// No description provided for @globalSearchDescription.
  ///
  /// In en, this message translates to:
  /// **'Find tasks, projects, notes and decisions.'**
  String get globalSearchDescription;

  /// No description provided for @globalSearchNotes.
  ///
  /// In en, this message translates to:
  /// **'Notes'**
  String get globalSearchNotes;

  /// No description provided for @globalSearchDecisions.
  ///
  /// In en, this message translates to:
  /// **'Decisions'**
  String get globalSearchDecisions;

  /// No description provided for @globalSearchAction.
  ///
  /// In en, this message translates to:
  /// **'Action'**
  String get globalSearchAction;

  /// No description provided for @globalSearchClear.
  ///
  /// In en, this message translates to:
  /// **'Clear search'**
  String get globalSearchClear;

  /// No description provided for @globalSearchClose.
  ///
  /// In en, this message translates to:
  /// **'Close search'**
  String get globalSearchClose;

  /// No description provided for @globalSearchNoResults.
  ///
  /// In en, this message translates to:
  /// **'No matching results'**
  String get globalSearchNoResults;

  /// No description provided for @globalSearchNoResultsDescription.
  ///
  /// In en, this message translates to:
  /// **'Try another word or create a new task.'**
  String get globalSearchNoResultsDescription;

  /// No description provided for @globalSearchUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Search is currently unavailable.'**
  String get globalSearchUnavailable;

  /// No description provided for @globalSearchFailed.
  ///
  /// In en, this message translates to:
  /// **'Could not search your workspace.'**
  String get globalSearchFailed;

  /// No description provided for @globalSearchOpenFailed.
  ///
  /// In en, this message translates to:
  /// **'This result could not be opened.'**
  String get globalSearchOpenFailed;

  /// No description provided for @globalSearchShowMore.
  ///
  /// In en, this message translates to:
  /// **'Show more results'**
  String get globalSearchShowMore;

  /// No description provided for @globalSearchEnter.
  ///
  /// In en, this message translates to:
  /// **'Enter'**
  String get globalSearchEnter;

  /// No description provided for @globalSearchShortcut.
  ///
  /// In en, this message translates to:
  /// **'Ctrl K'**
  String get globalSearchShortcut;

  /// No description provided for @globalSearchSearching.
  ///
  /// In en, this message translates to:
  /// **'Searching'**
  String get globalSearchSearching;

  /// No description provided for @globalSearchNoProject.
  ///
  /// In en, this message translates to:
  /// **'No project'**
  String get globalSearchNoProject;

  /// No description provided for @globalSearchDue.
  ///
  /// In en, this message translates to:
  /// **'Due'**
  String get globalSearchDue;

  /// No description provided for @globalSearchActive.
  ///
  /// In en, this message translates to:
  /// **'Active'**
  String get globalSearchActive;

  /// No description provided for @globalSearchPreview.
  ///
  /// In en, this message translates to:
  /// **'Preview'**
  String get globalSearchPreview;

  /// No description provided for @globalSearchInvalidQuery.
  ///
  /// In en, this message translates to:
  /// **'Enter at least one letter or number.'**
  String get globalSearchInvalidQuery;

  /// No description provided for @globalSearchQueryTooLong.
  ///
  /// In en, this message translates to:
  /// **'Search supports up to 200 characters.'**
  String get globalSearchQueryTooLong;

  /// No description provided for @globalSearchTaskCreated.
  ///
  /// In en, this message translates to:
  /// **'Task created'**
  String get globalSearchTaskCreated;

  /// No description provided for @globalSearchResults.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =0{No results} =1{1 result} other{{count} results}}'**
  String globalSearchResults(int count);

  /// No description provided for @globalSearchTaskCount.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =0{No tasks} =1{1 task} other{{count} tasks}}'**
  String globalSearchTaskCount(int count);

  /// No description provided for @globalSearchCreateTask.
  ///
  /// In en, this message translates to:
  /// **'Create task “{title}”'**
  String globalSearchCreateTask(String title);

  /// No description provided for @globalSearchDueLabel.
  ///
  /// In en, this message translates to:
  /// **'Due {date}'**
  String globalSearchDueLabel(String date);

  /// No description provided for @planUnscheduled.
  ///
  /// In en, this message translates to:
  /// **'Unscheduled'**
  String get planUnscheduled;

  /// No description provided for @planUnscheduledCount.
  ///
  /// In en, this message translates to:
  /// **'Unscheduled ({count})'**
  String planUnscheduledCount(String count);

  /// No description provided for @planTaskCount.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =0{No tasks} =1{1 task} other{{count} tasks}}'**
  String planTaskCount(int count);

  /// No description provided for @planMoreTasks.
  ///
  /// In en, this message translates to:
  /// **'{count}+ tasks'**
  String planMoreTasks(int count);

  /// No description provided for @planWithoutEstimate.
  ///
  /// In en, this message translates to:
  /// **'{count} without estimates'**
  String planWithoutEstimate(int count);

  /// No description provided for @planNoUnscheduled.
  ///
  /// In en, this message translates to:
  /// **'No unscheduled tasks this week.'**
  String get planNoUnscheduled;

  /// No description provided for @planTasksUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Could not load tasks. Try again.'**
  String get planTasksUnavailable;

  /// No description provided for @planCalendarUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Could not load your calendar.'**
  String get planCalendarUnavailable;

  /// No description provided for @planUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Unavailable'**
  String get planUnavailable;

  /// No description provided for @planCalendarOptions.
  ///
  /// In en, this message translates to:
  /// **'Calendar options'**
  String get planCalendarOptions;

  /// No description provided for @planChooseDate.
  ///
  /// In en, this message translates to:
  /// **'Choose date'**
  String get planChooseDate;

  /// No description provided for @planChooseTime.
  ///
  /// In en, this message translates to:
  /// **'Choose time'**
  String get planChooseTime;

  /// No description provided for @planPreviousWeek.
  ///
  /// In en, this message translates to:
  /// **'Previous week'**
  String get planPreviousWeek;

  /// No description provided for @planNextWeek.
  ///
  /// In en, this message translates to:
  /// **'Next week'**
  String get planNextWeek;

  /// No description provided for @planPrevious.
  ///
  /// In en, this message translates to:
  /// **'Previous'**
  String get planPrevious;

  /// No description provided for @planNext.
  ///
  /// In en, this message translates to:
  /// **'Next'**
  String get planNext;

  /// No description provided for @planAddAppointment.
  ///
  /// In en, this message translates to:
  /// **'Add appointment'**
  String get planAddAppointment;

  /// No description provided for @planEditAppointment.
  ///
  /// In en, this message translates to:
  /// **'Edit appointment'**
  String get planEditAppointment;

  /// No description provided for @planRemoveAppointment.
  ///
  /// In en, this message translates to:
  /// **'Remove appointment?'**
  String get planRemoveAppointment;

  /// No description provided for @planAppointmentSaved.
  ///
  /// In en, this message translates to:
  /// **'Appointment saved.'**
  String get planAppointmentSaved;

  /// No description provided for @planAppointmentRemoved.
  ///
  /// In en, this message translates to:
  /// **'Appointment removed.'**
  String get planAppointmentRemoved;

  /// No description provided for @planAppointment.
  ///
  /// In en, this message translates to:
  /// **'Appointment'**
  String get planAppointment;

  /// No description provided for @planProtectedTime.
  ///
  /// In en, this message translates to:
  /// **'Protected time'**
  String get planProtectedTime;

  /// No description provided for @planBreak.
  ///
  /// In en, this message translates to:
  /// **'Break'**
  String get planBreak;

  /// No description provided for @planTitle.
  ///
  /// In en, this message translates to:
  /// **'Title'**
  String get planTitle;

  /// No description provided for @planNotes.
  ///
  /// In en, this message translates to:
  /// **'Notes'**
  String get planNotes;

  /// No description provided for @planType.
  ///
  /// In en, this message translates to:
  /// **'Type'**
  String get planType;

  /// No description provided for @planStart.
  ///
  /// In en, this message translates to:
  /// **'Start'**
  String get planStart;

  /// No description provided for @planEnd.
  ///
  /// In en, this message translates to:
  /// **'End'**
  String get planEnd;

  /// No description provided for @planDate.
  ///
  /// In en, this message translates to:
  /// **'Date'**
  String get planDate;

  /// No description provided for @planTime.
  ///
  /// In en, this message translates to:
  /// **'Time'**
  String get planTime;

  /// No description provided for @planRemove.
  ///
  /// In en, this message translates to:
  /// **'Remove'**
  String get planRemove;

  /// No description provided for @planClear.
  ///
  /// In en, this message translates to:
  /// **'Clear'**
  String get planClear;

  /// No description provided for @planApply.
  ///
  /// In en, this message translates to:
  /// **'Apply'**
  String get planApply;

  /// No description provided for @planReason.
  ///
  /// In en, this message translates to:
  /// **'Reason'**
  String get planReason;

  /// No description provided for @planTimeZoneDescription.
  ///
  /// In en, this message translates to:
  /// **'Show appointments in this time zone.'**
  String get planTimeZoneDescription;

  /// No description provided for @planTimesShownIn.
  ///
  /// In en, this message translates to:
  /// **'Times are shown in {zone}.'**
  String planTimesShownIn(String zone);

  /// No description provided for @planScheduleTask.
  ///
  /// In en, this message translates to:
  /// **'Schedule task'**
  String get planScheduleTask;

  /// No description provided for @planScheduleDescription.
  ///
  /// In en, this message translates to:
  /// **'Choose when you want to work on this task.'**
  String get planScheduleDescription;

  /// No description provided for @planAddToCalendar.
  ///
  /// In en, this message translates to:
  /// **'Add to calendar'**
  String get planAddToCalendar;

  /// No description provided for @planTaskAdded.
  ///
  /// In en, this message translates to:
  /// **'Task added to your calendar.'**
  String get planTaskAdded;

  /// No description provided for @planTaskCompleted.
  ///
  /// In en, this message translates to:
  /// **'Task completed.'**
  String get planTaskCompleted;

  /// No description provided for @planCompletionUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Task completion is unavailable.'**
  String get planCompletionUnavailable;

  /// No description provided for @planMove.
  ///
  /// In en, this message translates to:
  /// **'Move'**
  String get planMove;

  /// No description provided for @planMoveTask.
  ///
  /// In en, this message translates to:
  /// **'Move task'**
  String get planMoveTask;

  /// No description provided for @planMoveDescription.
  ///
  /// In en, this message translates to:
  /// **'Choose a new time and explain the change.'**
  String get planMoveDescription;

  /// No description provided for @planTaskMoved.
  ///
  /// In en, this message translates to:
  /// **'Task moved.'**
  String get planTaskMoved;

  /// No description provided for @planRemoveFromCalendar.
  ///
  /// In en, this message translates to:
  /// **'Remove from calendar?'**
  String get planRemoveFromCalendar;

  /// No description provided for @planKeepTask.
  ///
  /// In en, this message translates to:
  /// **'The task will remain in Tasks.'**
  String get planKeepTask;

  /// No description provided for @planRemovedFromCalendar.
  ///
  /// In en, this message translates to:
  /// **'Removed from your calendar.'**
  String get planRemovedFromCalendar;

  /// No description provided for @planOverlap.
  ///
  /// In en, this message translates to:
  /// **'Another appointment overlaps this time.'**
  String get planOverlap;

  /// No description provided for @planTools.
  ///
  /// In en, this message translates to:
  /// **'Planning tools'**
  String get planTools;

  /// No description provided for @planOpenTools.
  ///
  /// In en, this message translates to:
  /// **'Open planning tools'**
  String get planOpenTools;

  /// No description provided for @planShowUnscheduled.
  ///
  /// In en, this message translates to:
  /// **'Show unscheduled tasks'**
  String get planShowUnscheduled;

  /// No description provided for @planRequired.
  ///
  /// In en, this message translates to:
  /// **'Please fill this in.'**
  String get planRequired;

  /// No description provided for @planChooseBoth.
  ///
  /// In en, this message translates to:
  /// **'Choose both a date and a time.'**
  String get planChooseBoth;

  /// No description provided for @planInvalidTimeZone.
  ///
  /// In en, this message translates to:
  /// **'Choose a supported time zone.'**
  String get planInvalidTimeZone;

  /// No description provided for @planInvalidTime.
  ///
  /// In en, this message translates to:
  /// **'Choose a valid date and time.'**
  String get planInvalidTime;

  /// No description provided for @planEndAfterStart.
  ///
  /// In en, this message translates to:
  /// **'Choose an end time after the start time.'**
  String get planEndAfterStart;

  /// No description provided for @planEndDateAfterStart.
  ///
  /// In en, this message translates to:
  /// **'Choose an end date on or after the start date.'**
  String get planEndDateAfterStart;

  /// No description provided for @planSaveFailed.
  ///
  /// In en, this message translates to:
  /// **'Your changes could not be saved. Please try again.'**
  String get planSaveFailed;

  /// No description provided for @planDatePattern.
  ///
  /// In en, this message translates to:
  /// **'MMM d, yyyy'**
  String get planDatePattern;

  /// No description provided for @planDayPattern.
  ///
  /// In en, this message translates to:
  /// **'EEE, MMM d, yyyy'**
  String get planDayPattern;

  /// No description provided for @planWeekdayPattern.
  ///
  /// In en, this message translates to:
  /// **'EEE'**
  String get planWeekdayPattern;

  /// No description provided for @planMonthPattern.
  ///
  /// In en, this message translates to:
  /// **'MMM'**
  String get planMonthPattern;

  /// No description provided for @planWeekHeaderPattern.
  ///
  /// In en, this message translates to:
  /// **'EEE d'**
  String get planWeekHeaderPattern;

  /// No description provided for @planWeekEndPattern.
  ///
  /// In en, this message translates to:
  /// **'MMM d, yyyy'**
  String get planWeekEndPattern;

  /// No description provided for @planWeekStartPattern.
  ///
  /// In en, this message translates to:
  /// **'MMM d'**
  String get planWeekStartPattern;

  /// No description provided for @planDateRange.
  ///
  /// In en, this message translates to:
  /// **'{start} – {end}'**
  String planDateRange(String start, String end);

  /// No description provided for @planDurationGroup.
  ///
  /// In en, this message translates to:
  /// **'{count} × {duration}'**
  String planDurationGroup(int count, String duration);

  /// No description provided for @overviewDueSoon.
  ///
  /// In en, this message translates to:
  /// **'Due soon'**
  String get overviewDueSoon;

  /// No description provided for @overviewFocusTime.
  ///
  /// In en, this message translates to:
  /// **'Focus time'**
  String get overviewFocusTime;

  /// No description provided for @overviewCompletedLabel.
  ///
  /// In en, this message translates to:
  /// **'completed'**
  String get overviewCompletedLabel;

  /// No description provided for @overviewDueSoonLabel.
  ///
  /// In en, this message translates to:
  /// **'due soon'**
  String get overviewDueSoonLabel;

  /// No description provided for @overviewFocusLabel.
  ///
  /// In en, this message translates to:
  /// **'focus'**
  String get overviewFocusLabel;

  /// No description provided for @overviewNoPriorities.
  ///
  /// In en, this message translates to:
  /// **'No open priorities'**
  String get overviewNoPriorities;

  /// No description provided for @overviewNoProjects.
  ///
  /// In en, this message translates to:
  /// **'No active projects'**
  String get overviewNoProjects;

  /// No description provided for @overviewNoSchedule.
  ///
  /// In en, this message translates to:
  /// **'Nothing scheduled for today'**
  String get overviewNoSchedule;

  /// No description provided for @overviewUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Dashboard unavailable'**
  String get overviewUnavailable;

  /// No description provided for @overviewLoadFailed.
  ///
  /// In en, this message translates to:
  /// **'Your workspace data could not be loaded.'**
  String get overviewLoadFailed;

  /// No description provided for @overviewPreviousEvidence.
  ///
  /// In en, this message translates to:
  /// **'Showing previous evidence'**
  String get overviewPreviousEvidence;

  /// No description provided for @overviewRefreshRequired.
  ///
  /// In en, this message translates to:
  /// **'Refresh before acting on older recommendations.'**
  String get overviewRefreshRequired;

  /// No description provided for @overviewNoRecommendation.
  ///
  /// In en, this message translates to:
  /// **'No verified next action'**
  String get overviewNoRecommendation;

  /// No description provided for @overviewNoRecommendationDescription.
  ///
  /// In en, this message translates to:
  /// **'Review your tasks or project dependencies to find available work.'**
  String get overviewNoRecommendationDescription;

  /// No description provided for @overviewReviewTask.
  ///
  /// In en, this message translates to:
  /// **'Review task'**
  String get overviewReviewTask;

  /// No description provided for @overviewOpenFocus.
  ///
  /// In en, this message translates to:
  /// **'Open focus'**
  String get overviewOpenFocus;

  /// No description provided for @overviewOpenEvidence.
  ///
  /// In en, this message translates to:
  /// **'Evidence and diagnostics'**
  String get overviewOpenEvidence;

  /// No description provided for @overviewTaskChanged.
  ///
  /// In en, this message translates to:
  /// **'This task changed. Refresh and review it again.'**
  String get overviewTaskChanged;

  /// No description provided for @overviewFocusFailed.
  ///
  /// In en, this message translates to:
  /// **'Focus could not start. Review the current session in Focus.'**
  String get overviewFocusFailed;

  /// No description provided for @overviewActionFailed.
  ///
  /// In en, this message translates to:
  /// **'The operation could not be completed. Please retry.'**
  String get overviewActionFailed;

  /// No description provided for @overviewPartialTasks.
  ///
  /// In en, this message translates to:
  /// **'Some task information is unavailable.'**
  String get overviewPartialTasks;

  /// No description provided for @overviewPartialSchedule.
  ///
  /// In en, this message translates to:
  /// **'Some schedule information is unavailable.'**
  String get overviewPartialSchedule;

  /// No description provided for @overviewCompleteTask.
  ///
  /// In en, this message translates to:
  /// **'Complete task'**
  String get overviewCompleteTask;

  /// No description provided for @overviewConfirmCompletion.
  ///
  /// In en, this message translates to:
  /// **'Confirm completion'**
  String get overviewConfirmCompletion;

  /// No description provided for @overviewCompleteWithExceptions.
  ///
  /// In en, this message translates to:
  /// **'Confirm with exceptions'**
  String get overviewCompleteWithExceptions;

  /// No description provided for @overviewExceptionReason.
  ///
  /// In en, this message translates to:
  /// **'Explain the completion exception'**
  String get overviewExceptionReason;

  /// No description provided for @overviewExceptionRequired.
  ///
  /// In en, this message translates to:
  /// **'An explanation is required.'**
  String get overviewExceptionRequired;

  /// No description provided for @overviewCompletionUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Completion requirements have not been satisfied.'**
  String get overviewCompletionUnavailable;

  /// No description provided for @overviewUnavailableValue.
  ///
  /// In en, this message translates to:
  /// **'—'**
  String get overviewUnavailableValue;

  /// No description provided for @overviewDatePattern.
  ///
  /// In en, this message translates to:
  /// **'EEEE, MMM d'**
  String get overviewDatePattern;

  /// No description provided for @overviewShortDatePattern.
  ///
  /// In en, this message translates to:
  /// **'MMM d'**
  String get overviewShortDatePattern;

  /// No description provided for @overviewProjectEmpty.
  ///
  /// In en, this message translates to:
  /// **'No tasks'**
  String get overviewProjectEmpty;

  /// No description provided for @overviewScheduledTask.
  ///
  /// In en, this message translates to:
  /// **'Scheduled task'**
  String get overviewScheduledTask;

  /// No description provided for @overviewCompletionCount.
  ///
  /// In en, this message translates to:
  /// **'{done}/{total}'**
  String overviewCompletionCount(int done, int total);

  /// No description provided for @overviewCriteria.
  ///
  /// In en, this message translates to:
  /// **'{done} of {total} required criteria completed.'**
  String overviewCriteria(int done, int total);

  /// No description provided for @overviewCompactDuration.
  ///
  /// In en, this message translates to:
  /// **'{hours}h {minutes}m'**
  String overviewCompactDuration(int hours, int minutes);

  /// No description provided for @overviewCompactMinutes.
  ///
  /// In en, this message translates to:
  /// **'{minutes}m'**
  String overviewCompactMinutes(int minutes);

  /// No description provided for @overviewCompactHours.
  ///
  /// In en, this message translates to:
  /// **'{hours}h'**
  String overviewCompactHours(int hours);

  /// No description provided for @appName.
  ///
  /// In en, this message translates to:
  /// **'FINISHLINE'**
  String get appName;

  /// No description provided for @overview.
  ///
  /// In en, this message translates to:
  /// **'Overview'**
  String get overview;

  /// No description provided for @map.
  ///
  /// In en, this message translates to:
  /// **'Map'**
  String get map;

  /// No description provided for @tasks.
  ///
  /// In en, this message translates to:
  /// **'Tasks'**
  String get tasks;

  /// No description provided for @plan.
  ///
  /// In en, this message translates to:
  /// **'Plan'**
  String get plan;

  /// No description provided for @focus.
  ///
  /// In en, this message translates to:
  /// **'Focus'**
  String get focus;

  /// No description provided for @search.
  ///
  /// In en, this message translates to:
  /// **'Search'**
  String get search;

  /// No description provided for @settings.
  ///
  /// In en, this message translates to:
  /// **'Settings'**
  String get settings;

  /// No description provided for @appearance.
  ///
  /// In en, this message translates to:
  /// **'Appearance'**
  String get appearance;

  /// No description provided for @preferences.
  ///
  /// In en, this message translates to:
  /// **'Preferences'**
  String get preferences;

  /// No description provided for @language.
  ///
  /// In en, this message translates to:
  /// **'Language'**
  String get language;

  /// No description provided for @followSystem.
  ///
  /// In en, this message translates to:
  /// **'Follow system'**
  String get followSystem;

  /// No description provided for @english.
  ///
  /// In en, this message translates to:
  /// **'English'**
  String get english;

  /// No description provided for @simplifiedChinese.
  ///
  /// In en, this message translates to:
  /// **'简体中文'**
  String get simplifiedChinese;

  /// No description provided for @languageDescription.
  ///
  /// In en, this message translates to:
  /// **'Choose the language used throughout FINISHLINE.'**
  String get languageDescription;

  /// No description provided for @languageSaved.
  ///
  /// In en, this message translates to:
  /// **'Language saved'**
  String get languageSaved;

  /// No description provided for @languageSaving.
  ///
  /// In en, this message translates to:
  /// **'Saving language…'**
  String get languageSaving;

  /// No description provided for @languageReadFailed.
  ///
  /// In en, this message translates to:
  /// **'Your saved language could not be loaded. The system language is being used.'**
  String get languageReadFailed;

  /// No description provided for @languageWriteFailed.
  ///
  /// In en, this message translates to:
  /// **'Language changed for this session but could not be saved.'**
  String get languageWriteFailed;

  /// No description provided for @languageStorageUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Language preferences unavailable'**
  String get languageStorageUnavailable;

  /// No description provided for @retrySave.
  ///
  /// In en, this message translates to:
  /// **'Save again'**
  String get retrySave;

  /// No description provided for @theme.
  ///
  /// In en, this message translates to:
  /// **'Theme'**
  String get theme;

  /// No description provided for @champagneGold.
  ///
  /// In en, this message translates to:
  /// **'Champagne Gold'**
  String get champagneGold;

  /// No description provided for @sunriseCoral.
  ///
  /// In en, this message translates to:
  /// **'Sunrise Coral'**
  String get sunriseCoral;

  /// No description provided for @light.
  ///
  /// In en, this message translates to:
  /// **'Light'**
  String get light;

  /// No description provided for @dark.
  ///
  /// In en, this message translates to:
  /// **'Dark'**
  String get dark;

  /// No description provided for @system.
  ///
  /// In en, this message translates to:
  /// **'System'**
  String get system;

  /// No description provided for @motion.
  ///
  /// In en, this message translates to:
  /// **'Motion'**
  String get motion;

  /// No description provided for @reduced.
  ///
  /// In en, this message translates to:
  /// **'Reduced'**
  String get reduced;

  /// No description provided for @off.
  ///
  /// In en, this message translates to:
  /// **'Off'**
  String get off;

  /// No description provided for @ambientReflections.
  ///
  /// In en, this message translates to:
  /// **'Ambient reflections'**
  String get ambientReflections;

  /// No description provided for @ambientReflectionsDescription.
  ///
  /// In en, this message translates to:
  /// **'Subtle moving light when the workspace is active.'**
  String get ambientReflectionsDescription;

  /// No description provided for @reduceTransparency.
  ///
  /// In en, this message translates to:
  /// **'Reduce transparency'**
  String get reduceTransparency;

  /// No description provided for @reduceTransparencyDescription.
  ///
  /// In en, this message translates to:
  /// **'Use more opaque surfaces for improved readability.'**
  String get reduceTransparencyDescription;

  /// No description provided for @restoreDefaultAppearance.
  ///
  /// In en, this message translates to:
  /// **'Restore default appearance'**
  String get restoreDefaultAppearance;

  /// No description provided for @savingAppearance.
  ///
  /// In en, this message translates to:
  /// **'Saving appearance…'**
  String get savingAppearance;

  /// No description provided for @appearanceSaved.
  ///
  /// In en, this message translates to:
  /// **'Appearance saved'**
  String get appearanceSaved;

  /// No description provided for @appearanceReadFailed.
  ///
  /// In en, this message translates to:
  /// **'Saved appearance could not be loaded. The default appearance is being used.'**
  String get appearanceReadFailed;

  /// No description provided for @appearanceWriteFailed.
  ///
  /// In en, this message translates to:
  /// **'Appearance changed for this session, but could not be saved.'**
  String get appearanceWriteFailed;

  /// No description provided for @appearanceStorageUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Appearance storage unavailable'**
  String get appearanceStorageUnavailable;

  /// No description provided for @saveCurrentAppearance.
  ///
  /// In en, this message translates to:
  /// **'Save current appearance'**
  String get saveCurrentAppearance;

  /// No description provided for @planningNotifications.
  ///
  /// In en, this message translates to:
  /// **'Planning & notifications'**
  String get planningNotifications;

  /// No description provided for @aiProviders.
  ///
  /// In en, this message translates to:
  /// **'AI providers'**
  String get aiProviders;

  /// No description provided for @backupSecurity.
  ///
  /// In en, this message translates to:
  /// **'Backup & security'**
  String get backupSecurity;

  /// No description provided for @runtime.
  ///
  /// In en, this message translates to:
  /// **'Runtime'**
  String get runtime;

  /// No description provided for @workspace.
  ///
  /// In en, this message translates to:
  /// **'Workspace'**
  String get workspace;

  /// No description provided for @notifications.
  ///
  /// In en, this message translates to:
  /// **'Notifications'**
  String get notifications;

  /// No description provided for @intelligence.
  ///
  /// In en, this message translates to:
  /// **'Intelligence'**
  String get intelligence;

  /// No description provided for @security.
  ///
  /// In en, this message translates to:
  /// **'Security'**
  String get security;

  /// No description provided for @backup.
  ///
  /// In en, this message translates to:
  /// **'Backup'**
  String get backup;

  /// No description provided for @help.
  ///
  /// In en, this message translates to:
  /// **'Help'**
  String get help;

  /// No description provided for @searchWorkspace.
  ///
  /// In en, this message translates to:
  /// **'Search workspace'**
  String get searchWorkspace;

  /// No description provided for @searchUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Search is not connected to this screen yet.'**
  String get searchUnavailable;

  /// No description provided for @searchHint.
  ///
  /// In en, this message translates to:
  /// **'Search projects, tasks and notes'**
  String get searchHint;

  /// No description provided for @refreshOverview.
  ///
  /// In en, this message translates to:
  /// **'Refresh Today'**
  String get refreshOverview;

  /// No description provided for @refresh.
  ///
  /// In en, this message translates to:
  /// **'Refresh'**
  String get refresh;

  /// No description provided for @retry.
  ///
  /// In en, this message translates to:
  /// **'Retry'**
  String get retry;

  /// No description provided for @cancel.
  ///
  /// In en, this message translates to:
  /// **'Cancel'**
  String get cancel;

  /// No description provided for @save.
  ///
  /// In en, this message translates to:
  /// **'Save'**
  String get save;

  /// No description provided for @deleteAction.
  ///
  /// In en, this message translates to:
  /// **'Delete'**
  String get deleteAction;

  /// No description provided for @edit.
  ///
  /// In en, this message translates to:
  /// **'Edit'**
  String get edit;

  /// No description provided for @close.
  ///
  /// In en, this message translates to:
  /// **'Close'**
  String get close;

  /// No description provided for @confirm.
  ///
  /// In en, this message translates to:
  /// **'Confirm'**
  String get confirm;

  /// No description provided for @back.
  ///
  /// In en, this message translates to:
  /// **'Back'**
  String get back;

  /// No description provided for @add.
  ///
  /// In en, this message translates to:
  /// **'Add'**
  String get add;

  /// No description provided for @create.
  ///
  /// In en, this message translates to:
  /// **'Create'**
  String get create;

  /// No description provided for @select.
  ///
  /// In en, this message translates to:
  /// **'Select'**
  String get select;

  /// No description provided for @clearSelection.
  ///
  /// In en, this message translates to:
  /// **'Clear selection'**
  String get clearSelection;

  /// No description provided for @loading.
  ///
  /// In en, this message translates to:
  /// **'Loading…'**
  String get loading;

  /// No description provided for @nextAction.
  ///
  /// In en, this message translates to:
  /// **'Next action'**
  String get nextAction;

  /// No description provided for @nextSuggestedAction.
  ///
  /// In en, this message translates to:
  /// **'Next suggested action'**
  String get nextSuggestedAction;

  /// No description provided for @workspaceReady.
  ///
  /// In en, this message translates to:
  /// **'Your workspace is ready'**
  String get workspaceReady;

  /// No description provided for @workspaceReadyDescription.
  ///
  /// In en, this message translates to:
  /// **'Create or capture work to receive local recommendations.'**
  String get workspaceReadyDescription;

  /// No description provided for @commitments.
  ///
  /// In en, this message translates to:
  /// **'Commitments'**
  String get commitments;

  /// No description provided for @projectHealth.
  ///
  /// In en, this message translates to:
  /// **'Project health'**
  String get projectHealth;

  /// No description provided for @workload.
  ///
  /// In en, this message translates to:
  /// **'Your workload'**
  String get workload;

  /// No description provided for @capacityAvailability.
  ///
  /// In en, this message translates to:
  /// **'Capacity and availability'**
  String get capacityAvailability;

  /// No description provided for @goalsProgress.
  ///
  /// In en, this message translates to:
  /// **'Goals and progress'**
  String get goalsProgress;

  /// No description provided for @evidenceDiagnostics.
  ///
  /// In en, this message translates to:
  /// **'Evidence and diagnostics'**
  String get evidenceDiagnostics;

  /// No description provided for @currentFocus.
  ///
  /// In en, this message translates to:
  /// **'Current focus'**
  String get currentFocus;

  /// No description provided for @startFocus.
  ///
  /// In en, this message translates to:
  /// **'Start focus'**
  String get startFocus;

  /// No description provided for @pauseFocus.
  ///
  /// In en, this message translates to:
  /// **'Pause'**
  String get pauseFocus;

  /// No description provided for @resumeFocus.
  ///
  /// In en, this message translates to:
  /// **'Resume'**
  String get resumeFocus;

  /// No description provided for @endFocus.
  ///
  /// In en, this message translates to:
  /// **'End focus'**
  String get endFocus;

  /// No description provided for @priorities.
  ///
  /// In en, this message translates to:
  /// **'Priorities'**
  String get priorities;

  /// No description provided for @projects.
  ///
  /// In en, this message translates to:
  /// **'Projects'**
  String get projects;

  /// No description provided for @project.
  ///
  /// In en, this message translates to:
  /// **'Project'**
  String get project;

  /// No description provided for @todaySchedule.
  ///
  /// In en, this message translates to:
  /// **'Today\'s schedule'**
  String get todaySchedule;

  /// No description provided for @newTask.
  ///
  /// In en, this message translates to:
  /// **'New task'**
  String get newTask;

  /// No description provided for @createTask.
  ///
  /// In en, this message translates to:
  /// **'Create task'**
  String get createTask;

  /// No description provided for @createProject.
  ///
  /// In en, this message translates to:
  /// **'Create project'**
  String get createProject;

  /// No description provided for @editTask.
  ///
  /// In en, this message translates to:
  /// **'Edit task'**
  String get editTask;

  /// No description provided for @taskDetails.
  ///
  /// In en, this message translates to:
  /// **'Task details'**
  String get taskDetails;

  /// No description provided for @allTasks.
  ///
  /// In en, this message translates to:
  /// **'All tasks'**
  String get allTasks;

  /// No description provided for @criticalPath.
  ///
  /// In en, this message translates to:
  /// **'Critical path'**
  String get criticalPath;

  /// No description provided for @inbox.
  ///
  /// In en, this message translates to:
  /// **'Inbox'**
  String get inbox;

  /// No description provided for @ready.
  ///
  /// In en, this message translates to:
  /// **'Ready'**
  String get ready;

  /// No description provided for @inProgress.
  ///
  /// In en, this message translates to:
  /// **'In progress'**
  String get inProgress;

  /// No description provided for @onHold.
  ///
  /// In en, this message translates to:
  /// **'On hold'**
  String get onHold;

  /// No description provided for @completed.
  ///
  /// In en, this message translates to:
  /// **'Completed'**
  String get completed;

  /// No description provided for @blocked.
  ///
  /// In en, this message translates to:
  /// **'Blocked'**
  String get blocked;

  /// No description provided for @atRisk.
  ///
  /// In en, this message translates to:
  /// **'At risk'**
  String get atRisk;

  /// No description provided for @overdue.
  ///
  /// In en, this message translates to:
  /// **'Overdue'**
  String get overdue;

  /// No description provided for @upcoming.
  ///
  /// In en, this message translates to:
  /// **'Upcoming'**
  String get upcoming;

  /// No description provided for @today.
  ///
  /// In en, this message translates to:
  /// **'Today'**
  String get today;

  /// No description provided for @tomorrow.
  ///
  /// In en, this message translates to:
  /// **'Tomorrow'**
  String get tomorrow;

  /// No description provided for @calendar.
  ///
  /// In en, this message translates to:
  /// **'Calendar'**
  String get calendar;

  /// No description provided for @schedule.
  ///
  /// In en, this message translates to:
  /// **'Schedule'**
  String get schedule;

  /// No description provided for @history.
  ///
  /// In en, this message translates to:
  /// **'History'**
  String get history;

  /// No description provided for @day.
  ///
  /// In en, this message translates to:
  /// **'Day'**
  String get day;

  /// No description provided for @week.
  ///
  /// In en, this message translates to:
  /// **'Week'**
  String get week;

  /// No description provided for @timeZone.
  ///
  /// In en, this message translates to:
  /// **'Time zone'**
  String get timeZone;

  /// No description provided for @dueDate.
  ///
  /// In en, this message translates to:
  /// **'Due date'**
  String get dueDate;

  /// No description provided for @startDate.
  ///
  /// In en, this message translates to:
  /// **'Start date'**
  String get startDate;

  /// No description provided for @targetDate.
  ///
  /// In en, this message translates to:
  /// **'Target date'**
  String get targetDate;

  /// No description provided for @unknown.
  ///
  /// In en, this message translates to:
  /// **'Unknown'**
  String get unknown;

  /// No description provided for @notSet.
  ///
  /// In en, this message translates to:
  /// **'Not set'**
  String get notSet;

  /// Completed task count compared with the total.
  ///
  /// In en, this message translates to:
  /// **'{completed} of {total} completed'**
  String completedTasks(int completed, int total);

  /// Number of tasks still open.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =0{No tasks remaining} =1{1 task remaining} other{{count} tasks remaining}}'**
  String remainingTasks(int count);

  /// No description provided for @minutes.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 minute} other{{count} minutes}}'**
  String minutes(int count);

  /// No description provided for @hours.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 hour} other{{count} hours}}'**
  String hours(int count);

  /// No description provided for @shortMinutes.
  ///
  /// In en, this message translates to:
  /// **'{count} min'**
  String shortMinutes(int count);

  /// No description provided for @shortHours.
  ///
  /// In en, this message translates to:
  /// **'{count} h'**
  String shortHours(int count);

  /// No description provided for @hoursAndMinutes.
  ///
  /// In en, this message translates to:
  /// **'{hours} h {minutes} min'**
  String hoursAndMinutes(int hours, int minutes);

  /// No description provided for @updatedAt.
  ///
  /// In en, this message translates to:
  /// **'Updated {value}'**
  String updatedAt(String value);

  /// No description provided for @evidenceUpdated.
  ///
  /// In en, this message translates to:
  /// **'Evidence updated {value}'**
  String evidenceUpdated(String value);

  /// No description provided for @taskProgress.
  ///
  /// In en, this message translates to:
  /// **'{value}% complete'**
  String taskProgress(int value);

  /// No description provided for @deepBack.
  ///
  /// In en, this message translates to:
  /// **'Back'**
  String get deepBack;

  /// No description provided for @deepCreateRecord.
  ///
  /// In en, this message translates to:
  /// **'Create {v0}'**
  String deepCreateRecord(String v0);

  /// No description provided for @deepEditRecord.
  ///
  /// In en, this message translates to:
  /// **'Edit {v0}'**
  String deepEditRecord(String v0);

  /// No description provided for @deepChangeStatus.
  ///
  /// In en, this message translates to:
  /// **'Change status'**
  String get deepChangeStatus;

  /// No description provided for @deepStatus.
  ///
  /// In en, this message translates to:
  /// **'Status'**
  String get deepStatus;

  /// No description provided for @deepAttachRecord.
  ///
  /// In en, this message translates to:
  /// **'Attach {v0}'**
  String deepAttachRecord(String v0);

  /// No description provided for @deepAttachTag.
  ///
  /// In en, this message translates to:
  /// **'Attach tag'**
  String get deepAttachTag;

  /// No description provided for @deepRemoveFromTask.
  ///
  /// In en, this message translates to:
  /// **'Remove {v0} from this task?'**
  String deepRemoveFromTask(String v0);

  /// No description provided for @deepRemoveTag.
  ///
  /// In en, this message translates to:
  /// **'Remove tag'**
  String get deepRemoveTag;

  /// No description provided for @deepEdit.
  ///
  /// In en, this message translates to:
  /// **'Edit'**
  String get deepEdit;

  /// No description provided for @deepArchive.
  ///
  /// In en, this message translates to:
  /// **'Archive'**
  String get deepArchive;

  /// No description provided for @deepArchiveThisRecord.
  ///
  /// In en, this message translates to:
  /// **'Archive this record?'**
  String get deepArchiveThisRecord;

  /// No description provided for @deepRestore.
  ///
  /// In en, this message translates to:
  /// **'Restore'**
  String get deepRestore;

  /// No description provided for @deepRestoreThisRecord.
  ///
  /// In en, this message translates to:
  /// **'Restore this record?'**
  String get deepRestoreThisRecord;

  /// No description provided for @deepTasks.
  ///
  /// In en, this message translates to:
  /// **'Tasks'**
  String get deepTasks;

  /// No description provided for @deepMilestones.
  ///
  /// In en, this message translates to:
  /// **'Milestones'**
  String get deepMilestones;

  /// No description provided for @deepDeliverables.
  ///
  /// In en, this message translates to:
  /// **'Deliverables'**
  String get deepDeliverables;

  /// No description provided for @deepGoals.
  ///
  /// In en, this message translates to:
  /// **'Goals'**
  String get deepGoals;

  /// No description provided for @deepMetrics.
  ///
  /// In en, this message translates to:
  /// **'Metrics'**
  String get deepMetrics;

  /// No description provided for @deepRecordMeasurement.
  ///
  /// In en, this message translates to:
  /// **'Record measurement'**
  String get deepRecordMeasurement;

  /// No description provided for @deepMeasuredValue.
  ///
  /// In en, this message translates to:
  /// **'Measured value'**
  String get deepMeasuredValue;

  /// No description provided for @deepSaveMeasurement.
  ///
  /// In en, this message translates to:
  /// **'Save measurement'**
  String get deepSaveMeasurement;

  /// No description provided for @deepSubtasks.
  ///
  /// In en, this message translates to:
  /// **'Subtasks'**
  String get deepSubtasks;

  /// No description provided for @deepDependencies.
  ///
  /// In en, this message translates to:
  /// **'Dependencies'**
  String get deepDependencies;

  /// No description provided for @deepDefinitionOfDone.
  ///
  /// In en, this message translates to:
  /// **'Definition of done'**
  String get deepDefinitionOfDone;

  /// No description provided for @deepTags.
  ///
  /// In en, this message translates to:
  /// **'Tags'**
  String get deepTags;

  /// No description provided for @deepRecurrence.
  ///
  /// In en, this message translates to:
  /// **'Recurrence'**
  String get deepRecurrence;

  /// No description provided for @deepReviewCompletion.
  ///
  /// In en, this message translates to:
  /// **'Review completion'**
  String get deepReviewCompletion;

  /// No description provided for @deepCompleteCriterion.
  ///
  /// In en, this message translates to:
  /// **'Complete criterion'**
  String get deepCompleteCriterion;

  /// No description provided for @deepCompletionEvidence.
  ///
  /// In en, this message translates to:
  /// **'Completion evidence'**
  String get deepCompletionEvidence;

  /// No description provided for @deepWaiveCriterion.
  ///
  /// In en, this message translates to:
  /// **'Waive criterion'**
  String get deepWaiveCriterion;

  /// No description provided for @deepReasonForWaiver.
  ///
  /// In en, this message translates to:
  /// **'Reason for waiver'**
  String get deepReasonForWaiver;

  /// No description provided for @deepReopenCriterion.
  ///
  /// In en, this message translates to:
  /// **'Reopen criterion'**
  String get deepReopenCriterion;

  /// No description provided for @deepReopenThisCriterion.
  ///
  /// In en, this message translates to:
  /// **'Reopen this criterion?'**
  String get deepReopenThisCriterion;

  /// No description provided for @deepRemoveDependency.
  ///
  /// In en, this message translates to:
  /// **'Remove dependency'**
  String get deepRemoveDependency;

  /// No description provided for @deepRemoveThisDependency.
  ///
  /// In en, this message translates to:
  /// **'Remove this dependency?'**
  String get deepRemoveThisDependency;

  /// No description provided for @deepPause.
  ///
  /// In en, this message translates to:
  /// **'Pause'**
  String get deepPause;

  /// No description provided for @deepPauseRecurringTasks.
  ///
  /// In en, this message translates to:
  /// **'Pause recurring tasks?'**
  String get deepPauseRecurringTasks;

  /// No description provided for @deepResume.
  ///
  /// In en, this message translates to:
  /// **'Resume'**
  String get deepResume;

  /// No description provided for @deepResumeRecurringTasks.
  ///
  /// In en, this message translates to:
  /// **'Resume recurring tasks?'**
  String get deepResumeRecurringTasks;

  /// No description provided for @deepStopSeries.
  ///
  /// In en, this message translates to:
  /// **'Stop series'**
  String get deepStopSeries;

  /// No description provided for @deepStopThisRecurrenceSeries.
  ///
  /// In en, this message translates to:
  /// **'Stop this recurrence series?'**
  String get deepStopThisRecurrenceSeries;

  /// No description provided for @deepMarkProcessed.
  ///
  /// In en, this message translates to:
  /// **'Mark processed'**
  String get deepMarkProcessed;

  /// No description provided for @deepMarkThisCaptureProcessedWithoutCreating.
  ///
  /// In en, this message translates to:
  /// **'Mark this capture processed without creating a project?'**
  String get deepMarkThisCaptureProcessedWithoutCreating;

  /// No description provided for @deepBackToRecords.
  ///
  /// In en, this message translates to:
  /// **'Back to {v0}'**
  String deepBackToRecords(String v0);

  /// No description provided for @deepStandaloneNoProjectMap.
  ///
  /// In en, this message translates to:
  /// **'Standalone · No project map'**
  String get deepStandaloneNoProjectMap;

  /// No description provided for @deepCurrentMeasurementWithUnit.
  ///
  /// In en, this message translates to:
  /// **'Current: {v0} {v1}'**
  String deepCurrentMeasurementWithUnit(String v0, String v1);

  /// No description provided for @deepProgressPercent.
  ///
  /// In en, this message translates to:
  /// **'Progress: {v0}%'**
  String deepProgressPercent(String v0);

  /// No description provided for @deepCaptureTimestamp.
  ///
  /// In en, this message translates to:
  /// **'Captured: {v0}'**
  String deepCaptureTimestamp(String v0);

  /// No description provided for @deepCaptureSource.
  ///
  /// In en, this message translates to:
  /// **'Source: {v0}'**
  String deepCaptureSource(String v0);

  /// No description provided for @deepMoreActions.
  ///
  /// In en, this message translates to:
  /// **'More actions'**
  String get deepMoreActions;

  /// No description provided for @deepNativeOperationUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Native operation unavailable'**
  String get deepNativeOperationUnavailable;

  /// No description provided for @deepInstallTheUpdatedFINISHLINENativeLibrary.
  ///
  /// In en, this message translates to:
  /// **'Install the updated FINISHLINE native library.'**
  String get deepInstallTheUpdatedFINISHLINENativeLibrary;

  /// No description provided for @deepRefresh.
  ///
  /// In en, this message translates to:
  /// **'Refresh'**
  String get deepRefresh;

  /// No description provided for @deepCaptureIdea.
  ///
  /// In en, this message translates to:
  /// **'Capture idea'**
  String get deepCaptureIdea;

  /// No description provided for @deepAllTasks.
  ///
  /// In en, this message translates to:
  /// **'All tasks'**
  String get deepAllTasks;

  /// No description provided for @deepReady.
  ///
  /// In en, this message translates to:
  /// **'Ready'**
  String get deepReady;

  /// No description provided for @deepInProgress.
  ///
  /// In en, this message translates to:
  /// **'In progress'**
  String get deepInProgress;

  /// No description provided for @deepOnHold.
  ///
  /// In en, this message translates to:
  /// **'On hold'**
  String get deepOnHold;

  /// No description provided for @deepCompleted.
  ///
  /// In en, this message translates to:
  /// **'Completed'**
  String get deepCompleted;

  /// No description provided for @deepCancelled.
  ///
  /// In en, this message translates to:
  /// **'Cancelled'**
  String get deepCancelled;

  /// No description provided for @deepIncludeArchived.
  ///
  /// In en, this message translates to:
  /// **'Include archived'**
  String get deepIncludeArchived;

  /// No description provided for @deepLoadingLocalRecords.
  ///
  /// In en, this message translates to:
  /// **'Loading local records'**
  String get deepLoadingLocalRecords;

  /// No description provided for @deepUnableToLoadRecords.
  ///
  /// In en, this message translates to:
  /// **'Unable to load records'**
  String get deepUnableToLoadRecords;

  /// No description provided for @deepRetry.
  ///
  /// In en, this message translates to:
  /// **'Retry'**
  String get deepRetry;

  /// No description provided for @deepNothingHereYet.
  ///
  /// In en, this message translates to:
  /// **'Nothing here yet'**
  String get deepNothingHereYet;

  /// No description provided for @deepCreateARecordToBegin.
  ///
  /// In en, this message translates to:
  /// **'Create a record to begin.'**
  String get deepCreateARecordToBegin;

  /// No description provided for @deepArchived.
  ///
  /// In en, this message translates to:
  /// **'Archived'**
  String get deepArchived;

  /// No description provided for @deepPreviousPage.
  ///
  /// In en, this message translates to:
  /// **'Previous page'**
  String get deepPreviousPage;

  /// No description provided for @deepPageNumber.
  ///
  /// In en, this message translates to:
  /// **'Page {v0}'**
  String deepPageNumber(String v0);

  /// No description provided for @deepNextPage.
  ///
  /// In en, this message translates to:
  /// **'Next page'**
  String get deepNextPage;

  /// No description provided for @deepAnExplanationIsRequired.
  ///
  /// In en, this message translates to:
  /// **'An explanation is required.'**
  String get deepAnExplanationIsRequired;

  /// No description provided for @deepReviewingCompletionCriteria.
  ///
  /// In en, this message translates to:
  /// **'Reviewing completion criteria'**
  String get deepReviewingCompletionCriteria;

  /// No description provided for @deepCompletionReviewUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Completion review unavailable'**
  String get deepCompletionReviewUnavailable;

  /// No description provided for @deepCompleteTaskPrompt.
  ///
  /// In en, this message translates to:
  /// **'Complete {v0}?'**
  String deepCompleteTaskPrompt(String v0);

  /// No description provided for @deepCompletionProgress.
  ///
  /// In en, this message translates to:
  /// **'{v0} of {v1} required criteria completed.'**
  String deepCompletionProgress(String v0, String v1);

  /// No description provided for @deepExplainTheCompletionException.
  ///
  /// In en, this message translates to:
  /// **'Explain the completion exception'**
  String get deepExplainTheCompletionException;

  /// No description provided for @deepCompletionRejected.
  ///
  /// In en, this message translates to:
  /// **'Completion rejected'**
  String get deepCompletionRejected;

  /// No description provided for @deepSavingCompletion.
  ///
  /// In en, this message translates to:
  /// **'Saving completion'**
  String get deepSavingCompletion;

  /// No description provided for @deepConfirmCompletion.
  ///
  /// In en, this message translates to:
  /// **'Confirm completion'**
  String get deepConfirmCompletion;

  /// No description provided for @deepConfirmWithExceptions.
  ///
  /// In en, this message translates to:
  /// **'Confirm with exceptions'**
  String get deepConfirmWithExceptions;

  /// No description provided for @deepCancel.
  ///
  /// In en, this message translates to:
  /// **'Cancel'**
  String get deepCancel;

  /// No description provided for @deepSave.
  ///
  /// In en, this message translates to:
  /// **'Save'**
  String get deepSave;

  /// No description provided for @deepFieldRequired.
  ///
  /// In en, this message translates to:
  /// **'{v0} is required.'**
  String deepFieldRequired(String v0);

  /// No description provided for @deepEnterAWholeNumber.
  ///
  /// In en, this message translates to:
  /// **'Enter a whole number.'**
  String get deepEnterAWholeNumber;

  /// No description provided for @deepEnterAFiniteNumber.
  ///
  /// In en, this message translates to:
  /// **'Enter a finite number.'**
  String get deepEnterAFiniteNumber;

  /// No description provided for @deepWeekdaysMustBeNumbersFrom0.
  ///
  /// In en, this message translates to:
  /// **'Weekdays must be numbers from 0 to 6.'**
  String get deepWeekdaysMustBeNumbersFrom0;

  /// No description provided for @deepEachWeekdayMayBeSelectedOnly.
  ///
  /// In en, this message translates to:
  /// **'Each weekday may be selected only once.'**
  String get deepEachWeekdayMayBeSelectedOnly;

  /// No description provided for @deepRelationAction.
  ///
  /// In en, this message translates to:
  /// **'{v0} {v1}'**
  String deepRelationAction(String v0, String v1);

  /// No description provided for @deepChangeRelation.
  ///
  /// In en, this message translates to:
  /// **'Change {v0}'**
  String deepChangeRelation(String v0);

  /// No description provided for @deepAnalyzeCaptureLocally.
  ///
  /// In en, this message translates to:
  /// **'Analyze capture locally'**
  String get deepAnalyzeCaptureLocally;

  /// No description provided for @deepTimeZone.
  ///
  /// In en, this message translates to:
  /// **'Time zone'**
  String get deepTimeZone;

  /// No description provided for @deepExplicitIANATimeZone.
  ///
  /// In en, this message translates to:
  /// **'Explicit IANA time zone'**
  String get deepExplicitIANATimeZone;

  /// No description provided for @deepAnalyze.
  ///
  /// In en, this message translates to:
  /// **'Analyze'**
  String get deepAnalyze;

  /// No description provided for @deepReviewProjectObjective.
  ///
  /// In en, this message translates to:
  /// **'Review project objective'**
  String get deepReviewProjectObjective;

  /// No description provided for @deepProjectStructure.
  ///
  /// In en, this message translates to:
  /// **'Project structure'**
  String get deepProjectStructure;

  /// No description provided for @deepScope.
  ///
  /// In en, this message translates to:
  /// **'Scope'**
  String get deepScope;

  /// No description provided for @deepCurrentProgress.
  ///
  /// In en, this message translates to:
  /// **'Current progress'**
  String get deepCurrentProgress;

  /// No description provided for @deepConstraints.
  ///
  /// In en, this message translates to:
  /// **'Constraints'**
  String get deepConstraints;

  /// No description provided for @deepTargetDate.
  ///
  /// In en, this message translates to:
  /// **'Target date'**
  String get deepTargetDate;

  /// No description provided for @deepCustomOutlineTasks.
  ///
  /// In en, this message translates to:
  /// **'Custom outline tasks'**
  String get deepCustomOutlineTasks;

  /// No description provided for @deepForANewCustomOutlineEnter.
  ///
  /// In en, this message translates to:
  /// **'For a new custom outline, enter one task per line.'**
  String get deepForANewCustomOutlineEnter;

  /// No description provided for @deepMaximumFocusBlockMinutes.
  ///
  /// In en, this message translates to:
  /// **'Maximum focus block (minutes)'**
  String get deepMaximumFocusBlockMinutes;

  /// No description provided for @deepPreparationBufferMinutes.
  ///
  /// In en, this message translates to:
  /// **'Preparation buffer (minutes)'**
  String get deepPreparationBufferMinutes;

  /// No description provided for @deepRecoveryBreakMinutes.
  ///
  /// In en, this message translates to:
  /// **'Recovery break (minutes)'**
  String get deepRecoveryBreakMinutes;

  /// No description provided for @deepGenerateReviewedPreview.
  ///
  /// In en, this message translates to:
  /// **'Generate reviewed preview'**
  String get deepGenerateReviewedPreview;

  /// No description provided for @deepEnterAtLeastOneTaskFor.
  ///
  /// In en, this message translates to:
  /// **'Enter at least one task for the custom outline.'**
  String get deepEnterAtLeastOneTaskFor;

  /// No description provided for @deepReviewClarificationAnswers.
  ///
  /// In en, this message translates to:
  /// **'Review clarification answers'**
  String get deepReviewClarificationAnswers;

  /// No description provided for @deepExpectedValue.
  ///
  /// In en, this message translates to:
  /// **'Expected {v0}'**
  String deepExpectedValue(String v0);

  /// No description provided for @deepReviewAnswers.
  ///
  /// In en, this message translates to:
  /// **'Review answers'**
  String get deepReviewAnswers;

  /// No description provided for @deepEstimateTask.
  ///
  /// In en, this message translates to:
  /// **'Estimate {v0}'**
  String deepEstimateTask(String v0);

  /// No description provided for @deepOptimisticMinutes.
  ///
  /// In en, this message translates to:
  /// **'Optimistic (minutes)'**
  String get deepOptimisticMinutes;

  /// No description provided for @deepLikelyMinutes.
  ///
  /// In en, this message translates to:
  /// **'Likely (minutes)'**
  String get deepLikelyMinutes;

  /// No description provided for @deepPessimisticMinutes.
  ///
  /// In en, this message translates to:
  /// **'Pessimistic (minutes)'**
  String get deepPessimisticMinutes;

  /// No description provided for @deepLifeArea.
  ///
  /// In en, this message translates to:
  /// **'Life area'**
  String get deepLifeArea;

  /// No description provided for @deepReviewEstimate.
  ///
  /// In en, this message translates to:
  /// **'Review estimate'**
  String get deepReviewEstimate;

  /// No description provided for @deepADurationRangeRequiresAllThree.
  ///
  /// In en, this message translates to:
  /// **'A duration range requires all three estimates.'**
  String get deepADurationRangeRequiresAllThree;

  /// No description provided for @deepEditReviewedProjectOutline.
  ///
  /// In en, this message translates to:
  /// **'Edit reviewed project outline'**
  String get deepEditReviewedProjectOutline;

  /// No description provided for @deepKeepTask.
  ///
  /// In en, this message translates to:
  /// **'Keep {v0}'**
  String deepKeepTask(String v0);

  /// No description provided for @deepTitle.
  ///
  /// In en, this message translates to:
  /// **'Title'**
  String get deepTitle;

  /// No description provided for @deepDescription.
  ///
  /// In en, this message translates to:
  /// **'Description'**
  String get deepDescription;

  /// No description provided for @deepAdditionalTasks.
  ///
  /// In en, this message translates to:
  /// **'Additional tasks'**
  String get deepAdditionalTasks;

  /// No description provided for @deepOneTaskPerLineRemovedTasks.
  ///
  /// In en, this message translates to:
  /// **'One task per line. Removed tasks lose their reviewed edges.'**
  String get deepOneTaskPerLineRemovedTasks;

  /// No description provided for @deepReviewEditedOutline.
  ///
  /// In en, this message translates to:
  /// **'Review edited outline'**
  String get deepReviewEditedOutline;

  /// No description provided for @deepAddDependency.
  ///
  /// In en, this message translates to:
  /// **'Add dependency'**
  String get deepAddDependency;

  /// No description provided for @deepEditDependency.
  ///
  /// In en, this message translates to:
  /// **'Edit dependency'**
  String get deepEditDependency;

  /// No description provided for @deepPredecessor.
  ///
  /// In en, this message translates to:
  /// **'Predecessor'**
  String get deepPredecessor;

  /// No description provided for @deepSuccessor.
  ///
  /// In en, this message translates to:
  /// **'Successor'**
  String get deepSuccessor;

  /// No description provided for @deepRelationship.
  ///
  /// In en, this message translates to:
  /// **'Relationship'**
  String get deepRelationship;

  /// No description provided for @deepLagMinutes.
  ///
  /// In en, this message translates to:
  /// **'Lag (minutes)'**
  String get deepLagMinutes;

  /// No description provided for @deepReason.
  ///
  /// In en, this message translates to:
  /// **'Reason'**
  String get deepReason;

  /// No description provided for @deepReviewDependencies.
  ///
  /// In en, this message translates to:
  /// **'Review dependencies'**
  String get deepReviewDependencies;

  /// No description provided for @deepRemoveDependencyFromTheProposal.
  ///
  /// In en, this message translates to:
  /// **'Remove dependency from the proposal?'**
  String get deepRemoveDependencyFromTheProposal;

  /// No description provided for @deepReviewRemoval.
  ///
  /// In en, this message translates to:
  /// **'Review removal'**
  String get deepReviewRemoval;

  /// No description provided for @deepApproveCreationOfTheReviewedProject.
  ///
  /// In en, this message translates to:
  /// **'Approve creation of the reviewed project?'**
  String get deepApproveCreationOfTheReviewedProject;

  /// No description provided for @deepApproveAndCreateProject.
  ///
  /// In en, this message translates to:
  /// **'Approve and create project'**
  String get deepApproveAndCreateProject;

  /// No description provided for @deepInterpretation.
  ///
  /// In en, this message translates to:
  /// **'Interpretation'**
  String get deepInterpretation;

  /// No description provided for @deepCaptureType.
  ///
  /// In en, this message translates to:
  /// **'Type: {v0}'**
  String deepCaptureType(String v0);

  /// No description provided for @deepCaptureConfidence.
  ///
  /// In en, this message translates to:
  /// **'Confidence: {v0}'**
  String deepCaptureConfidence(String v0);

  /// No description provided for @deepCaptureReason.
  ///
  /// In en, this message translates to:
  /// **'Reason: {v0}'**
  String deepCaptureReason(String v0);

  /// No description provided for @deepSuggestedTitleLabel.
  ///
  /// In en, this message translates to:
  /// **'Suggested title: {v0}'**
  String deepSuggestedTitleLabel(String v0);

  /// No description provided for @deepExtractedDeadline.
  ///
  /// In en, this message translates to:
  /// **'Extracted deadline: {v0}'**
  String deepExtractedDeadline(String v0);

  /// No description provided for @deepExtractedEffort.
  ///
  /// In en, this message translates to:
  /// **'Extracted effort: {v0} minutes'**
  String deepExtractedEffort(String v0);

  /// No description provided for @deepSimilarRecords.
  ///
  /// In en, this message translates to:
  /// **'Similar records'**
  String get deepSimilarRecords;

  /// No description provided for @deepNoSimilarRecordsReturned.
  ///
  /// In en, this message translates to:
  /// **'No similar records returned.'**
  String get deepNoSimilarRecordsReturned;

  /// No description provided for @deepDuplicateSearchWasNotCompleted.
  ///
  /// In en, this message translates to:
  /// **'Duplicate search was not completed.'**
  String get deepDuplicateSearchWasNotCompleted;

  /// No description provided for @deepCapacityAssessment.
  ///
  /// In en, this message translates to:
  /// **'Capacity assessment: {v0}'**
  String deepCapacityAssessment(String v0);

  /// No description provided for @deepReviewProject.
  ///
  /// In en, this message translates to:
  /// **'Review project'**
  String get deepReviewProject;

  /// No description provided for @deepEditObjective.
  ///
  /// In en, this message translates to:
  /// **'Edit objective'**
  String get deepEditObjective;

  /// No description provided for @deepClarification.
  ///
  /// In en, this message translates to:
  /// **'Clarification'**
  String get deepClarification;

  /// No description provided for @deepRequiredBeforeApproval.
  ///
  /// In en, this message translates to:
  /// **'Required before approval'**
  String get deepRequiredBeforeApproval;

  /// No description provided for @deepEffortRange.
  ///
  /// In en, this message translates to:
  /// **'{v0}–{v1} minutes ({v2} likely)'**
  String deepEffortRange(String v0, String v1, String v2);

  /// No description provided for @deepMinutesLabel.
  ///
  /// In en, this message translates to:
  /// **'{v0} minutes'**
  String deepMinutesLabel(String v0);

  /// No description provided for @deepEstimateNotSupplied.
  ///
  /// In en, this message translates to:
  /// **'Estimate not supplied'**
  String get deepEstimateNotSupplied;

  /// No description provided for @deepReviewTaskEstimate.
  ///
  /// In en, this message translates to:
  /// **'Review task estimate'**
  String get deepReviewTaskEstimate;

  /// No description provided for @deepReviewedProposal.
  ///
  /// In en, this message translates to:
  /// **'Reviewed proposal'**
  String get deepReviewedProposal;

  /// No description provided for @deepPreviewOnlyNoProjectHasBeen.
  ///
  /// In en, this message translates to:
  /// **'Preview only. No project has been created.'**
  String get deepPreviewOnlyNoProjectHasBeen;

  /// No description provided for @deepClarifyInputs.
  ///
  /// In en, this message translates to:
  /// **'Clarify inputs'**
  String get deepClarifyInputs;

  /// No description provided for @deepEditOutline.
  ///
  /// In en, this message translates to:
  /// **'Edit outline'**
  String get deepEditOutline;

  /// No description provided for @deepTasksAndEstimates.
  ///
  /// In en, this message translates to:
  /// **'Tasks and estimates'**
  String get deepTasksAndEstimates;

  /// No description provided for @deepKnownWorkload.
  ///
  /// In en, this message translates to:
  /// **'Known workload: {v0} minutes'**
  String deepKnownWorkload(String v0);

  /// No description provided for @deepDependencyCriticalPath.
  ///
  /// In en, this message translates to:
  /// **'Dependency-only critical path: {v0} minutes'**
  String deepDependencyCriticalPath(String v0);

  /// No description provided for @deepMissingEstimateCount.
  ///
  /// In en, this message translates to:
  /// **'Tasks without estimates: {v0}'**
  String deepMissingEstimateCount(String v0);

  /// No description provided for @deepCapacityLabel.
  ///
  /// In en, this message translates to:
  /// **'Capacity: {v0}'**
  String deepCapacityLabel(String v0);

  /// No description provided for @deepScheduleAssessment.
  ///
  /// In en, this message translates to:
  /// **'Schedule assessment: {v0}'**
  String deepScheduleAssessment(String v0);

  /// No description provided for @deepPlacedCount.
  ///
  /// In en, this message translates to:
  /// **'Placed tasks: {v0}'**
  String deepPlacedCount(String v0);

  /// No description provided for @deepUnplacedCount.
  ///
  /// In en, this message translates to:
  /// **'Unplaced tasks: {v0}'**
  String deepUnplacedCount(String v0);

  /// No description provided for @deepApproveReviewedProject.
  ///
  /// In en, this message translates to:
  /// **'Approve reviewed project'**
  String get deepApproveReviewedProject;

  /// No description provided for @deepNativeCompilerUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Native compiler unavailable'**
  String get deepNativeCompilerUnavailable;

  /// No description provided for @deepInstallTheCurrentFINISHLINENativeLibrary.
  ///
  /// In en, this message translates to:
  /// **'Install the current FINISHLINE native library.'**
  String get deepInstallTheCurrentFINISHLINENativeLibrary;

  /// No description provided for @deepIdeaCompiler.
  ///
  /// In en, this message translates to:
  /// **'Idea compiler'**
  String get deepIdeaCompiler;

  /// No description provided for @deepAnalyzeCapture.
  ///
  /// In en, this message translates to:
  /// **'Analyze capture'**
  String get deepAnalyzeCapture;

  /// No description provided for @deepAnalyzeAgain.
  ///
  /// In en, this message translates to:
  /// **'Analyze again'**
  String get deepAnalyzeAgain;

  /// No description provided for @deepNativeOperationCouldNotBeCompleted.
  ///
  /// In en, this message translates to:
  /// **'Native operation could not be completed or verified. Refresh before retrying. {v0}'**
  String deepNativeOperationCouldNotBeCompleted(String v0);

  /// No description provided for @deepTheProjectTimeZoneIsInvalid.
  ///
  /// In en, this message translates to:
  /// **'The project time zone is invalid. Select a valid time zone in the project settings.'**
  String get deepTheProjectTimeZoneIsInvalid;

  /// No description provided for @deepPlanningTimeZone.
  ///
  /// In en, this message translates to:
  /// **'Planning time zone'**
  String get deepPlanningTimeZone;

  /// No description provided for @deepUseAnExplicitIANATimeZone.
  ///
  /// In en, this message translates to:
  /// **'Use an explicit IANA time zone. Calendar boundaries and availability will be calculated in the Go runtime.'**
  String get deepUseAnExplicitIANATimeZone;

  /// No description provided for @deepChangeTimeZone.
  ///
  /// In en, this message translates to:
  /// **'Change time zone'**
  String get deepChangeTimeZone;

  /// No description provided for @deepAddWorkingHours.
  ///
  /// In en, this message translates to:
  /// **'Add working hours'**
  String get deepAddWorkingHours;

  /// No description provided for @deepEditWorkingHours.
  ///
  /// In en, this message translates to:
  /// **'Edit working hours'**
  String get deepEditWorkingHours;

  /// No description provided for @deepThisRecurringRuleAffectsNativePlanning.
  ///
  /// In en, this message translates to:
  /// **'This recurring rule affects native planning capacity. Existing commitments will not be moved.'**
  String get deepThisRecurringRuleAffectsNativePlanning;

  /// No description provided for @deepSaveWorkingHours.
  ///
  /// In en, this message translates to:
  /// **'Save working hours'**
  String get deepSaveWorkingHours;

  /// No description provided for @deepWeekday.
  ///
  /// In en, this message translates to:
  /// **'Weekday'**
  String get deepWeekday;

  /// No description provided for @deepStartTime.
  ///
  /// In en, this message translates to:
  /// **'Start time'**
  String get deepStartTime;

  /// No description provided for @deepEndTime.
  ///
  /// In en, this message translates to:
  /// **'End time'**
  String get deepEndTime;

  /// No description provided for @deepEffectiveFrom.
  ///
  /// In en, this message translates to:
  /// **'Effective from'**
  String get deepEffectiveFrom;

  /// No description provided for @deepEffectiveUntil.
  ///
  /// In en, this message translates to:
  /// **'Effective until'**
  String get deepEffectiveUntil;

  /// No description provided for @deepYYYYMMDDOrEmpty.
  ///
  /// In en, this message translates to:
  /// **'YYYY-MM-DD or empty'**
  String get deepYYYYMMDDOrEmpty;

  /// No description provided for @deepWorkingHoursSaved.
  ///
  /// In en, this message translates to:
  /// **'Working hours saved.'**
  String get deepWorkingHoursSaved;

  /// No description provided for @deepArchiveWorkingHours.
  ///
  /// In en, this message translates to:
  /// **'Archive working hours?'**
  String get deepArchiveWorkingHours;

  /// No description provided for @deepThisRuleWillNoLongerContribute.
  ///
  /// In en, this message translates to:
  /// **'This rule will no longer contribute to future planning capacity. Existing commitments remain unchanged.'**
  String get deepThisRuleWillNoLongerContribute;

  /// No description provided for @deepArchiveRule.
  ///
  /// In en, this message translates to:
  /// **'Archive rule'**
  String get deepArchiveRule;

  /// No description provided for @deepWorkingHoursArchived.
  ///
  /// In en, this message translates to:
  /// **'Working hours archived.'**
  String get deepWorkingHoursArchived;

  /// No description provided for @deepAddCalendarBlock.
  ///
  /// In en, this message translates to:
  /// **'Add calendar block'**
  String get deepAddCalendarBlock;

  /// No description provided for @deepEditCalendarBlock.
  ///
  /// In en, this message translates to:
  /// **'Edit calendar block'**
  String get deepEditCalendarBlock;

  /// No description provided for @deepTimesUseTheDisplayedTimeZone.
  ///
  /// In en, this message translates to:
  /// **'Times use the displayed time zone. Enter YYYY-MM-DD HH:mm, or RFC3339 with an explicit offset. Existing commitments will not automatically move.'**
  String get deepTimesUseTheDisplayedTimeZone;

  /// No description provided for @deepSaveCalendarBlock.
  ///
  /// In en, this message translates to:
  /// **'Save calendar block'**
  String get deepSaveCalendarBlock;

  /// No description provided for @deepType.
  ///
  /// In en, this message translates to:
  /// **'Type'**
  String get deepType;

  /// No description provided for @deepStart.
  ///
  /// In en, this message translates to:
  /// **'Start'**
  String get deepStart;

  /// No description provided for @deepEnd.
  ///
  /// In en, this message translates to:
  /// **'End'**
  String get deepEnd;

  /// No description provided for @deepCalendarBlockSaved.
  ///
  /// In en, this message translates to:
  /// **'Calendar block saved.'**
  String get deepCalendarBlockSaved;

  /// No description provided for @deepArchiveCalendarBlock.
  ///
  /// In en, this message translates to:
  /// **'Archive calendar block?'**
  String get deepArchiveCalendarBlock;

  /// No description provided for @deepRemoveBlockMessage.
  ///
  /// In en, this message translates to:
  /// **'\"{v0}\" will be removed from the active calendar. Existing task commitments will not change.'**
  String deepRemoveBlockMessage(String v0);

  /// No description provided for @deepArchiveBlock.
  ///
  /// In en, this message translates to:
  /// **'Archive block'**
  String get deepArchiveBlock;

  /// No description provided for @deepCalendarBlockArchived.
  ///
  /// In en, this message translates to:
  /// **'Calendar block archived.'**
  String get deepCalendarBlockArchived;

  /// No description provided for @deepResolveCommitment.
  ///
  /// In en, this message translates to:
  /// **'Resolve commitment'**
  String get deepResolveCommitment;

  /// No description provided for @deepResolveCommitmentMessage.
  ///
  /// In en, this message translates to:
  /// **'{v0}\n{v1}\n\nThis changes the commitment record, not the task completion status.'**
  String deepResolveCommitmentMessage(String v0, String v1);

  /// No description provided for @deepConfirmResolution.
  ///
  /// In en, this message translates to:
  /// **'Confirm resolution'**
  String get deepConfirmResolution;

  /// No description provided for @deepOutcome.
  ///
  /// In en, this message translates to:
  /// **'Outcome'**
  String get deepOutcome;

  /// No description provided for @deepMissed.
  ///
  /// In en, this message translates to:
  /// **'Missed'**
  String get deepMissed;

  /// No description provided for @deepFulfilled.
  ///
  /// In en, this message translates to:
  /// **'Fulfilled'**
  String get deepFulfilled;

  /// No description provided for @deepCommitmentResolutionRecorded.
  ///
  /// In en, this message translates to:
  /// **'Commitment resolution recorded.'**
  String get deepCommitmentResolutionRecorded;

  /// No description provided for @deepPostponeCommitment.
  ///
  /// In en, this message translates to:
  /// **'Postpone commitment'**
  String get deepPostponeCommitment;

  /// No description provided for @deepPostponeMessage.
  ///
  /// In en, this message translates to:
  /// **'Current reservation:\n{v0}\n\nEnter the explicitly selected new time using RFC3339 with its UTC offset. This is a manual scheduling decision, not an automatically generated plan.'**
  String deepPostponeMessage(String v0);

  /// No description provided for @deepConfirmPostponement.
  ///
  /// In en, this message translates to:
  /// **'Confirm postponement'**
  String get deepConfirmPostponement;

  /// No description provided for @deepNewStart.
  ///
  /// In en, this message translates to:
  /// **'New start'**
  String get deepNewStart;

  /// No description provided for @deepNewEnd.
  ///
  /// In en, this message translates to:
  /// **'New end'**
  String get deepNewEnd;

  /// No description provided for @deepReasonForPostponement.
  ///
  /// In en, this message translates to:
  /// **'Reason for postponement'**
  String get deepReasonForPostponement;

  /// No description provided for @deepEnterValidRFC3339TimestampsWithExplicit.
  ///
  /// In en, this message translates to:
  /// **'Enter valid RFC3339 timestamps with explicit offsets.'**
  String get deepEnterValidRFC3339TimestampsWithExplicit;

  /// No description provided for @deepCommitmentPostponedPreviousReservationPreservedIn.
  ///
  /// In en, this message translates to:
  /// **'Commitment postponed. Previous reservation preserved in history.'**
  String get deepCommitmentPostponedPreviousReservationPreservedIn;

  /// No description provided for @deepEarliestStart.
  ///
  /// In en, this message translates to:
  /// **'Earliest start'**
  String get deepEarliestStart;

  /// No description provided for @deepYYYYMMDDHHMmOr.
  ///
  /// In en, this message translates to:
  /// **'YYYY-MM-DD HH:mm or empty'**
  String get deepYYYYMMDDHHMmOr;

  /// No description provided for @deepMaximumFocusMinutes.
  ///
  /// In en, this message translates to:
  /// **'Maximum focus minutes'**
  String get deepMaximumFocusMinutes;

  /// No description provided for @deepPreparationMinutes.
  ///
  /// In en, this message translates to:
  /// **'Preparation minutes'**
  String get deepPreparationMinutes;

  /// No description provided for @deepRecoveryMinutes.
  ///
  /// In en, this message translates to:
  /// **'Recovery minutes'**
  String get deepRecoveryMinutes;

  /// No description provided for @deepGenerateSchedulePreview.
  ///
  /// In en, this message translates to:
  /// **'Generate schedule preview'**
  String get deepGenerateSchedulePreview;

  /// No description provided for @deepZeroDisablesEachFocusPreferenceAn.
  ///
  /// In en, this message translates to:
  /// **'Zero disables each focus preference. An empty start uses the selected day or approximately 15 minutes from now. This saves a historical preview only; it does not create commitments.'**
  String get deepZeroDisablesEachFocusPreferenceAn;

  /// No description provided for @deepGenerateAndSavePreview.
  ///
  /// In en, this message translates to:
  /// **'Generate and save preview'**
  String get deepGenerateAndSavePreview;

  /// No description provided for @deepSchedulePreviewSavedNoCommitmentsChanged.
  ///
  /// In en, this message translates to:
  /// **'Schedule preview saved. No commitments changed.'**
  String get deepSchedulePreviewSavedNoCommitmentsChanged;

  /// No description provided for @deepConfirmTaskCommitment.
  ///
  /// In en, this message translates to:
  /// **'Confirm task commitment'**
  String get deepConfirmTaskCommitment;

  /// No description provided for @deepConfirmReservationMessage.
  ///
  /// In en, this message translates to:
  /// **'{v0}\n{v1}\n\nReserve this work interval from schedule version {v2}. Preparation and recovery intervals remain planning guidance, not separate bookings. The native engine will revalidate the saved slot.'**
  String deepConfirmReservationMessage(String v0, String v1, String v2);

  /// No description provided for @deepConfirmCommitment.
  ///
  /// In en, this message translates to:
  /// **'Confirm commitment'**
  String get deepConfirmCommitment;

  /// No description provided for @deepTaskCommitmentConfirmed.
  ///
  /// In en, this message translates to:
  /// **'Task commitment confirmed.'**
  String get deepTaskCommitmentConfirmed;

  /// No description provided for @deepReviewMissedWork.
  ///
  /// In en, this message translates to:
  /// **'Review missed work'**
  String get deepReviewMissedWork;

  /// No description provided for @deepReviewMissedMessage.
  ///
  /// In en, this message translates to:
  /// **'{v0}\n\nConfirm that the historical allocation has ended and unfinished work remains. Enter the remaining effort yourself. The system will not infer it from elapsed time.'**
  String deepReviewMissedMessage(String v0);

  /// No description provided for @deepGenerateAlternatives.
  ///
  /// In en, this message translates to:
  /// **'Generate alternatives'**
  String get deepGenerateAlternatives;

  /// No description provided for @deepConfirmedRemainingMinutes.
  ///
  /// In en, this message translates to:
  /// **'Confirmed remaining minutes'**
  String get deepConfirmedRemainingMinutes;

  /// No description provided for @deepAPositiveRemainingEffortIsRequired.
  ///
  /// In en, this message translates to:
  /// **'A positive remaining effort is required.'**
  String get deepAPositiveRemainingEffortIsRequired;

  /// No description provided for @deepAlternativesSavedForReviewNoWork.
  ///
  /// In en, this message translates to:
  /// **'Alternatives saved for review. No work moved.'**
  String get deepAlternativesSavedForReviewNoWork;

  /// No description provided for @deepApproveAlternativeSchedule.
  ///
  /// In en, this message translates to:
  /// **'Approve alternative schedule'**
  String get deepApproveAlternativeSchedule;

  /// No description provided for @deepApproveAlternativeMessage.
  ///
  /// In en, this message translates to:
  /// **'Strategy: {v0}\nBaseline: {v1}\n\n{v2}Approval creates an accepted schedule version. Existing calendar appointments and task commitments are not moved.'**
  String deepApproveAlternativeMessage(String v0, String v1, String v2);

  /// No description provided for @deepApproveReviewedAlternative.
  ///
  /// In en, this message translates to:
  /// **'Approve reviewed alternative'**
  String get deepApproveReviewedAlternative;

  /// No description provided for @deepReasonForSelectingThisAlternative.
  ///
  /// In en, this message translates to:
  /// **'Reason for selecting this alternative'**
  String get deepReasonForSelectingThisAlternative;

  /// No description provided for @deepAcceptIncompleteSchedule.
  ///
  /// In en, this message translates to:
  /// **'Accept incomplete schedule'**
  String get deepAcceptIncompleteSchedule;

  /// No description provided for @deepNo.
  ///
  /// In en, this message translates to:
  /// **'No'**
  String get deepNo;

  /// No description provided for @deepYesAcknowledgeUnscheduledWork.
  ///
  /// In en, this message translates to:
  /// **'Yes, acknowledge unscheduled work'**
  String get deepYesAcknowledgeUnscheduledWork;

  /// No description provided for @deepIncompleteWorkMustBeExplicitlyAcknowledged.
  ///
  /// In en, this message translates to:
  /// **'Incomplete work must be explicitly acknowledged.'**
  String get deepIncompleteWorkMustBeExplicitlyAcknowledged;

  /// No description provided for @deepScheduleApproved.
  ///
  /// In en, this message translates to:
  /// **'Schedule version {v0} approved. No existing commitments were moved.'**
  String deepScheduleApproved(String v0);

  /// No description provided for @deepVersionNumber.
  ///
  /// In en, this message translates to:
  /// **'Version {v0}'**
  String deepVersionNumber(String v0);

  /// No description provided for @deepCompareScheduleVersions.
  ///
  /// In en, this message translates to:
  /// **'Compare schedule versions'**
  String get deepCompareScheduleVersions;

  /// No description provided for @deepCompareExactHistoricalAllocationsWithoutChanging.
  ///
  /// In en, this message translates to:
  /// **'Compare exact historical allocations without changing the current schedule.'**
  String get deepCompareExactHistoricalAllocationsWithoutChanging;

  /// No description provided for @deepCompare.
  ///
  /// In en, this message translates to:
  /// **'Compare'**
  String get deepCompare;

  /// No description provided for @deepBaseline.
  ///
  /// In en, this message translates to:
  /// **'Baseline'**
  String get deepBaseline;

  /// No description provided for @deepTarget.
  ///
  /// In en, this message translates to:
  /// **'Target'**
  String get deepTarget;

  /// No description provided for @deepCalendarUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Calendar unavailable'**
  String get deepCalendarUnavailable;

  /// No description provided for @deepRefreshToLoadTheNativeCalendar.
  ///
  /// In en, this message translates to:
  /// **'Refresh to load the native calendar.'**
  String get deepRefreshToLoadTheNativeCalendar;

  /// No description provided for @deepAddBlock.
  ///
  /// In en, this message translates to:
  /// **'Add block'**
  String get deepAddBlock;

  /// No description provided for @deepNoActiveReservations.
  ///
  /// In en, this message translates to:
  /// **'No active reservations'**
  String get deepNoActiveReservations;

  /// No description provided for @deepNoCalendarBlocksOrActiveTask.
  ///
  /// In en, this message translates to:
  /// **'No calendar blocks or active task commitments were found for this date.'**
  String get deepNoCalendarBlocksOrActiveTask;

  /// No description provided for @deepAvailability.
  ///
  /// In en, this message translates to:
  /// **'Availability'**
  String get deepAvailability;

  /// No description provided for @deepNoRecurringWorkingHoursConfigured.
  ///
  /// In en, this message translates to:
  /// **'No recurring working hours configured.'**
  String get deepNoRecurringWorkingHoursConfigured;

  /// No description provided for @deepReschedulingReview.
  ///
  /// In en, this message translates to:
  /// **'Rescheduling review'**
  String get deepReschedulingReview;

  /// No description provided for @deepPreviouslyApproved.
  ///
  /// In en, this message translates to:
  /// **'Previously approved'**
  String get deepPreviouslyApproved;

  /// No description provided for @deepSavedProposal.
  ///
  /// In en, this message translates to:
  /// **'Saved proposal'**
  String get deepSavedProposal;

  /// No description provided for @deepRemainingWork.
  ///
  /// In en, this message translates to:
  /// **'Remaining work'**
  String get deepRemainingWork;

  /// No description provided for @deepAffectedTasks.
  ///
  /// In en, this message translates to:
  /// **'Affected tasks'**
  String get deepAffectedTasks;

  /// No description provided for @deepMissedAllocation.
  ///
  /// In en, this message translates to:
  /// **'Missed allocation: {v0}'**
  String deepMissedAllocation(String v0);

  /// No description provided for @deepTheDependencyGraphHasChangedSince.
  ///
  /// In en, this message translates to:
  /// **'The dependency graph has changed since the baseline.'**
  String get deepTheDependencyGraphHasChangedSince;

  /// No description provided for @deepHistoricalDeadlineCannotBeMet.
  ///
  /// In en, this message translates to:
  /// **'Historical deadline cannot be met'**
  String get deepHistoricalDeadlineCannotBeMet;

  /// No description provided for @deepRemainingWorkExceedsHistoricalCapacity.
  ///
  /// In en, this message translates to:
  /// **'Remaining work exceeds historical capacity'**
  String get deepRemainingWorkExceedsHistoricalCapacity;

  /// No description provided for @deepMissingRiskCount.
  ///
  /// In en, this message translates to:
  /// **'Deadline risk is incomplete. {v0} remaining estimates are missing.'**
  String deepMissingRiskCount(String v0);

  /// No description provided for @deepRiskSummary.
  ///
  /// In en, this message translates to:
  /// **'{v0}: {v1}{v2}'**
  String deepRiskSummary(String v0, String v1, String v2);

  /// No description provided for @deepDependencyOnlyDeadlineMarginsAreOptimistic.
  ///
  /// In en, this message translates to:
  /// **'Dependency-only deadline margins are optimistic scenarios, not calendar completion guarantees.'**
  String get deepDependencyOnlyDeadlineMarginsAreOptimistic;

  /// No description provided for @deepCompareAlternatives.
  ///
  /// In en, this message translates to:
  /// **'Compare alternatives'**
  String get deepCompareAlternatives;

  /// No description provided for @deepSelectAnAlternativeToInspectIts.
  ///
  /// In en, this message translates to:
  /// **'Select an alternative to inspect its changes.'**
  String get deepSelectAnAlternativeToInspectIts;

  /// No description provided for @deepKnownRemaining.
  ///
  /// In en, this message translates to:
  /// **'Known remaining'**
  String get deepKnownRemaining;

  /// No description provided for @deepUnallocatedWork.
  ///
  /// In en, this message translates to:
  /// **'Unallocated work'**
  String get deepUnallocatedWork;

  /// No description provided for @deepUnknownEstimates.
  ///
  /// In en, this message translates to:
  /// **'Unknown estimates'**
  String get deepUnknownEstimates;

  /// No description provided for @deepIncompleteAlternative.
  ///
  /// In en, this message translates to:
  /// **'Incomplete alternative'**
  String get deepIncompleteAlternative;

  /// No description provided for @deepApproveAlternative.
  ///
  /// In en, this message translates to:
  /// **'Approve alternative'**
  String get deepApproveAlternative;

  /// No description provided for @deepCloseReviewWithoutApproval.
  ///
  /// In en, this message translates to:
  /// **'Close review without approval'**
  String get deepCloseReviewWithoutApproval;

  /// No description provided for @deepReviewClosedNoApprovalOrCommitment.
  ///
  /// In en, this message translates to:
  /// **'Review closed. No approval or commitment change.'**
  String get deepReviewClosedNoApprovalOrCommitment;

  /// No description provided for @deepSelectAProject.
  ///
  /// In en, this message translates to:
  /// **'Select a project'**
  String get deepSelectAProject;

  /// No description provided for @deepChooseAProjectInTheProject.
  ///
  /// In en, this message translates to:
  /// **'Choose a project in the Project Map, then open Planning to generate its schedule.'**
  String get deepChooseAProjectInTheProject;

  /// No description provided for @deepProjectPlanning.
  ///
  /// In en, this message translates to:
  /// **'Project planning'**
  String get deepProjectPlanning;

  /// No description provided for @deepProposalsDoNotReserveTimeConfirm.
  ///
  /// In en, this message translates to:
  /// **'Proposals do not reserve time. Confirm individual work allocations after reviewing the native feasibility report.'**
  String get deepProposalsDoNotReserveTimeConfirm;

  /// No description provided for @deepGenerateSchedule.
  ///
  /// In en, this message translates to:
  /// **'Generate schedule'**
  String get deepGenerateSchedule;

  /// No description provided for @deepScheduleVersionLabel.
  ///
  /// In en, this message translates to:
  /// **'Schedule version {v0}'**
  String deepScheduleVersionLabel(String v0);

  /// No description provided for @deepHistoricalAllocationSnapshotAnyNewCommitment.
  ///
  /// In en, this message translates to:
  /// **'Historical allocation snapshot. Any new commitment requires native validation against current constraints.'**
  String get deepHistoricalAllocationSnapshotAnyNewCommitment;

  /// No description provided for @deepNoScheduleSelected.
  ///
  /// In en, this message translates to:
  /// **'No schedule selected'**
  String get deepNoScheduleSelected;

  /// No description provided for @deepGenerateANewPreviewOrOpen.
  ///
  /// In en, this message translates to:
  /// **'Generate a new preview or open a saved version from History.'**
  String get deepGenerateANewPreviewOrOpen;

  /// No description provided for @deepNoProjectHistorySelected.
  ///
  /// In en, this message translates to:
  /// **'No project history selected'**
  String get deepNoProjectHistorySelected;

  /// No description provided for @deepChooseAProjectAndPlanningDate.
  ///
  /// In en, this message translates to:
  /// **'Choose a project and planning date.'**
  String get deepChooseAProjectAndPlanningDate;

  /// No description provided for @deepScheduleVersions.
  ///
  /// In en, this message translates to:
  /// **'Schedule versions'**
  String get deepScheduleVersions;

  /// No description provided for @deepNoSavedScheduleVersionsForThis.
  ///
  /// In en, this message translates to:
  /// **'No saved schedule versions for this date.'**
  String get deepNoSavedScheduleVersionsForThis;

  /// No description provided for @deepApprovedRescheduling.
  ///
  /// In en, this message translates to:
  /// **'Approved rescheduling'**
  String get deepApprovedRescheduling;

  /// No description provided for @deepSavedVersion.
  ///
  /// In en, this message translates to:
  /// **'Saved version'**
  String get deepSavedVersion;

  /// No description provided for @deepScheduledCounts.
  ///
  /// In en, this message translates to:
  /// **'{v0} scheduled · {v1} unscheduled'**
  String deepScheduledCounts(String v0, String v1);

  /// No description provided for @deepOpenVersion.
  ///
  /// In en, this message translates to:
  /// **'Open version'**
  String get deepOpenVersion;

  /// No description provided for @deepLatestVersions.
  ///
  /// In en, this message translates to:
  /// **'Latest versions'**
  String get deepLatestVersions;

  /// No description provided for @deepOlderVersions.
  ///
  /// In en, this message translates to:
  /// **'Older versions'**
  String get deepOlderVersions;

  /// No description provided for @deepReschedulingProposals.
  ///
  /// In en, this message translates to:
  /// **'Rescheduling proposals'**
  String get deepReschedulingProposals;

  /// No description provided for @deepPartialApprovalHistory.
  ///
  /// In en, this message translates to:
  /// **'Partial approval history'**
  String get deepPartialApprovalHistory;

  /// No description provided for @deepTheNativeHistoryScanIsBounded.
  ///
  /// In en, this message translates to:
  /// **'The native history scan is bounded. Additional historical events may exist.'**
  String get deepTheNativeHistoryScanIsBounded;

  /// No description provided for @deepNoProposalsInTheReturnedHistory.
  ///
  /// In en, this message translates to:
  /// **'No proposals in the returned history.'**
  String get deepNoProposalsInTheReturnedHistory;

  /// No description provided for @deepBaselineVersion.
  ///
  /// In en, this message translates to:
  /// **'Baseline version {v0}'**
  String deepBaselineVersion(String v0);

  /// No description provided for @deepApprovedVersion.
  ///
  /// In en, this message translates to:
  /// **'Approved as version {v0}'**
  String deepApprovedVersion(String v0);

  /// No description provided for @deepOpenReview.
  ///
  /// In en, this message translates to:
  /// **'Open review'**
  String get deepOpenReview;

  /// No description provided for @deepBackToWorkspace.
  ///
  /// In en, this message translates to:
  /// **'Back to workspace'**
  String get deepBackToWorkspace;

  /// No description provided for @deepPlan.
  ///
  /// In en, this message translates to:
  /// **'Plan'**
  String get deepPlan;

  /// No description provided for @deepPlanning.
  ///
  /// In en, this message translates to:
  /// **'Planning'**
  String get deepPlanning;

  /// No description provided for @deepRefreshPlanning.
  ///
  /// In en, this message translates to:
  /// **'Refresh planning'**
  String get deepRefreshPlanning;

  /// No description provided for @deepCalendar.
  ///
  /// In en, this message translates to:
  /// **'Calendar'**
  String get deepCalendar;

  /// No description provided for @deepSchedule.
  ///
  /// In en, this message translates to:
  /// **'Schedule'**
  String get deepSchedule;

  /// No description provided for @deepHistory.
  ///
  /// In en, this message translates to:
  /// **'History'**
  String get deepHistory;

  /// No description provided for @deepPreviousPeriod.
  ///
  /// In en, this message translates to:
  /// **'Previous period'**
  String get deepPreviousPeriod;

  /// No description provided for @deepSelectDate.
  ///
  /// In en, this message translates to:
  /// **'Select date'**
  String get deepSelectDate;

  /// No description provided for @deepNextPeriod.
  ///
  /// In en, this message translates to:
  /// **'Next period'**
  String get deepNextPeriod;

  /// No description provided for @deepToday.
  ///
  /// In en, this message translates to:
  /// **'Today'**
  String get deepToday;

  /// No description provided for @deepDay.
  ///
  /// In en, this message translates to:
  /// **'Day'**
  String get deepDay;

  /// No description provided for @deep7Days.
  ///
  /// In en, this message translates to:
  /// **'7 days'**
  String get deep7Days;

  /// No description provided for @deepUpdatingPlanningWorkspace.
  ///
  /// In en, this message translates to:
  /// **'Updating planning workspace'**
  String get deepUpdatingPlanningWorkspace;

  /// No description provided for @deepPlanningNeedsAttention.
  ///
  /// In en, this message translates to:
  /// **'Planning needs attention'**
  String get deepPlanningNeedsAttention;

  /// No description provided for @deepPlanningUpdated.
  ///
  /// In en, this message translates to:
  /// **'Planning updated'**
  String get deepPlanningUpdated;

  /// No description provided for @deepCapacity.
  ///
  /// In en, this message translates to:
  /// **'Capacity'**
  String get deepCapacity;

  /// No description provided for @deepAvailabilityNotConfigured.
  ///
  /// In en, this message translates to:
  /// **'Availability not configured'**
  String get deepAvailabilityNotConfigured;

  /// No description provided for @deepAddYourWorkingHoursBeforeGenerating.
  ///
  /// In en, this message translates to:
  /// **'Add your working hours before generating a schedule. No available time is assumed.'**
  String get deepAddYourWorkingHoursBeforeGenerating;

  /// No description provided for @deepWorkingTime.
  ///
  /// In en, this message translates to:
  /// **'Working time'**
  String get deepWorkingTime;

  /// No description provided for @deepCalendarFree.
  ///
  /// In en, this message translates to:
  /// **'Calendar-free'**
  String get deepCalendarFree;

  /// No description provided for @deepUnreserved.
  ///
  /// In en, this message translates to:
  /// **'Unreserved'**
  String get deepUnreserved;

  /// No description provided for @deepRemainingToday.
  ///
  /// In en, this message translates to:
  /// **'Remaining today'**
  String get deepRemainingToday;

  /// No description provided for @deepProportionOfWorkingTimeReserved.
  ///
  /// In en, this message translates to:
  /// **'Proportion of working time reserved'**
  String get deepProportionOfWorkingTimeReserved;

  /// No description provided for @deepReservedTime.
  ///
  /// In en, this message translates to:
  /// **'{v0} occupied or reserved'**
  String deepReservedTime(String v0);

  /// No description provided for @deepNoWorkingHoursApplyToThis.
  ///
  /// In en, this message translates to:
  /// **'No working hours apply to this date.'**
  String get deepNoWorkingHoursApplyToThis;

  /// No description provided for @deepFreeTime.
  ///
  /// In en, this message translates to:
  /// **'{v0} free'**
  String deepFreeTime(String v0);

  /// No description provided for @deepCommitted.
  ///
  /// In en, this message translates to:
  /// **'Committed'**
  String get deepCommitted;

  /// No description provided for @deepOverlappingReservation.
  ///
  /// In en, this message translates to:
  /// **'Overlapping reservation'**
  String get deepOverlappingReservation;

  /// No description provided for @deepReservationActions.
  ///
  /// In en, this message translates to:
  /// **'Reservation actions'**
  String get deepReservationActions;

  /// No description provided for @deepPostpone.
  ///
  /// In en, this message translates to:
  /// **'Postpone'**
  String get deepPostpone;

  /// No description provided for @deepResolve.
  ///
  /// In en, this message translates to:
  /// **'Resolve'**
  String get deepResolve;

  /// No description provided for @deepEffectiveDates.
  ///
  /// In en, this message translates to:
  /// **'{v0} → {v1}'**
  String deepEffectiveDates(String v0, String v1);

  /// No description provided for @deepArchiveWorkingHours2.
  ///
  /// In en, this message translates to:
  /// **'Archive working hours'**
  String get deepArchiveWorkingHours2;

  /// No description provided for @deepShowMoreCount.
  ///
  /// In en, this message translates to:
  /// **'Show more ({v0} of {v1})'**
  String deepShowMoreCount(String v0, String v1);

  /// No description provided for @deepFeasibility.
  ///
  /// In en, this message translates to:
  /// **'Feasibility'**
  String get deepFeasibility;

  /// No description provided for @deepUnscheduledWorkRemains.
  ///
  /// In en, this message translates to:
  /// **'Unscheduled work remains'**
  String get deepUnscheduledWorkRemains;

  /// No description provided for @deepNoUnscheduledEligibleWorkReported.
  ///
  /// In en, this message translates to:
  /// **'No unscheduled eligible work reported'**
  String get deepNoUnscheduledEligibleWorkReported;

  /// No description provided for @deepAllocatedWork.
  ///
  /// In en, this message translates to:
  /// **'Allocated work'**
  String get deepAllocatedWork;

  /// No description provided for @deepFreeCapacity.
  ///
  /// In en, this message translates to:
  /// **'Free capacity'**
  String get deepFreeCapacity;

  /// No description provided for @deepPreparation.
  ///
  /// In en, this message translates to:
  /// **'Preparation'**
  String get deepPreparation;

  /// No description provided for @deepRecovery.
  ///
  /// In en, this message translates to:
  /// **'Recovery'**
  String get deepRecovery;

  /// No description provided for @deepRemaining.
  ///
  /// In en, this message translates to:
  /// **'Remaining'**
  String get deepRemaining;

  /// No description provided for @deepScheduled.
  ///
  /// In en, this message translates to:
  /// **'Scheduled'**
  String get deepScheduled;

  /// No description provided for @deepUnscheduled.
  ///
  /// In en, this message translates to:
  /// **'Unscheduled'**
  String get deepUnscheduled;

  /// No description provided for @deepExcluded.
  ///
  /// In en, this message translates to:
  /// **'Excluded'**
  String get deepExcluded;

  /// No description provided for @deepZeroDuration.
  ///
  /// In en, this message translates to:
  /// **'Zero duration'**
  String get deepZeroDuration;

  /// No description provided for @deepGraphVersion.
  ///
  /// In en, this message translates to:
  /// **'Graph revision {v0} · {v1}'**
  String deepGraphVersion(String v0, String v1);

  /// No description provided for @deepTaskAllocations.
  ///
  /// In en, this message translates to:
  /// **'Task allocations'**
  String get deepTaskAllocations;

  /// No description provided for @deepNoTaskAllocationsInThisSchedule.
  ///
  /// In en, this message translates to:
  /// **'No task allocations in this schedule.'**
  String get deepNoTaskAllocationsInThisSchedule;

  /// No description provided for @deepPreparationInterval.
  ///
  /// In en, this message translates to:
  /// **'Preparation: {v0}'**
  String deepPreparationInterval(String v0);

  /// No description provided for @deepRecoveryInterval.
  ///
  /// In en, this message translates to:
  /// **'Recovery: {v0}'**
  String deepRecoveryInterval(String v0);

  /// No description provided for @deepDeadlineLabel.
  ///
  /// In en, this message translates to:
  /// **'Deadline: {v0}'**
  String deepDeadlineLabel(String v0);

  /// No description provided for @deepFindingsAndAlternatives.
  ///
  /// In en, this message translates to:
  /// **'Findings and alternatives'**
  String get deepFindingsAndAlternatives;

  /// No description provided for @deepTaskNotPresent.
  ///
  /// In en, this message translates to:
  /// **'Task not present'**
  String get deepTaskNotPresent;

  /// No description provided for @deepPlanComparison.
  ///
  /// In en, this message translates to:
  /// **'Plan comparison'**
  String get deepPlanComparison;

  /// No description provided for @deepVersionComparison.
  ///
  /// In en, this message translates to:
  /// **'Version {v0} → {v1}'**
  String deepVersionComparison(String v0, String v1);

  /// No description provided for @deepBefore.
  ///
  /// In en, this message translates to:
  /// **'Before'**
  String get deepBefore;

  /// No description provided for @deepAfter.
  ///
  /// In en, this message translates to:
  /// **'After'**
  String get deepAfter;

  /// No description provided for @deepWorkDifference.
  ///
  /// In en, this message translates to:
  /// **'Work difference'**
  String get deepWorkDifference;

  /// No description provided for @deepChangedTasks.
  ///
  /// In en, this message translates to:
  /// **'Changed tasks'**
  String get deepChangedTasks;

  /// No description provided for @deepPreviouslyUnscheduled.
  ///
  /// In en, this message translates to:
  /// **'Previously unscheduled'**
  String get deepPreviouslyUnscheduled;

  /// No description provided for @deepNowUnscheduled.
  ///
  /// In en, this message translates to:
  /// **'Now unscheduled'**
  String get deepNowUnscheduled;

  /// No description provided for @deepNoTaskLevelAllocationDifferences.
  ///
  /// In en, this message translates to:
  /// **'No task-level allocation differences.'**
  String get deepNoTaskLevelAllocationDifferences;

  /// No description provided for @deepStartDifference.
  ///
  /// In en, this message translates to:
  /// **'Start difference: {v0}'**
  String deepStartDifference(String v0);

  /// No description provided for @deepPriority15.
  ///
  /// In en, this message translates to:
  /// **'Priority (1–5)'**
  String get deepPriority15;

  /// No description provided for @deepStartDate.
  ///
  /// In en, this message translates to:
  /// **'Start date'**
  String get deepStartDate;

  /// No description provided for @deepName.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get deepName;

  /// No description provided for @deepClassificationColor.
  ///
  /// In en, this message translates to:
  /// **'Classification color'**
  String get deepClassificationColor;

  /// No description provided for @deepOptional.
  ///
  /// In en, this message translates to:
  /// **'Optional'**
  String get deepOptional;

  /// No description provided for @deepOrder.
  ///
  /// In en, this message translates to:
  /// **'Order'**
  String get deepOrder;

  /// No description provided for @deepDesiredOutcome.
  ///
  /// In en, this message translates to:
  /// **'Desired outcome'**
  String get deepDesiredOutcome;

  /// No description provided for @deepSuccessCriteria.
  ///
  /// In en, this message translates to:
  /// **'Success criteria'**
  String get deepSuccessCriteria;

  /// No description provided for @deepMetricName.
  ///
  /// In en, this message translates to:
  /// **'Metric name'**
  String get deepMetricName;

  /// No description provided for @deepDirection.
  ///
  /// In en, this message translates to:
  /// **'Direction'**
  String get deepDirection;

  /// No description provided for @deepTargetValue.
  ///
  /// In en, this message translates to:
  /// **'Target value'**
  String get deepTargetValue;

  /// No description provided for @deepCurrentMeasurement.
  ///
  /// In en, this message translates to:
  /// **'Current measurement'**
  String get deepCurrentMeasurement;

  /// No description provided for @deepBaselineValue.
  ///
  /// In en, this message translates to:
  /// **'Baseline value'**
  String get deepBaselineValue;

  /// No description provided for @deepUnit.
  ///
  /// In en, this message translates to:
  /// **'Unit'**
  String get deepUnit;

  /// No description provided for @deepAcceptableMinimum.
  ///
  /// In en, this message translates to:
  /// **'Acceptable minimum'**
  String get deepAcceptableMinimum;

  /// No description provided for @deepAcceptableMaximum.
  ///
  /// In en, this message translates to:
  /// **'Acceptable maximum'**
  String get deepAcceptableMaximum;

  /// No description provided for @deepTargetDateAndTime.
  ///
  /// In en, this message translates to:
  /// **'Target date and time'**
  String get deepTargetDateAndTime;

  /// No description provided for @deepSequence.
  ///
  /// In en, this message translates to:
  /// **'Sequence'**
  String get deepSequence;

  /// No description provided for @deepAcceptanceCriteria.
  ///
  /// In en, this message translates to:
  /// **'Acceptance criteria'**
  String get deepAcceptanceCriteria;

  /// No description provided for @deepMilestone.
  ///
  /// In en, this message translates to:
  /// **'Milestone'**
  String get deepMilestone;

  /// No description provided for @deepTaskType.
  ///
  /// In en, this message translates to:
  /// **'Task type'**
  String get deepTaskType;

  /// No description provided for @deepProject.
  ///
  /// In en, this message translates to:
  /// **'Project'**
  String get deepProject;

  /// No description provided for @deepParentTask.
  ///
  /// In en, this message translates to:
  /// **'Parent task'**
  String get deepParentTask;

  /// No description provided for @deepMinimumEffortMinutes.
  ///
  /// In en, this message translates to:
  /// **'Minimum effort (minutes)'**
  String get deepMinimumEffortMinutes;

  /// No description provided for @deepLikelyEffortMinutes.
  ///
  /// In en, this message translates to:
  /// **'Likely effort (minutes)'**
  String get deepLikelyEffortMinutes;

  /// No description provided for @deepMaximumEffortMinutes.
  ///
  /// In en, this message translates to:
  /// **'Maximum effort (minutes)'**
  String get deepMaximumEffortMinutes;

  /// No description provided for @deepDeadlineType.
  ///
  /// In en, this message translates to:
  /// **'Deadline type'**
  String get deepDeadlineType;

  /// No description provided for @deepDueDate.
  ///
  /// In en, this message translates to:
  /// **'Due date'**
  String get deepDueDate;

  /// No description provided for @deepDueDateAndTime.
  ///
  /// In en, this message translates to:
  /// **'Due date and time'**
  String get deepDueDateAndTime;

  /// No description provided for @deepFlexibleUntil.
  ///
  /// In en, this message translates to:
  /// **'Flexible until'**
  String get deepFlexibleUntil;

  /// No description provided for @deepRequiredForCompletion.
  ///
  /// In en, this message translates to:
  /// **'Required for completion'**
  String get deepRequiredForCompletion;

  /// No description provided for @deepPosition.
  ///
  /// In en, this message translates to:
  /// **'Position'**
  String get deepPosition;

  /// No description provided for @deepPredecessorTask.
  ///
  /// In en, this message translates to:
  /// **'Predecessor task'**
  String get deepPredecessorTask;

  /// No description provided for @deepSuccessorTask.
  ///
  /// In en, this message translates to:
  /// **'Successor task'**
  String get deepSuccessorTask;

  /// No description provided for @deepTagName.
  ///
  /// In en, this message translates to:
  /// **'Tag name'**
  String get deepTagName;

  /// No description provided for @deepFrequency.
  ///
  /// In en, this message translates to:
  /// **'Frequency'**
  String get deepFrequency;

  /// No description provided for @deepInterval.
  ///
  /// In en, this message translates to:
  /// **'Interval'**
  String get deepInterval;

  /// No description provided for @deepWeekdays.
  ///
  /// In en, this message translates to:
  /// **'Weekdays'**
  String get deepWeekdays;

  /// No description provided for @deepWeeklyRules0Sun1Mon.
  ///
  /// In en, this message translates to:
  /// **'Weekly rules: 0=Sun, 1=Mon, …, 6=Sat'**
  String get deepWeeklyRules0Sun1Mon;

  /// No description provided for @deepDayOfMonth.
  ///
  /// In en, this message translates to:
  /// **'Day of month'**
  String get deepDayOfMonth;

  /// No description provided for @deepMonthlyRulesOnly.
  ///
  /// In en, this message translates to:
  /// **'Monthly rules only'**
  String get deepMonthlyRulesOnly;

  /// No description provided for @deepLocalTime.
  ///
  /// In en, this message translates to:
  /// **'Local time'**
  String get deepLocalTime;

  /// No description provided for @deepEndDate.
  ///
  /// In en, this message translates to:
  /// **'End date'**
  String get deepEndDate;

  /// No description provided for @deepMaximumOccurrences.
  ///
  /// In en, this message translates to:
  /// **'Maximum occurrences'**
  String get deepMaximumOccurrences;

  /// No description provided for @deepIdeaOrThought.
  ///
  /// In en, this message translates to:
  /// **'Idea or thought'**
  String get deepIdeaOrThought;

  /// No description provided for @deepProjects.
  ///
  /// In en, this message translates to:
  /// **'Projects'**
  String get deepProjects;

  /// No description provided for @deepLifeAreas.
  ///
  /// In en, this message translates to:
  /// **'Life areas'**
  String get deepLifeAreas;

  /// No description provided for @deepInbox.
  ///
  /// In en, this message translates to:
  /// **'Inbox'**
  String get deepInbox;

  /// No description provided for @deepTaskDependency.
  ///
  /// In en, this message translates to:
  /// **'Task dependency'**
  String get deepTaskDependency;

  /// No description provided for @deepRecurring.
  ///
  /// In en, this message translates to:
  /// **'Recurring'**
  String get deepRecurring;

  /// No description provided for @deepProject2.
  ///
  /// In en, this message translates to:
  /// **'project'**
  String get deepProject2;

  /// No description provided for @deepLifeArea2.
  ///
  /// In en, this message translates to:
  /// **'life area'**
  String get deepLifeArea2;

  /// No description provided for @deepTask.
  ///
  /// In en, this message translates to:
  /// **'task'**
  String get deepTask;

  /// No description provided for @deepMilestone2.
  ///
  /// In en, this message translates to:
  /// **'milestone'**
  String get deepMilestone2;

  /// No description provided for @deepTag.
  ///
  /// In en, this message translates to:
  /// **'tag'**
  String get deepTag;

  /// No description provided for @deepGoals2.
  ///
  /// In en, this message translates to:
  /// **'goals'**
  String get deepGoals2;

  /// No description provided for @deepMetrics2.
  ///
  /// In en, this message translates to:
  /// **'metrics'**
  String get deepMetrics2;

  /// No description provided for @deepMilestones2.
  ///
  /// In en, this message translates to:
  /// **'milestones'**
  String get deepMilestones2;

  /// No description provided for @deepDeliverables2.
  ///
  /// In en, this message translates to:
  /// **'deliverables'**
  String get deepDeliverables2;

  /// No description provided for @deepInbox2.
  ///
  /// In en, this message translates to:
  /// **'inbox'**
  String get deepInbox2;

  /// No description provided for @deepDefinitionOfDone2.
  ///
  /// In en, this message translates to:
  /// **'definition of done'**
  String get deepDefinitionOfDone2;

  /// No description provided for @deepDependencies2.
  ///
  /// In en, this message translates to:
  /// **'dependencies'**
  String get deepDependencies2;

  /// No description provided for @deepRecurrence2.
  ///
  /// In en, this message translates to:
  /// **'recurrence'**
  String get deepRecurrence2;

  /// No description provided for @deepMinimumEffort.
  ///
  /// In en, this message translates to:
  /// **'Minimum effort'**
  String get deepMinimumEffort;

  /// No description provided for @deepLikelyEffort.
  ///
  /// In en, this message translates to:
  /// **'Likely effort'**
  String get deepLikelyEffort;

  /// No description provided for @deepMaximumEffort.
  ///
  /// In en, this message translates to:
  /// **'Maximum effort'**
  String get deepMaximumEffort;

  /// No description provided for @deepSelect.
  ///
  /// In en, this message translates to:
  /// **'Select'**
  String get deepSelect;

  /// No description provided for @deepSelectOrCreate.
  ///
  /// In en, this message translates to:
  /// **'Select or create'**
  String get deepSelectOrCreate;

  /// No description provided for @deepOngoing.
  ///
  /// In en, this message translates to:
  /// **'Ongoing'**
  String get deepOngoing;

  /// No description provided for @deepSunday.
  ///
  /// In en, this message translates to:
  /// **'Sunday'**
  String get deepSunday;

  /// No description provided for @deepMonday.
  ///
  /// In en, this message translates to:
  /// **'Monday'**
  String get deepMonday;

  /// No description provided for @deepTuesday.
  ///
  /// In en, this message translates to:
  /// **'Tuesday'**
  String get deepTuesday;

  /// No description provided for @deepWednesday.
  ///
  /// In en, this message translates to:
  /// **'Wednesday'**
  String get deepWednesday;

  /// No description provided for @deepThursday.
  ///
  /// In en, this message translates to:
  /// **'Thursday'**
  String get deepThursday;

  /// No description provided for @deepFriday.
  ///
  /// In en, this message translates to:
  /// **'Friday'**
  String get deepFriday;

  /// No description provided for @deepSaturday.
  ///
  /// In en, this message translates to:
  /// **'Saturday'**
  String get deepSaturday;

  /// No description provided for @deepAppointment.
  ///
  /// In en, this message translates to:
  /// **'Appointment'**
  String get deepAppointment;

  /// No description provided for @deepProtectedTime.
  ///
  /// In en, this message translates to:
  /// **'Protected time'**
  String get deepProtectedTime;

  /// No description provided for @deepBreak.
  ///
  /// In en, this message translates to:
  /// **'Break'**
  String get deepBreak;

  /// No description provided for @deepUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Unavailable'**
  String get deepUnavailable;

  /// No description provided for @deepNotAllocated.
  ///
  /// In en, this message translates to:
  /// **'Not allocated'**
  String get deepNotAllocated;

  /// No description provided for @deepAllocated.
  ///
  /// In en, this message translates to:
  /// **'Allocated'**
  String get deepAllocated;

  /// No description provided for @deepAlreadyCommitted.
  ///
  /// In en, this message translates to:
  /// **'Already committed'**
  String get deepAlreadyCommitted;

  /// No description provided for @deepRemainingEffortUnknown.
  ///
  /// In en, this message translates to:
  /// **'Remaining effort unknown'**
  String get deepRemainingEffortUnknown;

  /// No description provided for @deepPreparationRequired.
  ///
  /// In en, this message translates to:
  /// **'Preparation required'**
  String get deepPreparationRequired;

  /// No description provided for @deepEstimateRequired.
  ///
  /// In en, this message translates to:
  /// **'Estimate required'**
  String get deepEstimateRequired;

  /// No description provided for @deepBlockedByDependencies.
  ///
  /// In en, this message translates to:
  /// **'Blocked by dependencies'**
  String get deepBlockedByDependencies;

  /// No description provided for @deepExceedsFocusDurationLimit.
  ///
  /// In en, this message translates to:
  /// **'Exceeds focus duration limit'**
  String get deepExceedsFocusDurationLimit;

  /// No description provided for @deepInsufficientPreparationOrRecoveryTime.
  ///
  /// In en, this message translates to:
  /// **'Insufficient preparation or recovery time'**
  String get deepInsufficientPreparationOrRecoveryTime;

  /// No description provided for @deepInsufficientCapacity.
  ///
  /// In en, this message translates to:
  /// **'Insufficient capacity'**
  String get deepInsufficientCapacity;

  /// No description provided for @deepPriorityFirst.
  ///
  /// In en, this message translates to:
  /// **'Priority first'**
  String get deepPriorityFirst;

  /// No description provided for @deepDeadlineFirst.
  ///
  /// In en, this message translates to:
  /// **'Deadline first'**
  String get deepDeadlineFirst;

  /// No description provided for @deepAffectedWorkFirst.
  ///
  /// In en, this message translates to:
  /// **'Affected work first'**
  String get deepAffectedWorkFirst;

  /// No description provided for @deepActive.
  ///
  /// In en, this message translates to:
  /// **'Active'**
  String get deepActive;

  /// No description provided for @deepDraft.
  ///
  /// In en, this message translates to:
  /// **'Draft'**
  String get deepDraft;

  /// No description provided for @deepPlanned.
  ///
  /// In en, this message translates to:
  /// **'Planned'**
  String get deepPlanned;

  /// No description provided for @deepPaused.
  ///
  /// In en, this message translates to:
  /// **'Paused'**
  String get deepPaused;

  /// No description provided for @deepAccepted.
  ///
  /// In en, this message translates to:
  /// **'Accepted'**
  String get deepAccepted;

  /// No description provided for @deepRejected.
  ///
  /// In en, this message translates to:
  /// **'Rejected'**
  String get deepRejected;

  /// No description provided for @deepProcessed.
  ///
  /// In en, this message translates to:
  /// **'Processed'**
  String get deepProcessed;

  /// No description provided for @deepWaived.
  ///
  /// In en, this message translates to:
  /// **'Waived'**
  String get deepWaived;

  /// No description provided for @deepOpen.
  ///
  /// In en, this message translates to:
  /// **'Open'**
  String get deepOpen;

  /// No description provided for @deepHard.
  ///
  /// In en, this message translates to:
  /// **'Hard'**
  String get deepHard;

  /// No description provided for @deepFlexible.
  ///
  /// In en, this message translates to:
  /// **'Flexible'**
  String get deepFlexible;

  /// No description provided for @deepTask2.
  ///
  /// In en, this message translates to:
  /// **'Task'**
  String get deepTask2;

  /// No description provided for @deepHabit.
  ///
  /// In en, this message translates to:
  /// **'Habit'**
  String get deepHabit;

  /// No description provided for @deepEvent.
  ///
  /// In en, this message translates to:
  /// **'Event'**
  String get deepEvent;

  /// No description provided for @deepIncrease.
  ///
  /// In en, this message translates to:
  /// **'Increase'**
  String get deepIncrease;

  /// No description provided for @deepDecrease.
  ///
  /// In en, this message translates to:
  /// **'Decrease'**
  String get deepDecrease;

  /// No description provided for @deepMaintain.
  ///
  /// In en, this message translates to:
  /// **'Maintain'**
  String get deepMaintain;

  /// No description provided for @deepDaily.
  ///
  /// In en, this message translates to:
  /// **'Daily'**
  String get deepDaily;

  /// No description provided for @deepWeekly.
  ///
  /// In en, this message translates to:
  /// **'Weekly'**
  String get deepWeekly;

  /// No description provided for @deepMonthly.
  ///
  /// In en, this message translates to:
  /// **'Monthly'**
  String get deepMonthly;

  /// No description provided for @deepFinishToStart.
  ///
  /// In en, this message translates to:
  /// **'Finish to start'**
  String get deepFinishToStart;

  /// No description provided for @deepStartToStart.
  ///
  /// In en, this message translates to:
  /// **'Start to start'**
  String get deepStartToStart;

  /// No description provided for @deepFinishToFinish.
  ///
  /// In en, this message translates to:
  /// **'Finish to finish'**
  String get deepFinishToFinish;

  /// No description provided for @deepStartToFinish.
  ///
  /// In en, this message translates to:
  /// **'Start to finish'**
  String get deepStartToFinish;

  /// No description provided for @deepThesisProject.
  ///
  /// In en, this message translates to:
  /// **'Thesis-project'**
  String get deepThesisProject;

  /// No description provided for @deepSoftwareProject.
  ///
  /// In en, this message translates to:
  /// **'Software-project'**
  String get deepSoftwareProject;

  /// No description provided for @deepJobSearch.
  ///
  /// In en, this message translates to:
  /// **'Job-search'**
  String get deepJobSearch;

  /// No description provided for @deepCustom.
  ///
  /// In en, this message translates to:
  /// **'Custom'**
  String get deepCustom;

  /// No description provided for @deepComplete.
  ///
  /// In en, this message translates to:
  /// **'Complete'**
  String get deepComplete;

  /// No description provided for @deepWaive.
  ///
  /// In en, this message translates to:
  /// **'Waive'**
  String get deepWaive;

  /// No description provided for @deepReopen.
  ///
  /// In en, this message translates to:
  /// **'Reopen'**
  String get deepReopen;

  /// No description provided for @deepRemove.
  ///
  /// In en, this message translates to:
  /// **'Remove'**
  String get deepRemove;

  /// No description provided for @deepStop.
  ///
  /// In en, this message translates to:
  /// **'Stop'**
  String get deepStop;

  /// No description provided for @deepProcess.
  ///
  /// In en, this message translates to:
  /// **'Process'**
  String get deepProcess;

  /// No description provided for @deepManual.
  ///
  /// In en, this message translates to:
  /// **'Manual'**
  String get deepManual;

  /// No description provided for @deepWithinRange.
  ///
  /// In en, this message translates to:
  /// **'Within range'**
  String get deepWithinRange;

  /// No description provided for @deepAboveRange.
  ///
  /// In en, this message translates to:
  /// **'Above range'**
  String get deepAboveRange;

  /// No description provided for @deepBelowRange.
  ///
  /// In en, this message translates to:
  /// **'Below range'**
  String get deepBelowRange;

  /// No description provided for @deepAtRisk.
  ///
  /// In en, this message translates to:
  /// **'At risk'**
  String get deepAtRisk;

  /// No description provided for @deepBlocked.
  ///
  /// In en, this message translates to:
  /// **'Blocked'**
  String get deepBlocked;

  /// No description provided for @deepUnknown.
  ///
  /// In en, this message translates to:
  /// **'Unknown'**
  String get deepUnknown;

  /// No description provided for @deepRisk.
  ///
  /// In en, this message translates to:
  /// **'Risk'**
  String get deepRisk;

  /// No description provided for @deepCritical.
  ///
  /// In en, this message translates to:
  /// **'Critical'**
  String get deepCritical;

  /// No description provided for @deepLate.
  ///
  /// In en, this message translates to:
  /// **'Late'**
  String get deepLate;

  /// No description provided for @deepFeasible.
  ///
  /// In en, this message translates to:
  /// **'Feasible'**
  String get deepFeasible;

  /// No description provided for @deepInfeasible.
  ///
  /// In en, this message translates to:
  /// **'Infeasible'**
  String get deepInfeasible;

  /// No description provided for @deepPartial.
  ///
  /// In en, this message translates to:
  /// **'Partial'**
  String get deepPartial;

  /// No description provided for @deepUnallocated.
  ///
  /// In en, this message translates to:
  /// **'Unallocated'**
  String get deepUnallocated;

  /// No description provided for @deepUnchanged.
  ///
  /// In en, this message translates to:
  /// **'Unchanged'**
  String get deepUnchanged;

  /// No description provided for @deepAdded.
  ///
  /// In en, this message translates to:
  /// **'Added'**
  String get deepAdded;

  /// No description provided for @deepRemoved.
  ///
  /// In en, this message translates to:
  /// **'Removed'**
  String get deepRemoved;

  /// No description provided for @deepChanged.
  ///
  /// In en, this message translates to:
  /// **'Changed'**
  String get deepChanged;

  /// No description provided for @deepPending.
  ///
  /// In en, this message translates to:
  /// **'Pending'**
  String get deepPending;

  /// No description provided for @deepNotConfigured.
  ///
  /// In en, this message translates to:
  /// **'Not configured'**
  String get deepNotConfigured;

  /// No description provided for @deepConfigured.
  ///
  /// In en, this message translates to:
  /// **'Configured'**
  String get deepConfigured;

  /// No description provided for @deepNotAssessed.
  ///
  /// In en, this message translates to:
  /// **'Not assessed'**
  String get deepNotAssessed;

  /// No description provided for @deepAvailable.
  ///
  /// In en, this message translates to:
  /// **'Available'**
  String get deepAvailable;

  /// No description provided for @deepYes.
  ///
  /// In en, this message translates to:
  /// **'Yes'**
  String get deepYes;

  /// No description provided for @deepGoal.
  ///
  /// In en, this message translates to:
  /// **'Goal'**
  String get deepGoal;

  /// No description provided for @deepIdea.
  ///
  /// In en, this message translates to:
  /// **'Idea'**
  String get deepIdea;

  /// No description provided for @deepNote.
  ///
  /// In en, this message translates to:
  /// **'Note'**
  String get deepNote;

  /// No description provided for @deepCapture.
  ///
  /// In en, this message translates to:
  /// **'Capture'**
  String get deepCapture;

  /// No description provided for @deepText.
  ///
  /// In en, this message translates to:
  /// **'Text'**
  String get deepText;

  /// No description provided for @deepNumber.
  ///
  /// In en, this message translates to:
  /// **'Number'**
  String get deepNumber;

  /// No description provided for @deepDate.
  ///
  /// In en, this message translates to:
  /// **'Date'**
  String get deepDate;

  /// No description provided for @deepString.
  ///
  /// In en, this message translates to:
  /// **'String'**
  String get deepString;

  /// No description provided for @deepBoolean.
  ///
  /// In en, this message translates to:
  /// **'Boolean'**
  String get deepBoolean;

  /// No description provided for @deepSelectATimeZone.
  ///
  /// In en, this message translates to:
  /// **'Select a time zone.'**
  String get deepSelectATimeZone;

  /// No description provided for @deepSelectASupportedTimeZone.
  ///
  /// In en, this message translates to:
  /// **'Select a supported time zone.'**
  String get deepSelectASupportedTimeZone;

  /// No description provided for @deepEnterADateInYearMonth.
  ///
  /// In en, this message translates to:
  /// **'Enter a date in year-month-day order.'**
  String get deepEnterADateInYearMonth;

  /// No description provided for @deepEnterAValidCalendarDate.
  ///
  /// In en, this message translates to:
  /// **'Enter a valid calendar date.'**
  String get deepEnterAValidCalendarDate;

  /// No description provided for @deepThisCalendarDateDoesNotExist.
  ///
  /// In en, this message translates to:
  /// **'This calendar date does not exist.'**
  String get deepThisCalendarDateDoesNotExist;

  /// No description provided for @deepEnterADateOptionallyFollowedBy.
  ///
  /// In en, this message translates to:
  /// **'Enter a date, optionally followed by a time such as 09:30.'**
  String get deepEnterADateOptionallyFollowedBy;

  /// No description provided for @deepEnterAValidTime.
  ///
  /// In en, this message translates to:
  /// **'Enter a valid time.'**
  String get deepEnterAValidTime;

  /// No description provided for @deepTheTimeOffsetIsInvalid.
  ///
  /// In en, this message translates to:
  /// **'The time offset is invalid.'**
  String get deepTheTimeOffsetIsInvalid;

  /// No description provided for @deepChooseASpecificTime.
  ///
  /// In en, this message translates to:
  /// **'Choose a specific time.'**
  String get deepChooseASpecificTime;

  /// No description provided for @deepTheSelectedDateAndTimeAre.
  ///
  /// In en, this message translates to:
  /// **'The selected date and time are invalid.'**
  String get deepTheSelectedDateAndTimeAre;

  /// No description provided for @deepThisTimeDoesNotExistBecause.
  ///
  /// In en, this message translates to:
  /// **'This time does not exist because the clocks change. Choose another time.'**
  String get deepThisTimeDoesNotExistBecause;

  /// No description provided for @deepThisTimeOccursTwiceBecauseThe.
  ///
  /// In en, this message translates to:
  /// **'This time occurs twice because the clocks change. Choose another time or provide an explicit offset.'**
  String get deepThisTimeOccursTwiceBecauseThe;

  /// No description provided for @deepTheSelectedTimeIsOutsideThe.
  ///
  /// In en, this message translates to:
  /// **'The selected time is outside the supported range.'**
  String get deepTheSelectedTimeIsOutsideThe;

  /// No description provided for @deepEffortCannotBeNegative.
  ///
  /// In en, this message translates to:
  /// **'Effort cannot be negative.'**
  String get deepEffortCannotBeNegative;

  /// No description provided for @deepProvideAllThreeEffortEstimatesOr.
  ///
  /// In en, this message translates to:
  /// **'Provide all three effort estimates, or only the likely effort.'**
  String get deepProvideAllThreeEffortEstimatesOr;

  /// No description provided for @deepEffortMustBeOrderedMinimumLikely.
  ///
  /// In en, this message translates to:
  /// **'Effort must be ordered: minimum ≤ likely ≤ maximum.'**
  String get deepEffortMustBeOrderedMinimumLikely;

  /// No description provided for @deepChooseEitherADateOnlyDeadline.
  ///
  /// In en, this message translates to:
  /// **'Choose either a date-only deadline or a specific time.'**
  String get deepChooseEitherADateOnlyDeadline;

  /// No description provided for @deepSetADueDateOrClear.
  ///
  /// In en, this message translates to:
  /// **'Set a due date or clear the deadline fields.'**
  String get deepSetADueDateOrClear;

  /// No description provided for @deepAHardDeadlineCannotHaveA.
  ///
  /// In en, this message translates to:
  /// **'A hard deadline cannot have a flexible adjustment boundary.'**
  String get deepAHardDeadlineCannotHaveA;

  /// No description provided for @deepFlexibleUntilCannotBeEarlierThan.
  ///
  /// In en, this message translates to:
  /// **'Flexible until cannot be earlier than the due date.'**
  String get deepFlexibleUntilCannotBeEarlierThan;

  /// No description provided for @deepPlanningDurationsMustBeBetween0.
  ///
  /// In en, this message translates to:
  /// **'Planning durations must be between 0 and 1440 minutes'**
  String get deepPlanningDurationsMustBeBetween0;

  /// No description provided for @deepTheRecordChangedOrConflictsWith.
  ///
  /// In en, this message translates to:
  /// **'The record changed or conflicts with an existing record. Reload and review the current state before trying again.'**
  String get deepTheRecordChangedOrConflictsWith;

  /// No description provided for @deepTheSubmittedValuesAreInvalidReview.
  ///
  /// In en, this message translates to:
  /// **'The submitted values are invalid. Review the fields and constraints.'**
  String get deepTheSubmittedValuesAreInvalidReview;

  /// No description provided for @deepTheCurrentStateDoesNotAllow.
  ///
  /// In en, this message translates to:
  /// **'The current state does not allow this operation.'**
  String get deepTheCurrentStateDoesNotAllow;

  /// No description provided for @deepTheRecordNoLongerExistsOr.
  ///
  /// In en, this message translates to:
  /// **'The record no longer exists or is unavailable.'**
  String get deepTheRecordNoLongerExistsOr;

  /// No description provided for @deepUpdateTheNativeFINISHLINELibraryTo.
  ///
  /// In en, this message translates to:
  /// **'Update the native FINISHLINE library to use this operation.'**
  String get deepUpdateTheNativeFINISHLINELibraryTo;

  /// No description provided for @deepTheLocalConnectionChangedReloadBefore.
  ///
  /// In en, this message translates to:
  /// **'The local connection changed. Reload before retrying.'**
  String get deepTheLocalConnectionChangedReloadBefore;

  /// No description provided for @deepTheOperationCouldNotBeCompleted.
  ///
  /// In en, this message translates to:
  /// **'The operation could not be completed.'**
  String get deepTheOperationCouldNotBeCompleted;

  /// No description provided for @deepEnterNonNegativeWholeMinutesOr.
  ///
  /// In en, this message translates to:
  /// **'Enter non-negative whole minutes, or exact hours such as 1.5 or 1h 30m.'**
  String get deepEnterNonNegativeWholeMinutesOr;

  /// No description provided for @deepSomeWorkRemainsUnscheduledExplicitAcknowledgement.
  ///
  /// In en, this message translates to:
  /// **'Some work remains unscheduled. Explicit acknowledgement is required.\n\n'**
  String get deepSomeWorkRemainsUnscheduledExplicitAcknowledgement;

  /// No description provided for @deepSlackTime.
  ///
  /// In en, this message translates to:
  /// **' · {v0} slack'**
  String deepSlackTime(String v0);

  /// No description provided for @deepChooseTime.
  ///
  /// In en, this message translates to:
  /// **'Choose time'**
  String get deepChooseTime;

  /// No description provided for @deepChooseDate.
  ///
  /// In en, this message translates to:
  /// **'Choose date'**
  String get deepChooseDate;

  /// No description provided for @deepChooseADateAndTime.
  ///
  /// In en, this message translates to:
  /// **'Choose a date and time.'**
  String get deepChooseADateAndTime;

  /// No description provided for @deepDateOnlyMeansEndOfDay.
  ///
  /// In en, this message translates to:
  /// **'Date only means end of day.'**
  String get deepDateOnlyMeansEndOfDay;

  /// No description provided for @deepDateOnlyMeansStartOfDay.
  ///
  /// In en, this message translates to:
  /// **'Date only means start of day.'**
  String get deepDateOnlyMeansStartOfDay;

  /// No description provided for @deepMin.
  ///
  /// In en, this message translates to:
  /// **'min'**
  String get deepMin;

  /// No description provided for @deepHr.
  ///
  /// In en, this message translates to:
  /// **'hr'**
  String get deepHr;

  /// No description provided for @deep15Or1h30m.
  ///
  /// In en, this message translates to:
  /// **'1.5 or 1h 30m'**
  String get deep15Or1h30m;

  /// No description provided for @deepStartStart.
  ///
  /// In en, this message translates to:
  /// **'Start → Start'**
  String get deepStartStart;

  /// No description provided for @deepStartFinish.
  ///
  /// In en, this message translates to:
  /// **'Start → Finish'**
  String get deepStartFinish;

  /// No description provided for @deepFinishFinish.
  ///
  /// In en, this message translates to:
  /// **'Finish → Finish'**
  String get deepFinishFinish;

  /// No description provided for @deepFinishStart.
  ///
  /// In en, this message translates to:
  /// **'Finish → Start'**
  String get deepFinishStart;

  /// No description provided for @deepLocallyEligible.
  ///
  /// In en, this message translates to:
  /// **'Locally eligible'**
  String get deepLocallyEligible;

  /// No description provided for @deepStartBlocked.
  ///
  /// In en, this message translates to:
  /// **'Start blocked'**
  String get deepStartBlocked;

  /// No description provided for @deepTimingUnverified.
  ///
  /// In en, this message translates to:
  /// **'Timing unverified'**
  String get deepTimingUnverified;

  /// No description provided for @deepNoTasksToAnalyse.
  ///
  /// In en, this message translates to:
  /// **'No tasks to analyse'**
  String get deepNoTasksToAnalyse;

  /// No description provided for @deepCriticalPathNeedsEffortEstimates.
  ///
  /// In en, this message translates to:
  /// **'Critical path needs effort estimates'**
  String get deepCriticalPathNeedsEffortEstimates;

  /// No description provided for @deepParentTaskEffortNeedsClarification.
  ///
  /// In en, this message translates to:
  /// **'Parent-task effort needs clarification'**
  String get deepParentTaskEffortNeedsClarification;

  /// No description provided for @deepCriticalPathUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Critical path unavailable'**
  String get deepCriticalPathUnavailable;

  /// No description provided for @deepViewAllDependencies.
  ///
  /// In en, this message translates to:
  /// **'View all dependencies'**
  String get deepViewAllDependencies;

  /// No description provided for @deepClose.
  ///
  /// In en, this message translates to:
  /// **'Close'**
  String get deepClose;

  /// No description provided for @deepLinkLag.
  ///
  /// In en, this message translates to:
  /// **'{v0} · {v1} min lag'**
  String deepLinkLag(String v0, String v1);

  /// No description provided for @deepLocalDependencyEvidenceOnlyExternalPrerequisites.
  ///
  /// In en, this message translates to:
  /// **'Local dependency evidence only. External prerequisites and calendar availability are not verified by this map.'**
  String get deepLocalDependencyEvidenceOnlyExternalPrerequisites;

  /// No description provided for @deepRestoreAutomaticPosition.
  ///
  /// In en, this message translates to:
  /// **'Restore automatic position'**
  String get deepRestoreAutomaticPosition;

  /// No description provided for @deepMoveNode.
  ///
  /// In en, this message translates to:
  /// **'Move node'**
  String get deepMoveNode;

  /// No description provided for @deepSelectingPosition.
  ///
  /// In en, this message translates to:
  /// **'Selecting position'**
  String get deepSelectingPosition;

  /// No description provided for @deepNoLocalDependents.
  ///
  /// In en, this message translates to:
  /// **'No local dependents'**
  String get deepNoLocalDependents;

  /// No description provided for @deepDependents.
  ///
  /// In en, this message translates to:
  /// **'Dependents'**
  String get deepDependents;

  /// No description provided for @deepNoLocalPrerequisites.
  ///
  /// In en, this message translates to:
  /// **'No local prerequisites'**
  String get deepNoLocalPrerequisites;

  /// No description provided for @deepPrerequisites.
  ///
  /// In en, this message translates to:
  /// **'Prerequisites'**
  String get deepPrerequisites;

  /// No description provided for @deepDependencyCount.
  ///
  /// In en, this message translates to:
  /// **'Dependencies ({v0})'**
  String deepDependencyCount(String v0);

  /// No description provided for @deepDependencyLagTimingIsUnverified.
  ///
  /// In en, this message translates to:
  /// **'Dependency lag timing is unverified'**
  String get deepDependencyLagTimingIsUnverified;

  /// No description provided for @deepCompletionIsDependencyBlocked.
  ///
  /// In en, this message translates to:
  /// **'Completion is dependency-blocked'**
  String get deepCompletionIsDependencyBlocked;

  /// No description provided for @deepBaselineFloat.
  ///
  /// In en, this message translates to:
  /// **'{v0} min baseline float'**
  String deepBaselineFloat(String v0);

  /// No description provided for @deepCriticalTask.
  ///
  /// In en, this message translates to:
  /// **'Critical task'**
  String get deepCriticalTask;

  /// No description provided for @deepTaskDetails.
  ///
  /// In en, this message translates to:
  /// **'Task details'**
  String get deepTaskDetails;

  /// No description provided for @deepEditTask.
  ///
  /// In en, this message translates to:
  /// **'Edit task'**
  String get deepEditTask;

  /// No description provided for @deepStartFocus.
  ///
  /// In en, this message translates to:
  /// **'Start focus'**
  String get deepStartFocus;

  /// No description provided for @deepEstimatedEffort.
  ///
  /// In en, this message translates to:
  /// **'{v0} estimated'**
  String deepEstimatedEffort(String v0);

  /// No description provided for @deepEstimateNotProvided.
  ///
  /// In en, this message translates to:
  /// **'Estimate not provided'**
  String get deepEstimateNotProvided;

  /// No description provided for @deepRenameTask.
  ///
  /// In en, this message translates to:
  /// **'Rename task'**
  String get deepRenameTask;

  /// No description provided for @deepProjectMap.
  ///
  /// In en, this message translates to:
  /// **'Project map'**
  String get deepProjectMap;

  /// No description provided for @deepCreateProject.
  ///
  /// In en, this message translates to:
  /// **'Create project'**
  String get deepCreateProject;

  /// No description provided for @deepCreateTask.
  ///
  /// In en, this message translates to:
  /// **'Create task'**
  String get deepCreateTask;

  /// No description provided for @deepNoProjectsYet.
  ///
  /// In en, this message translates to:
  /// **'No projects yet'**
  String get deepNoProjectsYet;

  /// No description provided for @deepCreateAProjectThenAddOr.
  ///
  /// In en, this message translates to:
  /// **'Create a project, then add or assign tasks to it.'**
  String get deepCreateAProjectThenAddOr;

  /// No description provided for @deepNoTasksYet.
  ///
  /// In en, this message translates to:
  /// **'No tasks yet'**
  String get deepNoTasksYet;

  /// No description provided for @deepAddATaskToBeginThis.
  ///
  /// In en, this message translates to:
  /// **'Add a task to begin this project map.'**
  String get deepAddATaskToBeginThis;

  /// No description provided for @deepLoadingProjects.
  ///
  /// In en, this message translates to:
  /// **'Loading projects'**
  String get deepLoadingProjects;

  /// No description provided for @deepLoadingProjectMap.
  ///
  /// In en, this message translates to:
  /// **'Loading project map'**
  String get deepLoadingProjectMap;

  /// No description provided for @deepProjectsUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Projects unavailable'**
  String get deepProjectsUnavailable;

  /// No description provided for @deepTheLocalProjectListCouldNot.
  ///
  /// In en, this message translates to:
  /// **'The local project list could not be loaded.'**
  String get deepTheLocalProjectListCouldNot;

  /// No description provided for @deepProjectMapUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Project map unavailable'**
  String get deepProjectMapUnavailable;

  /// No description provided for @deepTheProjectDependenciesCouldNotBe.
  ///
  /// In en, this message translates to:
  /// **'The project dependencies could not be loaded.'**
  String get deepTheProjectDependenciesCouldNotBe;

  /// No description provided for @deepRefreshMap.
  ///
  /// In en, this message translates to:
  /// **'Refresh map'**
  String get deepRefreshMap;

  /// No description provided for @deepChangeProject.
  ///
  /// In en, this message translates to:
  /// **'Change project'**
  String get deepChangeProject;

  /// No description provided for @deepPreviousProjects.
  ///
  /// In en, this message translates to:
  /// **'Previous projects'**
  String get deepPreviousProjects;

  /// No description provided for @deepMoreProjects.
  ///
  /// In en, this message translates to:
  /// **'More projects'**
  String get deepMoreProjects;

  /// No description provided for @deepFindTask.
  ///
  /// In en, this message translates to:
  /// **'Find task'**
  String get deepFindTask;

  /// No description provided for @deepSearchTasks.
  ///
  /// In en, this message translates to:
  /// **'Search tasks'**
  String get deepSearchTasks;

  /// No description provided for @deepNoMatchingTasks.
  ///
  /// In en, this message translates to:
  /// **'No matching tasks'**
  String get deepNoMatchingTasks;

  /// No description provided for @deepMapOptions.
  ///
  /// In en, this message translates to:
  /// **'Map options'**
  String get deepMapOptions;

  /// No description provided for @deepFitGraph.
  ///
  /// In en, this message translates to:
  /// **'Fit graph'**
  String get deepFitGraph;

  /// No description provided for @deepCenterSelectedTask.
  ///
  /// In en, this message translates to:
  /// **'Center selected task'**
  String get deepCenterSelectedTask;

  /// No description provided for @deepZoomIn.
  ///
  /// In en, this message translates to:
  /// **'Zoom in'**
  String get deepZoomIn;

  /// No description provided for @deepZoomOut.
  ///
  /// In en, this message translates to:
  /// **'Zoom out'**
  String get deepZoomOut;

  /// No description provided for @deepResetZoom.
  ///
  /// In en, this message translates to:
  /// **'Reset zoom'**
  String get deepResetZoom;

  /// No description provided for @deepManageWorkspace.
  ///
  /// In en, this message translates to:
  /// **'Manage workspace'**
  String get deepManageWorkspace;

  /// No description provided for @deepShowMap.
  ///
  /// In en, this message translates to:
  /// **'Show map'**
  String get deepShowMap;

  /// No description provided for @deepProjectMilestones.
  ///
  /// In en, this message translates to:
  /// **'Project milestones'**
  String get deepProjectMilestones;

  /// No description provided for @deepNoMilestones.
  ///
  /// In en, this message translates to:
  /// **'No milestones'**
  String get deepNoMilestones;

  /// No description provided for @deepCriticalPath.
  ///
  /// In en, this message translates to:
  /// **'Critical path'**
  String get deepCriticalPath;

  /// No description provided for @deepCriticalPathOnly.
  ///
  /// In en, this message translates to:
  /// **'Critical path only'**
  String get deepCriticalPathOnly;

  /// No description provided for @deepShowAllTasks.
  ///
  /// In en, this message translates to:
  /// **'Show all tasks'**
  String get deepShowAllTasks;

  /// No description provided for @deepTheCriticalPathIsUnavailableFor.
  ///
  /// In en, this message translates to:
  /// **'The critical path is unavailable for this project.'**
  String get deepTheCriticalPathIsUnavailableFor;

  /// No description provided for @deepSomeEquivalentPathsWereOmitted.
  ///
  /// In en, this message translates to:
  /// **'Some equivalent paths were omitted.'**
  String get deepSomeEquivalentPathsWereOmitted;

  /// No description provided for @deepSavePosition.
  ///
  /// In en, this message translates to:
  /// **'Save position'**
  String get deepSavePosition;

  /// No description provided for @deepChooseANewNodePosition.
  ///
  /// In en, this message translates to:
  /// **'Choose a new node position'**
  String get deepChooseANewNodePosition;

  /// No description provided for @deepChooseAPositionAwayFromOther.
  ///
  /// In en, this message translates to:
  /// **'Choose a position away from other nodes.'**
  String get deepChooseAPositionAwayFromOther;

  /// No description provided for @deepGraphPositionSaved.
  ///
  /// In en, this message translates to:
  /// **'Graph position saved'**
  String get deepGraphPositionSaved;

  /// No description provided for @deepAutomaticLayoutRestored.
  ///
  /// In en, this message translates to:
  /// **'Automatic layout restored'**
  String get deepAutomaticLayoutRestored;

  /// No description provided for @deepPositionCouldNotBeSavedLayout.
  ///
  /// In en, this message translates to:
  /// **'Position could not be saved. Layout refreshed.'**
  String get deepPositionCouldNotBeSavedLayout;

  /// No description provided for @deepCreationIsNotAvailableInThis.
  ///
  /// In en, this message translates to:
  /// **'Creation is not available in this runtime.'**
  String get deepCreationIsNotAvailableInThis;

  /// No description provided for @deepTaskSavedWithoutAProjectFind.
  ///
  /// In en, this message translates to:
  /// **'Task saved without a project. Find it in Tasks.'**
  String get deepTaskSavedWithoutAProjectFind;

  /// No description provided for @deepTaskEditingRequiresAnUpdatedLocal.
  ///
  /// In en, this message translates to:
  /// **'Task editing requires an updated local runtime.'**
  String get deepTaskEditingRequiresAnUpdatedLocal;

  /// No description provided for @deepTheTaskChangedReviewTheUpdated.
  ///
  /// In en, this message translates to:
  /// **'The task changed. Review the updated map.'**
  String get deepTheTaskChangedReviewTheUpdated;

  /// No description provided for @deepTaskRenamed.
  ///
  /// In en, this message translates to:
  /// **'Task renamed'**
  String get deepTaskRenamed;

  /// No description provided for @deepTaskUpdated.
  ///
  /// In en, this message translates to:
  /// **'Task updated'**
  String get deepTaskUpdated;

  /// No description provided for @deepFocusIsUnavailableReviewTheCurrent.
  ///
  /// In en, this message translates to:
  /// **'Focus is unavailable. Review the current session.'**
  String get deepFocusIsUnavailableReviewTheCurrent;

  /// No description provided for @deepPlannedFocusMinutes.
  ///
  /// In en, this message translates to:
  /// **'Planned focus minutes'**
  String get deepPlannedFocusMinutes;

  /// No description provided for @deepProjectDependencyGraphUseTaskSearch.
  ///
  /// In en, this message translates to:
  /// **'Project dependency graph. Use task search to select a task. Arrow keys pan, Home centers the task and F fits the graph.'**
  String get deepProjectDependencyGraphUseTaskSearch;

  /// No description provided for @deepMinuteDuration.
  ///
  /// In en, this message translates to:
  /// **'{v0} min'**
  String deepMinuteDuration(String v0);

  /// No description provided for @deepFocusTaskMessage.
  ///
  /// In en, this message translates to:
  /// **'Focus on {v0}. Ending a session does not complete the task.'**
  String deepFocusTaskMessage(String v0);

  /// No description provided for @deepCriticalMinutes.
  ///
  /// In en, this message translates to:
  /// **'Baseline dependency path: {v0} min'**
  String deepCriticalMinutes(String v0);

  /// No description provided for @deepPathUpdated.
  ///
  /// In en, this message translates to:
  /// **'Path updated.'**
  String get deepPathUpdated;

  /// No description provided for @deepCouldNotSaveThisPath.
  ///
  /// In en, this message translates to:
  /// **'Could not save this path.'**
  String get deepCouldNotSaveThisPath;

  /// No description provided for @deepTheProjectChangedPleaseTryAgain.
  ///
  /// In en, this message translates to:
  /// **'The project changed. Please try again.'**
  String get deepTheProjectChangedPleaseTryAgain;

  /// No description provided for @deepEditProgressPath.
  ///
  /// In en, this message translates to:
  /// **'Edit progress path'**
  String get deepEditProgressPath;

  /// No description provided for @deepTheseTasksWouldFormALoop.
  ///
  /// In en, this message translates to:
  /// **'These tasks would form a loop. Choose another task.'**
  String get deepTheseTasksWouldFormALoop;

  /// No description provided for @deepThisPathWouldFormALoop.
  ///
  /// In en, this message translates to:
  /// **'This path would form a loop.'**
  String get deepThisPathWouldFormALoop;

  /// No description provided for @deepProgressPath.
  ///
  /// In en, this message translates to:
  /// **'Progress path'**
  String get deepProgressPath;

  /// No description provided for @deepWhichTaskDidYouWorkOn.
  ///
  /// In en, this message translates to:
  /// **'Which task did you work on before this one?'**
  String get deepWhichTaskDidYouWorkOn;

  /// No description provided for @deepPreviousTask.
  ///
  /// In en, this message translates to:
  /// **'Previous · {v0}'**
  String deepPreviousTask(String v0);

  /// No description provided for @deepAutomatic.
  ///
  /// In en, this message translates to:
  /// **'Automatic'**
  String get deepAutomatic;

  /// No description provided for @deepDisconnect.
  ///
  /// In en, this message translates to:
  /// **'Disconnect'**
  String get deepDisconnect;

  /// No description provided for @deepTheseTasksAreAlreadyLinked.
  ///
  /// In en, this message translates to:
  /// **'These tasks are already linked.'**
  String get deepTheseTasksAreAlreadyLinked;

  /// No description provided for @deepThisWouldCreateADependencyCycle.
  ///
  /// In en, this message translates to:
  /// **'This would create a dependency cycle.'**
  String get deepThisWouldCreateADependencyCycle;

  /// No description provided for @deepChooseADifferentTask.
  ///
  /// In en, this message translates to:
  /// **'Choose a different task.'**
  String get deepChooseADifferentTask;

  /// No description provided for @deepDisconnectTasks.
  ///
  /// In en, this message translates to:
  /// **'Disconnect tasks?'**
  String get deepDisconnectTasks;

  /// No description provided for @deepBothTasksWillRemainThisRemoves.
  ///
  /// In en, this message translates to:
  /// **'Both tasks will remain. This removes the dependency and may change readiness.'**
  String get deepBothTasksWillRemainThisRemoves;

  /// No description provided for @deepHighlightPath.
  ///
  /// In en, this message translates to:
  /// **'Highlight path'**
  String get deepHighlightPath;

  /// No description provided for @deepAutomaticRoute.
  ///
  /// In en, this message translates to:
  /// **'Automatic route'**
  String get deepAutomaticRoute;

  /// No description provided for @deepVia.
  ///
  /// In en, this message translates to:
  /// **'Via '**
  String get deepVia;

  /// No description provided for @deepConnectOrEditLinks.
  ///
  /// In en, this message translates to:
  /// **'Connect or edit links'**
  String get deepConnectOrEditLinks;

  /// No description provided for @deepAddPrerequisite.
  ///
  /// In en, this message translates to:
  /// **'Add prerequisite'**
  String get deepAddPrerequisite;

  /// No description provided for @deepAddSuccessor.
  ///
  /// In en, this message translates to:
  /// **'Add successor'**
  String get deepAddSuccessor;

  /// No description provided for @deepDisconnectTasks2.
  ///
  /// In en, this message translates to:
  /// **'Disconnect tasks'**
  String get deepDisconnectTasks2;

  /// No description provided for @deepConnectTasks.
  ///
  /// In en, this message translates to:
  /// **'Connect tasks'**
  String get deepConnectTasks;

  /// No description provided for @deepLagInMinutes.
  ///
  /// In en, this message translates to:
  /// **'Lag in minutes'**
  String get deepLagInMinutes;

  /// No description provided for @deepEnterZeroOrAPositiveWhole.
  ///
  /// In en, this message translates to:
  /// **'Enter zero or a positive whole number'**
  String get deepEnterZeroOrAPositiveWhole;

  /// No description provided for @deepHourDuration.
  ///
  /// In en, this message translates to:
  /// **'{v0} h'**
  String deepHourDuration(String v0);

  /// No description provided for @deepMixedDuration.
  ///
  /// In en, this message translates to:
  /// **'{v0} h {v1} min'**
  String deepMixedDuration(String v0, String v1);

  /// No description provided for @deepWholeHourEstimate.
  ///
  /// In en, this message translates to:
  /// **'{v0}h ({v1} min)'**
  String deepWholeHourEstimate(String v0, String v1);

  /// No description provided for @deepMixedEstimate.
  ///
  /// In en, this message translates to:
  /// **'{v0}h {v1}m ({v2} min)'**
  String deepMixedEstimate(String v0, String v1, String v2);

  /// No description provided for @deepRecurrenceSeries.
  ///
  /// In en, this message translates to:
  /// **'{v0} series'**
  String deepRecurrenceSeries(String v0);

  /// No description provided for @deepChildSection.
  ///
  /// In en, this message translates to:
  /// **'{v0} · {v1}'**
  String deepChildSection(String v0, String v1);

  /// No description provided for @deepReopened.
  ///
  /// In en, this message translates to:
  /// **'Reopened'**
  String get deepReopened;

  /// No description provided for @deepNotStarted.
  ///
  /// In en, this message translates to:
  /// **'Not started'**
  String get deepNotStarted;

  /// No description provided for @deepNotSet.
  ///
  /// In en, this message translates to:
  /// **'Not set'**
  String get deepNotSet;

  /// No description provided for @deepDismissed.
  ///
  /// In en, this message translates to:
  /// **'Dismissed'**
  String get deepDismissed;

  /// No description provided for @deepConfirmed.
  ///
  /// In en, this message translates to:
  /// **'Confirmed'**
  String get deepConfirmed;

  /// No description provided for @deepDeliverable.
  ///
  /// In en, this message translates to:
  /// **'Deliverable'**
  String get deepDeliverable;

  /// No description provided for @deepUncertain.
  ///
  /// In en, this message translates to:
  /// **'Uncertain'**
  String get deepUncertain;

  /// No description provided for @deepOverdue.
  ///
  /// In en, this message translates to:
  /// **'Overdue'**
  String get deepOverdue;

  /// No description provided for @deepOnTrack.
  ///
  /// In en, this message translates to:
  /// **'On track'**
  String get deepOnTrack;

  /// No description provided for @deepWithinCapacity.
  ///
  /// In en, this message translates to:
  /// **'Within capacity'**
  String get deepWithinCapacity;

  /// No description provided for @deepInsufficient.
  ///
  /// In en, this message translates to:
  /// **'Insufficient'**
  String get deepInsufficient;

  /// No description provided for @deepNotEvaluated.
  ///
  /// In en, this message translates to:
  /// **'Not evaluated'**
  String get deepNotEvaluated;

  /// No description provided for @deepPartialAllocation.
  ///
  /// In en, this message translates to:
  /// **'Partial allocation'**
  String get deepPartialAllocation;

  /// No description provided for @deepDeadlineMissed.
  ///
  /// In en, this message translates to:
  /// **'Deadline missed'**
  String get deepDeadlineMissed;

  /// No description provided for @deepNotApplicable.
  ///
  /// In en, this message translates to:
  /// **'Not applicable'**
  String get deepNotApplicable;

  /// No description provided for @guideTitle.
  ///
  /// In en, this message translates to:
  /// **'Workspace tour'**
  String get guideTitle;

  /// No description provided for @guideStart.
  ///
  /// In en, this message translates to:
  /// **'Start the tour'**
  String get guideStart;

  /// No description provided for @guideReplay.
  ///
  /// In en, this message translates to:
  /// **'Replay tour'**
  String get guideReplay;

  /// No description provided for @guideResume.
  ///
  /// In en, this message translates to:
  /// **'Resume tour'**
  String get guideResume;

  /// No description provided for @guideSkip.
  ///
  /// In en, this message translates to:
  /// **'Skip'**
  String get guideSkip;

  /// No description provided for @guideNext.
  ///
  /// In en, this message translates to:
  /// **'Next'**
  String get guideNext;

  /// No description provided for @guideFinish.
  ///
  /// In en, this message translates to:
  /// **'Finish'**
  String get guideFinish;

  /// No description provided for @guideProgress.
  ///
  /// In en, this message translates to:
  /// **'Step {step} of {total}'**
  String guideProgress(int step, int total);

  /// No description provided for @guideOpen.
  ///
  /// In en, this message translates to:
  /// **'Open {page}'**
  String guideOpen(String page);

  /// No description provided for @guideHints.
  ///
  /// In en, this message translates to:
  /// **'Show page tips'**
  String get guideHints;

  /// No description provided for @guideReset.
  ///
  /// In en, this message translates to:
  /// **'Show dismissed tips again'**
  String get guideReset;

  /// No description provided for @guideDismiss.
  ///
  /// In en, this message translates to:
  /// **'Dismiss tip'**
  String get guideDismiss;

  /// No description provided for @guideStorage.
  ///
  /// In en, this message translates to:
  /// **'Tour preferences could not be saved on this device. Changes will last for this session only.'**
  String get guideStorage;

  /// No description provided for @guideToday.
  ///
  /// In en, this message translates to:
  /// **'Choose what to do next'**
  String get guideToday;

  /// No description provided for @guideTodayBody.
  ///
  /// In en, this message translates to:
  /// **'Choose New task to capture work. Select Completed, Due soon or Focus time to see the details behind each number.'**
  String get guideTodayBody;

  /// No description provided for @guideMap.
  ///
  /// In en, this message translates to:
  /// **'See what depends on what'**
  String get guideMap;

  /// No description provided for @guideMapBody.
  ///
  /// In en, this message translates to:
  /// **'Create a project or open an existing one. Select a task node to inspect its prerequisites. Green paths show completed work in every palette.'**
  String get guideMapBody;

  /// No description provided for @guideTasks.
  ///
  /// In en, this message translates to:
  /// **'Edit a task or mark it complete'**
  String get guideTasks;

  /// No description provided for @guideTasksBody.
  ///
  /// In en, this message translates to:
  /// **'Select a task title to review its details and edit the deadline or estimate. Use the checkbox only when you want to mark the task complete.'**
  String get guideTasksBody;

  /// No description provided for @guidePlan.
  ///
  /// In en, this message translates to:
  /// **'Make time for a task'**
  String get guidePlan;

  /// No description provided for @guidePlanBody.
  ///
  /// In en, this message translates to:
  /// **'Open the unscheduled list and choose a task. Pick a date and time, then add it to the calendar. Check the time zone before saving.'**
  String get guidePlanBody;

  /// No description provided for @guideFocus.
  ///
  /// In en, this message translates to:
  /// **'Work on one task at a time'**
  String get guideFocus;

  /// No description provided for @guideFocusBody.
  ///
  /// In en, this message translates to:
  /// **'Choose a task and start a focus session. Pause when you step away, resume when you return, and end the session when you stop working.'**
  String get guideFocusBody;

  /// No description provided for @guideSearch.
  ///
  /// In en, this message translates to:
  /// **'Find work quickly'**
  String get guideSearch;

  /// No description provided for @guideSearchBody.
  ///
  /// In en, this message translates to:
  /// **'Use the search icon to find tasks, projects and notes. If nothing matches, you can create a task from the search text.'**
  String get guideSearchBody;

  /// No description provided for @guideShortcut.
  ///
  /// In en, this message translates to:
  /// **'On Windows, press Ctrl+K to open search.'**
  String get guideShortcut;

  /// No description provided for @guideSettings.
  ///
  /// In en, this message translates to:
  /// **'Make FINISHLINE your own'**
  String get guideSettings;

  /// No description provided for @guideSettingsBody.
  ///
  /// In en, this message translates to:
  /// **'Choose a theme and palette in Appearance. Change your language in Preferences. Return to Help to replay this tour or manage page tips.'**
  String get guideSettingsBody;
}

class _AppLocalizationsDelegate
    extends LocalizationsDelegate<AppLocalizations> {
  const _AppLocalizationsDelegate();

  @override
  Future<AppLocalizations> load(Locale locale) {
    return SynchronousFuture<AppLocalizations>(lookupAppLocalizations(locale));
  }

  @override
  bool isSupported(Locale locale) =>
      <String>['en', 'zh'].contains(locale.languageCode);

  @override
  bool shouldReload(_AppLocalizationsDelegate old) => false;
}

AppLocalizations lookupAppLocalizations(Locale locale) {
  // Lookup logic when only language code is specified.
  switch (locale.languageCode) {
    case 'en':
      return AppLocalizationsEn();
    case 'zh':
      return AppLocalizationsZh();
  }

  throw FlutterError(
    'AppLocalizations.delegate failed to load unsupported locale "$locale". This is likely '
    'an issue with the localizations generation tool. Please file an issue '
    'on GitHub with a reproducible sample app and the gen-l10n configuration '
    'that was used.',
  );
}
