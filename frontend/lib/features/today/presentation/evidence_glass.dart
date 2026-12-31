import 'dart:ui' as ui;

import 'package:flutter/material.dart';

import '../../../design_system/motion/keyboard_motion.dart';
import '../../../design_system/motion/motion_policy.dart';
import '../../../design_system/surfaces/electric_border.dart';
import '../../../design_system/surfaces/glass_surface.dart';
import '../../../design_system/theme/appearance.dart';
import '../../../design_system/tokens/colors.dart';
import '../../../design_system/tokens/geometry.dart';
import '../../../design_system/tokens/glass.dart';
import '../../../design_system/tokens/motion.dart';
import '../../../design_system/tokens/overview_tokens.dart';

abstract final class EvidenceGlassOverlay {
  static Future<void> show({
    required BuildContext context,
    required Widget child,
  }) async {
    final window = WindowClass.resolve(MediaQuery.sizeOf(context).width);

    final policy = MotionPolicy.of(context);

    final scheme = Theme.of(context).colorScheme;

    final barrier = scheme.scrim.withValues(alpha: AppGlass.scrimOpacity);

    if (window.supportsInspector) {
      await showGeneralDialog<void>(
        context: context,
        barrierDismissible: true,
        barrierLabel: MaterialLocalizations.of(
          context,
        ).modalBarrierDismissLabel,
        barrierColor: barrier,
        transitionDuration: policy.duration(AppMotion.overlay),
        pageBuilder: (context, _, _) {
          final gap = OverviewGeometry.gap(context);

          return SafeArea(
            child: Dialog(
              backgroundColor: Colors.transparent,
              surfaceTintColor: Colors.transparent,
              shadowColor: Colors.transparent,
              elevation: 0,
              insetAnimationDuration: Duration.zero,
              insetPadding: EdgeInsets.all(gap),
              constraints: const BoxConstraints(maxWidth: AppSize.dialogWidth),
              child: EvidenceFrostedSurface(
                key: const ValueKey('evidence-frosted-dialog'),
                child: child,
              ),
            ),
          );
        },
        transitionBuilder: (context, animation, secondaryAnimation, content) {
          if (!policy.transitions) {
            return content;
          }

          return FadeTransition(opacity: animation, child: content);
        },
      );

      return;
    }

    await showModalBottomSheet<void>(
      context: context,
      isScrollControlled: true,
      useSafeArea: true,
      isDismissible: true,
      enableDrag: true,
      backgroundColor: Colors.transparent,
      barrierColor: barrier,
      elevation: 0,
      sheetAnimationStyle: AnimationStyle(
        duration: policy.duration(AppMotion.overlay),
        reverseDuration: policy.duration(AppMotion.control),
      ),
      builder: (context) {
        return Padding(
          padding: EdgeInsets.only(
            bottom: MediaQuery.viewInsetsOf(context).bottom,
          ),
          child: EvidenceFrostedSurface(
            key: const ValueKey('evidence-frosted-sheet'),
            sheet: true,
            child: child,
          ),
        );
      },
    );
  }
}

class EvidenceFrostedSurface extends StatelessWidget {
  const EvidenceFrostedSurface({
    super.key,
    required this.child,
    this.sheet = false,
  });

  final Widget child;

  final bool sheet;

  @override
  Widget build(BuildContext context) {
    final colors = AppColors.of(context);

    final settings = AppearanceScope.settingsOf(context);

    final dark = Theme.of(context).brightness == Brightness.dark;

    final reduced = settings.reduceTransparency;

    final keyboardMoving = KeyboardMotionHost.isMovingOf(context);

    final gap = OverviewGeometry.gap(context);

    final padding = OverviewGeometry.panelPadding(context);

    final radius = sheet
        ? const BorderRadius.vertical(top: Radius.circular(AppRadius.frame))
        : AppRadius.frameBorder;

    final opacity = dark
        ? 1.0 - AppGlass.reflectionOpacity
        : 1.0 - AppGlass.buttonHighlightMix;

    final sigma = AppGlass.overlayBlur + AppGlass.softBlur;

    final base = colors.panel;

    final reflection = colors.highlight;

    final edge = dark ? colors.highlight : colors.blocked;

    final shadow = Theme.of(context).colorScheme.shadow;

    final surface = DecoratedBox(
      decoration: BoxDecoration(
        color: reduced ? base : base.withValues(alpha: opacity),
        borderRadius: radius,
        gradient: reduced
            ? null
            : LinearGradient(
                begin: Alignment.topLeft,
                end: Alignment.bottomRight,
                colors: [
                  reflection.withValues(
                    alpha: dark
                        ? AppGlass.focusTintOpacity
                        : AppGlass.strongRimOpacity,
                  ),
                  reflection.withValues(alpha: AppGlass.ambientStrength),
                  colors.tint.withValues(alpha: AppGlass.lightAmbientStrength),
                  reflection.withValues(alpha: AppGlass.controlOpacity),
                ],
              ),
      ),
      child: Material(
        type: MaterialType.transparency,
        child: SafeArea(
          top: false,
          bottom: sheet,
          left: false,
          right: false,
          child: SingleChildScrollView(
            key: const ValueKey('evidence-inspector-scroll'),
            keyboardDismissBehavior: ScrollViewKeyboardDismissBehavior.onDrag,
            padding: EdgeInsets.fromLTRB(
              padding.left,
              padding.top + gap / 2,
              padding.right,
              padding.bottom + gap / 2,
            ),
            child: child,
          ),
        ),
      ),
    );

    return DecoratedBox(
      decoration: BoxDecoration(
        borderRadius: radius,
        boxShadow: reduced
            ? null
            : [
                BoxShadow(
                  color: shadow.withValues(
                    alpha: dark
                        ? AppGlass.darkShadowAlpha
                        : AppGlass.shadowAlpha,
                  ),
                  blurRadius: AppGlass.shadowBlur + AppGlass.softBlur,
                  offset: const Offset(0, AppGlass.shadowDrop),
                ),
              ],
      ),
      child: ClipRRect(
        borderRadius: radius,
        child: BackdropFilter(
          key: const ValueKey('evidence-frosted-blur'),
          enabled: !reduced && !keyboardMoving,
          filter: ui.ImageFilter.blur(sigmaX: sigma, sigmaY: sigma),
          child: CustomPaint(
            foregroundPainter: _EvidenceGlassRim(
              radius: radius,
              edge: edge,
              reflection: reflection,
              tint: colors.tint,
              reduced: reduced,
            ),
            child: surface,
          ),
        ),
      ),
    );
  }
}

class _EvidenceGlassRim extends CustomPainter {
  const _EvidenceGlassRim({
    required this.radius,
    required this.edge,
    required this.reflection,
    required this.tint,
    required this.reduced,
  });

  final BorderRadius radius;

  final Color edge;

  final Color reflection;

  final Color tint;

  final bool reduced;

  @override
  void paint(Canvas canvas, Size size) {
    if (size.isEmpty) {
      return;
    }

    final bounds = Offset.zero & size;

    final outline = radius.toRRect(bounds).deflate(AppStroke.hairline / 2);

    final paint = Paint()
      ..isAntiAlias = true
      ..style = PaintingStyle.stroke
      ..strokeWidth = AppStroke.hairline;

    if (reduced) {
      paint.color = edge.withValues(alpha: AppGlass.strongRimOpacity);
    } else {
      paint.shader = LinearGradient(
        begin: Alignment.topLeft,
        end: Alignment.bottomRight,
        colors: [
          reflection.withValues(alpha: AppGlass.reflectionOpacity),
          edge.withValues(alpha: AppGlass.rimOpacity),
          tint.withValues(alpha: AppGlass.controlOpacity),
          edge.withValues(alpha: AppGlass.strongRimOpacity),
        ],
      ).createShader(bounds);
    }

    canvas.drawRRect(outline, paint);

    if (reduced) {
      return;
    }

    final inner = outline.deflate(AppGlass.edgeInset);

    if (inner.width <= 0 || inner.height <= 0) {
      return;
    }

    final innerPaint = Paint()
      ..isAntiAlias = true
      ..style = PaintingStyle.stroke
      ..strokeWidth = AppStroke.hairline
      ..shader = LinearGradient(
        begin: Alignment.topCenter,
        end: Alignment.bottomCenter,
        colors: [
          reflection.withValues(alpha: AppGlass.controlOpacity),
          reflection.withValues(alpha: 0),
          reflection.withValues(alpha: AppGlass.lightAmbientStrength),
        ],
      ).createShader(bounds);

    canvas.drawRRect(inner, innerPaint);
  }

  @override
  bool shouldRepaint(covariant _EvidenceGlassRim oldDelegate) {
    return radius != oldDelegate.radius ||
        edge != oldDelegate.edge ||
        reflection != oldDelegate.reflection ||
        tint != oldDelegate.tint ||
        reduced != oldDelegate.reduced;
  }
}

class EvidenceGlassFilter extends StatelessWidget {
  const EvidenceGlassFilter({
    super.key,
    required this.label,
    required this.color,
    required this.selected,
    required this.onPressed,
  });

  final String label;

  final Color color;

  final bool selected;

  final VoidCallback onPressed;

  @override
  Widget build(BuildContext context) {
    final gap = OverviewGeometry.gap(context);

    final radius = BorderRadius.circular(
      OverviewGeometry.buttonRadius(context),
    );

    final scheme = Theme.of(context).colorScheme;

    final settings = AppearanceScope.settingsOf(context);

    final reduced = settings.reduceTransparency;

    final selectedFill = Color.alphaBlend(
      color.withValues(alpha: AppGlass.focusTintOpacity),
      scheme.surface,
    );

    final fill = selected
        ? reduced
              ? selectedFill
              : color.withValues(alpha: AppGlass.focusTintOpacity)
        : reduced
        ? scheme.surface
        : scheme.surface.withValues(alpha: AppGlass.controlOpacity);

    return Semantics(
      button: true,
      selected: selected,
      child: ElectricBorder(
        color: color,
        borderRadius: radius,
        child: Material(
          color: fill,
          elevation: 0,
          clipBehavior: Clip.antiAlias,
          shape: RoundedRectangleBorder(
            borderRadius: radius,
            side: BorderSide(
              width: AppStroke.hairline,
              color: selected
                  ? color.withValues(alpha: AppGlass.strongRimOpacity)
                  : scheme.outlineVariant,
            ),
          ),
          child: InkWell(
            onTap: onPressed,
            borderRadius: radius,
            hoverColor: color.withValues(alpha: AppGlass.controlOpacity),
            focusColor: color.withValues(alpha: AppGlass.focusTintOpacity),
            highlightColor: color.withValues(
              alpha: AppGlass.selectedTintOpacity,
            ),
            child: ConstrainedBox(
              constraints: const BoxConstraints(
                minHeight: AppSize.minimumTouchTarget,
              ),
              child: Padding(
                padding: EdgeInsets.symmetric(
                  horizontal: gap,
                  vertical: gap / 2,
                ),
                child: Row(
                  mainAxisSize: MainAxisSize.min,
                  mainAxisAlignment: MainAxisAlignment.center,
                  children: [
                    if (selected) ...[
                      Icon(
                        Icons.check_rounded,
                        size: OverviewGeometry.projectIcon(context),
                        color: color,
                      ),
                      SizedBox(width: gap / 2),
                    ],
                    Flexible(
                      child: Text(
                        label,
                        textAlign: TextAlign.center,
                        softWrap: true,
                        style: OverviewTypography.body(context).copyWith(
                          fontWeight: selected
                              ? FontWeight.w600
                              : FontWeight.w500,
                        ),
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}

class EvidenceGlassDisclosure extends StatefulWidget {
  const EvidenceGlassDisclosure({
    super.key,
    required this.id,
    required this.title,
    required this.icon,
    required this.color,
    required this.content,
    this.subtitle,
  });

  final String id;

  final String title;

  final IconData icon;

  final Color color;

  final String? subtitle;

  final WidgetBuilder content;

  @override
  State<EvidenceGlassDisclosure> createState() =>
      _EvidenceGlassDisclosureState();
}

class _EvidenceGlassDisclosureState extends State<EvidenceGlassDisclosure> {
  bool _expanded = false;

  bool _restored = false;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();

    if (_restored) {
      return;
    }

    final saved = PageStorage.maybeOf(
      context,
    )?.readState(context, identifier: widget.id);

    _expanded = saved is bool && saved;

    _restored = true;
  }

  void _toggle() {
    setState(() {
      _expanded = !_expanded;
    });

    PageStorage.maybeOf(
      context,
    )?.writeState(context, _expanded, identifier: widget.id);
  }

  @override
  Widget build(BuildContext context) {
    final gap = OverviewGeometry.gap(context);

    final radius = BorderRadius.circular(
      OverviewGeometry.buttonRadius(context),
    );

    final policy = MotionPolicy.of(context);

    final scheme = Theme.of(context).colorScheme;

    final duration = policy.duration(AppMotion.control);

    return GlassSurface(
      padding: EdgeInsets.all(gap / 2),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Semantics(
            button: true,
            expanded: _expanded,
            child: ElectricBorder(
              key: PageStorageKey<String>(widget.id),
              color: widget.color,
              borderRadius: radius,
              child: Material(
                color: Colors.transparent,
                borderRadius: radius,
                clipBehavior: Clip.antiAlias,
                child: InkWell(
                  onTap: _toggle,
                  borderRadius: radius,
                  hoverColor: widget.color.withValues(
                    alpha: AppGlass.controlOpacity,
                  ),
                  focusColor: widget.color.withValues(
                    alpha: AppGlass.focusTintOpacity,
                  ),
                  highlightColor: widget.color.withValues(
                    alpha: AppGlass.selectedTintOpacity,
                  ),
                  child: ConstrainedBox(
                    constraints: const BoxConstraints(
                      minHeight: AppSize.minimumTouchTarget,
                    ),
                    child: Padding(
                      padding: EdgeInsets.symmetric(
                        horizontal: gap,
                        vertical: gap,
                      ),
                      child: Row(
                        children: [
                          Icon(
                            widget.icon,
                            color: widget.color,
                            size: OverviewGeometry.projectIcon(context),
                          ),
                          SizedBox(width: gap),
                          Expanded(
                            child: Column(
                              mainAxisSize: MainAxisSize.min,
                              crossAxisAlignment: CrossAxisAlignment.start,
                              children: [
                                Text(
                                  widget.title,
                                  softWrap: true,
                                  style: OverviewTypography.body(
                                    context,
                                  ).copyWith(fontWeight: FontWeight.w600),
                                ),
                                if (widget.subtitle case final subtitle?) ...[
                                  SizedBox(height: gap / 4),
                                  Text(
                                    subtitle,
                                    softWrap: true,
                                    style: OverviewTypography.caption(
                                      context,
                                    ).copyWith(color: scheme.onSurfaceVariant),
                                  ),
                                ],
                              ],
                            ),
                          ),
                          SizedBox(width: gap),
                          AnimatedRotation(
                            turns: _expanded ? 0.5 : 0,
                            duration: duration,
                            curve: Curves.easeOutCubic,
                            child: Icon(
                              Icons.keyboard_arrow_down_rounded,
                              color: scheme.onSurfaceVariant,
                              size: OverviewGeometry.projectIcon(context),
                            ),
                          ),
                        ],
                      ),
                    ),
                  ),
                ),
              ),
            ),
          ),
          if (duration == Duration.zero || !policy.transitions)
            if (_expanded)
              Padding(
                padding: EdgeInsets.fromLTRB(gap, gap / 2, gap, gap),
                child: Builder(builder: widget.content),
              )
            else
              const SizedBox.shrink()
          else
            AnimatedSwitcher(
              duration: duration,
              reverseDuration: duration,
              switchInCurve: Curves.easeOutCubic,
              switchOutCurve: Curves.easeInCubic,
              transitionBuilder: (child, animation) {
                return SizeTransition(
                  sizeFactor: animation,
                  axisAlignment: -1,
                  child: FadeTransition(opacity: animation, child: child),
                );
              },
              child: _expanded
                  ? Padding(
                      key: ValueKey<String>('expanded-${widget.id}'),
                      padding: EdgeInsets.fromLTRB(gap, gap / 2, gap, gap),
                      child: Builder(builder: widget.content),
                    )
                  : SizedBox.shrink(
                      key: ValueKey<String>('collapsed-${widget.id}'),
                    ),
            ),
        ],
      ),
    );
  }
}
