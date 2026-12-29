import 'dart:math' as math;

import 'package:flutter/material.dart';

import '../../../core/native/work_trail.dart';
import '../../../design_system/motion/motion_policy.dart';
import '../../../design_system/tokens/colors.dart';
import '../../../design_system/tokens/graph.dart';

import '../domain/project_graph.dart';
import '../layout/graph_layout.dart';

import 'graph_mesh.dart';
import 'graph_painter.dart';
import 'graph_text_cache.dart';
import 'map_glass.dart';
import 'map_strings.dart';
import 'map_trace.dart';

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
    this.mobileControls,
    this.gestureLayer,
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
  final Widget? mobileControls;
  final Widget? gestureLayer;

  @override
  State<GraphPaintSurface> createState() {
    return _GraphPaintSurfaceState();
  }
}

class _GraphPaintSurfaceState
    extends State<GraphPaintSurface>
    with
        SingleTickerProviderStateMixin,
        WidgetsBindingObserver {
  final GraphTextCache _textCache =
      GraphTextCache();

  final GraphMeshCache _meshCache =
      GraphMeshCache();

  late final AnimationController _flowController;

  List<GraphDependency> _connections = const [];

  WorkTrail _trail = const WorkTrail.empty();

  List<WorkTrailLink> _progressLinks = const [];

  bool _foreground = true;
  bool _motionAllowed = false;
  bool _pendingFlow = true;
  bool _dependenciesReady = false;
  bool _saving = false;
  bool _historyUnavailable = false;
  bool _historyReady = false;

  int _loadGeneration = 0;

  bool get _dark {
    return widget.colors.canvas
            .computeLuminance() <
        .35;
  }

  ProjectGraph get _graph => widget.layout.graph;

  String _tr(String english, String chinese) {
    return MapStrings.of(context).chinese
        ? chinese
        : english;
  }

  bool get _canAnimate {
    return _foreground &&
        _motionAllowed &&
        !widget.conservative &&
        !widget.reduceTransparency &&
        widget.previewPosition == null &&
        widget.camera.scale >=
            GraphMetrics.detailZoom &&
        _connections.isNotEmpty;
  }

  @override
  void initState() {
    super.initState();

    WidgetsBinding.instance.addObserver(this);

    final state =
        WidgetsBinding.instance.lifecycleState;

    _foreground = state == null ||
        state == AppLifecycleState.resumed;

    _flowController = AnimationController(
      vsync: this,
      duration: const Duration(
        milliseconds: 3400,
      ),
    );

    _resolveConnections();

    _loadTrail();
  }

  Future<void> _loadTrail() async {
    final generation = ++_loadGeneration;

    final graph = _graph;

    final statuses = {
      for (final task in graph.nodes)
        task.id: task.status,
    };

    final dependencies = [
      for (final edge in graph.edges)
        (edge.from, edge.to),
    ];

    try {
      final result = await WorkTrailStore.load(
        projectId: graph.projectId,
        statuses: statuses,
        dependencies: dependencies,
      );

      if (!mounted ||
          generation != _loadGeneration ||
          graph.projectId != _graph.projectId) {
        return;
      }

      setState(() {
        _trail = result;

        _progressLinks = result.links();

        _historyReady = true;

        _historyUnavailable = false;
      });
    } catch (_) {
      if (!mounted ||
          generation != _loadGeneration) {
        return;
      }

      final fallback = _trail.reconcile(
        current: statuses,
        recorded: const [],
        dependencies: dependencies,
      );

      setState(() {
        _trail = fallback;

        _progressLinks = fallback.links();

        _historyReady = true;

        _historyUnavailable = true;
      });
    }
  }

  void _message(String value) {
    if (!mounted) {
      return;
    }

    final messenger =
        ScaffoldMessenger.maybeOf(context);

    messenger?.hideCurrentSnackBar();

    messenger?.showSnackBar(
      SnackBar(
        content: Text(value),
        duration: const Duration(seconds: 3),
      ),
    );
  }

  Future<void> _saveTrail(
    WorkTrail next,
  ) async {
    if (_saving) {
      return;
    }

    final projectId = _graph.projectId;

    final generation = ++_loadGeneration;

    setState(() {
      _saving = true;
    });

    try {
      await WorkTrailStore.save(
        projectId,
        next,
      );

      if (!mounted ||
          generation != _loadGeneration ||
          projectId != _graph.projectId) {
        return;
      }

      setState(() {
        _trail = next;

        _progressLinks = next.links();

        _historyUnavailable = false;
      });

      _message(
        _tr(
          'Path updated.',
          '路径已更新。',
        ),
      );
    } catch (_) {
      if (!mounted) {
        return;
      }

      _message(
        _tr(
          'Could not save this path.',
          '无法保存此路径。',
        ),
      );
    } finally {
      if (mounted) {
        setState(() {
          _saving = false;
        });
      }
    }
  }

  Future<void> _editProgress() async {
    final selectedId = widget.selectedId;

    if (selectedId == null || _saving) {
      return;
    }

    if (!_historyReady) {
      await _loadTrail();

      if (!mounted ||
          widget.selectedId != selectedId) {
        return;
      }
    }

    final task = _graph.tasksById[selectedId];

    if (task == null || !mounted) {
      return;
    }

    final projectId = _graph.projectId;

    final snapshot = _trail;

    final graph = _graph;

    final mobile =
        widget.mobileControls != null;

    final WorkTrail? result;

    if (mobile) {
      result =
          await showModalBottomSheet<WorkTrail>(
        context: context,
        isScrollControlled: true,
        useSafeArea: true,
        showDragHandle: true,
        clipBehavior: Clip.antiAlias,
        shape: const RoundedRectangleBorder(
          borderRadius: BorderRadius.vertical(
            top: Radius.circular(26),
          ),
        ),
        builder: (context) {
          final keyboard =
              MediaQuery.viewInsetsOf(context)
                  .bottom;

          final height =
              MediaQuery.sizeOf(context).height;

          return Padding(
            padding: EdgeInsets.only(
              bottom: keyboard,
            ),
            child: SafeArea(
              top: false,
              child: SizedBox(
                height: math.max(
                  0.0,
                  math.min(
                    height * .72,
                    height - keyboard - 90,
                  ),
                ),
                child: _ProgressPathPicker(
                  graph: graph,
                  task: task,
                  trail: snapshot,
                  mobile: true,
                ),
              ),
            ),
          );
        },
      );
    } else {
      result = await showDialog<WorkTrail>(
        context: context,
        builder: (context) {
          return Dialog(
            clipBehavior: Clip.antiAlias,
            shape: RoundedRectangleBorder(
              borderRadius:
                  BorderRadius.circular(24),
            ),
            child: SizedBox(
              width: 480,
              height: math.min(
                580.0,
                MediaQuery.sizeOf(context)
                        .height *
                    .80,
              ),
              child: _ProgressPathPicker(
                graph: graph,
                task: task,
                trail: snapshot,
                mobile: false,
              ),
            ),
          );
        },
      );
    }

    if (!mounted ||
        result == null ||
        projectId != _graph.projectId ||
        selectedId != widget.selectedId) {
      return;
    }

    if (!identical(snapshot, _trail)) {
      _message(
        _tr(
          'The project changed. Please try again.',
          '项目已更改，请重试。',
        ),
      );

      return;
    }

    await _saveTrail(result);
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
        oldWidget.selectedId !=
            widget.selectedId;

    final filterChanged =
        oldWidget.criticalOnly !=
            widget.criticalOnly;

    final graphChanged = !identical(
      oldWidget.layout.graph,
      widget.layout.graph,
    );

    final graphRevisionChanged =
        oldWidget.layout.graph.revision !=
            widget.layout.graph.revision;

    if (projectChanged ||
        oldWidget.scaler != widget.scaler) {
      _textCache.clear();
    }

    if (projectChanged) {
      _meshCache.clear();

      _trail = const WorkTrail.empty();

      _progressLinks = const [];

      _historyReady = false;

      _historyUnavailable = false;
    }

    if (projectChanged ||
        graphRevisionChanged ||
        graphChanged) {
      _loadTrail();
    }

    if (layoutChanged ||
        selectionChanged ||
        filterChanged ||
        projectChanged ||
        oldWidget.conservative !=
            widget.conservative) {
      final previous = _connections;

      _resolveConnections();

      if (selectionChanged ||
          projectChanged ||
          graphRevisionChanged ||
          filterChanged ||
          !_sameConnections(
            previous,
            _connections,
          )) {
        _pendingFlow = true;
      }
    }

    if (oldWidget.camera.scale <
            GraphMetrics.detailZoom &&
        widget.camera.scale >=
            GraphMetrics.detailZoom) {
      _pendingFlow = true;
    }

    if (oldWidget.previewPosition != null &&
        widget.previewPosition == null) {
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

    for (var i = 0; i < previous.length; i++) {
      final a = previous[i];

      final b = current[i];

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

      _loadTrail();
    }

    _synchronizeFlow();
  }

  @override
  void dispose() {
    _loadGeneration++;

    WidgetsBinding.instance.removeObserver(this);

    _flowController.dispose();

    _textCache.dispose();

    _meshCache.clear();

    super.dispose();
  }

  Widget _progressButton({
    required bool mobile,
  }) {
    final size = mobile ? 44.0 : 42.0;

    return Tooltip(
      message: _tr(
        'Edit progress path',
        '编辑进度路径',
      ),
      child: SizedBox.square(
        key: const ValueKey(
          'map-progress-control',
        ),
        dimension: size,
        child: IconButton(
          padding: EdgeInsets.zero,
          onPressed: _saving
              ? null
              : _editProgress,
          style: IconButton.styleFrom(
            minimumSize: Size.square(size),
            maximumSize: Size.square(size),
            tapTargetSize:
                MaterialTapTargetSize.shrinkWrap,
          ),
          icon: _saving
              ? const SizedBox.square(
                  dimension: 17,
                  child: CircularProgressIndicator(
                    strokeWidth: 2,
                  ),
                )
              : Icon(
                  _historyUnavailable
                      ? Icons.sync_problem_rounded
                      : Icons.timeline_rounded,
                  size: mobile ? 22 : 20,
                  color: _historyUnavailable
                      ? (_dark
                          ? const Color(0xFFFFCC80)
                          : const Color(0xFF955B12))
                      : (_dark
                          ? const Color(0xFFD4BCF5)
                          : const Color(0xFF70519A)),
                ),
        ),
      ),
    );
  }

  Widget _mapControls() {
    final mobile =
        widget.mobileControls != null;

    final selected =
        widget.selectedId != null &&
            widget.previewPosition == null;

    if (!mobile) {
      if (!selected) {
        return const SizedBox.shrink();
      }

      return MapGlass(
        child: _progressButton(
          mobile: false,
        ),
      );
    }

    return MapGlass(
      key: const ValueKey(
        'map-mobile-controls',
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          widget.mobileControls!,

          if (selected) ...[
            const MapSeparator(),

            _progressButton(
              mobile: true,
            ),
          ],
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return RepaintBoundary(
      child: LayoutBuilder(
        builder: (context, constraints) {
          final mobile =
              widget.mobileControls != null;

          final showControls =
              constraints.maxHeight > 170 &&
                  constraints.maxWidth >= 155;

          final narrow =
              constraints.maxWidth < 285;

          final controlTop = mobile
              ? narrow
                  ? 120.0
                  : 62.0
              : 68.0;

          return Stack(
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
                        conservative:
                            widget.conservative,
                        reduceTransparency:
                            widget.reduceTransparency,
                        cache: _meshCache,
                      ),
                      isComplex:
                          !widget.conservative,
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
                      painter:
                          GraphConnectionPainter(
                        layout: widget.layout,
                        camera: widget.camera,
                        dark: _dark,
                        selectedId:
                            widget.selectedId,
                        criticalOnly:
                            widget.criticalOnly,
                        conservative:
                            widget.conservative,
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
                        'project-map-progress',
                      ),
                      painter: _WorkTrailPainter(
                        layout: widget.layout,
                        camera: widget.camera,
                        links: _progressLinks,
                        dark: _dark,
                        selectedId:
                            widget.selectedId,
                        criticalOnly:
                            widget.criticalOnly,
                        conservative:
                            widget.conservative,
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
                        animation:
                            _flowController,
                      ),
                      willChange: _canAnimate,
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
                      selectedId:
                          widget.selectedId,
                      criticalOnly:
                          widget.criticalOnly,
                      conservative:
                          widget.conservative,
                      reduceTransparency:
                          widget.reduceTransparency,
                      animation:
                          widget.animation,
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

              if (widget.gestureLayer != null)
                Positioned.fill(
                  child: widget.gestureLayer!,
                ),

              if (showControls)
                Positioned(
                  left: 8,
                  top: controlTop,
                  child: _mapControls(),
                ),
            ],
          );
        },
      ),
    );
  }
}

class _WorkTrailPainter extends CustomPainter {
  _WorkTrailPainter({
    required this.layout,
    required this.camera,
    required this.links,
    required this.dark,
    required this.selectedId,
    required this.criticalOnly,
    required this.conservative,
    required this.reduceTransparency,
    required this.previewPosition,
  });

  final GraphLayout layout;
  final GraphCamera camera;
  final List<WorkTrailLink> links;
  final bool dark;
  final String? selectedId;
  final bool criticalOnly;
  final bool conservative;
  final bool reduceTransparency;
  final Offset? previewPosition;

  Color get _completed {
    return dark
        ? const Color(0xFF63FFAC)
        : const Color(0xFF009657);
  }

  Color get _completedGlow {
    return dark
        ? const Color(0xFF32F98F)
        : const Color(0xFF00AD63);
  }

  Color get _active {
    return dark
        ? const Color(0xFFD2B2FF)
        : const Color(0xFF8758BF);
  }

  Color get _planned {
    return dark
        ? const Color(0xFFC6B8ED)
        : const Color(0xFF9472BF);
  }

  Offset? _position(String id) {
    if (id == selectedId &&
        previewPosition != null) {
      return previewPosition;
    }

    return layout.positions[id];
  }

  void _dashed(
    Canvas canvas,
    double distance,
    Paint paint,
  ) {
    if (distance <= 1) {
      return;
    }

    final count = math.min(
      180,
      math.max(
        1,
        (distance / 9).ceil(),
      ),
    );

    final segment = distance / count;

    final path = Path();

    for (var i = 0; i < count; i++) {
      final x = segment * i;

      path
        ..moveTo(x, 0)
        ..lineTo(x + segment * .56, 0);
    }

    canvas.drawPath(path, paint);
  }

  @override
  void paint(Canvas canvas, Size size) {
    if (size.isEmpty) {
      return;
    }

    final graph = layout.graph;

    final viewport =
        (Offset.zero & size).inflate(16);

    final trace = MapTrace.of(
      layout,
      selectedId,
      criticalOnly,
    );

    final completedPairs =
        <(String, String)>{};

    for (final edge in trace.finished) {
      completedPairs.add(
        (edge.from, edge.to),
      );
    }

    final scale = camera.scale
        .clamp(.75, 1.25)
        .toDouble();

    final allowGlow = !conservative &&
        !reduceTransparency &&
        camera.scale >= GraphMetrics.detailZoom &&
        links.length +
                completedPairs.length <=
            100;

    final line = Paint()
      ..style = PaintingStyle.stroke
      ..strokeCap = StrokeCap.round
      ..isAntiAlias = true;

    final glow = Paint()
      ..style = PaintingStyle.stroke
      ..strokeCap = StrokeCap.round
      ..isAntiAlias = true
      ..maskFilter = const MaskFilter.blur(
        BlurStyle.normal,
        4,
      );

    for (final link in links) {
      final source =
          graph.tasksById[link.from];

      final target =
          graph.tasksById[link.to];

      if (source == null || target == null) {
        continue;
      }

      if (criticalOnly &&
          (!source.critical ||
              !target.critical)) {
        continue;
      }

      final completed =
          source.status == 'completed' &&
              target.status == 'completed';

      if (completed) {
        completedPairs.add(
          (link.from, link.to),
        );

        continue;
      }

      final start = _position(link.from);

      final end = _position(link.to);

      if (start == null || end == null) {
        continue;
      }

      final from = camera.toScreen(start);

      final to = camera.toScreen(end);

      if (!viewport.overlaps(
        Rect.fromPoints(from, to).inflate(3),
      )) {
        continue;
      }

      final delta = to - from;

      final distance = delta.distance;

      if (distance < 2 ||
          !distance.isFinite) {
        continue;
      }

      final selected =
          link.to == selectedId ||
              link.from == selectedId;

      final progressed =
          WorkTrail.progressed(source.status) &&
              WorkTrail.progressed(target.status);

      final startColor =
          source.status == 'completed'
              ? _completed
              : _active;

      final endColor =
          progressed ? _active : _planned;

      final width =
          (selected ? 2.2 : 1.8) * scale;

      final alpha = progressed ? .87 : .58;

      final angle = math.atan2(
        delta.dy,
        delta.dx,
      );

      canvas.save();

      canvas.translate(from.dx, from.dy);

      canvas.rotate(angle);

      final localTo = Offset(distance, 0);

      line.strokeWidth = width;

      if (startColor == endColor ||
          conservative ||
          reduceTransparency) {
        line
          ..shader = null
          ..color = endColor.withValues(
            alpha: alpha,
          );
      } else {
        line
          ..color = Colors.white
          ..shader = LinearGradient(
            colors: [
              startColor.withValues(
                alpha: alpha,
              ),
              endColor.withValues(
                alpha: alpha,
              ),
            ],
          ).createShader(
            Rect.fromLTWH(
              0,
              -1,
              distance,
              2,
            ),
          );
      }

      if (allowGlow && progressed) {
        glow
          ..strokeWidth = width + 2
          ..color = endColor.withValues(
            alpha: dark ? .22 : .10,
          );

        canvas.drawLine(
          Offset.zero,
          localTo,
          glow,
        );
      }

      if (progressed) {
        canvas.drawLine(
          Offset.zero,
          localTo,
          line,
        );
      } else {
        _dashed(
          canvas,
          distance,
          line,
        );
      }

      if (link.manual &&
          selected &&
          distance > 90) {
        final marker = Paint()
          ..color = endColor
          ..isAntiAlias = true
          ..style = PaintingStyle.stroke
          ..strokeWidth = 1.5
          ..strokeCap = StrokeCap.round;

        final x = distance * .58;

        final arrow = Path()
          ..moveTo(x - 4, -3)
          ..lineTo(x + 2, 0)
          ..lineTo(x - 4, 3);

        canvas.drawPath(arrow, marker);
      }

      canvas.restore();
    }

    if (completedPairs.isEmpty) {
      return;
    }

    final completedPath = Path();

    final drawn = <(String, String)>{};

    for (final pair in completedPairs) {
      final a = pair.$1;
      final b = pair.$2;

      final identity = a.compareTo(b) <= 0
          ? (a, b)
          : (b, a);

      if (!drawn.add(identity)) {
        continue;
      }

      final start = _position(a);
      final end = _position(b);

      if (start == null || end == null) {
        continue;
      }

      final from = camera.toScreen(start);
      final to = camera.toScreen(end);

      if (!viewport.overlaps(
        Rect.fromPoints(from, to).inflate(10),
      )) {
        continue;
      }

      final distance = (to - from).distance;

      if (distance < 1 ||
          !distance.isFinite) {
        continue;
      }

      completedPath
        ..moveTo(from.dx, from.dy)
        ..lineTo(to.dx, to.dy);
    }

    final completedWidth =
        camera.scale < GraphMetrics.detailZoom
            ? 1.8
            : (2.95 * scale)
                .clamp(2.6, 3.6)
                .toDouble();

    if (allowGlow) {
      final outerGlow = Paint()
        ..style = PaintingStyle.stroke
        ..strokeCap = StrokeCap.round
        ..strokeJoin = StrokeJoin.round
        ..isAntiAlias = true
        ..strokeWidth = completedWidth + 4.5
        ..color = _completedGlow.withValues(
          alpha: dark ? .34 : .16,
        )
        ..maskFilter = const MaskFilter.blur(
          BlurStyle.normal,
          5,
        );

      canvas.drawPath(
        completedPath,
        outerGlow,
      );
    }

    final completedPaint = Paint()
      ..style = PaintingStyle.stroke
      ..strokeCap = StrokeCap.round
      ..strokeJoin = StrokeJoin.round
      ..isAntiAlias = true
      ..strokeWidth = completedWidth
      ..color = _completed;

    canvas.drawPath(
      completedPath,
      completedPaint,
    );

    if (dark &&
        allowGlow &&
        camera.scale >= .9) {
      final highlight = Paint()
        ..style = PaintingStyle.stroke
        ..strokeCap = StrokeCap.round
        ..strokeJoin = StrokeJoin.round
        ..isAntiAlias = true
        ..strokeWidth = .9
        ..color = const Color(0xFFBBFFDA)
            .withValues(alpha: .68);

      canvas.drawPath(
        completedPath,
        highlight,
      );
    }
  }

  @override
  bool shouldRepaint(
    covariant _WorkTrailPainter oldDelegate,
  ) {
    return oldDelegate.layout != layout ||
        oldDelegate.camera != camera ||
        oldDelegate.links != links ||
        oldDelegate.dark != dark ||
        oldDelegate.selectedId != selectedId ||
        oldDelegate.criticalOnly != criticalOnly ||
        oldDelegate.conservative != conservative ||
        oldDelegate.reduceTransparency !=
            reduceTransparency ||
        oldDelegate.previewPosition !=
            previewPosition;
  }
}

class _ProgressPathPicker extends StatefulWidget {
  const _ProgressPathPicker({
    required this.graph,
    required this.task,
    required this.trail,
    required this.mobile,
  });

  final ProjectGraph graph;
  final GraphTask task;
  final WorkTrail trail;
  final bool mobile;

  @override
  State<_ProgressPathPicker> createState() {
    return _ProgressPathPickerState();
  }
}

class _ProgressPathPickerState
    extends State<_ProgressPathPicker> {
  final TextEditingController _search =
      TextEditingController();

  final ScrollController _scroll =
      ScrollController();

  late final List<GraphTask> _orderedTasks;

  String _query = '';

  String? _error;

  String _tr(String english, String chinese) {
    return MapStrings.of(context).chinese
        ? chinese
        : english;
  }

  String get _taskId => widget.task.id;

  @override
  void initState() {
    super.initState();

    final orderIndex = <String, int>{
      for (var i = 0;
          i < widget.trail.order.length;
          i++)
        widget.trail.order[i]: i,
    };

    _orderedTasks = widget.graph.nodes
        .where(
          (task) => task.id != _taskId,
        )
        .toList();

    _orderedTasks.sort((a, b) {
      final aProgress =
          WorkTrail.progressed(a.status);

      final bProgress =
          WorkTrail.progressed(b.status);

      if (aProgress != bProgress) {
        return aProgress ? -1 : 1;
      }

      final aIndex = orderIndex[a.id] ?? -1;

      final bIndex = orderIndex[b.id] ?? -1;

      if (aIndex != bIndex) {
        return bIndex.compareTo(aIndex);
      }

      return a.title.compareTo(b.title);
    });
  }

  @override
  void dispose() {
    _search.dispose();

    _scroll.dispose();

    super.dispose();
  }

  void _choose(GraphTask task) {
    try {
      final next = widget.trail.connect(
        from: task.id,
        to: _taskId,
      );

      Navigator.of(context).pop(next);
    } on StateError {
      setState(() {
        _error = _tr(
          'These tasks would form a loop. '
          'Choose another task.',
          '这些任务会形成循环，请选择其他任务。',
        );
      });
    }
  }

  void _automatic() {
    try {
      final next =
          widget.trail.automatic(_taskId);

      Navigator.of(context).pop(next);
    } on StateError {
      setState(() {
        _error = _tr(
          'This path would form a loop.',
          '此路径会形成循环。',
        );
      });
    }
  }

  void _disconnect() {
    Navigator.of(context).pop(
      widget.trail.disconnect(_taskId),
    );
  }

  Color _statusColor(
    GraphTask task,
    bool dark,
  ) {
    return switch (task.status) {
      'completed' => dark
          ? const Color(0xFF63FFAC)
          : const Color(0xFF009657),
      'in_progress' => dark
          ? const Color(0xFFD2B2FF)
          : const Color(0xFF8758BF),
      _ => dark
          ? const Color(0xFF93949C)
          : const Color(0xFF777980),
    };
  }

  IconData _statusIcon(GraphTask task) {
    return switch (task.status) {
      'completed' =>
        Icons.check_circle_outline_rounded,
      'in_progress' =>
        Icons.play_circle_outline_rounded,
      _ => Icons.circle_outlined,
    };
  }

  void _updateSearch(String value) {
    setState(() {
      _query = value.trim().toLowerCase();

      _error = null;
    });

    if (_scroll.hasClients) {
      _scroll.jumpTo(0);
    }
  }

  @override
  Widget build(BuildContext context) {
    final dark = Theme.of(context).brightness ==
        Brightness.dark;

    final strings = MapStrings.of(context);

    final theme = Theme.of(context);

    final previousId =
        widget.trail.predecessorOf(_taskId);

    final currentPrevious =
        widget.graph.tasksById[previousId];

    final tasks = _query.isEmpty
        ? _orderedTasks
        : _orderedTasks.where(
            (task) {
              return task.title
                  .toLowerCase()
                  .contains(_query);
            },
          ).toList();

    final horizontal =
        widget.mobile ? 18.0 : 24.0;

    return Material(
      color: Colors.transparent,
      child: Scrollbar(
        controller: _scroll,
        child: CustomScrollView(
          controller: _scroll,
          keyboardDismissBehavior:
              ScrollViewKeyboardDismissBehavior
                  .onDrag,
          slivers: [
            SliverPadding(
              padding: EdgeInsets.fromLTRB(
                horizontal,
                widget.mobile ? 0 : 18,
                horizontal,
                8,
              ),
              sliver: SliverToBoxAdapter(
                child: Column(
                  crossAxisAlignment:
                      CrossAxisAlignment.start,
                  children: [
                    Row(
                      children: [
                        Expanded(
                          child: Text(
                            _tr(
                              'Progress path',
                              '进度路径',
                            ),
                            style: theme.textTheme
                                .titleLarge,
                          ),
                        ),

                        IconButton(
                          tooltip: strings.cancel,
                          onPressed: () {
                            Navigator.of(context)
                                .pop();
                          },
                          icon: const Icon(
                            Icons.close_rounded,
                          ),
                        ),
                      ],
                    ),

                    const SizedBox(height: 4),

                    Text(
                      widget.task.title,
                      maxLines: 2,
                      overflow:
                          TextOverflow.ellipsis,
                      style: theme.textTheme
                          .titleMedium,
                    ),

                    const SizedBox(height: 8),

                    Text(
                      _tr(
                        'Which task did you work '
                        'on before this one?',
                        '在此任务之前，你处理的是哪个任务？',
                      ),
                      style:
                          theme.textTheme.bodyMedium,
                    ),

                    if (currentPrevious !=
                        null) ...[
                      const SizedBox(height: 10),

                      Text(
                        _tr(
                          'Previous · '
                          '${currentPrevious.title}',
                          '上一个任务 · '
                          '${currentPrevious.title}',
                        ),
                        maxLines: 2,
                        overflow:
                            TextOverflow.ellipsis,
                        style: theme.textTheme
                            .bodySmall,
                      ),
                    ],

                    const SizedBox(height: 16),

                    TextField(
                      controller: _search,
                      onChanged: _updateSearch,
                      textInputAction:
                          TextInputAction.search,
                      decoration: InputDecoration(
                        prefixIcon: const Icon(
                          Icons.search_rounded,
                        ),
                        hintText: _tr(
                          'Search tasks',
                          '搜索任务',
                        ),
                        suffixIcon: _query.isEmpty
                            ? null
                            : IconButton(
                                onPressed: () {
                                  _search.clear();

                                  _updateSearch('');
                                },
                                icon: const Icon(
                                  Icons.clear_rounded,
                                ),
                              ),
                        border: OutlineInputBorder(
                          borderRadius:
                              BorderRadius.circular(
                            18,
                          ),
                        ),
                      ),
                    ),

                    const SizedBox(height: 6),

                    Wrap(
                      spacing: 4,
                      runSpacing: 4,
                      children: [
                        TextButton.icon(
                          onPressed: _automatic,
                          icon: const Icon(
                            Icons
                                .auto_awesome_outlined,
                            size: 18,
                          ),
                          label: Text(
                            _tr(
                              'Automatic',
                              '自动',
                            ),
                          ),
                        ),

                        TextButton.icon(
                          onPressed:
                              previousId == null
                                  ? null
                                  : _disconnect,
                          icon: const Icon(
                            Icons.link_off_rounded,
                            size: 18,
                          ),
                          label: Text(
                            _tr(
                              'Disconnect',
                              '断开',
                            ),
                          ),
                        ),
                      ],
                    ),

                    if (_error != null) ...[
                      const SizedBox(height: 8),

                      Text(
                        _error!,
                        style: TextStyle(
                          color:
                              theme.colorScheme.error,
                        ),
                      ),
                    ],

                    const Divider(height: 16),
                  ],
                ),
              ),
            ),

            if (tasks.isEmpty)
              SliverToBoxAdapter(
                child: Padding(
                  padding: const EdgeInsets.all(
                    24,
                  ),
                  child: Center(
                    child: Text(
                      _tr(
                        'No matching tasks',
                        '没有匹配的任务',
                      ),
                    ),
                  ),
                ),
              )
            else
              SliverPadding(
                padding: EdgeInsets.fromLTRB(
                  horizontal / 2,
                  0,
                  horizontal / 2,
                  20,
                ),
                sliver: SliverList.builder(
                  itemCount: tasks.length,
                  itemBuilder: (context, index) {
                    final task = tasks[index];

                    final selected =
                        task.id == previousId;

                    return ListTile(
                      key: ValueKey(
                        'progress-task-${task.id}',
                      ),
                      selected: selected,
                      contentPadding:
                          const EdgeInsets.symmetric(
                        horizontal: 12,
                        vertical: 3,
                      ),
                      shape: RoundedRectangleBorder(
                        borderRadius:
                            BorderRadius.circular(
                          16,
                        ),
                      ),
                      selectedTileColor: dark
                          ? const Color(0x243D345B)
                          : const Color(0x1470519A),
                      leading: Icon(
                        _statusIcon(task),
                        size: 22,
                        color: _statusColor(
                          task,
                          dark,
                        ),
                      ),
                      title: Text(
                        task.title,
                        maxLines: 2,
                        overflow:
                            TextOverflow.ellipsis,
                      ),
                      subtitle: Text(
                        strings.state(task),
                        maxLines: 1,
                        overflow:
                            TextOverflow.ellipsis,
                      ),
                      trailing: selected
                          ? const Icon(
                              Icons.check_rounded,
                              size: 20,
                            )
                          : null,
                      onTap: () => _choose(task),
                    );
                  },
                ),
              ),
          ],
        ),
      ),
    );
  }
}
