import 'package:flutter/animation.dart';

abstract final class AppMotion {
  static const Duration instant = Duration.zero;

  static const Duration feedback = Duration(milliseconds: 120);

  static const Duration control = Duration(milliseconds: 180);

  static const Duration content = Duration(milliseconds: 240);

  static const Duration overlay = Duration(milliseconds: 320);

  static const Duration path = Duration(milliseconds: 420);

  static const Duration ambient = Duration(seconds: 24);

  static const Curve standard = Curves.easeInOutCubic;
  static const Curve enter = Curves.easeOutCubic;
  static const Curve exit = Curves.easeInCubic;
}
