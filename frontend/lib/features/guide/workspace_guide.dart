import 'dart:async';
import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../../app/navigation/workspace_navigation.dart';
import '../../design_system/adaptive/adaptive_design.dart';
import '../../design_system/components/controls.dart';
import '../../design_system/localization/localization_extension.dart';
import '../../design_system/motion/motion_policy.dart';
import '../../design_system/tokens/colors.dart';
import '../../design_system/tokens/geometry.dart';
import '../../design_system/tokens/motion.dart';
import '../search/search_glass.dart';

const _pages = [
  WorkspaceDestination.today, WorkspaceDestination.map, WorkspaceDestination.tasks, WorkspaceDestination.plan,
  WorkspaceDestination.focus, WorkspaceDestination.search, WorkspaceDestination.settings,
];

final guideStoreProvider = Provider<GuideStore?>((ref) => null);

abstract interface class GuideStore {
  Future<String?> read();
  Future<void> write(String value);
}

class DeviceGuideStore implements GuideStore {
  DeviceGuideStore(this.device);
  final SharedPreferencesAsync device;
  static const _key = 'finishline.guide.v1';

  @override
  Future<String?> read() => device.getString(_key);

  @override
  Future<void> write(String value) => device.setString(_key, value);
}

String _heading(BuildContext context, WorkspaceDestination page) {
  final s = context.l10n;
  return switch (page) {
    WorkspaceDestination.today => s.guideToday,
    WorkspaceDestination.map => s.guideMap,
    WorkspaceDestination.tasks => s.guideTasks,
    WorkspaceDestination.plan => s.guidePlan,
    WorkspaceDestination.focus => s.guideFocus,
    WorkspaceDestination.search => s.guideSearch,
    WorkspaceDestination.settings => s.guideSettings,
  };
}

String _body(BuildContext context, WorkspaceDestination page) {
  final s = context.l10n;
  return switch (page) {
    WorkspaceDestination.today => s.guideTodayBody,
    WorkspaceDestination.map => s.guideMapBody,
    WorkspaceDestination.tasks => s.guideTasksBody,
    WorkspaceDestination.plan => s.guidePlanBody,
    WorkspaceDestination.focus => s.guideFocusBody,
    WorkspaceDestination.search => s.guideSearchBody,
    WorkspaceDestination.settings => s.guideSettingsBody,
  };
}

class WorkspaceGuide extends StatefulWidget {
  const WorkspaceGuide({
    super.key,
    required this.store,
    required this.ready,
    required this.selected,
    required this.onOpen,
    required this.child,
  });

  final GuideStore? store;
  final bool ready;
  final WorkspaceDestination selected;
  final ValueChanged<WorkspaceDestination> onOpen;
  final Widget child;

  @override
  State<WorkspaceGuide> createState() => _GuideState();
}

class _GuideScope extends InheritedWidget {
  const _GuideScope(this.state, this.version, {required super.child});
  final _GuideState state;
  final int version;

  @override
  bool updateShouldNotify(_GuideScope old) => old.version != version;

  static _GuideState? of(BuildContext context) =>
      context.dependOnInheritedWidgetOfExactType<_GuideScope>()?.state;
}

class _GuideState extends State<WorkspaceGuide> {
  bool get ready => widget.ready;
  WorkspaceDestination get selected => widget.selected;
  bool loaded = false;
  bool fresh = true;
  bool hints = false;
  bool failed = false;
  bool showing = false;
  int? step;
  int version = 0;
  final hidden = <String>{};
  Future<void> pending = Future<void>.value();

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  @override
  void didUpdateWidget(WorkspaceGuide oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.selected != widget.selected ||
        oldWidget.ready != widget.ready) {
      version++;
    }
  }

  Future<void> _load() async {
    final store = widget.store;
    if (store == null) return;
    try {
      final raw = await store.read().timeout(const Duration(seconds: 3));
      if (!mounted) return;
      if (raw != null) {
        final map = jsonDecode(raw) as Map<String, dynamic>;
        final index = _pages.indexWhere((p) => p.name == map['page']);
        final dismissed = map['hidden'];
        if (dismissed is List) hidden.addAll(dismissed.whereType<String>());
        fresh = false;
        hints = map['hints'] == true;
        step = index < 0 ? null : index;
      }
    } catch (_) {
      if (!mounted) return;
      failed = true;
      fresh = false;
    }
    setState(() {
      loaded = true;
      version++;
    });
  }

  void change(VoidCallback update) {
    if (!mounted) return;
    setState(() {
      update();
      fresh = false;
      version++;
    });
    final store = widget.store;
    if (store == null) return;
    final data = jsonEncode({
      'page': step == null ? null : _pages[step!].name,
      'hints': hints,
      'hidden': hidden.toList(),
    });
    pending = pending.then((_) async {
      try {
        await store.write(data);
        if (mounted && failed) {
          setState(() {
            failed = false;
            version++;
          });
        }
      } catch (_) {
        if (mounted) {
          setState(() {
            failed = true;
            version++;
          });
        }
      }
    });
  }

  Future<void> show({int? start, WorkspaceDestination? tip}) async {
    if (!mounted || showing || !loaded) return;
    showing = true;
    var index = start ?? step ?? 0;
    if (tip == null) {
      change(() {
        if (fresh) hints = true;
        step = index;
      });
    }
    try {
      final result = await showGeneralDialog<WorkspaceDestination>(
        context: context,
        barrierDismissible: true,
        barrierLabel: MaterialLocalizations.of(context).modalBarrierDismissLabel,
        barrierColor: Theme.of(context).colorScheme.scrim.withValues(alpha: .42),
        transitionDuration: MotionPolicy.of(context).duration(AppMotion.overlay),
        pageBuilder: (_, _, _) => StatefulBuilder(
          builder: (dialog, rebuild) {
            final page = tip ?? _pages[index];
            void move(int next) {
              rebuild(() => index = next);
              change(() => step = next);
            }

            void close({bool skip = false}) {
              change(() {
                if (tip == null) {
                  step = null;
                  if (skip) hints = false;
                } else {
                  hidden.add(page.name);
                }
              });
              Navigator.of(dialog).pop();
            }

            return _GuideCard(
              page: page,
              index: tip == null ? index : null,
              onBack: () => move(index - 1),
              onNext: () => move(index + 1),
              onFinish: () => close(),
              onSkip: () => close(skip: true),
              onOpen: () {
                change(() {
                  hidden.add(page.name);
                  if (tip == null) {
                    step = index + 1 < _pages.length ? index + 1 : null;
                  }
                });
                Navigator.of(dialog).pop(page);
              },
            );
          },
        ),
      );
      if (mounted && widget.ready && result != null) {
        widget.onOpen(result);
      }
    } finally {
      showing = false;
    }
  }

  @override
  Widget build(BuildContext context) =>
      _GuideScope(this, version, child: widget.child);
}

class GuideBar extends StatelessWidget {
  const GuideBar({super.key});

  @override
  Widget build(BuildContext context) {
    final g = _GuideScope.of(context);
    if (g == null || !g.loaded || !g.ready) {
      return const SizedBox.shrink();
    }
    final page = g.selected;
    if (page == WorkspaceDestination.focus || AdaptiveDesign.of(context).shortViewport) {
      return const SizedBox.shrink();
    }
    final intro = page == WorkspaceDestination.today && (g.fresh || g.step != null);
    if (!intro && (!g.hints || g.hidden.contains(page.name))) {
      return const SizedBox.shrink();
    }
    final s = context.l10n;
    final d = AdaptiveDesign.of(context);
    final label = intro
        ? (g.fresh ? s.guideStart : s.guideResume)
        : _heading(context, page);
    return Padding(
      padding: EdgeInsets.symmetric(
        horizontal: d.spacing.md,
        vertical: d.spacing.xxs,
      ),
      child: Center(
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: AppSize.readingWidth),
          child: Row(
            children: [
              Expanded(
                child: AppButton(
                  key: const ValueKey('guide-bar'),
                  label: label,
                  icon: intro ? Icons.explore_outlined : Icons.lightbulb_outline,
                  onPressed: () => g.show(tip: intro ? null : page),
                ),
              ),
              SizedBox(width: d.spacing.xs),
              AppIconButton(
                key: const ValueKey('guide-dismiss'),
                icon: Icons.close,
                label: intro ? s.guideSkip : s.guideDismiss,
                onPressed: () => g.change(() {
                  if (intro) {
                    g.step = null;
                    g.hints = false;
                  } else {
                    g.hidden.add(page.name);
                  }
                }),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class GuideHelp extends StatelessWidget {
  const GuideHelp({super.key});

  @override
  Widget build(BuildContext context) {
    final g = _GuideScope.of(context);
    if (g == null || !g.loaded) return const SizedBox.shrink();
    final s = context.l10n;
    final d = AdaptiveDesign.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (g.step != null) ...[
          AppButton(label: s.guideResume, onPressed: () => g.show()),
          SizedBox(height: d.spacing.sm),
        ],
        AppButton(
          key: const ValueKey('guide-replay'),
          label: s.guideReplay,
          icon: Icons.replay,
          onPressed: () => g.show(start: 0),
        ),
        SwitchListTile(
          key: const ValueKey('guide-hints'),
          title: Text(s.guideHints),
          value: g.hints,
          onChanged: (value) => g.change(() => g.hints = value),
        ),
        if (g.hidden.isNotEmpty)
          AppButton(
            label: s.guideReset,
            variant: AppButtonVariant.secondary,
            onPressed: () => g.change(() {
              g.hints = true;
              g.hidden.clear();
            }),
          ),
        if (g.failed) Semantics(liveRegion: true, child: Text(s.guideStorage)),
        SizedBox(height: d.spacing.md),
      ],
    );
  }
}

class _GuideCard extends StatelessWidget {
  const _GuideCard({
    required this.page,
    required this.index,
    required this.onBack,
    required this.onNext,
    required this.onFinish,
    required this.onSkip,
    required this.onOpen,
  });

  final WorkspaceDestination page;
  final int? index;
  final VoidCallback onBack, onNext, onFinish, onSkip, onOpen;

  @override
  Widget build(BuildContext context) {
    final s = context.l10n;
    final d = AdaptiveDesign.of(context);
    final colors = AppColors.of(context);
    final theme = Theme.of(context);
    final text = theme.textTheme;
    final i = index;
    final label = page.label(context);
    final last = i == _pages.length - 1;
    final progress = i == null ? s.guideTitle : s.guideProgress(i + 1, _pages.length);
    return SafeArea(
      minimum: EdgeInsets.all(d.spacing.md),
      child: Center(
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: AppSize.dialogWidth),
          child: Material(
            type: MaterialType.transparency,
            child: SearchGlass(
              child: SingleChildScrollView(
                key: ValueKey('guide-${page.name}'),
                padding: EdgeInsets.all(d.spacing.lg),
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      children: [
                        Icon(page.selectedIcon, color: colors.accent,
                            size: d.icons.large),
                        SizedBox(width: d.spacing.sm),
                        Expanded(child: Text(label, style: text.titleSmall)),
                        AppIconButton(
                          label: s.close,
                          icon: Icons.close,
                          onPressed: () => Navigator.of(context).pop(),
                        ),
                      ],
                    ),
                    if (i == null) Text(progress, style: text.bodySmall),
                    if (i != null) ...[
                      LinearProgressIndicator(
                        value: (i + 1) / _pages.length,
                        color: colors.accent,
                        semanticsLabel: progress,
                        minHeight: d.geometry.progressHeight,
                      ),
                      SizedBox(height: d.spacing.xs),
                      Text(progress, style: text.bodySmall),
                    ],
                    SizedBox(height: d.spacing.md),
                    Semantics(
                      header: true,
                      liveRegion: true,
                      child: Text(_heading(context, page),
                          style: text.titleLarge?.copyWith(
                            fontSize: d.typography.sectionHeading,
                          )),
                    ),
                    SizedBox(height: d.spacing.xs),
                    Text(_body(context, page), style: text.bodyMedium?.copyWith(
                      fontSize: d.typography.body,
                    )),
                    if (page == WorkspaceDestination.search &&
                        theme.platform == TargetPlatform.windows) ...[
                      SizedBox(height: d.spacing.sm),
                      Text(s.guideShortcut, style: text.bodySmall),
                    ],
                    SizedBox(height: d.spacing.lg),
                    if (i != null) ...[
                      AppButton(
                        key: const ValueKey('guide-open'),
                        label: s.guideOpen(label),
                        variant: AppButtonVariant.secondary,
                        onPressed: onOpen,
                      ),
                      SizedBox(height: d.spacing.md),
                    ],
                    Wrap(
                      spacing: d.spacing.xs,
                      runSpacing: d.spacing.xs,
                      children: [
                        if (i != null && i > 0)
                          AppButton(
                            key: const ValueKey('guide-back'),
                            label: s.back,
                            variant: AppButtonVariant.secondary,
                            onPressed: onBack,
                          ),
                        if (i != null && !last)
                          AppButton(
                            key: const ValueKey('guide-skip'),
                            label: s.guideSkip,
                            variant: AppButtonVariant.secondary,
                            onPressed: onSkip,
                          ),
                        AppButton(
                          key: const ValueKey('guide-next'),
                          label: i == null ? s.guideDismiss
                              : last ? s.guideFinish : s.guideNext,
                          onPressed: i == null || last ? onFinish : onNext,
                        ),
                      ],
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
