import 'package:flutter/material.dart';

/// Builds a destination on first visit and retains its state thereafter.
/// The viewport does not lay out retained offscreen pages
/// during ordinary keyboard resize.
class WorkspaceDeck extends StatefulWidget {
  const WorkspaceDeck({
    super.key,
    required this.index,
    required this.itemCount,
    required this.itemBuilder,
  }) : assert(index >= 0 && index < itemCount);

  final int index;

  final int itemCount;

  final IndexedWidgetBuilder itemBuilder;

  @override
  State<WorkspaceDeck> createState() => _WorkspaceDeckState();
}

class _WorkspaceDeckState extends State<WorkspaceDeck> {
  late final PageController _controller;

  @override
  void initState() {
    super.initState();

    _controller = PageController(initialPage: widget.index, keepPage: false);
  }

  @override
  void didUpdateWidget(covariant WorkspaceDeck oldWidget) {
    super.didUpdateWidget(oldWidget);

    if (oldWidget.index != widget.index && _controller.hasClients) {
      _controller.jumpToPage(widget.index);
    }
  }

  @override
  void dispose() {
    _controller.dispose();

    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return PageView.builder(
      controller: _controller,
      physics: const NeverScrollableScrollPhysics(),
      allowImplicitScrolling: false,
      itemCount: widget.itemCount,
      itemBuilder: (context, index) {
        return _RetainedDestination(
          key: ValueKey(index),
          active: index == widget.index,
          child: widget.itemBuilder(context, index),
        );
      },
    );
  }
}

class _RetainedDestination extends StatefulWidget {
  const _RetainedDestination({
    super.key,
    required this.active,
    required this.child,
  });

  final bool active;

  final Widget child;

  @override
  State<_RetainedDestination> createState() => _RetainedDestinationState();
}

class _RetainedDestinationState extends State<_RetainedDestination>
    with AutomaticKeepAliveClientMixin<_RetainedDestination> {
  @override
  bool get wantKeepAlive => true;

  @override
  Widget build(BuildContext context) {
    super.build(context);

    return TickerMode(
      enabled: widget.active,
      child: ExcludeFocus(excluding: !widget.active, child: widget.child),
    );
  }
}
