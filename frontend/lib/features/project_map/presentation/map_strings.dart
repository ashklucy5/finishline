import 'package:finishline/design_system/localization/deep_localization.dart';
import 'package:flutter/material.dart';

import '../domain/project_graph.dart';

@immutable
class MapStrings {
  const MapStrings._(this.copy);

  final AppLocalizations copy;

  bool get chinese => copy.localeName.startsWith('zh');

  static MapStrings of(BuildContext context) {
    return MapStrings._(
      context.l10n,
    );
  }

  String get projectMap =>
      copy.deepProjectMap;

  String get projects =>
      copy.deepProjects;

  String get createProject =>
      copy.deepCreateProject;

  String get createTask =>
      copy.deepCreateTask;

  String get noProjects =>
      copy.deepNoProjectsYet;

  String get noProjectsDescription => copy.deepCreateAProjectThenAddOr;

  String get noTasks =>
      copy.deepNoTasksYet;

  String get noTasksDescription => copy.deepAddATaskToBeginThis;

  String get loadingProjects =>
      copy.deepLoadingProjects;

  String get loadingMap =>
      copy.deepLoadingProjectMap;

  String get projectsUnavailable =>
      copy.deepProjectsUnavailable;

  String get projectsUnavailableDescription => copy.deepTheLocalProjectListCouldNot;

  String get mapUnavailable =>
      copy.deepProjectMapUnavailable;

  String get mapUnavailableDescription => copy.deepTheProjectDependenciesCouldNotBe;

  String get retry =>
      copy.deepRetry;

  String get refresh =>
      copy.deepRefreshMap;

  String get changeProject =>
      copy.deepChangeProject;

  String get previous =>
      copy.deepPreviousProjects;

  String get more =>
      copy.deepMoreProjects;

  String get findTask =>
      copy.deepFindTask;

  String get searchHint =>
      copy.deepSearchTasks;

  String get noResults =>
      copy.deepNoMatchingTasks;

  String get filters =>
      copy.deepMapOptions;

  String get fit =>
      copy.deepFitGraph;

  String get center =>
      copy.deepCenterSelectedTask;

  String get zoomIn =>
      copy.deepZoomIn;

  String get zoomOut =>
      copy.deepZoomOut;

  String get resetZoom =>
      copy.deepResetZoom;

  String get startFocus =>
      copy.deepStartFocus;

  String get edit =>
      copy.deepEditTask;

  String get rename =>
      copy.deepRenameTask;

  String get details =>
      copy.deepTaskDetails;

  String get planning =>
      copy.deepPlanning;

  String get manage =>
      copy.deepManageWorkspace;

  String get showMap =>
      copy.deepShowMap;

  String get milestones =>
      copy.deepProjectMilestones;

  String get noMilestones =>
      copy.deepNoMilestones;

  String get criticalPath =>
      copy.deepCriticalPath;

  String get criticalOnly =>
      copy.deepCriticalPathOnly;

  String get allTasks =>
      copy.deepShowAllTasks;

  String get criticalUnavailable => copy.deepTheCriticalPathIsUnavailableFor;

  String get truncated => copy.deepSomeEquivalentPathsWereOmitted;

  String get cancel =>
      copy.deepCancel;

  String get close =>
      copy.deepClose;

  String get savePosition =>
      copy.deepSavePosition;

  String get moveHint =>
      copy.deepChooseANewNodePosition;

  String get invalidPosition => copy.deepChooseAPositionAwayFromOther;

  String get positionSaved =>
      copy.deepGraphPositionSaved;

  String get positionRestored =>
      copy.deepAutomaticLayoutRestored;

  String get positionFailed => copy.deepPositionCouldNotBeSavedLayout;

  String get createUnavailable => copy.deepCreationIsNotAvailableInThis;

  String get standaloneCreated => copy.deepTaskSavedWithoutAProjectFind;

  String get editUnavailable => copy.deepTaskEditingRequiresAnUpdatedLocal;

  String get changed => copy.deepTheTaskChangedReviewTheUpdated;

  String get renamed =>
      copy.deepTaskRenamed;

  String get updated =>
      copy.deepTaskUpdated;

  String get focusUnavailable => copy.deepFocusIsUnavailableReviewTheCurrent;

  String get plannedMinutes =>
      copy.deepPlannedFocusMinutes;

  String get graphSemantics => copy.deepProjectDependencyGraphUseTaskSearch;

  String get unavailable =>
      copy.deepUnavailable;

  String page(int value) {
    return copy.deepPageNumber(displayValue(value));
  }

  String minutes(int value) {
    return copy.deepMinuteDuration(displayValue(value));
  }

  String focusMessage(String title) {
    return copy.deepFocusTaskMessage(displayValue(title));
  }

  String criticalDuration(int value) {
    return copy.deepCriticalMinutes(displayValue(value));
  }

  String state(GraphTask task) => copy.deepTerm(task.stateLabel);
}
