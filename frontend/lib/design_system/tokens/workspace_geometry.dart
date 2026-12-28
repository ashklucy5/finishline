import 'package:flutter/material.dart';

import 'geometry.dart';

abstract final class WorkspaceGeometry {
  static const double desktopHeaderHeight = 56;

  static const double mobileHeaderHeight = 48;

  static const double desktopNavigationHeight = 44;

  static const double mobileNavigationHeight = 56;

  static const double navigationRadius = 28;

  static const double mobileSelectionRadius = 20;

  static const double navigationIcon = 19;

  static const double mobileNavigationIcon = 21;

  static const double actionIcon = 20;

  static const double navigationGap = 4;

  static const double mobileLabelGap = 3;

  static const double islandPadding = 4;

  static const double islandBottomGap = 6;

  static const double islandTopGap = 6;

  static const double navigationShadowBlur = 16;

  static const double navigationShadowDrop = 4;

  static const double reflectionOpacity = 0.24;

  static const double glassOpacity = 0.94;

  static const double selectionOpacity = 0.92;

  static const double accentOpacity = 0.13;

  static const double selectedEdgeOpacity = 0.28;

  static const double inactiveEdgeOpacity = 0.08;

  static const double hoverOpacity = 0.08;

  static const double pressedScale = 0.97;

  static const double maximumMobileNavigationWidth = 540;

  static const double minimumDesktopNavigationWidth = 1024;

  static const double largeTextThreshold = 1.35;

  static const double desktopActionWidth = 112;

  static const double desktopBrandWidth = 156;

  static const double minimumWorkspaceHeight = 180;

  static const EdgeInsets desktopHeaderPadding = EdgeInsets.symmetric(
    horizontal: AppSpace.md,
  );

  static const EdgeInsets mobileHeaderPadding = EdgeInsets.symmetric(
    horizontal: AppSpace.xs,
  );

  static const EdgeInsets desktopContentPadding = EdgeInsets.fromLTRB(
    AppSpace.lg,
    AppSpace.sm,
    AppSpace.lg,
    AppSpace.md,
  );

  static const EdgeInsets mobileContentPadding = EdgeInsets.fromLTRB(
    AppSpace.xs,
    AppSpace.xs,
    AppSpace.xs,
    0,
  );

  static const EdgeInsets mobileIslandMargin = EdgeInsets.fromLTRB(
    AppSpace.xs,
    islandTopGap,
    AppSpace.xs,
    islandBottomGap,
  );

  static const EdgeInsets desktopItemPadding = EdgeInsets.symmetric(
    horizontal: AppSpace.sm,
    vertical: AppSpace.xs,
  );

  static const EdgeInsets mobileItemPadding = EdgeInsets.symmetric(
    horizontal: 2,
    vertical: 6,
  );

  static BorderRadius get islandBorder =>
      BorderRadius.circular(navigationRadius);

  static BorderRadius get selectionBorder =>
      BorderRadius.circular(mobileSelectionRadius);
}

abstract final class WorkspaceMotion {
  static const Duration selection = Duration(milliseconds: 150);

  static const Duration feedback = Duration(milliseconds: 90);

  static const Duration mobilePage = Duration(milliseconds: 140);

  static const Duration desktopPage = Duration.zero;

  static const Curve enter = Curves.easeOutCubic;

  static const Curve selectionCurve = Curves.easeOutCubic;

  static const Curve feedbackCurve = Curves.easeOut;
}
