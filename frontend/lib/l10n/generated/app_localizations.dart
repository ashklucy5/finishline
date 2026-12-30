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
