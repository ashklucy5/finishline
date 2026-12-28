import 'package:flutter/material.dart';

enum ThemeFamily { champagneGold, sunriseCoral }

@immutable
class AppColors extends ThemeExtension<AppColors> {
  const AppColors({
    required this.canvas,
    required this.surface,
    required this.panel,
    required this.tint,
    required this.accent,
    required this.highlight,
    required this.action,
    required this.onAction,
    required this.text,
    required this.muted,
    required this.focus,
    required this.success,
    required this.warning,
    required this.danger,
    required this.blocked,
  });

  final Color canvas;
  final Color surface;
  final Color panel;
  final Color tint;
  final Color accent;
  final Color highlight;

  final Color action;
  final Color onAction;

  final Color text;
  final Color muted;
  final Color focus;

  final Color success;
  final Color warning;
  final Color danger;
  final Color blocked;

  static AppColors of(BuildContext context) {
    return Theme.of(context).extension<AppColors>()!;
  }

  @override
  AppColors copyWith({
    Color? canvas,
    Color? surface,
    Color? panel,
    Color? tint,
    Color? accent,
    Color? highlight,
    Color? action,
    Color? onAction,
    Color? text,
    Color? muted,
    Color? focus,
    Color? success,
    Color? warning,
    Color? danger,
    Color? blocked,
  }) {
    return AppColors(
      canvas: canvas ?? this.canvas,
      surface: surface ?? this.surface,
      panel: panel ?? this.panel,
      tint: tint ?? this.tint,
      accent: accent ?? this.accent,
      highlight: highlight ?? this.highlight,
      action: action ?? this.action,
      onAction: onAction ?? this.onAction,
      text: text ?? this.text,
      muted: muted ?? this.muted,
      focus: focus ?? this.focus,
      success: success ?? this.success,
      warning: warning ?? this.warning,
      danger: danger ?? this.danger,
      blocked: blocked ?? this.blocked,
    );
  }

  @override
  AppColors lerp(covariant AppColors? other, double t) {
    if (other == null) return this;

    Color mix(Color a, Color b) => Color.lerp(a, b, t)!;

    return AppColors(
      canvas: mix(canvas, other.canvas),
      surface: mix(surface, other.surface),
      panel: mix(panel, other.panel),
      tint: mix(tint, other.tint),
      accent: mix(accent, other.accent),
      highlight: mix(highlight, other.highlight),
      action: mix(action, other.action),
      onAction: mix(onAction, other.onAction),
      text: mix(text, other.text),
      muted: mix(muted, other.muted),
      focus: mix(focus, other.focus),
      success: mix(success, other.success),
      warning: mix(warning, other.warning),
      danger: mix(danger, other.danger),
      blocked: mix(blocked, other.blocked),
    );
  }
}

abstract final class AppPalettes {
  static const champagneDark = AppColors(
    canvas: Color(0xFF141518),
    surface: Color(0xFF1C1D21),
    panel: Color(0xFF232529),
    tint: Color(0xFF35373C),
    accent: Color(0xFFC2C7CE),
    highlight: Color(0xFFFFFFFF),
    action: Color(0xFFE6E8EB),
    onAction: Color(0xFF16171A),
    text: Color(0xFFF3F4F6),
    muted: Color(0xFFB9BDC5),
    focus: Color(0xFFD2D8DF),
    success: Color(0xFFA5D392),
    warning: Color(0xFFEBC17A),
    danger: Color(0xFFFFA9A4),
    blocked: Color(0xFFA0A5AF),
  );

  static const champagneLight = AppColors(
    canvas: Color(0xFFFFFFFF),
    surface: Color(0xFFF8F9FA),
    panel: Color(0xFFFFFFFF),
    tint: Color(0xFFE5E8EB),
    accent: Color(0xFF46514C),
    highlight: Color(0xFFFFFFFF),
    action: Color(0xFF303339),
    onAction: Color(0xFFFFFFFF),
    text: Color(0xFF222429),
    muted: Color(0xFF565B63),
    focus: Color(0xFF45594B),
    success: Color(0xFF39614B),
    warning: Color(0xFF80551C),
    danger: Color(0xFFA43239),
    blocked: Color(0xFF626870),
  );

  static const coralDark = AppColors(
    canvas: Color(0xFF141518),
    surface: Color(0xFF1C1D21),
    panel: Color(0xFF232529),
    tint: Color(0xFF35373C),
    accent: Color(0xFFE2C5C1),
    highlight: Color(0xFFFFFFFF),
    action: Color(0xFFE6E8EB),
    onAction: Color(0xFF16171A),
    text: Color(0xFFF3F4F6),
    muted: Color(0xFFB9BDC5),
    focus: Color(0xFFE6C2B9),
    success: Color(0xFFA5D392),
    warning: Color(0xFFEBC17A),
    danger: Color(0xFFFFA9A4),
    blocked: Color(0xFFA0A5AF),
  );

  static const coralLight = AppColors(
    canvas: Color(0xFFFFFFFF),
    surface: Color(0xFFF8F9FA),
    panel: Color(0xFFFFFFFF),
    tint: Color(0xFFE5E8EB),
    accent: Color(0xFF71504D),
    highlight: Color(0xFFFFFFFF),
    action: Color(0xFF303339),
    onAction: Color(0xFFFFFFFF),
    text: Color(0xFF222429),
    muted: Color(0xFF565B63),
    focus: Color(0xFF794B48),
    success: Color(0xFF39614B),
    warning: Color(0xFF80551C),
    danger: Color(0xFFA43239),
    blocked: Color(0xFF626870),
  );

  static AppColors resolve(ThemeFamily family, Brightness brightness) {
    return switch ((family, brightness)) {
      (ThemeFamily.champagneGold, Brightness.dark) => champagneDark,
      (ThemeFamily.champagneGold, Brightness.light) => champagneLight,
      (ThemeFamily.sunriseCoral, Brightness.dark) => coralDark,
      (ThemeFamily.sunriseCoral, Brightness.light) => coralLight,
    };
  }
}
