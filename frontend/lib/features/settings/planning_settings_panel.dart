import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../../design_system/components/controls.dart';
import '../../design_system/components/feedback.dart';
import '../../design_system/tokens/geometry.dart';
import '../planning/application/planning_defaults.dart';
import '../planning/domain/planning_data.dart';
import 'settings_components.dart';

class PlanningSettingsPanel extends ConsumerStatefulWidget {
  const PlanningSettingsPanel({super.key});

  @override
  ConsumerState<PlanningSettingsPanel> createState() =>
      _PlanningSettingsPanelState();
}

class _PlanningSettingsPanelState extends ConsumerState<PlanningSettingsPanel> {
  final _focus = TextEditingController();
  final _preparation = TextEditingController();
  final _recovery = TextEditingController();

  final _form = GlobalKey<FormState>();

  bool _busy = true;
  String? _error;
  bool _saved = false;

  @override
  void initState() {
    super.initState();

    _load();
  }

  @override
  void dispose() {
    _focus.dispose();
    _preparation.dispose();
    _recovery.dispose();

    super.dispose();
  }

  Future<void> _load() async {
    try {
      final value = await ref.read(planningDefaultsStoreProvider).load();

      if (!mounted) return;

      _focus.text = '${value.maxFocusMinutes}';
      _preparation.text = '${value.bufferBeforeMinutes}';
      _recovery.text = '${value.breakAfterMinutes}';

      setState(() {
        _busy = false;
        _error = null;
      });
    } catch (_) {
      if (!mounted) return;

      _focus.text = '0';
      _preparation.text = '0';
      _recovery.text = '0';

      setState(() {
        _busy = false;
        _error = 'Saved planning preferences could not be loaded.';
      });
    }
  }

  String? _validate(String? raw) {
    final value = int.tryParse(raw?.trim() ?? '');

    if (value == null || value < 0 || value > 1440) {
      return 'Enter minutes between 0 and 1440.';
    }

    return null;
  }

  Future<void> _save() async {
    if (_busy || !_form.currentState!.validate()) return;

    final value = PlanningPreferences(
      maxFocusMinutes: int.parse(_focus.text.trim()),
      bufferBeforeMinutes: int.parse(_preparation.text.trim()),
      breakAfterMinutes: int.parse(_recovery.text.trim()),
    );

    setState(() {
      _busy = true;
      _saved = false;
      _error = null;
    });

    try {
      await ref.read(planningDefaultsStoreProvider).save(value);

      if (mounted) {
        setState(() => _saved = true);
      }
    } catch (_) {
      if (mounted) {
        setState(() {
          _error = 'Planning preferences could not be saved.';
        });
      }
    } finally {
      if (mounted) {
        setState(() => _busy = false);
      }
    }
  }

  Widget _field(String label, TextEditingController controller) {
    return TextFormField(
      controller: controller,
      enabled: !_busy,
      keyboardType: TextInputType.number,
      decoration: InputDecoration(labelText: label, suffixText: 'min'),
      validator: _validate,
      onChanged: (_) {
        if (_saved) {
          setState(() => _saved = false);
        }
      },
    );
  }

  @override
  Widget build(BuildContext context) {
    return SettingsSection(
      title: 'Planning defaults',
      child: Form(
        key: _form,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(
              'Applied when opening a new planning workspace. '
              'Zero leaves the corresponding preference unspecified.',
              style: Theme.of(context).textTheme.bodySmall,
            ),
            const SizedBox(height: AppSpace.md),
            _field('Maximum focus block', _focus),
            const SizedBox(height: AppSpace.md),
            _field('Preparation buffer', _preparation),
            const SizedBox(height: AppSpace.md),
            _field('Recovery break', _recovery),
            const SizedBox(height: AppSpace.md),
            if (_error != null) SettingsError(message: _error!),
            if (_saved)
              const AppStatus(
                label: 'Planning preferences saved',
                tone: StatusTone.success,
              ),
            const SizedBox(height: AppSpace.sm),
            AppButton(
              label: _busy ? 'Please wait…' : 'Save planning defaults',
              onPressed: _busy ? null : _save,
            ),
            TextButton(
              onPressed: _busy
                  ? null
                  : () {
                      _focus.text = '0';
                      _preparation.text = '0';
                      _recovery.text = '0';

                      setState(() => _saved = false);
                    },
              child: const Text('Reset fields'),
            ),
          ],
        ),
      ),
    );
  }
}
