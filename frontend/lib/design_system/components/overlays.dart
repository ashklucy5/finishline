import 'package:flutter/material.dart';

import '../motion/motion_policy.dart';
import '../surfaces/glass_surface.dart';
import '../tokens/colors.dart';
import '../tokens/geometry.dart';
import '../tokens/glass.dart';
import '../tokens/motion.dart';

abstract final class AppOverlays {
  static Future<T?> dialog<T>({
    required BuildContext context,
    required Widget child,
    bool dismissible = true,
  }) {
    final policy = MotionPolicy.of(context);

    final colors = AppColors.of(context);

    return showGeneralDialog<T>(
      context: context,
      barrierDismissible: dismissible,
      barrierLabel: MaterialLocalizations.of(context).modalBarrierDismissLabel,
      barrierColor: colors.canvas.withValues(alpha: AppGlass.scrimOpacity),
      transitionDuration: policy.duration(AppMotion.overlay),
      pageBuilder: (context, _, _) {
        return SafeArea(
          child: Dialog(
            backgroundColor: Colors.transparent,
            elevation: 0,
            insetPadding: AppSpace.panel,
            insetAnimationDuration: Duration.zero,
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: AppSize.dialogWidth),
              child: GlassSurface(
                role: GlassRole.elevated,
                blur: true,
                child: SingleChildScrollView(
                  keyboardDismissBehavior:
                      ScrollViewKeyboardDismissBehavior.onDrag,
                  child: child,
                ),
              ),
            ),
          ),
        );
      },
      transitionBuilder: (context, animation, secondaryAnimation, content) {
        if (!policy.transitions) {
          return content;
        }

        return FadeTransition(opacity: animation, child: content);
      },
    );
  }

  static Future<T?> sheet<T>({
    required BuildContext context,
    required Widget child,
    bool dismissible = true,
  }) {
    final policy = MotionPolicy.of(context);

    final colors = AppColors.of(context);

    return showModalBottomSheet<T>(
      context: context,
      isScrollControlled: true,
      useSafeArea: true,
      isDismissible: dismissible,
      enableDrag: dismissible,
      backgroundColor: Colors.transparent,
      barrierColor: colors.canvas.withValues(alpha: AppGlass.scrimOpacity),
      sheetAnimationStyle: AnimationStyle(
        duration: policy.duration(AppMotion.overlay),
        reverseDuration: policy.duration(AppMotion.control),
      ),
      builder: (context) {
        return Padding(
          padding: EdgeInsets.only(
            bottom: MediaQuery.viewInsetsOf(context).bottom,
          ),
          child: SafeArea(
            top: false,
            child: GlassSurface(
              role: GlassRole.elevated,
              blur: true,
              child: SingleChildScrollView(
                keyboardDismissBehavior:
                    ScrollViewKeyboardDismissBehavior.onDrag,
                child: child,
              ),
            ),
          ),
        );
      },
    );
  }
}
