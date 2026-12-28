import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/configuration/time_zone_preferences.dart';
import '../../core/native/workspace_api.dart';
import '../../design_system/components/controls.dart';
import '../../design_system/components/feedback.dart';
import '../../design_system/tokens/geometry.dart';
import '../workspace/application/workspace_changes.dart';
import '../workspace/domain/workspace_record.dart';
import 'management_repository.dart';
import 'objective_dialogs.dart';
import 'settings_components.dart';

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
  String? _error;
  String? _notice;

  void _reload(ManagementRepository repository) {
    setState(() {
      _selected = null;
      _future = repository.objectives(offset: _offset);
      _error = null;
      _notice = null;
    });
  }

  Future<void> _run(
    ManagementRepository repository,
    Future<JsonObject> Function() operation, {
    String? success,
    bool workspaceChanged = false,
  }) async {
    if (_busy) return;

    setState(() {
      _busy = true;
      _error = null;
      _notice = null;
    });

    try {
      final result = await operation();

      if (!mounted || !identical(repository, _repository)) {
        return;
      }

      if (workspaceChanged) {
        ref.read(workspaceChangesProvider.notifier).changed();
      }

      setState(() {
        _selected = result;
        _notice = success;
        _future = repository.objectives(offset: _offset);
      });
    } catch (error) {
      if (mounted) {
        setState(() {
          _error = workspaceErrorMessage(error);
        });
      }
    } finally {
      if (mounted) {
        setState(() => _busy = false);
      }
    }
  }

  Future<void> _create(ManagementRepository repository) async {
    final input = await settingsOverlay<JsonObject>(
      context,
      ObjectiveCreateDialog(timezone: TimeZoneScope.defaultOf(context)),
    );

    if (!mounted || input == null) return;

    await _run(
      repository,
      () => repository.createObjective(input),
      success: 'Objective saved locally.',
    );
  }

  Future<void> _evaluate(
    ManagementRepository repository,
    JsonObject review,
  ) async {
    if (_busy) return;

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

      final configured = managementRecords(configuration['providers']);

      final order = (configuration['order'] as List).cast<String>();

      final eligible = [
        for (final provider in order)
          if (configured.any(
            (entry) =>
                entry['provider'] == provider && entry['configured'] == true,
          ))
            provider,
      ];

      if (eligible.isEmpty) {
        throw const FormatException(
          'Add an API key and enable a provider first.',
        );
      }

      final grant = await settingsOverlay<JsonObject>(
        context,
        ObjectiveGrantDialog(providers: eligible),
      );

      if (!mounted || grant == null || !identical(repository, _repository)) {
        return;
      }

      final proposal = await repository.evaluate(review, [grant]);

      if (mounted && identical(repository, _repository)) {
        setState(() {
          _selected = proposal;
          _notice = 'Evaluation received. Review the proposal.';
        });
      }
    } catch (error) {
      if (mounted) {
        setState(() {
          _error = workspaceErrorMessage(error);
        });
      }
    } finally {
      if (mounted) {
        setState(() => _busy = false);
      }
    }
  }

  Future<void> _approve(
    ManagementRepository repository,
    JsonObject review,
    JsonObject route,
  ) async {
    final confirmed = await confirmSettingsAction(
      context,
      title: 'Approve ${route['label']}?',
      message:
          'The native engine will validate the reviewed proposal, '
          'revision and selected route before creating canonical '
          'project work. Approval does not make another AI request.',
      confirmLabel: 'Approve proposal',
    );

    if (!mounted || !confirmed) return;

    await _run(
      repository,
      () => repository.approve(review, route['id'] as String),
      success: 'Proposal approved and committed.',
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

    if (!mounted || reason == null) return;

    await _run(
      repository,
      () => repository.reject(review, reason),
      success: 'Objective rejected.',
    );
  }

  Widget _disclosure(JsonObject review) {
    final input = review['shared_input'];

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          'Review data before sharing',
          style: Theme.of(context).textTheme.titleSmall,
        ),
        const SizedBox(height: AppSpace.xs),
        Text(
          'Only the provider-facing data shown here will be included '
          'from this reviewed objective. API evaluation is optional.',
          style: Theme.of(context).textTheme.bodySmall,
        ),
        ExpansionTile(
          key: ValueKey('objective-disclosure-${review['revision']}'),
          initiallyExpanded: true,
          tilePadding: EdgeInsets.zero,
          title: const Text('Data to be shared'),
          children: [
            SelectableText(
              const JsonEncoder.withIndent('  ').convert(input),
              style: Theme.of(context).textTheme.bodySmall,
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
    final plan = jsonObject(proposal['plan']);

    final actions = managementRecords(plan['actions']);
    final routes = managementRecords(plan['routes']);
    final risks = managementRecords(plan['risks']);

    final canApprove =
        review['status'] == 'open' && review['proposal_digest'] != null;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const SizedBox(height: AppSpace.md),
        Text(
          'Proposed outcome',
          style: Theme.of(context).textTheme.titleMedium,
        ),
        const SizedBox(height: AppSpace.sm),
        Text('${plan['outcome']}'),
        if (plan['evidence'] != null) ...[
          const SizedBox(height: AppSpace.sm),
          Text('Completion evidence: ${plan['evidence']}'),
        ],
        const SizedBox(height: AppSpace.md),
        Text('Proposed actions', style: Theme.of(context).textTheme.titleSmall),
        for (final action in actions)
          ListTile(
            contentPadding: EdgeInsets.zero,
            leading: const Icon(Icons.circle_outlined),
            title: Text('${action['title']}'),
            subtitle: Text('${action['completion_evidence'] ?? ''}'),
          ),
        if (risks.isNotEmpty) ...[
          const SizedBox(height: AppSpace.md),
          Text('Risks', style: Theme.of(context).textTheme.titleSmall),
          for (final risk in risks)
            ListTile(
              contentPadding: EdgeInsets.zero,
              leading: const Icon(Icons.warning_amber_rounded),
              title: Text('${risk['description']}'),
              subtitle: Text('${risk['mitigation'] ?? ''}'),
            ),
        ],
        const SizedBox(height: AppSpace.md),
        Text('Available routes', style: Theme.of(context).textTheme.titleSmall),
        const SizedBox(height: AppSpace.sm),
        for (final route in routes)
          Padding(
            padding: const EdgeInsets.only(bottom: AppSpace.sm),
            child: SettingsSection(
              title: '${route['label']}',
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Text('${route['rationale']}'),
                  const SizedBox(height: AppSpace.md),
                  if (route['tradeoffs'] is Map<String, dynamic>)
                    for (final entry in jsonObject(route['tradeoffs']).entries)
                      Padding(
                        padding: const EdgeInsets.only(bottom: AppSpace.xs),
                        child: Text('${entry.key}: ${entry.value}'),
                      ),
                  if (canApprove && repository.supports('objective.approve'))
                    AppButton(
                      label: 'Approve this route',
                      onPressed: _busy
                          ? null
                          : () => _approve(repository, review, route),
                    ),
                ],
              ),
            ),
          ),
        ExpansionTile(
          tilePadding: EdgeInsets.zero,
          title: const Text('Complete proposal details'),
          children: [
            SelectableText(
              const JsonEncoder.withIndent('  ').convert(proposal),
              style: Theme.of(context).textTheme.bodySmall,
            ),
          ],
        ),
      ],
    );
  }

  Widget _detail(ManagementRepository repository, JsonObject review) {
    final open = review['status'] == 'open';
    final hasProposal = review['proposal'] != null;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Align(
          alignment: Alignment.centerLeft,
          child: AppButton(
            label: 'Back to objectives',
            icon: Icons.arrow_back,
            variant: AppButtonVariant.secondary,
            onPressed: _busy ? null : () => _reload(repository),
          ),
        ),
        const SizedBox(height: AppSpace.md),
        Text(
          '${review['title']}',
          style: Theme.of(context).textTheme.titleLarge,
        ),
        const SizedBox(height: AppSpace.sm),
        AppStatus(
          label: '${review['status']}',
          tone: review['status'] == 'approved'
              ? StatusTone.success
              : StatusTone.neutral,
        ),
        const SizedBox(height: AppSpace.md),
        Text('Revision ${review['revision']}'),
        const SizedBox(height: AppSpace.md),
        if (open && !hasProposal) ...[
          _disclosure(review),
          const SizedBox(height: AppSpace.md),
          AppButton(
            label: 'Review API allowance and evaluate',
            icon: Icons.psychology_outlined,
            onPressed: _busy || !repository.supports('objective.evaluate')
                ? null
                : () => _evaluate(repository, review),
          ),
        ],
        if (hasProposal)
          _proposal(repository, review, jsonObject(review['proposal'])),
        if (open && repository.supports('objective.reject')) ...[
          const SizedBox(height: AppSpace.md),
          AppButton(
            label: 'Reject draft',
            variant: AppButtonVariant.secondary,
            onPressed: _busy ? null : () => _reject(repository, review),
          ),
        ],
        if (review['project_id'] != null) ...[
          const SizedBox(height: AppSpace.md),
          const AppStatus(
            label: 'Project work created',
            tone: StatusTone.success,
          ),
          const Text(
            'Open the project map or workspace to review '
            'the approved work.',
          ),
        ],
      ],
    );
  }

  Widget _list(ManagementRepository repository) {
    return FutureBuilder<JsonObject>(
      future: _future,
      builder: (context, snapshot) {
        if (snapshot.connectionState != ConnectionState.done) {
          return const AppLoading(label: 'Loading local objectives');
        }

        if (snapshot.hasError) {
          return AppNotice(
            title: 'Objectives unavailable',
            message: workspaceErrorMessage(snapshot.error),
            actionLabel: 'Retry',
            onAction: () => _reload(repository),
          );
        }

        final page = snapshot.data!;

        final records = managementRecords(page['records']);

        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            AppButton(
              label: 'Create objective draft',
              icon: Icons.add,
              onPressed: _busy || !repository.supports('objective.create')
                  ? null
                  : () => _create(repository),
            ),
            const SizedBox(height: AppSpace.md),
            if (records.isEmpty)
              const AppNotice(
                title: 'No saved objectives',
                message:
                    'Create an objective when you want '
                    'optional AI-assisted planning.',
              ),
            for (final record in records)
              ListTile(
                contentPadding: EdgeInsets.zero,
                title: Text('${record['title']}'),
                subtitle: Text('${record['status']}'),
                trailing: const Icon(Icons.chevron_right),
                onTap: _busy
                    ? null
                    : () => _run(
                        repository,
                        () => repository.objective(record['id'] as String),
                      ),
              ),
            if (_offset > 0 || page['has_more'] == true)
              Wrap(
                alignment: WrapAlignment.center,
                children: [
                  AppIconButton(
                    icon: Icons.chevron_left,
                    label: 'Previous page',
                    onPressed: _offset > 0 && !_busy
                        ? () {
                            _offset -= _pageSize;
                            _reload(repository);
                          }
                        : null,
                  ),
                  Text('Page ${_offset ~/ _pageSize + 1}'),
                  AppIconButton(
                    icon: Icons.chevron_right,
                    label: 'Next page',
                    onPressed: page['has_more'] == true && !_busy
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
    final repository = ref.watch(managementRepositoryProvider);

    if (!identical(repository, _repository)) {
      _repository = repository;
      _selected = null;
      _offset = 0;
      _future = repository.supports('objective.list')
          ? repository.objectives(offset: _offset)
          : null;
      _notice = null;
      _error = null;
    }

    final selected = _selected;

    return SettingsSection(
      title: 'AI-assisted objectives',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            'Create a local draft, review the information '
            'to be shared, and explicitly approve any '
            'proposed work.',
            style: Theme.of(context).textTheme.bodySmall,
          ),
          const SizedBox(height: AppSpace.md),
          if (_future == null)
            const Text(
              'Connect the updated native runtime '
              'to access objective evaluation.',
            )
          else if (selected == null)
            _list(repository)
          else
            _detail(repository, selected),
          if (_busy) ...[
            const SizedBox(height: AppSpace.md),
            const AppLoading(label: 'Completing objective operation'),
          ],
          if (_notice != null) ...[
            const SizedBox(height: AppSpace.sm),
            AppStatus(label: _notice!, tone: StatusTone.success),
          ],
          if (_error != null) ...[
            SettingsError(message: _error!),
            TextButton(
              onPressed: _busy ? null : () => _reload(repository),
              child: const Text('Reload current state'),
            ),
          ],
        ],
      ),
    );
  }
}
