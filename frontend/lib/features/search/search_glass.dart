import 'dart:ui' show ImageFilter;

import 'package:flutter/material.dart';

import '../../design_system/motion/keyboard_motion.dart';
import '../../design_system/theme/appearance.dart';
import '../../design_system/tokens/geometry.dart';
import '../../design_system/tokens/glass.dart';
import '../../design_system/tokens/workspace_colors.dart';
import '../../design_system/tokens/workspace_geometry.dart';

enum SearchGlassRole {
  palette,
  input,
  shortcut,
  selection,
}

abstract final class SearchGlassTokens {
  static const double darkPaletteAlpha = .59;

  static const double darkPaletteSecondaryAlpha = .43;

  static const double lightPaletteAlpha = .68;

  static const double lightPaletteSecondaryAlpha = .49;

  static const double darkInputAlpha = .085;

  static const double lightInputAlpha = .48;

  static const double darkInputSecondaryAlpha = .035;

  static const double lightInputSecondaryAlpha = .23;

  static const double darkReflection = .105;

  static const double lightReflection = .36;

  static const double darkEdge = .44;

  static const double lightEdge = .92;

  static const double darkShadow = .38;

  static const double lightShadow = .13;

  static const double darkSelected = .145;

  static const double lightSelected = .105;

  static const double highlightAlpha = .23;

  static const double blurMultiplier = 1.25;

  static const double shadowMultiplier = 2.5;

  static const double secondaryShadowMultiplier = .65;

  static const double darkBarrier = .14;

  static const double lightBarrier = .075;

  static const double darkSurfaceLift = .045;

  static const double reflectionRadius = 1.15;

  static const double secondaryReflectionRadius = .76;

  static const double secondaryReflectionAlpha = .58;

  static const Alignment reflectionCenter = Alignment(
    -.88,
    -1.06,
  );

  static const Alignment secondaryReflectionCenter =
      Alignment(
    .94,
    1.12,
  );

  static double barrierOpacity(BuildContext context) {
    return Theme.of(context).brightness == Brightness.dark
        ? darkBarrier
        : lightBarrier;
  }
}

@immutable
class SearchGlassStyle {
  const SearchGlassStyle({
    required this.primary,
    required this.secondary,
    required this.reflection,
    required this.edge,
    required this.shadow,
    required this.blur,
    required this.reduced,
  });

  final Color primary;

  final Color secondary;

  final Color reflection;

  final Color edge;

  final Color shadow;

  final double blur;

  final bool reduced;

  static SearchGlassStyle resolve(
    BuildContext context,
    SearchGlassRole role,
  ) {
    final theme = Theme.of(context);

    final dark = theme.brightness == Brightness.dark;

    final colors = WorkspaceColors.of(context);

    final reduced = AppearanceScope.settingsOf(
      context,
    ).reduceTransparency;

    final surface = theme.colorScheme.surface;

    final base = dark
        ? Color.alphaBlend(
            Colors.white.withValues(
              alpha: SearchGlassTokens.darkSurfaceLift,
            ),
            surface,
          )
        : surface;

    if (reduced) {
      final solid = switch (role) {
        SearchGlassRole.palette => surface,
        SearchGlassRole.input => colors.navigation,
        SearchGlassRole.shortcut =>
          colors.navigationSelected,
        SearchGlassRole.selection => colors.greenSoft,
      };

      return SearchGlassStyle(
        primary: solid,
        secondary: solid,
        reflection: Colors.transparent,
        edge: colors.navigationEdge,
        shadow: Colors.transparent,
        blur: 0,
        reduced: true,
      );
    }

    final highlight = Colors.white.withValues(
      alpha: dark
          ? SearchGlassTokens.darkEdge
          : SearchGlassTokens.lightEdge,
    );

    final reflection = Colors.white.withValues(
      alpha: dark
          ? SearchGlassTokens.darkReflection
          : SearchGlassTokens.lightReflection,
    );

    final shadow = Colors.black.withValues(
      alpha: dark
          ? SearchGlassTokens.darkShadow
          : SearchGlassTokens.lightShadow,
    );

    return switch (role) {
      SearchGlassRole.palette => SearchGlassStyle(
          primary: base.withValues(
            alpha: dark
                ? SearchGlassTokens.darkPaletteAlpha
                : SearchGlassTokens.lightPaletteAlpha,
          ),
          secondary: base.withValues(
            alpha: dark
                ? SearchGlassTokens
                    .darkPaletteSecondaryAlpha
                : SearchGlassTokens
                    .lightPaletteSecondaryAlpha,
          ),
          reflection: reflection,
          edge: highlight,
          shadow: shadow,
          blur: AppGlass.overlayBlur *
              SearchGlassTokens.blurMultiplier,
          reduced: false,
        ),
      SearchGlassRole.input => SearchGlassStyle(
          primary: Colors.white.withValues(
            alpha: dark
                ? SearchGlassTokens.darkInputAlpha
                : SearchGlassTokens.lightInputAlpha,
          ),
          secondary: Colors.white.withValues(
            alpha: dark
                ? SearchGlassTokens.darkInputSecondaryAlpha
                : SearchGlassTokens.lightInputSecondaryAlpha,
          ),
          reflection: reflection.withValues(
            alpha: reflection.a *
                SearchGlassTokens.secondaryReflectionAlpha,
          ),
          edge: highlight.withValues(
            alpha: highlight.a *
                SearchGlassTokens.secondaryReflectionAlpha,
          ),
          shadow: shadow.withValues(
            alpha: shadow.a * AppGlass.glassEdge,
          ),
          blur: 0,
          reduced: false,
        ),
      SearchGlassRole.shortcut => SearchGlassStyle(
          primary: Colors.white.withValues(
            alpha: dark
                ? SearchGlassTokens.darkInputAlpha
                : SearchGlassTokens.lightInputAlpha,
          ),
          secondary: Colors.white.withValues(
            alpha: dark
                ? SearchGlassTokens.darkInputSecondaryAlpha
                : SearchGlassTokens.lightInputSecondaryAlpha,
          ),
          reflection: Colors.transparent,
          edge: highlight.withValues(
            alpha: highlight.a * AppGlass.glassEdge,
          ),
          shadow: Colors.transparent,
          blur: 0,
          reduced: false,
        ),
      SearchGlassRole.selection => SearchGlassStyle(
          primary: colors.green.withValues(
            alpha: dark
                ? SearchGlassTokens.darkSelected
                : SearchGlassTokens.lightSelected,
          ),
          secondary: colors.green.withValues(
            alpha: AppGlass.selectedTintOpacity,
          ),
          reflection: Colors.white.withValues(
            alpha: AppGlass.ambientStrength,
          ),
          edge: colors.green.withValues(
            alpha: WorkspaceGeometry.selectedEdgeOpacity,
          ),
          shadow: Colors.transparent,
          blur: 0,
          reduced: false,
        ),
    };
  }
}

class SearchGlass extends StatelessWidget {
  const SearchGlass({
    super.key,
    required this.child,
    this.role = SearchGlassRole.palette,
    this.padding = EdgeInsets.zero,
    this.mobile = false,
  });

  final Widget child;

  final SearchGlassRole role;

  final EdgeInsetsGeometry padding;

  final bool mobile;

  BorderRadius get _radius {
    return switch (role) {
      SearchGlassRole.palette => mobile
          ? BorderRadius.vertical(
              top: Radius.circular(
                WorkspaceGeometry.navigationRadius,
              ),
            )
          : WorkspaceGeometry.islandBorder,
      SearchGlassRole.input =>
        BorderRadius.circular(AppRadius.pill),
      SearchGlassRole.shortcut =>
        BorderRadius.circular(AppRadius.small),
      SearchGlassRole.selection =>
        AppRadius.controlBorder,
    };
  }

  @override
  Widget build(BuildContext context) {
    final style = SearchGlassStyle.resolve(
      context,
      role,
    );

    final radius = _radius;

    final dark =
        Theme.of(context).brightness == Brightness.dark;

    final palette = role == SearchGlassRole.palette;

    final input = role == SearchGlassRole.input;

    final moving = KeyboardMotionHost.isMovingOf(
      context,
    );

    Widget content = DecoratedBox(
      decoration: BoxDecoration(
        borderRadius: radius,
        gradient: LinearGradient(
          begin: Alignment.topLeft,
          end: Alignment.bottomRight,
          colors: [
            style.primary,
            style.secondary,
            style.primary,
          ],
          stops: const [
            0,
            .58,
            1,
          ],
        ),
      ),
      child: CustomPaint(
        painter: _SearchReflectionPainter(
          reflection: style.reflection,
          palette: palette,
          reduced: style.reduced,
        ),
        child: Padding(
          padding: padding,
          child: child,
        ),
      ),
    );

    if (palette) {
      content = BackdropFilter(
        enabled: !style.reduced && !moving,
        filter: ImageFilter.blur(
          sigmaX: style.blur,
          sigmaY: style.blur,
        ),
        child: content,
      );
    }

    final shadows = style.reduced || (!palette && !input)
        ? null
        : [
            BoxShadow(
              color: style.shadow,
              blurRadius: AppGlass.shadowBlur *
                  (palette
                      ? SearchGlassTokens.shadowMultiplier
                      : SearchGlassTokens
                          .secondaryShadowMultiplier),
              offset: Offset(
                0,
                palette
                    ? AppSpace.sm
                    : AppGlass.shadowDrop,
              ),
            ),
            if (palette)
              BoxShadow(
                color: Colors.black.withValues(
                  alpha: dark
                      ? AppGlass.darkShadowAlpha
                      : AppGlass.shadowAlpha,
                ),
                blurRadius: AppGlass.shadowBlur,
                offset: const Offset(
                  0,
                  AppSpace.xxs,
                ),
              ),
          ];

    return DecoratedBox(
      decoration: BoxDecoration(
        borderRadius: radius,
        boxShadow: shadows,
      ),
      child: ClipRRect(
        borderRadius: radius,
        child: CustomPaint(
          foregroundPainter: _SearchRimPainter(
            radius: radius,
            edge: style.edge,
            dark: dark,
            palette: palette,
            reduced: style.reduced,
          ),
          child: content,
        ),
      ),
    );
  }
}

class _SearchReflectionPainter extends CustomPainter {
  const _SearchReflectionPainter({
    required this.reflection,
    required this.palette,
    required this.reduced,
  });

  final Color reflection;

  final bool palette;

  final bool reduced;

  @override
  void paint(Canvas canvas, Size size) {
    if (size.isEmpty ||
        reduced ||
        reflection.a == 0) {
      return;
    }

    final bounds = Offset.zero & size;

    final upper = RadialGradient(
      center: SearchGlassTokens.reflectionCenter,
      radius: SearchGlassTokens.reflectionRadius,
      colors: [
        reflection,
        Colors.transparent,
      ],
    );

    canvas.drawRect(
      bounds,
      Paint()
        ..shader = upper.createShader(bounds),
    );

    if (!palette) {
      return;
    }

    final lower = RadialGradient(
      center:
          SearchGlassTokens.secondaryReflectionCenter,
      radius:
          SearchGlassTokens.secondaryReflectionRadius,
      colors: [
        reflection.withValues(
          alpha: reflection.a *
              SearchGlassTokens.secondaryReflectionAlpha,
        ),
        Colors.transparent,
      ],
    );

    canvas.drawRect(
      bounds,
      Paint()
        ..shader = lower.createShader(bounds),
    );
  }

  @override
  bool shouldRepaint(
    covariant _SearchReflectionPainter oldDelegate,
  ) {
    return oldDelegate.reflection != reflection ||
        oldDelegate.palette != palette ||
        oldDelegate.reduced != reduced;
  }
}

class _SearchRimPainter extends CustomPainter {
  const _SearchRimPainter({
    required this.radius,
    required this.edge,
    required this.dark,
    required this.palette,
    required this.reduced,
  });

  final BorderRadius radius;

  final Color edge;

  final bool dark;

  final bool palette;

  final bool reduced;

  @override
  void paint(Canvas canvas, Size size) {
    if (size.isEmpty) {
      return;
    }

    final bounds = Offset.zero & size;

    final stroke = palette
        ? AppStroke.normal
        : AppStroke.hairline;

    final shape = radius
        .toRRect(bounds)
        .deflate(stroke / 2);

    if (shape.width <= 0 || shape.height <= 0) {
      return;
    }

    final contrast = dark
        ? Colors.white
        : Colors.black;

    final gradient = LinearGradient(
      begin: Alignment.topLeft,
      end: Alignment.bottomRight,
      colors: [
        edge,
        contrast.withValues(
          alpha: WorkspaceGeometry.accentOpacity,
        ),
        contrast.withValues(
          alpha: WorkspaceGeometry.inactiveEdgeOpacity,
        ),
        edge.withValues(
          alpha: edge.a * AppGlass.controlFill,
        ),
      ],
      stops: const [
        0,
        .34,
        .74,
        1,
      ],
    );

    final paint = Paint()
      ..style = PaintingStyle.stroke
      ..strokeWidth = stroke
      ..isAntiAlias = true;

    if (reduced) {
      paint.color = edge;
    } else {
      paint.shader = gradient.createShader(bounds);
    }

    canvas.drawRRect(shape, paint);

    if (reduced || !palette) {
      return;
    }

    final inner = shape.deflate(
      AppGlass.edgeInset,
    );

    if (inner.width <= 0 || inner.height <= 0) {
      return;
    }

    final reflection = LinearGradient(
      begin: Alignment.topCenter,
      end: Alignment.bottomCenter,
      colors: [
        edge.withValues(
          alpha: edge.a * AppGlass.reflectionOpacity,
        ),
        Colors.transparent,
        Colors.transparent,
        edge.withValues(
          alpha: edge.a * AppGlass.rimOpacity,
        ),
      ],
      stops: const [
        0,
        .19,
        .81,
        1,
      ],
    );

    canvas.drawRRect(
      inner,
      Paint()
        ..style = PaintingStyle.stroke
        ..strokeWidth = AppStroke.hairline
        ..isAntiAlias = true
        ..shader = reflection.createShader(bounds),
    );
  }

  @override
  bool shouldRepaint(
    covariant _SearchRimPainter oldDelegate,
  ) {
    return oldDelegate.radius != radius ||
        oldDelegate.edge != edge ||
        oldDelegate.dark != dark ||
        oldDelegate.palette != palette ||
        oldDelegate.reduced != reduced;
  }
}
