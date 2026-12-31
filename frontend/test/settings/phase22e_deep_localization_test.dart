import 'dart:convert';
import 'dart:io';

import 'package:finishline/core/native/profile_recovery.dart';
import 'package:finishline/core/native/workspace_api.dart';
import 'package:finishline/design_system/adaptive/adaptive_design_host.dart';
import 'package:finishline/design_system/components/controls.dart';
import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/theme/appearance.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/features/settings/followup_grant.dart';
import 'package:finishline/features/settings/objective_dialogs.dart';
import 'package:finishline/features/settings/objective_followup_panel.dart';
import 'package:finishline/features/settings/objective_settings_panel.dart';
import 'package:finishline/features/settings/recovery_dialog.dart';
import 'package:finishline/l10n/generated/app_localizations.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

const _windows = Size(1440, 900);
const _android = Size(390, 844);

const _frame = Duration(milliseconds: 100);

const _actions = <String>[
  'objective.list',
  'objective.get',
  'objective.create',
  'objective.evaluate',
  'objective.reject',
  'objective.approve',
  'objective.followup.list',
  'objective.followup.review',
  'objective.followup.sharing',
  'objective.followup.evaluate',
  'settings.provider.list',
  'settings.backup.export',
  'settings.backup.discard',
];

class _Fixture {
  final calls = <String>[];

  bool empty = false;
  bool fail = false;

  Future<Object?> request(String action, Map<String, Object?> params) async {
    calls.add(action);

    if (fail) {
      throw const FormatException();
    }

    switch (action) {
      case 'objective.list':
        return {
          'records': [
            if (!empty)
              {'id': 'draft-1', 'title': 'Product launch', 'status': 'open'},
          ],
          'has_more': false,
        };

      case 'objective.get':
        return {
          'id': 'draft-1',
          'title': 'Product launch',
          'status': 'open',
          'revision': 3,
          'request_digest': 'fixture-digest',
          'shared_input': {'title': 'Product launch', 'timezone': 'Asia/Tokyo'},
        };

      case 'objective.followup.list':
        return {
          'items': [
            if (!empty) {'id': 'approved-1', 'title': 'Approved launch'},
          ],
          'has_more': false,
        };

      case 'objective.followup.review':
        return {
          'id': 'approved-1',
          'title': 'Approved launch',
          'revision': 2,
          'share_task_changes': false,
          'share_deadline': false,
          'manual_reassessment': true,
          'deadline_suggestion': true,
          'kind': params['kind'],
          'request_digest': 'fixture-review',
          'shared_input': {'title': 'Approved launch'},
          'last_suggestion': {'summary': 'Fixture suggestion'},
        };

      case 'settings.provider.list':
        return {
          'providers': [
            {'provider': 'openrouter', 'configured': true},
          ],
          'order': ['openrouter'],
        };

      default:
        throw StateError('Unexpected mutation $action');
    }
  }
}

Future<void> _frames(WidgetTester tester, [int count = 6]) async {
  for (var i = 0; i < count; i++) {
    await tester.pump(_frame);
  }
}

Future<void> _mount(
  WidgetTester tester,
  Widget child, {
  String language = 'en',
  Brightness brightness = Brightness.dark,
  Size size = _windows,
  double scale = 1,
  bool compact = false,
  bool reducedTransparency = false,
  _Fixture? fixture,
  List<String> actions = _actions,
}) async {
  tester.view.devicePixelRatio = 1;
  tester.view.physicalSize = size;

  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);

  final appearance = AppearanceController(
    initial: AppearanceSettings(
      mode: brightness == Brightness.dark ? ThemeMode.dark : ThemeMode.light,
      motion: MotionPreference.off,
      compactDensity: compact,
      reduceTransparency: reducedTransparency,
    ),
  );

  addTearDown(appearance.dispose);

  final backend = fixture ?? _Fixture();

  final api = WorkspaceApi(
    queue: NativeWorkspaceQueue(backend.request),
    actions: actions,
    isCurrent: () => true,
  );

  await tester.pumpWidget(
    ProviderScope(
      overrides: [workspaceApiProvider.overrideWithValue(api)],
      child: AppearanceScope(
        controller: appearance,
        child: MaterialApp(
          debugShowCheckedModeBanner: false,
          locale: Locale(language),
          supportedLocales: AppLocalizations.supportedLocales,
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          theme: AppTheme.build(ThemeFamily.champagneGold, brightness).copyWith(
            platform: size.width >= 1024
                ? TargetPlatform.windows
                : TargetPlatform.android,
          ),
          themeAnimationDuration: Duration.zero,
          builder: (context, content) {
            return MediaQuery(
              data: MediaQuery.of(
                context,
              ).copyWith(textScaler: TextScaler.linear(scale)),
              child: AdaptiveDesignHost(child: content!),
            );
          },
          home: Scaffold(
            body: SafeArea(child: SingleChildScrollView(child: child)),
          ),
        ),
      ),
    ),
  );

  await _frames(tester);
}

Finder _key(String value) {
  return find.byKey(ValueKey(value));
}

AppButton _button(WidgetTester tester, String key) {
  return tester.widget<AppButton>(_key(key));
}

Future<void> _tap(WidgetTester tester, Finder finder) async {
  expect(finder, findsOneWidget);

  await tester.ensureVisible(finder);
  await tester.pump(_frame);
  await tester.tap(finder);
  await _frames(tester);
}

Future<void> _enter(WidgetTester tester, String key, String value) async {
  final finder = _key(key);

  await tester.ensureVisible(finder);
  await tester.pump(_frame);
  await tester.enterText(finder, value);
  await tester.pump(_frame);
}

void main() {
  group('Phase 22E ARB', () {
    late Map<String, dynamic> en;
    late Map<String, dynamic> zh;

    setUpAll(() {
      en =
          jsonDecode(File('lib/l10n/app_en.arb').readAsStringSync())
              as Map<String, dynamic>;

      zh =
          jsonDecode(File('lib/l10n/app_zh.arb').readAsStringSync())
              as Map<String, dynamic>;
    });

    bool relevant(String key) {
      return key.startsWith('rec') ||
          key.startsWith('obj') ||
          key.startsWith('reassess');
    }

    test('English and Chinese keys match', () {
      final english = en.keys.where(relevant).toSet();
      final chinese = zh.keys.where(relevant).toSet();

      expect(english, isNotEmpty);
      expect(chinese, unorderedEquals(english));
    });

    test('Required deep Settings keys exist', () {
      const keys = [
        'recExportTitle',
        'recRestoreTitle',
        'recSwitchProfile',
        'recPassword',
        'recKey',
        'recInvalidPassword',
        'recPasswordMismatch',
        'recRestartRequired',
        'recRestoreSuccess',
        'recDestinationExists',
        'objTitle',
        'objCreate',
        'objOutcome',
        'objConsent',
        'objInvalidOpenRouter',
        'objApproveRoute',
        'objSharedData',
        'objStatusApproved',
        'objStatusRejected',
        'reassessTitle',
        'reassessConsent',
        'reassessRequest',
        'reassessShareTasks',
        'reassessShareDeadline',
        'reassessPreviousDescription',
      ];

      for (final key in keys) {
        expect(en[key], isA<String>(), reason: 'Missing English key $key');

        expect(zh[key], isA<String>(), reason: 'Missing Chinese key $key');

        expect((en[key] as String).trim(), isNotEmpty);

        expect((zh[key] as String).trim(), isNotEmpty);

        expect(zh[key], isNot(en[key]), reason: 'Untranslated key $key');
      }
    });

    test('Parameterized messages retain placeholders', () {
      const parameters = {
        'objTimeZone': ['zone'],
        'objApproveTitle': ['route'],
        'objEvidence': ['evidence'],
        'objRevision': ['revision'],
        'objPage': ['number'],
        'objTradeoff': ['label', 'value'],
      };

      for (final entry in parameters.entries) {
        for (final parameter in entry.value) {
          expect(en[entry.key], contains('{$parameter}'));

          expect(zh[entry.key], contains('{$parameter}'));

          final metadata = en['@${entry.key}'] as Map<String, dynamic>;

          final placeholders = metadata['placeholders'] as Map<String, dynamic>;

          expect(placeholders.containsKey(parameter), isTrue);
        }
      }
    });

    test('Deep Settings files use localization extension', () {
      const files = [
        'recovery_dialog.dart',
        'objective_dialogs.dart',
        'objective_settings_panel.dart',
        'objective_followup_panel.dart',
      ];

      for (final file in files) {
        final source = File('lib/features/settings/$file').readAsStringSync();

        expect(source, contains('context.l10n'), reason: file);

        expect(source, isNot(contains('workspaceErrorMessage(')), reason: file);

        expect(source, isNot(contains('fontSize:')), reason: file);

        expect(source, isNot(contains('Color(0x')), reason: file);

        expect(source, isNot(contains('TextScaler.noScaling')), reason: file);

        expect(source, isNot(contains('TextScaler.linear(')), reason: file);
      }
    });

    test('No known English UI literals remain', () {
      const forbidden = [
        'Export encrypted backup',
        'Restore portable backup',
        'Create objective draft',
        'Confirm API request',
        'Reject objective draft',
        'AI-assisted objectives',
        'Review approved objectives',
        'Share the objective deadline',
        'Save sharing preferences',
        'Request suggestion',
        'Previous suggestion',
      ];

      const files = [
        'recovery_dialog.dart',
        'objective_dialogs.dart',
        'objective_settings_panel.dart',
        'objective_followup_panel.dart',
      ];

      for (final file in files) {
        final source = File('lib/features/settings/$file').readAsStringSync();

        for (final phrase in forbidden) {
          expect(
            source,
            isNot(contains(phrase)),
            reason: '$file contains $phrase',
          );
        }
      }
    });
  });

  group('Phase 22E credential safety', () {
    test('Short backup password remains rejected', () {
      expect(
        () => PortableCredential.encode('short', kind: 1),
        throwsFormatException,
      );
    });

    test('Twelve UTF-8 bytes remain accepted', () {
      final bytes = PortableCredential.encode('123456789012', kind: 1);

      try {
        expect(bytes.length, 12);
      } finally {
        bytes.fillRange(0, bytes.length, 0);
      }
    });

    test('UTF-8 byte validation supports Chinese', () {
      final bytes = PortableCredential.encode('测试密码', kind: 1);

      try {
        expect(bytes.length, 12);
      } finally {
        bytes.fillRange(0, bytes.length, 0);
      }
    });

    test('Empty recovery key remains rejected', () {
      expect(
        () => PortableCredential.encode('', kind: 2),
        throwsFormatException,
      );
    });

    test('Oversized backup password remains rejected', () {
      expect(
        () => PortableCredential.encode(List.filled(1025, 'a').join(), kind: 1),
        throwsFormatException,
      );
    });

    test('Unconfirmed AI allocation remains rejected', () {
      expect(
        () => FollowupGrant.create(
          provider: 'openrouter',
          model: 'fixture:free',
          remainingRequests: '1',
          confirmed: false,
          checkedAt: DateTime.utc(2026),
        ),
        throwsFormatException,
      );
    });

    test('Paid OpenRouter model remains rejected', () {
      expect(
        () => FollowupGrant.create(
          provider: 'openrouter',
          model: 'fixture-paid',
          remainingRequests: '10',
          confirmed: true,
          checkedAt: DateTime.utc(2026),
        ),
        throwsFormatException,
      );
    });

    test('Valid free followup grant preserves contract', () {
      final checked = DateTime.utc(2026, 12, 31);

      final grant = FollowupGrant.create(
        provider: 'openrouter',
        model: 'fixture:free',
        remainingRequests: '5',
        confirmed: true,
        checkedAt: checked,
      );

      expect(grant['provider'], 'openrouter');
      expect(grant['model'], 'fixture:free');
      expect(grant['verified_free'], isTrue);
      expect(grant['remaining_requests'], 5);

      expect(
        grant['valid_until'],
        checked.add(FollowupGrant.validity).toIso8601String(),
      );
    });
  });

  group('Phase 22E recovery', () {
    testWidgets('English export dialog', (tester) async {
      await _mount(
        tester,
        const RecoveryDialog(operation: RecoveryOperation.export),
      );

      expect(find.text('Export encrypted backup'), findsOneWidget);

      expect(find.text('Generate password'), findsOneWidget);

      expect(find.text('Create backup'), findsOneWidget);

      expect(_button(tester, 'recovery-submit').onPressed, isNull);

      expect(tester.takeException(), isNull);
    });

    testWidgets('Chinese export dialog', (tester) async {
      await _mount(
        tester,
        const RecoveryDialog(operation: RecoveryOperation.export),
        language: 'zh',
        size: _android,
      );

      expect(find.text('导出加密备份'), findsOneWidget);
      expect(find.text('生成密码'), findsOneWidget);
      expect(find.text('复制密码'), findsOneWidget);
      expect(find.text('创建备份'), findsOneWidget);

      expect(find.text('Export encrypted backup'), findsNothing);

      expect(tester.takeException(), isNull);
    });

    testWidgets('Chinese restore dialog', (tester) async {
      await _mount(
        tester,
        const RecoveryDialog(operation: RecoveryOperation.restore),
        language: 'zh',
      );

      expect(find.text('恢复便携式备份'), findsOneWidget);
      expect(find.text('恢复密钥'), findsOneWidget);

      expect(find.text('选择备份并恢复'), findsOneWidget);

      expect(_button(tester, 'recovery-submit').onPressed, isNull);

      expect(tester.takeException(), isNull);
    });

    testWidgets('Password validation is localized', (tester) async {
      final fixture = _Fixture();

      await _mount(
        tester,
        const RecoveryDialog(operation: RecoveryOperation.export),
        language: 'zh',
        fixture: fixture,
      );

      await _enter(tester, 'recovery-credential', 'short');

      await _enter(tester, 'recovery-confirmation', 'different');

      await _tap(tester, _key('recovery-consent'));

      await _tap(tester, _key('recovery-submit'));

      expect(find.text('两次输入的密码不一致。'), findsOneWidget);

      expect(find.text('请输入长度为 12 至 1024 个 UTF-8 字节的备份密码。'), findsOneWidget);

      expect(fixture.calls, isEmpty);
      expect(tester.takeException(), isNull);
    });

    testWidgets('Generated credentials reset confirmation', (tester) async {
      await _mount(
        tester,
        const RecoveryDialog(operation: RecoveryOperation.export),
      );

      await _tap(tester, _key('recovery-consent'));

      expect(_button(tester, 'recovery-submit').onPressed, isNotNull);

      await _tap(tester, find.text('Generate password'));

      expect(_button(tester, 'recovery-submit').onPressed, isNull);

      final fields = tester
          .widgetList<EditableText>(find.byType(EditableText))
          .toList();

      expect(fields, hasLength(2));

      expect(fields.first.controller.text, isNotEmpty);

      expect(fields.first.controller.text, fields.last.controller.text);

      expect(tester.takeException(), isNull);
    });

    testWidgets('Credential visibility tooltip is translated', (tester) async {
      await _mount(
        tester,
        const RecoveryDialog(operation: RecoveryOperation.export),
        language: 'zh',
      );

      expect(find.byTooltip('显示凭据'), findsOneWidget);

      await _tap(tester, find.byTooltip('显示凭据'));

      expect(find.byTooltip('隐藏凭据'), findsOneWidget);

      expect(tester.takeException(), isNull);
    });
  });

  group('Phase 22E objectives', () {
    testWidgets('Chinese creation dialog preserves timezone', (tester) async {
      await _mount(
        tester,
        const ObjectiveCreateDialog(timezone: 'Asia/Tokyo'),
        language: 'zh',
      );

      expect(find.text('创建目标草稿'), findsOneWidget);
      expect(find.text('保存本地草稿'), findsOneWidget);

      expect(find.text('时区：Asia/Tokyo'), findsOneWidget);

      final toggle = tester.widget<SwitchListTile>(
        _key('objective-share-context'),
      );

      expect(toggle.value, isFalse);
      expect(tester.takeException(), isNull);
    });

    testWidgets('Empty Chinese objective is rejected', (tester) async {
      await _mount(
        tester,
        const ObjectiveCreateDialog(timezone: 'Asia/Tokyo'),
        language: 'zh',
      );

      await _tap(tester, _key('objective-save-draft'));

      expect(find.text('请输入预期成果。'), findsOneWidget);

      expect(tester.takeException(), isNull);
    });

    testWidgets('English objective sharing defaults to local', (tester) async {
      await _mount(tester, const ObjectiveCreateDialog(timezone: 'UTC'));

      expect(find.text('Allow sharing additional context'), findsOneWidget);

      expect(
        tester.widget<SwitchListTile>(_key('objective-share-context')).value,
        isFalse,
      );
    });

    testWidgets('API request requires consent', (tester) async {
      await _mount(
        tester,
        const ObjectiveGrantDialog(providers: ['openrouter']),
        language: 'zh',
      );

      expect(find.text('确认 API 请求'), findsOneWidget);
      expect(find.text('OpenRouter'), findsOneWidget);

      expect(_button(tester, 'objective-evaluate').onPressed, isNull);

      expect(tester.takeException(), isNull);
    });

    testWidgets('Changing a model invalidates API consent', (tester) async {
      await _mount(
        tester,
        const ObjectiveGrantDialog(providers: ['openrouter']),
      );

      await _tap(tester, _key('objective-api-consent'));

      expect(_button(tester, 'objective-evaluate').onPressed, isNotNull);

      await _enter(tester, 'objective-model', 'fixture:free');

      expect(_button(tester, 'objective-evaluate').onPressed, isNull);

      expect(tester.takeException(), isNull);
    });

    testWidgets('Chinese paid model validation', (tester) async {
      await _mount(
        tester,
        const ObjectiveGrantDialog(providers: ['openrouter']),
        language: 'zh',
      );

      await _enter(tester, 'objective-model', 'fixture-paid');

      await _enter(tester, 'objective-remaining', '10');

      await _enter(tester, 'objective-validity', '5');

      await _tap(tester, _key('objective-api-consent'));

      await _tap(tester, _key('objective-evaluate'));

      expect(find.text('请选择经过验证且以 :free 结尾的 OpenRouter 模型。'), findsOneWidget);

      expect(tester.takeException(), isNull);
    });

    testWidgets('Validity above 15 minutes is rejected', (tester) async {
      await _mount(
        tester,
        const ObjectiveGrantDialog(providers: ['openrouter']),
      );

      await _enter(tester, 'objective-model', 'fixture:free');

      await _enter(tester, 'objective-remaining', '10');

      await _enter(tester, 'objective-validity', '16');

      await _tap(tester, _key('objective-api-consent'));

      await _tap(tester, _key('objective-evaluate'));

      expect(
        find.text('Enter a current, verified free allocation.'),
        findsOneWidget,
      );

      expect(tester.takeException(), isNull);
    });

    testWidgets('Empty provider list is handled safely', (tester) async {
      await _mount(
        tester,
        const ObjectiveGrantDialog(providers: []),
        language: 'zh',
      );

      expect(find.text('请先添加 API 密钥并启用服务商。'), findsOneWidget);

      expect(_key('objective-evaluate'), findsNothing);

      expect(tester.takeException(), isNull);
    });

    testWidgets('Rejection requires a reason', (tester) async {
      await _mount(tester, const ObjectiveRejectDialog(), language: 'zh');

      expect(find.text('拒绝目标草稿'), findsOneWidget);

      expect(_button(tester, 'objective-confirm-rejection').onPressed, isNull);

      await _enter(tester, 'objective-rejection-reason', '需要进一步评估');

      expect(
        _button(tester, 'objective-confirm-rejection').onPressed,
        isNotNull,
      );

      expect(tester.takeException(), isNull);
    });

    testWidgets('Chinese objective catalogue', (tester) async {
      final fixture = _Fixture();

      await _mount(
        tester,
        const ObjectiveSettingsPanel(),
        language: 'zh',
        fixture: fixture,
      );

      expect(find.text('AI 辅助目标规划'), findsOneWidget);
      expect(find.text('Product launch'), findsOneWidget);
      expect(find.text('待处理'), findsOneWidget);
      expect(find.text('open'), findsNothing);

      expect(fixture.calls, ['objective.list']);

      expect(tester.takeException(), isNull);
    });

    testWidgets('Empty objectives are translated', (tester) async {
      final fixture = _Fixture()..empty = true;

      await _mount(
        tester,
        const ObjectiveSettingsPanel(),
        language: 'zh',
        fixture: fixture,
      );

      expect(find.text('暂无已保存的目标'), findsOneWidget);

      expect(tester.takeException(), isNull);
    });

    testWidgets('Disconnected runtime uses localized message', (tester) async {
      final fixture = _Fixture();

      await _mount(
        tester,
        const ObjectiveSettingsPanel(),
        language: 'zh',
        actions: const [],
        fixture: fixture,
      );

      expect(find.text('请连接更新后的本地运行环境以使用目标评估功能。'), findsOneWidget);

      expect(fixture.calls, isEmpty);
      expect(tester.takeException(), isNull);
    });

    testWidgets('Disclosure keeps the original JSON data', (tester) async {
      final fixture = _Fixture();

      await _mount(
        tester,
        const ObjectiveSettingsPanel(),
        language: 'zh',
        fixture: fixture,
      );

      await _tap(tester, _key('objective-record-draft-1'));

      expect(find.text('共享前检查数据'), findsOneWidget);

      expect(find.text('即将共享的数据'), findsOneWidget);

      final disclosure = tester.widget<SelectableText>(
        find.byType(SelectableText).first,
      );

      final payload = jsonDecode(disclosure.data!) as Map<String, dynamic>;

      expect(payload['title'], 'Product launch');
      expect(payload['timezone'], 'Asia/Tokyo');

      expect(fixture.calls, ['objective.list', 'objective.get']);

      expect(tester.takeException(), isNull);
    });

    testWidgets('Repository failure is translated', (tester) async {
      final fixture = _Fixture()..fail = true;

      await _mount(
        tester,
        const ObjectiveSettingsPanel(),
        language: 'zh',
        fixture: fixture,
      );

      expect(find.text('目标暂不可用'), findsOneWidget);

      expect(find.text('重试'), findsOneWidget);

      expect(tester.takeException(), isNull);
    });
  });

  group('Phase 22E followup', () {
    testWidgets('Chinese reassessment panel', (tester) async {
      await _mount(tester, const ObjectiveFollowupPanel(), language: 'zh');

      expect(find.text('目标重新评估'), findsOneWidget);

      expect(find.text('查看已批准的目标'), findsOneWidget);

      expect(tester.takeException(), isNull);
    });

    testWidgets('Unsupported followup stays disabled', (tester) async {
      await _mount(tester, const ObjectiveFollowupPanel(), actions: const []);

      expect(_button(tester, 'followup-open').onPressed, isNull);

      expect(tester.takeException(), isNull);
    });

    testWidgets('Empty approved objectives are localized', (tester) async {
      final fixture = _Fixture()..empty = true;

      await _mount(
        tester,
        const ObjectiveFollowupPanel(),
        language: 'zh',
        fixture: fixture,
      );

      await _tap(tester, _key('followup-open'));

      expect(find.text('暂无已批准的目标。'), findsOneWidget);

      expect(fixture.calls, ['objective.followup.list']);

      expect(tester.takeException(), isNull);
    });

    testWidgets('Sharing changes invalidate consent', (tester) async {
      final fixture = _Fixture();

      await _mount(
        tester,
        const ObjectiveFollowupPanel(),
        language: 'zh',
        fixture: fixture,
      );

      await _tap(tester, _key('followup-open'));

      await _tap(tester, _key('followup-record-approved-1'));

      expect(find.text('共享手动修改的任务信息'), findsOneWidget);

      expect(find.text('共享目标截止日期'), findsOneWidget);

      expect(find.text('即将发送的信息'), findsOneWidget);

      expect(find.text('上次建议'), findsOneWidget);

      await _tap(tester, _key('followup-consent'));

      expect(_button(tester, 'followup-request').onPressed, isNotNull);

      await _tap(tester, _key('followup-share-tasks'));

      expect(_button(tester, 'followup-request').onPressed, isNull);

      expect(_button(tester, 'followup-save-sharing').onPressed, isNotNull);

      expect(fixture.calls, [
        'objective.followup.list',
        'objective.followup.review',
      ]);

      expect(tester.takeException(), isNull);
    });
  });

  group('Phase 22E responsive', () {
    const sizes = [
      Size(320, 568),
      Size(360, 800),
      Size(390, 844),
      Size(412, 915),
      Size(844, 390),
      Size(768, 1024),
      Size(1024, 768),
      Size(1280, 720),
      Size(1440, 900),
      Size(1920, 1080),
    ];

    for (final size in sizes) {
      for (final brightness in Brightness.values) {
        for (final language in ['en', 'zh']) {
          testWidgets('${size.width}x${size.height} '
              '${brightness.name} $language', (tester) async {
            await _mount(
              tester,
              const Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  RecoveryDialog(operation: RecoveryOperation.export),
                  ObjectiveCreateDialog(timezone: 'Asia/Tokyo'),
                  ObjectiveGrantDialog(providers: ['openrouter']),
                  ObjectiveRejectDialog(),
                  ObjectiveSettingsPanel(),
                  ObjectiveFollowupPanel(),
                ],
              ),
              language: language,
              brightness: brightness,
              size: size,
            );

            expect(_key('recovery-submit'), findsOneWidget);

            expect(_key('objective-save-draft'), findsOneWidget);

            expect(_key('followup-open'), findsOneWidget);

            expect(
              tester.takeException(),
              isNull,
              reason: '$size $language $brightness',
            );
          });
        }
      }
    }
  });

  group('Phase 22E accessibility', () {
    for (final scale in [1.3, 1.5, 2.0]) {
      for (final language in ['en', 'zh']) {
        for (final brightness in Brightness.values) {
          testWidgets('$language ${brightness.name} scale $scale', (
            tester,
          ) async {
            await _mount(
              tester,
              const Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  RecoveryDialog(operation: RecoveryOperation.restore),
                  ObjectiveCreateDialog(timezone: 'Asia/Tokyo'),
                  ObjectiveGrantDialog(providers: ['openrouter']),
                  ObjectiveRejectDialog(),
                  ObjectiveFollowupPanel(),
                ],
              ),
              language: language,
              brightness: brightness,
              size: _android,
              scale: scale,
            );

            expect(_key('recovery-submit'), findsOneWidget);

            expect(_key('objective-evaluate'), findsOneWidget);

            expect(tester.takeException(), isNull);
          });
        }
      }
    }

    testWidgets('Reduced transparency remains supported', (tester) async {
      await _mount(
        tester,
        const ObjectiveSettingsPanel(),
        language: 'zh',
        reducedTransparency: true,
      );

      expect(find.text('AI 辅助目标规划'), findsOneWidget);

      expect(tester.takeException(), isNull);
    });

    testWidgets('Compact density remains supported', (tester) async {
      await _mount(
        tester,
        const ObjectiveFollowupPanel(),
        compact: true,
        size: _android,
      );

      expect(find.text('Review approved objectives'), findsOneWidget);

      expect(tester.takeException(), isNull);
    });

    testWidgets('Confirmation control exposes semantics', (tester) async {
      final semantics = tester.ensureSemantics();

      try {
        await _mount(
          tester,
          const RecoveryDialog(operation: RecoveryOperation.export),
          language: 'zh',
        );

        expect(find.bySemanticsLabel(RegExp('我已了解')), findsWidgets);

        expect(tester.takeException(), isNull);
      } finally {
        semantics.dispose();
      }
    });

    testWidgets('Keyboard leaves draft action reachable', (tester) async {
      await _mount(
        tester,
        const ObjectiveCreateDialog(timezone: 'Asia/Tokyo'),
        language: 'zh',
        size: _android,
      );

      tester.view.viewInsets = const FakeViewPadding(bottom: 300);

      addTearDown(tester.view.resetViewInsets);

      await _frames(tester);

      final action = _key('objective-save-draft');

      await tester.ensureVisible(action);
      await _frames(tester);

      expect(action.hitTestable(), findsOneWidget);
      expect(tester.takeException(), isNull);
    });
  });
}
