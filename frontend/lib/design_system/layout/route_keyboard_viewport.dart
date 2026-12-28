import 'package:flutter/material.dart';

/// A covering route handles its own keyboard insets.
/// Keep the background workspace at its normal geometry
/// while that route is visible.
class RouteKeyboardViewport extends StatelessWidget {
  const RouteKeyboardViewport({super.key, required this.child});

  final Widget child;

  @override
  Widget build(BuildContext context) {
    final current = ModalRoute.isCurrentOf(context) != false;

    final media = MediaQuery.of(context);

    // Keep the wrapper mounted when the route changes.
    // Otherwise opening a dialog could dispose the workspace
    // and its retained destinations.
    return MediaQuery(
      data: current
          ? media
          : media.copyWith(
              viewInsets: media.viewInsets.copyWith(bottom: 0),
              padding: media.padding.copyWith(bottom: media.viewPadding.bottom),
            ),
      child: child,
    );
  }
}
