import 'package:flutter/material.dart';
import 'package:intl/intl.dart';

import 'localization_extension.dart';

abstract final class LocalizedFormat {
  static String localeName(BuildContext context) {
    return Localizations.localeOf(context).toString();
  }

  static String date(BuildContext context, DateTime? value) {
    if (value == null) {
      return context.l10n.notSet;
    }

    return MaterialLocalizations.of(context).formatMediumDate(value);
  }

  static String fullDate(BuildContext context, DateTime? value) {
    if (value == null) {
      return context.l10n.notSet;
    }

    return MaterialLocalizations.of(context).formatFullDate(value);
  }

  static String shortDate(BuildContext context, DateTime? value) {
    if (value == null) {
      return context.l10n.notSet;
    }

    return MaterialLocalizations.of(context).formatShortDate(value);
  }

  static String time(BuildContext context, DateTime? value) {
    if (value == null) {
      return context.l10n.notSet;
    }

    return MaterialLocalizations.of(context).formatTimeOfDay(
      TimeOfDay.fromDateTime(value),
      alwaysUse24HourFormat: MediaQuery.alwaysUse24HourFormatOf(context),
    );
  }

  static String dateTime(BuildContext context, DateTime? value) {
    if (value == null) {
      return context.l10n.notSet;
    }

    return '${shortDate(context, value)} · '
        '${time(context, value)}';
  }

  static String duration(BuildContext context, int? totalMinutes) {
    final strings = context.l10n;

    if (totalMinutes == null) {
      return strings.unknown;
    }

    final hours = totalMinutes ~/ Duration.minutesPerHour;

    final minutes = totalMinutes.remainder(Duration.minutesPerHour);

    if (hours == 0) {
      return strings.shortMinutes(minutes);
    }

    if (minutes == 0) {
      return strings.shortHours(hours);
    }

    return strings.hoursAndMinutes(hours, minutes);
  }

  static String number(BuildContext context, num? value) {
    if (value == null) {
      return context.l10n.unknown;
    }

    final formatter = NumberFormat.decimalPattern(localeName(context));

    formatter.maximumFractionDigits = 2;

    return formatter.format(value);
  }

  static String percentage(BuildContext context, double fraction) {
    final formatter = NumberFormat.percentPattern(localeName(context));

    return formatter.format(fraction);
  }
}
