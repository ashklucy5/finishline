import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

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

class _OverviewCompletionState
    extends State<OverviewCompletion>
    with WidgetsBindingObserver {
  late Future<JsonObject> _review;

  final TextEditingController _explanation =
      TextEditingController();

  final FocusNode _reasonFocus = FocusNode();

  final GlobalKey _reasonKey = GlobalKey();

  bool _busy = false;

  bool _focusRequested = false;

  bool _hasReason = false;

  String? _error;

  bool get _chinese {
    return Localizations.localeOf(context)
            .languageCode ==
        'zh';
  }

  String _tr(String english, String chinese) {
    return _chinese ? chinese : english;
  }

  @override
  void initState() {
    super.initState();

    WidgetsBinding.instance.addObserver(this);

    _explanation.addListener(
      _onExplanationChanged,
    );

    _reasonFocus.addListener(
      _onFocusChanged,
    );

    _review = _loadReview();
  }

  Future<JsonObject> _loadReview() async {
    final result = await widget.repository.api.call(
      'task.completion_review',
      {
        'id': widget.task.id,
      },
    );

    return jsonObject(result);
  }

  void _retryReview() {
    if (_busy) {
      return;
    }

    setState(() {
      _error = null;

      _focusRequested = false;

      _review = _loadReview();
    });
  }

  void _onExplanationChanged() {
    if (!mounted) {
      return;
    }

    final hasReason =
        _explanation.text.trim().isNotEmpty;

    if (_hasReason == hasReason &&
        _error == null) {
      return;
    }

    setState(() {
      _hasReason = hasReason;

      _error = null;
    });
  }

  void _onFocusChanged() {
    if (_reasonFocus.hasFocus) {
      _keepReasonVisible();
    }
  }

  @override
  void didChangeMetrics() {
    if (!mounted || !_reasonFocus.hasFocus) {
      return;
    }

    _keepReasonVisible();
  }

  void _keepReasonVisible() {
    WidgetsBinding.instance.addPostFrameCallback(
      (_) {
        if (!mounted ||
            !_reasonFocus.hasFocus) {
          return;
        }

        final fieldContext =
            _reasonKey.currentContext;

        if (fieldContext == null) {
          return;
        }

        Scrollable.ensureVisible(
          fieldContext,
          alignment: .35,
          duration: Duration.zero,
        );
      },
    );
  }

  void _requestReasonFocus() {
    if (_focusRequested || _busy) {
      return;
    }

    _focusRequested = true;

    WidgetsBinding.instance.addPostFrameCallback(
      (_) {
        if (!mounted || _busy) {
          return;
        }

        if (_reasonKey.currentContext == null) {
          return;
        }

        _reasonFocus.requestFocus();

        _keepReasonVisible();
      },
    );
  }

  Future<void> _pasteReason() async {
    if (_busy) {
      return;
    }

    try {
      final clipboard = await Clipboard.getData(
        Clipboard.kTextPlain,
      );

      if (!mounted || _busy) {
        return;
      }

      final text = clipboard?.text;

      if (text == null || text.trim().isEmpty) {
        setState(() {
          _error = _tr(
            'There is nothing to paste.',
            '剪贴板中没有可粘贴的内容。',
          );
        });

        return;
      }

      final current = _explanation.value;

      final selection = current.selection;

      final start = selection.isValid
          ? selection.start
          : current.text.length;

      final end = selection.isValid
          ? selection.end
          : current.text.length;

      final updated = current.text.replaceRange(
        start,
        end,
        text,
      );

      _explanation.value = TextEditingValue(
        text: updated,
        selection: TextSelection.collapsed(
          offset: start + text.length,
        ),
      );

      _reasonFocus.requestFocus();

      _keepReasonVisible();
    } catch (_) {
      if (!mounted) {
        return;
      }

      setState(() {
        _error = _tr(
          'Could not paste the text. '
          'Please type your reason.',
          '无法粘贴内容，请手动输入原因。',
        );
      });
    }
  }

  Future<void> _complete(String mode) async {
    if (_busy) {
      return;
    }

    final reason = _explanation.text.trim();

    final withExceptions =
        mode == 'with_exceptions';

    if (withExceptions && reason.isEmpty) {
      setState(() {
        _error = _tr(
          'Please enter a reason.',
          '请输入原因。',
        );
      });

      _reasonFocus.requestFocus();

      _keepReasonVisible();

      return;
    }

    if (!widget.repository.supports(
      'task.complete',
    )) {
      setState(() {
        _error = _tr(
          'Task completion is currently unavailable.',
          '目前无法完成任务。',
        );
      });

      return;
    }

    _reasonFocus.unfocus();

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
          'explanation':
              withExceptions ? reason : '',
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

  void _cancel() {
    if (_busy) {
      return;
    }

    _reasonFocus.unfocus();

    Navigator.of(context).pop(false);
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);

    _explanation.removeListener(
      _onExplanationChanged,
    );

    _reasonFocus.removeListener(
      _onFocusChanged,
    );

    _reasonFocus.dispose();

    _explanation.dispose();

    super.dispose();
  }

  Widget _progressSummary({
    required int completed,
    required int requiredItems,
  }) {
    final theme = Theme.of(context);

    final dark =
        theme.brightness == Brightness.dark;

    final remaining = requiredItems - completed;

    final complete = remaining == 0;

    final color = complete
        ? dark
            ? const Color(0xFF91E5AD)
            : const Color(0xFF287748)
        : dark
            ? const Color(0xFFEAC16E)
            : const Color(0xFF956311);

    final progress = requiredItems == 0
        ? 1.0
        : completed / requiredItems;

    final message = requiredItems == 0
        ? _tr(
            'No checklist items are required.',
            '没有必须完成的检查项。',
          )
        : complete
            ? _tr(
                'All required items are finished.',
                '所有必需项目均已完成。',
              )
            : _tr(
                '$completed of $requiredItems '
                'required items finished.',
                '已完成 $completed/$requiredItems 个必需项目。',
              );

    return Container(
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: color.withValues(
          alpha: dark ? .08 : .065,
        ),
        borderRadius: BorderRadius.circular(16),
        border: Border.all(
          color: color.withValues(
            alpha: dark ? .22 : .18,
          ),
        ),
      ),
      child: Column(
        crossAxisAlignment:
            CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Icon(
                complete
                    ? Icons.check_circle_outline_rounded
                    : Icons.pending_actions_rounded,
                size: 20,
                color: color,
              ),

              const SizedBox(width: 10),

              Expanded(
                child: Text(
                  message,
                  style: theme.textTheme.bodyMedium,
                ),
              ),
            ],
          ),

          if (requiredItems > 0) ...[
            const SizedBox(height: 12),

            ClipRRect(
              borderRadius:
                  BorderRadius.circular(12),
              child: LinearProgressIndicator(
                value: progress,
                minHeight: 5,
                backgroundColor: color.withValues(
                  alpha: .16,
                ),
                valueColor:
                    AlwaysStoppedAnimation<Color>(
                  color,
                ),
              ),
            ),
          ],
        ],
      ),
    );
  }

  Widget _reasonField({
    required int remaining,
  }) {
    final theme = Theme.of(context);

    final dark =
        theme.brightness == Brightness.dark;

    final accent = dark
        ? const Color(0xFFB4DD91)
        : const Color(0xFF537C42);

    final description = remaining == 1
        ? _tr(
            'One required item is still unfinished. '
            'You can finish this task now by explaining why.',
            '还有一个必需项目未完成。'
                '说明原因后，仍可完成此任务。',
          )
        : _tr(
            '$remaining required items are still unfinished. '
            'You can finish this task now by explaining why.',
            '还有 $remaining 个必需项目未完成。'
                '说明原因后，仍可完成此任务。',
          );

    return Column(
      key: _reasonKey,
      crossAxisAlignment:
          CrossAxisAlignment.stretch,
      mainAxisSize: MainAxisSize.min,
      children: [
        Text(
          description,
          style: theme.textTheme.bodyMedium,
        ),

        const SizedBox(height: 12),

        Row(
          children: [
            Expanded(
              child: Text(
                _tr(
                  'Reason',
                  '原因',
                ),
                style: theme.textTheme.titleSmall,
              ),
            ),

            TextButton.icon(
              key: const ValueKey(
                'completion-paste-reason',
              ),
              onPressed: _busy
                  ? null
                  : _pasteReason,
              icon: const Icon(
                Icons.content_paste_rounded,
                size: 17,
              ),
              label: Text(
                _tr(
                  'Paste',
                  '粘贴',
                ),
              ),
            ),
          ],
        ),

        TextField(
          key: const ValueKey(
            'completion-reason-field',
          ),
          controller: _explanation,
          focusNode: _reasonFocus,
          enabled: !_busy,
          readOnly: false,
          autofocus: false,
          minLines: 3,
          maxLines: 6,
          keyboardType: TextInputType.multiline,
          textInputAction: TextInputAction.newline,
          textCapitalization:
              TextCapitalization.sentences,
          enableInteractiveSelection: true,
          autocorrect: true,
          enableSuggestions: true,
          scrollPadding:
              const EdgeInsets.fromLTRB(
            20,
            20,
            20,
            100,
          ),
          style: theme.textTheme.bodyLarge,
          cursorColor: accent,
          onTap: _keepReasonVisible,
          decoration: InputDecoration(
            hintText: _tr(
              'Why are you finishing this task early?',
              '为什么要提前完成此任务？',
            ),
            hintMaxLines: 3,
            alignLabelWithHint: true,
            filled: true,
            fillColor: dark
                ? Colors.black.withValues(
                    alpha: .16,
                  )
                : Colors.white.withValues(
                    alpha: .80,
                  ),
            contentPadding:
                const EdgeInsets.all(15),
            border: OutlineInputBorder(
              borderRadius:
                  BorderRadius.circular(15),
            ),
            enabledBorder: OutlineInputBorder(
              borderRadius:
                  BorderRadius.circular(15),
              borderSide: BorderSide(
                color: theme.colorScheme.outline
                    .withValues(alpha: .38),
              ),
            ),
            focusedBorder: OutlineInputBorder(
              borderRadius:
                  BorderRadius.circular(15),
              borderSide: BorderSide(
                color: accent,
                width: 1.5,
              ),
            ),
          ),
        ),

        const SizedBox(height: 8),

        Text(
          _tr(
            'Your reason will be saved with this task.',
            '你的原因将与此任务一起保存。',
          ),
          style: theme.textTheme.bodySmall,
        ),
      ],
    );
  }

  Widget _errorMessage(String message) {
    final theme = Theme.of(context);

    return Container(
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        color: theme.colorScheme.error.withValues(
          alpha: .08,
        ),
        borderRadius: BorderRadius.circular(12),
      ),
      child: Row(
        crossAxisAlignment:
            CrossAxisAlignment.start,
        children: [
          Icon(
            Icons.info_outline_rounded,
            size: 19,
            color: theme.colorScheme.error,
          ),

          const SizedBox(width: 10),

          Expanded(
            child: Text(
              message,
              style: theme.textTheme.bodyMedium
                  ?.copyWith(
                color: theme.colorScheme.error,
              ),
            ),
          ),
        ],
      ),
    );
  }

  Widget _reviewFailed() {
    final strings = context.l10n;

    return Column(
      crossAxisAlignment:
          CrossAxisAlignment.stretch,
      mainAxisSize: MainAxisSize.min,
      children: [
        Text(
          strings.overviewCompleteTask,
          style:
              Theme.of(context).textTheme.titleLarge,
        ),

        const SizedBox(height: AppSpace.md),

        _errorMessage(
          _tr(
            'Could not check this task. '
            'Please try again.',
            '无法检查此任务，请重试。',
          ),
        ),

        const SizedBox(height: AppSpace.md),

        Wrap(
          spacing: AppSpace.sm,
          runSpacing: AppSpace.sm,
          children: [
            AppButton(
              label: _tr(
                'Try again',
                '重试',
              ),
              onPressed: _retryReview,
            ),

            AppButton(
              label: strings.cancel,
              variant: AppButtonVariant.secondary,
              onPressed: _cancel,
            ),
          ],
        ),
      ],
    );
  }

  Widget _actions({
    required bool normal,
    required bool exceptions,
  }) {
    final strings = context.l10n;

    if (_busy) {
      return AppLoading(
        label: _tr(
          'Saving task…',
          '正在保存任务…',
        ),
      );
    }

    return Wrap(
      spacing: AppSpace.sm,
      runSpacing: AppSpace.sm,
      children: [
        if (normal)
          AppButton(
            key: const ValueKey(
              'completion-confirm-normal',
            ),
            label: strings.overviewConfirmCompletion,
            onPressed: () {
              _complete('normal');
            },
          ),

        if (exceptions)
          AppButton(
            key: const ValueKey(
              'completion-confirm-exception',
            ),
            label:
                strings.overviewCompleteWithExceptions,
            onPressed: _hasReason
                ? () {
                    _complete('with_exceptions');
                  }
                : null,
          ),

        AppButton(
          key: const ValueKey(
            'completion-cancel',
          ),
          label: strings.cancel,
          variant: AppButtonVariant.secondary,
          onPressed: _cancel,
        ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final strings = context.l10n;

    final theme = Theme.of(context);

    return PopScope(
      canPop: !_busy,
      child: FutureBuilder<JsonObject>(
        future: _review,
        builder: (context, snapshot) {
          if (snapshot.connectionState !=
              ConnectionState.done) {
            return AppLoading(
              label: strings.loading,
            );
          }

          if (snapshot.hasError ||
              snapshot.data == null) {
            return _reviewFailed();
          }

          final review = snapshot.data!;

          final rawCompleted =
              review['completed_required_items'];

          final rawRequired =
              review['required_items'];

          final normal =
              review['can_complete_normally'] ==
                  true;

          final exceptions =
              review[
                      'can_complete_with_exceptions'] ==
                  true;

          if (rawCompleted is! int ||
              rawRequired is! int ||
              rawCompleted < 0 ||
              rawRequired < 0 ||
              rawCompleted > rawRequired) {
            return _reviewFailed();
          }

          final remaining =
              rawRequired - rawCompleted;

          if (exceptions && !normal) {
            _requestReasonFocus();
          }

          return Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment:
                CrossAxisAlignment.stretch,
            children: [
              Row(
                children: [
                  Expanded(
                    child: Text(
                      strings.overviewCompleteTask,
                      style: theme.textTheme.titleLarge,
                    ),
                  ),

                  IconButton(
                    key: const ValueKey(
                      'completion-close',
                    ),
                    tooltip: strings.close,
                    onPressed: _busy
                        ? null
                        : _cancel,
                    icon: const Icon(
                      Icons.close_rounded,
                    ),
                  ),
                ],
              ),

              const SizedBox(
                height: AppSpace.sm,
              ),

              Text(
                widget.task.title,
                style:
                    theme.textTheme.titleMedium,
              ),

              const SizedBox(
                height: AppSpace.md,
              ),

              _progressSummary(
                completed: rawCompleted,
                requiredItems: rawRequired,
              ),

              const SizedBox(
                height: AppSpace.md,
              ),

              if (exceptions) ...[
                _reasonField(
                  remaining: remaining,
                ),

                const SizedBox(
                  height: AppSpace.md,
                ),
              ],

              if (!normal && !exceptions) ...[
                _errorMessage(
                  _tr(
                    'This task cannot be finished yet. '
                    'Check its remaining requirements '
                    'and connected tasks.',
                    '此任务暂时无法完成。'
                        '请检查剩余要求和关联任务。',
                  ),
                ),

                const SizedBox(
                  height: AppSpace.md,
                ),
              ],

              if (_error != null) ...[
                _errorMessage(_error!),

                const SizedBox(
                  height: AppSpace.md,
                ),
              ],

              _actions(
                normal: normal,
                exceptions: exceptions,
              ),
            ],
          );
        },
      ),
    );
  }
}
