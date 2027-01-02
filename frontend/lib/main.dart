import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'app/finishline_app.dart';
import 'features/guide/workspace_guide.dart';
import 'core/configuration/appearance_store.dart';
import 'core/configuration/language_preferences.dart';
import 'core/configuration/time_zone_preferences.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();

  final preferences = SharedPreferencesAsync();

  final appearanceStore = DeviceAppearanceStore(preferences);

  final appearance = await loadAppearance(appearanceStore);

  final languageController = await LanguageController.load(
    DeviceLanguageStore(preferences),
  );

  final timeZoneController = await TimeZoneController.load(
    store: DeviceTimeZoneStore(preferences),
    detector: detectDeviceTimeZone,
  );

  runApp(
    ProviderScope(
      overrides: [
        guideStoreProvider.overrideWithValue(DeviceGuideStore(preferences)),
      ],
      child: FinishlineApp(
        appearanceStore: appearanceStore,
        initialAppearance: appearance,
        languageController: languageController,
        timeZoneController: timeZoneController,
      ),
    ),
  );
}
