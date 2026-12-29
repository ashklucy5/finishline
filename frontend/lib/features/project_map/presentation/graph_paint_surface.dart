import 'package:flutter/material.dart';

import '../../../design_system/motion/motion_policy.dart';
import '../../../design_system/tokens/colors.dart';
import '../../../design_system/tokens/graph.dart';
import '../domain/project_graph.dart';
import '../layout/graph_layout.dart';
import 'graph_mesh.dart';
import 'graph_painter.dart';
import 'graph_text_cache.dart';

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
  State<GraphPaintSurface> createState() {
    return _GraphPaintSurfaceState();
  }
}

class _GraphPaintSurfaceState
    extends State<GraphPaintSurface>
    with SingleTickerProviderStateMixin, WidgetsBindingObserver {
  final GraphTextCache _textCache = GraphTextCache();

  final GraphMeshCache _meshCache = GraphMeshCache();

  late final AnimationController _flowController;

  List<GraphDependency> _connections = const [];

  bool _foreground = true;

  bool _motionAllowed = false;

  bool _pendingFlow = true;

  bool _dependenciesReady = false;

  bool get _dark {
    return widget.colors.canvas.computeLuminance() < .35;
  }

  bool get _canAnimate {
    return _foreground &&
        _motionAllowed &&
        !widget.conservative &&
        !widget.reduceTransparency &&
        widget.previewPosition == null &&
        widget.camera.scale >= GraphMetrics.detailZoom &&
        _connections.isNotEmpty;
  }

  @override
  void initState() {
    super.initState();

    WidgetsBinding.instance.addObserver(this);

    final state = WidgetsBinding.instance.lifecycleState;

    _foreground = state == null ||
        state == AppLifecycleState.resumed;

    _flowController = AnimationController(
      vsync: this,
      duration: const Duration(
        milliseconds: 3400,
      ),
    );

    _resolveConnections();
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();

    final policy = MotionPolicy.of(
      context,
      foreground: _foreground,
      quality: widget.conservative
          ? RenderQuality.conservative
          : RenderQuality.standard,
    );

    final wasAllowed = _motionAllowed;

    _motionAllowed = policy.transitions;

    if (_dependenciesReady &&
        !wasAllowed &&
        _motionAllowed) {
      _pendingFlow = true;
    }

    _dependenciesReady = true;

    _synchronizeFlow();
  }

  @override
  void didUpdateWidget(
    covariant GraphPaintSurface oldWidget,
  ) {
    super.didUpdateWidget(oldWidget);

    final projectChanged =
        oldWidget.layout.graph.projectId !=
            widget.layout.graph.projectId;

    final layoutChanged =
        oldWidget.layout != widget.layout;

    final selectionChanged =
        oldWidget.selectedId != widget.selectedId;

    final filterChanged =
        oldWidget.criticalOnly != widget.criticalOnly;

    final scalerChanged =
        oldWidget.scaler != widget.scaler;

    final graphRevisionChanged =
        oldWidget.layout.graph.revision !=
            widget.layout.graph.revision;

    if (projectChanged || scalerChanged) {
      _textCache.clear();
    }

    if (projectChanged) {
      _meshCache.clear();
    }

    if (layoutChanged ||
        selectionChanged ||
        filterChanged ||
        projectChanged) {
      final previous = _connections;

      _resolveConnections();

      final changed = !_sameConnections(
        previous,
        _connections,
      );

      if (selectionChanged ||
          projectChanged ||
          graphRevisionChanged ||
          filterChanged ||
          changed) {
        _pendingFlow = true;
      }
    }

    final enteredDetailedZoom =
        oldWidget.camera.scale < GraphMetrics.detailZoom &&
            widget.camera.scale >= GraphMetrics.detailZoom;

    final previewFinished =
        oldWidget.previewPosition != null &&
            widget.previewPosition == null;

    if (enteredDetailedZoom || previewFinished) {
      _pendingFlow = true;
    }

    if (oldWidget.reduceTransparency &&
        !widget.reduceTransparency) {
      _pendingFlow = true;
    }

    if (oldWidget.conservative &&
        !widget.conservative) {
      _pendingFlow = true;
    }

    _synchronizeFlow();
  }

  bool _sameConnections(
    List<GraphDependency> previous,
    List<GraphDependency> current,
  ) {
    if (previous.length != current.length) {
      return false;
    }

    for (var index = 0;
        index < previous.length;
        index++) {
      final a = previous[index];

      final b = current[index];

      if (a.from != b.from ||
          a.to != b.to ||
          a.type != b.type ||
          a.reasonCode != b.reasonCode) {
        return false;
      }
    }

    return true;
  }

  void _resolveConnections() {
    if (widget.conservative ||
        widget.selectedId == null) {
      _connections = const [];

      return;
    }

    _connections = GraphFlowPolicy.connections(
      layout: widget.layout,
      selectedId: widget.selectedId,
      criticalOnly: widget.criticalOnly,
    );
  }

  void _synchronizeFlow() {
    if (!_dependenciesReady) {
      return;
    }

    if (!_canAnimate) {
      if (_flowController.isAnimating) {
        _flowController.stop(
          canceled: false,
        );
      }

      if (_flowController.value != 0) {
        _flowController.value = 0;
      }

      return;
    }

    if (!_pendingFlow) {
      return;
    }

    _pendingFlow = false;

    _flowController.forward(from: 0);
  }

  @override
  void didChangeAppLifecycleState(
    AppLifecycleState state,
  ) {
    if (!mounted) {
      return;
    }

    final foreground =
        state == AppLifecycleState.resumed;

    if (_foreground == foreground) {
      return;
    }

    _foreground = foreground;

    final policy = MotionPolicy.of(
      context,
      foreground: foreground,
      quality: widget.conservative
          ? RenderQuality.conservative
          : RenderQuality.standard,
    );

    _motionAllowed = policy.transitions;

    if (foreground) {
      _pendingFlow = true;
    }

    _synchronizeFlow();
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);

    _flowController.dispose();

    _textCache.dispose();

    _meshCache.clear();

    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return RepaintBoundary(
      child: Stack(
        fit: StackFit.expand,
        clipBehavior: Clip.hardEdge,
        children: [
          Positioned.fill(
            child: IgnorePointer(
              child: RepaintBoundary(
                child: CustomPaint(
                  key: const ValueKey(
                    'project-map-mesh',
                  ),
                  painter: GraphMeshPainter(
                    camera: widget.camera,
                    dark: _dark,
                    conservative: widget.conservative,
                    reduceTransparency:
                        widget.reduceTransparency,
                    cache: _meshCache,
                  ),
                  isComplex: !widget.conservative,
                  willChange: false,
                ),
              ),
            ),
          ),
          Positioned.fill(
            child: IgnorePointer(
              child: RepaintBoundary(
                child: CustomPaint(
                  key: const ValueKey(
                    'project-map-connections',
                  ),
                  painter: GraphConnectionPainter(
                    layout: widget.layout,
                    camera: widget.camera,
                    dark: _dark,
                    selectedId: widget.selectedId,
                    criticalOnly: widget.criticalOnly,
                    conservative: widget.conservative,
                    reduceTransparency:
                        widget.reduceTransparency,
                    previewPosition:
                        widget.previewPosition,
                  ),
                  isComplex: true,
                  willChange: false,
                ),
              ),
            ),
          ),
          Positioned.fill(
            child: IgnorePointer(
              child: RepaintBoundary(
                child: CustomPaint(
                  key: const ValueKey(
                    'project-map-flow',
                  ),
                  painter: GraphFlowPainter(
                    layout: widget.layout,
                    camera: widget.camera,
                    dark: _dark,
                    connections: _connections,
                    animation: _flowController,
                  ),
                  willChange: true,
                ),
              ),
            ),
          ),
          Positioned.fill(
            child: RepaintBoundary(
              child: CustomPaint(
                key: const ValueKey(
                  'project-map-nodes',
                ),
                painter: ProjectGraphPainter(
                  layout: widget.layout,
                  camera: widget.camera,
                  colors: widget.colors,
                  scaler: widget.scaler,
                  selectedId: widget.selectedId,
                  criticalOnly: widget.criticalOnly,
                  conservative: widget.conservative,
                  reduceTransparency:
                      widget.reduceTransparency,
                  animation: widget.animation,
                  previewPosition:
                      widget.previewPosition,
                  textCache: _textCache,
                  nodesOnly: true,
                ),
                isComplex: true,
                willChange: false,
                child: const SizedBox.expand(),
              ),
            ),
          ),
        ],
      ),
    );
  }
}
