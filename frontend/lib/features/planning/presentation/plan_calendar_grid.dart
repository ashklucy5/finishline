import 'dart:math' as math;

import 'package:flutter/gestures.dart';
import 'package:flutter/material.dart';
import 'package:intl/intl.dart';

import '../../../design_system/localization/localization_extension.dart';

import '../application/plan_calendar_data.dart';

abstract final class PlanStyle {
  static bool dark(BuildContext context) {
    return Theme.of(context).brightness == Brightness.dark;
  }

  static Color line(BuildContext context) {
    return dark(context)
        ? const Color(0xFF303236)
        : const Color(0xFFE1E3E6);
  }

  static Color text(BuildContext context) {
    return dark(context)
        ? const Color(0xFFF2F3F5)
        : const Color(0xFF202225);
  }

  static Color muted(BuildContext context) {
    return dark(context)
        ? const Color(0xFFADB1B8)
        : const Color(0xFF64696F);
  }

  static Color green(BuildContext context) {
    return dark(context)
        ? const Color(0xFFA8E879)
        : const Color(0xFF648955);
  }

  static Color selected(BuildContext context) {
    return dark(context)
        ? const Color(0xFF1D301A)
        : const Color(0xFFF1F5EE);
  }

  static Color panel(BuildContext context) {
    return dark(context)
        ? const Color(0xFF1B1D20)
        : const Color(0xFFFCFCFD);
  }

  static BoxDecoration glass(
    BuildContext context, {
    double radius = 16,
    bool selected = false,
  }) {
    final isDark = dark(context);

    return BoxDecoration(
      borderRadius: BorderRadius.circular(radius),
      gradient: LinearGradient(
        begin: Alignment.topLeft,
        end: Alignment.bottomRight,
        colors: selected
            ? isDark
                ? const [
                    Color(0xFF30442A),
                    Color(0xFF1B2C18),
                  ]
                : const [
                    Color(0xFFF8FAF5),
                    Color(0xFFEDF3E9),
                  ]
            : isDark
                ? const [
                    Color(0xFF24262A),
                    Color(0xFF191B1E),
                    Color(0xFF17191C),
                  ]
                : const [
                    Color(0xFFFFFFFF),
                    Color(0xFFFBFCFD),
                    Color(0xFFF4F5F7),
                  ],
      ),
      border: Border.all(
        color: selected
            ? green(context).withValues(
                alpha: isDark ? .48 : .36,
              )
            : line(context),
        width: .8,
      ),
      boxShadow: [
        BoxShadow(
          color: Colors.black.withValues(
            alpha: isDark ? .12 : .04,
          ),
          offset: const Offset(0, 2),
          blurRadius: 5,
        ),
      ],
    );
  }
}

String planFormattedDate(
  BuildContext context,
  DateTime date,
  String pattern,
) {
  return DateFormat(
    pattern,
    context.l10n.localeName,
  ).format(date);
}

class PlanCalendarGrid extends StatefulWidget {
  const PlanCalendarGrid({
    super.key,
    required this.days,
    required this.selected,
    required this.mobile,
    required this.onDaySelected,
    required this.onEntry,
    required this.onEmptyTime,
    this.initialPage = 0,
  });

  final List<PlanDay> days;
  final DateTime selected;
  final bool mobile;
  final int initialPage;

  final ValueChanged<DateTime> onDaySelected;

  final void Function(
    PlanDay day,
    PlanEntry entry,
  ) onEntry;

  final void Function(
    DateTime date,
    int minute,
  ) onEmptyTime;

  @override
  State<PlanCalendarGrid> createState() {
    return _PlanCalendarGridState();
  }
}

class _PlanCalendarGridState extends State<PlanCalendarGrid> {
  late final PageController _controller;

  late int _page;

  bool _moving = false;

  @override
  void initState() {
    super.initState();

    _page = widget.initialPage.clamp(0, 1).toInt();

    _controller = PageController(
      initialPage: _page,
      keepPage: false,
    );
  }

  @override
  void dispose() {
    _controller.dispose();

    super.dispose();
  }

  Future<void> _goTo(int page) async {
    final target = page.clamp(0, 1).toInt();

    if (!mounted ||
        !_controller.hasClients ||
        _moving ||
        target == _page) {
      return;
    }

    _moving = true;

    try {
      if (MediaQuery.disableAnimationsOf(context)) {
        _controller.jumpToPage(target);
      } else {
        await _controller.animateToPage(
          target,
          duration: const Duration(milliseconds: 280),
          curve: Curves.easeOutCubic,
        );
      }
    } finally {
      _moving = false;
    }
  }

  void _handlePointerSignal(PointerSignalEvent event) {
    if (event is! PointerScrollEvent) {
      return;
    }

    final delta = event.scrollDelta;

    if (delta.dy.abs() <= delta.dx.abs() ||
        delta.dy.abs() < .5) {
      return;
    }

    GestureBinding.instance.pointerSignalResolver.register(
      event,
      (resolvedEvent) {
        if (!mounted || _moving) {
          return;
        }

        if (delta.dy > 0) {
          _goTo(1);
        } else {
          _goTo(0);
        }
      },
    );
  }

  Widget _pageControls() {
    final material = MaterialLocalizations.of(context);

    return SizedBox(
      width: 28,
      child: Center(
        child: Container(
          decoration: PlanStyle.glass(
            context,
            radius: 15,
          ),
          padding: const EdgeInsets.symmetric(
            vertical: 3,
          ),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              IconButton(
                key: const ValueKey('plan-previous-half'),
                tooltip: material.previousPageTooltip,
                onPressed: _page == 0
                    ? null
                    : () => _goTo(0),
                padding: EdgeInsets.zero,
                constraints: const BoxConstraints.tightFor(
                  width: 26,
                  height: 30,
                ),
                icon: const Icon(
                  Icons.keyboard_arrow_up_rounded,
                  size: 18,
                ),
              ),
              for (int index = 0; index < 2; index++)
                Padding(
                  padding: const EdgeInsets.symmetric(
                    vertical: 3,
                  ),
                  child: AnimatedContainer(
                    duration: const Duration(
                      milliseconds: 180,
                    ),
                    width: 5,
                    height: _page == index ? 12 : 5,
                    decoration: BoxDecoration(
                      borderRadius: BorderRadius.circular(6),
                      color: _page == index
                          ? PlanStyle.green(context)
                          : PlanStyle.muted(context)
                              .withValues(alpha: .35),
                    ),
                  ),
                ),
              IconButton(
                key: const ValueKey('plan-next-half'),
                tooltip: material.nextPageTooltip,
                onPressed: _page == 1
                    ? null
                    : () => _goTo(1),
                padding: EdgeInsets.zero,
                constraints: const BoxConstraints.tightFor(
                  width: 26,
                  height: 30,
                ),
                icon: const Icon(
                  Icons.keyboard_arrow_down_rounded,
                  size: 18,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _weekHeader(
    double rulerWidth,
    double controlsWidth,
  ) {
    return SizedBox(
      height: 32,
      child: Row(
        children: [
          SizedBox(width: rulerWidth),
          for (final day in widget.days)
            Expanded(
              child: _DayHeader(
                day: day,
                selected: DateUtils.isSameDay(
                  day.date,
                  widget.selected,
                ),
                onTap: () => widget.onDaySelected(day.date),
              ),
            ),
          SizedBox(width: controlsWidth),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    if (widget.days.isEmpty) {
      return const SizedBox.shrink();
    }

    final mobile = widget.mobile;

    final showHeader = !mobile && widget.days.length > 1;

    final rulerWidth = mobile ? 43.0 : 53.0;

    final controlsWidth = mobile ? 0.0 : 34.0;

    return Column(
      key: const ValueKey('plan-24-hour-calendar'),
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (showHeader) ...[
          _weekHeader(
            rulerWidth,
            controlsWidth,
          ),
          const SizedBox(height: 4),
        ],
        Expanded(
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Expanded(
                child: ScrollConfiguration(
                  behavior: ScrollConfiguration.of(context).copyWith(
                    scrollbars: false,
                    dragDevices: {
                      PointerDeviceKind.touch,
                      PointerDeviceKind.mouse,
                      PointerDeviceKind.trackpad,
                      PointerDeviceKind.stylus,
                      PointerDeviceKind.invertedStylus,
                    },
                  ),
                  child: PageView.builder(
                    key: const ValueKey('plan-half-pages'),
                    controller: _controller,
                    scrollDirection: Axis.vertical,
                    pageSnapping: true,
                    physics: const PageScrollPhysics(),
                    itemCount: 2,
                    onPageChanged: (page) {
                      if (_page != page) {
                        setState(() {
                          _page = page;
                        });
                      }
                    },
                    itemBuilder: (context, page) {
                      return Listener(
                        behavior: HitTestBehavior.opaque,
                        onPointerSignal: _handlePointerSignal,
                        child: _CalendarHalf(
                          key: ValueKey('plan-half-$page'),
                          page: page,
                          days: widget.days,
                          selected: widget.selected,
                          mobile: mobile,
                          rulerWidth: rulerWidth,
                          onEntry: widget.onEntry,
                          onEmptyTime: widget.onEmptyTime,
                        ),
                      );
                    },
                  ),
                ),
              ),
              if (!mobile) ...[
                const SizedBox(width: 6),
                _pageControls(),
              ],
            ],
          ),
        ),
        if (mobile)
          SizedBox(
            height: 14,
            child: Row(
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                for (int index = 0; index < 2; index++)
                  Padding(
                    padding: const EdgeInsets.symmetric(
                      horizontal: 3,
                    ),
                    child: AnimatedContainer(
                      duration: const Duration(
                        milliseconds: 180,
                      ),
                      width: _page == index ? 16 : 5,
                      height: 4,
                      decoration: BoxDecoration(
                        borderRadius: BorderRadius.circular(5),
                        color: _page == index
                            ? PlanStyle.green(context)
                            : PlanStyle.muted(context)
                                .withValues(alpha: .3),
                      ),
                    ),
                  ),
              ],
            ),
          ),
      ],
    );
  }
}

class _DayHeader extends StatelessWidget {
  const _DayHeader({
    required this.day,
    required this.selected,
    required this.onTap,
  });

  final PlanDay day;
  final bool selected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final label = planFormattedDate(
      context,
      day.date,
      context.l10n.planWeekHeaderPattern,
    );

    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 3),
      child: Material(
        color: selected
            ? PlanStyle.selected(context)
            : Colors.transparent,
        borderRadius: BorderRadius.circular(10),
        child: InkWell(
          onTap: onTap,
          borderRadius: BorderRadius.circular(10),
          child: Center(
            child: FittedBox(
              fit: BoxFit.scaleDown,
              child: Padding(
                padding: const EdgeInsets.symmetric(
                  horizontal: 6,
                ),
                child: Text(
                  label,
                  maxLines: 1,
                  style: TextStyle(
                    fontSize: 13,
                    fontWeight: selected
                        ? FontWeight.w600
                        : FontWeight.w500,
                    color: selected
                        ? PlanStyle.green(context)
                        : PlanStyle.text(context),
                  ),
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}

class _CalendarHalf extends StatelessWidget {
  const _CalendarHalf({
    super.key,
    required this.page,
    required this.days,
    required this.selected,
    required this.mobile,
    required this.rulerWidth,
    required this.onEntry,
    required this.onEmptyTime,
  });

  final int page;
  final List<PlanDay> days;
  final DateTime selected;
  final bool mobile;
  final double rulerWidth;

  final void Function(
    PlanDay day,
    PlanEntry entry,
  ) onEntry;

  final void Function(
    DateTime date,
    int minute,
  ) onEmptyTime;

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (context, constraints) {
        const edge = 9.0;

        final height = constraints.maxHeight;

        if (height <= edge * 2) {
          return const SizedBox.shrink();
        }

        final timelineHeight = height - edge * 2;

        final firstMinute = page * 720;

        return Row(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            SizedBox(
              width: rulerWidth,
              child: _TimeRuler(
                page: page,
                mobile: mobile,
                edge: edge,
                hourHeight: timelineHeight / 12,
              ),
            ),
            for (final day in days)
              Expanded(
                child: Padding(
                  padding: const EdgeInsets.symmetric(
                    vertical: edge,
                  ),
                  child: _DayColumn(
                    day: day,
                    page: page,
                    mobile: mobile,
                    firstMinute: firstMinute,
                    selected: DateUtils.isSameDay(
                      selected,
                      day.date,
                    ),
                    onEntry: (entry) {
                      onEntry(day, entry);
                    },
                    onEmptyTime: (minute) {
                      onEmptyTime(day.date, minute);
                    },
                  ),
                ),
              ),
          ],
        );
      },
    );
  }
}

class _TimeRuler extends StatelessWidget {
  const _TimeRuler({
    required this.page,
    required this.mobile,
    required this.edge,
    required this.hourHeight,
  });

  final int page;
  final bool mobile;
  final double edge;
  final double hourHeight;

  @override
  Widget build(BuildContext context) {
    final labelHeight = math.min(
      17.0,
      hourHeight * .88,
    );

    return Stack(
      children: [
        for (int index = 0; index <= 12; index++)
          Positioned(
            top: edge +
                index * hourHeight -
                labelHeight / 2,
            left: 0,
            right: mobile ? 5 : 8,
            height: labelHeight,
            child: Align(
              alignment: Alignment.centerRight,
              child: FittedBox(
                fit: BoxFit.scaleDown,
                child: Text(
                  planClock(
                    (page * 12 + index) * 60,
                  ),
                  key: ValueKey(
                    'plan-hour-$page-$index',
                  ),
                  maxLines: 1,
                  style: TextStyle(
                    fontSize: mobile ? 11 : 12,
                    height: 1,
                    fontWeight: index % 6 == 0
                        ? FontWeight.w600
                        : FontWeight.w400,
                    color: index % 6 == 0
                        ? PlanStyle.text(context)
                        : PlanStyle.muted(context),
                  ),
                ),
              ),
            ),
          ),
      ],
    );
  }
}

class _DayColumn extends StatelessWidget {
  const _DayColumn({
    required this.day,
    required this.page,
    required this.mobile,
    required this.firstMinute,
    required this.selected,
    required this.onEntry,
    required this.onEmptyTime,
  });

  final PlanDay day;
  final int page;
  final bool mobile;
  final int firstMinute;
  final bool selected;

  final ValueChanged<PlanEntry> onEntry;
  final ValueChanged<int> onEmptyTime;

  List<PlanEntry> _visibleEntries() {
    final lastMinute = firstMinute + 720;

    return day.entries.where((entry) {
      return entry.start < lastMinute &&
          entry.end > firstMinute;
    }).toList();
  }

  @override
  Widget build(BuildContext context) {
    final entries = _visibleEntries();

    return LayoutBuilder(
      builder: (context, constraints) {
        final height = constraints.maxHeight;
        final width = constraints.maxWidth;

        if (height <= 0 || width <= 0) {
          return const SizedBox.shrink();
        }

        final placements = planPlacements(entries);

        return ClipRect(
          child: Stack(
            fit: StackFit.expand,
            children: [
              GestureDetector(
                key: ValueKey(
                  'plan-timeline-$page-'
                  '${day.date.toIso8601String()}',
                ),
                behavior: HitTestBehavior.opaque,
                onTapUp: (details) {
                  final raw =
                      details.localPosition.dy / height * 720;

                  final relative = ((raw / 15).floor() * 15)
                      .clamp(0, 705)
                      .toInt();

                  onEmptyTime(firstMinute + relative);
                },
                child: CustomPaint(
                  painter: _CalendarLines(
                    lineColor: PlanStyle.line(context),
                    selectedColor: selected
                        ? PlanStyle.green(context).withValues(
                            alpha: PlanStyle.dark(context)
                                ? .025
                                : .018,
                          )
                        : Colors.transparent,
                  ),
                ),
              ),
              for (final placement in placements)
                _positionEntry(
                  placement,
                  width,
                  height,
                ),
            ],
          ),
        );
      },
    );
  }

  Widget _positionEntry(
    PlanPlacement placement,
    double width,
    double height,
  ) {
    final entry = placement.entry;

    final start = math.max(
      entry.start,
      firstMinute,
    );

    final end = math.min(
      entry.end,
      firstMinute + 720,
    );

    final columnWidth = width / math.max(
      1,
      placement.columns,
    );

    final top = (start - firstMinute) / 720 * height;

    final actualHeight = (end - start) / 720 * height;

    final gap = math.min(
      2.0,
      actualHeight * .08,
    );

    final cardHeight = math.max(
      .5,
      math.min(
        actualHeight - gap,
        height - top,
      ),
    );

    final inset = math.min(
      mobile ? 4.0 : 3.0,
      columnWidth * .06,
    );

    return Positioned(
      top: top,
      left: placement.column * columnWidth + inset,
      width: math.max(
        1.0,
        columnWidth - inset * 2,
      ),
      height: cardHeight,
      child: _PlanEntryCard(
        key: ValueKey(
          'plan-entry-$page-${entry.id}',
        ),
        entry: entry,
        continuesBefore: entry.start < firstMinute,
        continuesAfter: entry.end > firstMinute + 720,
        onTap: () => onEntry(entry),
      ),
    );
  }
}

class _CalendarLines extends CustomPainter {
  const _CalendarLines({
    required this.lineColor,
    required this.selectedColor,
  });

  final Color lineColor;
  final Color selectedColor;

  @override
  void paint(Canvas canvas, Size size) {
    if (size.isEmpty) {
      return;
    }

    if (selectedColor != Colors.transparent) {
      canvas.drawRect(
        Offset.zero & size,
        Paint()..color = selectedColor,
      );
    }

    final horizontal = Paint()
      ..style = PaintingStyle.stroke
      ..strokeWidth = .8;

    for (int hour = 0; hour <= 12; hour++) {
      final y = size.height * hour / 12;

      horizontal.color = hour % 6 == 0
          ? lineColor
          : lineColor.withValues(alpha: .8);

      canvas.drawLine(
        Offset(0, y),
        Offset(size.width, y),
        horizontal,
      );
    }

    final vertical = Paint()
      ..strokeWidth = .8
      ..color = lineColor;

    canvas.drawLine(
      Offset.zero,
      Offset(0, size.height),
      vertical,
    );

    canvas.drawLine(
      Offset(size.width, 0),
      Offset(size.width, size.height),
      vertical,
    );
  }

  @override
  bool shouldRepaint(covariant _CalendarLines oldDelegate) {
    return oldDelegate.lineColor != lineColor ||
        oldDelegate.selectedColor != selectedColor;
  }
}

class _PlanEntryCard extends StatelessWidget {
  const _PlanEntryCard({
    super.key,
    required this.entry,
    required this.continuesBefore,
    required this.continuesAfter,
    required this.onTap,
  });

  final PlanEntry entry;
  final bool continuesBefore;
  final bool continuesAfter;
  final VoidCallback onTap;

  Color _accent(bool dark) {
    if (dark) {
      return entry.isBreak
          ? const Color(0xFF92969F)
          : const Color(0xFF91E64D);
    }

    return switch (entry.kind) {
      'break' => const Color(0xFFE8BA6A),
      'protected_time' => const Color(0xFFB59BD8),
      'unavailable' => const Color(0xFF9AA4B4),
      'task_commitment' => const Color(0xFF94BC83),
      _ => const Color(0xFFE5B469),
    };
  }

  @override
  Widget build(BuildContext context) {
    final dark = PlanStyle.dark(context);
    final accent = _accent(dark);

    final base = dark
        ? const Color(0xFF1C1F21)
        : Colors.white;

    final background = Color.alphaBlend(
      accent.withValues(
        alpha: dark ? .14 : .15,
      ),
      base,
    );

    return LayoutBuilder(
      builder: (context, constraints) {
        final width = constraints.maxWidth;
        final height = constraints.maxHeight;

        final compact = height < 35 || width < 110;

        final radius = Radius.circular(
          math.min(9.0, height / 4),
        );

        final borderRadius = BorderRadius.vertical(
          top: continuesBefore ? Radius.zero : radius,
          bottom: continuesAfter ? Radius.zero : radius,
        );

        final titleStyle = TextStyle(
          fontSize: compact ? 11.5 : 13,
          fontWeight: FontWeight.w600,
          height: 1.05,
          color: PlanStyle.text(context),
        );

        return Semantics(
          button: true,
          label: '${entry.title}, ${entry.timeLabel}',
          child: Tooltip(
            message: '${entry.title}\n${entry.timeLabel}',
            child: Material(
              color: background,
              borderRadius: borderRadius,
              clipBehavior: Clip.antiAlias,
              child: InkWell(
                onTap: onTap,
                child: Stack(
                  fit: StackFit.expand,
                  children: [
                    Positioned(
                      top: 0,
                      bottom: 0,
                      left: 0,
                      width: math.min(3.0, width),
                      child: ColoredBox(color: accent),
                    ),
                    if (width > 22 && height > 4)
                      Padding(
                        padding: const EdgeInsets.only(
                          left: 8,
                          right: 5,
                        ),
                        child: compact
                            ? Align(
                                alignment: Alignment.centerLeft,
                                child: FittedBox(
                                  fit: BoxFit.scaleDown,
                                  alignment: Alignment.centerLeft,
                                  child: SizedBox(
                                    width: math.max(
                                      1.0,
                                      width - 14,
                                    ),
                                    child: Text(
                                      entry.title,
                                      maxLines: 1,
                                      overflow: TextOverflow.ellipsis,
                                      style: titleStyle,
                                    ),
                                  ),
                                ),
                              )
                            : Column(
                                mainAxisAlignment:
                                    MainAxisAlignment.center,
                                crossAxisAlignment:
                                    CrossAxisAlignment.start,
                                children: [
                                  Flexible(
                                    child: Text(
                                      entry.title,
                                      maxLines: 1,
                                      overflow: TextOverflow.ellipsis,
                                      style: titleStyle,
                                    ),
                                  ),
                                  const SizedBox(height: 2),
                                  Flexible(
                                    child: Text(
                                      entry.timeLabel,
                                      maxLines: 1,
                                      overflow:
                                          TextOverflow.ellipsis,
                                      style: TextStyle(
                                        fontSize: 11,
                                        height: 1.1,
                                        color: PlanStyle.muted(
                                          context,
                                        ),
                                      ),
                                    ),
                                  ),
                                ],
                              ),
                      ),
                  ],
                ),
              ),
            ),
          ),
        );
      },
    );
  }
}
