import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'app/finishline_app.dart';
import 'core/configuration/appearance_store.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();

  final appearanceStore = DeviceAppearanceStore(SharedPreferencesAsync());

  final appearance = await loadAppearance(appearanceStore);

  runApp(
    ProviderScope(
      child: FinishlineApp(
        appearanceStore: appearanceStore,
        initialAppearance: appearance,
      ),
    ),
  );
}
