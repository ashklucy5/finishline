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
