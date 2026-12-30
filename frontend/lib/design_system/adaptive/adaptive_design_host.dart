import 'dart:math' as math;

import 'package:flutter/material.dart';

import '../theme/appearance.dart';
import '../tokens/colors.dart';
import '../tokens/geometry.dart';
import 'adaptive_design.dart';

class AdaptiveDesignHost extends StatelessWidget {
  const AdaptiveDesignHost({
    super.key,
    required this.child,
  });

  final Widget child;

  @override
  Widget build(BuildContext context) {
    final media = MediaQuery.of(context);

    final window = media.size;
    final padding = media.viewPadding;

    final appearance = AppearanceScope.settingsOf(context);

    final design = AdaptiveDesign.resolve(
      Size(
        math.max(
          1.0,
          window.width - padding.horizontal,
        ),
        math.max(
          1.0,
          window.height - padding.vertical,
        ),
      ),
    );

    final base = Theme.of(context);
    final colors = AppColors.of(context);

    final typography = design.typography;
    final spacing = design.spacing;
    final geometry = design.geometry;

    final original = base.textTheme;

    TextStyle styled(
      TextStyle? originalStyle,
      double size, {
      FontWeight? weight,
    }) {
      return (originalStyle ?? const TextStyle()).copyWith(
        fontSize: size,
        fontWeight: weight,
        fontFamilyFallback: const [
          'Microsoft YaHei UI',
          'Microsoft YaHei',
          'Noto Sans CJK SC',
          'Arial',
          'sans-serif',
        ],
      );
    }

    final text = original.copyWith(
      displayLarge: styled(
        original.displayLarge,
        typography.pageHeading,
      ),
      displayMedium: styled(
        original.displayMedium,
        typography.heroTitle,
      ),
      displaySmall: styled(
        original.displaySmall,
        typography.sectionHeading,
      ),
      headlineLarge: styled(
        original.headlineLarge,
        design.font(22, 26),
      ),
      headlineMedium: styled(
        original.headlineMedium,
        design.font(21, 24),
      ),
      headlineSmall: styled(
        original.headlineSmall,
        design.font(16, 18),
      ),
      titleLarge: styled(
        original.titleLarge,
        typography.sectionHeading,
      ),
      titleMedium: styled(
        original.titleMedium,
        design.font(14, 15),
      ),
      titleSmall: styled(
        original.titleSmall,
        typography.body,
      ),
      bodyLarge: styled(
        original.bodyLarge,
        typography.bodyLarge,
      ),
      bodyMedium: styled(
        original.bodyMedium,
        typography.body,
      ),
      bodySmall: styled(
        original.bodySmall,
        typography.caption,
      ),
      labelLarge: styled(
        original.labelLarge,
        typography.navigation,
      ),
      labelMedium: styled(
        original.labelMedium,
        typography.caption,
      ),
      labelSmall: styled(
        original.labelSmall,
        typography.caption,
      ),
    );

    ButtonStyle adaptiveButton(
      ButtonStyle? originalStyle,
    ) {
      final style = originalStyle ?? const ButtonStyle();

      return style.copyWith(
        minimumSize: WidgetStatePropertyAll(
          Size(
            0,
            geometry.touchTarget,
          ),
        ),
        padding: WidgetStatePropertyAll(
          spacing.control,
        ),
        textStyle: WidgetStatePropertyAll(
          typography.style(
            size: typography.button,
            color: colors.text,
            weight: FontWeight.w500,
          ),
        ),
      );
    }

    final adaptiveTheme = base.copyWith(
      visualDensity: appearance.compactDensity
          ? VisualDensity.compact
          : base.visualDensity,
      textTheme: text,
      iconTheme: base.iconTheme.copyWith(
        size: design.icons.normal,
      ),
      primaryIconTheme: base.primaryIconTheme.copyWith(
        size: design.icons.normal,
      ),
      filledButtonTheme: FilledButtonThemeData(
        style: adaptiveButton(
          base.filledButtonTheme.style,
        ),
      ),
      outlinedButtonTheme: OutlinedButtonThemeData(
        style: adaptiveButton(
          base.outlinedButtonTheme.style,
        ),
      ),
      textButtonTheme: TextButtonThemeData(
        style: adaptiveButton(
          base.textButtonTheme.style,
        ),
      ),
      iconButtonTheme: IconButtonThemeData(
        style: (base.iconButtonTheme.style ??
                const ButtonStyle())
            .copyWith(
          minimumSize: const WidgetStatePropertyAll(
            Size.square(AppSize.minimumTouchTarget),
          ),
          iconSize: WidgetStatePropertyAll(
            design.icons.action,
          ),
        ),
      ),
      cardTheme: base.cardTheme.copyWith(
        shape: RoundedRectangleBorder(
          borderRadius: geometry.panelBorder,
          side: BorderSide(
            color: colors.tint,
            width: AppStroke.hairline,
          ),
        ),
      ),
    );

    final scaler = appearance.fontPercent == 100
        ? media.textScaler
        : _AppearanceTextScaler(
            system: media.textScaler,
            multiplier: appearance.fontMultiplier,
          );

    return MediaQuery(
      data: media.copyWith(textScaler: scaler),
      child: AdaptiveDesignScope(
        design: design,
        child: Theme(
          data: adaptiveTheme,
          child: child,
        ),
      ),
    );
  }
}

@immutable
final class _AppearanceTextScaler extends TextScaler {
  const _AppearanceTextScaler({
    required this.system,
    required this.multiplier,
  });

  final TextScaler system;
  final double multiplier;

  @override
  double scale(double fontSize) {
    return system.scale(fontSize) * multiplier;
  }

  @override
  double get textScaleFactor => scale(1);

  @override
  bool operator ==(Object other) {
    return other is _AppearanceTextScaler &&
        other.system == system &&
        other.multiplier == multiplier;
  }

  @override
  int get hashCode => Object.hash(
        system,
        multiplier,
      );
}
