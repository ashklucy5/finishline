import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/configuration/appearance_store.dart';
import '../../design_system/components/feedback.dart';
import '../../design_system/layout/adaptive_layout.dart';
import '../../design_system/layout/route_keyboard_viewport.dart';
import '../../design_system/motion/motion_policy.dart';
import '../../design_system/surfaces/ambient_backdrop.dart';
import '../../design_system/surfaces/glass_surface.dart';
import '../../design_system/tokens/geometry.dart';
import '../../design_system/tokens/motion.dart';
import '../../features/execution/application/focus_controller.dart';
import '../../features/execution/presentation/focus_screen.dart';
import '../../features/project_map/presentation/project_map_screen.dart';
import '../../features/runtime/runtime_controller.dart';
import '../../features/runtime/runtime_screen.dart';
import '../../features/settings/appearance_screen.dart';
import '../../features/today/presentation/today_screen.dart';
import '../../features/workspace/domain/workspace_record.dart';
import '../../features/workspace/presentation/workspace_screen.dart';
import '../navigation/workspace_navigation.dart';
import 'workspace_deck.dart';
import 'workspace_navigation_bar.dart';

class WorkspaceShell extends ConsumerStatefulWidget {
  const WorkspaceShell({super.key, required this.persistence});

  final AppearancePersistence persistence;

  @override
  ConsumerState<WorkspaceShell> createState() => _WorkspaceShellState();
}

class _WorkspaceShellState extends ConsumerState<WorkspaceShell>
    with SingleTickerProviderStateMixin {
  late final WorkspaceNavigation _navigation;

  late final AnimationController _pageFade;

  late final Animation<double> _pageOpacity;

  bool get _animateNavigation {
    final motion = MotionPolicy.of(context);

    final windows = Theme.of(context).platform == TargetPlatform.windows;

    // Windows navigation is immediate. Individual controls,
    // overlays and graph interactions retain their animations.
    return motion.transitions && !windows;
  }

  @override
  void initState() {
    super.initState();

    _navigation = WorkspaceNavigation()..addListener(_navigationChanged);

    _pageFade = AnimationController(
      vsync: this,
      duration: AppMotion.content,
      value: 1,
    );

    _pageOpacity = _pageFade.drive(CurveTween(curve: AppMotion.enter));
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();

    if (!_animateNavigation) {
      _pageFade.stop();
      _pageFade.value = 1;
    }
  }

  void _navigationChanged() {
    if (!mounted) {
      return;
    }

    setState(() {});

    if (_animateNavigation) {
      _pageFade.forward(from: 0);
    } else {
      _pageFade.stop();
      _pageFade.value = 1;
    }
  }

  @override
  void dispose() {
    _navigation.removeListener(_navigationChanged);
    _navigation.dispose();
    _pageFade.dispose();

    super.dispose();
  }

  void _goBack() {
    _navigation.goBack();
  }

  Map<ShortcutActivator, VoidCallback> get _shortcuts => {
    const SingleActivator(LogicalKeyboardKey.digit1, control: true): () =>
        _navigation.open(WorkspaceDestination.today),

    const SingleActivator(LogicalKeyboardKey.digit2, control: true): () =>
        _navigation.open(WorkspaceDestination.map),

    const SingleActivator(LogicalKeyboardKey.digit3, control: true): () =>
        _navigation.open(WorkspaceDestination.tasks),

    const SingleActivator(LogicalKeyboardKey.digit4, control: true): () =>
        _navigation.open(WorkspaceDestination.focus),

    const SingleActivator(LogicalKeyboardKey.keyK, control: true): () =>
        _navigation.open(WorkspaceDestination.search),

    const SingleActivator(LogicalKeyboardKey.comma, control: true): () =>
        _navigation.open(WorkspaceDestination.settings),

    const SingleActivator(LogicalKeyboardKey.arrowLeft, alt: true): _goBack,
  };

  @override
  Widget build(BuildContext context) {
    final ready = ref.watch(
      runtimeControllerProvider.select((state) => state.ready),
    );

    // Focus ownership and heartbeats must remain independent
    // of the currently visible destination.
    if (ready) {
      ref.listen(focusControllerProvider, (_, _) {});
    }

    final selected = _navigation.current;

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
            child: Scaffold(
              resizeToAvoidBottomInset: true,

              body: AmbientBackdrop(
                focused: selected == WorkspaceDestination.focus,

                child: AppSafeContent(
                  child: AppWorkspaceSurface(
                    child: AdaptiveLayout(
                      builder: (context, windowClass) {
                        final desktop = windowClass.supportsInspector;

                        return Column(
                          crossAxisAlignment: CrossAxisAlignment.stretch,

                          children: [
                            WorkspaceHeader(
                              desktop: desktop,
                              selected: selected,
                              onSelected: _navigation.open,
                            ),

                            if (desktop)
                              const Divider()
                            else
                              const Divider(height: AppStroke.hairline),

                            SizedBox(
                              height: desktop ? AppSpace.sm : AppSpace.xs,
                            ),

                            Expanded(
                              child: FadeTransition(
                                opacity: _pageOpacity,
                                child: _workspace(
                                  selected: selected,
                                  ready: ready,
                                ),
                              ),
                            ),

                            if (!desktop) ...[
                              const SizedBox(height: AppSpace.xs),

                              const Divider(height: AppStroke.hairline),

                              WorkspaceBottomNavigation(
                                selected: selected,
                                onSelected: _navigation.open,
                              ),
                            ],
                          ],
                        );
                      },
                    ),
                  ),
                ),
              ),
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
    if (!ready && selected != WorkspaceDestination.settings) {
      return const _RuntimeGate();
    }

    return WorkspaceDeck(
      key: ValueKey(ready),
      index: selected.index,
      itemCount: WorkspaceDestination.values.length,

      itemBuilder: (context, index) {
        final destination = WorkspaceDestination.values[index];

        return destination == WorkspaceDestination.settings
            ? AppearanceScreen(persistence: widget.persistence)
            : !ready
            ? const SizedBox.shrink()
            : _WorkspaceDestinationView(
                key: ValueKey('workspace-${destination.name}'),
                destination: destination,
                onFocus: () {
                  _navigation.open(WorkspaceDestination.focus);
                },
              );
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
          constraints: const BoxConstraints(maxWidth: AppSize.readingWidth),

          child: const SizedBox(width: double.infinity, child: RuntimeScreen()),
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
      WorkspaceDestination.today => const TodayScreen(),

      WorkspaceDestination.map => ProjectMapScreen(
        key: const ValueKey('project-map-workspace'),
        onFocus: onFocus,
      ),

      WorkspaceDestination.tasks => const WorkspaceScreen(
        initialKind: WorkspaceKind.task,
        tasksOnly: true,
      ),

      WorkspaceDestination.focus => const FocusScreen(
        key: ValueKey('focus-workspace'),
      ),

      WorkspaceDestination.search => _WorkspacePlaceholder(
        destination: destination,
        heading: 'Search',
        title: 'Search workspace',
        message:
            'Search is not connected to '
            'this screen yet.',
      ),

      WorkspaceDestination.settings => const SizedBox.shrink(),
    };
  }
}

class _WorkspacePlaceholder extends StatelessWidget {
  const _WorkspacePlaceholder({
    required this.destination,
    required this.heading,
    required this.title,
    required this.message,
  });

  final WorkspaceDestination destination;

  final String heading;

  final String title;

  final String message;

  @override
  Widget build(BuildContext context) {
    return SingleChildScrollView(
      key: PageStorageKey('workspace-scroll-${destination.name}'),

      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,

        children: [
          Text(heading, style: Theme.of(context).textTheme.headlineMedium),

          const SizedBox(height: AppSpace.md),

          GlassSurface(
            child: AppNotice(
              title: title,
              message: message,
              icon: destination.icon,
            ),
          ),
        ],
      ),
    );
  }
}
