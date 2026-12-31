import 'package:intl/intl.dart';

import '../../core/native/workspace_api.dart' show workspaceErrorMessage;
import '../../features/planning/domain/planning_data.dart';
import '../../features/workspace/domain/workspace_record.dart';
import '../../l10n/generated/app_localizations.dart';

export '../../l10n/generated/app_localizations.dart' show AppLocalizations;
export 'localization_extension.dart';

String displayValue(Object? value) => value?.toString() ?? '';

extension DeepLocalization on AppLocalizations {
  // Only use this adapter for domain metadata and known native messages.
  // Titles, descriptions, notes and identifiers must bypass it.
  String deepTerm(String value) => switch (value) {
    'A hard deadline cannot have a flexible adjustment boundary.' => deepAHardDeadlineCannotHaveA,
    'Above range' => deepAboveRange,
    'Acceptable maximum' => deepAcceptableMaximum,
    'Acceptable minimum' => deepAcceptableMinimum,
    'Acceptance criteria' => deepAcceptanceCriteria,
    'Accepted' => deepAccepted,
    'Active' => deepActive,
    'Added' => deepAdded,
    'Affected work first' => deepAffectedWorkFirst,
    'All tasks' => deepAllTasks,
    'Allocated' => deepAllocated,
    'Already committed' => deepAlreadyCommitted,
    'Appointment' => deepAppointment,
    'Archive' => deepArchive,
    'Archived' => deepArchived,
    'At risk' => deepAtRisk,
    'Available' => deepAvailable,
    'Baseline value' => deepBaselineValue,
    'Below range' => deepBelowRange,
    'Blocked' => deepBlocked,
    'Blocked by dependencies' => deepBlockedByDependencies,
    'Boolean' => deepBoolean,
    'Break' => deepBreak,
    'Cancelled' => deepCancelled,
    'Capture' => deepCapture,
    'Changed' => deepChanged,
    'Choose a specific time.' => deepChooseASpecificTime,
    'Choose either a date-only deadline or a specific time.' => deepChooseEitherADateOnlyDeadline,
    'Classification color' => deepClassificationColor,
    'Complete' => deepComplete,
    'Completed' => deepCompleted,
    'Configured' => deepConfigured,
    'Confirmed' => deepConfirmed,
    'Critical' => deepCritical,
    'Critical path needs effort estimates' => deepCriticalPathNeedsEffortEstimates,
    'Critical path unavailable' => deepCriticalPathUnavailable,
    'Current measurement' => deepCurrentMeasurement,
    'Custom' => deepCustom,
    'Daily' => deepDaily,
    'Date' => deepDate,
    'Day of month' => deepDayOfMonth,
    'Deadline first' => deepDeadlineFirst,
    'Deadline missed' => deepDeadlineMissed,
    'Deadline type' => deepDeadlineType,
    'Decrease' => deepDecrease,
    'Definition of done' => deepDefinitionOfDone,
    'Deliverable' => deepDeliverable,
    'Deliverables' => deepDeliverables,
    'Dependencies' => deepDependencies,
    'Description' => deepDescription,
    'Desired outcome' => deepDesiredOutcome,
    'Direction' => deepDirection,
    'Dismissed' => deepDismissed,
    'Draft' => deepDraft,
    'Due date' => deepDueDate,
    'Due date and time' => deepDueDateAndTime,
    'Effort cannot be negative.' => deepEffortCannotBeNegative,
    'Effort must be ordered: minimum ≤ likely ≤ maximum.' => deepEffortMustBeOrderedMinimumLikely,
    'End date' => deepEndDate,
    'Enter a date in year-month-day order.' => deepEnterADateInYearMonth,
    'Enter a date, optionally followed by a time such as 09:30.' => deepEnterADateOptionallyFollowedBy,
    'Enter a valid calendar date.' => deepEnterAValidCalendarDate,
    'Enter a valid time.' => deepEnterAValidTime,
    'Enter non-negative whole minutes, or exact hours such as 1.5 or 1h 30m.' => deepEnterNonNegativeWholeMinutesOr,
    'Estimate required' => deepEstimateRequired,
    'Event' => deepEvent,
    'Exceeds focus duration limit' => deepExceedsFocusDurationLimit,
    'Excluded' => deepExcluded,
    'Feasibility' => deepFeasibility,
    'Feasible' => deepFeasible,
    'Finish to finish' => deepFinishToFinish,
    'Finish to start' => deepFinishToStart,
    'Finish → Finish' => deepFinishFinish,
    'Finish → Start' => deepFinishStart,
    'Flexible' => deepFlexible,
    'Flexible until' => deepFlexibleUntil,
    'Flexible until cannot be earlier than the due date.' => deepFlexibleUntilCannotBeEarlierThan,
    'Frequency' => deepFrequency,
    'Friday' => deepFriday,
    'Fulfilled' => deepFulfilled,
    'Goal' => deepGoal,
    'Goals' => deepGoals,
    'Habit' => deepHabit,
    'Hard' => deepHard,
    'Idea' => deepIdea,
    'Idea or thought' => deepIdeaOrThought,
    'In progress' => deepInProgress,
    'Inbox' => deepInbox,
    'Increase' => deepIncrease,
    'Infeasible' => deepInfeasible,
    'Insufficient' => deepInsufficient,
    'Insufficient capacity' => deepInsufficientCapacity,
    'Insufficient preparation or recovery time' => deepInsufficientPreparationOrRecoveryTime,
    'Interval' => deepInterval,
    'Job-search' => deepJobSearch,
    'Lag (minutes)' => deepLagMinutes,
    'Late' => deepLate,
    'Life area' => deepLifeArea,
    'Life areas' => deepLifeAreas,
    'Likely effort' => deepLikelyEffort,
    'Likely effort (minutes)' => deepLikelyEffortMinutes,
    'Local time' => deepLocalTime,
    'Locally eligible' => deepLocallyEligible,
    'Maintain' => deepMaintain,
    'Manual' => deepManual,
    'Maximum effort' => deepMaximumEffort,
    'Maximum effort (minutes)' => deepMaximumEffortMinutes,
    'Maximum occurrences' => deepMaximumOccurrences,
    'Metric name' => deepMetricName,
    'Metrics' => deepMetrics,
    'Milestone' => deepMilestone,
    'Milestones' => deepMilestones,
    'Minimum effort' => deepMinimumEffort,
    'Minimum effort (minutes)' => deepMinimumEffortMinutes,
    'Missed' => deepMissed,
    'Monday' => deepMonday,
    'Monthly' => deepMonthly,
    'Monthly rules only' => deepMonthlyRulesOnly,
    'Name' => deepName,
    'No' => deepNo,
    'No tasks to analyse' => deepNoTasksToAnalyse,
    'Not allocated' => deepNotAllocated,
    'Not applicable' => deepNotApplicable,
    'Not assessed' => deepNotAssessed,
    'Not configured' => deepNotConfigured,
    'Not evaluated' => deepNotEvaluated,
    'Not set' => deepNotSet,
    'Not started' => deepNotStarted,
    'Note' => deepNote,
    'Number' => deepNumber,
    'On hold' => deepOnHold,
    'On track' => deepOnTrack,
    'Ongoing' => deepOngoing,
    'Open' => deepOpen,
    'Optional' => deepOptional,
    'Order' => deepOrder,
    'Overdue' => deepOverdue,
    'Parent task' => deepParentTask,
    'Parent-task effort needs clarification' => deepParentTaskEffortNeedsClarification,
    'Partial' => deepPartial,
    'Partial allocation' => deepPartialAllocation,
    'Pause' => deepPause,
    'Resume' => deepResume,
    'Paused' => deepPaused,
    'Pending' => deepPending,
    'Planned' => deepPlanned,
    'Planning' => deepPlanning,
    'Planning durations must be between 0 and 1440 minutes' => deepPlanningDurationsMustBeBetween0,
    'Position' => deepPosition,
    'Predecessor task' => deepPredecessorTask,
    'Preparation required' => deepPreparationRequired,
    'Priority (1–5)' => deepPriority15,
    'Priority first' => deepPriorityFirst,
    'Process' => deepProcess,
    'Processed' => deepProcessed,
    'Project' => deepProject,
    'Projects' => deepProjects,
    'Protected time' => deepProtectedTime,
    'Provide all three effort estimates, or only the likely effort.' => deepProvideAllThreeEffortEstimatesOr,
    'Ready' => deepReady,
    'Recurrence' => deepRecurrence,
    'Recurring' => deepRecurring,
    'Rejected' => deepRejected,
    'Relationship' => deepRelationship,
    'Remaining effort unknown' => deepRemainingEffortUnknown,
    'Remove' => deepRemove,
    'Removed' => deepRemoved,
    'Reopen' => deepReopen,
    'Reopened' => deepReopened,
    'Required for completion' => deepRequiredForCompletion,
    'Restore' => deepRestore,
    'Risk' => deepRisk,
    'Saturday' => deepSaturday,
    'Scheduled' => deepScheduled,
    'Select' => deepSelect,
    'Select a supported time zone.' => deepSelectASupportedTimeZone,
    'Select a time zone.' => deepSelectATimeZone,
    'Select or create' => deepSelectOrCreate,
    'Sequence' => deepSequence,
    'Set a due date or clear the deadline fields.' => deepSetADueDateOrClear,
    'Software-project' => deepSoftwareProject,
    'Start blocked' => deepStartBlocked,
    'Start date' => deepStartDate,
    'Start to finish' => deepStartToFinish,
    'Start to start' => deepStartToStart,
    'Start → Finish' => deepStartFinish,
    'Start → Start' => deepStartStart,
    'Stop' => deepStop,
    'String' => deepString,
    'Success criteria' => deepSuccessCriteria,
    'Successor task' => deepSuccessorTask,
    'Sunday' => deepSunday,
    'Tag name' => deepTagName,
    'Tags' => deepTags,
    'Target date' => deepTargetDate,
    'Target date and time' => deepTargetDateAndTime,
    'Target value' => deepTargetValue,
    'Task' => deepTask2,
    'Task dependency' => deepTaskDependency,
    'Task type' => deepTaskType,
    'Tasks' => deepTasks,
    'Text' => deepText,
    'The current state does not allow this operation.' => deepTheCurrentStateDoesNotAllow,
    'The local connection changed. Reload before retrying.' => deepTheLocalConnectionChangedReloadBefore,
    'The operation could not be completed.' => deepTheOperationCouldNotBeCompleted,
    'The record changed or conflicts with an existing record. Reload and review the current state before trying again.' => deepTheRecordChangedOrConflictsWith,
    'The record no longer exists or is unavailable.' => deepTheRecordNoLongerExistsOr,
    'The selected date and time are invalid.' => deepTheSelectedDateAndTimeAre,
    'The selected time is outside the supported range.' => deepTheSelectedTimeIsOutsideThe,
    'The submitted values are invalid. Review the fields and constraints.' => deepTheSubmittedValuesAreInvalidReview,
    'The time offset is invalid.' => deepTheTimeOffsetIsInvalid,
    'Thesis-project' => deepThesisProject,
    'This calendar date does not exist.' => deepThisCalendarDateDoesNotExist,
    'This time does not exist because the clocks change. Choose another time.' => deepThisTimeDoesNotExistBecause,
    'This time occurs twice because the clocks change. Choose another time or provide an explicit offset.' => deepThisTimeOccursTwiceBecauseThe,
    'Thursday' => deepThursday,
    'Time zone' => deepTimeZone,
    'Timing unverified' => deepTimingUnverified,
    'Title' => deepTitle,
    'Tuesday' => deepTuesday,
    'Unallocated' => deepUnallocated,
    'Unavailable' => deepUnavailable,
    'Uncertain' => deepUncertain,
    'Unchanged' => deepUnchanged,
    'Unit' => deepUnit,
    'Unknown' => deepUnknown,
    'Unscheduled' => deepUnscheduled,
    'Update the native FINISHLINE library to use this operation.' => deepUpdateTheNativeFINISHLINELibraryTo,
    'Waive' => deepWaive,
    'Waived' => deepWaived,
    'Wednesday' => deepWednesday,
    'Weekdays' => deepWeekdays,
    'Weekly' => deepWeekly,
    'Weekly rules: 0=Sun, 1=Mon, …, 6=Sat' => deepWeeklyRules0Sun1Mon,
    'Within capacity' => deepWithinCapacity,
    'Within range' => deepWithinRange,
    'Yes' => deepYes,
    'Zero duration' => deepZeroDuration,
    'definition of done' => deepDefinitionOfDone2,
    'deliverables' => deepDeliverables2,
    'dependencies' => deepDependencies2,
    'goals' => deepGoals2,
    'inbox' => deepInbox2,
    'life area' => deepLifeArea2,
    'metrics' => deepMetrics2,
    'milestone' => deepMilestone2,
    'milestones' => deepMilestones2,
    'project' => deepProject2,
    'recurrence' => deepRecurrence2,
    'tag' => deepTag,
    'task' => deepTask,
    _ => value,
  };

  String deepCode(String code) {
    final words = code.replaceAll('_', ' ');
    if (words.isEmpty) return words;
    return deepTerm(words[0].toUpperCase() + words.substring(1));
  }

  String deepError(Object? error) => deepTerm(workspaceErrorMessage(error));

  String deepLocation(String name, String? parent) {
    final title = deepTerm(name);
    return parent == null ? title : deepChildSection(title, parent);
  }

  String recordTitle(WorkspaceRecord record) {
    if (record.kind == WorkspaceKind.dependency) return deepTaskDependency;
    if (record.kind != WorkspaceKind.recurrence) return record.title;
    final frequency = record.value('rule.frequency')?.toString();
    final name = frequency == null ? deepRecurring : deepCode(frequency);
    return deepRecurrenceSeries(name);
  }

  String deepBlock(String code) {
    final name = planningBlockKinds[code];
    return name == null ? planningReasonText(code) : deepTerm(name);
  }

  String planningReasonText(String code) {
    final value = planningReason(code);
    final translated = deepTerm(value);
    if (localeName.startsWith('zh') && translated == value) {
      return deepCode(code);
    }
    return translated;
  }

  String calendarDisplay(String raw) {
    if (!localeName.startsWith('zh') ||
        !RegExp(r'^\d{4}-\d{2}-\d{2}$').hasMatch(raw)) {
      return raw;
    }
    final date = DateTime.tryParse(raw);
    return date == null ? raw : DateFormat(planDatePattern, localeName).format(date);
  }

  String planningIntervalText(PlanningMap? value) {
    if (value == null) return deepNotAllocated;
    return planningIntervalLabel(value);
  }

  String deepDuration(int milliseconds) {
    final minutes = milliseconds.abs() ~/ Duration.millisecondsPerMinute;
    final hours = minutes ~/ 60;
    final rest = minutes % 60;
    final result = hours == 0
        ? deepMinuteDuration('$minutes')
        : rest == 0
            ? deepHourDuration('$hours')
            : deepMixedDuration('$hours', '$rest');
    return milliseconds < 0 ? '−$result' : result;
  }

  String deepEffort(int minutes) {
    if (minutes < 60) return deepMinuteDuration('$minutes');
    final hours = minutes ~/ 60;
    final rest = minutes % 60;
    return rest == 0
        ? deepWholeHourEstimate('$hours', '$minutes')
        : deepMixedEstimate('$hours', '$rest', '$minutes');
  }
}
