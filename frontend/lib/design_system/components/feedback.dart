import 'package:flutter/material.dart';

import '../motion/motion_policy.dart';
import '../tokens/colors.dart';
import '../tokens/geometry.dart';
import '../tokens/glass.dart';
import 'controls.dart';

enum StatusTone { neutral, active, success, warning, error, blocked }

class AppStatus extends StatelessWidget {
  const AppStatus({super.key, required this.label, required this.tone});

  final String label;
  final StatusTone tone;

  @override
  Widget build(BuildContext context) {
    final colors = AppColors.of(context);

    final (color, icon) = switch (tone) {
      StatusTone.neutral => (colors.muted, Icons.circle_outlined),
      StatusTone.active => (colors.focus, Icons.play_circle_outline),
      StatusTone.success => (colors.success, Icons.check_circle_outline),
      StatusTone.warning => (colors.warning, Icons.warning_amber_rounded),
      StatusTone.error => (colors.danger, Icons.error_outline),
      StatusTone.blocked => (colors.blocked, Icons.lock_outline),
    };

    return Semantics(
      label: label,
      child: ExcludeSemantics(
        child: Container(
          padding: const EdgeInsets.symmetric(
            horizontal: AppSpace.xs,
            vertical: AppSpace.xxs,
          ),
          decoration: BoxDecoration(
            color: color.withValues(alpha: AppGlass.controlOpacity),
            borderRadius: AppRadius.controlBorder,
          ),
          child: Wrap(
            spacing: AppSpace.xs,
            runSpacing: AppSpace.xxs,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Icon(icon, size: AppSize.iconSmall, color: color),
              Text(
                label,
                style: Theme.of(
                  context,
                ).textTheme.labelMedium?.copyWith(color: color),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class AppNotice extends StatelessWidget {
  const AppNotice({
    super.key,
    required this.title,
    required this.message,
    this.icon = Icons.info_outline,
    this.actionLabel,
    this.onAction,
  }) : assert((actionLabel == null) == (onAction == null));

  final String title;
  final String message;
  final IconData icon;

  final String? actionLabel;
  final VoidCallback? onAction;

  @override
  Widget build(BuildContext context) {
    final colors = AppColors.of(context);
    final textTheme = Theme.of(context).textTheme;

    return Padding(
      padding: AppSpace.panel,
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          Icon(icon, color: colors.muted, size: AppSize.noticeIcon),

          const SizedBox(height: AppSpace.sm),

          Text(
            title,
            textAlign: TextAlign.center,
            style: textTheme.titleMedium,
          ),

          const SizedBox(height: AppSpace.xs),

          Text(
            message,
            textAlign: TextAlign.center,
            style: textTheme.bodyMedium?.copyWith(color: colors.muted),
          ),

          if (actionLabel != null) ...[
            const SizedBox(height: AppSpace.md),

            AppButton(label: actionLabel!, onPressed: onAction),
          ],
        ],
      ),
    );
  }
}

class AppLoading extends StatelessWidget {
  const AppLoading({super.key, required this.label});

  final String label;

  @override
  Widget build(BuildContext context) {
    final colors = AppColors.of(context);
    final policy = MotionPolicy.of(context);

    return Semantics(
      liveRegion: true,
      label: label,
      child: ExcludeSemantics(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            if (policy.transitions)
              SizedBox.square(
                dimension: AppSize.noticeIcon,
                child: CircularProgressIndicator(
                  color: colors.action,
                  strokeWidth: AppStroke.focus,
                ),
              )
            else
              Icon(
                Icons.hourglass_empty_rounded,
                color: colors.muted,
                size: AppSize.noticeIcon,
              ),

            const SizedBox(height: AppSpace.sm),

            Text(
              label,
              style: Theme.of(context).textTheme.bodyMedium,
              textAlign: TextAlign.center,
            ),
          ],
        ),
      ),
    );
  }
}
