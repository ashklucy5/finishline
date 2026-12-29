import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/configuration/appearance_store.dart';
import '../../design_system/components/feedback.dart';
import '../../design_system/layout/route_keyboard_viewport.dart';
import '../../design_system/layout/workspace_width_guard.dart';
import '../../design_system/localization/localization_extension.dart';
import '../../design_system/motion/motion_policy.dart';
import '../../design_system/surfaces/ambient_backdrop.dart';
import '../../design_system/surfaces/glass_surface.dart';
import '../../design_system/tokens/geometry.dart';
import '../../design_system/tokens/workspace_geometry.dart';
import '../../features/execution/application/focus_controller.dart';
import '../../features/execution/presentation/focus_screen.dart';
import '../../features/planning/presentation/planning_screen.dart';
import '../../features/project_map/presentation/project_map_screen.dart';
import '../../features/runtime/runtime_controller.dart';
import '../../features/runtime/runtime_screen.dart';
import '../../features/settings/appearance_screen.dart';
import '../../features/today/presentation/overview_screen.dart';
import '../../features/workspace/domain/workspace_record.dart';
import '../../features/workspace/presentation/workspace_screen.dart';
import '../navigation/workspace_navigation.dart';
import 'workspace_deck.dart';
import 'workspace_navigation_bar.dart';

class WorkspaceShell extends ConsumerStatefulWidget {
  const WorkspaceShell({
    super.key,
    required this.persistence,
  });

  final AppearancePersistence persistence;

  @override
  ConsumerState<WorkspaceShell> createState() {
    return _WorkspaceShellState();
  }
}

class _WorkspaceShellState
    extends ConsumerState<WorkspaceShell>
    with SingleTickerProviderStateMixin {
  late final WorkspaceNavigation _navigation;

  late final AnimationController _pageController;

  late final Animation<double> _pageOpacity;

  late final Map<ShortcutActivator, VoidCallback>
      _shortcuts;

  late final Map<WorkspaceDestination, Widget>
      _destinations;

  late Widget _settings;

  bool _animateNavigation = false;

  @override
  void initState() {
    super.initState();

    _navigation = WorkspaceNavigation()
      ..addListener(_navigationChanged);

    _pageController = AnimationController(
      vsync: this,
      duration: WorkspaceMotion.mobilePage,
      value: 1,
    );

    _pageOpacity = _pageController.drive(
      CurveTween(
        curve: WorkspaceMotion.enter,
      ),
    );

    _settings = AppearanceScreen(
      persistence: widget.persistence,
    );

    _destinations = {
      for (final destination
          in WorkspaceDestination.values)
        if (destination !=
            WorkspaceDestination.settings)
          destination: _WorkspaceDestinationView(
            key: ValueKey(
              'workspace-${destination.name}',
            ),
            destination: destination,
            onFocus: _openFocus,
          ),
    };

    _shortcuts = {
      const SingleActivator(
        LogicalKeyboardKey.digit1,
        control: true,
      ): () => _open(WorkspaceDestination.today),

      const SingleActivator(
        LogicalKeyboardKey.digit2,
        control: true,
      ): () => _open(WorkspaceDestination.map),

      const SingleActivator(
        LogicalKeyboardKey.digit3,
        control: true,
      ): () => _open(WorkspaceDestination.tasks),

      const SingleActivator(
        LogicalKeyboardKey.digit4,
        control: true,
      ): () => _open(WorkspaceDestination.focus),

      const SingleActivator(
        LogicalKeyboardKey.digit5,
        control: true,
      ): () => _open(WorkspaceDestination.plan),

      const SingleActivator(
        LogicalKeyboardKey.keyK,
        control: true,
      ): () => _open(WorkspaceDestination.search),

      const SingleActivator(
        LogicalKeyboardKey.comma,
        control: true,
      ): () => _open(WorkspaceDestination.settings),

      const SingleActivator(
        LogicalKeyboardKey.arrowLeft,
        alt: true,
      ): _goBack,
    };
  }

  @override
  void didUpdateWidget(
    covariant WorkspaceShell oldWidget,
  ) {
    super.didUpdateWidget(oldWidget);

    if (oldWidget.persistence != widget.persistence) {
      _settings = AppearanceScreen(
        persistence: widget.persistence,
      );
    }
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();

    final motion = MotionPolicy.of(context);

    _animateNavigation =
        motion.transitions &&
        Theme.of(context).platform !=
            TargetPlatform.windows;

    if (!_animateNavigation) {
      _finishTransition();
    }
  }

  void _finishTransition() {
    if (_pageController.isAnimating) {
      _pageController.stop(canceled: false);
    }

    if (_pageController.value != 1) {
      _pageController.value = 1;
    }
  }

  void _navigationChanged() {
    if (!mounted) {
      return;
    }

    setState(() {});

    if (_animateNavigation) {
      _pageController.forward(from: 0);
    } else {
      _finishTransition();
    }
  }

  void _openFocus() {
    _open(WorkspaceDestination.focus);
  }

  void _open(WorkspaceDestination destination) {
    if (_navigation.current == destination) {
      return;
    }

    FocusManager.instance.primaryFocus?.unfocus();

    _navigation.open(destination);
  }

  void _goBack() {
    if (!_navigation.canGoBack) {
      return;
    }

    FocusManager.instance.primaryFocus?.unfocus();

    _navigation.goBack();
  }

  @override
  void dispose() {
    _navigation.removeListener(_navigationChanged);

    _navigation.dispose();

    _pageController.dispose();

    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final ready = ref.watch(
      runtimeControllerProvider.select(
        (state) => state.ready,
      ),
    );

    if (ready) {
      ref.listen(
        focusControllerProvider,
        (_, _) {},
      );
    }

    final selected = _navigation.current;

    final workspace = _workspace(
      selected: selected,
      ready: ready,
    );

    return PopScope<void>(
      canPop: !_navigation.canGoBack,
      onPopInvokedWithResult: (didPop, _) {
        if (!didPop && _navigation.canGoBack) {
          _goBack();
        }
      },
      child: CallbackShortcuts(
        bindings: _shortcuts,
        child: Focus(
          autofocus: true,
          child: RouteKeyboardViewport(
            child: Builder(
              builder: (context) {
                final keyboardVisible =
                    MediaQuery.viewInsetsOf(context)
                            .bottom >
                        0;

                return Scaffold(
                  resizeToAvoidBottomInset: true,
                  body: AmbientBackdrop(
                    focused: selected ==
                        WorkspaceDestination.focus,
                    child: SafeArea(
                      child: WorkspaceWidthGuard(
                        child: LayoutBuilder(
                          builder: (
                            context,
                            constraints,
                          ) {
                            final desktop =
                                constraints.maxWidth >=
                                    WorkspaceGeometry
                                        .minimumDesktopNavigationWidth;

                            final shortViewport =
                                constraints.maxHeight <
                                    WorkspaceGeometry
                                        .minimumWorkspaceHeight;

                            final showBottomNavigation =
                                !desktop &&
                                !keyboardVisible &&
                                !shortViewport;

                            return Column(
                              crossAxisAlignment:
                                  CrossAxisAlignment
                                      .stretch,
                              children: [
                                if (!shortViewport)
                                  WorkspaceHeader(
                                    desktop: desktop,
                                    selected: selected,
                                    onSelected: _open,
                                  ),

                                Expanded(
                                  key: const ValueKey(
                                    'workspace-content',
                                  ),
                                  child: Padding(
                                    padding: desktop
                                        ? WorkspaceGeometry
                                            .desktopContentPadding
                                        : WorkspaceGeometry
                                            .mobileContentPadding,
                                    child: FadeTransition(
                                      opacity: _pageOpacity,
                                      child: workspace,
                                    ),
                                  ),
                                ),

                                if (showBottomNavigation)
                                  WorkspaceBottomNavigation(
                                    selected: selected,
                                    onSelected: _open,
                                  ),
                              ],
                            );
                          },
                        ),
                      ),
                    ),
                  ),
                );
              },
            ),
          ),
        ),
      ),
    );
  }

  Widget _workspace({
    required WorkspaceDestination selected,
    required bool ready,
  }) {
    if (!ready &&
        selected != WorkspaceDestination.settings) {
      return const _RuntimeGate();
    }

    return WorkspaceDeck(
      key: ValueKey(ready),
      index: selected.index,
      itemCount: WorkspaceDestination.values.length,
      itemBuilder: (context, index) {
        final destination =
            WorkspaceDestination.values[index];

        if (destination ==
            WorkspaceDestination.settings) {
          return _settings;
        }

        if (!ready) {
          return const SizedBox.shrink();
        }

        return _destinations[destination]!;
      },
    );
  }
}

class _RuntimeGate extends StatelessWidget {
  const _RuntimeGate();

  @override
  Widget build(BuildContext context) {
    return SingleChildScrollView(
      key: const PageStorageKey('runtime-gate'),
      child: Align(
        alignment: Alignment.topCenter,
        child: ConstrainedBox(
          constraints: const BoxConstraints(
            maxWidth: AppSize.readingWidth,
          ),
          child: const SizedBox(
            width: double.infinity,
            child: RuntimeScreen(),
          ),
        ),
      ),
    );
  }
}

class _WorkspaceDestinationView extends StatelessWidget {
  const _WorkspaceDestinationView({
    super.key,
    required this.destination,
    required this.onFocus,
  });

  final WorkspaceDestination destination;

  final VoidCallback onFocus;

  @override
  Widget build(BuildContext context) {
    return switch (destination) {
      WorkspaceDestination.today => OverviewScreen(
          onFocus: onFocus,
        ),

      WorkspaceDestination.map => ProjectMapScreen(
          key: const ValueKey(
            'project-map-workspace',
          ),
          onFocus: onFocus,
        ),

      WorkspaceDestination.tasks =>
        const WorkspaceScreen(
          initialKind: WorkspaceKind.task,
          tasksOnly: true,
        ),

      WorkspaceDestination.plan =>
        const PlanningScreen(
          key: ValueKey('planning-workspace'),
          embedded: true,
        ),

      WorkspaceDestination.focus =>
        const FocusScreen(
          key: ValueKey('focus-workspace'),
        ),

      WorkspaceDestination.search =>
        const _WorkspaceSearchPlaceholder(),

      WorkspaceDestination.settings =>
        const SizedBox.shrink(),
    };
  }
}

class _WorkspaceSearchPlaceholder
    extends StatelessWidget {
  const _WorkspaceSearchPlaceholder();

  @override
  Widget build(BuildContext context) {
    final strings = context.l10n;

    return SingleChildScrollView(
      key: const PageStorageKey(
        'workspace-scroll-search',
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            strings.search,
            style: Theme.of(context)
                .textTheme
                .headlineMedium,
          ),
          const SizedBox(height: AppSpace.md),
          GlassSurface(
            child: AppNotice(
              title: strings.searchWorkspace,
              message: strings.searchUnavailable,
              icon: WorkspaceDestination.search.icon,
            ),
          ),
        ],
      ),
    );
  }
}
