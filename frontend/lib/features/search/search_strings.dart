import 'package:flutter/material.dart';

import '../../design_system/localization/localization_extension.dart';
import '../../l10n/generated/app_localizations.dart';

@immutable
class SearchStrings {
  const SearchStrings._(this._l10n);

  final AppLocalizations _l10n;

  static SearchStrings of(BuildContext context) {
    return SearchStrings._(context.l10n);
  }

  String get hint => _l10n.globalSearchHint;

  String get tasks => _l10n.tasks;

  String get projects => _l10n.projects;

  String get notes => _l10n.globalSearchNotes;

  String get decisions => _l10n.globalSearchDecisions;

  String get action => _l10n.globalSearchAction;

  String get search => _l10n.search;

  String get clear => _l10n.globalSearchClear;

  String get close => _l10n.globalSearchClose;

  String get emptyTitle => _l10n.globalSearchTitle;

  String get emptyDescription =>
      _l10n.globalSearchDescription;

  String get noResults => _l10n.globalSearchNoResults;

  String get noResultsDescription =>
      _l10n.globalSearchNoResultsDescription;

  String get unavailable =>
      _l10n.globalSearchUnavailable;

  String get failed => _l10n.globalSearchFailed;

  String get openFailed =>
      _l10n.globalSearchOpenFailed;

  String get retry => _l10n.retry;

  String get showMore => _l10n.globalSearchShowMore;

  String get enter => _l10n.globalSearchEnter;

  String get shortcut => _l10n.globalSearchShortcut;

  String get searching => _l10n.globalSearchSearching;

  String get noProject => _l10n.globalSearchNoProject;

  String get due => _l10n.globalSearchDue;

  String get ready => _l10n.ready;

  String get progress => _l10n.inProgress;

  String get completed => _l10n.completed;

  String get active => _l10n.globalSearchActive;

  String get paused => _l10n.onHold;

  String get newTask => _l10n.newTask;

  String get save => _l10n.save;

  String get preview => _l10n.globalSearchPreview;

  String get invalidQuery =>
      _l10n.globalSearchInvalidQuery;

  String get queryTooLong =>
      _l10n.globalSearchQueryTooLong;

  String get taskCreated =>
      _l10n.globalSearchTaskCreated;

  String results(int count) {
    return _l10n.globalSearchResults(count);
  }

  String taskCount(int count) {
    return _l10n.globalSearchTaskCount(count);
  }

  String createTask(String title) {
    return _l10n.globalSearchCreateTask(title);
  }

  String dueLabel(String date) {
    return _l10n.globalSearchDueLabel(date);
  }

  String status(String? value) {
    return switch (value) {
      'ready' => ready,
      'in_progress' => progress,
      'completed' => completed,
      'active' => active,
      'on_hold' => paused,
      _ => '',
    };
  }

  String group(String type) {
    return switch (type) {
      'task' => tasks,
      'project' => projects,
      'note' => notes,
      'project_decision' => decisions,
      _ => search,
    };
  }
}
