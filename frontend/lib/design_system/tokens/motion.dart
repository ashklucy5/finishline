import 'package:flutter/animation.dart';

abstract final class AppMotion {
  static const Duration instant = Duration.zero;

  static const Duration feedback = Duration(milliseconds: 80);

  static const Duration control = Duration(milliseconds: 110);

  static const Duration content = Duration(milliseconds: 140);

  static const Duration overlay = Duration(milliseconds: 180);

  static const Duration path = Duration(milliseconds: 260);

  static const Duration keyboardSettle = Duration(milliseconds: 180);

  static const Duration ambient = Duration(seconds: 24);

  static const Curve standard = Curves.easeInOutCubic;

  static const Curve enter = Curves.easeOutCubic;

  static const Curve exit = Curves.easeInCubic;
}
