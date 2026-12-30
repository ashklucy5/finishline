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

/// Reads calendar wall-clock values without converting them into the
/// device's local time zone.
DateTime? planWallDateTime(Object? value) {
  if (value is! String) {
    return null;
  }

  final match = RegExp(
    r'^(\d{4})-(\d{2})-(\d{2})[T ]'
    r'(\d{2}):(\d{2})',
  ).firstMatch(value);

  if (match == null) {
    return null;
  }

  final year = int.parse(match.group(1)!);
  final month = int.parse(match.group(2)!);
  final day = int.parse(match.group(3)!);
  final hour = int.parse(match.group(4)!);
  final minute = int.parse(match.group(5)!);

  final result = DateTime.utc(
    year,
    month,
    day,
    hour,
    minute,
  );

  if (result.year != year ||
      result.month != month ||
      result.day != day ||
      result.hour != hour ||
      result.minute != minute) {
    return null;
  }

  return result;
}

/// Long task commitments use the compact calendar section.
/// Short overnight sessions remain on the hourly timeline.
bool planIsLongCommitment(PlanEntry entry) {
  if (!entry.commitment) {
    return false;
  }

  final start = planWallDateTime(entry.raw['start_edit']);
  final end = planWallDateTime(entry.raw['end_edit']);

  if (start == null ||
      end == null ||
      !end.isAfter(start)) {
    return false;
  }

  return end.difference(start).inMinutes >= 1440;
}

String planEntryRange(
  BuildContext context,
  PlanEntry entry,
) {
  final start = planWallDateTime(entry.raw['start_edit']);
  final end = planWallDateTime(entry.raw['end_edit']);

  if (start == null ||
      end == null ||
      !end.isAfter(start) ||
      DateUtils.isSameDay(start, end)) {
    return entry.timeLabel;
  }

  final l10n = context.l10n;

  String format(DateTime value) {
    final date = planFormattedDate(
      context,
      value,
      l10n.planDatePattern,
    );

    final time = planClock(
      value.hour * 60 + value.minute,
    );

    return '$date $time';
  }

  return l10n.planDateRange(
    format(start),
    format(end),
  );
}

/// Carries the complete date range to the existing appointment dialog
/// while preserving the original identity, revision and raw fields.
class _RangeEntry extends PlanEntry {
  _RangeEntry(
    PlanEntry source,
    this.label,
  ) : super(
          id: source.id,
          title: source.title,
          start: source.start,
          end: source.end,
          kind: source.kind,
          commitment: source.commitment,
          overlap: source.overlap,
          taskId: source.taskId,
          raw: source.raw,
        );

  final String label;

  @override
  String get timeLabel => label;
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
  bool _expanded = false;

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
  void didUpdateWidget(
    covariant PlanCalendarGrid oldWidget,
  ) {
    super.didUpdateWidget(oldWidget);

    if (!DateUtils.isSameDay(
          oldWidget.selected,
          widget.selected,
        ) ||
        oldWidget.days.length != widget.days.length) {
      _expanded = false;
    }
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
          duration: const Duration(milliseconds: 260),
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
      (_) {
        if (!mounted || _moving) {
          return;
        }

        _goTo(delta.dy > 0 ? 1 : 0);
      },
    );
  }

  void _open(
    PlanDay day,
    PlanEntry entry,
  ) {
    final range = planEntryRange(context, entry);

    if (range == entry.timeLabel) {
      widget.onEntry(day, entry);
      return;
    }

    widget.onEntry(
      day,
      _RangeEntry(entry, range),
    );
  }

  List<({PlanDay day, PlanEntry entry})> _longEntries() {
    final result = <String, ({PlanDay day, PlanEntry entry})>{};

    for (final day in widget.days) {
      for (final entry in day.entries) {
        if (!planIsLongCommitment(entry)) {
          continue;
        }

        if (!result.containsKey(entry.id) ||
            DateUtils.isSameDay(day.date, widget.selected)) {
          result[entry.id] = (
            day: day,
            entry: entry,
          );
        }
      }
    }

    final items = result.values.toList();

    items.sort((a, b) {
      final first = planWallDateTime(
        a.entry.raw['start_edit'],
      );

      final second = planWallDateTime(
        b.entry.raw['start_edit'],
      );

      final order = first?.compareTo(second ?? first) ?? 0;

      if (order != 0) {
        return order;
      }

      return a.entry.id.compareTo(b.entry.id);
    });

    return items;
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
              for (var i = 0; i < 2; i++)
                Padding(
                  padding: const EdgeInsets.symmetric(
                    vertical: 3,
                  ),
                  child: AnimatedContainer(
                    duration: const Duration(
                      milliseconds: 180,
                    ),
                    width: 5,
                    height: _page == i ? 12 : 5,
                    decoration: BoxDecoration(
                      borderRadius: BorderRadius.circular(6),
                      color: _page == i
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

  Widget _mobileIndicator() {
    return SizedBox(
      height: 14,
      child: Row(
        mainAxisAlignment: MainAxisAlignment.center,
        children: [
          for (var i = 0; i < 2; i++)
            Padding(
              padding: const EdgeInsets.symmetric(
                horizontal: 3,
              ),
              child: AnimatedContainer(
                duration: const Duration(
                  milliseconds: 180,
                ),
                width: _page == i ? 16 : 5,
                height: 4,
                decoration: BoxDecoration(
                  borderRadius: BorderRadius.circular(5),
                  color: _page == i
                      ? PlanStyle.green(context)
                      : PlanStyle.muted(context)
                          .withValues(alpha: .3),
                ),
              ),
            ),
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

    final longEntries = _longEntries();

    return LayoutBuilder(
      builder: (context, constraints) {
        final canExpand = constraints.maxHeight >= 280;

        return Column(
          key: const ValueKey('plan-24-hour-calendar'),
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            if (showHeader) ...[
              _weekHeader(rulerWidth, controlsWidth),
              const SizedBox(height: 4),
            ],
            if (longEntries.isNotEmpty)
              Padding(
                padding: EdgeInsets.only(
                  right: controlsWidth,
                  bottom: 4,
                ),
                child: _LongCommitmentSection(
                  items: longEntries,
                  mobile: mobile,
                  expanded: _expanded && canExpand,
                  canExpand: canExpand,
                  onToggle: () {
                    setState(() {
                      _expanded = !_expanded;
                    });
                  },
                  onEntry: _open,
                ),
              ),
            Expanded(
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Expanded(
                    child: ScrollConfiguration(
                      behavior: ScrollConfiguration.of(context)
                          .copyWith(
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
                              onEntry: _open,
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
            if (mobile) _mobileIndicator(),
          ],
        );
      },
    );
  }
}

class _LongCommitmentSection extends StatelessWidget {
  const _LongCommitmentSection({
    required this.items,
    required this.mobile,
    required this.expanded,
    required this.canExpand,
    required this.onToggle,
    required this.onEntry,
  });

  final List<({PlanDay day, PlanEntry entry})> items;
  final bool mobile;
  final bool expanded;
  final bool canExpand;
  final VoidCallback onToggle;
  final void Function(PlanDay, PlanEntry) onEntry;

  Future<void> _showAll(BuildContext context) async {
    final selected = await showModalBottomSheet<int>(
      context: context,
      showDragHandle: true,
      useSafeArea: true,
      backgroundColor: PlanStyle.panel(context),
      builder: (sheetContext) {
        return SafeArea(
          child: ListView.builder(
            shrinkWrap: true,
            padding: const EdgeInsets.fromLTRB(
              12,
              0,
              12,
              16,
            ),
            itemCount: items.length,
            itemBuilder: (context, index) {
              final item = items[index];

              return ListTile(
                key: ValueKey(
                  'plan-long-list-${item.entry.id}',
                ),
                leading: Icon(
                  Icons.date_range_rounded,
                  color: PlanStyle.green(context),
                  size: 20,
                ),
                title: Text(item.entry.title),
                subtitle: Text(
                  planEntryRange(context, item.entry),
                ),
                onTap: () {
                  Navigator.of(context).pop(index);
                },
              );
            },
          ),
        );
      },
    );

    if (selected != null && context.mounted) {
      final item = items[selected];
      onEntry(item.day, item.entry);
    }
  }

  Widget _item(
    BuildContext context,
    int index,
  ) {
    final item = items[index];
    final entry = item.entry;
    final range = planEntryRange(context, entry);

    return Semantics(
      button: true,
      label: '${entry.title}, $range',
      excludeSemantics: true,
      onTap: () => onEntry(item.day, entry),
      child: Tooltip(
        message: '${entry.title}\n$range',
        child: Material(
          key: ValueKey('plan-long-${entry.id}'),
          color: PlanStyle.selected(context),
          borderRadius: BorderRadius.circular(8),
          clipBehavior: Clip.antiAlias,
          child: InkWell(
            onTap: () => onEntry(item.day, entry),
            child: Row(
              children: [
                Container(
                  width: 3,
                  color: PlanStyle.green(context),
                ),
                const SizedBox(width: 8),
                Expanded(
                  child: Text(
                    entry.title,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: TextStyle(
                      fontSize: mobile ? 12 : 13,
                      fontWeight: FontWeight.w600,
                      color: PlanStyle.text(context),
                    ),
                  ),
                ),
                if (!mobile)
                  Flexible(
                    child: Text(
                      range,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: TextStyle(
                        fontSize: 11,
                        color: PlanStyle.muted(context),
                      ),
                    ),
                  ),
                const SizedBox(width: 8),
              ],
            ),
          ),
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final count = items.length;

    final label = context.l10n.planTaskCount(count);

    return Container(
      key: const ValueKey('plan-long-section'),
      padding: const EdgeInsets.all(4),
      decoration: BoxDecoration(
        color: PlanStyle.panel(context),
        borderRadius: BorderRadius.circular(11),
        border: Border.all(
          color: PlanStyle.line(context),
          width: .8,
        ),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Tooltip(
            message: label,
            child: SizedBox(
              height: 30,
              width: 33,
              child: IconButton(
                key: const ValueKey('plan-long-list'),
                padding: EdgeInsets.zero,
                tooltip: label,
                icon: Icon(
                  Icons.date_range_rounded,
                  size: 17,
                  color: PlanStyle.green(context),
                ),
                onPressed: () => _showAll(context),
              ),
            ),
          ),
          const SizedBox(width: 3),
          Expanded(
            child: expanded && count > 1
                ? SizedBox(
                    height: math.min(
                      98.0,
                      count * 34.0 - 4,
                    ),
                    child: ListView.separated(
                      key: const ValueKey(
                        'plan-long-expanded',
                      ),
                      primary: false,
                      padding: EdgeInsets.zero,
                      itemCount: count,
                      separatorBuilder: (_, _) {
                        return const SizedBox(height: 4);
                      },
                      itemBuilder: (context, index) {
                        return SizedBox(
                          height: 30,
                          child: _item(context, index),
                        );
                      },
                    ),
                  )
                : SizedBox(
                    height: 30,
                    child: _item(context, 0),
                  ),
          ),
          if (count > 1)
            SizedBox(
              height: 30,
              child: TextButton(
                key: const ValueKey('plan-long-toggle'),
                style: TextButton.styleFrom(
                  minimumSize: Size.zero,
                  padding: const EdgeInsets.symmetric(
                    horizontal: 7,
                  ),
                  tapTargetSize:
                      MaterialTapTargetSize.shrinkWrap,
                  foregroundColor: PlanStyle.green(context),
                ),
                onPressed: canExpand
                    ? onToggle
                    : () => _showAll(context),
                child: Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Text(
                      expanded ? '$count' : '+${count - 1}',
                      style: const TextStyle(fontSize: 12),
                    ),
                    Icon(
                      expanded
                          ? Icons.expand_less_rounded
                          : Icons.expand_more_rounded,
                      size: 16,
                    ),
                  ],
                ),
              ),
            ),
        ],
      ),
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

  final void Function(PlanDay, PlanEntry) onEntry;
  final void Function(DateTime, int) onEmptyTime;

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
                    key: ValueKey(
                      'plan-column-$page-'
                      '${day.date.toIso8601String()}',
                    ),
                    day: day,
                    page: page,
                    mobile: mobile,
                    selected: DateUtils.isSameDay(
                      selected,
                      day.date,
                    ),
                    onEntry: (entry) => onEntry(day, entry),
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
        for (var index = 0; index <= 12; index++)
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
                  planClock((page * 12 + index) * 60),
                  key: ValueKey('plan-hour-$page-$index'),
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

class _DayColumn extends StatefulWidget {
  const _DayColumn({
    super.key,
    required this.day,
    required this.page,
    required this.mobile,
    required this.selected,
    required this.onEntry,
    required this.onEmptyTime,
  });

  final PlanDay day;
  final int page;
  final bool mobile;
  final bool selected;

  final ValueChanged<PlanEntry> onEntry;
  final ValueChanged<int> onEmptyTime;

  @override
  State<_DayColumn> createState() => _DayColumnState();
}

class _DayColumnState extends State<_DayColumn> {
  final ScrollController _horizontal = ScrollController();

  int get firstMinute => widget.page * 720;

  int get lastMinute => firstMinute + 720;

  @override
  void dispose() {
    _horizontal.dispose();

    super.dispose();
  }

  List<PlanEntry> _visible() {
    return widget.day.entries.where((entry) {
      return !planIsLongCommitment(entry) &&
          entry.start < lastMinute &&
          entry.end > firstMinute;
    }).toList();
  }

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (context, constraints) {
        final height = constraints.maxHeight;
        final viewportWidth = constraints.maxWidth;

        if (height <= 0 || viewportWidth <= 0) {
          return const SizedBox.shrink();
        }

        final entries = _visible();

        final minimumMinutes = math.min(
          720,
          (720 * 22 / height).ceil(),
        );

        final original = <PlanEntry, PlanEntry>{};

        final visible = <PlanEntry>[];

        for (final entry in entries) {
          final clippedStart = math.max(
            firstMinute,
            entry.start,
          );

          final clippedEnd = math.min(
            lastMinute,
            entry.end,
          );

          final visualStart = math.min(
            clippedStart,
            lastMinute - minimumMinutes,
          );

          final visualEnd = math.min(
            lastMinute,
            math.max(
              clippedEnd,
              visualStart + minimumMinutes,
            ),
          );

          final visual = PlanEntry(
            id: entry.id,
            title: entry.title,
            start: visualStart,
            end: visualEnd,
            kind: entry.kind,
            commitment: entry.commitment,
            overlap: entry.overlap,
            taskId: entry.taskId,
            raw: entry.raw,
          );

          original[visual] = entry;
          visible.add(visual);
        }

        final placements = planPlacements(visible);

        var maxColumns = 1;

        for (final placement in placements) {
          maxColumns = math.max(
            maxColumns,
            placement.columns,
          );
        }

        final minimumColumnWidth = widget.mobile
            ? 94.0
            : 92.0;

        final contentWidth = maxColumns == 1
            ? viewportWidth
            : math.max(
                viewportWidth,
                maxColumns * minimumColumnWidth,
              );

        final scrollable = contentWidth > viewportWidth + .5;

        final timeline = SizedBox(
          width: contentWidth,
          height: height,
          child: Stack(
            fit: StackFit.expand,
            children: [
              GestureDetector(
                key: ValueKey(
                  'plan-timeline-${widget.page}-'
                  '${widget.day.date.toIso8601String()}',
                ),
                behavior: HitTestBehavior.opaque,
                onTapUp: (details) {
                  final relative =
                      details.localPosition.dy / height * 720;

                  final minute = ((relative / 15).floor() * 15)
                      .clamp(0, 705)
                      .toInt();

                  widget.onEmptyTime(firstMinute + minute);
                },
                child: CustomPaint(
                  painter: _CalendarLines(
                    lineColor: PlanStyle.line(context),
                    selectedColor: widget.selected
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
                  original[placement.entry]!,
                  contentWidth,
                  height,
                ),
            ],
          ),
        );

        if (!scrollable) {
          return ClipRect(child: timeline);
        }

        return ClipRect(
          child: Scrollbar(
            controller: _horizontal,
            thumbVisibility: true,
            interactive: true,
            thickness: 4,
            radius: const Radius.circular(4),
            scrollbarOrientation: ScrollbarOrientation.bottom,
            child: SingleChildScrollView(
              key: ValueKey(
                'plan-overlap-scroll-${widget.page}-'
                '${widget.day.date.toIso8601String()}',
              ),
              controller: _horizontal,
              scrollDirection: Axis.horizontal,
              physics: const ClampingScrollPhysics(),
              child: timeline,
            ),
          ),
        );
      },
    );
  }

  Widget _positionEntry(
    PlanPlacement placement,
    PlanEntry entry,
    double width,
    double height,
  ) {
    final visual = placement.entry;

    final columnWidth = width / placement.columns;

    final top = (visual.start - firstMinute) / 720 * height;

    final actualHeight = visual.duration / 720 * height;

    final gap = math.min(2.0, actualHeight * .08);

    final cardHeight = math.max(
      .5,
      math.min(
        actualHeight - gap,
        height - top,
      ),
    );

    final inset = math.min(
      widget.mobile ? 3.5 : 3.0,
      columnWidth * .05,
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
          'plan-entry-${widget.page}-${entry.id}',
        ),
        entry: entry,
        continuesBefore: entry.start < firstMinute,
        continuesAfter: entry.end > lastMinute,
        onTap: () => widget.onEntry(entry),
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

    for (var hour = 0; hour <= 12; hour++) {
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

    final background = Color.alphaBlend(
      accent.withValues(alpha: dark ? .14 : .15),
      dark ? const Color(0xFF1C1F21) : Colors.white,
    );

    final range = planEntryRange(context, entry);

    final semantics = [
      entry.title,
      range,
      if (entry.overlap) context.l10n.planOverlap,
    ].join(', ');

    return LayoutBuilder(
      builder: (context, constraints) {
        final width = constraints.maxWidth;
        final height = constraints.maxHeight;

        final compact = height < 35 || width < 88;

        final radius = Radius.circular(
          math.min(9.0, height / 4),
        );

        final borderRadius = BorderRadius.vertical(
          top: continuesBefore ? Radius.zero : radius,
          bottom: continuesAfter ? Radius.zero : radius,
        );

        return Semantics(
          button: true,
          label: semantics,
          excludeSemantics: true,
          onTap: onTap,
          child: Tooltip(
            message: '${entry.title}\n$range',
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
                        child: Column(
                          mainAxisAlignment:
                              MainAxisAlignment.center,
                          crossAxisAlignment:
                              CrossAxisAlignment.start,
                          children: [
                            Flexible(
                              child: Align(
                                alignment: Alignment.centerLeft,
                                heightFactor: 1,
                                child: Text(
                                  entry.title,
                                  maxLines: 1,
                                  overflow: TextOverflow.ellipsis,
                                  style: TextStyle(
                                    fontSize: compact ? 11.5 : 13,
                                    fontWeight: FontWeight.w600,
                                    height: 1.05,
                                    color: PlanStyle.text(context),
                                  ),
                                ),
                              ),
                            ),
                            if (!compact) ...[
                              const SizedBox(height: 2),
                              Flexible(
                                child: Text(
                                  entry.timeLabel,
                                  maxLines: 1,
                                  overflow: TextOverflow.ellipsis,
                                  style: TextStyle(
                                    fontSize: 11,
                                    height: 1.1,
                                    color: PlanStyle.muted(context),
                                  ),
                                ),
                              ),
                            ],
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
