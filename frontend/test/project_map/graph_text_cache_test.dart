import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/design_system/tokens/graph.dart';
import 'package:finishline/design_system/tokens/typography.dart';
import 'package:finishline/features/project_map/presentation/graph_text_cache.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

GraphTextSpec _spec(
  String text, {
  Color color = Colors.white,
  TextScaler scaler = TextScaler.noScaling,
}) {
  return (
    text: text,
    style: AppTypography.caption.copyWith(color: color),
    scaler: scaler,
    alignment: TextAlign.center,
    maxLines: 2,
    ellipsis: '…',
    maxWidth: GraphMetrics.labelWidth,
  );
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  group('Graph text cache', () {
    test('reuses identical text layouts', () {
      final cache = GraphTextCache();

      addTearDown(cache.dispose);

      final first = cache.obtain(_spec('Prepare registration'));

      final second = cache.obtain(_spec('Prepare registration'));

      expect(identical(first, second), isTrue);
      expect(cache.length, 1);
    });

    test('retains separate layouts for different text colors', () {
      final cache = GraphTextCache();

      addTearDown(cache.dispose);

      final darkColor = AppPalettes.champagneDark.text;
      final lightColor = AppPalettes.champagneLight.text;

      expect(darkColor, isNot(lightColor));

      final dark = cache.obtain(_spec('Task', color: darkColor));

      final light = cache.obtain(_spec('Task', color: lightColor));

      expect(identical(dark, light), isFalse);
      expect(cache.length, 2);
    });

    test('reuses equivalent text styles across theme families', () {
      final cache = GraphTextCache();

      addTearDown(cache.dispose);

      final goldColor = AppPalettes.champagneDark.text;
      final coralColor = AppPalettes.coralDark.text;

      final gold = cache.obtain(_spec('Task', color: goldColor));

      final coral = cache.obtain(_spec('Task', color: coralColor));

      expect(identical(gold, coral), goldColor == coralColor);

      expect(cache.length, goldColor == coralColor ? 1 : 2);
    });

    test('respects accessibility text scaling', () {
      final cache = GraphTextCache();

      addTearDown(cache.dispose);

      final standard = cache.obtain(_spec('Task'));

      final enlarged = cache.obtain(
        _spec('Task', scaler: TextScaler.linear(2)),
      );

      expect(enlarged.height, greaterThan(standard.height));
      expect(cache.length, 2);
    });

    test('evicts least-recently-used layouts', () {
      final cache = GraphTextCache(capacity: 2);

      addTearDown(cache.dispose);

      final first = cache.obtain(_spec('First'));
      final second = cache.obtain(_spec('Second'));

      cache.obtain(_spec('First'));
      cache.obtain(_spec('Third'));

      expect(cache.length, 2);

      expect(identical(first, cache.obtain(_spec('First'))), isTrue);

      expect(identical(second, cache.obtain(_spec('Second'))), isFalse);

      expect(cache.length, 2);
    });

    test('releases all retained entries', () {
      final cache = GraphTextCache();

      cache.obtain(_spec('Task A'));
      cache.obtain(_spec('Task B'));

      cache.clear();

      expect(cache.length, 0);

      cache.dispose();

      expect(() => cache.obtain(_spec('Task C')), throwsStateError);
    });
  });
}
