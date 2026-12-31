import 'package:flutter/material.dart';

import '../adaptive/adaptive_design.dart';

@immutable
class MapPalette {
  const MapPalette({
    required this.canvas,
    required this.surface,
    required this.surfaceHighlight,
    required this.surfaceShadow,
    required this.edge,
    required this.text,
    required this.muted,
    required this.connection,
    required this.nodeCenter,
    required this.nodeEdge,
    required this.nodeHighlight,
    required this.selected,
    required this.completed,
    required this.downstream,
    required this.warning,
    required this.shadow,
  });

  final Color canvas;
  final Color surface;
  final Color surfaceHighlight;
  final Color surfaceShadow;
  final Color edge;

  final Color text;
  final Color muted;

  final Color connection;

  final Color nodeCenter;
  final Color nodeEdge;
  final Color nodeHighlight;

  final Color selected;
  final Color completed;
  final Color downstream;
  final Color warning;

  final Color shadow;

  static const light = MapPalette(
    canvas: Color(0xFFFEFEFF),
    surface: Color(0xFFF9FAFC),
    surfaceHighlight: Color(0xFFFFFFFF),
    surfaceShadow: Color(0xFFE7E9ED),
    edge: Color(0xFFC8CDD3),
    text: Color(0xFF202226),
    muted: Color(0xFF646970),
    connection: Color(0xFF9AA1AA),
    nodeCenter: Color(0xFFFDFDFE),
    nodeEdge: Color(0xFF989CA2),
    nodeHighlight: Color(0xFFFFFFFF),
    selected: Color(0xFF49752D),
    completed: Color(0xFF35AA87),
    downstream: Color(0xFFD98360),
    warning: Color(0xFFC79232),
    shadow: Color(0x240C1725),
  );

  static const dark = MapPalette(
    canvas: Color(0xFF101114),
    surface: Color(0xFF22242A),
    surfaceHighlight: Color(0xFF44474F),
    surfaceShadow: Color(0xFF15161A),
    edge: Color(0xFF686B74),
    text: Color(0xFFF5F6F8),
    muted: Color(0xFFB9BDC5),
    connection: Color(0xFF848995),
    nodeCenter: Color(0xFF22242A),
    nodeEdge: Color(0xFFB5B9C2),
    nodeHighlight: Color(0xFFF7FAFF),
    selected: Color(0xFFAFE581),
    completed: Color(0xFF91E8C9),
    downstream: Color(0xFFFFB79D),
    warning: Color(0xFFF1CC80),
    shadow: Color(0x75000000),
  );

  static MapPalette of(BuildContext context) {
    final theme = Theme.of(context);

    return resolve(
      theme.brightness == Brightness.dark,
      theme.colorScheme.primary,
    );
  }

  static MapPalette resolve(bool isDark, Color? accent) {
    final base = isDark ? dark : light;

    if (accent == null || accent == base.selected) {
      return base;
    }

    return MapPalette(
      canvas: base.canvas,
      surface: base.surface,
      surfaceHighlight: base.surfaceHighlight,
      surfaceShadow: base.surfaceShadow,
      edge: base.edge,
      text: base.text,
      muted: base.muted,
      connection: base.connection,
      nodeCenter: base.nodeCenter,
      nodeEdge: base.nodeEdge,
      nodeHighlight: base.nodeHighlight,
      selected: accent,

      // Completion is a semantic state.
      // The selected appearance family must never recolor it.
      completed: base.completed,

      downstream: base.downstream,
      warning: base.warning,
      shadow: base.shadow,
    );
  }
}

abstract final class MapGeometry {
  static const double desktopBreakpoint = 1024;

  static const double nodeRadius = 20;

  static const double selectedRadius = 25;

  static const double selectedRingGap = 6;

  static const double connectionWidth = .85;

  static const double highlightedWidth = 2.4;

  static const double glowWidth = 5;

  static const double glowBlur = 5;

  static const double pathLightRadius = 3.5;

  static const double pillRadius = 28;

  static const double labelRadius = 18;

  static const double labelMaximumWidth = 190;

  static const double compactLabelWidth = 138;

  static const double compactControlsHeight = 44;

  static const double desktopControlsHeight = 48;

  static const double minimumCanvasHeight = 100;

  static const double maximumDockWidth = 510;

  static const double projectSelectorWidth = 330;

  static const double compactSelectorWidth = 260;

  static const double inspectorWidth = 420;

  static const Duration selectionDuration = Duration(milliseconds: 280);

  static const Duration cameraDuration = Duration(milliseconds: 260);

  static bool desktop(BuildContext context) {
    return AdaptiveDesign.of(context).desktop;
  }

  static double controlHeight(BuildContext context) {
    return AdaptiveDesign.of(context).dimension(
      compactControlsHeight,
      desktopControlsHeight,
      minimum: 42,
      maximum: 56,
    );
  }

  static double iconSize(BuildContext context) {
    return AdaptiveDesign.of(context).icons.normal;
  }

  static double bodySize(BuildContext context) {
    return AdaptiveDesign.of(context).typography.body;
  }

  static double titleSize(BuildContext context) {
    return AdaptiveDesign.of(context).typography.bodyLarge;
  }

  static BorderRadius get pillBorder {
    return BorderRadius.circular(pillRadius);
  }

  static BorderRadius get labelBorder {
    return BorderRadius.circular(labelRadius);
  }

  static TextStyle titleStyle(BuildContext context) {
    return TextStyle(
      fontFamily: 'Inter',
      fontFamilyFallback: const [
        'Microsoft YaHei UI',
        'Microsoft YaHei',
        'Noto Sans CJK SC',
        'sans-serif',
      ],
      fontSize: titleSize(context),
      height: 1.25,
      fontWeight: FontWeight.w600,
      color: MapPalette.of(context).text,
    );
  }

  static TextStyle bodyStyle(BuildContext context) {
    return TextStyle(
      fontFamily: 'Inter',
      fontFamilyFallback: const [
        'Microsoft YaHei UI',
        'Microsoft YaHei',
        'Noto Sans CJK SC',
        'sans-serif',
      ],
      fontSize: bodySize(context),
      height: 1.3,
      fontWeight: FontWeight.w500,
      color: MapPalette.of(context).text,
    );
  }
}
