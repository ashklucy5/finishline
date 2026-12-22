import 'package:flutter/material.dart';

import '../tokens/geometry.dart';

typedef AdaptiveBuilder =
    Widget Function(BuildContext context, WindowClass windowClass);

class AdaptiveLayout extends StatelessWidget {
  const AdaptiveLayout({super.key, required this.builder});

  final AdaptiveBuilder builder;

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (context, constraints) {
        return builder(context, WindowClass.resolve(constraints.maxWidth));
      },
    );
  }
}

class AppSafeContent extends StatelessWidget {
  const AppSafeContent({
    super.key,
    required this.child,
    this.maximumWidth = AppSize.workspaceWidth,
    this.scrollable = false,
  });

  final Widget child;
  final double maximumWidth;
  final bool scrollable;

  @override
  Widget build(BuildContext context) {
    return SafeArea(
      child: AdaptiveLayout(
        builder: (context, windowClass) {
          final inset = windowClass == WindowClass.compact
              ? AppSpace.sm
              : AppSpace.lg;

          final content = Align(
            alignment: Alignment.topCenter,
            child: ConstrainedBox(
              constraints: BoxConstraints(maxWidth: maximumWidth),
              child: SizedBox(
                width: double.infinity,
                child: Padding(padding: EdgeInsets.all(inset), child: child),
              ),
            ),
          );

          if (!scrollable) {
            return content;
          }

          return SingleChildScrollView(
            keyboardDismissBehavior: ScrollViewKeyboardDismissBehavior.onDrag,
            child: content,
          );
        },
      ),
    );
  }
}

class AdaptiveInspectorLayout extends StatelessWidget {
  const AdaptiveInspectorLayout({
    super.key,
    required this.workspace,
    required this.inspector,
  });

  final Widget workspace;
  final Widget inspector;

  @override
  Widget build(BuildContext context) {
    return AdaptiveLayout(
      builder: (context, windowClass) {
        if (windowClass.supportsInspector) {
          return Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(child: workspace),

              const SizedBox(width: AppSpace.md),

              SizedBox(width: AppSize.desktopInspector, child: inspector),
            ],
          );
        }

        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            workspace,
            const SizedBox(height: AppSpace.md),
            inspector,
          ],
        );
      },
    );
  }
}
