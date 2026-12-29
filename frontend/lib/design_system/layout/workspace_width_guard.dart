import 'dart:math' as math;

import 'package:flutter/material.dart';

class WorkspaceWidthGuard extends StatelessWidget {
  const WorkspaceWidthGuard({
    super.key,
    required this.child,
    this.minimumWidth = 320,
  }) : assert(minimumWidth > 0);

  final Widget child;

  final double minimumWidth;

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (context, constraints) {
        final availableWidth = constraints.maxWidth;

        if (!availableWidth.isFinite) {
          return child;
        }

        final contentWidth = math.max(
          minimumWidth,
          availableWidth,
        );

        final constrained = availableWidth < minimumWidth;

        return SingleChildScrollView(
          key: const PageStorageKey<String>(
            'workspace-horizontal-viewport',
          ),
          primary: false,
          scrollDirection: Axis.horizontal,
          physics: constrained
              ? const ClampingScrollPhysics()
              : const NeverScrollableScrollPhysics(),
          child: SizedBox(
            width: contentWidth,
            height: constraints.hasBoundedHeight
                ? constraints.maxHeight
                : null,
            child: child,
          ),
        );
      },
    );
  }
}
