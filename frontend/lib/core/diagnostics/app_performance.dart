import 'package:flutter/foundation.dart';

abstract final class AppPerformance {
  static const bool enabled =
      !kReleaseMode &&
      bool.fromEnvironment('FINISHLINE_PROFILE_METRICS', defaultValue: false);

  static Future<T> measure<T>(
    String operation,
    Future<T> Function() callback,
  ) async {
    if (!enabled) {
      return callback();
    }

    final stopwatch = Stopwatch()..start();

    var succeeded = false;

    try {
      final result = await callback();

      succeeded = true;

      return result;
    } finally {
      stopwatch.stop();

      report(
        'event=$operation '
        'elapsed_us=${stopwatch.elapsedMicroseconds} '
        'success=$succeeded',
      );
    }
  }

  static void report(String message) {
    if (!enabled) {
      return;
    }

    debugPrint('[FINISHLINE_PERF] $message');
  }
}

@immutable
class FramePerformanceSummary {
  const FramePerformanceSummary({
    required this.frames,
    required this.refreshRate,
    required this.budgetUs,
    required this.buildP95Us,
    required this.rasterP95Us,
    required this.spanP95Us,
    required this.overBudget,
  });

  final int frames;
  final double refreshRate;
  final int budgetUs;

  final int buildP95Us;
  final int rasterP95Us;
  final int spanP95Us;

  final int overBudget;

  double get overBudgetPercent => frames == 0 ? 0 : overBudget * 100 / frames;
}

/// Bounded frame-sample window.
///
/// A frame is classified as over budget when either its build
/// or raster duration exceeds the display's frame interval.
/// This is a performance indicator, not an OS dropped-frame count.
class FramePerformanceWindow {
  FramePerformanceWindow({this.capacity = 120, double refreshRate = 60})
    : assert(capacity > 0),
      _refreshRate = _validRefreshRate(refreshRate);

  final int capacity;

  double _refreshRate;

  final List<int> _build = [];
  final List<int> _raster = [];
  final List<int> _span = [];

  int _overBudget = 0;

  int get length => _build.length;

  int get budgetUs => (Duration.microsecondsPerSecond / _refreshRate).round();

  static double _validRefreshRate(double value) {
    return value.isFinite && value > 0 ? value : 60;
  }

  void updateRefreshRate(double value) {
    final next = _validRefreshRate(value);

    if (next == _refreshRate) {
      return;
    }

    clear();

    _refreshRate = next;
  }

  FramePerformanceSummary? add({
    required Duration build,
    required Duration raster,
    required Duration totalSpan,
  }) {
    if (build.isNegative || raster.isNegative || totalSpan.isNegative) {
      return null;
    }

    final buildUs = build.inMicroseconds;
    final rasterUs = raster.inMicroseconds;

    _build.add(buildUs);
    _raster.add(rasterUs);
    _span.add(totalSpan.inMicroseconds);

    if (buildUs > budgetUs || rasterUs > budgetUs) {
      _overBudget++;
    }

    if (length < capacity) {
      return null;
    }

    final summary = FramePerformanceSummary(
      frames: length,
      refreshRate: _refreshRate,
      budgetUs: budgetUs,
      buildP95Us: _percentile95(_build),
      rasterP95Us: _percentile95(_raster),
      spanP95Us: _percentile95(_span),
      overBudget: _overBudget,
    );

    clear();

    return summary;
  }

  static int _percentile95(List<int> values) {
    if (values.isEmpty) {
      return 0;
    }

    final sorted = List<int>.of(values)..sort();

    final index = (sorted.length * 0.95).ceil() - 1;

    return sorted[index];
  }

  void clear() {
    _build.clear();
    _raster.clear();
    _span.clear();

    _overBudget = 0;
  }
}
