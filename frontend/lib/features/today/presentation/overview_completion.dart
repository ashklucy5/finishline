import 'package:flutter/material.dart';

import '../../../core/native/workspace_api.dart';
import '../../../design_system/components/controls.dart';
import '../../../design_system/components/feedback.dart';
import '../../../design_system/localization/localization_extension.dart';
import '../../../design_system/tokens/geometry.dart';
import '../../workspace/application/workspace_repository.dart';
import '../../workspace/domain/workspace_record.dart';

class OverviewCompletion extends StatefulWidget {
  const OverviewCompletion({
    super.key,
    required this.repository,
    required this.task,
  });

  final WorkspaceRepository repository;

  final WorkspaceRecord task;

  @override
  State<OverviewCompletion> createState() {
    return _OverviewCompletionState();
  }
}

class _OverviewCompletionState extends State<OverviewCompletion> {
  late final Future<JsonObject> _review;

  final _explanation = TextEditingController();

  bool _busy = false;

  String? _error;

  @override
  void initState() {
    super.initState();

    _review = widget.repository.api
        .call(
          'task.completion_review',
          {'id': widget.task.id},
        )
        .then(jsonObject);
  }

  @override
  void dispose() {
    _explanation.dispose();

    super.dispose();
  }

  Future<void> _complete(String mode) async {
    if (_busy) {
      return;
    }

    final strings = context.l10n;

    final explanation = _explanation.text.trim();

    if (mode == 'with_exceptions' && explanation.isEmpty) {
      setState(() {
        _error = strings.overviewExceptionRequired;
      });

      return;
    }

    setState(() {
      _busy = true;
      _error = null;
    });

    try {
      await widget.repository.api.call(
        'task.complete',
        {
          ...widget.task.identity,
          'mode': mode,
          'explanation': mode == 'with_exceptions'
              ? explanation
              : '',
          'confirmed': true,
        },
      );

      if (!mounted) {
        return;
      }

      Navigator.of(context).pop(true);
    } catch (error) {
      if (!mounted) {
        return;
      }

      setState(() {
        _busy = false;
        _error = workspaceErrorMessage(error);
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final strings = context.l10n;

    return PopScope(
      canPop: !_busy,
      child: FutureBuilder<JsonObject>(
        future: _review,
        builder: (context, snapshot) {
          if (snapshot.connectionState != ConnectionState.done) {
            return AppLoading(label: strings.loading);
          }

          if (snapshot.hasError || snapshot.data == null) {
            return AppNotice(
              title: strings.overviewCompleteTask,
              message: strings.overviewActionFailed,
              actionLabel: strings.close,
              onAction: () => Navigator.of(context).pop(false),
            );
          }

          final review = snapshot.data!;

          final rawCompleted = review['completed_required_items'];

          final rawRequired = review['required_items'];

          final normal = review['can_complete_normally'] == true;

          final exceptions =
              review['can_complete_with_exceptions'] == true;

          if (rawCompleted is! int ||
              rawRequired is! int ||
              rawCompleted < 0 ||
              rawRequired < 0 ||
              rawCompleted > rawRequired) {
            return AppNotice(
              title: strings.overviewCompleteTask,
              message: strings.overviewActionFailed,
              actionLabel: strings.close,
              onAction: () => Navigator.of(context).pop(false),
            );
          }

          return Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Text(
                strings.overviewCompleteTask,
                style: Theme.of(context).textTheme.titleLarge,
              ),
              const SizedBox(height: AppSpace.sm),
              Text(
                widget.task.title,
                style: Theme.of(context).textTheme.titleMedium,
              ),
              const SizedBox(height: AppSpace.md),
              Text(
                strings.overviewCriteria(
                  rawCompleted,
                  rawRequired,
                ),
              ),
              const SizedBox(height: AppSpace.md),
              if (!normal && !exceptions) ...[
                Text(strings.overviewCompletionUnavailable),
                const SizedBox(height: AppSpace.md),
              ],
              if (exceptions) ...[
                AppTextField(
                  label: strings.overviewExceptionReason,
                  controller: _explanation,
                  enabled: !_busy,
                ),
                const SizedBox(height: AppSpace.md),
              ],
              if (_error != null) ...[
                AppNotice(
                  title: strings.overviewCompleteTask,
                  message: _error!,
                ),
                const SizedBox(height: AppSpace.md),
              ],
              if (_busy)
                AppLoading(label: strings.loading)
              else
                Wrap(
                  spacing: AppSpace.sm,
                  runSpacing: AppSpace.sm,
                  children: [
                    if (normal)
                      AppButton(
                        label: strings.overviewConfirmCompletion,
                        onPressed: () => _complete('normal'),
                      ),
                    if (exceptions)
                      AppButton(
                        label: strings.overviewCompleteWithExceptions,
                        onPressed: () => _complete(
                          'with_exceptions',
                        ),
                      ),
                    AppButton(
                      label: strings.cancel,
                      variant: AppButtonVariant.secondary,
                      onPressed: () {
                        Navigator.of(context).pop(false);
                      },
                    ),
                  ],
                ),
            ],
          );
        },
      ),
    );
  }
}
