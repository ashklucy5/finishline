import 'package:flutter/widgets.dart';

/// Suspends visual tickers while the application is not visible.
///
/// Native execution, persistence, and focus-session accounting
/// retain their independent lifecycle policies.
class RenderActivityHost extends StatefulWidget {
  const RenderActivityHost({super.key, required this.child});

  final Widget child;

  @override
  State<RenderActivityHost> createState() => _RenderActivityHostState();
}

class _RenderActivityHostState extends State<RenderActivityHost>
    with WidgetsBindingObserver {
  late bool _foreground;

  bool _isForeground(AppLifecycleState? state) {
    return state == null || state == AppLifecycleState.resumed;
  }

  @override
  void initState() {
    super.initState();

    _foreground = _isForeground(WidgetsBinding.instance.lifecycleState);

    WidgetsBinding.instance.addObserver(this);
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    final foreground = _isForeground(state);

    if (!mounted || foreground == _foreground) {
      return;
    }

    setState(() {
      _foreground = foreground;
    });
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);

    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return TickerMode(enabled: _foreground, child: widget.child);
  }
}
