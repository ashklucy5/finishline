import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/native/workspace_api.dart';
import '../../design_system/components/controls.dart';
import '../../design_system/components/overlays.dart';
import '../../design_system/components/select.dart';
import '../../design_system/surfaces/glass_surface.dart';
import '../../design_system/tokens/geometry.dart';
import 'followup_grant.dart';

class ObjectiveFollowupPanel extends ConsumerWidget {
  const ObjectiveFollowupPanel({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final api = ref.watch(workspaceApiProvider);

    return GlassSurface(
      role: GlassRole.elevated,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            'Objective reassessment',
            style: Theme.of(context).textTheme.titleMedium,
          ),

          const SizedBox(height: AppSpace.sm),

          const Text(
            'Review eligible project changes or approaching '
            'deadlines. AI suggestions never modify approved '
            'projects automatically.',
          ),

          const SizedBox(height: AppSpace.md),

          AppButton(
            label: 'Review approved objectives',
            icon: Icons.insights_outlined,
            onPressed: api.supports('objective.followup.list')
                ? () {
                    AppOverlays.dialog<void>(
                      context: context,
                      dismissible: false,
                      child: const _FollowupDialog(),
                    );
                  }
                : null,
          ),
        ],
      ),
    );
  }
}

class _FollowupDialog extends ConsumerStatefulWidget {
  const _FollowupDialog();

  @override
  ConsumerState<_FollowupDialog> createState() => _FollowupDialogState();
}

class _FollowupDialogState extends ConsumerState<_FollowupDialog> {
  static const _pageSize = 20;

  final _model = TextEditingController();

  final _remaining = TextEditingController();

  List<Map<String, Object?>> _items = [];

  Map<String, Object?>? _review;

  String? _selected;

  String? _error;

  String? _message;

  String _provider = 'openrouter';

  int _offset = 0;

  bool _hasMore = false;

  bool _busy = false;

  bool _shareTasks = false;

  bool _shareDeadline = false;

  bool _consented = false;

  bool get _sharingChanged {
    final review = _review;

    if (review == null) {
      return false;
    }

    return _shareTasks != (review['share_task_changes'] == true) ||
        _shareDeadline != (review['share_deadline'] == true);
  }

  @override
  void initState() {
    super.initState();

    _loadPage(0);
  }

  @override
  void dispose() {
    _model.dispose();
    _remaining.dispose();

    super.dispose();
  }

  Map<String, Object?> _object(Object? value) {
    if (value is! Map) {
      throw const FormatException('Invalid objective response.');
    }

    return Map<String, Object?>.from(value);
  }

  Future<void> _run(Future<void> Function(WorkspaceApi api) action) async {
    if (_busy) {
      return;
    }

    final api = ref.read(workspaceApiProvider);

    setState(() {
      _busy = true;
      _error = null;
      _message = null;
    });

    try {
      await action(api);
    } catch (error) {
      if (mounted) {
        setState(() {
          _error = workspaceErrorMessage(error);
        });
      }
    } finally {
      if (mounted) {
        setState(() {
          _busy = false;
        });
      }
    }
  }

  Future<void> _loadPage(int offset) {
    return _run((api) async {
      final response = _object(
        await api.call('objective.followup.list', {
          'limit': _pageSize,
          'offset': offset,
        }),
      );

      final items = response['items'];

      if (items is! List) {
        throw const FormatException('Invalid approved objective catalogue.');
      }

      if (!mounted) {
        return;
      }

      setState(() {
        _selected = null;
        _review = null;
        _offset = offset;
        _items = [for (final item in items) _object(item)];

        _hasMore = response['has_more'] == true;
      });
    });
  }

  Future<void> _open(String id) {
    return _run((api) async {
      final review = _object(
        await api.call('objective.followup.review', {'id': id, 'kind': ''}),
      );

      if (!mounted) {
        return;
      }

      setState(() {
        _selected = id;
        _applyReview(review);
      });
    });
  }

  void _applyReview(Map<String, Object?> review) {
    _review = review;

    _shareTasks = review['share_task_changes'] == true;

    _shareDeadline = review['share_deadline'] == true;

    _consented = false;
  }

  Future<void> _saveSharing() {
    return _run((api) async {
      final current = _review!;

      await api.call('objective.followup.sharing', {
        'id': _selected!,
        'revision': current['revision'],
        'share_task_changes': _shareTasks,
        'share_deadline': _shareDeadline,
        'confirmed': true,
      });

      final refreshed = _object(
        await api.call('objective.followup.review', {
          'id': _selected!,
          'kind': '',
        }),
      );

      if (mounted) {
        setState(() {
          _applyReview(refreshed);
          _message = 'Sharing preferences saved.';
        });
      }
    });
  }

  Future<void> _reviewKind(String kind) {
    return _run((api) async {
      final result = _object(
        await api.call('objective.followup.review', {
          'id': _selected!,
          'kind': kind,
        }),
      );

      if (mounted) {
        setState(() {
          _applyReview(result);
        });
      }
    });
  }

  Future<void> _evaluate() {
    if (_sharingChanged || !_consented) {
      return Future<void>.value();
    }

    return _run((api) async {
      final current = _review!;

      final grant = FollowupGrant.create(
        provider: _provider,
        model: _model.text,
        remainingRequests: _remaining.text,
        confirmed: _consented,
        checkedAt: DateTime.now(),
      );

      setState(() {
        _consented = false;
      });

      await api.call('objective.followup.evaluate', {
        'id': _selected!,
        'revision': current['revision'],
        'kind': current['kind'],
        'request_digest': current['request_digest'],
        'confirmed': true,
        'grant': grant,
      });

      if (!mounted) {
        return;
      }

      setState(() {
        _message =
            'Suggestion received. '
            'The approved project has not been changed.';

        // Discard the previous consent and reviewed request.
        _review = {...current, 'shared_input': null};
      });

      final result = _object(
        await api.call('objective.followup.review', {
          'id': _selected!,
          'kind': '',
        }),
      );

      if (mounted) {
        setState(() {
          _applyReview(result);
        });
      }
    });
  }

  Widget _catalogue() {
    if (_items.isEmpty && !_busy) {
      return const Text('No approved objectives are available.');
    }

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final item in _items)
          ListTile(
            contentPadding: EdgeInsets.zero,
            title: Text(item['title'] as String),
            trailing: const Icon(Icons.chevron_right),
            onTap: _busy ? null : () => _open(item['id'] as String),
          ),

        Wrap(
          alignment: WrapAlignment.end,
          spacing: AppSpace.sm,
          runSpacing: AppSpace.sm,
          children: [
            AppButton(
              label: 'Previous',
              variant: AppButtonVariant.secondary,
              onPressed: _busy || _offset == 0
                  ? null
                  : () => _loadPage(_offset - _pageSize),
            ),

            AppButton(
              label: 'Next',
              variant: AppButtonVariant.secondary,
              onPressed: _busy || !_hasMore
                  ? null
                  : () => _loadPage(_offset + _pageSize),
            ),
          ],
        ),
      ],
    );
  }

  Widget _grantFields() {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        AppSelect<String>(
          label: 'Provider',
          value: _provider,
          options: FollowupGrant.providers,
          onChanged: (value) {
            if (_busy) {
              return;
            }

            setState(() {
              _provider = value;
              _consented = false;
            });
          },
        ),

        const SizedBox(height: AppSpace.sm),

        TextField(
          controller: _model,
          enabled: !_busy,
          decoration: const InputDecoration(labelText: 'Eligible free model'),
          onChanged: (_) {
            setState(() {
              _consented = false;
            });
          },
        ),

        const SizedBox(height: AppSpace.sm),

        TextField(
          controller: _remaining,
          enabled: !_busy,
          keyboardType: TextInputType.number,
          decoration: const InputDecoration(
            labelText: 'Remaining free requests',
          ),
          onChanged: (_) {
            setState(() {
              _consented = false;
            });
          },
        ),

        const SizedBox(height: AppSpace.sm),

        CheckboxListTile(
          contentPadding: EdgeInsets.zero,
          value: _consented,
          title: const Text(
            'I reviewed the information above, checked '
            'the selected model and my available free allocation, '
            'and authorize this provider request.',
          ),
          onChanged: _busy || _sharingChanged
              ? null
              : (value) {
                  setState(() {
                    _consented = value ?? false;
                  });
                },
        ),

        const SizedBox(height: AppSpace.sm),

        AppButton(
          label: 'Request suggestion',
          onPressed: _busy || !_consented || _sharingChanged ? null : _evaluate,
        ),
      ],
    );
  }

  Widget _objective() {
    final review = _review!;

    final sharedInput = review['shared_input'];
    final suggestion = review['last_suggestion'];

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        AppButton(
          label: 'Back to objectives',
          icon: Icons.arrow_back,
          variant: AppButtonVariant.secondary,
          onPressed: _busy ? null : () => _loadPage(_offset),
        ),

        const SizedBox(height: AppSpace.md),

        Text(
          review['title'] as String,
          style: Theme.of(context).textTheme.titleMedium,
        ),

        const SizedBox(height: AppSpace.md),

        SwitchListTile(
          contentPadding: EdgeInsets.zero,
          title: const Text('Share manually changed task facts'),
          value: _shareTasks,
          onChanged: _busy
              ? null
              : (value) {
                  setState(() {
                    _shareTasks = value;
                    _consented = false;
                  });
                },
        ),

        SwitchListTile(
          contentPadding: EdgeInsets.zero,
          title: const Text('Share the objective deadline'),
          value: _shareDeadline,
          onChanged: _busy
              ? null
              : (value) {
                  setState(() {
                    _shareDeadline = value;
                    _consented = false;
                  });
                },
        ),

        AppButton(
          label: 'Save sharing preferences',
          variant: AppButtonVariant.secondary,
          onPressed: !_busy && _sharingChanged ? _saveSharing : null,
        ),

        const SizedBox(height: AppSpace.md),

        Wrap(
          spacing: AppSpace.sm,
          runSpacing: AppSpace.sm,
          children: [
            AppButton(
              label: 'Review manual changes',
              variant: AppButtonVariant.secondary,
              onPressed:
                  _busy ||
                      _sharingChanged ||
                      review['manual_reassessment'] != true
                  ? null
                  : () => _reviewKind('manual_change'),
            ),

            AppButton(
              label: 'Review deadline',
              variant: AppButtonVariant.secondary,
              onPressed:
                  _busy ||
                      _sharingChanged ||
                      review['deadline_suggestion'] != true
                  ? null
                  : () => _reviewKind('deadline_suggestion'),
            ),

            AppButton(
              label: 'Refresh eligibility',
              variant: AppButtonVariant.secondary,
              onPressed: _busy || _sharingChanged
                  ? null
                  : () => _reviewKind(''),
            ),
          ],
        ),

        if (review['manual_reassessment'] != true &&
            review['deadline_suggestion'] != true)
          Padding(
            padding: const EdgeInsets.only(top: AppSpace.sm),
            child: Text(
              'No eligible changes or approaching deadlines '
              'are currently available.',
              style: Theme.of(context).textTheme.bodySmall,
            ),
          ),

        if (sharedInput != null) ...[
          const SizedBox(height: AppSpace.lg),

          Text(
            'Information to be sent',
            style: Theme.of(context).textTheme.titleMedium,
          ),

          const SizedBox(height: AppSpace.sm),

          SelectableText(
            const JsonEncoder.withIndent('  ').convert(sharedInput),
            style: Theme.of(context).textTheme.bodySmall,
          ),

          const SizedBox(height: AppSpace.md),

          _grantFields(),
        ],

        if (suggestion != null) ...[
          const SizedBox(height: AppSpace.lg),

          Text(
            'Previous suggestion',
            style: Theme.of(context).textTheme.titleMedium,
          ),

          const SizedBox(height: AppSpace.sm),

          const Text(
            'Saved as a suggestion only. '
            'This does not update the approved project.',
          ),

          const SizedBox(height: AppSpace.sm),

          SelectableText(
            const JsonEncoder.withIndent('  ').convert(suggestion),
            style: Theme.of(context).textTheme.bodySmall,
          ),
        ],
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    return PopScope<void>(
      canPop: !_busy,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        mainAxisSize: MainAxisSize.min,
        children: [
          Text(
            'Objective reassessment',
            style: Theme.of(context).textTheme.titleLarge,
          ),

          const SizedBox(height: AppSpace.md),

          if (_busy) ...[
            const LinearProgressIndicator(),

            const SizedBox(height: AppSpace.md),
          ],

          if (_error != null) ...[
            Text(_error!),

            const SizedBox(height: AppSpace.sm),
          ],

          if (_message != null) ...[
            Text(_message!),

            const SizedBox(height: AppSpace.sm),
          ],

          if (_selected == null)
            _catalogue()
          else if (_review != null)
            _objective(),

          const SizedBox(height: AppSpace.md),

          AppButton(
            label: 'Close',
            variant: AppButtonVariant.secondary,
            onPressed: _busy ? null : () => Navigator.of(context).pop(),
          ),
        ],
      ),
    );
  }
}
