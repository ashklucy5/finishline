import 'dart:async';
import 'dart:math' as math;

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../design_system/tokens/geometry.dart';
import '../../design_system/tokens/workspace_colors.dart';
import '../../design_system/tokens/workspace_geometry.dart';

import '../tasks/application/task_workspace_data.dart';
import '../tasks/presentation/task_components.dart';
import '../workspace/application/workspace_changes.dart';
import '../workspace/application/workspace_repository.dart';
import '../workspace/domain/workspace_record.dart';
import '../workspace/presentation/workspace_fields.dart';
import '../workspace/presentation/workspace_form.dart';
import '../workspace/presentation/workspace_screen.dart'
    show WorkspaceScreen;

import 'search_data.dart';
import 'search_glass.dart';
import 'search_strings.dart';

abstract final class WorkspaceSearchKeys {
  static const surface = ValueKey<String>(
    'workspace-search-surface',
  );

  static const input = ValueKey<String>(
    'workspace-search-input',
  );

  static const close = ValueKey<String>(
    'workspace-search-close',
  );

  static const clear = ValueKey<String>(
    'workspace-search-clear',
  );

  static const results = ValueKey<String>(
    'workspace-search-results',
  );

  static const create = ValueKey<String>(
    'workspace-search-create',
  );

  static const more = ValueKey<String>(
    'workspace-search-more',
  );

  static const retry = ValueKey<String>(
    'workspace-search-retry',
  );

  static const loading = ValueKey<String>(
    'workspace-search-loading',
  );

  static const empty = ValueKey<String>(
    'workspace-search-empty',
  );

  static const inputGlass = ValueKey<String>(
    'workspace-search-input-glass',
  );

  static const handle = ValueKey<String>(
    'workspace-search-handle',
  );

  static ValueKey<String> hit(SearchHit item) {
    return ValueKey<String>(
      'workspace-search-${item.identity}',
    );
  }

  static ValueKey<String> group(String type) {
    return ValueKey<String>(
      'workspace-search-group-$type',
    );
  }
}

class WorkspaceSearchSelection {
  const WorkspaceSearchSelection.hit(this.hit)
      : createTitle = null;

  const WorkspaceSearchSelection.create(
    this.createTitle,
  ) : hit = null;

  final SearchHit? hit;

  final String? createTitle;
}

@immutable
class SearchLayout {
  const SearchLayout({
    required this.width,
    required this.maxHeight,
    required this.minimumHeight,
    required this.inset,
    required this.gap,
    required this.compact,
    required this.showShortcut,
  });

  final double width;

  final double maxHeight;

  final double minimumHeight;

  final double inset;

  final double gap;

  final bool compact;

  final bool showShortcut;

  static SearchLayout resolve(
    BuildContext context,
    BoxConstraints constraints, {
    required bool desktop,
  }) {
    final media = MediaQuery.of(context);

    final theme = Theme.of(context);

    final availableWidth = constraints.hasBoundedWidth
        ? constraints.maxWidth
        : media.size.width;

    final availableHeight =
        constraints.hasBoundedHeight
            ? constraints.maxHeight
            : media.size.height;

    final bodySize =
        theme.textTheme.bodyMedium?.fontSize ??
            AppSpace.md;

    final scaledBody = media.textScaler.scale(
      bodySize,
    );

    final scale = scaledBody / bodySize;

    final window = WindowClass.resolve(
      availableWidth,
    );

    final inset = switch (window) {
      WindowClass.compact => AppSpace.sm,
      WindowClass.medium => AppSpace.md,
      WindowClass.expanded => AppSpace.md,
      WindowClass.wide => AppSpace.lg,
    };

    final gap = window == WindowClass.compact
        ? AppSpace.xs
        : AppSpace.sm;

    final preferredWidth = math.max(
      AppSize.dialogWidth,
      AppSize.dialogWidth * math.sqrt(scale),
    );

    final width = desktop
        ? math.min(
            availableWidth,
            math.min(
              preferredWidth,
              AppSize.readingWidth,
            ),
          )
        : availableWidth;

    final keyboardOpen = media.viewInsets.bottom > 0;

    final rowHeight = math.max(
      AppSize.minimumTouchTarget,
      scaledBody * 2 + AppSpace.lg,
    );

    final inputHeight = math.max(
      AppSize.minimumTouchTarget,
      scaledBody + AppSpace.xl,
    );

    final reservedSpace = desktop
        ? math.min(
            availableHeight,
            AppSpace.section,
          )
        : keyboardOpen
            ? 0.0
            : math.min(
                availableHeight,
                WorkspaceGeometry.mobileHeaderHeight +
                    AppSpace.md,
              );

    final desiredHeight = math.max(
      0.0,
      availableHeight - reservedSpace,
    );

    final maxHeight = math.min(
      availableHeight,
      math.max(
        desiredHeight,
        math.min(
          availableHeight,
          inputHeight + rowHeight + inset * 2,
        ),
      ),
    );

    final minimumHeight = desktop
        ? math.min(
            maxHeight,
            inputHeight +
                rowHeight * 3 +
                inset * 2,
          )
        : math.min(
            maxHeight,
            inputHeight +
                rowHeight * 6 +
                inset * 2,
          );

    final compact = maxHeight <
        inputHeight +
            rowHeight +
            inset * 2 +
            AppSpace.md;

    final showShortcut = desktop &&
        width >= AppSize.dialogWidth &&
        scale <= WorkspaceGeometry.largeTextThreshold;

    return SearchLayout(
      width: width,
      maxHeight: maxHeight,
      minimumHeight: minimumHeight,
      inset: inset,
      gap: gap,
      compact: compact,
      showShortcut: showShortcut,
    );
  }
}

Future<WorkspaceSearchSelection?> showWorkspaceSearch(
  BuildContext context,
) {
  final size = MediaQuery.sizeOf(context);

  final platform = Theme.of(context).platform;

  final desktop = switch (platform) {
    TargetPlatform.windows ||
    TargetPlatform.macOS ||
    TargetPlatform.linux =>
      size.width >= AppBreakpoint.medium,
    _ => false,
  };

  final barrier = Theme.of(context)
      .colorScheme
      .scrim
      .withValues(
        alpha: SearchGlassTokens.barrierOpacity(
          context,
        ),
      );

  if (desktop) {
    return showDialog<WorkspaceSearchSelection>(
      context: context,
      barrierDismissible: true,
      useSafeArea: true,
      barrierColor: barrier,
      builder: (context) {
        return const Dialog(
          backgroundColor: Colors.transparent,
          surfaceTintColor: Colors.transparent,
          shadowColor: Colors.transparent,
          elevation: 0,
          insetPadding: AppSpace.panel,
          child: WorkspaceSearch(
            desktop: true,
          ),
        );
      },
    );
  }

  return showModalBottomSheet<WorkspaceSearchSelection>(
    context: context,
    useSafeArea: true,
    isScrollControlled: true,
    enableDrag: true,
    isDismissible: true,
    showDragHandle: false,
    elevation: 0,
    barrierColor: barrier,
    backgroundColor: Colors.transparent,
    builder: (context) {
      final keyboard = MediaQuery.viewInsetsOf(
        context,
      ).bottom;

      return Padding(
        padding: EdgeInsets.only(
          bottom: keyboard,
        ),
        child: const SafeArea(
          top: false,
          child: WorkspaceSearch(
            desktop: false,
          ),
        ),
      );
    },
  );
}

Future<void> openWorkspaceSearchSelection(
  BuildContext context,
  WidgetRef ref,
  WorkspaceSearchSelection selection,
) async {
  final repository = ref.read(
    workspaceRepositoryProvider,
  );

  final changes = ref.read(
    workspaceChangesProvider.notifier,
  );

  final strings = SearchStrings.of(context);

  final title = selection.createTitle;

  try {
    if (title != null && title.trim().isNotEmpty) {
      const location = WorkspaceLocation(
        WorkspaceKind.task,
      );

      final initial = initialFields(
        location,
        null,
      );

      initial['title'] = title.trim();

      final saved = await workspaceOverlay<bool>(
        context,
        WorkspaceForm(
          title: strings.newTask,
          repository: repository,
          fields: fieldsFor(WorkspaceKind.task),
          initial: initial,
          submitLabel: strings.save,
          onSave: (values) async {
            final payload = buildWorkspacePayload(
              location,
              null,
              values,
            );

            await repository.create(
              WorkspaceKind.task,
              payload,
            );

            changes.changed();
          },
        ),
      );

      if (context.mounted && saved == true) {
        ScaffoldMessenger.maybeOf(context)
          ?..hideCurrentSnackBar()
          ..showSnackBar(
            SnackBar(
              content: Text(strings.taskCreated),
            ),
          );
      }

      return;
    }

    final hit = selection.hit;

    if (hit == null) {
      return;
    }

    if (hit.isTask || hit.isProject) {
      final kind = hit.isTask
          ? WorkspaceKind.task
          : WorkspaceKind.project;

      final record = await repository.get(
        kind,
        hit.id,
      );

      if (!context.mounted) {
        return;
      }

      await Navigator.of(context).push<void>(
        MaterialPageRoute<void>(
          builder: (context) {
            return Scaffold(
              appBar: AppBar(
                title: Text(
                  record.title,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                ),
              ),
              body: SafeArea(
                child: Padding(
                  padding: AppSpace.content,
                  child: WorkspaceScreen(
                    initialKind: kind,
                    initialRecord: record,
                  ),
                ),
              ),
            );
          },
        ),
      );

      return;
    }

    if (!context.mounted) {
      return;
    }

    await showDialog<void>(
      context: context,
      builder: (context) {
        return AlertDialog(
          title: Text(hit.title),
          content: SingleChildScrollView(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment:
                  CrossAxisAlignment.start,
              children: [
                Text(
                  strings.preview,
                  style: Theme.of(context)
                      .textTheme
                      .labelMedium,
                ),
                const SizedBox(
                  height: AppSpace.sm,
                ),
                SelectableText(hit.preview),
              ],
            ),
          ),
          actions: [
            TextButton(
              onPressed: () {
                Navigator.of(context).pop();
              },
              child: Text(strings.close),
            ),
          ],
        );
      },
    );
  } catch (_) {
    if (!context.mounted) {
      return;
    }

    ScaffoldMessenger.maybeOf(context)
      ?..hideCurrentSnackBar()
      ..showSnackBar(
        SnackBar(
          content: Text(strings.openFailed),
        ),
      );
  }
}

class WorkspaceSearch extends ConsumerStatefulWidget {
  const WorkspaceSearch({
    super.key,
    required this.desktop,
    this.repository,
    this.workspace,
    this.loadWorkspace = true,
    this.debounce = SearchLimits.debounce,
  });

  final bool desktop;

  final SearchRepository? repository;

  final TaskWorkspaceData? workspace;

  final bool loadWorkspace;

  final Duration debounce;

  @override
  ConsumerState<WorkspaceSearch> createState() {
    return _WorkspaceSearchState();
  }
}

class _WorkspaceSearchState
    extends ConsumerState<WorkspaceSearch> {
  late final WorkspaceSearchController _controller;

  final TextEditingController _input =
      TextEditingController();

  final FocusNode _inputFocus = FocusNode();

  final ScrollController _scroll = ScrollController();

  final Map<String, GlobalKey> _anchors = {};

  final GlobalKey _createAnchor = GlobalKey();

  bool _closing = false;

  @override
  void initState() {
    super.initState();

    _controller = WorkspaceSearchController(
      repository: widget.repository ??
          ref.read(searchRepositoryProvider),
      debounce: widget.debounce,
    );

    _controller.addListener(_changed);

    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) {
        _inputFocus.requestFocus();
      }
    });
  }

  void _changed() {
    if (!mounted) {
      return;
    }

    final activeIds = _controller.hits
        .map((item) => item.identity)
        .toSet();

    _anchors.removeWhere(
      (key, value) => !activeIds.contains(key),
    );

    setState(() {});
  }

  @override
  void dispose() {
    _controller.removeListener(_changed);

    _controller.dispose();

    _input.dispose();

    _inputFocus.dispose();

    _scroll.dispose();

    super.dispose();
  }

  void _queryChanged(String value) {
    _controller.update(value);

    if (_scroll.hasClients) {
      _scroll.jumpTo(0);
    }

    if (mounted) {
      setState(() {});
    }
  }

  void _clear() {
    _input.clear();

    _queryChanged('');

    _inputFocus.requestFocus();
  }

  void _close() {
    if (_closing || !mounted) {
      return;
    }

    _closing = true;

    Navigator.of(context).pop();
  }

  void _choose(SearchHit hit) {
    if (_closing || !mounted) {
      return;
    }

    _closing = true;

    Navigator.of(context).pop(
      WorkspaceSearchSelection.hit(hit),
    );
  }

  void _create() {
    if (_closing ||
        !_controller.canCreate ||
        !mounted) {
      return;
    }

    _closing = true;

    Navigator.of(context).pop(
      WorkspaceSearchSelection.create(
        _controller.query,
      ),
    );
  }

  void _activate() {
    if (_controller.loading ||
        _controller.loadingMore) {
      return;
    }

    final hit = _controller.selectedHit;

    if (hit != null) {
      _choose(hit);

      return;
    }

    if (_controller.createSelected &&
        _controller.problem == null) {
      _create();
    }
  }

  void _move(int delta) {
    _controller.move(delta);

    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted) {
        return;
      }

      final selected = _controller.selectedHit;

      final anchor = selected == null
          ? _createAnchor
          : _anchors[selected.identity];

      final target = anchor?.currentContext;

      if (target != null) {
        unawaited(
          Scrollable.ensureVisible(
            target,
            alignment: .5,
            duration: Duration.zero,
          ),
        );
      }
    });
  }

  KeyEventResult _key(
    FocusNode node,
    KeyEvent event,
  ) {
    if (event is KeyUpEvent) {
      return KeyEventResult.ignored;
    }

    final composing = _input.value.composing;

    if (composing.isValid && !composing.isCollapsed) {
      return KeyEventResult.ignored;
    }

    if (event.logicalKey ==
        LogicalKeyboardKey.escape) {
      _close();

      return KeyEventResult.handled;
    }

    if (event.logicalKey ==
        LogicalKeyboardKey.arrowDown) {
      _move(1);

      return KeyEventResult.handled;
    }

    if (event.logicalKey ==
        LogicalKeyboardKey.arrowUp) {
      _move(-1);

      return KeyEventResult.handled;
    }

    if (event.logicalKey ==
            LogicalKeyboardKey.enter ||
        event.logicalKey ==
            LogicalKeyboardKey.numpadEnter) {
      if (event is KeyDownEvent) {
        _activate();
      }

      return KeyEventResult.handled;
    }

    return KeyEventResult.ignored;
  }

  String _problemText(
    SearchProblem problem,
    SearchStrings strings,
  ) {
    return switch (problem) {
      SearchProblem.unavailable => strings.unavailable,
      SearchProblem.invalid => strings.invalidQuery,
      SearchProblem.tooLong => strings.queryTooLong,
      SearchProblem.failed => strings.failed,
    };
  }

  Widget _inputBar(
    BuildContext context,
    SearchStrings strings,
    SearchLayout layout,
  ) {
    final theme = Theme.of(context);

    final hasText = _input.text.isNotEmpty;

    return SearchGlass(
      key: WorkspaceSearchKeys.inputGlass,
      role: SearchGlassRole.input,
      child: ConstrainedBox(
        constraints: BoxConstraints(
          minHeight: widget.desktop
              ? AppSize.desktopControl
              : AppSize.minimumTouchTarget,
        ),
        child: Row(
          children: [
            SizedBox(width: layout.inset),
            Icon(
              Icons.search_rounded,
              color: theme.colorScheme.onSurface,
              size: AppSize.icon,
            ),
            SizedBox(width: layout.gap),
            Expanded(
              child: Focus(
                onKeyEvent: _key,
                child: TextField(
                  key: WorkspaceSearchKeys.input,
                  controller: _input,
                  focusNode: _inputFocus,
                  autofocus: true,
                  autocorrect: false,
                  enableSuggestions: false,
                  textInputAction: TextInputAction.search,
                  style: theme.textTheme.bodyLarge,
                  onChanged: _queryChanged,
                  onSubmitted: (_) => _activate(),
                  decoration: InputDecoration(
                    border: InputBorder.none,
                    enabledBorder: InputBorder.none,
                    focusedBorder: InputBorder.none,
                    disabledBorder: InputBorder.none,
                    filled: false,
                    hintText: strings.hint,
                    hintMaxLines: 1,
                    hintStyle: theme.textTheme.bodyMedium
                        ?.copyWith(
                      color:
                          theme.colorScheme.onSurfaceVariant,
                    ),
                    isDense: true,
                    contentPadding:
                        EdgeInsets.symmetric(
                      vertical: layout.gap,
                    ),
                  ),
                ),
              ),
            ),
            if (hasText)
              IconButton(
                key: WorkspaceSearchKeys.clear,
                tooltip: strings.clear,
                onPressed: _clear,
                icon: const Icon(
                  Icons.close_rounded,
                  size: AppSize.iconSmall,
                ),
              ),
            if (layout.showShortcut)
              Padding(
                padding: EdgeInsets.only(
                  right: layout.inset,
                ),
                child: _ShortcutBadge(
                  label: strings.shortcut,
                ),
              )
            else if (!hasText)
              IconButton(
                key: WorkspaceSearchKeys.close,
                tooltip: strings.close,
                onPressed: _close,
                icon: const Icon(
                  Icons.close_rounded,
                  size: AppSize.iconSmall,
                ),
              ),
          ],
        ),
      ),
    );
  }

  Widget _message(
    BuildContext context, {
    required IconData icon,
    required String title,
    String? description,
    bool retry = false,
  }) {
    final theme = Theme.of(context);

    final colors = WorkspaceColors.of(context);

    final strings = SearchStrings.of(context);

    return Padding(
      key: WorkspaceSearchKeys.empty,
      padding: AppSpace.panel,
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          Icon(
            icon,
            size: AppSize.noticeIcon,
            color: colors.green,
          ),
          const SizedBox(height: AppSpace.sm),
          Text(
            title,
            textAlign: TextAlign.center,
            style: theme.textTheme.titleSmall?.copyWith(
              fontWeight: FontWeight.w600,
            ),
          ),
          if (description != null) ...[
            const SizedBox(height: AppSpace.xs),
            Text(
              description,
              textAlign: TextAlign.center,
              style: theme.textTheme.bodySmall?.copyWith(
                color: theme.colorScheme.onSurfaceVariant,
              ),
            ),
          ],
          if (retry) ...[
            const SizedBox(height: AppSpace.sm),
            TextButton.icon(
              key: WorkspaceSearchKeys.retry,
              onPressed: _controller.retry,
              icon: const Icon(
                Icons.refresh_rounded,
                size: AppSize.icon,
              ),
              label: Text(strings.retry),
            ),
          ],
        ],
      ),
    );
  }

  Widget _heading(
    BuildContext context, {
    required String title,
    required String type,
    int? count,
  }) {
    final theme = Theme.of(context);

    final strings = SearchStrings.of(context);

    return Padding(
      key: WorkspaceSearchKeys.group(type),
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpace.sm,
        vertical: AppSpace.xs,
      ),
      child: Wrap(
        spacing: AppSpace.md,
        runSpacing: AppSpace.xxs,
        crossAxisAlignment: WrapCrossAlignment.center,
        children: [
          Text(
            title,
            style: theme.textTheme.labelLarge?.copyWith(
              fontWeight: FontWeight.w600,
            ),
          ),
          if (count != null)
            Text(
              strings.results(count),
              style: theme.textTheme.bodySmall?.copyWith(
                color: theme.colorScheme.onSurfaceVariant,
              ),
            ),
        ],
      ),
    );
  }

  String _metadata(
    BuildContext context,
    SearchHit item,
    TaskWorkspaceData? data,
  ) {
    final strings = SearchStrings.of(context);

    if (data != null && item.isTask) {
      WorkspaceRecord? task;

      for (final record in data.tasks) {
        if (record.id == item.id) {
          task = record;

          break;
        }
      }

      if (task != null) {
        final project = data.projectName(task);

        final due = taskDeadlineLabel(
          context,
          task,
          relative: false,
        );

        final status = strings.status(task.status);

        return [
          project ?? strings.noProject,
          if (due != '—') strings.dueLabel(due),
          if (due == '—' && status.isNotEmpty) status,
        ].join('  ·  ');
      }
    }

    if (data != null && item.isProject) {
      final project = data.projectsById[item.id];

      if (project != null) {
        final count = data.tasks.where((task) {
          return !task.archived &&
              data.projectId(task) == item.id;
        }).length;

        final status = strings.status(
          project.status,
        );

        return [
          strings.taskCount(count),
          if (status.isNotEmpty) status,
        ].join('  ·  ');
      }
    }

    return item.preview.trim();
  }

  Widget _result(
    BuildContext context,
    SearchHit hit,
    int index,
    TaskWorkspaceData? data,
    SearchLayout layout,
  ) {
    final theme = Theme.of(context);

    final colors = WorkspaceColors.of(context);

    final selected = index == _controller.selected;

    final strings = SearchStrings.of(context);

    final metadata = _metadata(
      context,
      hit,
      data,
    );

    final icon = switch (hit.type) {
      'task' => Icons.check_box_outline_blank_rounded,
      'project' => Icons.folder_outlined,
      'note' => Icons.description_outlined,
      'project_decision' => Icons.account_tree_outlined,
      _ => Icons.search_rounded,
    };

    final anchor = _anchors.putIfAbsent(
      hit.identity,
      () => GlobalKey(),
    );

    final content = Material(
      key: WorkspaceSearchKeys.hit(hit),
      color: Colors.transparent,
      borderRadius: AppRadius.controlBorder,
      clipBehavior: Clip.antiAlias,
      child: InkWell(
        onTap: () => _choose(hit),
        onHover: (hovering) {
          if (hovering && widget.desktop) {
            _controller.select(index);
          }
        },
        hoverColor: colors.green.withValues(
          alpha: WorkspaceGeometry.hoverOpacity,
        ),
        child: ConstrainedBox(
          constraints: BoxConstraints(
            minHeight: widget.desktop
                ? AppSize.desktopControl
                : AppSize.minimumTouchTarget,
          ),
          child: Padding(
            padding: AppSpace.control,
            child: Row(
              children: [
                Icon(
                  icon,
                  size: AppSize.icon,
                  color: theme.colorScheme.onSurface,
                ),
                SizedBox(width: layout.gap),
                Expanded(
                  child: Column(
                    mainAxisSize: MainAxisSize.min,
                    crossAxisAlignment:
                        CrossAxisAlignment.start,
                    children: [
                      SearchHighlightedText(
                        text: hit.title.isEmpty
                            ? hit.preview
                            : hit.title,
                        query: _controller.query,
                      ),
                      if (metadata.isNotEmpty &&
                          metadata != hit.title) ...[
                        const SizedBox(
                          height: AppSpace.xxs,
                        ),
                        Text(
                          metadata,
                          maxLines: 2,
                          overflow: TextOverflow.ellipsis,
                          style: theme.textTheme.bodySmall
                              ?.copyWith(
                            color: theme.colorScheme
                                .onSurfaceVariant,
                          ),
                        ),
                      ],
                    ],
                  ),
                ),
                if (selected && layout.showShortcut) ...[
                  SizedBox(width: layout.gap),
                  _ShortcutBadge(
                    label: strings.enter,
                    enter: true,
                  ),
                ],
              ],
            ),
          ),
        ),
      ),
    );

    return KeyedSubtree(
      key: anchor,
      child: Semantics(
        selected: selected,
        button: true,
        child: selected
            ? SearchGlass(
                role: SearchGlassRole.selection,
                child: content,
              )
            : content,
      ),
    );
  }

  Widget _createAction(
    BuildContext context,
    SearchStrings strings,
  ) {
    final selected = _controller.createSelected;

    final content = Material(
      key: WorkspaceSearchKeys.create,
      color: Colors.transparent,
      borderRadius: AppRadius.controlBorder,
      clipBehavior: Clip.antiAlias,
      child: InkWell(
        onTap: _create,
        onHover: (hovering) {
          if (hovering && widget.desktop) {
            _controller.select(
              _controller.orderedHits.length,
            );
          }
        },
        child: ConstrainedBox(
          constraints: BoxConstraints(
            minHeight: widget.desktop
                ? AppSize.desktopControl
                : AppSize.minimumTouchTarget,
          ),
          child: Padding(
            padding: AppSpace.control,
            child: Row(
              children: [
                const Icon(
                  Icons.add_circle_outline_rounded,
                  size: AppSize.iconLarge,
                ),
                const SizedBox(width: AppSpace.sm),
                Expanded(
                  child: Text(
                    strings.createTask(
                      _controller.query,
                    ),
                    maxLines: 2,
                    overflow: TextOverflow.ellipsis,
                    style: Theme.of(context)
                        .textTheme
                        .bodyMedium,
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );

    return KeyedSubtree(
      key: _createAnchor,
      child: Semantics(
        selected: selected,
        button: true,
        child: selected
            ? SearchGlass(
                role: SearchGlassRole.selection,
                child: content,
              )
            : content,
      ),
    );
  }

  Widget _divider(BuildContext context) {
    final colors = WorkspaceColors.of(context);

    return Padding(
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpace.sm,
      ),
      child: Divider(
        color: colors.separator,
        height: AppSpace.xs,
        thickness: AppStroke.hairline,
      ),
    );
  }

  List<Widget> _results(
    BuildContext context,
    SearchStrings strings,
    TaskWorkspaceData? data,
    SearchLayout layout,
  ) {
    if (_controller.query.isEmpty) {
      return [
        _message(
          context,
          icon: Icons.search_rounded,
          title: strings.emptyTitle,
          description: strings.emptyDescription,
        ),
      ];
    }

    if (_controller.loading) {
      return [
        Padding(
          key: WorkspaceSearchKeys.loading,
          padding: AppSpace.panel,
          child: Center(
            child: CircularProgressIndicator(
              semanticsLabel: strings.searching,
            ),
          ),
        ),
      ];
    }

    final problem = _controller.problem;

    if (problem != null &&
        _controller.hits.isEmpty) {
      return [
        _message(
          context,
          icon: Icons.info_outline_rounded,
          title: _problemText(problem, strings),
          retry: problem == SearchProblem.failed ||
              problem == SearchProblem.unavailable,
        ),
      ];
    }

    final children = <Widget>[];

    var index = 0;

    if (_controller.hits.isEmpty) {
      children.add(
        _message(
          context,
          icon: Icons.search_off_rounded,
          title: strings.noResults,
          description: strings.noResultsDescription,
        ),
      );
    }

    for (final group in _controller.groups) {
      if (children.isNotEmpty) {
        children.add(
          _divider(context),
        );
      }

      children.add(
        _heading(
          context,
          title: strings.group(group.type),
          type: group.type,
          count: group.items.length,
        ),
      );

      for (final hit in group.items) {
        children.add(
          _result(
            context,
            hit,
            index,
            data,
            layout,
          ),
        );

        index++;
      }
    }

    if (_controller.hasMore) {
      children.add(
        Center(
          child: TextButton(
            key: WorkspaceSearchKeys.more,
            onPressed: _controller.loadingMore
                ? null
                : _controller.loadMore,
            child: Text(
              _controller.loadingMore
                  ? strings.searching
                  : problem == null
                      ? strings.showMore
                      : strings.retry,
            ),
          ),
        ),
      );
    }

    if (_controller.canCreate) {
      children.addAll([
        _divider(context),
        _heading(
          context,
          title: strings.action,
          type: 'action',
        ),
        _createAction(
          context,
          strings,
        ),
      ]);
    }

    return children;
  }

  Widget _handle(BuildContext context) {
    final theme = Theme.of(context);

    return Center(
      child: Container(
        key: WorkspaceSearchKeys.handle,
        width: AppSize.desktopControl,
        height: AppSpace.xxs,
        decoration: BoxDecoration(
          color: theme.colorScheme.onSurfaceVariant
              .withValues(
            alpha: WorkspaceGeometry.reflectionOpacity,
          ),
          borderRadius: BorderRadius.circular(
            AppRadius.pill,
          ),
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final strings = SearchStrings.of(context);

    final data = widget.workspace ??
        (widget.loadWorkspace
            ? ref.watch(taskWorkspaceProvider).asData?.value
            : null);

    return LayoutBuilder(
      builder: (context, constraints) {
        final layout = SearchLayout.resolve(
          context,
          constraints,
          desktop: widget.desktop,
        );

        if (layout.width <= 0 ||
            layout.maxHeight <= 0) {
          return const SizedBox.shrink();
        }

        final results = _results(
          context,
          strings,
          data,
          layout,
        );

        final input = _inputBar(
          context,
          strings,
          layout,
        );

        final header = [
          if (!widget.desktop) ...[
            _handle(context),
            SizedBox(height: layout.gap),
          ],
          input,
          SizedBox(height: layout.gap),
        ];

        final resultList = SingleChildScrollView(
          key: WorkspaceSearchKeys.results,
          controller: _scroll,
          keyboardDismissBehavior:
              ScrollViewKeyboardDismissBehavior.onDrag,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (layout.compact) ...header,
              ...results,
            ],
          ),
        );

        final body = layout.compact
            ? resultList
            : Column(
                mainAxisSize: MainAxisSize.min,
                crossAxisAlignment:
                    CrossAxisAlignment.stretch,
                children: [
                  ...header,
                  Flexible(
                    child: Scrollbar(
                      controller: _scroll,
                      thumbVisibility: widget.desktop &&
                          _controller.hasMore,
                      child: resultList,
                    ),
                  ),
                ],
              );

        return SizedBox(
          width: layout.width,
          child: ConstrainedBox(
            constraints: BoxConstraints(
              minHeight: layout.minimumHeight,
              maxHeight: layout.maxHeight,
            ),
            child: SearchGlass(
              key: WorkspaceSearchKeys.surface,
              role: SearchGlassRole.palette,
              mobile: !widget.desktop,
              padding: EdgeInsets.all(
                layout.inset,
              ),
              child: body,
            ),
          ),
        );
      },
    );
  }
}

class SearchHighlightedText extends StatelessWidget {
  const SearchHighlightedText({
    super.key,
    required this.text,
    required this.query,
  });

  final String text;

  final String query;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    final colors = WorkspaceColors.of(context);

    final style = theme.textTheme.bodyMedium?.copyWith(
      fontWeight: FontWeight.w500,
      color: theme.colorScheme.onSurface,
    );

    final terms = query
        .trim()
        .split(RegExp(r'\s+'))
        .where((term) => term.isNotEmpty)
        .toSet()
        .toList()
      ..sort(
        (a, b) => b.length.compareTo(a.length),
      );

    if (terms.isEmpty) {
      return Text(
        text,
        style: style,
        maxLines: 2,
        overflow: TextOverflow.ellipsis,
      );
    }

    final expression = RegExp(
      terms.map(RegExp.escape).join('|'),
      caseSensitive: false,
      unicode: true,
    );

    final spans = <InlineSpan>[];

    var cursor = 0;

    for (final match in expression.allMatches(text)) {
      if (match.start > cursor) {
        spans.add(
          TextSpan(
            text: text.substring(
              cursor,
              match.start,
            ),
          ),
        );
      }

      spans.add(
        TextSpan(
          text: text.substring(
            match.start,
            match.end,
          ),
          style: TextStyle(
            backgroundColor: colors.green.withValues(
              alpha: SearchGlassTokens.highlightAlpha,
            ),
            fontWeight: FontWeight.w600,
          ),
        ),
      );

      cursor = match.end;
    }

    if (cursor < text.length) {
      spans.add(
        TextSpan(
          text: text.substring(cursor),
        ),
      );
    }

    return Text.rich(
      TextSpan(
        style: style,
        children: spans,
      ),
      maxLines: 2,
      overflow: TextOverflow.ellipsis,
    );
  }
}

class _ShortcutBadge extends StatelessWidget {
  const _ShortcutBadge({
    required this.label,
    this.enter = false,
  });

  final String label;

  final bool enter;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    return SearchGlass(
      role: SearchGlassRole.shortcut,
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpace.xs,
        vertical: AppSpace.xxs,
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Text(
            label,
            style: theme.textTheme.labelSmall?.copyWith(
              color: theme.colorScheme.onSurfaceVariant,
              fontWeight: FontWeight.w500,
            ),
          ),
          if (enter) ...[
            const SizedBox(width: AppSpace.xxs),
            Icon(
              Icons.keyboard_return_rounded,
              size: AppSize.iconSmall,
              color: theme.colorScheme.onSurfaceVariant,
            ),
          ],
        ],
      ),
    );
  }
}
