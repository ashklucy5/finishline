import 'dart:ui' show ImageFilter;

import 'package:flutter/material.dart';

import '../motion/keyboard_motion.dart';
import '../theme/appearance.dart';
import '../tokens/geometry.dart';
import '../tokens/glass.dart';
import '../tokens/workspace_colors.dart';
import '../tokens/workspace_geometry.dart';

class NavigationIsland extends StatelessWidget {
  const NavigationIsland({super.key, required this.child});

  final Widget child;

  @override
  Widget build(BuildContext context) {
    final palette = WorkspaceColors.of(context);

    final settings = AppearanceScope.settingsOf(context);

    final reduced = settings.reduceTransparency;

    final moving = KeyboardMotionHost.isMovingOf(context);

    final radius = WorkspaceGeometry.islandBorder;

    return DecoratedBox(
      decoration: BoxDecoration(
        borderRadius: radius,
        boxShadow: reduced
            ? null
            : [
                BoxShadow(
                  color: palette.navigationShadow,
                  blurRadius: WorkspaceGeometry.navigationShadowBlur,
                  offset: const Offset(
                    0,
                    WorkspaceGeometry.navigationShadowDrop,
                  ),
                ),
              ],
      ),
      child: ClipRRect(
        borderRadius: radius,
        child: BackdropFilter(
          enabled: !reduced && !moving,
          filter: ImageFilter.blur(
            sigmaX: AppGlass.softBlur,
            sigmaY: AppGlass.softBlur,
          ),
          child: DecoratedBox(
            decoration: BoxDecoration(
              color: reduced
                  ? palette.navigation
                  : palette.navigation.withValues(
                      alpha: WorkspaceGeometry.glassOpacity,
                    ),
              borderRadius: radius,
              border: Border.all(
                color: palette.navigationEdge,
                width: AppStroke.hairline,
              ),
              gradient: reduced
                  ? null
                  : LinearGradient(
                      begin: Alignment.topCenter,
                      end: Alignment.bottomCenter,
                      colors: [
                        palette.reflection.withValues(
                          alpha: WorkspaceGeometry.inactiveEdgeOpacity,
                        ),
                        Colors.transparent,
                        Colors.transparent,
                        palette.reflection.withValues(
                          alpha: WorkspaceGeometry.inactiveEdgeOpacity,
                        ),
                      ],
                      stops: const [0, 0.28, 0.80, 1],
                    ),
            ),
            child: Padding(
              padding: const EdgeInsets.all(WorkspaceGeometry.islandPadding),
              child: child,
            ),
          ),
        ),
      ),
    );
  }
}
