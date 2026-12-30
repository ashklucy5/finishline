import 'package:flutter/material.dart';

import '../tokens/colors.dart';

enum MotionPreference {
  system,
  reduced,
  off,
}

@immutable
class AppearanceSettings {
  const AppearanceSettings({
    this.family = ThemeFamily.champagneGold,
    this.mode = ThemeMode.dark,
    this.motion = MotionPreference.system,
    this.ambientMotion = false,
    this.reduceTransparency = false,
    this.compactDensity = false,
    this.fontPercent = 100,
  }) : assert(
          fontPercent == 90 ||
              fontPercent == 100 ||
              fontPercent == 110 ||
              fontPercent == 125 ||
              fontPercent == 150,
        );

  static const List<int> supportedFontPercentages = [
    90,
    100,
    110,
    125,
    150,
  ];

  final ThemeFamily family;
  final ThemeMode mode;
  final MotionPreference motion;

  final bool ambientMotion;
  final bool reduceTransparency;
  final bool compactDensity;

  final int fontPercent;

  double get fontMultiplier => fontPercent / 100;

  bool get glassEnabled => !reduceTransparency;

  bool get motionEnabled => motion != MotionPreference.off;

  AppearanceSettings copyWith({
    ThemeFamily? family,
    ThemeMode? mode,
    MotionPreference? motion,
    bool? ambientMotion,
    bool? reduceTransparency,
    bool? compactDensity,
    int? fontPercent,
  }) {
    return AppearanceSettings(
      family: family ?? this.family,
      mode: mode ?? this.mode,
      motion: motion ?? this.motion,
      ambientMotion: ambientMotion ?? this.ambientMotion,
      reduceTransparency:
          reduceTransparency ?? this.reduceTransparency,
      compactDensity: compactDensity ?? this.compactDensity,
      fontPercent: fontPercent ?? this.fontPercent,
    );
  }

  @override
  bool operator ==(Object other) {
    return other is AppearanceSettings &&
        family == other.family &&
        mode == other.mode &&
        motion == other.motion &&
        ambientMotion == other.ambientMotion &&
        reduceTransparency == other.reduceTransparency &&
        compactDensity == other.compactDensity &&
        fontPercent == other.fontPercent;
  }

  @override
  int get hashCode => Object.hash(
        family,
        mode,
        motion,
        ambientMotion,
        reduceTransparency,
        compactDensity,
        fontPercent,
      );
}

class AppearanceController
    extends ValueNotifier<AppearanceSettings> {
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

  void setMotionEnabled(bool enabled) {
    if (enabled == value.motionEnabled) {
      return;
    }

    setMotion(
      enabled
          ? MotionPreference.system
          : MotionPreference.off,
    );
  }

  void setAmbientMotion(bool enabled) {
    value = value.copyWith(ambientMotion: enabled);
  }

  void setReducedTransparency(bool enabled) {
    value = value.copyWith(
      reduceTransparency: enabled,
    );
  }

  void setGlassEnabled(bool enabled) {
    setReducedTransparency(!enabled);
  }

  void setCompactDensity(bool enabled) {
    value = value.copyWith(
      compactDensity: enabled,
    );
  }

  void setFontPercent(int percent) {
    if (!AppearanceSettings.supportedFontPercentages
        .contains(percent)) {
      throw ArgumentError.value(
        percent,
        'percent',
        'Unsupported font percentage.',
      );
    }

    value = value.copyWith(fontPercent: percent);
  }

  void restoreDefaults() {
    value = const AppearanceSettings();
  }
}

class AppearanceScope
    extends InheritedNotifier<AppearanceController> {
  const AppearanceScope({
    super.key,
    required AppearanceController controller,
    required super.child,
  }) : super(notifier: controller);

  static AppearanceController? maybeOf(
    BuildContext context,
  ) {
    return context
        .dependOnInheritedWidgetOfExactType<AppearanceScope>()
        ?.notifier;
  }

  static AppearanceController of(BuildContext context) {
    final controller = maybeOf(context);

    if (controller == null) {
      throw FlutterError(
        'AppearanceScope was not found above this widget.',
      );
    }

    return controller;
  }

  static AppearanceSettings settingsOf(
    BuildContext context,
  ) {
    return maybeOf(context)?.value ??
        const AppearanceSettings();
  }
}

typedef AppearanceBuilder = Widget Function(
  BuildContext context,
  AppearanceSettings settings,
);

class AppearanceHost extends StatefulWidget {
  const AppearanceHost({
    super.key,
    required this.builder,
    this.initial = const AppearanceSettings(),
  });

  final AppearanceBuilder builder;
  final AppearanceSettings initial;

  @override
  State<AppearanceHost> createState() =>
      _AppearanceHostState();
}

class _AppearanceHostState extends State<AppearanceHost> {
  late final AppearanceController _controller;

  @override
  void initState() {
    super.initState();

    _controller = AppearanceController(
      initial: widget.initial,
    );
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
