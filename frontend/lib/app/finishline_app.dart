import 'dart:ui';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../features/runtime/runtime_controller.dart';
import '../../features/runtime/runtime_screen.dart';

final class FinishlineApp extends ConsumerStatefulWidget {
  const FinishlineApp({super.key});

  @override
  ConsumerState<FinishlineApp> createState() => _FinishlineAppState();
}

final class _FinishlineAppState extends ConsumerState<FinishlineApp> {
  late final AppLifecycleListener _lifecycle;

  @override
  void initState() {
    super.initState();

    _lifecycle = AppLifecycleListener(
      onExitRequested: () async {
        final closed = await ref
            .read(runtimeControllerProvider.notifier)
            .disconnect();

        return closed ? AppExitResponse.exit : AppExitResponse.cancel;
      },
    );
  }

  @override
  void dispose() {
    _lifecycle.dispose();
    super.dispose();
  }

  ThemeData _theme(Brightness brightness) {
    return ThemeData(
      useMaterial3: true,
      colorScheme: ColorScheme.fromSeed(
        seedColor: const Color(0xFFB18B3F),
        brightness: brightness,
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'FINISHLINE',
      debugShowCheckedModeBanner: false,
      theme: _theme(Brightness.light),
      darkTheme: _theme(Brightness.dark),
      themeMode: ThemeMode.system,
      home: const RuntimeScreen(),
    );
  }
}
