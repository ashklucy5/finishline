// ignore: unused_import
import 'package:intl/intl.dart' as intl;
import 'app_localizations.dart';

// ignore_for_file: type=lint

/// The translations for English (`en`).
class AppLocalizationsEn extends AppLocalizations {
  AppLocalizationsEn([String locale = 'en']) : super(locale);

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
}
