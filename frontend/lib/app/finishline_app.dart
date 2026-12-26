import 'dart:async';
import 'dart:ui';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../core/configuration/appearance_store.dart';
import '../design_system/motion/motion_policy.dart';
import '../design_system/theme/app_theme.dart';
import '../design_system/theme/appearance.dart';
import '../design_system/tokens/motion.dart';
import '../features/execution/application/focus_controller.dart';
import '../features/runtime/runtime_controller.dart';
import 'shell/workspace_shell.dart';

final class FinishlineApp extends ConsumerStatefulWidget {
  const FinishlineApp({
    super.key,
    required this.appearanceStore,
    this.initialAppearance = const AppearanceLoad(),
    this.autoConnect = true,
  });

  final AppearanceStore appearanceStore;
  final AppearanceLoad initialAppearance;
  final bool autoConnect;

  @override
  ConsumerState<FinishlineApp> createState() => _FinishlineAppState();
}

final class _FinishlineAppState extends ConsumerState<FinishlineApp> {
  late final AppLifecycleListener _lifecycle;

  late final AppearanceController _appearance;

  late final AppearancePersistence _persistence;

  Future<AppExitResponse>? _pendingExit;

  @override
  void initState() {
    super.initState();

    _appearance = AppearanceController(
      initial: widget.initialAppearance.settings,
    );

    _persistence = AppearancePersistence(
      store: widget.appearanceStore,
      initialReadFailed: widget.initialAppearance.failed,
    );

    _appearance.addListener(_saveAppearance);

    _lifecycle = AppLifecycleListener(onExitRequested: _requestExit);

    if (widget.autoConnect) {
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (!mounted || _pendingExit != null) {
          return;
        }

        unawaited(ref.read(runtimeControllerProvider.notifier).connect());
      });
    }
  }

  void _saveAppearance() {
    unawaited(_persistence.save(_appearance.value));
  }

  Future<AppExitResponse> _requestExit() async {
    final existing = _pendingExit;

    if (existing != null) {
      return existing;
    }

    final controller = ref.read(runtimeControllerProvider.notifier);

    final exit = _closeApplication(controller);

    _pendingExit = exit;

    try {
      return await exit;
    } finally {
      _pendingExit = null;
    }
  }

  Future<AppExitResponse> _closeApplication(
    RuntimeController controller,
  ) async {
    final runtime = ref.read(runtimeControllerProvider);

    if (runtime.ready) {
      final focus = ref.read(focusControllerProvider);

      final released = await focus.interruptForShutdown();

      if (!released) {
        return AppExitResponse.cancel;
      }
    }

    if (!mounted) {
      return AppExitResponse.cancel;
    }

    final closed = await controller.disconnect();

    if (!closed) {
      return AppExitResponse.cancel;
    }

    await _persistence.flush();

    return AppExitResponse.exit;
  }

  @override
  void dispose() {
    _lifecycle.dispose();

    _appearance.removeListener(_saveAppearance);

    _persistence.dispose();
    _appearance.dispose();

    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return AppearanceScope(
      controller: _appearance,
      child: ValueListenableBuilder<AppearanceSettings>(
        valueListenable: _appearance,
        builder: (context, settings, _) {
          final systemReduced =
              MediaQuery.maybeOf(context)?.disableAnimations ??
              WidgetsBinding
                  .instance
                  .platformDispatcher
                  .accessibilityFeatures
                  .disableAnimations;

          final motion = MotionPolicy.resolve(
            settings: settings,
            systemReduced: systemReduced,
          );

          return MaterialApp(
            title: 'FINISHLINE',
            debugShowCheckedModeBanner: false,

            theme: AppTheme.light(settings.family),

            darkTheme: AppTheme.dark(settings.family),

            themeMode: settings.mode,

            themeAnimationDuration: motion.duration(AppMotion.content),

            themeAnimationCurve: AppMotion.standard,

            home: WorkspaceShell(persistence: _persistence),
          );
        },
      ),
    );
  }
}
