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
    canvas: Color(0xFF171512),
    surface: Color(0xFF26231F),
    panel: Color(0xFF302B25),
    tint: Color(0xFF514332),
    accent: Color(0xFFE2BC72),
    highlight: Color(0xFFF7DCA4),
    action: Color(0xFFE2BC72),
    onAction: Color(0xFF241B10),
    text: Color(0xFFF5F0E7),
    muted: Color(0xFFD3C9B9),
    focus: Color(0xFFF7DCA4),
    success: Color(0xFFA9CC8B),
    warning: Color(0xFFF0C36C),
    danger: Color(0xFFFFABA4),
    blocked: Color(0xFFA7A098),
  );

  static const champagneLight = AppColors(
    canvas: Color(0xFFF8F6F1),
    surface: Color(0xFFEDE8DE),
    panel: Color(0xFFFFFCF6),
    tint: Color(0xFFD7C39A),
    accent: Color(0xFFAF8B47),
    highlight: Color(0xFFFFFFFF),
    action: Color(0xFF70562D),
    onAction: Color(0xFFFFFFFF),
    text: Color(0xFF242526),
    muted: Color(0xFF595349),
    focus: Color(0xFF80632F),
    success: Color(0xFF31664D),
    warning: Color(0xFF865D19),
    danger: Color(0xFFA43B39),
    blocked: Color(0xFF65626A),
  );

  static const coralDark = AppColors(
    canvas: Color(0xFF1B1514),
    surface: Color(0xFF2C2220),
    panel: Color(0xFF352A26),
    tint: Color(0xFF603D33),
    accent: Color(0xFFFF9476),
    highlight: Color(0xFFFFD0BC),
    action: Color(0xFFFF9476),
    onAction: Color(0xFF291714),
    text: Color(0xFFFFF1E9),
    muted: Color(0xFFD9BBB1),
    focus: Color(0xFFFFD0BC),
    success: Color(0xFFA9CC8B),
    warning: Color(0xFFF0C36C),
    danger: Color(0xFFFFABC2),
    blocked: Color(0xFFB4A39F),
  );

  static const coralLight = AppColors(
    canvas: Color(0xFFFFF5EE),
    surface: Color(0xFFF9E5D8),
    panel: Color(0xFFFFFCF8),
    tint: Color(0xFFFFC9AC),
    accent: Color(0xFFF26A49),
    highlight: Color(0xFFFFFDF9),
    action: Color(0xFFB63E29),
    onAction: Color(0xFFFFFFFF),
    text: Color(0xFF2E2424),
    muted: Color(0xFF68504A),
    focus: Color(0xFFB63E29),
    success: Color(0xFF31664D),
    warning: Color(0xFF865D19),
    danger: Color(0xFF9D234C),
    blocked: Color(0xFF665B59),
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
