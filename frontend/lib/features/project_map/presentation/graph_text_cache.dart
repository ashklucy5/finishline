import 'dart:collection';

import 'package:flutter/material.dart';

typedef GraphTextSpec = ({
  String text,
  TextStyle style,
  TextScaler scaler,
  TextAlign alignment,
  int? maxLines,
  String? ellipsis,
  double maxWidth,
});

/// Owns a bounded collection of laid-out graph text painters.
///
/// Entries are evicted in least-recently-used order.
/// Every evicted painter releases its native text resources.
class GraphTextCache {
  GraphTextCache({this.capacity = 512}) {
    if (capacity < 1) {
      throw ArgumentError.value(
        capacity,
        'capacity',
        'Cache capacity must be positive.',
      );
    }
  }

  final int capacity;

  final LinkedHashMap<GraphTextSpec, TextPainter> _entries =
      LinkedHashMap<GraphTextSpec, TextPainter>();

  bool _disposed = false;

  int get length => _entries.length;

  static TextPainter createPainter(GraphTextSpec spec) {
    return TextPainter(
      text: TextSpan(text: spec.text, style: spec.style),
      textDirection: TextDirection.ltr,
      textAlign: spec.alignment,
      textScaler: spec.scaler,
      maxLines: spec.maxLines,
      ellipsis: spec.ellipsis,
    )..layout(maxWidth: spec.maxWidth);
  }

  TextPainter obtain(GraphTextSpec spec) {
    if (_disposed) {
      throw StateError('Graph text cache has been disposed.');
    }

    final existing = _entries.remove(spec);

    if (existing != null) {
      _entries[spec] = existing;

      return existing;
    }

    final painter = createPainter(spec);

    _entries[spec] = painter;

    while (_entries.length > capacity) {
      final oldest = _entries.keys.first;

      _entries.remove(oldest)?.dispose();
    }

    return painter;
  }

  void clear() {
    for (final painter in _entries.values) {
      painter.dispose();
    }

    _entries.clear();
  }

  void dispose() {
    if (_disposed) {
      return;
    }

    clear();

    _disposed = true;
  }
}
