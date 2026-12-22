import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/native/native_protocol.dart';
import 'runtime_controller.dart';

final class RuntimeScreen extends ConsumerWidget {
  const RuntimeScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final state = ref.watch(runtimeControllerProvider);
    final controller = ref.read(runtimeControllerProvider.notifier);

    return Scaffold(
      appBar: AppBar(title: const Text('FINISHLINE')),
      body: SafeArea(
        child: Center(
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 640),
            child: ListView(
              padding: const EdgeInsets.all(24),
              shrinkWrap: true,
              children: [
                Text(
                  'Native runtime',
                  style: Theme.of(context).textTheme.headlineSmall,
                ),
                const SizedBox(height: 20),
                state.when(
                  loading: () => const Column(
                    children: [
                      LinearProgressIndicator(),
                      SizedBox(height: 16),
                      Text('Processing native runtime operation…'),
                    ],
                  ),
                  error: (error, _) => Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      Text(
                        error is NativeFailure
                            ? error.toString()
                            : 'The native runtime could not complete the operation.',
                      ),
                      const SizedBox(height: 16),
                      OutlinedButton(
                        onPressed: controller.disconnect,
                        child: const Text('Reset connection'),
                      ),
                      FilledButton(
                        onPressed: controller.connect,
                        child: const Text('Retry connection'),
                      ),
                    ],
                  ),
                  data: (capabilities) {
                    if (capabilities == null) {
                      return Column(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          const Text('Connect to the local FINISHLINE engine.'),
                          const SizedBox(height: 16),
                          FilledButton(
                            onPressed: controller.connect,
                            child: const Text('Connect native runtime'),
                          ),
                        ],
                      );
                    }

                    return Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        const ListTile(
                          leading: Icon(Icons.check_circle_outline),
                          title: Text('Native runtime connected'),
                        ),
                        ListTile(
                          title: const Text('Protocol version'),
                          trailing: Text('${capabilities.protocolVersion}'),
                        ),
                        ListTile(
                          title: const Text('Supported operations'),
                          trailing: Text('${capabilities.actions.length}'),
                        ),
                        ListTile(
                          title: const Text('Backend concurrency limit'),
                          trailing: Text(
                            '${capabilities.maxConcurrentRequests}',
                          ),
                        ),
                        ExpansionTile(
                          title: const Text('Available native operations'),
                          children: [
                            for (final action in capabilities.actions)
                              ListTile(dense: true, title: Text(action)),
                          ],
                        ),
                        const SizedBox(height: 16),
                        OutlinedButton(
                          onPressed: controller.disconnect,
                          child: const Text('Disconnect'),
                        ),
                      ],
                    );
                  },
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
