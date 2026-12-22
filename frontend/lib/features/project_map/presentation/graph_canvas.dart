import 'dart:math' as math;

import 'package:flutter/gestures.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../design_system/components/controls.dart';
import '../../../design_system/motion/motion_policy.dart';
import '../../../design_system/theme/appearance.dart';
import '../../../design_system/tokens/colors.dart';
import '../../../design_system/tokens/geometry.dart';
import '../../../design_system/tokens/graph.dart';
import '../../../design_system/tokens/motion.dart';
import '../layout/graph_layout.dart';
import 'graph_painter.dart';

class GraphCanvas extends StatefulWidget {
  const GraphCanvas({
    super.key,
    required this.layout,
    required this.selectedId,
    required this.criticalOnly,
    required this.onSelected,
    required this.centerRequest,
    this.onPositionSelected,
    this.previewPosition,
  });

  final GraphLayout layout;
  final String? selectedId;
  final bool criticalOnly;

  final ValueChanged<String> onSelected;
  final int centerRequest;

  final ValueChanged<Offset>? onPositionSelected;
  final Offset? previewPosition;

  @override
  State<GraphCanvas> createState() => _GraphCanvasState();
}

class _GraphCanvasState extends State<GraphCanvas>
    with SingleTickerProviderStateMixin {
  late final AnimationController _animation;

  final FocusNode _focusNode = FocusNode();

  GraphCamera? _camera;
  GraphCamera? _gestureStart;

  Offset _gestureAnchor = Offset.zero;

  Size _viewport = Size.zero;

  bool _animate = false;

  bool get _conservative =>
      widget.layout.graph.nodes.length > GraphMetrics.denseGraphThreshold;

  @override
  void initState() {
    super.initState();

    _animation = AnimationController(
      vsync: this,
      duration: AppMotion.path,
      value: 1,
    );
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();

    final policy = MotionPolicy.of(
      context,
      quality: _conservative
          ? RenderQuality.conservative
          : RenderQuality.standard,
    );

    _animate = policy.transitions;

    if (!_animate) {
      _animation.stop();
      _animation.value = 1;
    }
  }

  @override
  void didUpdateWidget(covariant GraphCanvas oldWidget) {
    super.didUpdateWidget(oldWidget);

    final selected = widget.selectedId;

    if (widget.layout.graph.projectId != oldWidget.layout.graph.projectId) {
      _camera = null;
    } else if (selected != null &&
        selected == oldWidget.selectedId &&
        widget.layout != oldWidget.layout &&
        _camera != null) {
      final previous = oldWidget.layout.positions[selected];
      final current = widget.layout.positions[selected];

      if (previous != null && current != null) {
        _camera = _camera!.pan((previous - current) * _camera!.scale);
      }
    }

    if (widget.centerRequest != oldWidget.centerRequest &&
        selected != null &&
        !_viewport.isEmpty) {
      final position = widget.layout.positions[selected];

      if (position != null) {
        _camera = (_camera ?? GraphCamera.fit(widget.layout.bounds, _viewport))
            .centerOn(position, _viewport);
      }
    }

    if (oldWidget.selectedId != widget.selectedId ||
        oldWidget.criticalOnly != widget.criticalOnly ||
        oldWidget.layout != widget.layout) {
      if (_animate && !_conservative) {
        _animation.forward(from: 0);
      } else {
        _animation.value = 1;
      }
    }
  }

  void _fit() {
    if (_viewport.isEmpty) return;

    setState(() {
      _camera = GraphCamera.fit(widget.layout.bounds, _viewport);
    });
  }

  void _zoom(double factor) {
    final camera = _camera;

    if (camera == null) return;

    setState(() {
      _camera = camera.zoomAt(
        camera.scale * factor,
        _viewport.center(Offset.zero),
      );
    });
  }

  void _pan(Offset delta) {
    final camera = _camera;

    if (camera == null) return;

    setState(() {
      _camera = camera.pan(delta);
    });
  }

  void _tap(TapUpDetails details) {
    final camera = _camera;

    if (camera == null) return;

    _focusNode.requestFocus();

    final point = camera.toScene(details.localPosition);

    if (widget.onPositionSelected != null) {
      widget.onPositionSelected!(point);
      return;
    }

    final id = widget.layout.hitTest(point, criticalOnly: widget.criticalOnly);

    if (id != null) {
      widget.onSelected(id);
    }
  }

  void _scaleStart(ScaleStartDetails details) {
    final camera = _camera;

    if (camera == null) return;

    _gestureStart = camera;
    _gestureAnchor = camera.toScene(details.localFocalPoint);
  }

  void _scaleUpdate(ScaleUpdateDetails details) {
    final start = _gestureStart;

    if (start == null) return;

    final scale = (start.scale * details.scale)
        .clamp(GraphMetrics.minimumZoom, GraphMetrics.maximumZoom)
        .toDouble();

    setState(() {
      _camera = GraphCamera(
        scale: scale,
        offset: details.localFocalPoint - _gestureAnchor * scale,
      );
    });
  }

  void _pointerSignal(PointerSignalEvent event) {
    if (event is! PointerScrollEvent) return;

    final camera = _camera;

    if (camera == null) return;

    GestureBinding.instance.pointerSignalResolver.register(event, (_) {
      if (!mounted) return;

      final factor = math.exp(
        -event.scrollDelta.dy * GraphMetrics.wheelSensitivity,
      );

      setState(() {
        _camera = camera.zoomAt(camera.scale * factor, event.localPosition);
      });
    });
  }

  @override
  void dispose() {
    _focusNode.dispose();
    _animation.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final colors = AppColors.of(context);

    final reduceTransparency = AppearanceScope.settingsOf(
      context,
    ).reduceTransparency;

    final scaler = MediaQuery.textScalerOf(context);

    return CallbackShortcuts(
      bindings: {
        const SingleActivator(LogicalKeyboardKey.keyF): _fit,
        const SingleActivator(LogicalKeyboardKey.equal): () =>
            _zoom(GraphMetrics.zoomStep),
        const SingleActivator(LogicalKeyboardKey.minus): () =>
            _zoom(1 / GraphMetrics.zoomStep),
        const SingleActivator(LogicalKeyboardKey.arrowLeft): () =>
            _pan(const Offset(GraphMetrics.keyboardPan, 0)),
        const SingleActivator(LogicalKeyboardKey.arrowRight): () =>
            _pan(const Offset(-GraphMetrics.keyboardPan, 0)),
        const SingleActivator(LogicalKeyboardKey.arrowUp): () =>
            _pan(const Offset(0, GraphMetrics.keyboardPan)),
        const SingleActivator(LogicalKeyboardKey.arrowDown): () =>
            _pan(const Offset(0, -GraphMetrics.keyboardPan)),
      },
      child: Focus(
        focusNode: _focusNode,
        child: LayoutBuilder(
          builder: (context, constraints) {
            final size = Size(constraints.maxWidth, constraints.maxHeight);

            if (size.isEmpty) {
              return const SizedBox.shrink();
            }

            if (_camera == null) {
              _camera = GraphCamera.fit(widget.layout.bounds, size);
            } else if (!_viewport.isEmpty && size != _viewport) {
              final center = _camera!.toScene(_viewport.center(Offset.zero));

              _camera = GraphCamera(
                scale: _camera!.scale,
                offset: size.center(Offset.zero) - center * _camera!.scale,
              );
            }

            _viewport = size;

            return Stack(
              children: [
                Positioned.fill(
                  child: Semantics(
                    label:
                        'Project dependency graph. '
                        'Use the task list to select a task. '
                        'Arrow keys pan and F fits the graph.',
                    child: Listener(
                      onPointerSignal: _pointerSignal,
                      child: MouseRegion(
                        cursor: SystemMouseCursors.grab,
                        child: GestureDetector(
                          behavior: HitTestBehavior.opaque,
                          onTapUp: _tap,
                          onScaleStart: _scaleStart,
                          onScaleUpdate: _scaleUpdate,
                          child: RepaintBoundary(
                            child: CustomPaint(
                              painter: ProjectGraphPainter(
                                layout: widget.layout,
                                camera: _camera!,
                                colors: colors,
                                scaler: scaler,
                                selectedId: widget.selectedId,
                                criticalOnly: widget.criticalOnly,
                                conservative: _conservative,
                                reduceTransparency: reduceTransparency,
                                animation: _animation,
                                previewPosition: widget.previewPosition,
                              ),
                              child: const SizedBox.expand(),
                            ),
                          ),
                        ),
                      ),
                    ),
                  ),
                ),
                Positioned(
                  right: AppSpace.sm,
                  bottom: AppSpace.sm,
                  child: DecoratedBox(
                    decoration: BoxDecoration(
                      color: colors.surface,
                      borderRadius: AppRadius.controlBorder,
                    ),
                    child: Row(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        AppIconButton(
                          icon: Icons.remove_rounded,
                          label: 'Zoom out',
                          onPressed: () => _zoom(1 / GraphMetrics.zoomStep),
                        ),
                        AppIconButton(
                          icon: Icons.fit_screen_outlined,
                          label: 'Fit graph',
                          onPressed: _fit,
                        ),
                        AppIconButton(
                          icon: Icons.add_rounded,
                          label: 'Zoom in',
                          onPressed: () => _zoom(GraphMetrics.zoomStep),
                        ),
                      ],
                    ),
                  ),
                ),
              ],
            );
          },
        ),
      ),
    );
  }
}
