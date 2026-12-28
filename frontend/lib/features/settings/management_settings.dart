import 'package:flutter/material.dart';

import '../../design_system/tokens/geometry.dart';
import 'notification_settings_panel.dart';
import 'objective_settings_panel.dart';
import 'planning_settings_panel.dart';
import 'provider_settings_panel.dart';
import 'security_settings_panel.dart';
import 'theme_previews.dart';

class ManagementSettings extends StatelessWidget {
  const ManagementSettings({super.key});

  @override
  Widget build(BuildContext context) {
    return const Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ThemePreviews(),

        SizedBox(height: AppSpace.md),

        PlanningSettingsPanel(),

        SizedBox(height: AppSpace.md),

        NotificationSettingsPanel(),

        SizedBox(height: AppSpace.md),

        SecuritySettingsPanel(),

        SizedBox(height: AppSpace.md),

        ProviderSettingsPanel(),

        SizedBox(height: AppSpace.md),

        ObjectiveSettingsPanel(),
      ],
    );
  }
}
