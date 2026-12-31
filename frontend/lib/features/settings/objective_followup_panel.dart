import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../core/native/workspace_api.dart';
import '../../design_system/components/controls.dart';
import '../../design_system/components/overlays.dart';
import '../../design_system/components/select.dart';
import '../../design_system/localization/localization_extension.dart';
import '../../design_system/surfaces/glass_surface.dart';
import '../../design_system/tokens/geometry.dart';
import 'followup_grant.dart';
import 'settings_components.dart';

enum _FollowupNotice {
  sharingSaved,
  received,
}

enum _FollowupFailure {
  invalidResponse,
  allocation,
  model,
}

class ObjectiveFollowupPanel extends ConsumerWidget {
  const ObjectiveFollowupPanel({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final api = ref.watch(workspaceApiProvider);
    final l = context.l10n;

    return GlassSurface(
      role: GlassRole.elevated,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            l.reassessTitle,
            style: Theme.of(context).textTheme.titleMedium,
          ),

          const SizedBox(height: AppSpace.sm),

          Text(l.reassessDescription),

          const SizedBox(height: AppSpace.md),

          AppButton(
            key: const ValueKey('followup-open'),
            label: l.reassessReview,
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
  ConsumerState<_FollowupDialog> createState() =>
      _FollowupDialogState();
}

class _FollowupDialogState
    extends ConsumerState<_FollowupDialog> {
  static const _pageSize = 20;

  final _model = TextEditingController();
  final _remaining = TextEditingController();

  List<Map<String, Object?>> _items = [];
  Map<String, Object?>? _review;

  String? _selected;
  Object? _error;
  _FollowupNotice? _notice;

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

    return _shareTasks !=
            (review['share_task_changes'] == true) ||
        _shareDeadline !=
            (review['share_deadline'] == true);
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

  String _errorText(Object error) {
    final l = context.l10n;

    if (error is _FollowupFailure) {
      return switch (error) {
        _FollowupFailure.invalidResponse =>
          l.reassessInvalidResponse,
        _FollowupFailure.allocation =>
          l.reassessInvalidAllocation,
        _FollowupFailure.model =>
          l.reassessInvalidModel,
      };
    }

    return localizedSettingsError(context, error);
  }

  String _noticeText(_FollowupNotice notice) {
    final l = context.l10n;

    return switch (notice) {
      _FollowupNotice.sharingSaved =>
        l.reassessSharingSaved,
      _FollowupNotice.received =>
        l.reassessReceived,
    };
  }

  Map<String, Object?> _object(Object? value) {
    if (value is! Map) {
      throw _FollowupFailure.invalidResponse;
    }

    if (value.keys.any((key) => key is! String)) {
      throw _FollowupFailure.invalidResponse;
    }

    return Map<String, Object?>.from(value);
  }

  Future<void> _run(
    Future<void> Function(WorkspaceApi api) action,
  ) async {
    if (_busy) {
      return;
    }

    final api = ref.read(workspaceApiProvider);

    setState(() {
      _busy = true;
      _error = null;
      _notice = null;
    });

    try {
      await action(api);
    } catch (error) {
      if (mounted) {
        setState(() {
          _error = error;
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
        await api.call(
          'objective.followup.list',
          {
            'limit': _pageSize,
            'offset': offset,
          },
        ),
      );

      final items = response['items'];

      if (items is! List) {
        throw _FollowupFailure.invalidResponse;
      }

      final records = [
        for (final item in items) _object(item),
      ];

      if (records.any(
        (record) =>
            record['id'] is! String ||
            record['title'] is! String,
      )) {
        throw _FollowupFailure.invalidResponse;
      }

      if (!mounted) {
        return;
      }

      setState(() {
        _selected = null;
        _review = null;
        _offset = offset;
        _items = records;
        _hasMore = response['has_more'] == true;
        _consented = false;
      });
    });
  }

  Future<void> _open(String id) {
    return _run((api) async {
      final review = _object(
        await api.call(
          'objective.followup.review',
          {
            'id': id,
            'kind': '',
          },
        ),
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
    if (_busy ||
        !_sharingChanged ||
        _review == null ||
        _selected == null) {
      return Future<void>.value();
    }

    return _run((api) async {
      final current = _review!;

      await api.call(
        'objective.followup.sharing',
        {
          'id': _selected!,
          'revision': current['revision'],
          'share_task_changes': _shareTasks,
          'share_deadline': _shareDeadline,
          'confirmed': true,
        },
      );

      if (!mounted) {
        return;
      }

      setState(() {
        _consented = false;
        _review = {
          ...current,
          'shared_input': null,
        };
      });

      final refreshed = _object(
        await api.call(
          'objective.followup.review',
          {
            'id': _selected!,
            'kind': '',
          },
        ),
      );

      if (mounted) {
        setState(() {
          _applyReview(refreshed);
          _notice = _FollowupNotice.sharingSaved;
        });
      }
    });
  }

  Future<void> _reviewKind(String kind) {
    if (_busy ||
        _sharingChanged ||
        _selected == null) {
      return Future<void>.value();
    }

    return _run((api) async {
      final result = _object(
        await api.call(
          'objective.followup.review',
          {
            'id': _selected!,
            'kind': kind,
          },
        ),
      );

      if (mounted) {
        setState(() {
          _applyReview(result);
        });
      }
    });
  }

  Future<void> _evaluate() {
    final current = _review;

    if (_busy ||
        _sharingChanged ||
        !_consented ||
        current == null ||
        current['shared_input'] == null ||
        _selected == null) {
      return Future<void>.value();
    }

    return _run((api) async {
      late final Map<String, Object?> grant;

      try {
        grant = FollowupGrant.create(
          provider: _provider,
          model: _model.text,
          remainingRequests: _remaining.text,
          confirmed: _consented,
          checkedAt: DateTime.now(),
        );
      } on FormatException {
        if (_provider == 'openrouter' &&
            _model.text.trim().isNotEmpty &&
            !_model.text.trim().endsWith(':free')) {
          throw _FollowupFailure.model;
        }

        throw _FollowupFailure.allocation;
      }

      setState(() {
        _consented = false;
      });

      await api.call(
        'objective.followup.evaluate',
        {
          'id': _selected!,
          'revision': current['revision'],
          'kind': current['kind'],
          'request_digest': current['request_digest'],
          'confirmed': true,
          'grant': grant,
        },
      );

      if (!mounted) {
        return;
      }

      setState(() {
        _notice = _FollowupNotice.received;

        // The request has already been consumed.
        _review = {
          ...current,
          'shared_input': null,
        };
      });

      final result = _object(
        await api.call(
          'objective.followup.review',
          {
            'id': _selected!,
            'kind': '',
          },
        ),
      );

      if (mounted) {
        setState(() {
          _applyReview(result);
        });
      }
    });
  }

  Widget _catalogue() {
    final l = context.l10n;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (_items.isEmpty && !_busy && _error == null)
          Text(l.reassessEmpty),

        for (final item in _items)
          ListTile(
            key: ValueKey(
              'followup-record-${item['id']}',
            ),
            contentPadding: EdgeInsets.zero,
            title: Text(item['title'] as String),
            trailing: const Icon(Icons.chevron_right),
            onTap: _busy
                ? null
                : () => _open(item['id'] as String),
          ),

        if (_items.isNotEmpty || _offset > 0 || _hasMore)
          Wrap(
            alignment: WrapAlignment.end,
            spacing: AppSpace.sm,
            runSpacing: AppSpace.sm,
            children: [
              AppButton(
                label: l.planPrevious,
                variant: AppButtonVariant.secondary,
                onPressed: _busy || _offset == 0
                    ? null
                    : () => _loadPage(
                          _offset - _pageSize,
                        ),
              ),

              AppButton(
                label: l.planNext,
                variant: AppButtonVariant.secondary,
                onPressed: _busy || !_hasMore
                    ? null
                    : () => _loadPage(
                          _offset + _pageSize,
                        ),
              ),
            ],
          ),

        if (_error != null && _items.isEmpty)
          AppButton(
            label: l.retry,
            variant: AppButtonVariant.secondary,
            onPressed: _busy
                ? null
                : () => _loadPage(_offset),
          ),
      ],
    );
  }

  Widget _grantFields() {
    final l = context.l10n;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        AppSelect<String>(
          label: l.objProvider,
          value: _provider,
          options: FollowupGrant.providers,
          onChanged: (value) {
            if (_busy) {
              return;
            }

            setState(() {
              _provider = value;
              _consented = false;
              _error = null;
            });
          },
        ),

        const SizedBox(height: AppSpace.sm),

        TextField(
          key: const ValueKey('followup-model'),
          controller: _model,
          enabled: !_busy,
          decoration: InputDecoration(
            labelText: l.reassessModel,
          ),
          onChanged: (_) {
            setState(() {
              _consented = false;
              _error = null;
            });
          },
        ),

        const SizedBox(height: AppSpace.sm),

        TextField(
          key: const ValueKey('followup-remaining'),
          controller: _remaining,
          enabled: !_busy,
          keyboardType: TextInputType.number,
          decoration: InputDecoration(
            labelText: l.reassessRemaining,
          ),
          onChanged: (_) {
            setState(() {
              _consented = false;
              _error = null;
            });
          },
        ),

        const SizedBox(height: AppSpace.sm),

        CheckboxListTile(
          key: const ValueKey('followup-consent'),
          contentPadding: EdgeInsets.zero,
          value: _consented,
          title: Text(l.reassessConsent),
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
          key: const ValueKey('followup-request'),
          label: l.reassessRequest,
          onPressed: _busy ||
                  !_consented ||
                  _sharingChanged
              ? null
              : _evaluate,
        ),
      ],
    );
  }

  Widget _objective() {
    final l = context.l10n;
    final theme = Theme.of(context).textTheme;

    final review = _review!;
    final sharedInput = review['shared_input'];
    final suggestion = review['last_suggestion'];

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        AppButton(
          label: l.objBack,
          icon: Icons.arrow_back,
          variant: AppButtonVariant.secondary,
          onPressed: _busy
              ? null
              : () => _loadPage(_offset),
        ),

        const SizedBox(height: AppSpace.md),

        Text(
          '${review['title'] ?? l.unknown}',
          style: theme.titleMedium,
        ),

        const SizedBox(height: AppSpace.md),

        SwitchListTile(
          key: const ValueKey('followup-share-tasks'),
          contentPadding: EdgeInsets.zero,
          title: Text(l.reassessShareTasks),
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
          key: const ValueKey('followup-share-deadline'),
          contentPadding: EdgeInsets.zero,
          title: Text(l.reassessShareDeadline),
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
          key: const ValueKey('followup-save-sharing'),
          label: l.reassessSaveSharing,
          variant: AppButtonVariant.secondary,
          onPressed: !_busy && _sharingChanged
              ? _saveSharing
              : null,
        ),

        const SizedBox(height: AppSpace.md),

        Wrap(
          spacing: AppSpace.sm,
          runSpacing: AppSpace.sm,
          children: [
            AppButton(
              key: const ValueKey('followup-review-manual'),
              label: l.reassessManual,
              variant: AppButtonVariant.secondary,
              onPressed: _busy ||
                      _sharingChanged ||
                      review['manual_reassessment'] != true
                  ? null
                  : () => _reviewKind('manual_change'),
            ),

            AppButton(
              key: const ValueKey('followup-review-deadline'),
              label: l.reassessDeadline,
              variant: AppButtonVariant.secondary,
              onPressed: _busy ||
                      _sharingChanged ||
                      review['deadline_suggestion'] != true
                  ? null
                  : () => _reviewKind('deadline_suggestion'),
            ),

            AppButton(
              label: l.reassessRefresh,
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
            padding: const EdgeInsets.only(
              top: AppSpace.sm,
            ),
            child: Text(
              l.reassessUnavailable,
              style: theme.bodySmall,
            ),
          ),

        if (sharedInput != null) ...[
          const SizedBox(height: AppSpace.lg),

          Text(
            l.reassessInformation,
            style: theme.titleMedium,
          ),

          const SizedBox(height: AppSpace.sm),

          SelectableText(
            const JsonEncoder.withIndent('  ')
                .convert(sharedInput),
            style: theme.bodySmall,
          ),

          const SizedBox(height: AppSpace.md),

          _grantFields(),
        ],

        if (suggestion != null) ...[
          const SizedBox(height: AppSpace.lg),

          Text(
            l.reassessPrevious,
            style: theme.titleMedium,
          ),

          const SizedBox(height: AppSpace.sm),

          Text(l.reassessPreviousDescription),

          const SizedBox(height: AppSpace.sm),

          SelectableText(
            const JsonEncoder.withIndent('  ')
                .convert(suggestion),
            style: theme.bodySmall,
          ),
        ],
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;
    final error = _error;
    final notice = _notice;

    return PopScope<void>(
      canPop: !_busy,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        mainAxisSize: MainAxisSize.min,
        children: [
          Text(
            l.reassessTitle,
            style: Theme.of(context).textTheme.titleLarge,
          ),

          const SizedBox(height: AppSpace.md),

          if (_busy) ...[
            const LinearProgressIndicator(),
            const SizedBox(height: AppSpace.md),
          ],

          if (error != null) ...[
            SettingsError(
              message: _errorText(error),
            ),
            const SizedBox(height: AppSpace.sm),
          ],

          if (notice != null) ...[
            Semantics(
              liveRegion: true,
              child: Text(_noticeText(notice)),
            ),
            const SizedBox(height: AppSpace.sm),
          ],

          if (_selected == null)
            _catalogue()
          else if (_review != null)
            _objective(),

          const SizedBox(height: AppSpace.md),

          AppButton(
            label: l.close,
            variant: AppButtonVariant.secondary,
            onPressed: _busy
                ? null
                : () => Navigator.of(context).pop(),
          ),
        ],
      ),
    );
  }
}
