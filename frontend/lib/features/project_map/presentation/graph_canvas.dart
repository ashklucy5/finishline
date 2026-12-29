import 'dart:math' as math;

import 'package:flutter/gestures.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../design_system/motion/motion_policy.dart';
import '../../../design_system/theme/appearance.dart';
import '../../../design_system/tokens/colors.dart';
import '../../../design_system/tokens/graph.dart';
import '../../../design_system/tokens/map_tokens.dart';
import '../../../design_system/tokens/motion.dart';

import '../layout/graph_layout.dart';

import 'graph_paint_surface.dart';
import 'map_glass.dart';
import 'map_strings.dart';

class GraphCanvas extends StatefulWidget {
  const GraphCanvas({
    super.key,
    required this.layout,
    required this.selectedId,
    required this.criticalOnly,
    required this.onSelected,
    required this.centerRequest,
    this.onEditRequested,
    this.onPositionSelected,
    this.previewPosition,
    this.bottomInset = 0,
  });

  final GraphLayout layout;

  final String? selectedId;

  final bool criticalOnly;

  final ValueChanged<String> onSelected;

  final int centerRequest;

  final ValueChanged<String>? onEditRequested;

  final ValueChanged<Offset>? onPositionSelected;

  final Offset? previewPosition;

  final double bottomInset;

  @override
  State<GraphCanvas> createState() {
    return _GraphCanvasState();
  }
}

class _GraphCanvasState extends State<GraphCanvas>
    with TickerProviderStateMixin {
  late final AnimationController _selectionAnimation;

  late final AnimationController _cameraAnimation;

  final FocusNode _focusNode = FocusNode();

  GraphCamera? _camera;

  GraphCamera? _cameraFrom;

  GraphCamera? _cameraTo;

  GraphCamera? _gestureStart;

  Offset _gestureAnchor = Offset.zero;

  Offset _editPoint = Offset.zero;

  Size _viewport = Size.zero;

  bool _animate = false;

  bool _entered = false;

  bool get _conservative {
    return widget.layout.graph.nodes.length >
        GraphMetrics.denseGraphThreshold;
  }

  @override
  void initState() {
    super.initState();

    _selectionAnimation = AnimationController(
      vsync: this,
      duration: MapGeometry.selectionDuration,
      value: 1,
    );

    _cameraAnimation = AnimationController(
      vsync: this,
      duration: MapGeometry.cameraDuration,
    )..addListener(_cameraTick);
  }

  void _cameraTick() {
    final from = _cameraFrom;

    final to = _cameraTo;

    if (!mounted || from == null || to == null) {
      return;
    }

    setState(() {
      _camera = GraphCamera.interpolate(
        from,
        to,
        AppMotion.standard.transform(
          _cameraAnimation.value,
        ),
      );
    });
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
      _selectionAnimation.stop();

      _selectionAnimation.value = 1;

      _cancelCameraMotion();
    } else if (!_entered && !_conservative) {
      _entered = true;

      _selectionAnimation.forward(from: 0);
    }
  }

  @override
  void didUpdateWidget(
    covariant GraphCanvas oldWidget,
  ) {
    super.didUpdateWidget(oldWidget);

    final selected = widget.selectedId;

    final projectChanged =
        oldWidget.layout.graph.projectId !=
            widget.layout.graph.projectId;

    if (projectChanged) {
      _cancelCameraMotion();

      _camera = null;

      _gestureStart = null;
    } else if (oldWidget.layout != widget.layout &&
        selected != null &&
        oldWidget.selectedId == selected &&
        _camera != null) {
      _cancelCameraMotion();

      final previous =
          oldWidget.layout.positions[selected];

      final current =
          widget.layout.positions[selected];

      if (previous != null && current != null) {
        _camera = _camera!.pan(
          (previous - current) * _camera!.scale,
        );
      }
    }

    if (widget.centerRequest !=
            oldWidget.centerRequest &&
        selected != null &&
        !_viewport.isEmpty) {
      final position = widget.layout.positions[selected];

      if (position != null) {
        final current = _camera ??
            GraphCamera.initial(
              widget.layout,
              _viewport,
              selected,
            );

        _animateCamera(
          current.centerOn(
            position,
            _viewport,
          ),
        );
      }
    }

    if (oldWidget.selectedId != widget.selectedId ||
        oldWidget.criticalOnly != widget.criticalOnly ||
        oldWidget.layout != widget.layout) {
      if (_animate && !_conservative) {
        _selectionAnimation.forward(from: 0);
      } else {
        _selectionAnimation.value = 1;
      }
    }
  }

  void _cancelCameraMotion() {
    _cameraAnimation.stop();

    _cameraFrom = null;

    _cameraTo = null;
  }

  void _animateCamera(GraphCamera target) {
    _cancelCameraMotion();

    final current = _camera;

    if (!_animate ||
        _conservative ||
        current == null) {
      setState(() {
        _camera = target;
      });

      return;
    }

    _cameraFrom = current;

    _cameraTo = target;

    _cameraAnimation.forward(from: 0);
  }

  GraphCamera _initialCamera(Size size) {
    final layout = widget.layout;

    final fit = GraphCamera.fit(
      layout.bounds,
      size,
    );

    if (layout.positions.isEmpty) {
      return fit;
    }

    if (fit.scale < .72 ||
        layout.graph.nodes.length > 80) {
      return GraphCamera.initial(
        layout,
        size,
        widget.selectedId,
      );
    }

    final availableWidth = math.max(
      1.0,
      size.width - 80,
    );

    final availableHeight = math.max(
      1.0,
      size.height - 100,
    );

    final rawBounds = layout.bounds.deflate(
      GraphMetrics.cullPadding,
    );

    final scaledWidth = availableWidth /
        math.max(rawBounds.width + 90, 1.0);

    final scaledHeight = availableHeight /
        math.max(rawBounds.height + 100, 1.0);

    final scale = math.min(
      scaledWidth,
      scaledHeight,
    ).clamp(.72, 1.6).toDouble();

    return GraphCamera(
      scale: scale,
      offset: size.center(Offset.zero) -
          layout.bounds.center * scale,
    );
  }

  void _fit() {
    if (_viewport.isEmpty) {
      return;
    }

    _animateCamera(
      GraphCamera.fit(
        widget.layout.bounds,
        _viewport,
      ),
    );
  }

  void _centerSelected() {
    final position =
        widget.layout.positions[widget.selectedId];

    if (position == null || _viewport.isEmpty) {
      return;
    }

    final current = _camera ??
        GraphCamera.initial(
          widget.layout,
          _viewport,
          widget.selectedId,
        );

    _animateCamera(
      current.centerOn(position, _viewport),
    );
  }

  void _resetZoom() {
    final camera = _camera;

    if (camera == null) {
      return;
    }

    _animateCamera(
      camera.zoomAt(
        1,
        _viewport.center(Offset.zero),
      ),
    );
  }

  void _zoom(double factor) {
    final camera = _camera;

    if (camera == null) {
      return;
    }

    _animateCamera(
      camera.zoomAt(
        camera.scale * factor,
        _viewport.center(Offset.zero),
      ),
    );
  }

  void _pan(Offset delta) {
    final camera = _camera;

    if (camera == null) {
      return;
    }

    _cancelCameraMotion();

    setState(() {
      _camera = camera.pan(delta);
    });
  }

  void _tap(TapUpDetails details) {
    final camera = _camera;

    if (camera == null) {
      return;
    }

    _focusNode.requestFocus();

    final scenePoint = camera.toScene(
      details.localPosition,
    );

    if (widget.onPositionSelected != null) {
      widget.onPositionSelected!(scenePoint);

      return;
    }

    final id = widget.layout.hitScreen(
      details.localPosition,
      camera,
      selectedId: widget.selectedId,
      criticalOnly: widget.criticalOnly,
    );

    if (id == null) {
      return;
    }

    widget.onSelected(id);

    final position = widget.layout.positions[id];

    if (position != null &&
        camera.scale < GraphMetrics.initialDetailZoom &&
        !_viewport.isEmpty) {
      _animateCamera(
        camera.centerOn(position, _viewport),
      );
    }
  }

  void _editAt(Offset point) {
    final camera = _camera;

    if (camera == null ||
        widget.onPositionSelected != null ||
        widget.onEditRequested == null) {
      return;
    }

    final id = widget.layout.hitScreen(
      point,
      camera,
      selectedId: widget.selectedId,
      criticalOnly: widget.criticalOnly,
    );

    if (id != null) {
      widget.onSelected(id);

      widget.onEditRequested!(id);
    }
  }

  void _scaleStart(ScaleStartDetails details) {
    final camera = _camera;

    if (camera == null) {
      return;
    }

    _cancelCameraMotion();

    _gestureStart = camera;

    _gestureAnchor = camera.toScene(
      details.localFocalPoint,
    );
  }

  void _scaleUpdate(ScaleUpdateDetails details) {
    final start = _gestureStart;

    if (start == null) {
      return;
    }

    final scale = (start.scale * details.scale)
        .clamp(
          GraphMetrics.minimumZoom,
          GraphMetrics.maximumZoom,
        )
        .toDouble();

    setState(() {
      _camera = GraphCamera(
        scale: scale,
        offset: details.localFocalPoint -
            _gestureAnchor * scale,
      );
    });
  }

  void _pointerSignal(PointerSignalEvent event) {
    if (event is! PointerScrollEvent) {
      return;
    }

    GestureBinding.instance.pointerSignalResolver.register(
      event,
      (_) {
        if (!mounted) {
          return;
        }

        final camera = _camera;

        if (camera == null) {
          return;
        }

        _cancelCameraMotion();

        final factor = math.exp(
          -event.scrollDelta.dy *
              GraphMetrics.wheelSensitivity,
        );

        setState(() {
          _camera = camera.zoomAt(
            camera.scale * factor,
            event.localPosition,
          );
        });
      },
    );
  }

  Widget _cameraControls(
    BuildContext context,
    bool desktop,
  ) {
    final strings = MapStrings.of(context);

    final percentage =
        ((_camera?.scale ?? 1) * 100).round();

    if (!desktop) {
      return MapGlass(
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            MapIconControl(
              icon: Icons.fit_screen_outlined,
              label: strings.fit,
              size: 38,
              onPressed: _fit,
            ),

            const MapSeparator(),

            MapIconControl(
              icon: Icons.my_location_rounded,
              label: strings.center,
              size: 38,
              onPressed: widget.selectedId == null
                  ? null
                  : _centerSelected,
            ),
          ],
        ),
      );
    }

    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        MapGlass(
          child: MapIconControl(
            icon: Icons.fullscreen_rounded,
            label: strings.fit,
            onPressed: _fit,
          ),
        ),

        const SizedBox(width: 12),

        MapGlass(
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              MapIconControl(
                icon: Icons.remove_rounded,
                label: strings.zoomOut,
                onPressed: () {
                  _zoom(1 / GraphMetrics.zoomStep);
                },
              ),

              Tooltip(
                message: strings.resetZoom,
                child: InkWell(
                  onTap: _resetZoom,
                  borderRadius: MapGeometry.pillBorder,
                  child: SizedBox(
                    width: 64,
                    height: 42,
                    child: Center(
                      child: Text(
                        '$percentage%',
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: MapGeometry.bodyStyle(context),
                      ),
                    ),
                  ),
                ),
              ),

              MapIconControl(
                icon: Icons.add_rounded,
                label: strings.zoomIn,
                onPressed: () {
                  _zoom(GraphMetrics.zoomStep);
                },
              ),

              const MapSeparator(),

              MapIconControl(
                icon: Icons.my_location_rounded,
                label: strings.center,
                onPressed: widget.selectedId == null
                    ? null
                    : _centerSelected,
              ),
            ],
          ),
        ),
      ],
    );
  }

  @override
  void dispose() {
    _focusNode.dispose();

    _cameraAnimation.dispose();

    _selectionAnimation.dispose();

    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final colors = AppColors.of(context);

    final strings = MapStrings.of(context);

    final reduceTransparency =
        AppearanceScope.settingsOf(context)
            .reduceTransparency;

    final scaler = MediaQuery.textScalerOf(context);

    final editingEnabled =
        widget.onEditRequested != null &&
        widget.onPositionSelected == null;

    return CallbackShortcuts(
      bindings: {
        const SingleActivator(
          LogicalKeyboardKey.keyF,
        ): _fit,

        const SingleActivator(
          LogicalKeyboardKey.home,
        ): _centerSelected,

        const SingleActivator(
          LogicalKeyboardKey.equal,
        ): () => _zoom(GraphMetrics.zoomStep),

        const SingleActivator(
          LogicalKeyboardKey.minus,
        ): () => _zoom(1 / GraphMetrics.zoomStep),

        const SingleActivator(
          LogicalKeyboardKey.arrowLeft,
        ): () => _pan(
          const Offset(GraphMetrics.keyboardPan, 0),
        ),

        const SingleActivator(
          LogicalKeyboardKey.arrowRight,
        ): () => _pan(
          const Offset(-GraphMetrics.keyboardPan, 0),
        ),

        const SingleActivator(
          LogicalKeyboardKey.arrowUp,
        ): () => _pan(
          const Offset(0, GraphMetrics.keyboardPan),
        ),

        const SingleActivator(
          LogicalKeyboardKey.arrowDown,
        ): () => _pan(
          const Offset(0, -GraphMetrics.keyboardPan),
        ),
      },
      child: Focus(
        focusNode: _focusNode,
        child: LayoutBuilder(
          builder: (context, constraints) {
            final size = Size(
              constraints.maxWidth,
              constraints.maxHeight,
            );

            if (size.isEmpty ||
                !size.width.isFinite ||
                !size.height.isFinite) {
              return const SizedBox.shrink();
            }

            final desktop =
                size.width >= MapGeometry.desktopBreakpoint;

            if (_camera == null) {
              _camera = _initialCamera(size);
            } else if (!_viewport.isEmpty &&
                size != _viewport) {
              _cancelCameraMotion();

              final center = _camera!.toScene(
                _viewport.center(Offset.zero),
              );

              _camera = GraphCamera(
                scale: _camera!.scale,
                offset: size.center(Offset.zero) -
                    center * _camera!.scale,
              );
            }

            _viewport = size;

            return Stack(
              fit: StackFit.expand,
              children: [
                Semantics(
                  label: strings.graphSemantics,
                  child: Listener(
                    onPointerSignal: _pointerSignal,
                    child: MouseRegion(
                      cursor: widget.onPositionSelected != null
                          ? SystemMouseCursors.precise
                          : SystemMouseCursors.grab,
                      child: GestureDetector(
                        behavior: HitTestBehavior.opaque,
                        onTapUp: _tap,
                        onDoubleTapDown: editingEnabled
                            ? (details) {
                                _editPoint =
                                    details.localPosition;
                              }
                            : null,
                        onDoubleTap: editingEnabled
                            ? () => _editAt(_editPoint)
                            : null,
                        onLongPressStart: editingEnabled
                            ? (details) {
                                _editAt(
                                  details.localPosition,
                                );
                              }
                            : null,
                        onScaleStart: _scaleStart,
                        onScaleUpdate: _scaleUpdate,
                        onScaleEnd: (_) {
                          _gestureStart = null;
                        },
                        child: GraphPaintSurface(
                          layout: widget.layout,
                          camera: _camera!,
                          colors: colors,
                          scaler: scaler,
                          selectedId: widget.selectedId,
                          criticalOnly: widget.criticalOnly,
                          conservative: _conservative,
                          reduceTransparency:
                              reduceTransparency,
                          animation: _selectionAnimation,
                          previewPosition:
                              widget.previewPosition,
                        ),
                      ),
                    ),
                  ),
                ),

                if (size.height >
                        widget.bottomInset + 64 &&
                    size.width >= 110)
                  Positioned(
                    left: desktop ? 12 : 8,
                    bottom: desktop
                        ? 12
                        : widget.bottomInset + 8,
                    child: _cameraControls(
                      context,
                      desktop,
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
