import 'package:flutter/material.dart';

import '../../../design_system/tokens/colors.dart';
import '../layout/graph_layout.dart';
import 'graph_painter.dart';
import 'graph_text_cache.dart';

/// Owns rendering resources for one graph canvas.
///
/// Graph data, camera position and selection continue to be
/// controlled by GraphCanvas.
class GraphPaintSurface extends StatefulWidget {
  const GraphPaintSurface({
    super.key,
    required this.layout,
    required this.camera,
    required this.colors,
    required this.scaler,
    required this.selectedId,
    required this.criticalOnly,
    required this.conservative,
    required this.reduceTransparency,
    required this.animation,
    this.previewPosition,
  });

  final GraphLayout layout;
  final GraphCamera camera;
  final AppColors colors;
  final TextScaler scaler;

  final String? selectedId;

  final bool criticalOnly;
  final bool conservative;
  final bool reduceTransparency;

  final Animation<double> animation;

  final Offset? previewPosition;

  @override
  State<GraphPaintSurface> createState() => _GraphPaintSurfaceState();
}

class _GraphPaintSurfaceState extends State<GraphPaintSurface> {
  final GraphTextCache _textCache = GraphTextCache();

  @override
  void didUpdateWidget(covariant GraphPaintSurface oldWidget) {
    super.didUpdateWidget(oldWidget);

    final projectChanged =
        oldWidget.layout.graph.projectId != widget.layout.graph.projectId;

    final scalerChanged = oldWidget.scaler != widget.scaler;

    if (projectChanged || scalerChanged) {
      _textCache.clear();
    }
  }

  @override
  void dispose() {
    _textCache.dispose();

    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return RepaintBoundary(
      child: CustomPaint(
        painter: ProjectGraphPainter(
          layout: widget.layout,
          camera: widget.camera,
          colors: widget.colors,
          scaler: widget.scaler,
          selectedId: widget.selectedId,
          criticalOnly: widget.criticalOnly,
          conservative: widget.conservative,
          reduceTransparency: widget.reduceTransparency,
          animation: widget.animation,
          previewPosition: widget.previewPosition,
          textCache: _textCache,
        ),
        child: const SizedBox.expand(),
      ),
    );
  }
}
