import 'package:flutter/material.dart';

import '../theme/appearance.dart';
import '../tokens/motion.dart';

enum RenderQuality { standard, conservative }

@immutable
class MotionPolicy {
  const MotionPolicy({required this.transitions, required this.ambient});

  final bool transitions;
  final bool ambient;

  static MotionPolicy resolve({
    required AppearanceSettings settings,
    required bool systemReduced,
    bool visible = true,
    bool focused = false,
    bool foreground = true,
    RenderQuality quality = RenderQuality.standard,
  }) {
    final transitions =
        !systemReduced &&
        settings.motion == MotionPreference.system &&
        visible &&
        foreground;

    return MotionPolicy(
      transitions: transitions,
      ambient:
          transitions &&
          settings.ambientMotion &&
          !settings.reduceTransparency &&
          !focused &&
          quality == RenderQuality.standard,
    );
  }

  static MotionPolicy of(
    BuildContext context, {
    bool visible = true,
    bool focused = false,
    bool foreground = true,
    RenderQuality quality = RenderQuality.standard,
  }) {
    return resolve(
      settings: AppearanceScope.settingsOf(context),
      systemReduced: MediaQuery.maybeOf(context)?.disableAnimations ?? false,
      visible: visible && TickerMode.of(context),
      focused: focused,
      foreground: foreground,
      quality: quality,
    );
  }

  Duration duration(Duration nominal) {
    return transitions ? nominal : Duration.zero;
  }
}

class AppContentTransition extends StatelessWidget {
  const AppContentTransition({super.key, required this.child});

  final Widget child;

  @override
  Widget build(BuildContext context) {
    final policy = MotionPolicy.of(context);

    if (!policy.transitions) {
      return child;
    }

    return AnimatedSwitcher(
      duration: policy.duration(AppMotion.content),
      switchInCurve: AppMotion.enter,
      switchOutCurve: AppMotion.exit,
      transitionBuilder: (child, animation) {
        return FadeTransition(opacity: animation, child: child);
      },
      child: child,
    );
  }
}
