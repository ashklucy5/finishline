import 'package:finishline/core/diagnostics/app_performance.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  group('Frame performance measurements', () {
    test('reports a bounded window of frame samples', () {
      final window = FramePerformanceWindow(capacity: 4, refreshRate: 60);

      FramePerformanceSummary? summary;

      for (var index = 0; index < 4; index++) {
        summary = window.add(
          build: const Duration(milliseconds: 5),
          raster: Duration(milliseconds: index == 3 ? 25 : 6),
          totalSpan: const Duration(milliseconds: 30),
        );
      }

      expect(summary, isNotNull);
      expect(summary!.frames, 4);
      expect(summary.budgetUs, 16667);
      expect(summary.buildP95Us, 5000);
      expect(summary.rasterP95Us, 25000);
      expect(summary.overBudget, 1);
      expect(summary.overBudgetPercent, 25);
      expect(window.length, 0);
    });

    test('uses the actual refresh rate', () {
      final window = FramePerformanceWindow(capacity: 2, refreshRate: 120);

      expect(window.budgetUs, 8333);

      expect(
        window.add(
          build: const Duration(milliseconds: 10),
          raster: const Duration(milliseconds: 4),
          totalSpan: const Duration(milliseconds: 14),
        ),
        isNull,
      );

      final summary = window.add(
        build: const Duration(milliseconds: 3),
        raster: const Duration(milliseconds: 4),
        totalSpan: const Duration(milliseconds: 7),
      );

      expect(summary!.overBudget, 1);
    });

    test('resets samples when refresh rate changes', () {
      final window = FramePerformanceWindow();

      window.add(
        build: const Duration(milliseconds: 5),
        raster: const Duration(milliseconds: 5),
        totalSpan: const Duration(milliseconds: 10),
      );

      expect(window.length, 1);

      window.updateRefreshRate(120);

      expect(window.length, 0);
      expect(window.budgetUs, 8333);
    });

    test('uses a safe fallback for invalid refresh rates', () {
      final window = FramePerformanceWindow(refreshRate: double.nan);

      expect(window.budgetUs, 16667);
    });
  });
}
