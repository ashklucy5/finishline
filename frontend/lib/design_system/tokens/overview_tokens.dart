import 'package:flutter/material.dart';

import '../adaptive/adaptive_design.dart';
import 'colors.dart';
import 'workspace_colors.dart';

abstract final class OverviewGeometry {
  static const double maximumWidth = 1560;

  static const double desktopHorizontalPadding = 24;

  static const double mobileHorizontalPadding = 4;

  static const double desktopSectionGap = 18;

  static const double mobileSectionGap = 12;

  static const double desktopHeroHeight = 188;

  static const double desktopDarkHeroHeight = 200;

  static const double mobileHeroHeight = 158;

  static const double desktopMetricHeight = 150;

  static const double mobileMetricHeight = 68;

  static const double desktopSummaryHeight = 56;

  static const double mobileSummaryHeight = 62;

  static const double desktopPanelHeight = 174;

  static const double mobilePanelHeight = 142;

  static const double desktopRowHeight = 40;

  static const double mobileRowHeight = 36;

  static const double desktopProgressHeight = 7;

  static const double mobileProgressHeight = 6;

  static const double progressRadius = 16;

  static const double panelRadius = 18;

  static const double desktopScheduleHeight = 68;

  static const double desktopHeroIcon = 23;

  static const double mobileHeroIcon = 20;

  static const double desktopMetricIcon = 24;

  static const double mobileMetricIcon = 20;

  static const double desktopProjectIcon = 20;

  static const double mobileProjectIcon = 18;

  static const double desktopButtonIcon = 20;

  static const double mobileButtonIcon = 18;

  static const double scheduleDotSize = 8;

  static const double indicatorWidth = 64;

  static const double compactIndicatorWidth = 48;

  static const double shadowBlur = 16;

  static const double shadowOffset = 4;

  static const double shadowSpread = -3;

  static const double heroShadowBlur = 22;

  static const double heroShadowOffset = 7;

  static const double heroShadowSpread = -5;

  static const double edgeWidth = .8;

  static const double brightEdgeWidth = 1.1;

  static const double separatorWidth = 1;

  static const double summaryDividerHeight = 24;

  static const double actionDividerHeight = 16;

  static const double progressHighlightOpacity = .28;

  static const double progressEdgeOpacity = .14;

  static const EdgeInsets desktopHeroPadding = EdgeInsets.symmetric(
    horizontal: 30,
    vertical: 18,
  );

  static const EdgeInsets mobileHeroPadding = EdgeInsets.symmetric(
    horizontal: 20,
    vertical: 12,
  );

  static const EdgeInsets desktopMetricPadding = EdgeInsets.symmetric(
    horizontal: 18,
    vertical: 16,
  );

  static const EdgeInsets mobileMetricPadding = EdgeInsets.symmetric(
    horizontal: 14,
    vertical: 10,
  );

  static const EdgeInsets badgePadding = EdgeInsets.symmetric(
    horizontal: 9,
    vertical: 3,
  );

  static const EdgeInsets mobileBadgePadding = EdgeInsets.symmetric(
    horizontal: 7,
    vertical: 2,
  );

  static bool desktop(BuildContext context) {
    return AdaptiveDesign.of(context).desktop;
  }

  static bool narrow(BuildContext context) {
    return AdaptiveDesign.of(context).narrow;
  }

  static double gap(BuildContext context) {
    return AdaptiveDesign.of(context).spacing.section;
  }

  static double rowHeight(BuildContext context) {
    return AdaptiveDesign.of(context).geometry.rowHeight;
  }

  static double progressHeight(BuildContext context) {
    return AdaptiveDesign.of(context).geometry.progressHeight;
  }

  static double panelHeight(BuildContext context) {
    return AdaptiveDesign.of(context).dimension(
      mobilePanelHeight,
      desktopPanelHeight,
      minimum: 138,
      maximum: 204,
    );
  }

  static double heroHeight(BuildContext context) {
    final design = AdaptiveDesign.of(context);

    final dark = Theme.of(context).brightness == Brightness.dark;

    return design.dimension(
      mobileHeroHeight,
      dark ? desktopDarkHeroHeight : desktopHeroHeight,
      minimum: 150,
      maximum: 232,
    );
  }

  static double metricHeight(BuildContext context) {
    final design = AdaptiveDesign.of(context);

    if (!design.desktop) {
      return design.dimension(
        68,
        76,
        minimum: 64,
        maximum: 84,
      );
    }

    return design.dimension(
      130,
      desktopMetricHeight,
      minimum: 132,
      maximum: 178,
    );
  }

  static double summaryHeight(BuildContext context) {
    return AdaptiveDesign.of(context).dimension(
      mobileSummaryHeight,
      desktopSummaryHeight,
      minimum: 54,
      maximum: 72,
    );
  }

  static double scheduleHeight(BuildContext context) {
    return AdaptiveDesign.of(context).dimension(
      64,
      desktopScheduleHeight,
      minimum: 60,
      maximum: 82,
    );
  }

  static double checkboxWidth(BuildContext context) {
    return AdaptiveDesign.of(context).dimension(
      28,
      32,
      minimum: 26,
      maximum: 38,
    );
  }

  static double checkboxSize(BuildContext context) {
    return AdaptiveDesign.of(context).icons.checkbox;
  }

  static double dividerInset(BuildContext context) {
    return AdaptiveDesign.of(context).space(
      32,
      36,
    );
  }

  static double buttonWidth(
    BuildContext context, {
    required bool emphasized,
  }) {
    final design = AdaptiveDesign.of(context);

    if (emphasized) {
      return design.dimension(
        160,
        176,
        minimum: 138,
        maximum: 202,
      );
    }

    final preferred = design.dimension(
      128,
      156,
      minimum: 108,
      maximum: 182,
    );

    final available = design.viewport.width * .38;

    return preferred.clamp(
      100.0,
      available.clamp(100.0, 182.0),
    ).toDouble();
  }

  static double buttonHeight(BuildContext context) {
    return AdaptiveDesign.of(context).geometry.buttonHeight;
  }

  static double buttonRadius(BuildContext context) {
    final design = AdaptiveDesign.of(context);

    final dark = Theme.of(context).brightness == Brightness.dark;

    return dark
        ? design.radius(13, 15)
        : design.radius(22, 24);
  }

  static double projectIcon(BuildContext context) {
    return AdaptiveDesign.of(context).icons.project;
  }

  static double metricIcon(BuildContext context) {
    return AdaptiveDesign.of(context).icons.metric;
  }

  static double heroIcon(BuildContext context) {
    return AdaptiveDesign.of(context).icons.hero;
  }

  static double buttonIcon(BuildContext context) {
    return AdaptiveDesign.of(context).icons.button;
  }

  static double indicatorLabelWidth(
    BuildContext context,
  ) {
    return AdaptiveDesign.of(context).dimension(
      compactIndicatorWidth,
      indicatorWidth,
      minimum: 46,
      maximum: 76,
    );
  }

  static EdgeInsets panelPadding(BuildContext context) {
    final design = AdaptiveDesign.of(context);

    return EdgeInsets.symmetric(
      horizontal: design.space(16, 22),
      vertical: design.space(10, 12),
    );
  }

  static EdgeInsets heroPadding(BuildContext context) {
    final design = AdaptiveDesign.of(context);

    return EdgeInsets.symmetric(
      horizontal: design.space(18, 30),
      vertical: design.space(12, 18),
    );
  }

  static EdgeInsets metricPadding(BuildContext context) {
    final design = AdaptiveDesign.of(context);

    return EdgeInsets.symmetric(
      horizontal: design.space(14, 18),
      vertical: design.space(10, 16),
    );
  }

  static EdgeInsets buttonPadding(BuildContext context) {
    return AdaptiveDesign.of(context).spacing.control;
  }

  static EdgeInsets deadlinePadding(BuildContext context) {
    final design = AdaptiveDesign.of(context);

    return EdgeInsets.symmetric(
      horizontal: design.space(7, 9),
      vertical: design.space(2, 3),
    );
  }

  static BorderRadius get panelBorder {
    return BorderRadius.circular(panelRadius);
  }

  static BorderRadius surfaceBorder(BuildContext context) {
    return AdaptiveDesign.of(context).geometry.panelBorder;
  }

  static BorderRadius heroBorder(BuildContext context) {
    return AdaptiveDesign.of(context).geometry.heroBorder;
  }

  static BorderRadius get badgeBorder {
    return BorderRadius.circular(9);
  }
}

abstract final class OverviewTypography {
  static const double headingHeight = 1.14;

  static const double bodyHeight = 1.30;

  static const double headingTracking = -.65;

  static const double titleTracking = -.32;

  static const double bodyTracking = -.08;

  static TextStyle _style(
    BuildContext context, {
    required double size,
    FontWeight weight = FontWeight.w400,
    double height = bodyHeight,
    double? tracking,
    bool muted = false,
  }) {
    final colors = AppColors.of(context);

    return AdaptiveDesign.of(context).typography.style(
      size: size,
      weight: weight,
      height: height,
      tracking: tracking,
      color: muted ? colors.muted : colors.text,
    );
  }

  static TextStyle heading(BuildContext context) {
    return _style(
      context,
      size: AdaptiveDesign.of(context).typography.pageHeading,
      weight: FontWeight.w700,
      height: headingHeight,
      tracking: headingTracking,
    );
  }

  static TextStyle date(BuildContext context) {
    return _style(
      context,
      size: AdaptiveDesign.of(context).typography.pageSubtitle,
      muted: true,
      tracking: bodyTracking,
    );
  }

  static TextStyle heroTitle(BuildContext context) {
    final dark = Theme.of(context).brightness == Brightness.dark;

    return _style(
      context,
      size: AdaptiveDesign.of(context).typography.heroTitle,
      weight: dark
          ? FontWeight.w700
          : FontWeight.w500,
      height: headingHeight,
      tracking: titleTracking,
    );
  }

  static TextStyle heroLabel(BuildContext context) {
    return _style(
      context,
      size: AdaptiveDesign.of(context).typography.heroLabel,
      weight: FontWeight.w500,
      tracking: bodyTracking,
    );
  }

  static TextStyle section(BuildContext context) {
    final dark = Theme.of(context).brightness == Brightness.dark;

    return _style(
      context,
      size: AdaptiveDesign.of(context).typography.sectionHeading,
      weight: dark
          ? FontWeight.w600
          : FontWeight.w500,
      tracking: titleTracking,
      height: headingHeight,
    );
  }

  static TextStyle body(BuildContext context) {
    return _style(
      context,
      size: AdaptiveDesign.of(context).typography.body,
      tracking: bodyTracking,
    );
  }

  static TextStyle caption(BuildContext context) {
    return _style(
      context,
      size: AdaptiveDesign.of(context).typography.caption,
      muted: true,
      tracking: bodyTracking,
    );
  }

  static TextStyle metric(BuildContext context) {
    return _style(
      context,
      size: AdaptiveDesign.of(context).typography.metric,
      weight: FontWeight.w700,
      height: headingHeight,
      tracking: titleTracking,
    );
  }

  static TextStyle summary(BuildContext context) {
    return _style(
      context,
      size: AdaptiveDesign.of(context).typography.summary,
      weight: FontWeight.w500,
      tracking: bodyTracking,
    );
  }

  static TextStyle button(BuildContext context) {
    return _style(
      context,
      size: AdaptiveDesign.of(context).typography.button,
      weight: FontWeight.w500,
      tracking: bodyTracking,
    );
  }

  static TextStyle schedule(BuildContext context) {
    return _style(
      context,
      size: AdaptiveDesign.of(context).typography.body,
      tracking: bodyTracking,
    );
  }
}

@immutable
class OverviewColors {
  const OverviewColors({
    required this.panel,
    required this.panelEdge,
    required this.panelShadow,
    required this.heroStart,
    required this.heroEnd,
    required this.heroEdge,
    required this.heroShadow,
    required this.waveLight,
    required this.waveMiddle,
    required this.waveShadow,
    required this.waveDeep,
    required this.progressTrack,
    required this.todayBackground,
    required this.tomorrowBackground,
    required this.todayForeground,
    required this.tomorrowForeground,
    required this.overdueBackground,
    required this.overdueForeground,
    required this.controlTop,
    required this.controlMiddle,
    required this.controlBottom,
    required this.controlEdge,
    required this.controlShadow,
    required this.reflection,
  });

  final Color panel;
  final Color panelEdge;
  final Color panelShadow;

  final Color heroStart;
  final Color heroEnd;
  final Color heroEdge;
  final Color heroShadow;

  final Color waveLight;
  final Color waveMiddle;
  final Color waveShadow;
  final Color waveDeep;

  final Color progressTrack;

  final Color todayBackground;
  final Color tomorrowBackground;
  final Color todayForeground;
  final Color tomorrowForeground;

  final Color overdueBackground;
  final Color overdueForeground;

  final Color controlTop;
  final Color controlMiddle;
  final Color controlBottom;
  final Color controlEdge;
  final Color controlShadow;

  final Color reflection;

  static const light = OverviewColors(
    panel: Color(0xFFFEFEFF),
    panelEdge: Color(0xFFE1E3E7),
    panelShadow: Color(0x170F172A),
    heroStart: Color(0xFFFFFFFF),
    heroEnd: Color(0xFFF8F9FB),
    heroEdge: Color(0xFFDFE2E7),
    heroShadow: Color(0x200F172A),
    waveLight: Color(0xFFFFFFFF),
    waveMiddle: Color(0xFFE9EBF0),
    waveShadow: Color(0xFFCDD2DA),
    waveDeep: Color(0xFFB4BBC7),
    progressTrack: Color(0xFFE4E5E8),
    todayBackground: Color(0xFFEDF3E9),
    tomorrowBackground: Color(0xFFFAEFDC),
    todayForeground: Color(0xFF31552A),
    tomorrowForeground: Color(0xFF79500E),
    overdueBackground: Color(0xFFFCE9E8),
    overdueForeground: Color(0xFFA33732),
    controlTop: Color(0xFFFFFFFF),
    controlMiddle: Color(0xFFF7F8FA),
    controlBottom: Color(0xFFE8EAEE),
    controlEdge: Color(0xFFD4D8DF),
    controlShadow: Color(0x260E1726),
    reflection: Color(0xFFFFFFFF),
  );

  static const dark = OverviewColors(
    panel: Color(0xFF18191C),
    panelEdge: Color(0xFF292B30),
    panelShadow: Color(0x38000000),
    heroStart: Color(0xFF22252A),
    heroEnd: Color(0xFF121316),
    heroEdge: Color(0xFF6B727B),
    heroShadow: Color(0x58000000),
    waveLight: Color(0xFFE5F2FF),
    waveMiddle: Color(0xFF8295AA),
    waveShadow: Color(0xFF3D4957),
    waveDeep: Color(0xFF0F1115),
    progressTrack: Color(0xFF393B40),
    todayBackground: Color(0xFF273322),
    tomorrowBackground: Color(0xFF382F20),
    todayForeground: Color(0xFFA8E678),
    tomorrowForeground: Color(0xFFF0C36F),
    overdueBackground: Color(0xFF402425),
    overdueForeground: Color(0xFFFFAAA3),
    controlTop: Color(0xFF404349),
    controlMiddle: Color(0xFF292C31),
    controlBottom: Color(0xFF1F2125),
    controlEdge: Color(0xFF666B73),
    controlShadow: Color(0x60000000),
    reflection: Color(0xFFE8EFF8),
  );

  static OverviewColors of(BuildContext context) {
    return Theme.of(context).brightness == Brightness.dark
        ? dark
        : light;
  }

  static Color projectProgress(
    BuildContext context,
    int index,
  ) {
    final palette = WorkspaceColors.of(context);

    return Theme.of(context).brightness == Brightness.dark
        ? palette.projectOne
        : palette.projectColor(index);
  }
}
