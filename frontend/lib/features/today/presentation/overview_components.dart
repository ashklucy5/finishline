import 'package:flutter/material.dart';
import 'package:intl/intl.dart';

import '../../../design_system/components/controls.dart';
import '../../../design_system/localization/localization_extension.dart';
import '../../../design_system/localization/localized_format.dart';
import '../../../design_system/motion/motion_policy.dart';
import '../../../design_system/surfaces/electric_border.dart';
import '../../../design_system/surfaces/overview_surface.dart';
import '../../../design_system/tokens/colors.dart';
import '../../../design_system/tokens/geometry.dart';
import '../../../design_system/tokens/icons.dart';
import '../../../design_system/tokens/motion.dart';
import '../../../design_system/tokens/overview_tokens.dart';
import '../../../design_system/tokens/workspace_colors.dart';
import '../domain/overview_data.dart';
import '../domain/today_snapshot.dart';

abstract final class _OverviewSizing {
  static double textWidth(BuildContext context, String value, TextStyle style) {
    final painter = TextPainter(
      text: TextSpan(text: value, style: style),
      textDirection: Directionality.of(context),
      textScaler: MediaQuery.textScalerOf(context),
      locale: Localizations.localeOf(context),
      maxLines: 1,
    );

    try {
      painter.layout();
      return painter.width.ceilToDouble();
    } finally {
      painter.dispose();
    }
  }

  static double captionFont(BuildContext context) {
    return OverviewTypography.caption(context).fontSize ??
        Theme.of(context).textTheme.bodySmall?.fontSize ??
        DefaultTextStyle.of(context).style.fontSize ??
        AppSize.iconSmall;
  }

  static double headerWidth(BuildContext context, OverviewDay day) {
    final strings = context.l10n;

    final title = textWidth(
      context,
      strings.overview,
      OverviewTypography.heading(context),
    );

    final date = textWidth(
      context,
      OverviewFormat.date(context, day.date),
      OverviewTypography.date(context),
    );

    final button = OverviewGeometry.buttonWidth(context, emphasized: false);

    final heading = title > date ? title : date;

    return heading + button + AppSpace.xs;
  }

  static double projectMinimumWidth(BuildContext context) {
    return OverviewGeometry.rowHeight(context) +
        OverviewGeometry.gap(context) +
        OverviewGeometry.projectIcon(context) +
        OverviewGeometry.indicatorLabelWidth(context);
  }

  static double projectInlineWidth(BuildContext context) {
    final label = textWidth(
      context,
      context.l10n.project,
      OverviewTypography.body(context),
    );

    return projectMinimumWidth(context) +
        label +
        OverviewGeometry.indicatorLabelWidth(context) +
        OverviewGeometry.gap(context);
  }

  static double scheduleInlineWidth(
    BuildContext context,
    List<OverviewScheduleItem> items,
  ) {
    final heading = textWidth(
      context,
      context.l10n.todaySchedule,
      OverviewTypography.section(context),
    );

    final gap = OverviewGeometry.gap(context);

    final separator = OverviewGeometry.separatorWidth;

    var required = heading + gap + gap + separator;

    if (items.isEmpty) {
      return required +
          textWidth(
            context,
            context.l10n.overviewNoSchedule,
            OverviewTypography.caption(context),
          );
    }

    for (final item in items) {
      required += scheduleRowWidth(context, item);
      required += gap + separator;
    }

    return required;
  }

  static double scheduleRowWidth(
    BuildContext context,
    OverviewScheduleItem item,
  ) {
    final time = textWidth(
      context,
      LocalizedFormat.time(context, item.start),
      OverviewTypography.caption(context),
    );

    final title = textWidth(
      context,
      item.title ?? context.l10n.overviewScheduledTask,
      OverviewTypography.schedule(context),
    );

    final preferredTitleWidth =
        OverviewGeometry.indicatorLabelWidth(context) +
        OverviewGeometry.rowHeight(context);

    final availableTitle = title < preferredTitleWidth
        ? title
        : preferredTitleWidth;

    final padding = OverviewGeometry.deadlinePadding(context);

    return time +
        availableTitle +
        padding.horizontal +
        OverviewGeometry.scheduleDotSize +
        AppSpace.xs +
        AppSpace.xs;
  }
}

abstract final class OverviewFormat {
  static String date(BuildContext context, DateTime value) {
    return DateFormat(
      context.l10n.overviewDatePattern,
      LocalizedFormat.localeName(context),
    ).format(value);
  }

  static String shortDate(BuildContext context, DateTime value) {
    return DateFormat(
      context.l10n.overviewShortDatePattern,
      LocalizedFormat.localeName(context),
    ).format(value);
  }

  static String compactDuration(BuildContext context, int? minutes) {
    final strings = context.l10n;

    if (minutes == null) {
      return strings.overviewUnavailableValue;
    }

    final hours = minutes ~/ Duration.minutesPerHour;
    final remainder = minutes % Duration.minutesPerHour;

    if (hours == 0) {
      return strings.overviewCompactMinutes(remainder);
    }

    if (remainder == 0) {
      return strings.overviewCompactHours(hours);
    }

    return strings.overviewCompactDuration(hours, remainder);
  }
}

class OverviewHeader extends StatelessWidget {
  const OverviewHeader({
    super.key,
    required this.day,
    required this.onCreate,
    required this.onRefresh,
    required this.onEvidence,
  });

  final OverviewDay day;
  final VoidCallback? onCreate;
  final VoidCallback? onRefresh;
  final VoidCallback onEvidence;

  @override
  Widget build(BuildContext context) {
    final strings = context.l10n;

    final heading = Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Tooltip(
          message: strings.overviewOpenEvidence,
          child: InkWell(
            onTap: onEvidence,
            borderRadius: AppRadius.controlBorder,
            child: Text(
              strings.overview,
              style: OverviewTypography.heading(context),
            ),
          ),
        ),
        const SizedBox(height: AppSpace.xxs),
        Tooltip(
          message: strings.refreshOverview,
          child: InkWell(
            onTap: onRefresh,
            borderRadius: AppRadius.controlBorder,
            child: Text(
              OverviewFormat.date(context, day.date),
              style: OverviewTypography.date(context),
            ),
          ),
        ),
      ],
    );

    final button = _IlluminatedOverviewButton(
      key: const ValueKey('overview-new-task'),
      label: strings.newTask,
      icon: AppIcons.add,
      onPressed: onCreate,
    );

    return LayoutBuilder(
      builder: (context, constraints) {
        if (constraints.maxWidth < _OverviewSizing.headerWidth(context, day)) {
          return Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              heading,
              const SizedBox(height: AppSpace.sm),
              button,
            ],
          );
        }

        return Row(
          children: [
            Expanded(child: heading),
            const SizedBox(width: AppSpace.xs),
            button,
          ],
        );
      },
    );
  }
}

class OverviewHero extends StatelessWidget {
  const OverviewHero({
    super.key,
    required this.dashboard,
    required this.data,
    required this.onStart,
    required this.onReview,
    required this.onOpenFocus,
    required this.onCreate,
    required this.canStart,
    required this.busy,
  });

  final TodayDashboard dashboard;
  final OverviewData data;
  final VoidCallback? onStart;
  final VoidCallback? onReview;
  final VoidCallback? onOpenFocus;
  final VoidCallback? onCreate;
  final bool canStart;
  final bool busy;

  @override
  Widget build(BuildContext context) {
    final strings = context.l10n;
    final desktop = OverviewGeometry.desktop(context);

    final project = dashboard.firstSuggestedProject;
    final action = project?.recommendation;
    final active = dashboard.activeFocus != null;
    final suggested = action != null && !active;

    final title = active
        ? data.activeTaskTitle ?? strings.currentFocus
        : action?.text('title') ??
              (dashboard.isEmpty
                  ? strings.workspaceReady
                  : strings.overviewNoRecommendation);

    final minutes = action?.count('remaining_minutes');

    final heading = active
        ? strings.currentFocus
        : suggested && !canStart
        ? strings.nextSuggestedAction
        : strings.nextAction;

    return ElectricBorder(
      enabled: onReview != null,
      borderRadius: OverviewGeometry.heroBorder(context),
      child: OverviewSurface(
        key: const ValueKey('overview-hero'),
        hero: true,
        minimumHeight: OverviewGeometry.heroHeight(context),
        padding: OverviewGeometry.heroPadding(context),
        child: Column(
          mainAxisAlignment: MainAxisAlignment.center,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Icon(
                  Icons.explore_outlined,
                  color: AppColors.of(context).accent,

                  size: OverviewGeometry.heroIcon(context),
                ),
                SizedBox(width: desktop ? AppSpace.sm : AppSpace.xs),
                Expanded(
                  child: Text(
                    heading,
                    style: OverviewTypography.heroLabel(context),
                  ),
                ),
              ],
            ),
            SizedBox(height: desktop ? AppSpace.sm : AppSpace.xxs),
            InkWell(
              onTap: onReview,
              borderRadius: AppRadius.controlBorder,
              child: Text(
                title,
                maxLines: 2,
                overflow: TextOverflow.ellipsis,
                style: OverviewTypography.heroTitle(context),
              ),
            ),
            SizedBox(height: desktop ? AppSpace.sm : AppSpace.xs),
            if (suggested && project != null)
              Wrap(
                spacing: desktop ? AppSpace.lg : AppSpace.sm,
                runSpacing: AppSpace.xxs,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  _HeroFact(icon: AppIcons.project, label: project.title),
                  if (minutes != null) ...[
                    SizedBox(
                      height: OverviewGeometry.actionDividerHeight,
                      child: VerticalDivider(
                        width: AppStroke.normal,
                        thickness: AppStroke.normal,
                        color: AppColors.of(
                          context,
                        ).muted.withValues(alpha: .48),
                      ),
                    ),
                    _HeroFact(
                      icon: AppIcons.clock,
                      label: LocalizedFormat.duration(context, minutes),
                    ),
                  ],
                ],
              )
            else if (!active)
              Text(
                dashboard.isEmpty
                    ? strings.workspaceReadyDescription
                    : strings.overviewNoRecommendationDescription,
                style: OverviewTypography.caption(context),
              ),
            SizedBox(height: desktop ? AppSpace.lg : AppSpace.sm),
            if (active)
              _IlluminatedOverviewButton(
                label: strings.overviewOpenFocus,
                icon: AppIcons.focus,
                emphasized: true,
                onPressed: onOpenFocus,
              )
            else if (suggested && canStart)
              _IlluminatedOverviewButton(
                key: const ValueKey('overview-start-focus'),
                label: busy ? strings.loading : strings.startFocus,
                icon: AppIcons.play,
                emphasized: true,
                onPressed: busy ? null : onStart,
              )
            else if (suggested)
              _IlluminatedOverviewButton(
                label: strings.overviewReviewTask,
                icon: AppIcons.tasks,
                emphasized: true,
                onPressed: onReview,
              )
            else if (onCreate != null)
              _IlluminatedOverviewButton(
                label: strings.createTask,
                icon: AppIcons.add,
                emphasized: true,
                onPressed: onCreate,
              ),
          ],
        ),
      ),
    );
  }
}

class _HeroFact extends StatelessWidget {
  const _HeroFact({required this.icon, required this.label});

  final IconData icon;
  final String label;

  @override
  Widget build(BuildContext context) {
    final desktop = OverviewGeometry.desktop(context);

    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        Icon(
          icon,
          size: desktop ? AppSize.iconLarge : AppSize.iconSmall,
          color: AppColors.of(context).muted,
        ),
        const SizedBox(width: AppSpace.xs),
        Flexible(
          child: Text(
            label,
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: OverviewTypography.body(context),
          ),
        ),
      ],
    );
  }
}

class OverviewSummary extends StatelessWidget {
  const OverviewSummary({
    super.key,
    required this.data,
    required this.onEvidence,
    this.onCompleted,
    this.onDue,
    this.onHistory,
  });

  final OverviewData data;
  final VoidCallback onEvidence;
  final VoidCallback? onCompleted;
  final VoidCallback? onDue;
  final VoidCallback? onHistory;

  @override
  Widget build(BuildContext context) {
    final strings = context.l10n;
    final dark = Theme.of(context).brightness == Brightness.dark;
    final desktop = OverviewGeometry.desktop(context);
    final palette = WorkspaceColors.of(context);

    final completed = strings.overviewCompletionCount(
      data.completed,
      data.total,
    );

    final due = data.dueSoon == null
        ? strings.overviewUnavailableValue
        : LocalizedFormat.number(context, data.dueSoon);

    final focus = OverviewFormat.compactDuration(context, data.focusMinutes);

    if (dark) {
      return Row(
        key: const ValueKey('overview-dark-metrics'),
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Expanded(
            child: _DarkMetric(
              icon: AppIcons.completed,
              color: palette.green,
              value: completed,
              label: strings.completed,
              onPressed: onCompleted ?? onEvidence,
            ),
          ),
          SizedBox(width: desktop ? AppSpace.md : AppSpace.sm),
          Expanded(
            child: _DarkMetric(
              icon: AppIcons.clock,
              color: palette.amber,
              value: due,
              label: strings.overviewDueSoon,
              onPressed: onDue ?? onEvidence,
            ),
          ),
          if (desktop || onHistory != null) ...[
            SizedBox(width: desktop ? AppSpace.md : AppSpace.sm),
            Expanded(
              child: _DarkMetric(
                icon: Icons.track_changes_rounded,
                color: AppColors.of(context).accent,
                value: focus,
                label: strings.overviewFocusTime,
                onPressed: onHistory ?? onEvidence,
              ),
            ),
          ],
        ],
      );
    }

    final radius = OverviewGeometry.surfaceBorder(context);

    Widget cell(IconData icon, String value, String label, VoidCallback? tap) {
      return Expanded(
        child: ElectricBorder(
          borderRadius: radius,
          child: InkWell(
            borderRadius: radius,
            onTap: tap ?? onEvidence,
            child: ConstrainedBox(
              constraints: BoxConstraints(
                minHeight: desktop
                    ? AppSize.desktopControl
                    : AppSize.minimumTouchTarget,
              ),
              child: _DayMetric(icon: icon, value: value, label: label),
            ),
          ),
        ),
      );
    }

    return OverviewSurface(
      key: const ValueKey('overview-day-summary'),
      minimumHeight: OverviewGeometry.summaryHeight(context),
      padding: const EdgeInsets.symmetric(
        vertical: AppSpace.xs,
        horizontal: AppSpace.xxs,
      ),
      child: Row(
        children: [
          cell(
            Icons.check_rounded,
            completed,
            strings.overviewCompletedLabel,
            onCompleted,
          ),
          const _SummaryDivider(),
          cell(AppIcons.clock, due, strings.overviewDueSoonLabel, onDue),
          const _SummaryDivider(),
          cell(AppIcons.focus, focus, strings.overviewFocusLabel, onHistory),
        ],
      ),
    );
  }
}

class _SummaryDivider extends StatelessWidget {
  const _SummaryDivider();

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      height: OverviewGeometry.summaryDividerHeight,
      child: VerticalDivider(
        width: OverviewGeometry.separatorWidth,
        thickness: AppStroke.normal,
        color: AppColors.of(context).muted.withValues(alpha: .28),
      ),
    );
  }
}

class _DayMetric extends StatelessWidget {
  const _DayMetric({
    required this.icon,
    required this.value,
    required this.label,
  });

  final IconData icon;
  final String value;
  final String label;

  @override
  Widget build(BuildContext context) {
    final desktop = OverviewGeometry.desktop(context);

    final glyph = Icon(
      icon,
      size: desktop ? AppSize.iconLarge : AppSize.icon,
      color: icon == Icons.check_rounded
          ? AppColors.of(context).success
          : icon == AppIcons.clock
          ? AppColors.of(context).warning
          : AppColors.of(context).accent,
    );

    final text = Text(
      '$value $label',
      textAlign: TextAlign.center,
      style: OverviewTypography.summary(context),
    );

    if (!desktop) {
      return Column(
        mainAxisSize: MainAxisSize.min,
        mainAxisAlignment: MainAxisAlignment.center,
        children: [
          glyph,
          const SizedBox(height: AppSpace.xxs),
          text,
        ],
      );
    }

    return Row(
      mainAxisAlignment: MainAxisAlignment.center,
      children: [
        glyph,
        const SizedBox(width: AppSpace.sm),
        Flexible(child: text),
      ],
    );
  }
}

class _DarkMetric extends StatelessWidget {
  const _DarkMetric({
    required this.icon,
    required this.color,
    required this.value,
    required this.label,
    required this.onPressed,
  });

  final IconData icon;
  final Color color;
  final String value;
  final String label;
  final VoidCallback onPressed;

  @override
  Widget build(BuildContext context) {
    final desktop = OverviewGeometry.desktop(context);
    final radius = OverviewGeometry.surfaceBorder(context);

    final glyph = Icon(
      icon,
      color: color,
      size: OverviewGeometry.metricIcon(context),
    );

    final number = FittedBox(
      fit: BoxFit.scaleDown,
      alignment: Alignment.centerLeft,
      child: Text(
        value,
        maxLines: 1,
        style: OverviewTypography.metric(context),
      ),
    );

    final caption = Text(label, style: OverviewTypography.caption(context));

    return ElectricBorder(
      borderRadius: radius,
      color: AppColors.of(context).accent,
      child: InkWell(
        onTap: onPressed,
        borderRadius: radius,
        child: OverviewSurface(
          minimumHeight: OverviewGeometry.metricHeight(context),
          padding: OverviewGeometry.metricPadding(context),
          child: LayoutBuilder(
            builder: (context, constraints) {
              final vertical =
                  desktop ||
                  constraints.maxWidth <
                      MediaQuery.textScalerOf(
                        context,
                      ).scale(AppSize.preferenceWidth / 2);

              if (vertical) {
                return Column(
                  mainAxisAlignment: MainAxisAlignment.center,
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    glyph,
                    SizedBox(height: desktop ? AppSpace.md : AppSpace.xxs),
                    number,
                    SizedBox(height: desktop ? AppSpace.xs : AppSpace.xxs),
                    caption,
                  ],
                );
              }

              return Row(
                children: [
                  glyph,
                  const SizedBox(width: AppSpace.sm),
                  Expanded(
                    child: Column(
                      mainAxisAlignment: MainAxisAlignment.center,
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        number,
                        const SizedBox(height: AppSpace.xxs),
                        caption,
                      ],
                    ),
                  ),
                ],
              );
            },
          ),
        ),
      ),
    );
  }
}

class OverviewPriorities extends StatelessWidget {
  const OverviewPriorities({
    super.key,
    required this.data,
    required this.onReview,
    required this.onComplete,
  });

  final OverviewData data;
  final ValueChanged<OverviewTask> onReview;
  final ValueChanged<OverviewTask>? onComplete;

  @override
  Widget build(BuildContext context) {
    final strings = context.l10n;

    return OverviewSurface(
      key: const ValueKey('overview-priorities'),
      minimumHeight: OverviewGeometry.panelHeight(context),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(strings.priorities, style: OverviewTypography.section(context)),
          SizedBox(
            height: OverviewGeometry.desktop(context)
                ? AppSpace.xs
                : AppSpace.xxs,
          ),
          if (data.priorities.isEmpty)
            _OverviewEmpty(
              text: data.tasksComplete
                  ? strings.overviewNoPriorities
                  : strings.overviewPartialTasks,
            ),
          for (var i = 0; i < data.priorities.length; i++) ...[
            if (i > 0) const _RowDivider(),
            _PriorityRow(
              task: data.priorities[i],
              day: data.day,
              onReview: () => onReview(data.priorities[i]),
              onComplete: onComplete == null
                  ? null
                  : () => onComplete!(data.priorities[i]),
            ),
          ],
        ],
      ),
    );
  }
}

class _PriorityRow extends StatelessWidget {
  const _PriorityRow({
    required this.task,
    required this.day,
    required this.onReview,
    required this.onComplete,
  });

  final OverviewTask task;
  final OverviewDay day;
  final VoidCallback onReview;
  final VoidCallback? onComplete;

  @override
  Widget build(BuildContext context) {
    final colors = AppColors.of(context);

    final height = OverviewGeometry.rowHeight(context);

    final checkboxWidth = OverviewGeometry.checkboxWidth(context);

    final gap = OverviewGeometry.gap(context);

    final horizontalInset = gap / 2;
    final verticalInset = gap / 4;

    final radius = AppRadius.controlBorder;

    final captionSize = _OverviewSizing.captionFont(context);

    final scaledCaption = MediaQuery.textScalerOf(context).scale(captionSize);

    final hasDeadline = task.deadline(day) != OverviewDeadline.none;

    final checkbox = Semantics(
      checked: false,
      enabled: onComplete != null,
      label: '${context.l10n.overviewCompleteTask} ${task.title}',
      child: Tooltip(
        message: context.l10n.overviewCompleteTask,
        child: InkWell(
          key: ValueKey('overview-complete-${task.id}'),
          onTap: onComplete,
          borderRadius: radius,
          child: SizedBox(
            width: checkboxWidth,
            height: height,
            child: Align(
              alignment: AlignmentDirectional.centerStart,
              child: Icon(
                Icons.check_box_outline_blank_rounded,
                size: OverviewGeometry.checkboxSize(context),
                color: onComplete == null
                    ? colors.muted.withValues(alpha: .72)
                    : colors.muted,
              ),
            ),
          ),
        ),
      ),
    );

    final title = Text(
      task.title,
      maxLines: 2,
      overflow: TextOverflow.ellipsis,
      style: OverviewTypography.body(context),
    );

    final deadline = _DeadlineBadge(task: task, day: day);

    return ElectricBorder(
      key: ValueKey('overview-priority-border-${task.id}'),
      borderRadius: radius,
      color: colors.accent,
      child: ConstrainedBox(
        key: ValueKey('overview-priority-row-${task.id}'),
        constraints: BoxConstraints(minHeight: height),
        child: Padding(
          padding: EdgeInsets.symmetric(horizontal: horizontalInset),
          child: LayoutBuilder(
            builder: (context, constraints) {
              final width = constraints.maxWidth;

              final minimumTitleWidth = scaledCaption * 5;

              final minimumInlineWidth =
                  checkboxWidth +
                  gap / 4 +
                  minimumTitleWidth +
                  gap / 2 +
                  scaledCaption * 8;

              final minimumSideBySideWidth =
                  checkboxWidth + gap / 4 + minimumTitleWidth;

              Widget reviewArea(Widget child) {
                return InkWell(
                  onTap: onReview,
                  borderRadius: radius,
                  child: ConstrainedBox(
                    constraints: BoxConstraints(minHeight: height),
                    child: Padding(
                      padding: EdgeInsets.symmetric(vertical: verticalInset),
                      child: child,
                    ),
                  ),
                );
              }

              if (width < minimumSideBySideWidth) {
                return Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Align(
                      alignment: AlignmentDirectional.centerStart,
                      child: checkbox,
                    ),
                    reviewArea(
                      Column(
                        mainAxisSize: MainAxisSize.min,
                        crossAxisAlignment: CrossAxisAlignment.start,
                        mainAxisAlignment: MainAxisAlignment.center,
                        children: [
                          title,
                          if (hasDeadline) ...[
                            SizedBox(height: gap / 4),
                            deadline,
                          ],
                        ],
                      ),
                    ),
                  ],
                );
              }

              if (hasDeadline && width < minimumInlineWidth) {
                return Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    checkbox,
                    SizedBox(width: gap / 4),
                    Expanded(
                      child: reviewArea(
                        Column(
                          mainAxisSize: MainAxisSize.min,
                          crossAxisAlignment: CrossAxisAlignment.start,
                          mainAxisAlignment: MainAxisAlignment.center,
                          children: [
                            title,
                            SizedBox(height: gap / 4),
                            deadline,
                          ],
                        ),
                      ),
                    ),
                  ],
                );
              }

              final badgeWidth =
                  (width -
                          checkboxWidth -
                          gap / 4 -
                          gap / 2 -
                          minimumTitleWidth)
                      .clamp(0.0, width)
                      .toDouble();

              return Row(
                children: [
                  checkbox,
                  SizedBox(width: gap / 4),
                  Expanded(
                    child: reviewArea(
                      Row(
                        children: [
                          Expanded(child: title),
                          if (hasDeadline) ...[
                            SizedBox(width: gap / 2),
                            ConstrainedBox(
                              constraints: BoxConstraints(maxWidth: badgeWidth),
                              child: deadline,
                            ),
                          ],
                        ],
                      ),
                    ),
                  ),
                ],
              );
            },
          ),
        ),
      ),
    );
  }
}

class _DeadlineBadge extends StatelessWidget {
  const _DeadlineBadge({required this.task, required this.day});

  final OverviewTask task;
  final OverviewDay day;

  @override
  Widget build(BuildContext context) {
    final colors = OverviewColors.of(context);
    final strings = context.l10n;
    final deadline = task.deadline(day);

    if (deadline == OverviewDeadline.none) {
      return const SizedBox.shrink();
    }

    if (deadline == OverviewDeadline.later) {
      return Text(
        OverviewFormat.shortDate(context, task.dueDate!),
        style: OverviewTypography.caption(context),
        softWrap: true,
      );
    }

    final (label, background, foreground) = switch (deadline) {
      OverviewDeadline.overdue => (
        strings.overdue,
        colors.overdueBackground,
        colors.overdueForeground,
      ),
      OverviewDeadline.today => (
        strings.today,
        colors.todayBackground,
        colors.todayForeground,
      ),
      OverviewDeadline.tomorrow => (
        strings.tomorrow,
        colors.tomorrowBackground,
        colors.tomorrowForeground,
      ),
      _ => (strings.notSet, colors.panel, AppColors.of(context).muted),
    };

    return DecoratedBox(
      decoration: BoxDecoration(
        color: background,
        borderRadius: OverviewGeometry.badgeBorder,
      ),
      child: Padding(
        padding: OverviewGeometry.deadlinePadding(context),
        child: Text(
          label,
          softWrap: true,
          style: OverviewTypography.caption(
            context,
          ).copyWith(color: foreground, fontWeight: FontWeight.w500),
        ),
      ),
    );
  }
}

class OverviewProjects extends StatelessWidget {
  const OverviewProjects({
    super.key,
    required this.data,
    required this.onProject,
    required this.onCreate,
  });

  final OverviewData data;
  final ValueChanged<TodayProject> onProject;
  final VoidCallback? onCreate;

  @override
  Widget build(BuildContext context) {
    final strings = context.l10n;

    return OverviewSurface(
      key: const ValueKey('overview-projects'),
      minimumHeight: OverviewGeometry.panelHeight(context),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(strings.projects, style: OverviewTypography.section(context)),
          SizedBox(
            height: OverviewGeometry.desktop(context)
                ? AppSpace.xs
                : AppSpace.xxs,
          ),
          if (data.projects.isEmpty) ...[
            _OverviewEmpty(text: strings.overviewNoProjects),
            if (onCreate != null)
              Align(
                alignment: Alignment.centerLeft,
                child: ElectricBorder(
                  borderRadius: AppRadius.controlBorder,
                  child: AppButton(
                    label: strings.createProject,
                    icon: AppIcons.add,
                    variant: AppButtonVariant.secondary,
                    onPressed: onCreate,
                  ),
                ),
              ),
          ],
          for (var i = 0; i < data.projects.length; i++) ...[
            if (i > 0) const _RowDivider(),
            _ProjectRow(
              item: data.projects[i],
              index: i,
              onPressed: () => onProject(data.projects[i].project),
            ),
          ],
        ],
      ),
    );
  }
}

class _ProjectRow extends StatelessWidget {
  const _ProjectRow({
    required this.item,
    required this.index,
    required this.onPressed,
  });

  final OverviewProject item;
  final int index;
  final VoidCallback onPressed;

  @override
  Widget build(BuildContext context) {
    final desktop = OverviewGeometry.desktop(context);

    final progress = item.progress;

    final palette = WorkspaceColors.of(context);

    final projectColor = palette.projectColor(index);

    final progressColor = OverviewColors.projectProgress(context, index);

    final gap = OverviewGeometry.gap(context);

    final horizontalInset = gap / 2;
    final verticalInset = gap / 4;

    final radius = AppRadius.controlBorder;

    final height = OverviewGeometry.rowHeight(context);

    final title = Text(
      item.project.title,
      maxLines: 1,
      overflow: TextOverflow.ellipsis,
      style: OverviewTypography.body(context),
    );

    final percentage = Text(
      progress == null
          ? context.l10n.overviewUnavailableValue
          : LocalizedFormat.percentage(context, progress),
      textAlign: TextAlign.end,
      style: OverviewTypography.body(context),
    );

    final indicator = _ProjectProgress(
      key: ValueKey('overview-progress-${item.project.id}'),
      value: progress ?? 0,
      color: progressColor,
    );

    final glyph = Icon(
      AppIcons.project,
      color: projectColor,
      size: OverviewGeometry.projectIcon(context),
    );

    final labelWidth = OverviewGeometry.indicatorLabelWidth(context);

    final iconGap = desktop ? gap : gap / 2;

    return ElectricBorder(
      key: ValueKey('overview-project-border-${item.project.id}'),
      borderRadius: radius,
      color: AppColors.of(context).accent,
      child: InkWell(
        onTap: onPressed,
        borderRadius: radius,
        child: ConstrainedBox(
          constraints: BoxConstraints(minHeight: height),
          child: Padding(
            padding: EdgeInsets.symmetric(
              horizontal: horizontalInset,
              vertical: verticalInset,
            ),
            child: LayoutBuilder(
              builder: (context, constraints) {
                final minimumWidth = _OverviewSizing.projectMinimumWidth(
                  context,
                );

                final inlineWidth = _OverviewSizing.projectInlineWidth(context);

                if (constraints.maxWidth < minimumWidth) {
                  return Column(
                    mainAxisSize: MainAxisSize.min,
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      title,
                      SizedBox(height: gap / 4),
                      indicator,
                      SizedBox(height: gap / 4),
                      percentage,
                    ],
                  );
                }

                return Row(
                  children: [
                    glyph,
                    SizedBox(width: iconGap),
                    if (desktop && constraints.maxWidth >= inlineWidth) ...[
                      Expanded(flex: 4, child: title),
                      SizedBox(width: gap / 2),
                      Expanded(flex: 5, child: indicator),
                    ] else
                      Expanded(
                        child: Column(
                          mainAxisSize: MainAxisSize.min,
                          crossAxisAlignment: CrossAxisAlignment.stretch,
                          mainAxisAlignment: MainAxisAlignment.center,
                          children: [
                            title,
                            SizedBox(height: gap / 4),
                            indicator,
                          ],
                        ),
                      ),
                    SizedBox(width: labelWidth, child: percentage),
                  ],
                );
              },
            ),
          ),
        ),
      ),
    );
  }
}

class _ProjectProgress extends StatelessWidget {
  const _ProjectProgress({super.key, required this.value, required this.color});

  final double value;
  final Color color;

  @override
  Widget build(BuildContext context) {
    final motion = MotionPolicy.of(context);
    final colors = OverviewColors.of(context);

    final radius = BorderRadius.circular(OverviewGeometry.progressRadius);

    final progress = value.clamp(0.0, 1.0).toDouble();

    final fill = DecoratedBox(
      decoration: BoxDecoration(
        borderRadius: radius,
        gradient: LinearGradient(
          begin: Alignment.topCenter,
          end: Alignment.bottomCenter,
          colors: [
            Color.lerp(
              color,
              colors.reflection,
              OverviewGeometry.progressHighlightOpacity,
            )!,
            color,
            Color.lerp(
              color,
              colors.waveDeep,
              OverviewGeometry.progressEdgeOpacity,
            )!,
          ],
          stops: const [0, .55, 1],
        ),
      ),
    );

    return Semantics(
      value: LocalizedFormat.percentage(context, progress),
      child: RepaintBoundary(
        child: SizedBox(
          height: OverviewGeometry.progressHeight(context),
          child: ClipRRect(
            borderRadius: radius,
            child: DecoratedBox(
              decoration: BoxDecoration(
                color: colors.progressTrack,
                borderRadius: radius,
                border: Border.all(
                  color: colors.waveDeep.withValues(alpha: .10),
                  width: AppStroke.hairline,
                ),
              ),
              child: TweenAnimationBuilder<double>(
                tween: Tween<double>(begin: 0, end: progress),
                duration: motion.duration(AppMotion.content),
                curve: AppMotion.enter,
                child: fill,
                builder: (context, current, child) {
                  return Align(
                    alignment: Alignment.centerLeft,
                    child: FractionallySizedBox(
                      widthFactor: current,
                      heightFactor: 1,
                      child: child,
                    ),
                  );
                },
              ),
            ),
          ),
        ),
      ),
    );
  }
}

class OverviewSchedule extends StatelessWidget {
  const OverviewSchedule({super.key, required this.data, required this.onTask});

  final OverviewData data;
  final ValueChanged<String> onTask;

  @override
  Widget build(BuildContext context) {
    final desktop = OverviewGeometry.desktop(context);
    final strings = context.l10n;

    final heading = Text(
      strings.todaySchedule,
      style: OverviewTypography.section(context),
    );

    final empty = _OverviewEmpty(
      text: data.scheduleComplete
          ? strings.overviewNoSchedule
          : strings.overviewPartialSchedule,
    );

    return OverviewSurface(
      key: const ValueKey('overview-schedule'),
      minimumHeight: desktop ? OverviewGeometry.scheduleHeight(context) : null,
      child: LayoutBuilder(
        builder: (context, constraints) {
          final horizontal =
              desktop &&
              constraints.maxWidth >=
                  _OverviewSizing.scheduleInlineWidth(context, data.schedule);

          if (horizontal) {
            return Row(
              children: [
                Flexible(flex: 3, child: heading),
                const SizedBox(width: AppSpace.lg),
                const _SummaryDivider(),
                const SizedBox(width: AppSpace.lg),
                if (data.schedule.isEmpty)
                  Expanded(flex: 9, child: empty)
                else
                  for (var i = 0; i < data.schedule.length; i++) ...[
                    if (i > 0) ...[
                      const SizedBox(width: AppSpace.sm),
                      const _SummaryDivider(),
                      const SizedBox(width: AppSpace.sm),
                    ],
                    Expanded(
                      flex: 4,
                      child: _ScheduleRow(
                        item: data.schedule[i],
                        index: i,
                        onPressed: () => onTask(data.schedule[i].taskId),
                      ),
                    ),
                  ],
              ],
            );
          }

          return Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              heading,
              const SizedBox(height: AppSpace.xs),
              if (data.schedule.isEmpty)
                empty
              else
                for (var i = 0; i < data.schedule.length; i++) ...[
                  if (i > 0) const _RowDivider(),
                  _ScheduleRow(
                    item: data.schedule[i],
                    index: i,
                    onPressed: () => onTask(data.schedule[i].taskId),
                  ),
                ],
            ],
          );
        },
      ),
    );
  }
}

class _ScheduleRow extends StatelessWidget {
  const _ScheduleRow({
    required this.item,
    required this.index,
    required this.onPressed,
  });

  final OverviewScheduleItem item;
  final int index;
  final VoidCallback onPressed;

  @override
  Widget build(BuildContext context) {
    final palette = WorkspaceColors.of(context);

    final time = Text(
      LocalizedFormat.time(context, item.start),
      maxLines: 1,
      overflow: TextOverflow.ellipsis,
      style: OverviewTypography.caption(context),
    );

    final event = DecoratedBox(
      decoration: BoxDecoration(
        color: index == 0
            ? AppColors.of(context).accent.withValues(alpha: .12)
            : Colors.transparent,

        borderRadius: AppRadius.controlBorder,
      ),
      child: Padding(
        padding: OverviewGeometry.deadlinePadding(context),
        child: Row(
          children: [
            Container(
              width: OverviewGeometry.scheduleDotSize,
              height: OverviewGeometry.scheduleDotSize,
              decoration: BoxDecoration(
                shape: BoxShape.circle,
                color: palette.projectColor(index),
              ),
            ),
            const SizedBox(width: AppSpace.xs),
            Expanded(
              child: Text(
                item.title ?? context.l10n.overviewScheduledTask,
                maxLines: 2,
                overflow: TextOverflow.ellipsis,
                style: OverviewTypography.schedule(context),
              ),
            ),
          ],
        ),
      ),
    );

    return ElectricBorder(
      borderRadius: AppRadius.controlBorder,
      color: AppColors.of(context).accent,
      child: InkWell(
        onTap: onPressed,
        borderRadius: AppRadius.controlBorder,
        child: Padding(
          padding: const EdgeInsets.symmetric(vertical: AppSpace.xs),
          child: LayoutBuilder(
            builder: (context, constraints) {
              if (constraints.maxWidth <
                  _OverviewSizing.scheduleRowWidth(context, item)) {
                return Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    time,
                    const SizedBox(height: AppSpace.xxs),
                    event,
                  ],
                );
              }

              return Row(
                children: [
                  Flexible(flex: 2, child: time),
                  const SizedBox(width: AppSpace.xs),
                  Expanded(flex: 5, child: event),
                ],
              );
            },
          ),
        ),
      ),
    );
  }
}

class _RowDivider extends StatelessWidget {
  const _RowDivider();

  @override
  Widget build(BuildContext context) {
    return Divider(
      height: AppStroke.normal,
      thickness: AppStroke.hairline,
      indent: OverviewGeometry.dividerInset(context),
      color: WorkspaceColors.of(context).separator.withValues(alpha: .78),
    );
  }
}

class _OverviewEmpty extends StatelessWidget {
  const _OverviewEmpty({required this.text});

  final String text;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: AppSpace.sm),
      child: Text(text, style: OverviewTypography.caption(context)),
    );
  }
}

class _IlluminatedOverviewButton extends StatelessWidget {
  const _IlluminatedOverviewButton({
    super.key,
    required this.label,
    required this.icon,
    required this.onPressed,
    this.emphasized = false,
  });

  final String label;
  final IconData icon;
  final VoidCallback? onPressed;
  final bool emphasized;

  @override
  Widget build(BuildContext context) {
    final radius = BorderRadius.circular(
      OverviewGeometry.buttonRadius(context),
    );

    return ElectricBorder(
      enabled: onPressed != null,
      borderRadius: radius,
      child: OverviewGlassButton(
        label: label,
        icon: icon,
        onPressed: onPressed,
        emphasized: emphasized,
      ),
    );
  }
}
