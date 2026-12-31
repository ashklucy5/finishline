import 'dart:convert';
import 'dart:io';

import 'package:finishline/design_system/adaptive/adaptive_design_host.dart';
import 'package:finishline/design_system/localization/deep_localization.dart';
import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/theme/appearance.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/features/planning/application/planning_repository.dart';
import 'package:finishline/features/planning/domain/planning_data.dart';
import 'package:finishline/features/planning/presentation/planning_tools.dart';
import 'package:finishline/features/workspace/application/workspace_repository.dart';
import 'package:finishline/features/workspace/domain/workspace_record.dart';
import 'package:finishline/features/workspace/presentation/workspace_browser.dart';
import 'package:finishline/features/workspace/presentation/workspace_fields.dart';
import 'package:finishline/features/workspace/presentation/workspace_form.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';

class _Records implements WorkspaceRepository {
  @override
  bool supports(String action) => true;

  @override
  Future<WorkspacePage> list(
    WorkspaceLocation location, {
    int page = 0,
    bool includeArchived = false,
    String? taskStatus,
  }) async => WorkspacePage(
    records: [
      WorkspaceRecord.fromJson(WorkspaceKind.project, {
        'id': 'p1',
        'revision': 1,
        'title': 'QA - Product Launch',
        'status': 'planning',
      }),
    ],
    hasMore: false,
  );

  @override
  dynamic noSuchMethod(Invocation invocation) =>
      super.noSuchMethod(invocation);
}

class _Calendar implements PlanningRepository {
  @override
  Future<PlanningMap> request(String action, PlanningMap parameters) async {
    if (action != 'planning.calendar') throw StateError(action);
    return {
      'date': '2027-01-01',
      'today': '2027-01-01',
      'timezone': parameters['timezone'],
      'configured': true,
      'rules': <PlanningMap>[],
      'days': <PlanningMap>[
        {
          'date': '2027-01-01',
          'working_ms': 28800000,
          'available_ms': 28800000,
          'unreserved_ms': 28800000,
          'future_unreserved_ms': 28800000,
          'entries': <PlanningMap>[],
        },
      ],
    };
  }
}

Future<void> _frames(WidgetTester tester) async {
  for (var i = 0; i < 12; i++) {
    await tester.pump(const Duration(milliseconds: 60));
  }
  expect(tester.takeException(), isNull);
}

Future<void> _mount(
  WidgetTester tester,
  Widget page,
  String language,
  Brightness brightness,
  TargetPlatform platform, {
  double scale = 1,
}) async {
  tester.view.devicePixelRatio = 1;
  tester.view.physicalSize = platform == TargetPlatform.android
      ? const Size(390, 844)
      : const Size(1440, 900);
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  final controller = AppearanceController(
    initial: AppearanceSettings(
      mode: brightness == Brightness.dark ? ThemeMode.dark : ThemeMode.light,
      motion: MotionPreference.off,
    ),
  );
  addTearDown(controller.dispose);
  await tester.pumpWidget(
    ProviderScope(
      overrides: [
        workspaceRepositoryProvider.overrideWithValue(_Records()),
        planningRepositoryProvider.overrideWithValue(_Calendar()),
      ],
      child: AppearanceScope(
        controller: controller,
        child: MaterialApp(
          locale: Locale(language),
          supportedLocales: AppLocalizations.supportedLocales,
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          theme: AppTheme.build(ThemeFamily.glacierLime, brightness)
              .copyWith(platform: platform),
          builder: (context, child) => MediaQuery(
            data: MediaQuery.of(context).copyWith(
              textScaler: TextScaler.linear(scale),
            ),
            child: AdaptiveDesignHost(child: child!),
          ),
          home: Scaffold(body: page),
        ),
      ),
    ),
  );
  await _frames(tester);
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  setUpAll(() async {
    await initializeDateFormatting();
  });

  test('English and Chinese messages have matching placeholders', () {
    Map<String, dynamic> catalog(String locale) =>
        jsonDecode(File('lib/l10n/app_$locale.arb').readAsStringSync())
            as Map<String, dynamic>;
    final en = catalog('en');
    final zh = catalog('zh');
    Set<String> keys(Map<String, dynamic> data) =>
        data.keys.where((k) => k.startsWith('deep')).toSet();
    final token = RegExp(r'\{\w+\}');
    List<String> args(String text) =>
        token.allMatches(text).map((m) => m[0]!).toList()..sort();
    expect(keys(en), isNotEmpty);
    expect(keys(zh), keys(en));
    for (final key in keys(en)) {
      expect((zh[key] as String).trim(), isNotEmpty, reason: key);
      expect(args(zh[key] as String), args(en[key] as String), reason: key);
    }
  });

  test('translated fields preserve codes and user data', () async {
    final zh = await AppLocalizations.delegate.load(const Locale('zh'));
    for (final kind in WorkspaceKind.values) {
      expect(zh.deepTerm(kind.label), isNot(kind.label));
      for (final field in fieldsFor(kind)) {
        expect(zh.deepTerm(field.label), isNot(field.label),
            reason: field.label);
      }
    }
    expect(zh.deepTerm('Priority (1–5)'), '优先级（1–5）');
    expect(zh.deepTerm('Monday'), '星期一');
    expect(zh.deepCode('on_hold'), '已暂停');
    expect(zh.deepBlock('protected_time'), '受保护时段');
    expect(zh.deepDuration(28800000), '8 小时');
    expect(zh.deepDuration(0), '0 分钟');
    expect(zh.deepDuration(-5400000), '−1 小时 30 分钟');
    expect(zh.calendarDisplay('2027-01-01'), '2027年1月1日');
    expect(zh.deepTerm('Asia/Tokyo'), 'Asia/Tokyo');
    final data = {'title': 'Planning', 'timezone': 'Asia/Tokyo'};
    final record = WorkspaceRecord.fromJson(WorkspaceKind.project, {
      ...data, 'revision': 1, 'id': 'p',
    });
    expect(zh.recordTitle(record), 'Planning');
    expect(buildWorkspacePayload(
      const WorkspaceLocation(WorkspaceKind.project), null, data,
    ), data);
  });

  for (final language in ['en', 'zh']) {
    final zh = language == 'zh';
    for (final brightness in Brightness.values) {
      for (final platform in [TargetPlatform.windows, TargetPlatform.android]) {
        final name = '$language ${brightness.name} ${platform.name}';

        testWidgets('Workspace $name', (tester) async {
          await _mount(tester, const WorkspaceScreen(), language,
              brightness, platform);
          expect(find.text(zh ? '项目' : 'Projects'), findsWidgets);
          expect(find.text(zh ? '创建项目' : 'Create project'), findsWidgets);
          expect(find.text('QA - Product Launch'), findsOneWidget);
          expect(find.text(zh ? '计划' : 'Planning'), findsOneWidget);
          expect(find.text(zh ? '第 1 页' : 'Page 1'), findsOneWidget);
          expect(find.text(zh ? '包含已归档记录' : 'Include archived'), findsOneWidget);
        });

        testWidgets('Project form $name', (tester) async {
          await _mount(
            tester,
            SingleChildScrollView(child: Builder(builder: (context) => WorkspaceForm(
              title: context.l10n.createProject,
              repository: _Records(),
              fields: fieldsFor(WorkspaceKind.project),
              initial: const {'timezone': 'Asia/Tokyo'},
              onSave: (_) async => fail('Unexpected write'),
            ))),
            language, brightness, platform, scale: 1.3,
          );
          expect(find.text(zh ? '标题' : 'Title'), findsWidgets);
          expect(find.text(zh ? '描述' : 'Description'), findsWidgets);
          expect(find.text(zh ? '优先级（1–5）' : 'Priority (1–5)'), findsWidgets);
          expect(find.text(zh ? '保存' : 'Save'), findsWidgets);
          if (zh) expect(find.text('Time zone'), findsNothing);
        });

        testWidgets('Advanced planning $name', (tester) async {
          await _mount(tester, const PlanningScreen(), language,
              brightness, platform);
          expect(find.text(zh ? '日历' : 'Calendar'), findsWidgets);
          expect(find.text(zh ? '日程' : 'Schedule'), findsWidgets);
          expect(find.text(zh ? '历史记录' : 'History'), findsWidgets);
          expect(find.text(zh ? '7 天' : '7 days'), findsWidgets);
          expect(find.text(zh ? '暂无有效预留' : 'No active reservations'),
              findsWidgets);
          if (zh) expect(find.text('Working time'), findsNothing);
        });
      }
    }
  }
}
