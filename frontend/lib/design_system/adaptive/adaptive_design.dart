import 'dart:math' as math;

import 'package:flutter/material.dart';

import '../tokens/geometry.dart';
import '../tokens/icons.dart';
import '../tokens/typography.dart';
import '../tokens/workspace_geometry.dart';

@immutable
class AdaptiveDesign {
  const AdaptiveDesign._({
    required this.viewport,
    required this.widthProgress,
    required this.designProgress,
    required this.scale,
    required this.typographyFactor,
    required this.iconFactor,
    required this.spacingFactor,
    required this.geometryFactor,
    required this.radiusFactor,
  });

  static const Size mobileReference = Size(
    390,
    844,
  );

  static const Size desktopReference = Size(
    1440,
    900,
  );

  final Size viewport;

  final double widthProgress;

  final double designProgress;

  final double scale;

  final double typographyFactor;

  final double iconFactor;

  final double spacingFactor;

  final double geometryFactor;

  final double radiusFactor;

  static AdaptiveDesign resolve(Size viewport) {
    final width = viewport.width.isFinite
        ? math.max(1.0, viewport.width)
        : desktopReference.width;

    final height = viewport.height.isFinite
        ? math.max(1.0, viewport.height)
        : desktopReference.height;

    final progress = (
      (width - mobileReference.width) /
      (desktopReference.width - mobileReference.width)
    ).clamp(0.0, 1.0).toDouble();

    // Smooth interpolation between the two approved reference layouts.
    final smooth = progress * progress * (3 - 2 * progress);

    final referenceWidth = width.clamp(
      mobileReference.width,
      desktopReference.width,
    ).toDouble();

    final referenceHeight = _mix(
      mobileReference.height,
      desktopReference.height,
      smooth,
    );

    final widthRatio = (width / referenceWidth)
        .clamp(.80, 1.25)
        .toDouble();

    final heightRatio = (height / referenceHeight)
        .clamp(.75, 1.25)
        .toDouble();

    final scale = math.sqrt(
      widthRatio * heightRatio,
    );

    double factor(
      double exponent,
      double minimum,
      double maximum,
    ) {
      return math
          .pow(scale, exponent)
          .toDouble()
          .clamp(minimum, maximum)
          .toDouble();
    }

    return AdaptiveDesign._(
      viewport: Size(width, height),
      widthProgress: progress,
      designProgress: smooth,
      scale: scale,
      typographyFactor: factor(.32, .93, 1.08),
      iconFactor: factor(.42, .92, 1.10),
      spacingFactor: factor(.72, .82, 1.18),
      geometryFactor: factor(.70, .84, 1.17),
      radiusFactor: factor(.35, .90, 1.10),
    );
  }

  static AdaptiveDesign of(BuildContext context) {
    final inherited = context
        .dependOnInheritedWidgetOfExactType<AdaptiveDesignScope>();

    if (inherited != null) {
      return inherited.design;
    }

    final size = MediaQuery.sizeOf(context);

    final padding = MediaQuery.viewPaddingOf(context);

    return resolve(
      Size(
        math.max(1.0, size.width - padding.horizontal),
        math.max(1.0, size.height - padding.vertical),
      ),
    );
  }

  static double _mix(
    double start,
    double end,
    double progress,
  ) {
    return start + (end - start) * progress;
  }

  double interpolate(
    double mobile,
    double desktop,
  ) {
    return _mix(
      mobile,
      desktop,
      designProgress,
    );
  }

  double font(
    double mobile,
    double desktop, {
    double minimum = 11,
    double maximum = 48,
  }) {
    return (interpolate(mobile, desktop) * typographyFactor)
        .clamp(minimum, maximum)
        .toDouble();
  }

  double icon(
    double mobile,
    double desktop, {
    double minimum = 14,
    double maximum = 40,
  }) {
    return (interpolate(mobile, desktop) * iconFactor)
        .clamp(minimum, maximum)
        .toDouble();
  }

  double space(
    double mobile,
    double desktop, {
    double minimum = 0,
    double maximum = 96,
  }) {
    return (interpolate(mobile, desktop) * spacingFactor)
        .clamp(minimum, maximum)
        .toDouble();
  }

  double dimension(
    double mobile,
    double desktop, {
    double minimum = 0,
    double maximum = double.infinity,
  }) {
    return (interpolate(mobile, desktop) * geometryFactor)
        .clamp(minimum, maximum)
        .toDouble();
  }

  double radius(
    double mobile,
    double desktop, {
    double minimum = 4,
    double maximum = 48,
  }) {
    return (interpolate(mobile, desktop) * radiusFactor)
        .clamp(minimum, maximum)
        .toDouble();
  }

  double stroke(
    double mobile,
    double desktop,
  ) {
    return interpolate(mobile, desktop)
        .clamp(.75, 3.0)
        .toDouble();
  }

  bool get desktop {
    return viewport.width >=
        WorkspaceGeometry.minimumDesktopNavigationWidth;
  }

  bool get compact {
    return viewport.width < AppBreakpoint.medium;
  }

  bool get narrow {
    return viewport.width < 360;
  }

  bool get landscape {
    return viewport.width > viewport.height;
  }

  bool get shortViewport {
    return viewport.height < 520;
  }

  AdaptiveTypography get typography {
    return AdaptiveTypography(this);
  }

  AdaptiveIcons get icons {
    return AdaptiveIcons(this);
  }

  AdaptiveSpacing get spacing {
    return AdaptiveSpacing(this);
  }

  AdaptiveGeometry get geometry {
    return AdaptiveGeometry(this);
  }

  @override
  bool operator ==(Object other) {
    return other is AdaptiveDesign &&
        other.viewport == viewport;
  }

  @override
  int get hashCode => viewport.hashCode;
}

class AdaptiveDesignScope extends InheritedWidget {
  const AdaptiveDesignScope({
    super.key,
    required this.design,
    required super.child,
  });

  final AdaptiveDesign design;

  @override
  bool updateShouldNotify(
    AdaptiveDesignScope oldWidget,
  ) {
    return design != oldWidget.design;
  }
}

@immutable
class AdaptiveTypography {
  const AdaptiveTypography(this.design);

  final AdaptiveDesign design;

  double get pageHeading {
    return design.font(
      24,
      32,
      minimum: 22,
      maximum: 35,
    );
  }

  double get pageSubtitle {
    return design.font(
      15,
      18,
      minimum: 14,
      maximum: 20,
    );
  }

  double get heroTitle {
    return design.font(
      19,
      24,
      minimum: 18,
      maximum: 27,
    );
  }

  double get heroLabel {
    return design.font(
      14,
      15,
      minimum: 13,
      maximum: 17,
    );
  }

  double get sectionHeading {
    return design.font(
      16,
      18,
      minimum: 15,
      maximum: 20,
    );
  }

  double get metric {
    return design.font(
      19,
      26,
      minimum: 18,
      maximum: 28,
    );
  }

  double get body {
    return design.font(
      13,
      14,
      minimum: 13,
      maximum: 16,
    );
  }

  double get bodyLarge {
    return design.font(
      14,
      16,
      minimum: 14,
      maximum: 18,
    );
  }

  double get caption {
    return design.font(
      12,
      13,
      minimum: 12,
      maximum: 14,
    );
  }

  double get button {
    return design.font(
      14,
      15,
      minimum: 13,
      maximum: 17,
    );
  }

  double get summary {
    return design.font(
      12,
      15,
      minimum: 12,
      maximum: 16,
    );
  }

  double get navigation {
    return design.font(
      12,
      13,
      minimum: 12,
      maximum: 14,
    );
  }

  TextStyle style({
    required double size,
    required Color color,
    FontWeight weight = FontWeight.w400,
    double height = 1.28,
    double? tracking,
  }) {
    return TextStyle(
      fontFamily: AppTypography.family,
      fontFamilyFallback: const [
        'Microsoft YaHei UI',
        'Microsoft YaHei',
        'Noto Sans CJK SC',
        'Arial',
        'sans-serif',
      ],
      fontSize: size,
      fontWeight: weight,
      height: height,
      color: color,
      letterSpacing: tracking,
    );
  }
}

@immutable
class AdaptiveIcons {
  const AdaptiveIcons(this.design);

  final AdaptiveDesign design;

  double get small => design.icon(16, 17);

  double get normal => design.icon(18, 20);

  double get large => design.icon(21, 24);

  double get project => design.icon(18, 20);

  double get metric => design.icon(20, 24);

  double get hero => design.icon(20, 23);

  double get checkbox => design.icon(18, 20);

  double get button => design.icon(18, 20);

  double get navigation => design.icon(21, 19);

  double get action => design.icon(20, 20);

  IconData projectGlyph(Brightness brightness) {
    return brightness == Brightness.dark
        ? Icons.layers_outlined
        : AppIcons.project;
  }

  IconData get completedGlyph => AppIcons.completed;

  IconData get clockGlyph => AppIcons.clock;

  IconData get focusGlyph => Icons.track_changes_rounded;
}

@immutable
class AdaptiveSpacing {
  const AdaptiveSpacing(this.design);

  final AdaptiveDesign design;

  double get xxs => design.space(4, 4);

  double get xs => design.space(8, 8);

  double get sm => design.space(10, 12);

  double get md => design.space(12, 16);

  double get lg => design.space(16, 20);

  double get xl => design.space(20, 24);

  double get xxl => design.space(24, 32);

  double get section => design.space(
    12,
    18,
    minimum: 10,
    maximum: 22,
  );

  EdgeInsets get content {
    return EdgeInsets.all(md);
  }

  EdgeInsets get panel {
    return EdgeInsets.symmetric(
      horizontal: design.space(16, 22),
      vertical: design.space(10, 14),
    );
  }

  EdgeInsets get control {
    return EdgeInsets.symmetric(
      horizontal: design.space(12, 18),
      vertical: design.space(7, 10),
    );
  }

  EdgeInsets get page {
    return EdgeInsets.symmetric(
      horizontal: design.space(12, 32),
      vertical: design.space(8, 16),
    );
  }
}

@immutable
class AdaptiveGeometry {
  const AdaptiveGeometry(this.design);

  final AdaptiveDesign design;

  double get buttonHeight {
    return design.dimension(
      44,
      44,
      minimum: 44,
      maximum: 52,
    );
  }

  double get touchTarget {
    return AppSize.minimumTouchTarget;
  }

  double get panelRadius {
    return design.radius(16, 18);
  }

  double get heroRadius {
    return design.radius(18, 22);
  }

  double get controlRadius {
    return design.radius(12, 14);
  }

  double get badgeRadius {
    return design.radius(8, 10);
  }

  double get progressHeight {
    return design.dimension(
      6,
      7,
      minimum: 5,
      maximum: 9,
    );
  }

  double get rowHeight {
    return design.dimension(
      36,
      40,
      minimum: 34,
      maximum: 48,
    );
  }

  double get desktopNavigationHeight {
    return design.dimension(
      44,
      44,
      minimum: 42,
      maximum: 48,
    );
  }

  double get mobileNavigationHeight {
    return design.dimension(
      56,
      56,
      minimum: 52,
      maximum: 62,
    );
  }

  BorderRadius get panelBorder {
    return BorderRadius.circular(panelRadius);
  }

  BorderRadius get heroBorder {
    return BorderRadius.circular(heroRadius);
  }

  BorderRadius get controlBorder {
    return BorderRadius.circular(controlRadius);
  }
}
