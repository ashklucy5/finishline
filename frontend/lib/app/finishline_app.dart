import 'dart:async';
import 'dart:ui';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../core/configuration/appearance_store.dart';
import '../core/configuration/time_zone_preferences.dart';
import '../core/diagnostics/frame_performance_host.dart';
import '../design_system/motion/keyboard_motion.dart';
import '../design_system/motion/render_activity_host.dart';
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
    this.timeZoneController,
    this.autoConnect = true,
  });

  final AppearanceStore appearanceStore;
  final AppearanceLoad initialAppearance;

  /// When supplied, ownership transfers to the application.
  final TimeZoneController? timeZoneController;

  final bool autoConnect;

  @override
  ConsumerState<FinishlineApp> createState() => _FinishlineAppState();
}

final class _FinishlineAppState extends ConsumerState<FinishlineApp> {
  late final AppLifecycleListener _lifecycle;

  late final AppearanceController _appearance;

  late final AppearancePersistence _persistence;

  late final TimeZoneController _timeZones;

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

    // The fallback also allows tests and isolated design previews
    // to run without invoking native platform plugins.
    _timeZones = widget.timeZoneController ?? TimeZoneController();

    _appearance.addListener(_saveAppearance);

    _lifecycle = AppLifecycleListener(
      onExitRequested: _requestExit,
      onResume: _refreshDeviceTimeZone,
    );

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

  void _refreshDeviceTimeZone() {
    if (!mounted || _pendingExit != null) return;

    unawaited(_timeZones.refreshDeviceZone());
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
    await _timeZones.flush();

    return AppExitResponse.exit;
  }

  @override
  void dispose() {
    _lifecycle.dispose();

    _appearance.removeListener(_saveAppearance);

    _persistence.dispose();
    _appearance.dispose();
    _timeZones.dispose();

    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return TimeZoneScope(
      controller: _timeZones,
      child: AppearanceScope(
        controller: _appearance,
        child: ValueListenableBuilder<AppearanceSettings>(
          valueListenable: _appearance,
          builder: (context, settings, _) {
            final systemReduced =
                MediaQuery.maybeDisableAnimationsOf(context) ??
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
              builder: (context, child) {
                return RenderActivityHost(
                  child: FramePerformanceHost(
                    child: KeyboardMotionHost(
                      child: child ?? const SizedBox.shrink(),
                    ),
                  ),
                );
              },
              home: WorkspaceShell(persistence: _persistence),
            );
          },
        ),
      ),
    );
  }
}
