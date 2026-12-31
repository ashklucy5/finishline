import 'package:flutter/material.dart';

import '../../core/native/native_protocol.dart';
import '../../design_system/components/controls.dart';
import '../../design_system/components/overlays.dart';
import '../../design_system/localization/localization_extension.dart';
import '../../design_system/surfaces/glass_surface.dart';
import '../../design_system/tokens/geometry.dart';

String localizedSettingsError(
  BuildContext context,
  Object? error,
) {
  final l = context.l10n;

  if (error is NativeFailure) {
    return switch (error.code) {
      'conflict' => l.settingsOperationConflict,
      'invalid_argument' => l.settingsInvalidInput,
      'failed_precondition' =>
        l.settingsOperationUnavailable,
      'not_found' => l.settingsRecordUnavailable,
      'unknown_action' => l.settingsRuntimeUpdateRequired,
      'session_changed' => l.settingsConnectionChanged,
      _ => l.settingsOperationFailed,
    };
  }

  if (error is FormatException) {
    return l.settingsInvalidInput;
  }

  return l.settingsOperationFailed;
}

class SettingsSection extends StatelessWidget {
  const SettingsSection({
    super.key,
    required this.title,
    required this.child,
  });

  final String title;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    return GlassSurface(
      role: GlassRole.elevated,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            title,
            style: Theme.of(context).textTheme.titleMedium,
          ),
          const SizedBox(height: AppSpace.md),
          child,
        ],
      ),
    );
  }
}

Future<T?> settingsOverlay<T>(
  BuildContext context,
  Widget child,
) {
  return MediaQuery.sizeOf(context).width <
          AppBreakpoint.medium
      ? AppOverlays.sheet<T>(
          context: context,
          child: child,
        )
      : AppOverlays.dialog<T>(
          context: context,
          child: child,
        );
}

Future<bool> confirmSettingsAction(
  BuildContext context, {
  required String title,
  required String message,
  required String confirmLabel,
}) async {
  return await settingsOverlay<bool>(
        context,
        Builder(
          builder: (context) {
            final l = context.l10n;

            return Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Text(
                  title,
                  style: Theme.of(context).textTheme.titleLarge,
                ),
                const SizedBox(height: AppSpace.md),
                Text(message),
                const SizedBox(height: AppSpace.lg),
                Wrap(
                  alignment: WrapAlignment.end,
                  spacing: AppSpace.sm,
                  runSpacing: AppSpace.sm,
                  children: [
                    AppButton(
                      label: l.cancel,
                      variant: AppButtonVariant.secondary,
                      onPressed: () {
                        Navigator.of(context).pop(false);
                      },
                    ),
                    AppButton(
                      label: confirmLabel,
                      onPressed: () {
                        Navigator.of(context).pop(true);
                      },
                    ),
                  ],
                ),
              ],
            );
          },
        ),
      ) ==
      true;
}

class SettingsError extends StatelessWidget {
  const SettingsError({
    super.key,
    required this.message,
  });

  final String message;

  @override
  Widget build(BuildContext context) {
    return Semantics(
      liveRegion: true,
      child: Padding(
        padding: const EdgeInsets.symmetric(
          vertical: AppSpace.sm,
        ),
        child: Text(
          message,
          style: Theme.of(context).textTheme.bodyMedium?.copyWith(
            color: Theme.of(context).colorScheme.error,
          ),
        ),
      ),
    );
  }
}
