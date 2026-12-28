import 'package:flutter/material.dart';

abstract final class AppSpace {
  static const double xxs = 4;
  static const double xs = 8;
  static const double sm = 12;
  static const double md = 16;
  static const double lg = 20;
  static const double xl = 24;
  static const double xxl = 32;
  static const double xxxl = 40;
  static const double section = 48;

  static const EdgeInsets control = EdgeInsets.symmetric(
    horizontal: sm,
    vertical: xs,
  );

  static const EdgeInsets content = EdgeInsets.all(md);
  static const EdgeInsets panel = EdgeInsets.all(lg);
}

abstract final class AppRadius {
  static const double small = 6;
  static const double control = 12;
  static const double panel = 16;
  static const double frame = 20;
  static const double pill = 1000;

  static BorderRadius get controlBorder => BorderRadius.circular(control);

  static BorderRadius get panelBorder => BorderRadius.circular(panel);

  static BorderRadius get frameBorder => BorderRadius.circular(frame);
}

abstract final class AppSize {
  static const double iconSmall = 16;
  static const double icon = 20;
  static const double iconLarge = 24;
  static const double noticeIcon = 32;

  static const double minimumTouchTarget = 48;
  static const double desktopControl = 40;
  static const double navigationHeight = 60;

  static const double desktopInspector = 300;
  static const double readingWidth = 720;
  static const double workspaceWidth = 1560;
  static const double dialogWidth = 480;
  static const double preferenceWidth = 220;

  static const double graphNode = 44;
  static const double graphSelectedNode = 54;
  static const double graphSpecimenWidth = 680;
  static const double graphSpecimenHeight = 260;
}

abstract final class AppStroke {
  static const double hairline = 0.8;
  static const double normal = 1;
  static const double focus = 2;
}

abstract final class AppBreakpoint {
  static const double medium = 600;
  static const double expanded = 1024;
  static const double wide = 1440;
}

enum WindowClass {
  compact,
  medium,
  expanded,
  wide;

  static WindowClass resolve(double width) {
    if (width < AppBreakpoint.medium) {
      return WindowClass.compact;
    }

    if (width < AppBreakpoint.expanded) {
      return WindowClass.medium;
    }

    if (width < AppBreakpoint.wide) {
      return WindowClass.expanded;
    }

    return WindowClass.wide;
  }

  bool get supportsInspector =>
      this == WindowClass.expanded || this == WindowClass.wide;
}
