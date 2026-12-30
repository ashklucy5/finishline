part of 'workspace_form.dart';

extension _WorkspaceTaskEditor on _WorkspaceFormState {
  bool get _editingTask {
    final id = widget.initial['id'];

    return id is String && id.isNotEmpty;
  }

  WorkspaceField _taskField(String key) {
    return widget.fields.firstWhere(
      (field) => field.key == key,
    );
  }

  WorkspaceField _localizedTaskField(
    String key,
    String label,
  ) {
    final field = _taskField(key);

    return WorkspaceField(
      field.key,
      label,
      type: field.type,
      required: field.required,
      initial: field.initial,
      choices: field.choices,
      relation: field.relation,
      createOnly: field.createOnly,
      hint: field.hint,
    );
  }

  Future<void> _cancelTaskEditor() async {
    if (_busy || _taskDiscardDialogOpen) {
      return;
    }

    if (!_taskDraftChanged) {
      Navigator.of(context).pop(false);
      return;
    }

    _taskDiscardDialogOpen = true;

    try {
      final strings = context.l10n;

      final discard = await AppOverlays.dialog<bool>(
        context: context,
        child: Builder(
          builder: (dialogContext) {
            final design = AdaptiveDesign.of(dialogContext);

            final spacing = design.spacing;

            return Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment:
                  CrossAxisAlignment.stretch,
              children: [
                Text(
                  strings.taskEditorDiscardTitle,
                  style: Theme.of(dialogContext)
                      .textTheme
                      .titleLarge,
                ),
                SizedBox(height: spacing.sm),
                Text(strings.taskEditorDiscardMessage),
                SizedBox(height: spacing.lg),
                Wrap(
                  alignment: WrapAlignment.end,
                  spacing: spacing.sm,
                  runSpacing: spacing.xs,
                  children: [
                    OutlinedButton(
                      key: const ValueKey(
                        'task-editor-keep-editing',
                      ),
                      onPressed: () {
                        Navigator.of(dialogContext).pop(false);
                      },
                      child: Text(
                        strings.taskEditorKeepEditing,
                      ),
                    ),
                    FilledButton(
                      key: const ValueKey(
                        'task-editor-discard',
                      ),
                      onPressed: () {
                        Navigator.of(dialogContext).pop(true);
                      },
                      child: Text(
                        strings.taskEditorDiscard,
                      ),
                    ),
                  ],
                ),
              ],
            );
          },
        ),
      );

      if (!mounted || discard != true) {
        return;
      }

      _allowTaskDiscard();

      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (mounted) {
          Navigator.of(context).pop(false);
        }
      });
    } finally {
      _taskDiscardDialogOpen = false;
    }
  }

  Widget _taskTitleInput() {
    final strings = context.l10n;

    return TextFormField(
      key: const ValueKey('title'),
      initialValue: _display(_values['title']),
      enabled: !_busy,
      autofocus: false,
      textInputAction: TextInputAction.next,
      textCapitalization: TextCapitalization.sentences,
      decoration: InputDecoration(
        labelText: strings.planTitle,
        hintText: strings.taskEditorTitleHint,
      ),
      onChanged: (value) {
        _values['title'] = value;

        if (!_taskDraftChanged || _error != null) {
          _changeTaskDraft(() {});
        }
      },
      validator: (value) {
        if (value == null || value.trim().isEmpty) {
          return strings.planRequired;
        }

        return null;
      },
    );
  }

  Widget _taskNotesInput() {
    final strings = context.l10n;

    return TextFormField(
      key: const ValueKey('description'),
      initialValue: _display(_values['description']),
      enabled: !_busy,
      minLines: 2,
      maxLines: null,
      keyboardType: TextInputType.multiline,
      textCapitalization: TextCapitalization.sentences,
      decoration: InputDecoration(
        labelText: strings.planNotes,
        hintText: strings.taskEditorNotesHint,
        alignLabelWithHint: true,
      ),
      onChanged: (value) {
        _values['description'] = value;

        if (!_taskDraftChanged || _error != null) {
          _changeTaskDraft(() {});
        }
      },
    );
  }

  Widget _taskRelation(
    String key,
    String label,
  ) {
    final field = _taskField(key);
    final strings = context.l10n;
    final design = AdaptiveDesign.of(context);
    final spacing = design.spacing;
    final theme = Theme.of(context);

    final value = _values[key] as String?;

    final knownName = _relationNames[key];

    final blocked = field.relation == WorkspaceKind.milestone &&
        _selectedProject == null;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          label,
          style: theme.textTheme.labelLarge,
        ),
        SizedBox(height: spacing.xs),
        Row(
          children: [
            Expanded(
              child: OutlinedButton(
                key: ValueKey('task-relation-$key'),
                onPressed: _busy || blocked
                    ? null
                    : () => _chooseRelation(field),
                child: Row(
                  children: [
                    Expanded(
                      child: Text(
                        knownName ??
                            (value == null
                                ? strings.taskEditorSelectRelation(
                                    label,
                                  )
                                : strings.taskEditorChangeRelation(
                                    label,
                                  )),
                        overflow: TextOverflow.ellipsis,
                      ),
                    ),
                    Icon(
                      Icons.keyboard_arrow_down_rounded,
                      size: design.icons.normal,
                    ),
                  ],
                ),
              ),
            ),
            if (value != null && !field.required)
              IconButton(
                key: ValueKey(
                  'task-relation-clear-$key',
                ),
                tooltip: strings.taskEditorClearRelation(
                  label,
                ),
                onPressed: _busy
                    ? null
                    : () => _setRelation(field, null),
                icon: const Icon(Icons.close_rounded),
              ),
          ],
        ),
        if (value != null && knownName == null)
          WorkspaceRelationName(
            repository: widget.repository,
            kind: field.relation!,
            id: value,
          ),
        if (blocked) ...[
          SizedBox(height: spacing.xxs),
          Text(
            strings.taskEditorProjectRequired,
            style: theme.textTheme.bodySmall,
          ),
        ],
        if (key == 'project_id') ...[
          SizedBox(height: spacing.xxs),
          Text(
            _relationNote == null
                ? strings.taskEditorProjectHint
                : strings.taskEditorProjectChanged,
            style: theme.textTheme.bodySmall?.copyWith(
              color: theme.colorScheme.onSurfaceVariant,
            ),
          ),
        ],
      ],
    );
  }

  Widget _taskChoice({
    required String field,
    required String label,
    required Map<String, String> choices,
  }) {
    final value = _values[field]?.toString();

    final current = choices.containsKey(value)
        ? value
        : null;

    return DropdownButtonFormField<String>(
      key: ValueKey(
        'task-choice-$field-${current ?? 'empty'}',
      ),
      initialValue: current,
      isExpanded: true,
      decoration: InputDecoration(
        labelText: label,
      ),
      items: [
        for (final entry in choices.entries)
          DropdownMenuItem<String>(
            value: entry.key,
            child: Text(
              entry.value,
              overflow: TextOverflow.ellipsis,
            ),
          ),
      ],
      onChanged: _busy
          ? null
          : (selected) {
              _changeTaskDraft(() {
                _values[field] = selected;

                if (field == 'deadline.kind' &&
                    selected == 'hard') {
                  _values['deadline.flexible_until'] = null;

                  _taskDeadlineGeneration++;
                }
              });
            },
      validator: (selected) {
        if (_taskField(field).required &&
            selected == null) {
          return context.l10n.planRequired;
        }

        return null;
      },
    );
  }

  Widget _taskEffort(
    String key,
    String label,
  ) {
    return AppEffortInput(
      key: ValueKey(key),
      label: label,
      initialMinutes: _values[key] as int?,
      enabled: !_busy,
      onChanged: (minutes) {
        _values[key] = minutes;

        if (!_taskDraftChanged || _error != null) {
          _changeTaskDraft(() {});
        }
      },
    );
  }

  Widget _taskZone() {
    final strings = context.l10n;
    final spacing = AdaptiveDesign.of(context).spacing;
    final theme = Theme.of(context);

    final inherited = _inheritedZone;

    final hasProject = _selectedProject != null;

    final retained = _manualZone &&
        _hasLocalTimeDraft &&
        inherited != null &&
        _timeZone != inherited;

    final String message;

    if (_zoneLoading) {
      message = strings.taskEditorZoneLoading;
    } else if (retained) {
      message = strings.taskEditorZoneRetained;
    } else if (_manualZone) {
      message = strings.taskEditorZoneManual;
    } else if (_zoneUnavailable) {
      message = strings.taskEditorZoneUnavailable;
    } else if (hasProject) {
      message = strings.taskEditorZoneInherited;
    } else {
      message = strings.taskEditorZoneDefault;
    }

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        AppTimeZoneInput(
          value: _timeZone,
          label: strings.taskEditorScheduledZone,
          enabled: !_busy,
          onChanged: (zone) {
            _changeTaskDraft(() {
              _values[_zoneKey] = zone;
              _manualZone = true;
            });
          },
        ),
        SizedBox(height: spacing.xxs),
        Text(
          message,
          style: theme.textTheme.bodySmall?.copyWith(
            color: theme.colorScheme.onSurfaceVariant,
          ),
        ),
        if (_manualZone &&
            inherited != null &&
            !_zoneLoading)
          Align(
            alignment: AlignmentDirectional.centerStart,
            child: TextButton(
              onPressed: _busy
                  ? null
                  : () {
                      _changeTaskDraft(() {
                        _manualZone = false;
                        _values[_zoneKey] = inherited;
                      });
                    },
              child: Text(
                hasProject
                    ? strings.taskEditorUseProjectZone
                    : strings.taskEditorUseDefaultZone,
              ),
            ),
          ),
      ],
    );
  }

  Widget _taskDate(
    String key,
    String label,
  ) {
    final field = _localizedTaskField(key, label);

    final instant = field.type == WorkspaceFieldType.instant;

    return AppDateInput(
      key: ValueKey(
        '$key:${instant ? _timeZone : 'date'}:'
        '$_taskDeadlineGeneration',
      ),
      label: label,
      initialValue: _display(_values[key]),
      timeZone: instant ? _timeZone : null,
      calendarZone: _timeZone,
      endOfDay: _endOfDay(field),
      allowDateOnly: key != 'deadline.due_at',
      enabled: !_busy,
      required: field.required,
      onChanged: (date) {
        _values[key] = date;

        if (!_taskDraftChanged || _error != null) {
          _changeTaskDraft(() {});
        }
      },
    );
  }

  void _clearTaskDeadline() {
    _changeTaskDraft(() {
      _values['deadline.kind'] = null;

      _values['deadline.due_date'] = null;

      _values['deadline.due_at'] = null;

      _values['deadline.flexible_until'] = null;

      _taskDeadlineGeneration++;
    });
  }

  Widget _taskScheduleSection() {
    final strings = context.l10n;

    final specific = _specificDeadline;

    final hard = _values['deadline.kind'] == 'hard';

    return TaskEditorSection(
      key: const ValueKey('task-editor-schedule'),
      icon: Icons.calendar_today_outlined,
      title: strings.taskEditorSchedule,
      children: [
        _taskChoice(
          field: 'deadline.kind',
          label: strings.taskEditorDeadlineType,
          choices: {
            'hard': strings.taskEditorHard,
            'flexible': strings.taskEditorFlexible,
          },
        ),
        SwitchListTile(
          key: const ValueKey(
            'task-editor-specific-time',
          ),
          contentPadding: EdgeInsets.zero,
          title: Text(
            strings.taskEditorSpecificTime,
          ),
          value: specific,
          onChanged: _busy
              ? null
              : (enabled) {
                  _changeDeadlineMode(enabled);

                  _changeTaskDraft(() {});
                },
        ),
        if (specific)
          _taskDate(
            'deadline.due_at',
            strings.taskEditorDueAt,
          )
        else
          _taskDate(
            'deadline.due_date',
            strings.dueDate,
          ),
        if (!hard)
          _taskDate(
            'deadline.flexible_until',
            strings.taskEditorFlexibleUntil,
          ),
        if (specific || !hard)
          _taskZone(),
        Align(
          alignment: AlignmentDirectional.centerStart,
          child: TextButton.icon(
            key: const ValueKey(
              'task-editor-clear-deadline',
            ),
            onPressed: _busy
                ? null
                : _clearTaskDeadline,
            icon: const Icon(
              Icons.event_busy_outlined,
            ),
            label: Text(
              strings.taskEditorClearDeadline,
            ),
          ),
        ),
      ],
    );
  }

  Widget _taskEffortSection() {
    final strings = context.l10n;

    final hasRange =
        _values['estimate.minimum_minutes'] != null ||
        _values['estimate.maximum_minutes'] != null;

    return TaskEditorSection(
      key: const ValueKey('task-editor-effort'),
      icon: Icons.schedule_rounded,
      title: strings.taskEditorEffort,
      description: strings.taskEditorEffortHint,
      children: [
        _taskEffort(
          'estimate.likely_minutes',
          strings.taskEditorLikely,
        ),
        TaskEditorExpansion(
          key: const ValueKey(
            'task-editor-effort-range',
          ),
          icon: Icons.tune_rounded,
          title: strings.taskEditorEffortRange,
          initiallyExpanded: hasRange,
          children: [
            TaskEditorPair(
              first: _taskEffort(
                'estimate.minimum_minutes',
                strings.taskEditorMinimum,
              ),
              second: _taskEffort(
                'estimate.maximum_minutes',
                strings.taskEditorMaximum,
              ),
            ),
          ],
        ),
      ],
    );
  }

  Widget _taskAdvancedSection() {
    final strings = context.l10n;

    final advanced = _values['life_area_id'] != null ||
        _values['milestone_id'] != null ||
        _values['parent_task_id'] != null ||
        (_values['type'] != null &&
            _values['type'] != 'task');

    return TaskEditorExpansion(
      key: const ValueKey('task-editor-advanced'),
      icon: Icons.tune_rounded,
      title: strings.taskEditorAdvanced,
      description: strings.taskEditorAdvancedDescription,
      initiallyExpanded: advanced,
      children: [
        _taskChoice(
          field: 'type',
          label: strings.taskEditorType,
          choices: {
            'task': strings.taskEditorStandard,
            'habit': strings.taskEditorHabit,
            'event': strings.taskEditorEvent,
          },
        ),
        if (_values.containsKey('life_area_id'))
          _taskRelation(
            'life_area_id',
            strings.taskEditorLifeArea,
          ),
        if (_values.containsKey('milestone_id'))
          _taskRelation(
            'milestone_id',
            strings.taskEditorMilestone,
          ),
        if (_values.containsKey('parent_task_id'))
          _taskRelation(
            'parent_task_id',
            strings.taskEditorParent,
          ),
      ],
    );
  }

  String _localizedTaskError() {
    final strings = context.l10n;

    if (_zoneLoading &&
        _hasScheduledValues &&
        !_manualZone) {
      return strings.taskEditorZoneLoading;
    }

    if (_zoneUnavailable &&
        _hasScheduledValues &&
        !_manualZone) {
      return strings.taskEditorZoneUnavailable;
    }

    final minimum = _values['estimate.minimum_minutes'];

    final likely = _values['estimate.likely_minutes'];

    final maximum = _values['estimate.maximum_minutes'];

    if (minimum != null || maximum != null) {
      if (minimum is! int ||
          likely is! int ||
          maximum is! int) {
        return strings.taskEditorInvalidEffort;
      }

      if (minimum > likely || likely > maximum) {
        return strings.taskEditorEffortOrder;
      }
    }

    final priority = _values['priority'];

    if (priority is int &&
        (priority < 1 || priority > 5)) {
      return strings.taskEditorInvalidPriority;
    }

    final date = _display(
      _values['deadline.due_date'],
    ).trim();

    final instant = _display(
      _values['deadline.due_at'],
    ).trim();

    final boundary = _display(
      _values['deadline.flexible_until'],
    ).trim();

    if (date.isEmpty &&
        instant.isEmpty &&
        (_values['deadline.kind'] != null ||
            boundary.isNotEmpty)) {
      return strings.taskEditorInvalidDeadline;
    }

    if (boundary.isNotEmpty &&
        (date.isNotEmpty || instant.isNotEmpty)) {
      try {
        final target = instant.isNotEmpty
            ? DateTime.parse(
                parseProjectTimestamp(
                  instant,
                  timeZone: _timeZone,
                  endOfDay: false,
                  allowDateOnly: false,
                ),
              )
            : DateTime.parse(
                '${calendarDateText(parseCalendarDate(date))}'
                'T00:00:00Z',
              );

        final limit = DateTime.parse(
          parseProjectTimestamp(
            boundary,
            timeZone: _timeZone,
            endOfDay: true,
            allowDateOnly: true,
          ),
        );

        if (limit.isBefore(target)) {
          return strings.taskEditorInvalidBoundary;
        }
      } on FormatException {
        return strings.taskEditorInvalidDeadline;
      }
    }

    return strings.planSaveFailed;
  }

  Widget _buildTaskEditor() {
    final strings = context.l10n;

    final design = AdaptiveDesign.of(context);

    final theme = Theme.of(context);

    final spacing = design.spacing;

    final priority = _values['priority'];

    return PopScope<bool>(
      canPop: _taskDiscardAllowed ||
          (!_busy && !_taskDraftChanged),
      onPopInvokedWithResult: (didPop, result) {
        if (!didPop &&
            !_busy &&
            !_taskDiscardAllowed) {
          unawaited(_cancelTaskEditor());
        }
      },
      child: Form(
        key: _form,
        child: Column(
          key: const ValueKey('task-editor'),
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment:
              CrossAxisAlignment.stretch,
          children: [
            Row(
              children: [
                Expanded(
                  child: Semantics(
                    header: true,
                    child: Text(
                      _editingTask
                          ? strings.editTask
                          : strings.newTask,
                      style: theme.textTheme.titleLarge
                          ?.copyWith(
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                  ),
                ),
                IconButton(
                  key: const ValueKey('task-editor-close'),
                  tooltip: strings.close,
                  onPressed: _busy
                      ? null
                      : _cancelTaskEditor,
                  icon: const Icon(
                    Icons.close_rounded,
                  ),
                ),
              ],
            ),

            SizedBox(height: spacing.md),

            TaskEditorSection(
              key: const ValueKey('task-editor-details'),
              icon: Icons.task_alt_rounded,
              title: strings.taskEditorDetails,
              children: [
                _taskTitleInput(),

                _taskNotesInput(),

                _taskRelation(
                  'project_id',
                  strings.project,
                ),

                TaskPrioritySelector(
                  value: priority is int
                      ? priority
                      : 3,
                  onChanged: _busy
                      ? null
                      : (selected) {
                          _changeTaskDraft(() {
                            _values['priority'] = selected;
                          });
                        },
                ),
              ],
            ),

            SizedBox(height: spacing.md),

            _taskScheduleSection(),

            SizedBox(height: spacing.md),

            _taskEffortSection(),

            SizedBox(height: spacing.md),

            _taskAdvancedSection(),

            if (_error != null) ...[
              SizedBox(height: spacing.md),
              Semantics(
                liveRegion: true,
                child: AppNotice(
                  title: strings.taskEditorReview,
                  message: _localizedTaskError(),
                  icon: Icons.error_outline_rounded,
                ),
              ),
            ],

            SizedBox(height: spacing.lg),

            TaskEditorActions(
              editing: _editingTask,
              busy: _busy,
              onCancel: _cancelTaskEditor,
              onSave: _submit,
            ),

            SizedBox(height: spacing.xs),
          ],
        ),
      ),
    );
  }
}
