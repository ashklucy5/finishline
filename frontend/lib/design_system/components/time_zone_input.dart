import 'package:flutter/material.dart';

import '../../core/time/calendar_time.dart';
import '../localization/localization_extension.dart';
import '../tokens/geometry.dart';
import 'controls.dart';
import 'overlays.dart';

class AppTimeZoneInput extends StatelessWidget {
  const AppTimeZoneInput({
    super.key,
    required this.value,
    required this.onChanged,
    this.label,
    this.enabled = true,
    this.required = true,
  });

  final String value;
  final ValueChanged<String> onChanged;
  final String? label;
  final bool enabled;
  final bool required;

  Future<void> _choose(BuildContext context) async {
    FocusScope.of(context).unfocus();

    final compact =
        MediaQuery.sizeOf(context).width < AppBreakpoint.medium;

    final picker = SizedBox(
      height: AppSize.dialogWidth,
      child: _TimeZonePicker(selected: value),
    );

    final Future<String?> pending = compact
        ? AppOverlays.sheet<String>(
            context: context,
            child: picker,
          )
        : AppOverlays.dialog<String>(
            context: context,
            child: picker,
          );

    final result = await pending;

    if (!context.mounted || result == null) {
      return;
    }

    onChanged(result);
  }

  String? _offset(BuildContext context) {
    try {
      return context.l10n.settingsCurrentOffset(
        timeZoneOffsetLabel(value),
      );
    } on FormatException {
      return null;
    }
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;

    return TextFormField(
      key: ValueKey(value),
      initialValue: value,
      readOnly: true,
      enabled: enabled,
      onTap: enabled ? () => _choose(context) : null,
      decoration: InputDecoration(
        labelText: label ?? l.timeZone,
        hintText: l.settingsSelectTimeZone,
        helperText: _offset(context),
        suffixIcon: const Icon(Icons.expand_more),
      ),
      validator: (_) {
        if (value.isEmpty && !required) {
          return null;
        }

        try {
          projectLocation(value);
          return null;
        } on FormatException {
          return l.planInvalidTimeZone;
        }
      },
    );
  }
}

class _TimeZonePicker extends StatefulWidget {
  const _TimeZonePicker({
    required this.selected,
  });

  final String selected;

  @override
  State<_TimeZonePicker> createState() =>
      _TimeZonePickerState();
}

class _TimeZonePickerState extends State<_TimeZonePicker> {
  late final List<({String name, String offset})> _zones;

  String _query = '';

  @override
  void initState() {
    super.initState();

    _zones = [
      for (final name in availableTimeZones())
        (
          name: name,
          offset: timeZoneOffsetLabel(name),
        ),
    ];
  }

  String _searchKey(String value) {
    return value.toLowerCase().replaceAll(
      RegExp(r'[\s_/:]'),
      '',
    );
  }

  String _offsetQuery(String value) {
    final match = RegExp(
      r'^(?:utc)?\s*([+-])\s*(\d{1,2})(?::(\d{2}))?$',
      caseSensitive: false,
    ).firstMatch(value.trim());

    if (match == null) {
      return value;
    }

    final hour = match.group(2)!.padLeft(2, '0');
    final minute = match.group(3) ?? '00';

    return 'UTC${match.group(1)}$hour:$minute';
  }

  @override
  Widget build(BuildContext context) {
    final l = context.l10n;

    final query = _searchKey(_offsetQuery(_query));

    final matches = _zones.where((zone) {
      return _searchKey(zone.name).contains(query) ||
          _searchKey(zone.offset).contains(query);
    }).toList(growable: false);

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          l.settingsSelectTimeZone,
          style: Theme.of(context).textTheme.titleLarge,
        ),
        const SizedBox(height: AppSpace.md),
        AppTextField(
          label: l.settingsSearchTimeZones,
          hint: l.settingsSearchTimeZoneHint,
          prefixIcon: Icons.search,
          onChanged: (value) {
            setState(() => _query = value);
          },
        ),
        const SizedBox(height: AppSpace.sm),
        Expanded(
          child: matches.isEmpty
              ? Center(
                  child: Text(l.settingsNoTimeZones),
                )
              : ListView.builder(
                  keyboardDismissBehavior:
                      ScrollViewKeyboardDismissBehavior.onDrag,
                  itemCount: matches.length,
                  itemBuilder: (context, index) {
                    final zone = matches[index];
                    final selected =
                        zone.name == widget.selected;

                    return ListTile(
                      selected: selected,
                      title: Text(zone.name),
                      subtitle: Text(zone.offset),
                      trailing: selected
                          ? const Icon(
                              Icons.check_circle_outline,
                            )
                          : null,
                      onTap: () {
                        Navigator.of(context).pop(zone.name);
                      },
                    );
                  },
                ),
        ),
        const SizedBox(height: AppSpace.sm),
        AppButton(
          label: l.cancel,
          variant: AppButtonVariant.secondary,
          onPressed: () => Navigator.of(context).pop(),
        ),
      ],
    );
  }
}
