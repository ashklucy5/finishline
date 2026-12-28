import 'dart:ui' as ui;

import 'package:flutter/widgets.dart';

import 'app_performance.dart';

class FramePerformanceHost extends StatefulWidget {
  const FramePerformanceHost({super.key, required this.child});

  final Widget child;

  @override
  State<FramePerformanceHost> createState() => _FramePerformanceHostState();
}

class _FramePerformanceHostState extends State<FramePerformanceHost>
    with WidgetsBindingObserver {
  final FramePerformanceWindow _window = FramePerformanceWindow();

  bool _foreground = true;

  @override
  void initState() {
    super.initState();

    if (!AppPerformance.enabled) {
      return;
    }

    final stopwatch = Stopwatch()..start();

    final state = WidgetsBinding.instance.lifecycleState;

    _foreground = state == null || state == AppLifecycleState.resumed;

    WidgetsBinding.instance.addObserver(this);

    WidgetsBinding.instance.addTimingsCallback(_onTimings);

    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted) {
        return;
      }

      stopwatch.stop();

      AppPerformance.report(
        'event=first_host_frame '
        'elapsed_us=${stopwatch.elapsedMicroseconds}',
      );
    });
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();

    if (AppPerformance.enabled) {
      _window.updateRefreshRate(View.of(context).display.refreshRate);
    }
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    _foreground = state == AppLifecycleState.resumed;

    if (!_foreground) {
      _window.clear();
    }
  }

  void _onTimings(List<ui.FrameTiming> timings) {
    if (!_foreground || !mounted) {
      return;
    }

    for (final timing in timings) {
      final summary = _window.add(
        build: timing.buildDuration,
        raster: timing.rasterDuration,
        totalSpan: timing.totalSpan,
      );

      if (summary == null) {
        continue;
      }

      AppPerformance.report(
        'event=frame_window '
        'frames=${summary.frames} '
        'refresh_hz=${summary.refreshRate} '
        'budget_us=${summary.budgetUs} '
        'build_p95_us=${summary.buildP95Us} '
        'raster_p95_us=${summary.rasterP95Us} '
        'span_p95_us=${summary.spanP95Us} '
        'over_budget=${summary.overBudget} '
        'over_budget_pct='
        '${summary.overBudgetPercent.toStringAsFixed(2)}',
      );
    }
  }

  @override
  void dispose() {
    if (AppPerformance.enabled) {
      WidgetsBinding.instance.removeTimingsCallback(_onTimings);

      WidgetsBinding.instance.removeObserver(this);
    }

    _window.clear();

    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return widget.child;
  }
}
