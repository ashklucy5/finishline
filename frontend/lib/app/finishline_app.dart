import 'dart:async';
import 'dart:ui';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../core/configuration/appearance_store.dart';
import '../core/configuration/language_preferences.dart';
import '../core/configuration/time_zone_preferences.dart';
import '../core/diagnostics/frame_performance_host.dart';

import '../design_system/adaptive/adaptive_design_host.dart';
import '../design_system/motion/keyboard_motion.dart';
import '../design_system/motion/motion_policy.dart';
import '../design_system/motion/render_activity_host.dart';
import '../design_system/theme/app_theme.dart';
import '../design_system/theme/appearance.dart';
import '../design_system/tokens/motion.dart';

import '../features/execution/application/focus_controller.dart';
import '../features/runtime/runtime_controller.dart';
import '../l10n/generated/app_localizations.dart';

import 'shell/workspace_shell.dart';

final class FinishlineApp extends ConsumerStatefulWidget {
  const FinishlineApp({
    super.key,
    required this.appearanceStore,
    this.initialAppearance = const AppearanceLoad(),
    this.timeZoneController,
    this.languageController,
    this.autoConnect = true,
  });

  final AppearanceStore appearanceStore;

  final AppearanceLoad initialAppearance;

  final TimeZoneController? timeZoneController;

  final LanguageController? languageController;

  final bool autoConnect;

  @override
  ConsumerState<FinishlineApp> createState() {
    return _FinishlineAppState();
  }
}

final class _FinishlineAppState
    extends ConsumerState<FinishlineApp> {
  late final AppLifecycleListener _lifecycle;

  late final AppearanceController _appearance;

  late final AppearancePersistence _persistence;

  late final TimeZoneController _timeZones;

  late final LanguageController _languages;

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

    _timeZones = widget.timeZoneController ??
        TimeZoneController();

    _languages = widget.languageController ??
        LanguageController();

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

        unawaited(
          ref.read(runtimeControllerProvider.notifier).connect(),
        );
      });
    }
  }

  void _saveAppearance() {
    unawaited(
      _persistence.save(_appearance.value),
    );
  }

  void _refreshDeviceTimeZone() {
    if (!mounted || _pendingExit != null) {
      return;
    }

    unawaited(
      _timeZones.refreshDeviceZone(),
    );
  }

  Future<AppExitResponse> _requestExit() async {
    final existing = _pendingExit;

    if (existing != null) {
      return existing;
    }

    final controller = ref.read(
      runtimeControllerProvider.notifier,
    );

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

    await _languages.flush();

    return AppExitResponse.exit;
  }

  @override
  void dispose() {
    _lifecycle.dispose();

    _appearance.removeListener(_saveAppearance);

    _persistence.dispose();

    _appearance.dispose();

    _timeZones.dispose();

    _languages.dispose();

    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return LanguageScope(
      controller: _languages,
      child: TimeZoneScope(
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

              return ListenableBuilder(
                listenable: _languages,
                builder: (context, _) {
                  return MaterialApp(
                    onGenerateTitle: (context) {
                      return AppLocalizations.of(context).appName;
                    },
                    debugShowCheckedModeBanner: false,
                    locale: _languages.locale,
                    supportedLocales:
                        AppLocalizations.supportedLocales,
                    localizationsDelegates:
                        AppLocalizations.localizationsDelegates,
                    theme: AppTheme.light(settings.family),
                    darkTheme: AppTheme.dark(settings.family),
                    themeMode: settings.mode,
                    themeAnimationDuration: motion.duration(
                      AppMotion.content,
                    ),
                    themeAnimationCurve: AppMotion.standard,
                    builder: (context, child) {
                      return AdaptiveDesignHost(
                        child: RenderActivityHost(
                          child: FramePerformanceHost(
                            child: KeyboardMotionHost(
                              child: child ??
                                  const SizedBox.shrink(),
                            ),
                          ),
                        ),
                      );
                    },
                    home: WorkspaceShell(
                      persistence: _persistence,
                    ),
                  );
                },
              );
            },
          ),
        ),
      ),
    );
  }
}
