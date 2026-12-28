import 'package:flutter/widgets.dart';

import '../../l10n/generated/app_localizations.dart';
import '../../l10n/generated/app_localizations_en.dart';

extension LocalizationExtension on BuildContext {
  AppLocalizations get l10n {
    final localization = Localizations.of<AppLocalizations>(
      this,
      AppLocalizations,
    );

    return localization ?? AppLocalizationsEn();
  }
}
