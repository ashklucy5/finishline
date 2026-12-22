import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/native/native_protocol.dart';
import '../../core/native/native_runtime.dart';

final nativeRuntimeProvider = Provider<NativeRuntime>((ref) => NativeRuntime());

final runtimeControllerProvider =
    NotifierProvider<RuntimeController, AsyncValue<NativeCapabilities?>>(
      RuntimeController.new,
    );

final class RuntimeController
    extends Notifier<AsyncValue<NativeCapabilities?>> {
  @override
  AsyncValue<NativeCapabilities?> build() {
    return const AsyncData(null);
  }

  Future<void> connect() async {
    if (state.isLoading) {
      return;
    }

    state = const AsyncLoading();

    try {
      final capabilities = await ref.read(nativeRuntimeProvider).open();

      state = AsyncData(capabilities);
    } catch (error, stackTrace) {
      state = AsyncError(error, stackTrace);
    }
  }

  Future<bool> disconnect() async {
    state = const AsyncLoading();

    try {
      await ref.read(nativeRuntimeProvider).close();

      state = const AsyncData(null);

      return true;
    } catch (error, stackTrace) {
      state = AsyncError(error, stackTrace);

      return false;
    }
  }
}
