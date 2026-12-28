import 'dart:ui';

import 'package:flutter/material.dart';

import '../motion/keyboard_motion.dart';
import '../theme/appearance.dart';
import '../tokens/colors.dart';
import '../tokens/geometry.dart';
import '../tokens/glass.dart';

enum GlassRole { frame, surface, elevated }

class GlassSurface extends StatelessWidget {
  const GlassSurface({
    super.key,
    required this.child,
    this.role = GlassRole.surface,
    this.padding = AppSpace.content,
    this.blur = false,
  });

  final Widget child;

  final GlassRole role;

  final EdgeInsetsGeometry padding;

  final bool blur;

  @override
  Widget build(BuildContext context) {
    final colors = AppColors.of(context);

    final settings = AppearanceScope.settingsOf(context);

    final dark = Theme.of(context).brightness == Brightness.dark;

    final radius = role == GlassRole.frame ? AppRadius.frame : AppRadius.panel;

    final borderRadius = BorderRadius.circular(radius);

    final opacity = switch ((role, dark)) {
      (GlassRole.frame, true) => AppGlass.frameOpacity,

      (GlassRole.frame, false) => AppGlass.lightFrameOpacity,

      (GlassRole.surface, true) => AppGlass.surfaceOpacity,

      (GlassRole.surface, false) => AppGlass.lightSurfaceOpacity,

      (GlassRole.elevated, true) => AppGlass.panelOpacity,

      (GlassRole.elevated, false) => AppGlass.lightPanelOpacity,
    };

    final frame = role == GlassRole.frame;
    final base = frame
        ? colors.canvas
        : dark && role == GlassRole.surface
        ? colors.surface
        : colors.panel;

    final fill = settings.reduceTransparency
        ? base
        : base.withValues(alpha: opacity);

    Widget content = DecoratedBox(
      decoration: BoxDecoration(color: fill, borderRadius: borderRadius),

      child: Padding(padding: padding, child: child),
    );

    if (blur) {
      final sigma = role == GlassRole.elevated
          ? AppGlass.overlayBlur
          : AppGlass.softBlur;

      content = BackdropFilter(
        // Keep the child subtree mounted while changing
        // the rendering effect.
        enabled:
            !settings.reduceTransparency &&
            !KeyboardMotionHost.isMovingOf(context),

        filter: ImageFilter.blur(sigmaX: sigma, sigmaY: sigma),

        child: content,
      );
    }

    final shadow = Colors.black.withValues(
      alpha: dark ? AppGlass.darkShadowAlpha : AppGlass.shadowAlpha,
    );
    return DecoratedBox(
      decoration: BoxDecoration(
        borderRadius: borderRadius,
        boxShadow: frame || settings.reduceTransparency
            ? null
            : [
                BoxShadow(
                  color: shadow,
                  blurRadius: AppGlass.shadowBlur,
                  offset: const Offset(0, AppGlass.shadowDrop),
                ),
              ],
      ),
      child: ClipRRect(
        borderRadius: borderRadius,

        child: CustomPaint(
          foregroundPainter: _GlassRimPainter(
            colors: colors,
            role: role,
            radius: radius,
            dark: dark,
          ),

          child: content,
        ),
      ),
    );
  }
}

class _GlassRimPainter extends CustomPainter {
  const _GlassRimPainter({
    required this.colors,
    required this.role,
    required this.radius,
    required this.dark,
  });

  final AppColors colors;

  final GlassRole role;

  final double radius;

  final bool dark;

  @override
  void paint(Canvas canvas, Size size) {
    if (size.isEmpty) {
      return;
    }

    final rect = (Offset.zero & size).deflate(AppStroke.hairline / 2);

    if (rect.isEmpty) {
      return;
    }

    final frame = role == GlassRole.frame;

    final strength = frame ? AppGlass.controlOpacity : AppGlass.rimOpacity;

    final edge = dark ? colors.highlight : colors.blocked;

    final gradient = LinearGradient(
      begin: Alignment.topLeft,
      end: Alignment.bottomRight,

      colors: [
        edge.withValues(alpha: strength),

        colors.tint.withValues(alpha: AppGlass.rimOpacity),

        edge.withValues(alpha: strength * 0.48),

        edge.withValues(alpha: strength),
      ],

      stops: const [0, 0.34, 0.72, 1],
    );

    canvas.drawRRect(
      RRect.fromRectAndRadius(rect, Radius.circular(radius)),

      Paint()
        ..shader = gradient.createShader(rect)
        ..style = PaintingStyle.stroke
        ..strokeWidth = AppStroke.hairline,
    );
  }

  @override
  bool shouldRepaint(covariant _GlassRimPainter oldDelegate) {
    return colors != oldDelegate.colors ||
        role != oldDelegate.role ||
        radius != oldDelegate.radius ||
        dark != oldDelegate.dark;
  }
}
