import 'dart:math' as math;

import 'package:flutter/gestures.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../design_system/motion/motion_policy.dart';
import '../../../design_system/surfaces/electric_border.dart';
import '../../../design_system/theme/appearance.dart';
import '../../workspace/domain/workspace_record.dart';
import 'task_components.dart';
import 'task_strings.dart';

class TaskGlassBoard extends StatefulWidget {
  const TaskGlassBoard({
    super.key,
    required this.groups,
    required this.focusedStatus,
    required this.onStatusFocused,
    required this.itemBuilder,
    required this.compact,
    this.minimizedTask,
    this.onRestore,
    this.onDismiss,
  });

  final Map<String, List<WorkspaceRecord>> groups;

  final String focusedStatus;

  final ValueChanged<String> onStatusFocused;

  final Widget Function(
    WorkspaceRecord task,
  ) itemBuilder;

  final bool compact;

  final WorkspaceRecord? minimizedTask;

  final VoidCallback? onRestore;

  final VoidCallback? onDismiss;

  @override
  State<TaskGlassBoard> createState() {
    return _TaskGlassBoardState();
  }
}

class _TaskGlassBoardState extends State<TaskGlassBoard> {
  final FocusNode _focusNode = FocusNode(
    debugLabel: 'Task glass board',
  );

  final Map<String, ScrollController> _vertical = {};

  final Set<String> _collapsed = {};

  PageController? _pages;

  double _fraction = 0;

  int _current = 0;

  bool _motion = true;

  bool _reducedTransparency = false;

  DateTime? _lastWheel;

  List<String> get _statuses {
    return widget.groups.keys.toList(
      growable: false,
    );
  }

  int _indexFor(String status) {
    final index = _statuses.indexOf(status);

    return index < 0 ? 0 : index;
  }

  @override
  void initState() {
    super.initState();

    _current = _indexFor(widget.focusedStatus);
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();

    _motion = MotionPolicy.of(context).transitions;

    _reducedTransparency =
        AppearanceScope.settingsOf(context)
            .reduceTransparency;
  }

  @override
  void didUpdateWidget(
    covariant TaskGlassBoard oldWidget,
  ) {
    super.didUpdateWidget(oldWidget);

    final oldStatuses = oldWidget.groups.keys.join('|');

    final newStatuses = widget.groups.keys.join('|');

    final statusChanged =
        oldWidget.focusedStatus != widget.focusedStatus;

    if (oldStatuses != newStatuses || statusChanged) {
      final target = _indexFor(widget.focusedStatus);

      if (_current != target ||
          oldStatuses != newStatuses) {
        _current = target;

        WidgetsBinding.instance.addPostFrameCallback((_) {
          if (!mounted || widget.groups.isEmpty) {
            return;
          }

          _moveTo(
            _indexFor(widget.focusedStatus),
            notify: false,
          );
        });
      }
    }
  }

  double _viewportFraction(double width) {
    if (width < 420) {
      return .84;
    }

    if (width < 650) {
      return .72;
    }

    if (width < 900) {
      return .58;
    }

    if (width < 1200) {
      return .46;
    }

    return (470 / width)
        .clamp(.30, .42)
        .toDouble();
  }

  PageController _resolveController(double width) {
    final fraction = _viewportFraction(width);

    if (_pages != null &&
        (_fraction - fraction).abs() < .005) {
      return _pages!;
    }

    final previous = _pages;

    _fraction = fraction;

    final maximum = math.max(
      widget.groups.length - 1,
      0,
    );

    _current = _current.clamp(0, maximum).toInt();

    _pages = PageController(
      initialPage: _current,
      viewportFraction: fraction,
      keepPage: false,
    );

    if (previous != null) {
      WidgetsBinding.instance.addPostFrameCallback((_) {
        previous.dispose();
      });
    }

    return _pages!;
  }

  ScrollController _scrollFor(String status) {
    return _vertical.putIfAbsent(
      status,
      () => ScrollController(
        debugLabel: 'Board $status',
        keepScrollOffset: true,
      ),
    );
  }

  void _moveTo(
    int index, {
    bool notify = true,
  }) {
    if (!mounted || widget.groups.isEmpty) {
      return;
    }

    final statuses = _statuses;

    final target = index
        .clamp(0, statuses.length - 1)
        .toInt();

    final controller = _pages;

    if (controller == null || !controller.hasClients) {
      return;
    }

    if (_current != target) {
      setState(() => _current = target);
    }

    if (notify &&
        widget.focusedStatus != statuses[target]) {
      widget.onStatusFocused(statuses[target]);
    }

    if (_motion) {
      controller.animateToPage(
        target,
        duration: const Duration(milliseconds: 310),
        curve: Curves.easeOutCubic,
      );
    } else {
      controller.jumpToPage(target);
    }
  }

  void _previous() {
    if (_current > 0) {
      _moveTo(_current - 1);
    }
  }

  void _next() {
    if (_current < widget.groups.length - 1) {
      _moveTo(_current + 1);
    }
  }

  void _handleWheel(
    PointerSignalEvent event,
  ) {
    if (event is! PointerScrollEvent ||
        widget.groups.length < 2) {
      return;
    }

    final delta = event.scrollDelta;

    final horizontal =
        delta.dx.abs() > delta.dy.abs();

    final shifted =
        HardwareKeyboard.instance.isShiftPressed;

    final amount = horizontal ? delta.dx : delta.dy;

    if (amount.abs() < .5) {
      return;
    }

    if (horizontal) {
      return;
    }

    GestureBinding.instance.pointerSignalResolver.register(
      event,
      (resolved) {
        if (!mounted) {
          return;
        }

        final now = DateTime.now();

        final previous = _lastWheel;

        if (previous != null &&
            now.difference(previous).inMilliseconds < 240) {
          return;
        }

        _lastWheel = now;

        if (shifted || amount.abs() >= 1) {
          if (amount > 0) {
            _next();
          } else {
            _previous();
          }
        }
      },
    );
  }

  void _toggle(String status) {
    setState(() {
      if (!_collapsed.add(status)) {
        _collapsed.remove(status);
      }
    });
  }

  @override
  void dispose() {
    _focusNode.dispose();

    _pages?.dispose();

    for (final controller in _vertical.values) {
      controller.dispose();
    }

    _vertical.clear();

    super.dispose();
  }

  Widget _navigation(
    BuildContext context,
  ) {
    final colors = TaskPalette.of(context);

    final strings = TaskStrings.of(context);

    final count = widget.groups.length;

    return SizedBox(
      height: 48,
      child: Row(
        mainAxisAlignment: MainAxisAlignment.center,
        children: [
          IconButton(
            key: const ValueKey('board-previous'),
            tooltip: strings.text(
              'Previous status',
              '上一个状态',
            ),
            onPressed: _current > 0
                ? _previous
                : null,
            icon: const Icon(
              Icons.chevron_left_rounded,
            ),
          ),
          Flexible(
            child: SingleChildScrollView(
              scrollDirection: Axis.horizontal,
              child: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  for (var index = 0;
                      index < count;
                      index++)
                    Semantics(
                      button: true,
                      selected: index == _current,
                      label: strings.statusLabel(
                        _statuses[index],
                      ),
                      child: InkWell(
                        onTap: () => _moveTo(index),
                        borderRadius:
                            BorderRadius.circular(20),
                        child: Padding(
                          padding: const EdgeInsets.symmetric(
                            horizontal: 7,
                            vertical: 15,
                          ),
                          child: AnimatedContainer(
                            duration: _motion
                                ? const Duration(
                                    milliseconds: 220,
                                  )
                                : Duration.zero,
                            curve: Curves.easeOutCubic,
                            width: index == _current
                                ? 24
                                : 7,
                            height: 7,
                            decoration: BoxDecoration(
                              borderRadius:
                                  BorderRadius.circular(10),
                              color: index == _current
                                  ? colors.status(
                                      _statuses[index],
                                    )
                                  : colors.muted.withValues(
                                      alpha: .30,
                                    ),
                            ),
                          ),
                        ),
                      ),
                    ),
                ],
              ),
            ),
          ),
          IconButton(
            key: const ValueKey('board-next'),
            tooltip: strings.text(
              'Next status',
              '下一个状态',
            ),
            onPressed: _current < count - 1
                ? _next
                : null,
            icon: const Icon(
              Icons.chevron_right_rounded,
            ),
          ),
        ],
      ),
    );
  }

  Widget _minimized(
    WorkspaceRecord task,
  ) {
    final colors = TaskPalette.of(context);

    final strings = TaskStrings.of(context);

    return Align(
      alignment: widget.compact
          ? Alignment.centerLeft
          : Alignment.centerRight,
      child: Padding(
        padding: EdgeInsets.only(
          right: widget.compact ? 66 : 12,
          left: 8,
          bottom: 4,
          top: 4,
        ),
        child: ConstrainedBox(
          constraints: const BoxConstraints(
            maxWidth: 380,
          ),
          child: TaskGlassButton(
            key: const ValueKey(
              'board-minimized-task',
            ),
            onPressed: widget.onRestore,
            radius: 19,
            padding: const EdgeInsets.fromLTRB(
              14,
              4,
              4,
              4,
            ),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                TaskStatusDot(
                  status: task.status,
                  size: 11,
                ),
                const SizedBox(width: 10),
                Flexible(
                  child: Text(
                    task.title,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: TextStyle(
                      color: colors.text,
                      fontSize: 14,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ),
                const SizedBox(width: 8),
                Icon(
                  Icons.open_in_full_rounded,
                  size: 17,
                  color: colors.muted,
                ),
                IconButton(
                  key: const ValueKey(
                    'board-dismiss-minimized',
                  ),
                  tooltip: strings.close,
                  onPressed: widget.onDismiss,
                  visualDensity: VisualDensity.compact,
                  icon: const Icon(
                    Icons.close_rounded,
                    size: 18,
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }

  Widget _card(
    BuildContext context,
    String status,
    int index,
    PageController controller,
  ) {
    final records = widget.groups[status]!;

    final collapsed = _collapsed.contains(status);

    final focused = _current == index;

    final colors = TaskPalette.of(context);

    final accent = colors.status(status);

    final radius = BorderRadius.circular(
      widget.compact ? 22 : 26,
    );

    final scroll = _scrollFor(status);

    final surface = _BoardSurface(
      focused: focused,
      accent: accent,
      reduceTransparency: _reducedTransparency,
      radius: radius,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          TaskGroupHeader(
            key: ValueKey('board-header-$status'),
            status: status,
            count: records.length,
            expanded: !collapsed,
            compact: true,
            onPressed: () {
              if (!focused) {
                _moveTo(index);
                return;
              }

              _toggle(status);
            },
          ),
          if (!collapsed)
            Expanded(
              child: records.isEmpty
                  ? Center(
                      child: Padding(
                        padding: const EdgeInsets.all(14),
                        child: Text(
                          TaskStrings.of(context).empty,
                          textAlign: TextAlign.center,
                          style: TextStyle(
                            color: colors.muted,
                          ),
                        ),
                      ),
                    )
                  : Scrollbar(
                      controller: scroll,
                      thumbVisibility:
                          focused && !widget.compact,
                      interactive: focused,
                      radius: const Radius.circular(10),
                      thickness: 4,
                      child: ListView.builder(
                        key: PageStorageKey(
                          'board-scroll-$status',
                        ),
                        controller: scroll,
                        primary: false,
                        physics: const ClampingScrollPhysics(),
                        padding: const EdgeInsets.fromLTRB(
                          2,
                          8,
                          7,
                          18,
                        ),
                        itemCount: records.length,
                        itemBuilder: (context, row) {
                          final record = records[row];

                          return Padding(
                            key: ValueKey(
                              'board-item-${record.id}',
                            ),
                            padding: const EdgeInsets.only(
                              bottom: 5,
                            ),
                            child: widget.itemBuilder(record),
                          );
                        },
                      ),
                    ),
            ),
        ],
      ),
    );

    return AnimatedBuilder(
      animation: controller,
      child: RepaintBoundary(
        child: Stack(
          fit: StackFit.expand,
          children: [
            IgnorePointer(
              ignoring: !focused,
              child: surface,
            ),
            if (!focused)
              Positioned.fill(
                child: Semantics(
                  button: true,
                  label: TaskStrings.of(context)
                      .statusLabel(status),
                  child: MouseRegion(
                    cursor: SystemMouseCursors.click,
                    child: GestureDetector(
                      behavior: HitTestBehavior.opaque,
                      onTap: () => _moveTo(index),
                    ),
                  ),
                ),
              ),
          ],
        ),
      ),
      builder: (context, child) {
        final page = controller.hasClients &&
                controller.position.hasContentDimensions
            ? controller.page ?? _current.toDouble()
            : _current.toDouble();

        final distance = (index - page)
            .clamp(-1.0, 1.0)
            .toDouble();

        final depth = distance.abs();

        final scale = 1.0 - depth * .13;

        final angle = _motion
            ? -distance * .105
            : 0.0;

        final transform = Matrix4.identity()
          ..setEntry(3, 2, .00085)
          ..rotateY(angle)
          ..multiply(
            Matrix4.diagonal3Values(
              scale,
              scale,
              1,
            ),
          );

        return Padding(
          padding: EdgeInsets.symmetric(
            horizontal: widget.compact ? 6 : 7,
            vertical: 12,
          ),
          child: Transform(
            alignment: Alignment.center,
            transform: transform,
            child: child,
          ),
        );
      },
    );
  }

  @override
  Widget build(BuildContext context) {
    if (widget.groups.isEmpty) {
      return Center(
        child: Text(
          TaskStrings.of(context).empty,
        ),
      );
    }

    final statuses = _statuses;

    return FocusableActionDetector(
      focusNode: _focusNode,
      autofocus: true,
      shortcuts: const {
        SingleActivator(
          LogicalKeyboardKey.arrowLeft,
        ): _PreviousBoardIntent(),
        SingleActivator(
          LogicalKeyboardKey.arrowRight,
        ): _NextBoardIntent(),
      },
      actions: {
        _PreviousBoardIntent:
            CallbackAction<_PreviousBoardIntent>(
          onInvoke: (intent) {
            _previous();
            return null;
          },
        ),
        _NextBoardIntent:
            CallbackAction<_NextBoardIntent>(
          onInvoke: (intent) {
            _next();
            return null;
          },
        ),
      },
      child: LayoutBuilder(
        builder: (context, constraints) {
          final controller = _resolveController(
            constraints.maxWidth,
          );

          final short = constraints.maxHeight < 210;

          return Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Expanded(
                child: Listener(
                  behavior: HitTestBehavior.opaque,
                  onPointerDown: (_) {
                    if (!_focusNode.hasFocus) {
                      _focusNode.requestFocus();
                    }
                  },
                  onPointerSignal: _handleWheel,
                  child: ScrollConfiguration(
                    behavior: ScrollConfiguration.of(context)
                        .copyWith(
                      scrollbars: false,
                      dragDevices: const {
                        PointerDeviceKind.touch,
                        PointerDeviceKind.mouse,
                        PointerDeviceKind.trackpad,
                        PointerDeviceKind.stylus,
                        PointerDeviceKind.invertedStylus,
                      },
                    ),
                    child: PageView.builder(
                      key: ValueKey(
                        'board-pages-$_fraction',
                      ),
                      controller: controller,
                      pageSnapping: true,
                      padEnds: true,
                      allowImplicitScrolling: true,
                      physics: const PageScrollPhysics(
                        parent: ClampingScrollPhysics(),
                      ),
                      itemCount: statuses.length,
                      onPageChanged: (index) {
                        if (!mounted ||
                            index >= statuses.length) {
                          return;
                        }

                        setState(() => _current = index);

                        widget.onStatusFocused(
                          statuses[index],
                        );
                      },
                      itemBuilder: (context, index) {
                        return KeyedSubtree(
                          key: ValueKey(
                            'board-card-${statuses[index]}',
                          ),
                          child: _card(
                            context,
                            statuses[index],
                            index,
                            controller,
                          ),
                        );
                      },
                    ),
                  ),
                ),
              ),
              if (!short)
                _navigation(context),
              if (!short && widget.minimizedTask != null)
                _minimized(widget.minimizedTask!),
            ],
          );
        },
      ),
    );
  }
}

class _PreviousBoardIntent extends Intent {
  const _PreviousBoardIntent();
}

class _NextBoardIntent extends Intent {
  const _NextBoardIntent();
}

class _BoardSurface extends StatelessWidget {
  const _BoardSurface({
    required this.focused,
    required this.accent,
    required this.reduceTransparency,
    required this.radius,
    required this.child,
  });

  final bool focused;

  final Color accent;

  final bool reduceTransparency;

  final BorderRadius radius;

  final Widget child;

  @override
  Widget build(BuildContext context) {
    final colors = TaskPalette.of(context);

    final dark = colors.dark;

    final surface = focused
        ? dark
            ? const Color(0xFF202328)
            : const Color(0xFFFDFEFF)
        : dark
        ? const Color(0xFF191B1E)
        : const Color(0xFFF7F8FA);

    final highlight = dark
        ? const Color(0xFF393D43)
        : Colors.white;

    final border = focused
        ? Color.lerp(
            colors.edge,
            accent,
            dark ? .44 : .32,
          )!
        : colors.edge;

    final gradient = reduceTransparency
        ? null
        : LinearGradient(
            begin: Alignment.topLeft,
            end: Alignment.bottomRight,
            colors: focused
                ? [
                    Color.lerp(
                      surface,
                      highlight,
                      dark ? .65 : .90,
                    )!,
                    Color.lerp(
                      surface,
                      accent,
                      dark ? .045 : .035,
                    )!,
                    surface,
                    Color.lerp(
                      surface,
                      highlight,
                      dark ? .17 : .50,
                    )!,
                  ]
                : [
                    surface,
                    surface,
                  ],
            stops: focused
                ? const [0, .20, .68, 1]
                : const [0, 1],
          );

    return DecoratedBox(
      decoration: BoxDecoration(
        borderRadius: radius,
        boxShadow: [
          if (focused && !reduceTransparency)
            BoxShadow(
              color: accent.withValues(
                alpha: dark ? .085 : .055,
              ),
              blurRadius: 24,
              spreadRadius: 1,
              offset: const Offset(0, 4),
            ),
          BoxShadow(
            color: Colors.black.withValues(
              alpha: dark
                  ? (focused ? .32 : .12)
                  : (focused ? .09 : .035),
            ),
            blurRadius: focused ? 18 : 5,
            offset: Offset(
              0,
              focused ? 7 : 2,
            ),
          ),
        ],
      ),
      child: ElectricBorder(
        enabled: focused && !reduceTransparency,
        color: accent,
        borderRadius: radius,
        child: ClipRRect(
          borderRadius: radius,
          child: DecoratedBox(
            decoration: BoxDecoration(
              color: surface,
              gradient: gradient,
              borderRadius: radius,
              border: Border.all(
                color: border,
                width: focused ? 1.15 : .85,
              ),
            ),
            child: Stack(
              fit: StackFit.expand,
              children: [
                if (focused && !reduceTransparency)
                  Positioned.fill(
                    child: IgnorePointer(
                      child: CustomPaint(
                        painter: _BoardReflectionPainter(
                          dark: dark,
                          accent: accent,
                        ),
                      ),
                    ),
                  ),
                Padding(
                  padding: const EdgeInsets.fromLTRB(
                    12,
                    12,
                    10,
                    8,
                  ),
                  child: Material(
                    type: MaterialType.transparency,
                    child: child,
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class _BoardReflectionPainter extends CustomPainter {
  const _BoardReflectionPainter({
    required this.dark,
    required this.accent,
  });

  final bool dark;

  final Color accent;

  @override
  void paint(Canvas canvas, Size size) {
    if (size.isEmpty) {
      return;
    }

    final bounds = Offset.zero & size;

    final top = Paint()
      ..shader = LinearGradient(
        begin: Alignment.topLeft,
        end: Alignment.bottomRight,
        colors: [
          Colors.white.withValues(
            alpha: dark ? .095 : .50,
          ),
          Colors.white.withValues(alpha: 0),
        ],
      ).createShader(
        Rect.fromLTWH(
          0,
          0,
          size.width,
          size.height * .30,
        ),
      );

    canvas.drawRect(
      Rect.fromLTWH(
        0,
        0,
        size.width,
        size.height * .30,
      ),
      top,
    );

    final ambient = Paint()
      ..shader = RadialGradient(
        center: const Alignment(.85, .90),
        radius: .82,
        colors: [
          accent.withValues(
            alpha: dark ? .075 : .055,
          ),
          accent.withValues(alpha: 0),
        ],
      ).createShader(bounds);

    canvas.drawRect(bounds, ambient);

    final reflection = Path()
      ..moveTo(
        size.width * .58,
        size.height,
      )
      ..cubicTo(
        size.width * .82,
        size.height * .96,
        size.width * .95,
        size.height * .86,
        size.width,
        size.height * .70,
      );

    canvas.drawPath(
      reflection,
      Paint()
        ..style = PaintingStyle.stroke
        ..strokeWidth = .85
        ..color = Colors.white.withValues(
          alpha: dark ? .10 : .65,
        ),
    );
  }

  @override
  bool shouldRepaint(
    covariant _BoardReflectionPainter oldDelegate,
  ) {
    return oldDelegate.dark != dark ||
        oldDelegate.accent != accent;
  }
}
