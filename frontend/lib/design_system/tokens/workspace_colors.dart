import 'package:flutter/material.dart';

@immutable
class WorkspaceColors {
  const WorkspaceColors({
    required this.green,
    required this.greenSoft,
    required this.mint,
    required this.amber,
    required this.lavender,
    required this.coral,
    required this.rose,
    required this.plum,
    required this.navigation,
    required this.navigationSelected,
    required this.navigationEdge,
    required this.navigationShadow,
    required this.reflection,
    required this.separator,
    required this.projectOne,
    required this.projectTwo,
    required this.projectThree,
    required this.projectFour,
  });

  final Color green;
  final Color greenSoft;

  final Color mint;
  final Color amber;
  final Color lavender;
  final Color coral;
  final Color rose;
  final Color plum;

  final Color navigation;
  final Color navigationSelected;
  final Color navigationEdge;
  final Color navigationShadow;
  final Color reflection;
  final Color separator;

  final Color projectOne;
  final Color projectTwo;
  final Color projectThree;
  final Color projectFour;

  static const light = WorkspaceColors(
    green: Color(0xFF426B37),
    greenSoft: Color(0xFFEAF2E5),
    mint: Color(0xFF287D68),
    amber: Color(0xFF966013),
    lavender: Color(0xFF7654A5),
    coral: Color(0xFFAD5346),
    rose: Color(0xFFA14E70),
    plum: Color(0xFF765572),
    navigation: Color(0xFFF9FAFB),
    navigationSelected: Color(0xFFE9EBED),
    navigationEdge: Color(0xFFD9DDE1),
    navigationShadow: Color(0x180F1720),
    reflection: Color(0xFFFFFFFF),
    separator: Color(0xFFE8EAED),
    projectOne: Color(0xFF91B584),
    projectTwo: Color(0xFFE4B96F),
    projectThree: Color(0xFFB59BDA),
    projectFour: Color(0xFFE5A398),
  );

  static const dark = WorkspaceColors(
    green: Color(0xFFA8E678),
    greenSoft: Color(0xFF26351F),
    mint: Color(0xFF85DCC2),
    amber: Color(0xFFF0C36F),
    lavender: Color(0xFFC6ADEE),
    coral: Color(0xFFFFAB99),
    rose: Color(0xFFF0A9C3),
    plum: Color(0xFFD1A9CD),
    navigation: Color(0xFF202125),
    navigationSelected: Color(0xFF35373C),
    navigationEdge: Color(0xFF42454B),
    navigationShadow: Color(0x48000000),
    reflection: Color(0xFFEEF1F6),
    separator: Color(0xFF2D3035),
    projectOne: Color(0xFFA6DE81),
    projectTwo: Color(0xFFEBC16E),
    projectThree: Color(0xFFC3A4E9),
    projectFour: Color(0xFFF5A496),
  );

  static WorkspaceColors of(BuildContext context) {
    return Theme.of(context).brightness == Brightness.dark ? dark : light;
  }

  Color projectColor(int index) {
    return switch (index % 4) {
      0 => projectOne,
      1 => projectTwo,
      2 => projectThree,
      _ => projectFour,
    };
  }

  Color sectionIcon(IconData? icon) {
    if (icon == Icons.track_changes ||
        icon == Icons.task_alt ||
        icon == Icons.explore_outlined) {
      return green;
    }

    if (icon == Icons.event_available_outlined ||
        icon == Icons.schedule_outlined) {
      return amber;
    }

    if (icon == Icons.account_tree_outlined) {
      return lavender;
    }

    if (icon == Icons.calendar_month_outlined) {
      return mint;
    }

    if (icon == Icons.flag_outlined) {
      return coral;
    }

    return plum;
  }
}
