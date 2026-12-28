import 'package:flutter/material.dart';

import '../surfaces/glass_surface.dart';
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
          final desktop = windowClass.supportsInspector;

          final padding = desktop
              ? const EdgeInsets.all(AppSpace.lg)
              : scrollable
              ? const EdgeInsets.all(AppSpace.sm)
              : EdgeInsets.zero;

          final content = Align(
            alignment: Alignment.topCenter,
            child: ConstrainedBox(
              constraints: BoxConstraints(maxWidth: maximumWidth),
              child: SizedBox(
                width: double.infinity,
                child: Padding(padding: padding, child: child),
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

/// Desktop retains the glass workspace frame.
/// Mobile uses the complete available safe viewport,
/// without an additional floating-window border.
class AppWorkspaceSurface extends StatelessWidget {
  const AppWorkspaceSurface({super.key, required this.child});

  final Widget child;

  @override
  Widget build(BuildContext context) {
    return AdaptiveLayout(
      builder: (context, windowClass) {
        final desktop = windowClass.supportsInspector;

        return ClipRRect(
          borderRadius: desktop ? AppRadius.frameBorder : BorderRadius.zero,
          child: Stack(
            fit: StackFit.expand,
            children: [
              if (desktop)
                const Positioned.fill(
                  child: IgnorePointer(
                    child: GlassSurface(
                      role: GlassRole.frame,
                      padding: EdgeInsets.zero,
                      child: SizedBox.expand(),
                    ),
                  ),
                ),

              Padding(
                key: const ValueKey('workspace-body'),
                padding: desktop
                    ? AppSpace.content
                    : const EdgeInsets.symmetric(horizontal: AppSpace.xs),
                child: child,
              ),
            ],
          ),
        );
      },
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
