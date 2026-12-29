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
  bool _userAdjustedCamera = false;
  bool _overviewMode = false;

  bool get _conservative {
    return widget.layout.graph.nodes.length >
        GraphMetrics.denseGraphThreshold;
  }

  bool _desktop(Size size) {
    return size.width >=
        MapGeometry.desktopBreakpoint;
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

      _userAdjustedCamera = false;

      _overviewMode = false;
    } else if (oldWidget.layout != widget.layout &&
        selected != null &&
        oldWidget.selectedId == selected &&
        _camera != null) {
      final previous =
          oldWidget.layout.positions[selected];

      final current =
          widget.layout.positions[selected];

      if (_overviewMode && !_viewport.isEmpty) {
        _cancelCameraMotion();

        _camera = _overviewCamera(_viewport);
      } else if (previous != null &&
          current != null &&
          previous != current) {
        _cancelCameraMotion();

        _camera = _camera!.pan(
          (previous - current) * _camera!.scale,
        );
      }
    }

    if (widget.centerRequest !=
            oldWidget.centerRequest &&
        selected != null &&
        !_viewport.isEmpty) {
      final position =
          widget.layout.positions[selected];

      if (position != null) {
        _overviewMode = false;

        _userAdjustedCamera = true;

        _animateCamera(
          _readableCamera(
            position,
            _viewport,
          ),
        );
      }
    }

    if (oldWidget.selectedId != widget.selectedId ||
        oldWidget.criticalOnly !=
            widget.criticalOnly ||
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

  Rect _availableArea(Size size) {
    if (_desktop(size)) {
      return Offset.zero & size;
    }

    final horizontal =
        size.width < 360 ? 10.0 : 14.0;

    final top = math.min(
      120.0,
      size.height * .24,
    );

    final bottom = math.min(
      math.max(
        widget.bottomInset + 12,
        widget.selectedId == null
            ? 16.0
            : 126.0,
      ),
      size.height * .32,
    );

    final area = Rect.fromLTRB(
      horizontal,
      top,
      size.width - horizontal,
      size.height - bottom,
    );

    if (area.width < 80 ||
        area.height < 60) {
      return Offset.zero & size;
    }

    return area;
  }

  double _openingScale(Size size) {
    final area = _availableArea(size);

    final requiredWidth =
        GraphMetrics.columnSpacing * 2 +
            MapGeometry.nodeRadius * 2 +
            12;

    final widthScale =
        area.width / requiredWidth;

    final requiredHeight =
        GraphMetrics.rowSpacing +
            MapGeometry.selectedRadius * 2 +
            64;

    final heightScale =
        area.height / requiredHeight;

    final minimum = size.width >= 380 &&
            area.height >= requiredHeight
        ? GraphMetrics.initialDetailZoom
        : .78;

    return math
        .min(
          widthScale,
          heightScale,
        )
        .clamp(
          minimum,
          GraphMetrics.readableZoom,
        )
        .toDouble();
  }

  GraphCamera _overviewCamera(Size size) {
    final area = _availableArea(size);

    final fit = GraphCamera.fit(
      widget.layout.bounds,
      area.size,
    );

    return GraphCamera(
      scale: fit.scale,
      offset: fit.offset + area.topLeft,
    );
  }

  GraphCamera _readableCamera(
    Offset position,
    Size size,
  ) {
    final area = _availableArea(size);

    final currentScale = _camera?.scale ??
        GraphMetrics.readableZoom;

    final scale = math.max(
      GraphMetrics.readableZoom,
      currentScale,
    ).clamp(
      GraphMetrics.minimumZoom,
      GraphMetrics.maximumZoom,
    ).toDouble();

    return GraphCamera(
      scale: scale,
      offset: area.center - position * scale,
    );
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

    if (!_desktop(size)) {
      final selected =
          layout.positions[widget.selectedId];

      if (selected == null) {
        return _overviewCamera(size);
      }

      final scale = _openingScale(size);

      final area = _availableArea(size);

      return GraphCamera(
        scale: scale,
        offset: area.center - selected * scale,
      );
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

    _overviewMode = true;

    _userAdjustedCamera = true;

    _animateCamera(
      _overviewCamera(_viewport),
    );
  }

  void _centerSelected() {
    final position =
        widget.layout.positions[widget.selectedId];

    if (position == null || _viewport.isEmpty) {
      return;
    }

    _overviewMode = false;

    _userAdjustedCamera = true;

    _animateCamera(
      _readableCamera(
        position,
        _viewport,
      ),
    );
  }

  void _resetZoom() {
    final camera = _camera;

    if (camera == null) {
      return;
    }

    _overviewMode = false;

    _userAdjustedCamera = true;

    _animateCamera(
      camera.zoomAt(
        1,
        _availableArea(_viewport).center,
      ),
    );
  }

  void _zoom(double factor) {
    final camera = _camera;

    if (camera == null) {
      return;
    }

    _overviewMode = false;

    _userAdjustedCamera = true;

    _animateCamera(
      camera.zoomAt(
        camera.scale * factor,
        _availableArea(_viewport).center,
      ),
    );
  }

  void _pan(Offset delta) {
    final camera = _camera;

    if (camera == null) {
      return;
    }

    _cancelCameraMotion();

    _overviewMode = false;

    _userAdjustedCamera = true;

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

    final position = widget.layout.positions[id];

    final wasOverview = _overviewMode ||
        camera.scale <
            GraphMetrics.initialDetailZoom;

    widget.onSelected(id);

    if (position == null ||
        _viewport.isEmpty) {
      return;
    }

    final area = _availableArea(_viewport);

    final screenPosition =
        camera.toScreen(position);

    final nearEdge = !_desktop(_viewport) &&
        !area.deflate(38).contains(
              screenPosition,
            );

    if (wasOverview || nearEdge) {
      _overviewMode = false;

      _userAdjustedCamera = true;

      _animateCamera(
        _readableCamera(
          position,
          _viewport,
        ),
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

  void _scaleStart(
    ScaleStartDetails details,
  ) {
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

  void _scaleUpdate(
    ScaleUpdateDetails details,
  ) {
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

    _overviewMode = false;

    _userAdjustedCamera = true;

    setState(() {
      _camera = GraphCamera(
        scale: scale,
        offset: details.localFocalPoint -
            _gestureAnchor * scale,
      );
    });
  }

  void _pointerSignal(
    PointerSignalEvent event,
  ) {
    if (event is! PointerScrollEvent) {
      return;
    }

    GestureBinding.instance.pointerSignalResolver
        .register(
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

        _overviewMode = false;

        _userAdjustedCamera = true;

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

  Widget _gestureLayer() {
    final editingEnabled =
        widget.onEditRequested != null &&
            widget.onPositionSelected == null;

    return Listener(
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
                  _editAt(details.localPosition);
                }
              : null,
          onScaleStart: _scaleStart,
          onScaleUpdate: _scaleUpdate,
          onScaleEnd: (_) {
            _gestureStart = null;
          },
          child: const SizedBox.expand(),
        ),
      ),
    );
  }

  Widget _mobileCameraControls(
    BuildContext context,
  ) {
    final strings = MapStrings.of(context);

    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        MapIconControl(
          key: const ValueKey('map-fit-mobile'),
          icon: Icons.fit_screen_outlined,
          label: strings.fit,
          size: 44,
          onPressed: _fit,
        ),

        const MapSeparator(),

        MapIconControl(
          key: const ValueKey('map-center-mobile'),
          icon: Icons.my_location_rounded,
          label: strings.center,
          size: 44,
          onPressed: widget.selectedId == null
              ? null
              : _centerSelected,
        ),
      ],
    );
  }

  Widget _desktopCameraControls(
    BuildContext context,
  ) {
    final strings = MapStrings.of(context);

    final percentage =
        ((_camera?.scale ?? 1) * 100).round();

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
                  _zoom(
                    1 / GraphMetrics.zoomStep,
                  );
                },
              ),

              Tooltip(
                message: strings.resetZoom,
                child: InkWell(
                  onTap: _resetZoom,
                  borderRadius:
                      MapGeometry.pillBorder,
                  child: SizedBox(
                    width: 64,
                    height: 42,
                    child: Center(
                      child: Text(
                        '$percentage%',
                        maxLines: 1,
                        overflow:
                            TextOverflow.ellipsis,
                        style:
                            MapGeometry.bodyStyle(
                          context,
                        ),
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
                onPressed:
                    widget.selectedId == null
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

    final scaler =
        MediaQuery.textScalerOf(context);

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
        ): () => _zoom(
          1 / GraphMetrics.zoomStep,
        ),

        const SingleActivator(
          LogicalKeyboardKey.arrowLeft,
        ): () => _pan(
          const Offset(
            GraphMetrics.keyboardPan,
            0,
          ),
        ),

        const SingleActivator(
          LogicalKeyboardKey.arrowRight,
        ): () => _pan(
          const Offset(
            -GraphMetrics.keyboardPan,
            0,
          ),
        ),

        const SingleActivator(
          LogicalKeyboardKey.arrowUp,
        ): () => _pan(
          const Offset(
            0,
            GraphMetrics.keyboardPan,
          ),
        ),

        const SingleActivator(
          LogicalKeyboardKey.arrowDown,
        ): () => _pan(
          const Offset(
            0,
            -GraphMetrics.keyboardPan,
          ),
        ),
      },
      child: Focus(
        focusNode: _focusNode,
        child: LayoutBuilder(
          builder: (context, constraints) {
            final size = constraints.biggest;

            if (size.isEmpty ||
                !size.width.isFinite ||
                !size.height.isFinite) {
              return const SizedBox.shrink();
            }

            final desktop = _desktop(size);

            if (_camera == null) {
              _camera = _initialCamera(size);
            } else if (!_viewport.isEmpty &&
                size != _viewport) {
              _cancelCameraMotion();

              final changedPlatform =
                  desktop != _desktop(_viewport);

              if (_overviewMode) {
                _camera = _overviewCamera(size);
              } else if (!_userAdjustedCamera ||
                  changedPlatform) {
                _camera = _initialCamera(size);
              } else {
                final previousArea =
                    _availableArea(_viewport);

                final currentArea =
                    _availableArea(size);

                final center = _camera!.toScene(
                  previousArea.center,
                );

                _camera = GraphCamera(
                  scale: _camera!.scale,
                  offset: currentArea.center -
                      center * _camera!.scale,
                );
              }
            }

            _viewport = size;

            return Stack(
              fit: StackFit.expand,
              children: [
                Semantics(
                  label: strings.graphSemantics,
                  child: GraphPaintSurface(
                    layout: widget.layout,
                    camera: _camera!,
                    colors: colors,
                    scaler: scaler,
                    selectedId: widget.selectedId,
                    criticalOnly:
                        widget.criticalOnly,
                    conservative: _conservative,
                    reduceTransparency:
                        reduceTransparency,
                    animation:
                        _selectionAnimation,
                    previewPosition:
                        widget.previewPosition,
                    gestureLayer: _gestureLayer(),
                    mobileControls: desktop
                        ? null
                        : _mobileCameraControls(
                            context,
                          ),
                  ),
                ),

                if (desktop &&
                    size.height >
                        widget.bottomInset + 64 &&
                    size.width >= 110)
                  Positioned(
                    left: 12,
                    bottom: 12,
                    child: _desktopCameraControls(
                      context,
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
