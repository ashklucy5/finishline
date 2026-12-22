import 'package:flutter/material.dart';

import '../tokens/colors.dart';

enum MotionPreference { system, reduced, off }

@immutable
class AppearanceSettings {
  const AppearanceSettings({
    this.family = ThemeFamily.champagneGold,
    this.mode = ThemeMode.dark,
    this.motion = MotionPreference.system,
    this.ambientMotion = false,
    this.reduceTransparency = false,
  });

  final ThemeFamily family;
  final ThemeMode mode;
  final MotionPreference motion;
  final bool ambientMotion;
  final bool reduceTransparency;

  AppearanceSettings copyWith({
    ThemeFamily? family,
    ThemeMode? mode,
    MotionPreference? motion,
    bool? ambientMotion,
    bool? reduceTransparency,
  }) {
    return AppearanceSettings(
      family: family ?? this.family,
      mode: mode ?? this.mode,
      motion: motion ?? this.motion,
      ambientMotion: ambientMotion ?? this.ambientMotion,
      reduceTransparency: reduceTransparency ?? this.reduceTransparency,
    );
  }

  @override
  bool operator ==(Object other) {
    return other is AppearanceSettings &&
        family == other.family &&
        mode == other.mode &&
        motion == other.motion &&
        ambientMotion == other.ambientMotion &&
        reduceTransparency == other.reduceTransparency;
  }

  @override
  int get hashCode =>
      Object.hash(family, mode, motion, ambientMotion, reduceTransparency);
}

class AppearanceController extends ValueNotifier<AppearanceSettings> {
  AppearanceController({
    AppearanceSettings initial = const AppearanceSettings(),
  }) : super(initial);

  void setFamily(ThemeFamily family) {
    value = value.copyWith(family: family);
  }

  void setMode(ThemeMode mode) {
    value = value.copyWith(mode: mode);
  }

  void setMotion(MotionPreference preference) {
    value = value.copyWith(motion: preference);
  }

  void setAmbientMotion(bool enabled) {
    value = value.copyWith(ambientMotion: enabled);
  }

  void setReducedTransparency(bool enabled) {
    value = value.copyWith(reduceTransparency: enabled);
  }
}

class AppearanceScope extends InheritedNotifier<AppearanceController> {
  const AppearanceScope({
    super.key,
    required AppearanceController controller,
    required super.child,
  }) : super(notifier: controller);

  static AppearanceController? maybeOf(BuildContext context) {
    return context
        .dependOnInheritedWidgetOfExactType<AppearanceScope>()
        ?.notifier;
  }

  static AppearanceController of(BuildContext context) {
    final controller = maybeOf(context);

    if (controller == null) {
      throw FlutterError('AppearanceScope was not found above this widget.');
    }

    return controller;
  }

  static AppearanceSettings settingsOf(BuildContext context) {
    return maybeOf(context)?.value ?? const AppearanceSettings();
  }
}

typedef AppearanceBuilder =
    Widget Function(BuildContext context, AppearanceSettings settings);

class AppearanceHost extends StatefulWidget {
  const AppearanceHost({
    super.key,
    required this.builder,
    this.initial = const AppearanceSettings(),
  });

  final AppearanceBuilder builder;
  final AppearanceSettings initial;

  @override
  State<AppearanceHost> createState() => _AppearanceHostState();
}

class _AppearanceHostState extends State<AppearanceHost> {
  late final AppearanceController _controller;

  @override
  void initState() {
    super.initState();

    _controller = AppearanceController(initial: widget.initial);
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return AppearanceScope(
      controller: _controller,
      child: Builder(
        builder: (context) {
          final settings = AppearanceScope.of(context).value;

          return widget.builder(context, settings);
        },
      ),
    );
  }
}
