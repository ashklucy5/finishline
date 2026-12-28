import 'package:finishline/core/configuration/time_zone_preferences.dart';
import 'package:finishline/design_system/components/date_input.dart';
import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/features/planning/presentation/planning_dialog.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  for (final initial in ['', 'Asia/Tokyo']) {
    testWidgets(
      'planning dialog respects default and explicit zones: $initial',
      (tester) async {
        final controller = TimeZoneController(
          initial: const TimeZonePreferences(
            mode: TimeZoneMode.manual,
            manualZone: 'Asia/Shanghai',
          ),
        );

        addTearDown(controller.dispose);

        Map<String, String>? submitted;

        await tester.pumpWidget(
          TimeZoneScope(
            controller: controller,
            child: MaterialApp(
              theme: AppTheme.dark(ThemeFamily.champagneGold),
              home: Scaffold(
                body: Builder(
                  builder: (context) {
                    return TextButton(
                      onPressed: () async {
                        submitted = await showPlanningDialog(
                          context,
                          title: 'Planning',
                          message: 'Choose time zone.',
                          confirmLabel: 'Confirm',
                          fields: [
                            PlanningField(
                              key: 'timezone',
                              label: 'Time zone',
                              initial: initial,
                            ),
                          ],
                        );
                      },
                      child: const Text('Open dialog'),
                    );
                  },
                ),
              ),
            ),
          ),
        );

        await tester.tap(find.text('Open dialog'));
        await tester.pumpAndSettle();

        final expected = initial.isEmpty ? 'Asia/Shanghai' : initial;

        final input = tester.widget<AppTimeZoneInput>(
          find.byType(AppTimeZoneInput),
        );

        expect(input.value, expected);

        await tester.tap(find.widgetWithText(FilledButton, 'Confirm'));

        await tester.pumpAndSettle();

        expect(submitted?['timezone'], expected);
        expect(tester.takeException(), isNull);
      },
    );
  }
}
