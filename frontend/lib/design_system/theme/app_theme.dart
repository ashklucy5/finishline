import 'package:flutter/material.dart';

import '../tokens/colors.dart';
import '../tokens/geometry.dart';
import '../tokens/glass.dart';
import '../tokens/typography.dart';

abstract final class AppTheme {
  static ThemeData light(ThemeFamily family) {
    return build(family, Brightness.light);
  }

  static ThemeData dark(ThemeFamily family) {
    return build(family, Brightness.dark);
  }

  static ThemeData build(ThemeFamily family, Brightness brightness) {
    final colors = AppPalettes.resolve(family, brightness);

    final isDark = brightness == Brightness.dark;

    final baseScheme = isDark
        ? const ColorScheme.dark()
        : const ColorScheme.light();

    final scheme = baseScheme.copyWith(
      primary: colors.action,
      onPrimary: colors.onAction,
      primaryContainer: colors.tint,
      onPrimaryContainer: colors.text,

      secondary: colors.action,
      onSecondary: colors.onAction,
      secondaryContainer: colors.panel,
      onSecondaryContainer: colors.text,

      tertiary: colors.action,
      onTertiary: colors.onAction,
      tertiaryContainer: colors.panel,
      onTertiaryContainer: colors.text,

      surface: colors.surface,
      surfaceDim: colors.canvas,
      surfaceBright: colors.panel,
      surfaceContainerLowest: colors.canvas,
      surfaceContainerLow: colors.surface,
      surfaceContainer: colors.surface,
      surfaceContainerHigh: colors.panel,
      surfaceContainerHighest: colors.panel,
      onSurface: colors.text,
      onSurfaceVariant: colors.muted,

      error: colors.danger,
      onError: colors.onAction,
      errorContainer: colors.panel,
      onErrorContainer: colors.danger,

      outline: colors.blocked,
      outlineVariant: colors.tint,
      surfaceTint: Colors.transparent,

      inverseSurface: colors.text,
      onInverseSurface: colors.canvas,
      inversePrimary: colors.action,

      scrim: colors.canvas,
      shadow: colors.canvas,
    );

    final shape = RoundedRectangleBorder(borderRadius: AppRadius.controlBorder);

    final textTheme = AppTypography.build(colors);

    final focusBorder = OutlineInputBorder(
      borderRadius: AppRadius.controlBorder,
      borderSide: BorderSide(width: AppStroke.focus, color: colors.focus),
    );

    final normalBorder = OutlineInputBorder(
      borderRadius: AppRadius.controlBorder,
      borderSide: BorderSide(
        color: colors.blocked.withValues(alpha: AppGlass.rimOpacity),
        width: AppStroke.normal,
      ),
    );

    final errorBorder = normalBorder.copyWith(
      borderSide: BorderSide(color: colors.danger, width: AppStroke.normal),
    );

    final primaryStyle =
        FilledButton.styleFrom(
          backgroundColor: colors.action,
          foregroundColor: colors.onAction,
          disabledBackgroundColor: colors.blocked.withValues(
            alpha: AppGlass.disabledOpacity,
          ),
          disabledForegroundColor: colors.muted,
          padding: AppSpace.control,
          minimumSize: const Size(0, AppSize.minimumTouchTarget),
          shape: shape,
          textStyle: textTheme.labelLarge,
          elevation: 0,
        ).copyWith(
          side: WidgetStateProperty.resolveWith<BorderSide>((states) {
            if (states.contains(WidgetState.focused)) {
              return BorderSide(color: colors.focus, width: AppStroke.focus);
            }

            return BorderSide.none;
          }),
        );

    return ThemeData(
      useMaterial3: true,
      brightness: brightness,
      colorScheme: scheme,
      extensions: <ThemeExtension<dynamic>>[colors],

      fontFamily: AppTypography.family,
      textTheme: textTheme,

      scaffoldBackgroundColor: colors.canvas,
      canvasColor: colors.canvas,
      cardColor: colors.panel,
      dividerColor: colors.blocked.withValues(alpha: AppGlass.rimOpacity),

      iconTheme: IconThemeData(color: colors.muted, size: AppSize.icon),

      visualDensity: VisualDensity.standard,
      materialTapTargetSize: MaterialTapTargetSize.padded,

      focusColor: colors.focus.withValues(alpha: AppGlass.focusTintOpacity),

      hoverColor: colors.accent.withValues(alpha: AppGlass.controlOpacity),

      splashColor: colors.accent.withValues(alpha: AppGlass.controlOpacity),

      filledButtonTheme: FilledButtonThemeData(style: primaryStyle),

      outlinedButtonTheme: OutlinedButtonThemeData(
        style: OutlinedButton.styleFrom(
          foregroundColor: colors.text,
          side: BorderSide(
            color: colors.blocked.withValues(alpha: AppGlass.strongRimOpacity),
            width: AppStroke.normal,
          ),
          minimumSize: const Size(0, AppSize.minimumTouchTarget),
          padding: AppSpace.control,
          textStyle: textTheme.labelLarge,
          shape: shape,
        ),
      ),

      textButtonTheme: TextButtonThemeData(
        style: TextButton.styleFrom(
          foregroundColor: colors.text,
          textStyle: textTheme.labelLarge,
          shape: shape,
          minimumSize: const Size(0, AppSize.minimumTouchTarget),
        ),
      ),

      iconButtonTheme: IconButtonThemeData(
        style: IconButton.styleFrom(
          foregroundColor: colors.muted,
          minimumSize: const Size.square(AppSize.minimumTouchTarget),
          shape: shape,
        ),
      ),

      inputDecorationTheme: InputDecorationTheme(
        filled: true,
        fillColor: colors.surface,
        contentPadding: AppSpace.control,
        labelStyle: textTheme.bodyMedium,
        hintStyle: textTheme.bodyMedium?.copyWith(color: colors.muted),
        border: normalBorder,
        enabledBorder: normalBorder,
        focusedBorder: focusBorder,
        errorBorder: errorBorder,
        focusedErrorBorder: errorBorder.copyWith(
          borderSide: BorderSide(color: colors.danger, width: AppStroke.focus),
        ),
      ),

      tooltipTheme: TooltipThemeData(
        textStyle: textTheme.bodySmall?.copyWith(color: colors.text),
        decoration: BoxDecoration(
          color: colors.panel,
          borderRadius: AppRadius.controlBorder,
          border: Border.all(color: colors.tint),
        ),
      ),
    );
  }
}
