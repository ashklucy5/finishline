import 'package:flutter/material.dart';

enum ThemeFamily {
  glacierLime,
  arcticBlue,
  irisViolet,
  titanium;

  // Compatibility with previously compiled application code
  // and existing appearance preference tests.
  static const ThemeFamily champagneGold = ThemeFamily.glacierLime;

  static const ThemeFamily sunriseCoral = ThemeFamily.irisViolet;

  Color accent(Brightness brightness) {
    return switch ((this, brightness)) {
      (ThemeFamily.glacierLime, Brightness.dark) =>
        const Color(0xFFAFE581),

      (ThemeFamily.glacierLime, Brightness.light) =>
        const Color(0xFF49752D),

      (ThemeFamily.arcticBlue, Brightness.dark) =>
        const Color(0xFF83C5FF),

      (ThemeFamily.arcticBlue, Brightness.light) =>
        const Color(0xFF2567A8),

      (ThemeFamily.irisViolet, Brightness.dark) =>
        const Color(0xFFBCA6FF),

      (ThemeFamily.irisViolet, Brightness.light) =>
        const Color(0xFF704BC1),

      (ThemeFamily.titanium, Brightness.dark) =>
        const Color(0xFFD1D5DB),

      (ThemeFamily.titanium, Brightness.light) =>
        const Color(0xFF525966),
    };
  }

  Color foreground(Brightness brightness) {
    return brightness == Brightness.dark
        ? const Color(0xFF16171A)
        : const Color(0xFFFFFFFF);
  }

  Color selection(
    Brightness brightness,
    Color surface,
  ) {
    return Color.alphaBlend(
      accent(brightness).withValues(
        alpha: brightness == Brightness.dark ? .14 : .10,
      ),
      surface,
    );
  }

  Color reflection(
    Brightness brightness,
    Color surface,
  ) {
    return Color.lerp(
      surface,
      accent(brightness),
      brightness == Brightness.dark ? .09 : .055,
    )!;
  }

  Color electricCore(Brightness brightness) {
    return Color.lerp(
      accent(brightness),
      brightness == Brightness.dark
          ? Colors.white
          : Colors.black,
      brightness == Brightness.dark ? .72 : .16,
    )!;
  }

  String get referenceName {
    return switch (this) {
      ThemeFamily.glacierLime => 'champagneGold',
      ThemeFamily.irisViolet => 'sunriseCoral',
      ThemeFamily.arcticBlue => 'arcticBlue',
      ThemeFamily.titanium => 'titanium',
    };
  }

  static ThemeFamily decode(String value) {
    return switch (value) {
      'champagneGold' => ThemeFamily.glacierLime,
      'sunriseCoral' => ThemeFamily.irisViolet,
      'glacierLime' => ThemeFamily.glacierLime,
      'arcticBlue' => ThemeFamily.arcticBlue,
      'irisViolet' => ThemeFamily.irisViolet,
      'titanium' => ThemeFamily.titanium,
      _ => throw FormatException(
          'Unsupported appearance family.',
          value,
        ),
    };
  }
}
