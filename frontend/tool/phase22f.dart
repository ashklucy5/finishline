import 'dart:convert';
import 'dart:io';

const revision =
    '90edcb53df2601a322d8459411a3c72876478fd2';

typedef Change = (int, String);

final Directory frontend =
    File.fromUri(Platform.script).parent.parent;

final Map<String, String> originalFiles = {};

final Map<String, String> updatedFiles = {};

String normalize(String value) {
  return value.replaceAll('\r\n', '\n');
}

String source(String path) {
  final existing = originalFiles[path];

  if (existing != null) {
    return normalize(existing);
  }

  final file = File('${frontend.path}/$path');

  if (!file.existsSync()) {
    throw StateError('FILE_MISSING: $path');
  }

  final result = Process.runSync(
    'git',
    [
      'show',
      '$revision:frontend/$path',
    ],
    workingDirectory: frontend.path,
    stdoutEncoding: utf8,
    stderrEncoding: utf8,
  );

  if (result.exitCode != 0) {
    throw StateError(
      'GIT_SOURCE_UNAVAILABLE: $path\n${result.stderr}',
    );
  }

  final disk = file.readAsStringSync();

  final expected = result.stdout as String;

  if (normalize(disk) != normalize(expected)) {
    throw StateError(
      'SOURCE_CHANGED: $path\n'
      'The working file differs from the inspected revision. '
      'No files have been written.',
    );
  }

  originalFiles[path] = disk;

  return normalize(expected);
}

void update(
  String path,
  Map<int, Change> changes,
) {
  final lines = source(path).split('\n');

  final starts = changes.keys.toList()
    ..sort((a, b) => b.compareTo(a));

  var previous = lines.length + 1;

  for (final start in starts) {
    final change = changes[start]!;

    final end = change.$1;

    final replacement = change.$2;

    if (start < 1 ||
        start > lines.length + 1 ||
        end < start - 1 ||
        end > lines.length ||
        end >= previous) {
      throw StateError(
        'INVALID_SOURCE_RANGE: $path [$start-$end]',
      );
    }

    lines.replaceRange(
      start - 1,
      end,
      replacement.isEmpty
          ? const <String>[]
          : replacement.split('\n'),
    );

    previous = start;
  }

  updatedFiles[path] = lines.join('\n');

  stdout.writeln('PREPARED: $path');
}

void replaceLines(
  String path,
  Map<int, (String, String)> replacements,
) {
  final lines = source(path).split('\n');

  final changes = <int, Change>{};

  for (final entry in replacements.entries) {
    final lineNumber = entry.key;

    final value = entry.value;

    final line = lines[lineNumber - 1];

    if (!line.contains(value.$1)) {
      throw StateError(
        'PATTERN_MISSING: $path:$lineNumber',
      );
    }

    changes[lineNumber] = (
      lineNumber,
      line.replaceFirst(value.$1, value.$2),
    );
  }

  update(path, changes);
}

void prepareLocalization() {
  const additions = {
    'en': {
      'paletteGlacierLime': 'Glacier Lime',
      'paletteArcticBlue': 'Arctic Blue',
      'paletteIrisViolet': 'Iris Violet',
      'paletteTitanium': 'Titanium',
    },
    'zh': {
      'paletteGlacierLime': '冰川青柠',
      'paletteArcticBlue': '北极蓝',
      'paletteIrisViolet': '鸢尾紫',
      'paletteTitanium': '钛银',
    },
  };

  for (final locale in additions.entries) {
    final path = 'lib/l10n/app_${locale.key}.arb';

    final input = source(path);

    final decoded =
        jsonDecode(input) as Map<String, dynamic>;

    if (!decoded.containsKey('settingsPalette')) {
      throw StateError(
        'SETTINGS_PALETTE_KEY_MISSING: $path',
      );
    }

    for (final key in locale.value.keys) {
      if (decoded.containsKey(key)) {
        throw StateError(
          'DUPLICATE_ARB_KEY: $path:$key',
        );
      }
    }

    final first = input.indexOf('{');

    if (first < 0) {
      throw StateError('INVALID_ARB: $path');
    }

    final fields = locale.value.entries.map(
      (entry) =>
          '  ${jsonEncode(entry.key)}: '
          '${jsonEncode(entry.value)},',
    );

    final output = input.replaceRange(
      first + 1,
      first + 1,
      '\n${fields.join('\n')}\n',
    );

    final verified =
        jsonDecode(output) as Map<String, dynamic>;

    for (final entry in locale.value.entries) {
      if (verified[entry.key] != entry.value) {
        throw StateError(
          'ARB_VALIDATION_FAILED: ${entry.key}',
        );
      }
    }

    updatedFiles[path] = output;

    stdout.writeln('PREPARED: $path');
  }
}

void prepareTheme() {
  update(
    'lib/design_system/tokens/colors.dart',
    {
      3: (
        3,
        '''
import 'palette_family.dart';

export 'palette_family.dart';
''',
      ),

      184: (
        191,
        '''
  static AppColors resolve(
    ThemeFamily family,
    Brightness brightness,
  ) {
    final base = brightness == Brightness.dark
        ? champagneDark
        : champagneLight;

    final accent = family.accent(brightness);

    return base.copyWith(
      accent: accent,
      action: accent,
      onAction: family.foreground(brightness),
      focus: accent,
    );
  }
''',
      ),
    },
  );

  update(
    'lib/design_system/theme/appearance.dart',
    {
      14: (
        14,
        '    this.family = ThemeFamily.glacierLime,',
      ),
    },
  );

  update(
    'lib/core/configuration/appearance_store.dart',
    {
      83: (
        83,
        '''
      family: switch (decoded['family']) {
        final String value => ThemeFamily.decode(value),
        _ => throw const FormatException(
          'Invalid appearance family.',
        ),
      },
''',
      ),
    },
  );

  update(
    'lib/design_system/theme/app_theme.dart',
    {
      210: (
        210,
        '            ? colors.accent',
      ),

      226: (
        226,
        '        color: colors.accent,',
      ),
    },
  );

  update(
    'lib/design_system/tokens/overview_tokens.dart',
    {
      5: (5, ''),

      621: (
        625,
        '    return AppColors.of(context).accent;',
      ),
    },
  );

  update(
    'lib/app/navigation/workspace_navigation.dart',
    {
      5: (5, ''),

      53: (
        63,
        '    return Theme.of(context).colorScheme.primary;',
      ),
    },
  );
}

void prepareGlass() {
  update(
    'lib/design_system/surfaces/electric_border.dart',
    {
      210: (
        213,
        '''
    final color = widget.color ??
        Theme.of(context).colorScheme.primary;
''',
      ),

      638: (
        640,
        '''
    final coreColor = Color.lerp(
      color,
      dark ? Colors.white : Colors.black,
      dark ? .72 : .16,
    )!;
''',
      ),
    },
  );

  update(
    'lib/design_system/surfaces/liquid_control.dart',
    {
      5: (
        4,
        "import 'electric_border.dart';",
      ),

      63: (
        63,
        '''
    final tint = Color.lerp(
      colors.tint,
      colors.accent,
      widget.emphasized || _hovered ? .18 : .06,
    )!.withValues(alpha: AppGlass.controlFill);
''',
      ),

      65: (
        65,
        '    final control = MouseRegion(',
      ),

      126: (
        125,
        '''
    final existing =
        context.findAncestorWidgetOfExactType<ElectricBorder>();

    if (existing != null) {
      return control;
    }

    return ElectricBorder(
      enabled: widget.enabled,
      borderRadius: radius,
      color: colors.accent,
      child: control,
    );
''',
      ),
    },
  );

  update(
    'lib/design_system/components/glass_navigation_item.dart',
    {
      5: (
        4,
        "import '../surfaces/electric_border.dart';",
      ),

      98: (
        98,
        '    final iconColor = selected || _hovered || _focused',
      ),

      200: (
        200,
        '''
            child: ElectricBorder(
              borderRadius: radius,
              color: widget.accent,
              child: AnimatedScale(
''',
      ),

      267: (
        266,
        '              ),',
      ),
    },
  );

  update(
    'lib/design_system/components/controls.dart',
    {
      73: (
        73,
        '''
            icon: Icon(
              glyph,
              size: AppSize.iconSmall,
              color: onPressed == null
                  ? colors.muted
                  : colors.accent,
            ),
''',
      ),
    },
  );

  update(
    'lib/design_system/surfaces/overview_surface.dart',
    {
      83: (
        83,
        '''
                      reduced
                          ? colors.heroEnd
                          : Color.lerp(
                              colors.heroEnd,
                              AppColors.of(context).accent,
                              dark ? .08 : .045,
                            )!,
''',
      ),

      317: (
        316,
        '''
                        color: enabled
                            ? appColors.accent
                            : appColors.muted,
''',
      ),
    },
  );
}

void prepareSettings() {
  update(
    'lib/features/settings/appearance_screen.dart',
    {
      16: (
        15,
        "import 'palette_picker.dart';",
      ),

      340: (
        339,
        '''
                color: selected
                    ? theme.colorScheme.primary
                    : null,
''',
      ),

      365: (
        365,
        '              role: SearchGlassRole.selection,',
      ),

      666: (
        665,
        '''
        const _SettingsDivider(),

        const PalettePicker(
          key: ValueKey('appearance-family'),
        ),
''',
      ),

      769: (
        769,
        '        final colors = Theme.of(sheetContext).colorScheme;',
      ),

      780: (
        780,
        '                selectedColor: colors.primary,',
      ),

      788: (
        788,
        '                        color: colors.primary,',
      ),

      874: (
        874,
        '    final colors = Theme.of(context).colorScheme;',
      ),

      886: (
        887,
        '''
          activeTrackColor: colors.primary,
          activeThumbColor: colors.onPrimary,
''',
      ),
    },
  );

  update(
    'lib/features/settings/settings_theme_preview.dart',
    {
      103: (
        105,
        '    final accent = theme.colorScheme.primary;',
      ),
    },
  );

  update(
    'lib/dev/design_catalog.dart',
    {
      17: (
        16,
        '''
import '../design_system/localization/localization_extension.dart';
import '../features/settings/palette_picker.dart';
import '../l10n/generated/app_localizations.dart';
''',
      ),

      52: (
        51,
        '''
          supportedLocales: AppLocalizations.supportedLocales,
          localizationsDelegates:
              AppLocalizations.localizationsDelegates,
''',
      ),

      354: (
        354,
        '              label: context.l10n.settingsPalette,',
      ),

      356: (
        359,
        '''
              options: {
                for (final family in ThemeFamily.values)
                  family: family.localizedLabel(context),
              },
''',
      ),
    },
  );
}

void prepareOverview() {
  const overview =
      'lib/features/today/presentation/overview_components.dart';

  update(
    overview,
    {
      296: (297, ''),

      334: (
        335,
        '''
                    Icons.explore_outlined,
                    color: AppColors.of(context).accent,
''',
      ),

      523: (
        523,
        '              color: AppColors.of(context).accent,',
      ),

      615: (
        615,
        '''
      color: icon == Icons.check_rounded
          ? AppColors.of(context).success
          : icon == AppIcons.clock
              ? AppColors.of(context).warning
              : AppColors.of(context).accent,
''',
      ),

      687: (
        687,
        '      color: AppColors.of(context).accent,',
      ),

      809: (809, ''),

      868: (
        868,
        '              color: colors.accent,',
      ),

      1179: (
        1179,
        '      color: AppColors.of(context).accent,',
      ),

      1433: (
        1433,
        '''
          color: index == 0
              ? AppColors.of(context).accent.withValues(
                  alpha: .12,
                )
              : Colors.transparent,
''',
      ),

      1464: (
        1464,
        '      color: AppColors.of(context).accent,',
      ),
    },
  );

  update(
    'lib/features/today/presentation/today_components.dart',
    {
      417: (
        417,
        '    color: AppColors.of(c).accent,',
      ),

      436: (
        436,
        '    color: AppColors.of(c).accent,',
      ),

      450: (
        450,
        '  final tone = color ?? AppColors.of(c).accent;',
      ),
    },
  );

  replaceLines(
    'lib/features/today/presentation/today_screen.dart',
    {
      175: (
        'palette.lavender',
        'Theme.of(c).colorScheme.primary',
      ),

      178: (
        'palette.mint',
        'Theme.of(c).colorScheme.primary',
      ),

      522: (
        'p.green',
        'Theme.of(c).colorScheme.primary',
      ),

      535: (
        'p.green',
        'Theme.of(c).colorScheme.primary',
      ),
    },
  );
}

void prepareSearch() {
  const path = 'lib/features/search/search_glass.dart';

  replaceLines(
    path,
    {
      147: (
        'colors.greenSoft',
        'Color.alphaBlend('
            'theme.colorScheme.primary.withValues(alpha: .14), '
            'surface)',
      ),

      245: (
        'colors.green',
        'theme.colorScheme.primary',
      ),

      250: (
        'colors.green',
        'theme.colorScheme.primary',
      ),

      256: (
        'colors.green',
        'theme.colorScheme.primary',
      ),
    },
  );

  replaceLines(
    'lib/features/search/workspace_search.dart',
    {
      874: (
        'WorkspaceColors.of(context)',
        'theme.colorScheme',
      ),

      887: (
        'colors.green',
        'colors.primary',
      ),

      1032: (
        'WorkspaceColors.of(context)',
        'theme.colorScheme',
      ),

      1069: (
        'colors.green',
        'colors.primary',
      ),

      1499: (
        'WorkspaceColors.of(context)',
        'theme.colorScheme',
      ),

      1554: (
        'colors.green',
        'colors.primary',
      ),
    },
  );
}

void prepareTasks() {
  update(
    'lib/features/tasks/presentation/task_components.dart',
    {
      13: (
        12,
        '    this.accent,',
      ),

      18: (
        17,
        '      accent: Theme.of(context).colorScheme.primary,',
      ),

      23: (
        22,
        '  final Color? accent;',
      ),

      40: (
        42,
        '''
  Color get green => accent ??
      (dark
          ? const Color(0xFFAFE581)
          : const Color(0xFF49752D));
''',
      ),

      60: (
        62,
        '''
  Color get selected => Color.alphaBlend(
        green.withValues(alpha: dark ? .14 : .10),
        surface,
      );
''',
      ),

      74: (
        75,
        '''
      'ready' => green,
      'in_progress' => green,
''',
      ),

      331: (
        332,
        '''
            color: colors.green,
            backgroundColor: colors.green.withValues(
''',
      ),

      680: (
        680,
        '              color: colors.green.withValues(',
      ),
    },
  );

  update(
    'lib/features/tasks/presentation/tasks_screen.dart',
    {
      835: (
        837,
        '            color: colors.green,',
      ),
    },
  );

  update(
    'lib/features/tasks/presentation/task_details_panel.dart',
    {
      414: (
        415,
        '''
          color: theme.colorScheme.primary,
          backgroundColor: colors.separator,
''',
      ),
    },
  );
}

void preparePlanning() {
  update(
    'lib/features/planning/presentation/plan_calendar_grid.dart',
    {
      34: (
        36,
        '    return Theme.of(context).colorScheme.primary;',
      ),

      40: (
        42,
        '''
    return Color.alphaBlend(
      green(context).withValues(
        alpha: dark(context) ? .14 : .10,
      ),
      panel(context),
    );
''',
      ),

      64: (
        72,
        '''
            ? [
                Color.lerp(
                  panel(context),
                  green(context),
                  .16,
                )!,
                PlanStyle.selected(context),
              ]
''',
      ),

      1449: (
        1449,
        '''
    final accent = entry.kind == 'task_commitment'
        ? PlanStyle.green(context)
        : _accent(dark);
''',
      ),
    },
  );

  update(
    'lib/features/planning/presentation/planning_screen.dart',
    {
      900: (
        902,
        '        : PlanStyle.green(context);',
      ),
    },
  );
}

void prepareFocus() {
  update(
    'lib/features/execution/presentation/focus_screen.dart',
    {
      9: (9, ''),

      922: (
        922,
        '              color: Theme.of(context).colorScheme.primary,',
      ),
    },
  );

  update(
    'lib/features/execution/presentation/focus_controls.dart',
    {
      213: (
        213,
        '''
                    color: prominent && onPressed != null
                        ? Theme.of(context)
                            .colorScheme
                            .primary
                            .withValues(alpha: .55)
                        : edge,
''',
      ),

      246: (
        246,
        '''
                    color: prominent && onPressed != null
                        ? Theme.of(context).colorScheme.primary
                        : foreground,
''',
      ),
    },
  );

  update(
    'lib/features/execution/presentation/focus_timer.dart',
    {
      257: (
        256,
        '                  accent: Theme.of(context).colorScheme.primary,',
      ),

      346: (
        345,
        '    this.accent,',
      ),

      362: (
        361,
        '  final Color? accent;',
      ),

      443: (
        470,
        '''
    } else {
      final ink = accent ??
          (dark
              ? const Color(0xFFAFE581)
              : const Color(0xFF49752D));

      active.color = paused
          ? Color.lerp(ink, surface, .35)!
          : ink;
    }
''',
      ),

      505: (
        505,
        '''
    return oldDelegate.accent != accent ||
        oldDelegate.progress != progress ||
''',
      ),
    },
  );

  const picker =
      'lib/features/execution/presentation/focus_task_picker.dart';

  final lines = source(picker).split('\n');

  final changes = <int, Change>{};

  for (var i = 0; i < lines.length; i++) {
    final number = i + 1;

    var line = lines[i];

    if (number == 1298) {
      changes[number] = (number, '');
      continue;
    }

    if (!line.contains('colors.green')) {
      continue;
    }

    line = line.replaceAll(
      'colors.greenSoft',
      'Color.alphaBlend('
          'theme.colorScheme.primary.withValues(alpha: .14), '
          'colors.navigation)',
    );

    line = line.replaceAll(
      'colors.green',
      'theme.colorScheme.primary',
    );

    changes[number] = (number, line);
  }

  update(picker, changes);
}

void prepareMapTokens() {
  update(
    'lib/design_system/tokens/map_tokens.dart',
    {
      60: (
        60,
        '    selected: Color(0xFF49752D),',
      ),

      79: (
        79,
        '    selected: Color(0xFFAFE581),',
      ),

      86: (
        90,
        '''
  static MapPalette of(BuildContext context) {
    final theme = Theme.of(context);

    return resolve(
      theme.brightness == Brightness.dark,
      theme.colorScheme.primary,
    );
  }

  static MapPalette resolve(
    bool isDark,
    Color? accent,
  ) {
    final base = isDark ? dark : light;

    if (accent == null || accent == base.selected) {
      return base;
    }

    return MapPalette(
      canvas: base.canvas,
      surface: base.surface,
      surfaceHighlight: base.surfaceHighlight,
      surfaceShadow: base.surfaceShadow,
      edge: base.edge,
      text: base.text,
      muted: base.muted,
      connection: base.connection,
      nodeCenter: base.nodeCenter,
      nodeEdge: base.nodeEdge,
      nodeHighlight: base.nodeHighlight,
      selected: accent,

      // Completion is a semantic state.
      // The selected appearance family must never recolor it.
      completed: base.completed,

      downstream: base.downstream,
      warning: base.warning,
      shadow: base.shadow,
    );
  }
''',
      ),
    },
  );
}

void prepareMapMesh() {
  update(
    'lib/features/project_map/presentation/graph_mesh.dart',
    {
      207: (
        206,
        '    this.accent,',
      ),

      213: (
        212,
        '  final Color? accent;',
      ),

      224: (
        228,
        '''
  late final MapPalette palette =
      MapPalette.resolve(dark, accent);
''',
      ),

      290: (
        292,
        '''
    final meshColor = Color.lerp(
      dark
          ? const Color(0xFFA8B9D7)
          : const Color(0xFF78889F),
      palette.selected,
      .18,
    )!;
''',
      ),

      516: (
        516,
        '''
    return oldDelegate.accent != accent ||
        oldDelegate.camera.offset != camera.offset ||
''',
      ),
    },
  );
}

void prepareGraphPainter() {
  const path =
      'lib/features/project_map/presentation/graph_painter.dart';

  update(
    path,
    {
      20: (
        20,
        '''
    GraphNodeState.completed =>
      colors.canvas.computeLuminance() < .35
          ? MapPalette.dark.completed
          : MapPalette.light.completed,
''',
      ),

      134: (
        133,
        '    this.accent,',
      ),

      143: (
        142,
        '  final Color? accent;',
      ),

      160: (
        164,
        '''
  late final MapPalette palette =
      MapPalette.resolve(dark, accent);
''',
      ),

      256: (
        256,
        '''
      final relevant =
          (criticalOnly && edge.critical) ||
          trace.route.contains(edge) ||
''',
      ),

      279: (
        279,
        '''
    for (final edge in [
      ...highlighted.where(
        (edge) => !trace.finished.contains(edge),
      ),
      ...highlighted.where(trace.finished.contains),
    ]) {
''',
      ),

      315: (
        321,
        '''
    final onRoute = trace.route.contains(edge) ||
        (criticalOnly && edge.critical);

    final done = trace.finished.contains(edge);

    final endColor = done
        ? palette.completed
        : palette.selected.withValues(
            alpha: onRoute ? 1 : .46,
          );

    final startColor = endColor;
''',
      ),

      369: (
        369,
        '''
    return oldDelegate.accent != accent ||
        oldDelegate.layout != layout ||
''',
      ),

      383: (
        382,
        '    this.accent,',
      ),

      389: (
        388,
        '  final Color? accent;',
      ),

      400: (
        404,
        '''
  late final MapPalette palette =
      MapPalette.resolve(dark, accent);
''',
      ),

      451: (
        450,
        '''
        layout.graph.tasksById[edge.from]?.state ==
                GraphNodeState.completed &&
            layout.graph.tasksById[edge.to]?.state ==
                GraphNodeState.completed,
''',
      ),

      462: (
        461,
        '    bool finished,',
      ),

      544: (
        552,
        '''
    final energy = finished
        ? palette.completed
        : palette.selected;

    final core = finished
        ? energy
        : Color.lerp(
            energy,
            Colors.white,
            dark ? .65 : .35,
          )!;
''',
      ),

      660: (
        660,
        '          ..color = core.withValues(',
      ),

      670: (
        670,
        '''
    return oldDelegate.accent != accent ||
        oldDelegate.layout != layout ||
''',
      ),

      722: (
        726,
        '''
  late final MapPalette palette =
      MapPalette.resolve(dark, colors.accent);
''',
      ),

      780: (
        779,
        '        accent: colors.accent,',
      ),

      892: (
        900,
        '''
    final accent = completed
        ? palette.completed
        : selected
            ? palette.selected
            : graphNodeColor(task, colors);
''',
      ),
    },
  );
}

void prepareGraphSurface() {
  const path =
      'lib/features/project_map/presentation/graph_paint_surface.dart';

  update(
    path,
    {
      8: (
        7,
        "import '../../../design_system/tokens/map_tokens.dart';",
      ),

      691: (
        693,
        '                          : widget.colors.accent,',
      ),

      774: (
        773,
        '                          accent: widget.colors.accent,',
      ),

      799: (
        798,
        '                          accent: widget.colors.accent,',
      ),

      828: (
        827,
        '                          accent: widget.colors.accent,',
      ),

      858: (
        857,
        '                          accent: widget.colors.accent,',
      ),

      925: (
        924,
        '    required this.accent,',
      ),

      935: (
        934,
        '  final Color accent;',
      ),

      946: (
        968,
        '''
  Color get _completed {
    return dark
        ? MapPalette.dark.completed
        : MapPalette.light.completed;
  }

  Color get _completedGlow => _completed;

  Color get _active => accent;

  Color get _planned {
    return dark
        ? MapPalette.dark.connection
        : MapPalette.light.connection;
  }
''',
      ),

      1079: (
        1081,
        '''
      final completed =
          completedPairs.contains((link.from, link.to)) ||
          (source.state == GraphNodeState.completed &&
              target.state == GraphNodeState.completed) ||
          (source.status == 'completed' &&
              target.status == 'completed');
''',
      ),

      1126: (
        1129,
        '''
      final startColor =
          progressed ? _active : _planned;
''',
      ),

      1324: (1340, ''),

      1347: (
        1347,
        '''
    return oldDelegate.accent != accent ||
        oldDelegate.layout != layout ||
''',
      ),

      1497: (
        1502,
        '''
      'completed' => MapPalette.of(context).completed,
      'in_progress' => Theme.of(context).colorScheme.primary,
''',
      ),

      1791: (
        1793,
        '''
                        selectedTileColor:
                            theme.colorScheme.primary.withValues(
                          alpha: dark ? .14 : .08,
                        ),
''',
      ),
    },
  );
}

void prepareExistingTests() {
  replaceLines(
    'test/settings/phase20_settings_test.dart',
    {
      484: (
        'hides palette',
        'shows palette',
      ),

      496: (
        'findsNothing',
        'findsOneWidget',
      ),

      498: (
        'findsNothing',
        'findsOneWidget',
      ),
    },
  );

  replaceLines(
    'test/app/workspace_test.dart',
    {
      407: (
        'findsNothing',
        'findsOneWidget',
      ),

      515: (
        'family.name',
        'family.referenceName',
      ),
    },
  );

  replaceLines(
    'test/design_system/design_system_test.dart',
    {
      268: (
        'Sunrise Coral',
        'Iris Violet',
      ),

      276: (
        'AppPalettes.coralDark.canvas',
        'AppPalettes.resolve('
            'ThemeFamily.irisViolet, Brightness.dark).canvas',
      ),

      333: (
        'family.name',
        'family.referenceName',
      ),
    },
  );
}

void validatePreparedFiles() {
  for (final entry in updatedFiles.entries) {
    if (entry.value.trim().isEmpty) {
      throw StateError('EMPTY_OUTPUT: ${entry.key}');
    }

    if (entry.key.endsWith('.arb')) {
      jsonDecode(entry.value);
    }

    if (entry.value.contains('<<<<<<<') ||
        entry.value.contains('>>>>>>>')) {
      throw StateError(
        'UNRESOLVED_CONFLICT: ${entry.key}',
      );
    }
  }

  final map =
      updatedFiles['lib/design_system/tokens/map_tokens.dart']!;

  if (!map.contains('0xFF91E8C9') ||
      !map.contains('0xFF35AA87') ||
      !map.contains('completed: base.completed')) {
    throw StateError('MAP_COMPLETION_INVARIANT_FAILED');
  }

  final painter = updatedFiles[
      'lib/features/project_map/presentation/graph_painter.dart']!;

  if (!painter.contains('palette.completed') ||
      !painter.contains('MapPalette.resolve')) {
    throw StateError('GRAPH_PALETTE_INTEGRATION_FAILED');
  }

  final requiredFiles = [
    'lib/design_system/tokens/palette_family.dart',
    'lib/features/settings/palette_picker.dart',
    'test/settings/phase22f_palette_test.dart',
  ];

  for (final path in requiredFiles) {
    final file = File('${frontend.path}/$path');

    if (!file.existsSync() ||
        file.readAsStringSync().trim().isEmpty) {
      throw StateError('NEW_FILE_MISSING: $path');
    }
  }
}

void writePreparedFiles() {
  final written = <String>[];

  try {
    for (final entry in updatedFiles.entries) {
      final file = File(
        '${frontend.path}/${entry.key}',
      );

      final original = originalFiles[entry.key]!;

      if (file.readAsStringSync() != original) {
        throw StateError(
          'SOURCE_CHANGED_DURING_PREPARATION: ${entry.key}',
        );
      }

      final output = original.contains('\r\n')
          ? entry.value.replaceAll('\n', '\r\n')
          : entry.value;

      written.add(entry.key);

      file.writeAsStringSync(
        output,
        encoding: utf8,
        flush: true,
      );

      stdout.writeln('UPDATED: ${entry.key}');
    }

    final dartFiles = updatedFiles.keys
        .where((path) => path.endsWith('.dart'))
        .toList();

    final format = Process.runSync(
      Platform.resolvedExecutable,
      [
        'format',
        ...dartFiles,
      ],
      workingDirectory: frontend.path,
      stdoutEncoding: utf8,
      stderrEncoding: utf8,
    );

    stdout.write(format.stdout);

    if (format.exitCode != 0) {
      throw StateError(
        'DART_FORMAT_FAILED\n${format.stderr}',
      );
    }
  } catch (error) {
    stderr.writeln('RESTORING ORIGINAL FILES');

    for (final path in written.reversed) {
      final file = File('${frontend.path}/$path');

      file.writeAsStringSync(
        originalFiles[path]!,
        encoding: utf8,
        flush: true,
      );
    }

    rethrow;
  }
}

void main() {
  stdout.writeln('FINISHLINE PHASE 22F');

  stdout.writeln('SOURCE REVISION: $revision');

  if (!File('${frontend.path}/pubspec.yaml').existsSync()) {
    throw StateError('INVALID_FRONTEND_DIRECTORY');
  }

  prepareLocalization();

  prepareTheme();

  prepareGlass();

  prepareSettings();

  prepareOverview();

  prepareSearch();

  prepareTasks();

  preparePlanning();

  prepareFocus();

  prepareMapTokens();

  prepareMapMesh();

  prepareGraphPainter();

  prepareGraphSurface();

  prepareExistingTests();

  validatePreparedFiles();

  stdout.writeln(
    'VALIDATED_SOURCE_FILES=${updatedFiles.length}',
  );

  writePreparedFiles();

  stdout.writeln('PHASE22F_SOURCE_INTEGRATION_COMPLETE');

  stdout.writeln(
    'Run localization generation and regression tests.',
  );
}
