import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../design_system/components/controls.dart';
import '../../design_system/components/feedback.dart';
import '../../design_system/surfaces/glass_surface.dart';
import '../../design_system/tokens/colors.dart';
import '../../design_system/tokens/geometry.dart';
import 'runtime_controller.dart';

final class RuntimeScreen extends ConsumerWidget {
  const RuntimeScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final state = ref.watch(runtimeControllerProvider);

    final controller = ref.read(runtimeControllerProvider.notifier);

    final textTheme = Theme.of(context).textTheme;

    return GlassSurface(
      role: GlassRole.elevated,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text('Native runtime', style: textTheme.titleLarge),

          const SizedBox(height: AppSpace.md),

          switch (state.status) {
            RuntimeStatus.disconnected => _Disconnected(
              onConnect: controller.connect,
            ),

            RuntimeStatus.connecting => const AppLoading(
              label: 'Opening local workspace…',
            ),

            RuntimeStatus.disconnecting => const AppLoading(
              label: 'Closing local workspace safely…',
            ),

            RuntimeStatus.failed => _RuntimeError(
              state: state,
              onRetry: controller.connect,
              onReset: controller.disconnect,
            ),

            RuntimeStatus.connected => _RuntimeDetails(
              state: state,
              onDisconnect: controller.disconnect,
            ),
          },
        ],
      ),
    );
  }
}

class _Disconnected extends StatelessWidget {
  const _Disconnected({required this.onConnect});

  final VoidCallback onConnect;

  @override
  Widget build(BuildContext context) {
    return AppNotice(
      title: 'Workspace disconnected',
      message: 'Connect to your local FINISHLINE engine.',
      icon: Icons.link_off_rounded,
      actionLabel: 'Connect native runtime',
      onAction: onConnect,
    );
  }
}

class _RuntimeError extends StatelessWidget {
  const _RuntimeError({
    required this.state,
    required this.onRetry,
    required this.onReset,
  });

  final RuntimeState state;
  final VoidCallback onRetry;
  final VoidCallback onReset;

  @override
  Widget build(BuildContext context) {
    final colors = AppColors.of(context);

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const Align(
          alignment: Alignment.centerLeft,
          child: AppStatus(label: 'Connection failed', tone: StatusTone.error),
        ),

        const SizedBox(height: AppSpace.md),

        Text(
          state.failure?.message ?? 'The local workspace could not be opened.',
        ),

        if (state.failure != null) ...[
          const SizedBox(height: AppSpace.xs),

          SelectableText(
            state.failure!.code,
            key: const PageStorageKey<String>('runtime-error-code'),
            style: Theme.of(
              context,
            ).textTheme.bodySmall?.copyWith(color: colors.muted),
          ),
        ],

        if (state.requiresReset) ...[
          const SizedBox(height: AppSpace.sm),

          const Text(
            'Runtime cleanup must succeed before '
            'another connection can be attempted.',
          ),
        ],

        const SizedBox(height: AppSpace.md),

        Wrap(
          spacing: AppSpace.sm,
          runSpacing: AppSpace.sm,
          children: [
            if (!state.requiresReset)
              AppButton(
                label: 'Retry connection',
                icon: Icons.refresh_rounded,
                onPressed: onRetry,
              ),

            AppButton(
              label: 'Reset connection',
              variant: AppButtonVariant.secondary,
              onPressed: onReset,
            ),
          ],
        ),
      ],
    );
  }
}

class _RuntimeDetails extends StatelessWidget {
  const _RuntimeDetails({required this.state, required this.onDisconnect});

  final RuntimeState state;
  final VoidCallback onDisconnect;

  @override
  Widget build(BuildContext context) {
    final capabilities = state.capabilities!;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const Align(
          alignment: Alignment.centerLeft,
          child: AppStatus(
            label: 'Native runtime connected',
            tone: StatusTone.success,
          ),
        ),

        const SizedBox(height: AppSpace.md),

        _RuntimeValue(
          label: 'Protocol version',
          value: '${capabilities.protocolVersion}',
        ),

        _RuntimeValue(
          label: 'Supported operations',
          value: '${capabilities.actions.length}',
        ),

        _RuntimeValue(
          label: 'Backend concurrency limit',
          value: '${capabilities.maxConcurrentRequests}',
        ),

        ExpansionTile(
          key: const PageStorageKey<String>('runtime-native-operations'),
          tilePadding: EdgeInsets.zero,
          childrenPadding: AppSpace.content,
          title: const Text('Available native operations'),
          children: [
            for (final action in capabilities.actions)
              Padding(
                padding: const EdgeInsets.symmetric(vertical: AppSpace.xxs),
                child: Align(
                  alignment: Alignment.centerLeft,
                  child: SelectableText(
                    action,
                    key: PageStorageKey<String>('runtime-action-$action'),
                  ),
                ),
              ),
          ],
        ),

        const SizedBox(height: AppSpace.md),

        AppButton(
          label: 'Disconnect',
          variant: AppButtonVariant.secondary,
          onPressed: onDisconnect,
        ),
      ],
    );
  }
}

class _RuntimeValue extends StatelessWidget {
  const _RuntimeValue({required this.label, required this.value});

  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    final colors = AppColors.of(context);

    return Padding(
      padding: const EdgeInsets.symmetric(vertical: AppSpace.sm),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Expanded(child: Text(label)),

          const SizedBox(width: AppSpace.md),

          Text(
            value,
            style: Theme.of(
              context,
            ).textTheme.labelLarge?.copyWith(color: colors.focus),
          ),
        ],
      ),
    );
  }
}
