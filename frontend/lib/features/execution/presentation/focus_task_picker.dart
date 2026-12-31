import 'dart:math' as math;

import 'package:flutter/material.dart';

import '../../../core/configuration/time_zone_preferences.dart';
import '../../../design_system/tokens/workspace_colors.dart';

import '../../tasks/application/task_workspace_data.dart';
import '../../tasks/presentation/task_components.dart';
import '../../tasks/presentation/task_strings.dart';
import '../../workspace/domain/workspace_record.dart';

import 'focus_picker_strings.dart';

enum FocusPickerFilter { all, ready, inProgress }

abstract final class FocusPickerKeys {
  static const dialog = ValueKey<String>('focus-picker-dialog');

  static const sheet = ValueKey<String>('focus-picker-sheet');

  static const search = ValueKey<String>('focus-picker-search');

  static const clearSearch = ValueKey<String>('focus-picker-clear-search');

  static const project = ValueKey<String>('focus-picker-project');

  static const close = ValueKey<String>('focus-picker-close');

  static const list = ValueKey<String>('focus-task-list');

  static const empty = ValueKey<String>('focus-picker-empty');

  static const reset = ValueKey<String>('focus-picker-reset');

  static const count = ValueKey<String>('focus-picker-count');

  static ValueKey<String> task(String id) {
    return ValueKey<String>('focus-task-$id');
  }

  static ValueKey<String> selected(String id) {
    return ValueKey<String>('focus-picker-selected-$id');
  }

  static ValueKey<String> filter(FocusPickerFilter filter) {
    return ValueKey<String>('focus-picker-filter-${filter.name}');
  }

  static ValueKey<String> projectOption(String id) {
    return ValueKey<String>('focus-picker-project-option-$id');
  }
}

@immutable
class FocusPickerEntry {
  const FocusPickerEntry({
    required this.task,
    required this.projectId,
    required this.projectName,
    required this.searchText,
    required this.deadline,
    required this.reference,
  });

  final WorkspaceRecord task;

  final String? projectId;

  final String projectName;

  final String searchText;

  final String? deadline;

  final String? reference;

  String get id => task.id;

  String get title => task.title;

  String? get status => task.status;

  int? get minutes => taskEffortMinutes(task);

  int get priority => taskPriority(task);

  bool matchesStatus(FocusPickerFilter filter) {
    return switch (filter) {
      FocusPickerFilter.all => true,
      FocusPickerFilter.ready => status == 'ready',
      FocusPickerFilter.inProgress => status == 'in_progress',
    };
  }

  bool matchesSearch(String query) {
    final normalized = query.trim().toLowerCase();

    if (normalized.isEmpty) {
      return true;
    }

    final terms = normalized
        .split(RegExp(r'\s+'))
        .where((term) => term.isNotEmpty);

    return terms.every(searchText.contains);
  }

  bool matchesProject(String? project) {
    if (project == null) {
      return true;
    }

    if (project.isEmpty) {
      return projectId == null;
    }

    return projectId == project;
  }
}

List<WorkspaceRecord> focusEligibleTasks(TaskWorkspaceData? data) {
  if (data == null) {
    return const [];
  }

  final seen = <String>{};

  final result = data.tasks.where((task) {
    if (task.archived || task.revision == null) {
      return false;
    }

    if (task.status != 'ready' && task.status != 'in_progress') {
      return false;
    }

    return seen.add(task.id);
  }).toList();

  result.sort((a, b) {
    final activeA = a.status == 'in_progress' ? 0 : 1;
    final activeB = b.status == 'in_progress' ? 0 : 1;

    final status = activeA.compareTo(activeB);

    if (status != 0) {
      return status;
    }

    final priority = taskPriority(b).compareTo(taskPriority(a));

    if (priority != 0) {
      return priority;
    }

    final title = a.title.toLowerCase().compareTo(b.title.toLowerCase());

    if (title != 0) {
      return title;
    }

    return a.id.compareTo(b.id);
  });

  return result;
}

List<WorkspaceRecord> focusPickerCandidates({
  required TaskWorkspaceData data,
  required bool upcoming,
  String? currentTaskId,
}) {
  return focusEligibleTasks(data)
      .where((task) {
        return !upcoming || task.id != currentTaskId;
      })
      .toList(growable: false);
}

String _shortReference(String id, Iterable<String> group) {
  final ids = group.toList(growable: false);

  if (id.length <= 6) {
    return id;
  }

  for (var length = 6; length <= id.length; length++) {
    final suffix = id.substring(id.length - length);

    final matches = ids.where((other) {
      return other.endsWith(suffix);
    }).length;

    if (matches == 1) {
      return suffix;
    }
  }

  return id;
}

List<FocusPickerEntry> focusPickerEntries(
  BuildContext context, {
  required TaskWorkspaceData data,
  required List<WorkspaceRecord> tasks,
}) {
  final strings = FocusPickerStrings.of(context);

  final zone = TimeZoneScope.defaultOf(context);

  final material = MaterialLocalizations.of(context);

  final deadlines = <String, String?>{};

  final duplicateGroups = <String, List<String>>{};

  final keys = <String, String>{};

  for (final task in tasks) {
    final date = taskDeadline(task, zone);

    final deadline = date == null ? null : material.formatMediumDate(date);

    deadlines[task.id] = deadline;

    final identity = [
      task.title.trim().toLowerCase(),
      data.projectId(task) ?? '',
      task.status ?? '',
      taskEffortMinutes(task)?.toString() ?? '',
      deadline ?? '',
    ].join('\u0000');

    keys[task.id] = identity;

    duplicateGroups.putIfAbsent(identity, () => <String>[]).add(task.id);
  }

  return List<FocusPickerEntry>.unmodifiable(
    tasks.map((task) {
      final projectId = data.projectId(task);

      final projectName = data.projectName(task) ?? strings.noProject;

      final deadline = deadlines[task.id];

      final group = duplicateGroups[keys[task.id]]!;

      final reference = group.length > 1
          ? _shortReference(task.id, group)
          : null;

      final searchText = [
        task.title,
        projectName,
        strings.statusLabel(task.status),
        ?deadline,
        ?reference,
      ].join(' ').toLowerCase();

      return FocusPickerEntry(
        task: task,
        projectId: projectId,
        projectName: projectName,
        searchText: searchText,
        deadline: deadline,
        reference: reference,
      );
    }),
  );
}

List<FocusPickerEntry> filterFocusPickerEntries(
  Iterable<FocusPickerEntry> entries, {
  required String query,
  required FocusPickerFilter filter,
  String? projectId,
}) {
  return entries
      .where((entry) {
        return entry.matchesSearch(query) &&
            entry.matchesProject(projectId) &&
            entry.matchesStatus(filter);
      })
      .toList(growable: false);
}

Future<String?> showFocusTaskPicker(
  BuildContext context, {
  required TaskWorkspaceData data,
  required bool upcoming,
  String? currentTaskId,
  String? selectedTaskId,
}) {
  final candidates = focusPickerCandidates(
    data: data,
    upcoming: upcoming,
    currentTaskId: currentTaskId,
  );

  final size = MediaQuery.sizeOf(context);

  final platform = Theme.of(context).platform;

  final desktop = switch (platform) {
    TargetPlatform.windows ||
    TargetPlatform.linux ||
    TargetPlatform.macOS => size.width >= 600 && size.height >= 420,
    _ => false,
  };

  if (desktop) {
    return showDialog<String>(
      context: context,
      barrierDismissible: true,
      useSafeArea: true,
      builder: (context) {
        final viewport = MediaQuery.sizeOf(context);

        final textScale = MediaQuery.textScalerOf(context).scale(16) / 16;

        final width = math.min(
          viewport.width * .82,
          (540.0 * textScale.clamp(1.0, 1.3)).toDouble(),
        );

        final height = math.min(
          viewport.height * .80,
          (680.0 * textScale.clamp(1.0, 1.25)).toDouble(),
        );

        final colors = WorkspaceColors.of(context);

        return Dialog(
          key: FocusPickerKeys.dialog,
          elevation: 16,
          clipBehavior: Clip.antiAlias,
          insetPadding: EdgeInsets.symmetric(
            horizontal: viewport.width * .035,
            vertical: viewport.height * .04,
          ),
          backgroundColor: Theme.of(context).colorScheme.surface,
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(24),
            side: BorderSide(color: colors.navigationEdge),
          ),
          child: SizedBox(
            width: width,
            height: height,
            child: FocusTaskPicker(
              data: data,
              candidates: candidates,
              upcoming: upcoming,
              selectedTaskId: selectedTaskId,
              desktop: true,
            ),
          ),
        );
      },
    );
  }

  return showModalBottomSheet<String>(
    context: context,
    useSafeArea: true,
    isScrollControlled: true,
    enableDrag: true,
    isDismissible: true,
    showDragHandle: true,
    clipBehavior: Clip.antiAlias,
    backgroundColor: Theme.of(context).colorScheme.surface,
    shape: const RoundedRectangleBorder(
      borderRadius: BorderRadius.vertical(top: Radius.circular(26)),
    ),
    builder: (context) {
      final keyboard = MediaQuery.viewInsetsOf(context).bottom;

      return AnimatedPadding(
        duration: const Duration(milliseconds: 160),
        curve: Curves.easeOutCubic,
        padding: EdgeInsets.only(bottom: keyboard),
        child: SafeArea(
          top: false,
          child: LayoutBuilder(
            builder: (context, constraints) {
              final available = constraints.maxHeight;

              final fraction = keyboard > 0
                  ? .98
                  : available < 480
                  ? .94
                  : .82;

              return SizedBox(
                key: FocusPickerKeys.sheet,
                height: available * fraction,
                child: FocusTaskPicker(
                  data: data,
                  candidates: candidates,
                  upcoming: upcoming,
                  selectedTaskId: selectedTaskId,
                  desktop: false,
                ),
              );
            },
          ),
        ),
      );
    },
  );
}

class FocusTaskPicker extends StatefulWidget {
  const FocusTaskPicker({
    super.key,
    required this.data,
    required this.candidates,
    required this.upcoming,
    required this.selectedTaskId,
    required this.desktop,
  });

  final TaskWorkspaceData data;

  final List<WorkspaceRecord> candidates;

  final bool upcoming;

  final String? selectedTaskId;

  final bool desktop;

  @override
  State<FocusTaskPicker> createState() {
    return _FocusTaskPickerState();
  }
}

class _FocusTaskPickerState extends State<FocusTaskPicker> {
  final TextEditingController _search = TextEditingController();

  final ScrollController _scroll = ScrollController();

  final FocusNode _searchFocus = FocusNode();

  FocusPickerFilter _filter = FocusPickerFilter.all;

  String? _projectId;

  String _query = '';

  List<FocusPickerEntry> _entries = const [];

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();

    _prepareEntries();
  }

  @override
  void didUpdateWidget(covariant FocusTaskPicker oldWidget) {
    super.didUpdateWidget(oldWidget);

    if (oldWidget.data != widget.data ||
        oldWidget.candidates != widget.candidates) {
      _prepareEntries();
    }
  }

  void _prepareEntries() {
    _entries = focusPickerEntries(
      context,
      data: widget.data,
      tasks: widget.candidates,
    );
  }

  @override
  void dispose() {
    _search.dispose();

    _scroll.dispose();

    _searchFocus.dispose();

    super.dispose();
  }

  void _resetScroll() {
    if (_scroll.hasClients) {
      _scroll.jumpTo(0);
    }
  }

  void _changeQuery(String value) {
    setState(() {
      _query = value;
    });

    _resetScroll();
  }

  void _clearSearch() {
    _search.clear();

    _changeQuery('');

    _searchFocus.requestFocus();
  }

  void _setFilter(FocusPickerFilter filter) {
    if (_filter == filter) {
      return;
    }

    setState(() {
      _filter = filter;
    });

    _resetScroll();
  }

  void _setProject(String? id) {
    setState(() {
      _projectId = id;
    });

    _resetScroll();
  }

  void _resetFilters() {
    _search.clear();

    setState(() {
      _query = '';
      _projectId = null;
      _filter = FocusPickerFilter.all;
    });

    _resetScroll();
  }

  void _select(FocusPickerEntry entry) {
    Navigator.of(context).pop(entry.id);
  }

  Map<String, String> _projects(FocusPickerStrings strings) {
    final projects = <String, String>{};

    for (final entry in _entries) {
      final id = entry.projectId ?? '';

      projects[id] = entry.projectId == null
          ? strings.noProject
          : entry.projectName;
    }

    final sorted = projects.entries.toList()
      ..sort((a, b) {
        return a.value.toLowerCase().compareTo(b.value.toLowerCase());
      });

    return Map<String, String>.fromEntries(sorted);
  }

  Widget _header(
    BuildContext context,
    FocusPickerStrings strings,
    int count,
    double inset,
  ) {
    final theme = Theme.of(context);

    final colors = WorkspaceColors.of(context);

    final title = widget.upcoming ? strings.nextTask : strings.chooseTask;

    return Padding(
      padding: EdgeInsets.fromLTRB(
        inset,
        widget.desktop ? inset : 0,
        inset * .55,
        inset * .55,
      ),
      child: Row(
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              mainAxisSize: MainAxisSize.min,
              children: [
                Text(
                  title,
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                  style: theme.textTheme.titleMedium?.copyWith(
                    fontWeight: FontWeight.w700,
                    letterSpacing: -.3,
                  ),
                ),
                const SizedBox(height: 3),
                Text(
                  count == _entries.length
                      ? strings.taskCount(count)
                      : strings.resultCount(count, _entries.length),
                  key: FocusPickerKeys.count,
                  style: theme.textTheme.bodySmall?.copyWith(
                    color: theme.colorScheme.onSurfaceVariant,
                  ),
                ),
              ],
            ),
          ),
          IconButton(
            key: FocusPickerKeys.close,
            tooltip: strings.close,
            style: IconButton.styleFrom(
              foregroundColor: theme.colorScheme.onSurfaceVariant,
              backgroundColor: colors.navigationSelected.withValues(alpha: .55),
              shape: const CircleBorder(),
            ),
            onPressed: () {
              Navigator.of(context).pop();
            },
            icon: const Icon(Icons.close_rounded, size: 19),
          ),
        ],
      ),
    );
  }

  Widget _searchField(
    BuildContext context,
    FocusPickerStrings strings,
    List<FocusPickerEntry> results,
  ) {
    final theme = Theme.of(context);

    final colors = WorkspaceColors.of(context);

    return TextField(
      key: FocusPickerKeys.search,
      controller: _search,
      focusNode: _searchFocus,
      autofocus: widget.desktop,
      autocorrect: false,
      enableSuggestions: false,
      textInputAction: TextInputAction.search,
      onChanged: _changeQuery,
      onSubmitted: (_) {
        if (results.length == 1) {
          _select(results.single);
        }
      },
      style: theme.textTheme.bodyMedium,
      decoration: InputDecoration(
        isDense: true,
        hintText: strings.search,
        hintMaxLines: 1,
        hintStyle: theme.textTheme.bodyMedium?.copyWith(
          color: theme.colorScheme.onSurfaceVariant,
        ),
        prefixIcon: const Icon(Icons.search_rounded, size: 20),
        suffixIcon: _query.isEmpty
            ? null
            : IconButton(
                key: FocusPickerKeys.clearSearch,
                tooltip: strings.clearSearch,
                onPressed: _clearSearch,
                icon: const Icon(Icons.close_rounded, size: 18),
              ),
        filled: true,
        fillColor: colors.navigation.withValues(alpha: .72),
        contentPadding: const EdgeInsets.symmetric(
          horizontal: 14,
          vertical: 13,
        ),
        border: OutlineInputBorder(
          borderRadius: BorderRadius.circular(15),
          borderSide: BorderSide(color: colors.navigationEdge),
        ),
        enabledBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(15),
          borderSide: BorderSide(color: colors.navigationEdge),
        ),
        focusedBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(15),
          borderSide: BorderSide(color: theme.colorScheme.primary, width: 1.3),
        ),
      ),
    );
  }

  Widget _projectFilter(BuildContext context, FocusPickerStrings strings) {
    final colors = WorkspaceColors.of(context);

    final theme = Theme.of(context);

    final projects = _projects(strings);

    final active = _projectId != null;

    final label = active
        ? projects[_projectId] ?? strings.noProject
        : strings.allProjects;

    return PopupMenuButton<String>(
      key: FocusPickerKeys.project,
      tooltip: strings.filterProjects,
      position: PopupMenuPosition.under,
      onSelected: (value) {
        if (value == 'all:') {
          _setProject(null);
        } else {
          _setProject(value.substring(3));
        }
      },
      itemBuilder: (context) {
        return [
          CheckedPopupMenuItem<String>(
            key: FocusPickerKeys.projectOption('all'),
            value: 'all:',
            checked: _projectId == null,
            child: Text(strings.allProjects),
          ),
          for (final entry in projects.entries)
            CheckedPopupMenuItem<String>(
              key: FocusPickerKeys.projectOption(
                entry.key.isEmpty ? 'none' : entry.key,
              ),
              value: 'id:${entry.key}',
              checked: _projectId == entry.key,
              child: Text(
                entry.value,
                maxLines: 2,
                overflow: TextOverflow.ellipsis,
              ),
            ),
        ];
      },
      child: DecoratedBox(
        decoration: BoxDecoration(
          color: active
              ? Color.alphaBlend(
                  theme.colorScheme.primary.withValues(alpha: .14),
                  colors.navigation,
                )
              : colors.navigation,
          borderRadius: BorderRadius.circular(40),
          border: Border.all(
            color: active
                ? theme.colorScheme.primary.withValues(alpha: .55)
                : colors.navigationEdge,
          ),
        ),
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 9),
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              Icon(
                Icons.layers_outlined,
                size: 16,
                color: active
                    ? theme.colorScheme.primary
                    : theme.colorScheme.onSurfaceVariant,
              ),
              const SizedBox(width: 7),
              ConstrainedBox(
                constraints: BoxConstraints(
                  maxWidth: MediaQuery.sizeOf(context).width * .38,
                ),
                child: Text(
                  label,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: theme.textTheme.labelMedium?.copyWith(
                    color: active
                        ? theme.colorScheme.primary
                        : theme.colorScheme.onSurface,
                    fontWeight: FontWeight.w600,
                  ),
                ),
              ),
              const SizedBox(width: 5),
              const Icon(Icons.keyboard_arrow_down_rounded, size: 16),
            ],
          ),
        ),
      ),
    );
  }

  Widget _filters(
    BuildContext context,
    FocusPickerStrings strings,
    List<FocusPickerEntry> scoped,
  ) {
    final readyCount = scoped.where((entry) {
      return entry.status == 'ready';
    }).length;

    final progressCount = scoped.where((entry) {
      return entry.status == 'in_progress';
    }).length;

    return SingleChildScrollView(
      scrollDirection: Axis.horizontal,
      child: Row(
        children: [
          _FilterPill(
            key: FocusPickerKeys.filter(FocusPickerFilter.all),
            label: strings.all,
            count: scoped.length,
            selected: _filter == FocusPickerFilter.all,
            onPressed: () {
              _setFilter(FocusPickerFilter.all);
            },
          ),
          const SizedBox(width: 7),
          _FilterPill(
            key: FocusPickerKeys.filter(FocusPickerFilter.ready),
            label: strings.ready,
            count: readyCount,
            selected: _filter == FocusPickerFilter.ready,
            onPressed: () {
              _setFilter(FocusPickerFilter.ready);
            },
          ),
          const SizedBox(width: 7),
          _FilterPill(
            key: FocusPickerKeys.filter(FocusPickerFilter.inProgress),
            label: strings.inProgress,
            count: progressCount,
            selected: _filter == FocusPickerFilter.inProgress,
            onPressed: () {
              _setFilter(FocusPickerFilter.inProgress);
            },
          ),
          const SizedBox(width: 8),
          _projectFilter(context, strings),
          const SizedBox(width: 4),
        ],
      ),
    );
  }

  Widget _empty(BuildContext context, FocusPickerStrings strings) {
    final theme = Theme.of(context);

    final colors = WorkspaceColors.of(context);

    return Padding(
      key: FocusPickerKeys.empty,
      padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 28),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          DecoratedBox(
            decoration: BoxDecoration(
              color: Color.alphaBlend(
                theme.colorScheme.primary.withValues(alpha: .14),
                colors.navigation,
              ),
              shape: BoxShape.circle,
            ),
            child: Padding(
              padding: const EdgeInsets.all(14),
              child: Icon(
                Icons.search_off_rounded,
                color: theme.colorScheme.primary,
                size: 26,
              ),
            ),
          ),
          const SizedBox(height: 14),
          Text(
            strings.noResults,
            textAlign: TextAlign.center,
            style: theme.textTheme.titleMedium?.copyWith(
              fontWeight: FontWeight.w600,
            ),
          ),
          const SizedBox(height: 6),
          Text(
            strings.noResultsDescription,
            textAlign: TextAlign.center,
            style: theme.textTheme.bodyMedium?.copyWith(
              color: theme.colorScheme.onSurfaceVariant,
            ),
          ),
          const SizedBox(height: 12),
          TextButton.icon(
            key: FocusPickerKeys.reset,
            onPressed: _resetFilters,
            icon: const Icon(Icons.restart_alt_rounded, size: 18),
            label: Text(strings.clearFilters),
          ),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final strings = FocusPickerStrings.of(context);

    final colors = WorkspaceColors.of(context);

    final scoped = filterFocusPickerEntries(
      _entries,
      query: _query,
      filter: FocusPickerFilter.all,
      projectId: _projectId,
    );

    final results = scoped
        .where((entry) {
          return entry.matchesStatus(_filter);
        })
        .toList(growable: false);

    return FocusTraversalGroup(
      child: LayoutBuilder(
        builder: (context, constraints) {
          final width = constraints.maxWidth;

          final height = constraints.maxHeight;

          final inset = (width * .04).clamp(12.0, 22.0).toDouble();

          final scale = MediaQuery.textScalerOf(context).scale(16) / 16;

          final compact = height < 320 * scale;

          final header = _header(context, strings, results.length, inset);

          final search = Padding(
            padding: EdgeInsets.symmetric(horizontal: inset),
            child: _searchField(context, strings, results),
          );

          final filters = Padding(
            padding: EdgeInsets.fromLTRB(inset, 10, 0, 10),
            child: _filters(context, strings, scoped),
          );

          final list = Scrollbar(
            controller: _scroll,
            thumbVisibility: widget.desktop,
            child: CustomScrollView(
              key: FocusPickerKeys.list,
              controller: _scroll,
              keyboardDismissBehavior: ScrollViewKeyboardDismissBehavior.onDrag,
              slivers: [
                if (compact) ...[
                  SliverToBoxAdapter(child: header),
                  SliverToBoxAdapter(child: search),
                  SliverToBoxAdapter(child: filters),
                ],
                if (results.isEmpty)
                  SliverFillRemaining(
                    hasScrollBody: false,
                    child: Center(child: _empty(context, strings)),
                  )
                else
                  SliverPadding(
                    padding: EdgeInsets.fromLTRB(inset, 8, inset, inset),
                    sliver: SliverList(
                      delegate: SliverChildBuilderDelegate((context, index) {
                        final entry = results[index];

                        return Padding(
                          padding: const EdgeInsets.only(bottom: 7),
                          child: _FocusTaskCard(
                            key: FocusPickerKeys.task(entry.id),
                            entry: entry,
                            selected: entry.id == widget.selectedTaskId,
                            onPressed: () {
                              _select(entry);
                            },
                          ),
                        );
                      }, childCount: results.length),
                    ),
                  ),
              ],
            ),
          );

          if (compact) {
            return list;
          }

          return Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              header,
              search,
              filters,
              Divider(height: 1, thickness: 1, color: colors.separator),
              Expanded(child: list),
            ],
          );
        },
      ),
    );
  }
}

class _FilterPill extends StatelessWidget {
  const _FilterPill({
    super.key,
    required this.label,
    required this.count,
    required this.selected,
    required this.onPressed,
  });

  final String label;

  final int count;

  final bool selected;

  final VoidCallback onPressed;

  @override
  Widget build(BuildContext context) {
    final colors = WorkspaceColors.of(context);

    final theme = Theme.of(context);

    final foreground = selected
        ? theme.colorScheme.primary
        : theme.colorScheme.onSurface;

    return Semantics(
      selected: selected,
      button: true,
      child: Material(
        color: selected
            ? Color.alphaBlend(
                theme.colorScheme.primary.withValues(alpha: .14),
                colors.navigation,
              )
            : colors.navigation,
        shape: StadiumBorder(
          side: BorderSide(
            color: selected
                ? theme.colorScheme.primary.withValues(alpha: .55)
                : colors.navigationEdge,
          ),
        ),
        clipBehavior: Clip.antiAlias,
        child: InkWell(
          onTap: onPressed,
          child: Padding(
            padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                Text(
                  label,
                  style: theme.textTheme.labelMedium?.copyWith(
                    color: foreground,
                    fontWeight: selected ? FontWeight.w700 : FontWeight.w500,
                  ),
                ),
                const SizedBox(width: 7),
                DecoratedBox(
                  decoration: BoxDecoration(
                    color: foreground.withValues(alpha: .09),
                    borderRadius: BorderRadius.circular(20),
                  ),
                  child: Padding(
                    padding: const EdgeInsets.symmetric(
                      horizontal: 6,
                      vertical: 2,
                    ),
                    child: Text(
                      '$count',
                      style: theme.textTheme.labelSmall?.copyWith(
                        color: foreground,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class _FocusTaskCard extends StatelessWidget {
  const _FocusTaskCard({
    super.key,
    required this.entry,
    required this.selected,
    required this.onPressed,
  });

  final FocusPickerEntry entry;

  final bool selected;

  final VoidCallback onPressed;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    final colors = WorkspaceColors.of(context);

    final strings = FocusPickerStrings.of(context);

    final taskStrings = TaskStrings.of(context);

    final dark = theme.brightness == Brightness.dark;

    final statusColor = entry.status == 'in_progress'
        ? colors.amber
        : theme.colorScheme.primary;

    final duration = entry.minutes == null
        ? strings.noEstimate
        : taskStrings.duration(entry.minutes);

    final secondary = theme.colorScheme.onSurfaceVariant;

    final border = selected
        ? theme.colorScheme.primary.withValues(alpha: .65)
        : colors.navigationEdge;

    final base = selected
        ? Color.alphaBlend(
            theme.colorScheme.primary.withValues(alpha: .14),
            colors.navigation,
          )
        : colors.navigation;

    final background = Color.alphaBlend(
      theme.colorScheme.onSurface.withValues(alpha: dark ? .035 : .012),
      base,
    );

    final metadata = <String>[
      entry.projectName,
      if (entry.deadline != null) '${strings.due} ${entry.deadline}',
      if (entry.reference != null) '#${entry.reference}',
    ].join('  ·  ');

    return Semantics(
      button: true,
      selected: selected,
      child: Material(
        color: Colors.transparent,
        child: Ink(
          decoration: BoxDecoration(
            borderRadius: BorderRadius.circular(15),
            border: Border.all(color: border, width: selected ? 1.2 : 1),
            gradient: LinearGradient(
              begin: Alignment.topLeft,
              end: Alignment.bottomRight,
              colors: [background, base],
            ),
          ),
          child: InkWell(
            onTap: onPressed,
            borderRadius: BorderRadius.circular(15),
            hoverColor: theme.colorScheme.primary.withValues(alpha: .07),
            focusColor: theme.colorScheme.primary.withValues(alpha: .13),
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 11),
              child: LayoutBuilder(
                builder: (context, constraints) {
                  final scale = MediaQuery.textScalerOf(context).scale(14) / 14;

                  final compact = constraints.maxWidth < 300 * scale;

                  final title = Text(
                    entry.title,
                    maxLines: 2,
                    overflow: TextOverflow.ellipsis,
                    style: theme.textTheme.bodyMedium?.copyWith(
                      fontWeight: FontWeight.w600,
                      height: 1.24,
                      color: selected
                          ? theme.colorScheme.primary
                          : theme.colorScheme.onSurface,
                    ),
                  );

                  final effort = _DurationLabel(
                    duration: duration,
                    selected: selected,
                  );

                  return Row(
                    crossAxisAlignment: CrossAxisAlignment.center,
                    children: [
                      SizedBox(
                        width: 23,
                        child: Center(
                          child: selected
                              ? Icon(
                                  Icons.check_circle_rounded,
                                  key: FocusPickerKeys.selected(entry.id),
                                  size: 20,
                                  color: theme.colorScheme.primary,
                                  semanticLabel: strings.selected,
                                )
                              : Container(
                                  width: 10,
                                  height: 10,
                                  decoration: BoxDecoration(
                                    color: statusColor,
                                    shape: BoxShape.circle,
                                  ),
                                ),
                        ),
                      ),
                      const SizedBox(width: 9),
                      Expanded(
                        child: Column(
                          mainAxisSize: MainAxisSize.min,
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            if (compact)
                              title
                            else
                              Row(
                                children: [
                                  Expanded(child: title),
                                  const SizedBox(width: 10),
                                  Flexible(
                                    flex: 0 + 1,
                                    child: Align(
                                      alignment: Alignment.centerRight,
                                      widthFactor: 1,
                                      child: effort,
                                    ),
                                  ),
                                ],
                              ),
                            const SizedBox(height: 5),
                            Text(
                              metadata,
                              maxLines: compact ? 3 : 2,
                              overflow: TextOverflow.ellipsis,
                              style: theme.textTheme.bodySmall?.copyWith(
                                color: secondary,
                                height: 1.3,
                              ),
                            ),
                            const SizedBox(height: 7),
                            Wrap(
                              spacing: 9,
                              runSpacing: 6,
                              crossAxisAlignment: WrapCrossAlignment.center,
                              children: [
                                DecoratedBox(
                                  decoration: BoxDecoration(
                                    color: statusColor.withValues(alpha: .10),
                                    borderRadius: BorderRadius.circular(20),
                                  ),
                                  child: Padding(
                                    padding: const EdgeInsets.symmetric(
                                      horizontal: 8,
                                      vertical: 3,
                                    ),
                                    child: Text(
                                      strings.statusLabel(entry.status),
                                      style: theme.textTheme.labelSmall
                                          ?.copyWith(
                                            color: statusColor,
                                            fontWeight: FontWeight.w600,
                                          ),
                                    ),
                                  ),
                                ),
                                if (compact) effort,
                                if (entry.priority >= 2)
                                  TaskPriorityBars(priority: entry.priority),
                              ],
                            ),
                          ],
                        ),
                      ),
                    ],
                  );
                },
              ),
            ),
          ),
        ),
      ),
    );
  }
}

class _DurationLabel extends StatelessWidget {
  const _DurationLabel({required this.duration, required this.selected});

  final String duration;

  final bool selected;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    final color = selected
        ? theme.colorScheme.primary
        : theme.colorScheme.onSurfaceVariant;

    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        Icon(Icons.schedule_rounded, size: 14, color: color),
        const SizedBox(width: 4),
        Flexible(
          child: Text(
            duration,
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: theme.textTheme.labelMedium?.copyWith(
              color: color,
              fontWeight: FontWeight.w500,
            ),
          ),
        ),
      ],
    );
  }
}
