import 'dart:async';
import 'dart:ui' as ui;

import 'package:flutter/widgets.dart';

import '../tokens/motion.dart';

/// Reports only transitions of this view's bottom IME inset.
/// Consumers are notified at the start and end,
/// not on every inset frame.
class KeyboardMotionHost extends StatefulWidget {
  const KeyboardMotionHost({super.key, required this.child});

  final Widget child;

  static bool isMovingOf(BuildContext context) {
    return context
            .dependOnInheritedWidgetOfExactType<_KeyboardMotionScope>()
            ?.notifier
            ?.value ??
        false;
  }

  @override
  State<KeyboardMotionHost> createState() => _KeyboardMotionHostState();
}

class _KeyboardMotionHostState extends State<KeyboardMotionHost>
    with WidgetsBindingObserver {
  final _moving = ValueNotifier<bool>(false);

  ui.FlutterView? _view;

  double _lastBottom = 0;

  Timer? _settle;

  @override
  void initState() {
    super.initState();

    WidgetsBinding.instance.addObserver(this);
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();

    final view = View.of(context);

    if (!identical(_view, view)) {
      _settle?.cancel();

      _view = view;
      _lastBottom = view.viewInsets.bottom;

      if (_moving.value) {
        _scheduleSettle();
      }
    }
  }

  void _scheduleSettle() {
    _settle?.cancel();

    _settle = Timer(AppMotion.keyboardSettle, () {
      if (mounted) {
        _moving.value = false;
      }
    });
  }

  @override
  void didChangeMetrics() {
    final bottom = _view?.viewInsets.bottom;

    if (!mounted || bottom == null || bottom == _lastBottom) {
      return;
    }

    _lastBottom = bottom;

    _moving.value = true;

    _scheduleSettle();
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);

    _settle?.cancel();
    _moving.dispose();

    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return _KeyboardMotionScope(notifier: _moving, child: widget.child);
  }
}

class _KeyboardMotionScope extends InheritedNotifier<ValueNotifier<bool>> {
  const _KeyboardMotionScope({required super.notifier, required super.child});
}
