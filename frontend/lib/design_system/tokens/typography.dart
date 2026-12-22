import 'package:flutter/material.dart';

import 'colors.dart';

abstract final class AppTypography {
  static const String family = 'Inter';

  static const double captionSize = 12;
  static const double labelSize = 13;
  static const double bodySize = 14;
  static const double bodyLargeSize = 15;
  static const double titleSize = 16;
  static const double sectionSize = 20;
  static const double headlineSize = 26;
  static const double displaySize = 32;

  static const double compactHeight = 1.25;
  static const double readingHeight = 1.5;

  static const double brandTracking = 1.2;

  static const FontWeight regular = FontWeight.w400;
  static const FontWeight bold = FontWeight.w700;

  static TextStyle get caption => const TextStyle(
    fontFamily: family,
    fontSize: captionSize,
    fontWeight: regular,
    height: compactHeight,
  );

  static TextTheme build(AppColors colors) {
    TextStyle style(
      double size, {
      FontWeight weight = regular,
      double height = compactHeight,
      Color? color,
    }) {
      return TextStyle(
        fontFamily: family,
        fontFamilyFallback: const ['Arial', 'sans-serif'],
        fontSize: size,
        fontWeight: weight,
        height: height,
        color: color ?? colors.text,
      );
    }

    return TextTheme(
      displayLarge: style(displaySize, weight: bold),
      displayMedium: style(headlineSize, weight: bold),
      displaySmall: style(sectionSize, weight: bold),

      headlineLarge: style(headlineSize, weight: bold),
      headlineMedium: style(sectionSize, weight: bold),
      headlineSmall: style(titleSize, weight: bold),

      titleLarge: style(sectionSize, weight: bold),
      titleMedium: style(titleSize, weight: bold),
      titleSmall: style(bodySize, weight: bold),

      bodyLarge: style(bodyLargeSize, height: readingHeight),
      bodyMedium: style(bodySize, height: readingHeight),
      bodySmall: style(captionSize, color: colors.muted, height: readingHeight),

      labelLarge: style(labelSize, weight: bold),
      labelMedium: style(labelSize),
      labelSmall: style(captionSize, color: colors.muted),
    );
  }
}
