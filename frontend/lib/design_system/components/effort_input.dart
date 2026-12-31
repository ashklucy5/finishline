import 'package:finishline/design_system/localization/deep_localization.dart';
import 'package:flutter/material.dart';

import '../tokens/geometry.dart';

enum EffortUnit { minutes, hours }

/// Converts durations into exact whole minutes without
/// floating-point rounding.
int? parseEffortMinutes(String input, EffortUnit unit) {
  final text = input.trim().toLowerCase();

  if (text.isEmpty) return null;

  final whole = RegExp(r'^\d+$');

  BigInt? minutes;

  if (unit == EffortUnit.minutes) {
    if (whole.hasMatch(text)) {
      minutes = BigInt.parse(text);
    }
  } else {
    final mixed = RegExp(r'^(\d+)\s*h\s*(\d+)\s*m$').firstMatch(text);

    final decimal = RegExp(r'^(\d+)(?:\.(\d+))?$').firstMatch(text);

    if (mixed != null) {
      final remainder = BigInt.parse(mixed.group(2)!);

      if (remainder < BigInt.from(60)) {
        minutes = BigInt.parse(mixed.group(1)!) * BigInt.from(60) + remainder;
      }
    } else if (decimal != null) {
      final fraction = decimal.group(2) ?? '';

      final scale = BigInt.from(10).pow(fraction.length);

      final total =
          BigInt.parse('${decimal.group(1)}$fraction') * BigInt.from(60);

      if (total.remainder(scale) == BigInt.zero) {
        minutes = total ~/ scale;
      }
    }
  }

  if (minutes == null || !minutes.isValidInt) {
    throw const FormatException(
      'Enter non-negative whole minutes, '
      'or exact hours such as 1.5 or 1h 30m.',
    );
  }

  return minutes.toInt();
}

String formatEffortMinutes(int minutes, EffortUnit unit) {
  if (unit == EffortUnit.minutes) {
    return '$minutes';
  }

  final hours = minutes ~/ 60;
  final remainder = minutes % 60;

  return remainder == 0 ? '$hours' : '${hours}h ${remainder}m';
}

String effortSummary(int minutes) {
  if (minutes < 60) {
    return '$minutes min';
  }

  final hours = minutes ~/ 60;
  final remainder = minutes % 60;

  return remainder == 0
      ? '${hours}h ($minutes min)'
      : '${hours}h ${remainder}m ($minutes min)';
}

class AppEffortInput extends StatefulWidget {
  const AppEffortInput({
    super.key,
    required this.label,
    required this.initialMinutes,
    required this.onChanged,
    this.enabled = true,
  });

  final String label;
  final int? initialMinutes;
  final ValueChanged<int?> onChanged;
  final bool enabled;

  @override
  State<AppEffortInput> createState() => _AppEffortInputState();
}

class _AppEffortInputState extends State<AppEffortInput> {
  late final TextEditingController _text;

  late EffortUnit _unit;

  String? _unitError;

  @override
  void initState() {
    super.initState();

    final minutes = widget.initialMinutes;

    _unit = minutes != null && minutes >= 60
        ? EffortUnit.hours
        : EffortUnit.minutes;

    _text = TextEditingController(
      text: minutes == null ? '' : formatEffortMinutes(minutes, _unit),
    );
  }

  @override
  void dispose() {
    _text.dispose();

    super.dispose();
  }

  void _changeUnit(EffortUnit? next) {
    if (next == null || next == _unit) {
      return;
    }

    try {
      final minutes = parseEffortMinutes(_text.text, _unit);

      setState(() {
        _unit = next;
        _unitError = null;

        _text.text = minutes == null ? '' : formatEffortMinutes(minutes, next);
      });

      widget.onChanged(minutes);
    } on FormatException catch (error) {
      setState(() {
        _unitError = context.l10n.deepTerm(error.message);
      });
    }
  }

  void _changed(String value) {
    if (_unitError != null) {
      setState(() => _unitError = null);
    }

    try {
      widget.onChanged(parseEffortMinutes(value, _unit));
    } on FormatException {
      // Invalid input cannot be submitted because the
      // form validator will reject it.
      widget.onChanged(null);
    }
  }

  @override
  Widget build(BuildContext context) {
    return TextFormField(
      controller: _text,
      enabled: widget.enabled,
      keyboardType: _unit == EffortUnit.minutes
          ? TextInputType.number
          : TextInputType.text,
      decoration: InputDecoration(
        labelText: widget.label,
        hintText: _unit == EffortUnit.minutes ? '90' : context.l10n.deep15Or1h30m,
        errorText: _unitError,
        suffixIcon: Padding(
          padding: const EdgeInsets.symmetric(horizontal: AppSpace.xs),
          child: DropdownButtonHideUnderline(
            child: DropdownButton<EffortUnit>(
              value: _unit,
              items: [
                DropdownMenuItem(value: EffortUnit.minutes, child: Text(context.l10n.deepMin)),
                DropdownMenuItem(value: EffortUnit.hours, child: Text(context.l10n.deepHr)),
              ],
              onChanged: widget.enabled ? _changeUnit : null,
            ),
          ),
        ),
      ),
      onChanged: _changed,
      validator: (value) {
        try {
          parseEffortMinutes(value ?? '', _unit);

          return null;
        } on FormatException catch (error) {
          return context.l10n.deepTerm(error.message);
        }
      },
    );
  }
}
