import 'dart:math' as math;

import 'package:flutter/material.dart';
import 'package:intl/intl.dart';

import '../../../design_system/localization/localization_extension.dart';

Future<DateTime?> showPlanDatePicker({
  required BuildContext context,
  required DateTime initialDate,
  required DateTime firstDate,
  required DateTime lastDate,
  DateTime? currentDate,
  String? helpText,
}) {
  return showDialog<DateTime>(
    context: context,
    useSafeArea: true,
    builder: (context) {
      return PlanDatePicker(
        initialDate: initialDate,
        firstDate: firstDate,
        lastDate: lastDate,
        currentDate: currentDate ?? DateTime.now(),
        helpText: helpText,
      );
    },
  );
}

enum _PickerView {
  days,
  months,
  years,
}

class PlanDatePicker extends StatefulWidget {
  const PlanDatePicker({
    super.key,
    required this.initialDate,
    required this.firstDate,
    required this.lastDate,
    required this.currentDate,
    this.helpText,
  });

  final DateTime initialDate;
  final DateTime firstDate;
  final DateTime lastDate;
  final DateTime currentDate;
  final String? helpText;

  @override
  State<PlanDatePicker> createState() {
    return _PlanDatePickerState();
  }
}

class _PlanDatePickerState extends State<PlanDatePicker> {
  late DateTime _selected;

  late DateTime _first;
  late DateTime _last;
  late DateTime _today;

  _PickerView _view = _PickerView.days;

  DateTime _date(DateTime value) {
    return DateTime.utc(
      value.year,
      value.month,
      value.day,
    );
  }

  @override
  void initState() {
    super.initState();

    _first = _date(widget.firstDate);
    _last = _date(widget.lastDate);
    _today = _date(widget.currentDate);

    if (_last.isBefore(_first)) {
      throw ArgumentError.value(
        widget.lastDate,
        'lastDate',
      );
    }

    _selected = _clamp(_date(widget.initialDate));
  }

  DateTime _clamp(DateTime value) {
    if (value.isBefore(_first)) {
      return _first;
    }

    if (value.isAfter(_last)) {
      return _last;
    }

    return value;
  }

  bool get _dark {
    return Theme.of(context).brightness == Brightness.dark;
  }

  Color get _background {
    return _dark
        ? const Color(0xFF202225)
        : const Color(0xFFFCFDFE);
  }

  Color get _surface {
    return _dark
        ? const Color(0xFF292B2F)
        : const Color(0xFFF4F6F7);
  }

  Color get _text {
    return _dark
        ? const Color(0xFFF2F3F5)
        : const Color(0xFF202225);
  }

  Color get _muted {
    return _dark
        ? const Color(0xFFB1B5BC)
        : const Color(0xFF64696F);
  }

  Color get _line {
    return _dark
        ? const Color(0xFF393C41)
        : const Color(0xFFE1E4E7);
  }

  Color get _accent {
    return _dark
        ? const Color(0xFFA8E879)
        : const Color(0xFF527A43);
  }

  Color get _selectedBackground {
    return _dark
        ? const Color(0xFF30452A)
        : const Color(0xFFE6F0E1);
  }

  String get _locale => context.l10n.localeName;

  String _monthName(int month) {
    return DateFormat.MMMM(_locale).format(
      DateTime.utc(2024, month),
    );
  }

  String _monthShort(int month) {
    return DateFormat.MMM(_locale).format(
      DateTime.utc(2024, month),
    );
  }

  String _yearName(int year) {
    return DateFormat.y(_locale).format(
      DateTime.utc(year),
    );
  }

  String _dayNumber(int day) {
    return NumberFormat('0', _locale).format(day);
  }

  bool _available(DateTime value) {
    return !value.isBefore(_first) &&
        !value.isAfter(_last);
  }

  bool _monthAvailable(int year, int month) {
    final first = DateTime.utc(year, month);

    final last = DateTime.utc(
      year,
      month,
      DateUtils.getDaysInMonth(year, month),
    );

    return !last.isBefore(_first) &&
        !first.isAfter(_last);
  }

  void _changeMonthAndYear(
    int year,
    int month, {
    _PickerView nextView = _PickerView.days,
  }) {
    if (year < _first.year || year > _last.year) {
      return;
    }

    if (!_monthAvailable(year, month)) {
      return;
    }

    final maximumDay = DateUtils.getDaysInMonth(
      year,
      month,
    );

    final day = math.min(
      _selected.day,
      maximumDay,
    );

    setState(() {
      _selected = _clamp(
        DateTime.utc(year, month, day),
      );

      _view = nextView;
    });
  }

  void _selectYear(int year) {
    var month = _selected.month;

    if (year == _first.year && month < _first.month) {
      month = _first.month;
    }

    if (year == _last.year && month > _last.month) {
      month = _last.month;
    }

    _changeMonthAndYear(year, month);
  }

  void _moveMonth(int direction) {
    final target = DateTime.utc(
      _selected.year,
      _selected.month + direction,
    );

    _changeMonthAndYear(
      target.year,
      target.month,
    );
  }

  void _toggle(_PickerView view) {
    setState(() {
      _view = _view == view
          ? _PickerView.days
          : view;
    });
  }

  void _selectDay(DateTime date) {
    if (!_available(date)) {
      return;
    }

    setState(() {
      _selected = date;
    });
  }

  Widget _headerButton({
    required String key,
    required String label,
    required _PickerView view,
  }) {
    final active = _view == view;

    return Material(
      color: active ? _selectedBackground : _surface,
      borderRadius: BorderRadius.circular(11),
      child: InkWell(
        key: ValueKey(key),
        borderRadius: BorderRadius.circular(11),
        onTap: () => _toggle(view),
        child: Container(
          height: 40,
          padding: const EdgeInsets.symmetric(
            horizontal: 9,
          ),
          decoration: BoxDecoration(
            borderRadius: BorderRadius.circular(11),
            border: Border.all(
              color: active
                  ? _accent.withValues(alpha: .6)
                  : _line,
              width: .8,
            ),
          ),
          child: Row(
            children: [
              Expanded(
                child: FittedBox(
                  fit: BoxFit.scaleDown,
                  alignment: Alignment.center,
                  child: Text(
                    label,
                    maxLines: 1,
                    style: TextStyle(
                      fontSize: 14,
                      fontWeight: FontWeight.w600,
                      color: active ? _accent : _text,
                    ),
                  ),
                ),
              ),
              const SizedBox(width: 3),
              Icon(
                active
                    ? Icons.keyboard_arrow_up_rounded
                    : Icons.keyboard_arrow_down_rounded,
                size: 17,
                color: active ? _accent : _muted,
              ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _header() {
    final material = MaterialLocalizations.of(context);

    final previous = DateTime.utc(
      _selected.year,
      _selected.month - 1,
    );

    final next = DateTime.utc(
      _selected.year,
      _selected.month + 1,
    );

    return Row(
      children: [
        IconButton(
          key: const ValueKey('plan-picker-previous'),
          tooltip: material.previousMonthTooltip,
          padding: EdgeInsets.zero,
          constraints: const BoxConstraints.tightFor(
            width: 36,
            height: 40,
          ),
          onPressed: _monthAvailable(
            previous.year,
            previous.month,
          )
              ? () => _moveMonth(-1)
              : null,
          icon: const Icon(
            Icons.chevron_left_rounded,
            size: 22,
          ),
        ),
        const SizedBox(width: 4),
        Expanded(
          flex: 6,
          child: _headerButton(
            key: 'plan-picker-month',
            label: _monthName(_selected.month),
            view: _PickerView.months,
          ),
        ),
        const SizedBox(width: 7),
        Expanded(
          flex: 5,
          child: _headerButton(
            key: 'plan-picker-year',
            label: _yearName(_selected.year),
            view: _PickerView.years,
          ),
        ),
        const SizedBox(width: 4),
        IconButton(
          key: const ValueKey('plan-picker-next'),
          tooltip: material.nextMonthTooltip,
          padding: EdgeInsets.zero,
          constraints: const BoxConstraints.tightFor(
            width: 36,
            height: 40,
          ),
          onPressed: _monthAvailable(
            next.year,
            next.month,
          )
              ? () => _moveMonth(1)
              : null,
          icon: const Icon(
            Icons.chevron_right_rounded,
            size: 22,
          ),
        ),
      ],
    );
  }

  Widget _weekdays() {
    final monday = DateTime.utc(2024, 1, 1);

    return SizedBox(
      height: 28,
      child: Row(
        children: [
          for (var i = 0; i < 7; i++)
            Expanded(
              child: Center(
                child: Padding(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 2,
                  ),
                  child: FittedBox(
                    fit: BoxFit.scaleDown,
                    child: Text(
                      DateFormat.E(_locale).format(
                        monday.add(Duration(days: i)),
                      ),
                      key: ValueKey(
                        'plan-picker-weekday-${i + 1}',
                      ),
                      maxLines: 1,
                      style: TextStyle(
                        fontSize: 11.5,
                        fontWeight: FontWeight.w500,
                        color: _muted,
                      ),
                    ),
                  ),
                ),
              ),
            ),
        ],
      ),
    );
  }

  Widget _dayCell(DateTime date) {
    final selected = DateUtils.isSameDay(
      date,
      _selected,
    );

    final today = DateUtils.isSameDay(
      date,
      _today,
    );

    final enabled = _available(date);

    final label = DateFormat.yMMMMEEEEd(
      _locale,
    ).format(date);

    return Padding(
      padding: const EdgeInsets.all(2),
      child: Semantics(
        button: true,
        selected: selected,
        enabled: enabled,
        label: label,
        excludeSemantics: true,
        onTap: enabled ? () => _selectDay(date) : null,
        child: Material(
          color: selected
              ? _selectedBackground
              : Colors.transparent,
          borderRadius: BorderRadius.circular(11),
          child: InkWell(
            key: ValueKey('plan-picker-day-${date.day}'),
            borderRadius: BorderRadius.circular(11),
            onTap: enabled ? () => _selectDay(date) : null,
            child: DecoratedBox(
              decoration: BoxDecoration(
                borderRadius: BorderRadius.circular(11),
                border: Border.all(
                  color: selected
                      ? _accent.withValues(alpha: .7)
                      : today
                          ? _accent.withValues(alpha: .45)
                          : Colors.transparent,
                  width: .9,
                ),
              ),
              child: Center(
                child: FittedBox(
                  fit: BoxFit.scaleDown,
                  child: Text(
                    _dayNumber(date.day),
                    style: TextStyle(
                      fontSize: 14,
                      fontWeight: selected || today
                          ? FontWeight.w600
                          : FontWeight.w400,
                      color: !enabled
                          ? _muted.withValues(alpha: .35)
                          : selected || today
                              ? _accent
                              : _text,
                    ),
                  ),
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }

  Widget _days() {
    final first = DateTime.utc(
      _selected.year,
      _selected.month,
    );

    final offset = first.weekday - DateTime.monday;

    final count = DateUtils.getDaysInMonth(
      _selected.year,
      _selected.month,
    );

    return Column(
      key: const ValueKey('plan-picker-days'),
      children: [
        _weekdays(),
        Expanded(
          child: LayoutBuilder(
            builder: (context, constraints) {
              final rowHeight = constraints.maxHeight / 6;

              return Column(
                children: [
                  for (var row = 0; row < 6; row++)
                    SizedBox(
                      height: rowHeight,
                      child: Row(
                        children: [
                          for (var column = 0;
                              column < 7;
                              column++)
                            Expanded(
                              child: Builder(
                                builder: (context) {
                                  final day = row * 7 +
                                      column -
                                      offset +
                                      1;

                                  if (day < 1 || day > count) {
                                    return const SizedBox.shrink();
                                  }

                                  return _dayCell(
                                    DateTime.utc(
                                      _selected.year,
                                      _selected.month,
                                      day,
                                    ),
                                  );
                                },
                              ),
                            ),
                        ],
                      ),
                    ),
                ],
              );
            },
          ),
        ),
      ],
    );
  }

  Widget _choice({
    required String key,
    required String text,
    required bool selected,
    required bool enabled,
    required VoidCallback onTap,
  }) {
    return Padding(
      padding: const EdgeInsets.all(4),
      child: Material(
        color: selected
            ? _selectedBackground
            : Colors.transparent,
        borderRadius: BorderRadius.circular(12),
        child: InkWell(
          key: ValueKey(key),
          onTap: enabled ? onTap : null,
          borderRadius: BorderRadius.circular(12),
          child: Container(
            alignment: Alignment.center,
            decoration: BoxDecoration(
              borderRadius: BorderRadius.circular(12),
              border: Border.all(
                color: selected
                    ? _accent.withValues(alpha: .6)
                    : Colors.transparent,
                width: .8,
              ),
            ),
            padding: const EdgeInsets.symmetric(
              horizontal: 4,
            ),
            child: FittedBox(
              fit: BoxFit.scaleDown,
              child: Text(
                text,
                maxLines: 1,
                style: TextStyle(
                  fontSize: 14,
                  color: !enabled
                      ? _muted.withValues(alpha: .35)
                      : selected
                          ? _accent
                          : _text,
                  fontWeight: selected
                      ? FontWeight.w600
                      : FontWeight.w400,
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }

  Widget _months() {
    return LayoutBuilder(
      key: const ValueKey('plan-picker-months'),
      builder: (context, constraints) {
        return GridView.builder(
          padding: EdgeInsets.zero,
          primary: false,
          physics: const NeverScrollableScrollPhysics(),
          itemCount: 12,
          gridDelegate: SliverGridDelegateWithFixedCrossAxisCount(
            crossAxisCount: 3,
            mainAxisExtent: constraints.maxHeight / 4,
          ),
          itemBuilder: (context, index) {
            final month = index + 1;

            return _choice(
              key: 'plan-picker-month-$month',
              text: _monthShort(month),
              selected: _selected.month == month,
              enabled: _monthAvailable(
                _selected.year,
                month,
              ),
              onTap: () {
                _changeMonthAndYear(
                  _selected.year,
                  month,
                );
              },
            );
          },
        );
      },
    );
  }

  Widget _years() {
    return _PlanYearGrid(
      key: ValueKey(
        'plan-picker-years-${_selected.year}',
      ),
      firstYear: _first.year,
      lastYear: _last.year,
      selectedYear: _selected.year,
      builder: (year) {
        return _choice(
          key: 'plan-picker-year-$year',
          text: _yearName(year),
          selected: year == _selected.year,
          enabled: true,
          onTap: () => _selectYear(year),
        );
      },
    );
  }

  Widget _content() {
    return switch (_view) {
      _PickerView.days => _days(),
      _PickerView.months => _months(),
      _PickerView.years => _years(),
    };
  }

  Widget _actions() {
    final material = MaterialLocalizations.of(context);

    return Row(
      mainAxisAlignment: MainAxisAlignment.end,
      children: [
        TextButton(
          key: const ValueKey('plan-picker-cancel'),
          onPressed: () => Navigator.of(context).pop(),
          style: TextButton.styleFrom(
            foregroundColor: _muted,
          ),
          child: Text(material.cancelButtonLabel),
        ),
        const SizedBox(width: 8),
        FilledButton(
          key: const ValueKey('plan-picker-confirm'),
          onPressed: () {
            Navigator.of(context).pop(_selected);
          },
          style: FilledButton.styleFrom(
            backgroundColor: _selectedBackground,
            foregroundColor: _accent,
          ),
          child: Text(material.okButtonLabel),
        ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final screen = MediaQuery.sizeOf(context);

    final width = math.min(
      390.0,
      math.max(240.0, screen.width - 32),
    );

    final height = math.min(
      470.0,
      math.max(220.0, screen.height - 56),
    );

    final selectedLabel = DateFormat.yMMMEd(
      _locale,
    ).format(_selected);

    return Dialog(
      key: const ValueKey('plan-date-picker'),
      insetPadding: const EdgeInsets.all(12),
      backgroundColor: _background,
      surfaceTintColor: Colors.transparent,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(22),
        side: BorderSide(
          color: _line,
          width: .8,
        ),
      ),
      clipBehavior: Clip.antiAlias,
      child: SizedBox(
        width: width,
        height: height,
        child: LayoutBuilder(
          builder: (context, constraints) {
            final compact = constraints.maxHeight < 350;

            return Padding(
              padding: EdgeInsets.fromLTRB(
                12,
                compact ? 5 : 14,
                12,
                compact ? 4 : 10,
              ),
              child: Column(
                crossAxisAlignment:
                    CrossAxisAlignment.stretch,
                children: [
                  if (!compact) ...[
                    Padding(
                      padding: const EdgeInsets.symmetric(
                        horizontal: 5,
                      ),
                      child: Text(
                        widget.helpText ??
                            context.l10n.planChooseDate,
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: TextStyle(
                          fontSize: 12,
                          color: _muted,
                          fontWeight: FontWeight.w500,
                        ),
                      ),
                    ),
                    const SizedBox(height: 5),
                    Padding(
                      padding: const EdgeInsets.symmetric(
                        horizontal: 5,
                      ),
                      child: Text(
                        selectedLabel,
                        key: const ValueKey(
                          'plan-picker-selected-date',
                        ),
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: TextStyle(
                          fontSize: 20,
                          fontWeight: FontWeight.w600,
                          color: _text,
                        ),
                      ),
                    ),
                    const SizedBox(height: 13),
                  ],
                  _header(),
                  const SizedBox(height: 6),
                  Expanded(
                    child: _content(),
                  ),
                  Divider(
                    height: 10,
                    thickness: .7,
                    color: _line,
                  ),
                  _actions(),
                ],
              ),
            );
          },
        ),
      ),
    );
  }
}

class _PlanYearGrid extends StatefulWidget {
  const _PlanYearGrid({
    super.key,
    required this.firstYear,
    required this.lastYear,
    required this.selectedYear,
    required this.builder,
  });

  final int firstYear;
  final int lastYear;
  final int selectedYear;
  final Widget Function(int year) builder;

  @override
  State<_PlanYearGrid> createState() {
    return _PlanYearGridState();
  }
}

class _PlanYearGridState extends State<_PlanYearGrid> {
  late final ScrollController _controller;

  static const double _rowHeight = 52;

  @override
  void initState() {
    super.initState();

    final index = widget.selectedYear - widget.firstYear;

    final row = index ~/ 3;

    final initial = math.max(
      0.0,
      (row - 2) * _rowHeight,
    );

    _controller = ScrollController(
      initialScrollOffset: initial,
      keepScrollOffset: false,
    );
  }

  @override
  void dispose() {
    _controller.dispose();

    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return Scrollbar(
      controller: _controller,
      thumbVisibility: true,
      child: GridView.builder(
        controller: _controller,
        padding: EdgeInsets.zero,
        itemCount: widget.lastYear - widget.firstYear + 1,
        gridDelegate:
            const SliverGridDelegateWithFixedCrossAxisCount(
          crossAxisCount: 3,
          mainAxisExtent: _rowHeight,
        ),
        itemBuilder: (context, index) {
          return widget.builder(
            widget.firstYear + index,
          );
        },
      ),
    );
  }
}
