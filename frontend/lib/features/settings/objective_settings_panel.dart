import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/configuration/time_zone_preferences.dart';
import '../../design_system/components/controls.dart';
import '../../design_system/components/feedback.dart';
import '../../design_system/localization/localization_extension.dart';
import '../../design_system/tokens/geometry.dart';
import '../../l10n/generated/app_localizations.dart';
import '../workspace/application/workspace_changes.dart';
import '../workspace/domain/workspace_record.dart';
import 'management_repository.dart';
import 'objective_dialogs.dart';
import 'settings_components.dart';

enum _ObjectiveNotice {
  saved,
  evaluated,
  approved,
  rejected,
}

enum _ObjectiveFailure {
  providerRequired,
}

class ObjectiveSettingsPanel extends ConsumerStatefulWidget {
  const ObjectiveSettingsPanel({super.key});

  @override
  ConsumerState<ObjectiveSettingsPanel> createState() =>
      _ObjectiveSettingsPanelState();
}

class _ObjectiveSettingsPanelState
    extends ConsumerState<ObjectiveSettingsPanel> {
  static const _pageSize = 20;

  ManagementRepository? _repository;
  Future<JsonObject>? _future;
  JsonObject? _selected;

  int _offset = 0;
  bool _busy = false;

  Object? _error;
  _ObjectiveNotice? _notice;

  bool _current(ManagementRepository repository) {
    return mounted && identical(repository, _repository);
  }

  String _status(AppLocalizations l, Object? status) {
    return switch (status) {
      'open' => l.objStatusOpen,
      'approved' => l.objStatusApproved,
      'rejected' => l.objStatusRejected,
      'draft' => l.objStatusDraft,
      _ => l.unknown,
    };
  }

  String _noticeText(
    AppLocalizations l,
    _ObjectiveNotice notice,
  ) {
    return switch (notice) {
      _ObjectiveNotice.saved => l.objSaved,
      _ObjectiveNotice.evaluated => l.objEvaluationReceived,
      _ObjectiveNotice.approved => l.objApproved,
      _ObjectiveNotice.rejected => l.objRejected,
    };
  }

  String _tradeoffLabel(AppLocalizations l, String key) {
    return switch (key) {
      'time' => l.objTradeoffTime,
      'cost' => l.objTradeoffCost,
      'risk' => l.objTradeoffRisk,
      'effort' => l.objTradeoffEffort,
      'quality' => l.objTradeoffQuality,
      'complexity' => l.objTradeoffComplexity,
      'speed' => l.objTradeoffSpeed,
      _ => key,
    };
  }

  String _errorText(Object error) {
    if (error == _ObjectiveFailure.providerRequired) {
      return context.l10n.objProviderRequired;
    }

    return localizedSettingsError(context, error);
  }

  void _reload(ManagementRepository repository) {
    if (!_current(repository)) {
      return;
    }

    setState(() {
      _selected = null;
      _future = repository.supports('objective.list')
          ? repository.objectives(offset: _offset)
          : null;
      _error = null;
      _notice = null;
    });
  }

  Future<void> _run(
    ManagementRepository repository,
    Future<JsonObject> Function() operation, {
    _ObjectiveNotice? success,
    bool workspaceChanged = false,
  }) async {
    if (_busy || !_current(repository)) {
      return;
    }

    setState(() {
      _busy = true;
      _error = null;
      _notice = null;
    });

    try {
      final result = await operation();

      if (!_current(repository)) {
        return;
      }

      if (workspaceChanged) {
        ref.read(workspaceChangesProvider.notifier).changed();
      }

      setState(() {
        _selected = result;
        _notice = success;
      });
    } catch (error) {
      if (_current(repository)) {
        setState(() {
          _error = error;
        });
      }
    } finally {
      if (_current(repository)) {
        setState(() {
          _busy = false;
        });
      }
    }
  }

  Future<void> _create(
    ManagementRepository repository,
  ) async {
    final input = await settingsOverlay<JsonObject>(
      context,
      ObjectiveCreateDialog(
        timezone: TimeZoneScope.defaultOf(context),
      ),
    );

    if (!_current(repository) || input == null) {
      return;
    }

    await _run(
      repository,
      () => repository.createObjective(input),
      success: _ObjectiveNotice.saved,
    );
  }

  Future<void> _evaluate(
    ManagementRepository repository,
    JsonObject review,
  ) async {
    if (_busy || !_current(repository)) {
      return;
    }

    setState(() {
      _busy = true;
      _error = null;
      _notice = null;
    });

    try {
      final configuration = await repository.providers();

      if (!mounted || !identical(repository, _repository)) {
        return;
      }

      final configured = managementRecords(
        configuration['providers'],
      );

      final order = (configuration['order'] as List)
          .cast<String>();

      final eligible = [
        for (final provider in order)
          if (configured.any(
            (entry) =>
                entry['provider'] == provider &&
                entry['configured'] == true,
          ))
            provider,
      ];

      if (eligible.isEmpty) {
        throw _ObjectiveFailure.providerRequired;
      }

      final grant = await settingsOverlay<JsonObject>(
        context,
        ObjectiveGrantDialog(
          providers: eligible,
        ),
      );

      if (!_current(repository) || grant == null) {
        return;
      }

      final proposal = await repository.evaluate(
        review,
        [grant],
      );

      if (_current(repository)) {
        setState(() {
          _selected = proposal;
          _notice = _ObjectiveNotice.evaluated;
        });
      }
    } catch (error) {
      if (_current(repository)) {
        setState(() {
          _error = error;
        });
      }
    } finally {
      if (_current(repository)) {
        setState(() {
          _busy = false;
        });
      }
    }
  }

  Future<void> _approve(
    ManagementRepository repository,
    JsonObject review,
    JsonObject route,
  ) async {
    final l = context.l10n;

    final confirmed = await confirmSettingsAction(
      context,
      title: l.objApproveTitle(
        '${route['label']}',
      ),
      message: l.objApprovalDescription,
      confirmLabel: l.objApprove,
    );

    if (!_current(repository) || !confirmed) {
      return;
    }

    await _run(
      repository,
      () => repository.approve(
        review,
        route['id'] as String,
      ),
      success: _ObjectiveNotice.approved,
      workspaceChanged: true,
    );
  }

  Future<void> _reject(
    ManagementRepository repository,
    JsonObject review,
  ) async {
    final reason = await settingsOverlay<String>(
      context,
      const ObjectiveRejectDialog(),
    );

    if (!_current(repository) || reason == null) {
      return;
    }

    await _run(
      repository,
      () => repository.reject(review, reason),
      success: _ObjectiveNotice.rejected,
    );
  }

  Widget _disclosure(JsonObject review) {
    final l = context.l10n;
    final theme = Theme.of(context).textTheme;
    final input = review['shared_input'];

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          l.objReviewSharing,
          style: theme.titleSmall,
        ),

        const SizedBox(height: AppSpace.xs),

        Text(
          l.objReviewSharingDescription,
          style: theme.bodySmall,
        ),

        ExpansionTile(
          key: ValueKey(
            'objective-disclosure-${review['revision']}',
          ),
          initiallyExpanded: true,
          tilePadding: EdgeInsets.zero,
          title: Text(l.objSharedData),
          children: [
            Align(
              alignment: AlignmentDirectional.centerStart,
              child: SelectableText(
                const JsonEncoder.withIndent('  ').convert(input),
                style: theme.bodySmall,
              ),
            ),
          ],
        ),
      ],
    );
  }

  Widget _proposal(
    ManagementRepository repository,
    JsonObject review,
    JsonObject proposal,
  ) {
    final l = context.l10n;
    final theme = Theme.of(context).textTheme;

    final plan = jsonObject(proposal['plan']);
    final actions = managementRecords(plan['actions']);
    final routes = managementRecords(plan['routes']);
    final risks = managementRecords(plan['risks']);

    final canApprove = review['status'] == 'open' &&
        review['proposal_digest'] != null;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const SizedBox(height: AppSpace.md),

        Text(
          l.objProposedOutcome,
          style: theme.titleMedium,
        ),

        const SizedBox(height: AppSpace.sm),

        Text('${plan['outcome']}'),

        if (plan['evidence'] != null) ...[
          const SizedBox(height: AppSpace.sm),
          Text(
            l.objEvidence('${plan['evidence']}'),
          ),
        ],

        const SizedBox(height: AppSpace.md),

        Text(
          l.objActions,
          style: theme.titleSmall,
        ),

        for (final action in actions)
          ListTile(
            contentPadding: EdgeInsets.zero,
            leading: const Icon(Icons.circle_outlined),
            title: Text('${action['title']}'),
            subtitle: Text(
              '${action['completion_evidence'] ?? ''}',
            ),
          ),

        if (risks.isNotEmpty) ...[
          const SizedBox(height: AppSpace.md),

          Text(
            l.objRisks,
            style: theme.titleSmall,
          ),

          for (final risk in risks)
            ListTile(
              contentPadding: EdgeInsets.zero,
              leading: const Icon(
                Icons.warning_amber_rounded,
              ),
              title: Text('${risk['description']}'),
              subtitle: Text(
                '${risk['mitigation'] ?? ''}',
              ),
            ),
        ],

        const SizedBox(height: AppSpace.md),

        Text(
          l.objRoutes,
          style: theme.titleSmall,
        ),

        const SizedBox(height: AppSpace.sm),

        for (final route in routes)
          Padding(
            padding: const EdgeInsets.only(
              bottom: AppSpace.sm,
            ),
            child: SettingsSection(
              title: '${route['label']}',
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Text('${route['rationale']}'),

                  const SizedBox(height: AppSpace.md),

                  if (route['tradeoffs'] is Map<String, dynamic>)
                    for (final entry
                        in jsonObject(route['tradeoffs']).entries)
                      Padding(
                        padding: const EdgeInsets.only(
                          bottom: AppSpace.xs,
                        ),
                        child: Text(
                          l.objTradeoff(
                            _tradeoffLabel(l, entry.key),
                            '${entry.value}',
                          ),
                        ),
                      ),

                  if (canApprove &&
                      repository.supports('objective.approve'))
                    AppButton(
                      label: l.objApproveRoute,
                      onPressed: _busy
                          ? null
                          : () => _approve(
                                repository,
                                review,
                                route,
                              ),
                    ),
                ],
              ),
            ),
          ),

        ExpansionTile(
          tilePadding: EdgeInsets.zero,
          title: Text(l.objProposalDetails),
          children: [
            Align(
              alignment: AlignmentDirectional.centerStart,
              child: SelectableText(
                const JsonEncoder.withIndent('  ')
                    .convert(proposal),
                style: theme.bodySmall,
              ),
            ),
          ],
        ),
      ],
    );
  }

  Widget _detail(
    ManagementRepository repository,
    JsonObject review,
  ) {
    final l = context.l10n;
    final theme = Theme.of(context).textTheme;

    final open = review['status'] == 'open';
    final hasProposal = review['proposal'] != null;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Align(
          alignment: AlignmentDirectional.centerStart,
          child: AppButton(
            label: l.objBack,
            icon: Icons.arrow_back,
            variant: AppButtonVariant.secondary,
            onPressed: _busy
                ? null
                : () => _reload(repository),
          ),
        ),

        const SizedBox(height: AppSpace.md),

        Text(
          '${review['title']}',
          style: theme.titleLarge,
        ),

        const SizedBox(height: AppSpace.sm),

        AppStatus(
          label: _status(l, review['status']),
          tone: review['status'] == 'approved'
              ? StatusTone.success
              : StatusTone.neutral,
        ),

        const SizedBox(height: AppSpace.md),

        Text(
          l.objRevision('${review['revision']}'),
        ),

        const SizedBox(height: AppSpace.md),

        if (open && !hasProposal) ...[
          _disclosure(review),

          const SizedBox(height: AppSpace.md),

          AppButton(
            key: const ValueKey('objective-review-allowance'),
            label: l.objReviewAllowance,
            icon: Icons.psychology_outlined,
            onPressed: _busy ||
                    !repository.supports('objective.evaluate')
                ? null
                : () => _evaluate(repository, review),
          ),
        ],

        if (hasProposal)
          _proposal(
            repository,
            review,
            jsonObject(review['proposal']),
          ),

        if (open &&
            repository.supports('objective.reject')) ...[
          const SizedBox(height: AppSpace.md),

          AppButton(
            label: l.objRejectDraft,
            variant: AppButtonVariant.secondary,
            onPressed: _busy
                ? null
                : () => _reject(repository, review),
          ),
        ],

        if (review['project_id'] != null) ...[
          const SizedBox(height: AppSpace.md),

          AppStatus(
            label: l.objProjectCreated,
            tone: StatusTone.success,
          ),

          const SizedBox(height: AppSpace.xs),

          Text(l.objProjectDescription),
        ],
      ],
    );
  }

  Widget _list(ManagementRepository repository) {
    return FutureBuilder<JsonObject>(
      future: _future,
      builder: (context, snapshot) {
        final l = context.l10n;

        if (snapshot.connectionState != ConnectionState.done) {
          return AppLoading(
            label: l.objLoading,
          );
        }

        if (snapshot.hasError) {
          return AppNotice(
            title: l.objUnavailable,
            message: localizedSettingsError(
              context,
              snapshot.error,
            ),
            actionLabel: l.retry,
            onAction: () => _reload(repository),
          );
        }

        final page = snapshot.data!;
        final records = managementRecords(page['records']);

        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            AppButton(
              key: const ValueKey('objective-create'),
              label: l.objCreate,
              icon: Icons.add,
              onPressed: _busy ||
                      !repository.supports('objective.create')
                  ? null
                  : () => _create(repository),
            ),

            const SizedBox(height: AppSpace.md),

            if (records.isEmpty)
              AppNotice(
                title: l.objEmpty,
                message: l.objEmptyDescription,
              ),

            for (final record in records)
              ListTile(
                key: ValueKey(
                  'objective-record-${record['id']}',
                ),
                contentPadding: EdgeInsets.zero,
                title: Text('${record['title']}'),
                subtitle: Text(
                  _status(l, record['status']),
                ),
                trailing: const Icon(Icons.chevron_right),
                onTap: _busy
                    ? null
                    : () => _run(
                          repository,
                          () => repository.objective(
                            record['id'] as String,
                          ),
                        ),
              ),

            if (_offset > 0 || page['has_more'] == true)
              Wrap(
                alignment: WrapAlignment.center,
                crossAxisAlignment: WrapCrossAlignment.center,
                spacing: AppSpace.sm,
                runSpacing: AppSpace.sm,
                children: [
                  AppIconButton(
                    icon: Icons.chevron_left,
                    label: l.objPreviousPage,
                    onPressed: _offset > 0 && !_busy
                        ? () {
                            _offset -= _pageSize;
                            _reload(repository);
                          }
                        : null,
                  ),

                  Text(
                    l.objPage(_offset ~/ _pageSize + 1),
                  ),

                  AppIconButton(
                    icon: Icons.chevron_right,
                    label: l.objNextPage,
                    onPressed: page['has_more'] == true &&
                            !_busy
                        ? () {
                            _offset += _pageSize;
                            _reload(repository);
                          }
                        : null,
                  ),
                ],
              ),
          ],
        );
      },
    );
  }

  @override
  Widget build(BuildContext context) {
    final repository = ref.watch(
      managementRepositoryProvider,
    );

    final l = context.l10n;

    if (!identical(repository, _repository)) {
      _repository = repository;
      _selected = null;
      _offset = 0;
      _busy = false;

      _future = repository.supports('objective.list')
          ? repository.objectives(offset: _offset)
          : null;

      _notice = null;
      _error = null;
    }

    final selected = _selected;
    final notice = _notice;
    final error = _error;

    return SettingsSection(
      title: l.objTitle,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            l.objDescription,
            style: Theme.of(context).textTheme.bodySmall,
          ),

          const SizedBox(height: AppSpace.md),

          if (_future == null)
            Text(l.objRuntimeRequired)
          else if (selected == null)
            _list(repository)
          else
            _detail(repository, selected),

          if (_busy) ...[
            const SizedBox(height: AppSpace.md),
            AppLoading(label: l.objProcessing),
          ],

          if (notice != null) ...[
            const SizedBox(height: AppSpace.sm),
            AppStatus(
              label: _noticeText(l, notice),
              tone: StatusTone.success,
            ),
          ],

          if (error != null) ...[
            SettingsError(
              message: _errorText(error),
            ),
            TextButton(
              onPressed: _busy
                  ? null
                  : () => _reload(repository),
              child: Text(l.objReload),
            ),
          ],
        ],
      ),
    );
  }
}
