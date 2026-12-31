import 'dart:convert';
import 'dart:io';

import 'package:finishline/core/configuration/time_zone_preferences.dart';
import 'package:finishline/core/native/native_protocol.dart';
import 'package:finishline/core/native/native_runtime.dart';
import 'package:finishline/core/native/workspace_api.dart';
import 'package:finishline/core/time/calendar_time.dart';
import 'package:finishline/design_system/adaptive/adaptive_design_host.dart';
import 'package:finishline/design_system/components/time_zone_input.dart';
import 'package:finishline/design_system/localization/localization_extension.dart';
import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/theme/appearance.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/design_system/tokens/typography.dart';
import 'package:finishline/features/execution/application/notification_access.dart';
import 'package:finishline/features/planning/application/planning_defaults.dart';
import 'package:finishline/features/planning/domain/planning_data.dart';
import 'package:finishline/features/runtime/runtime_controller.dart';
import 'package:finishline/features/runtime/runtime_screen.dart';
import 'package:finishline/features/settings/notification_settings_panel.dart';
import 'package:finishline/features/settings/planning_settings_panel.dart';
import 'package:finishline/features/settings/provider_settings_panel.dart';
import 'package:finishline/features/settings/recovery_settings_panel.dart';
import 'package:finishline/features/settings/security_settings_panel.dart';
import 'package:finishline/features/settings/settings_components.dart';
import 'package:finishline/features/settings/time_zone_settings_panel.dart';
import 'package:finishline/l10n/generated/app_localizations.dart';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

const _windows = Size(1440, 900);
const _android = Size(390, 844);

const _frame = Duration(milliseconds: 100);

const _actions = <String>[
  'settings.status',
  'settings.backup.check',
  'settings.backup.export',
  'settings.provider.list',
  'settings.provider.save',
  'settings.provider.verify',
  'settings.provider.delete',
  'settings.provider.order',
];

const _capabilities = NativeCapabilities(
  protocolVersion: 1,
  actions: _actions,
  maxRequestBytes: 1048576,
  maxResponseBytes: 4194304,
  maxConcurrentRequests: 8,
  defaultTimeoutMs: 30000,
  maxTimeoutMs: 120000,
);

class _FakeRuntime implements RuntimeGateway {
  _FakeRuntime({
    this.fail = false,
  });

  final bool fail;

  RuntimePhase _phase = RuntimePhase.stopped;

  int openCount = 0;
  int closeCount = 0;

  @override
  RuntimePhase get phase => _phase;

  @override
  Future<NativeCapabilities> open() async {
    openCount++;

    if (fail) {
      throw const NativeFailure(
        'runtime_failed',
        'Mock native failure',
      );
    }

    _phase = RuntimePhase.ready;

    return _capabilities;
  }

  @override
  Future<void> close() async {
    closeCount++;
    _phase = RuntimePhase.stopped;
  }
}

class _FakeNotifications extends NotificationAccess {
  _FakeNotifications({
    this.available = true,
    this.fail = false,
  });

  final bool available;
  final bool fail;

  int checks = 0;
  int requests = 0;

  @override
  bool get supported => available;

  @override
  Future<NotificationAccessStatus> status() async {
    checks++;

    if (fail) {
      throw StateError('Notification fixture failure');
    }

    return available
        ? NotificationAccessStatus.denied
        : NotificationAccessStatus.unsupported;
  }

  @override
  Future<NotificationAccessStatus> request() async {
    requests++;

    if (fail) {
      throw StateError('Notification fixture failure');
    }

    return available
        ? NotificationAccessStatus.allowed
        : NotificationAccessStatus.unsupported;
  }
}

class _FakePlanningStore implements PlanningDefaultsStore {
  _FakePlanningStore({
    this.failLoad = false,
    this.failSave = false,
  });

  final bool failLoad;
  final bool failSave;

  PlanningPreferences value = const PlanningPreferences();

  int saves = 0;

  @override
  Future<PlanningPreferences> load() async {
    if (failLoad) {
      throw StateError('Planning fixture load failure');
    }

    return value;
  }

  @override
  Future<void> save(
    PlanningPreferences preferences,
  ) async {
    if (failSave) {
      throw StateError('Planning fixture save failure');
    }

    saves++;
    value = preferences;
  }
}

class _FakeZoneStore implements TimeZoneStore {
  TimeZonePreferences? value;

  @override
  Future<TimeZonePreferences?> read() async {
    return value;
  }

  @override
  Future<void> write(
    TimeZonePreferences preferences,
  ) async {
    value = preferences;
  }
}

class _SettingsFixture {
  _SettingsFixture({
    this.configured = false,
    this.backupAvailable = true,
    this.credentialsAvailable = true,
    this.failStatus = false,
    this.failProviders = false,
  });

  final bool configured;
  final bool backupAvailable;
  final bool credentialsAvailable;
  final bool failStatus;
  final bool failProviders;

  final calls = <String>[];

  Map<String, Object?> get providers => {
    'providers': [
      {
        'provider': 'groq',
        'configured': configured,
      },
      {
        'provider': 'openrouter',
        'configured': false,
      },
      {
        'provider': 'deepseek',
        'configured': false,
      },
    ],
    'order': [
      'groq',
      'openrouter',
      'deepseek',
    ],
  };

  Future<Object?> request(
    String action,
    Map<String, Object?> parameters,
  ) async {
    calls.add(action);

    switch (action) {
      case 'settings.status':
        if (failStatus) {
          throw const NativeFailure(
            'failed_precondition',
            'Fixture status unavailable',
          );
        }

        return {
          'provider_credentials': credentialsAvailable,
          'automatic_backup': backupAvailable,
        };

      case 'settings.backup.check':
        return {
          'created': true,
        };

      case 'settings.provider.list':
        if (failProviders) {
          throw const NativeFailure(
            'session_changed',
            'Fixture provider failure',
          );
        }

        return providers;

      case 'settings.provider.verify':
        return {
          'authenticated': true,
        };

      case 'settings.provider.delete':
      case 'settings.provider.save':
      case 'settings.provider.order':
        return providers;

      default:
        throw StateError(
          'Unexpected native fixture operation: $action',
        );
    }
  }
}

Future<void> _pumpFrames(
  WidgetTester tester,
) async {
  for (var i = 0; i < 8; i++) {
    await tester.pump(_frame);
  }

  expect(tester.takeException(), isNull);
}

Future<void> _tap(
  WidgetTester tester,
  Finder finder,
) async {
  expect(finder, findsOneWidget);

  await tester.ensureVisible(finder);

  await _pumpFrames(tester);

  await tester.tap(finder);

  await _pumpFrames(tester);
}

Future<void> _mount(
  WidgetTester tester, {
  required Widget child,
  Size size = _windows,
  Brightness brightness = Brightness.dark,
  String language = 'zh',
  double scale = 1,
  bool compact = false,
  bool reducedTransparency = false,
  bool connected = true,
  _SettingsFixture? fixture,
  _FakeRuntime? runtime,
  _FakeNotifications? notifications,
  _FakePlanningStore? planning,
  TimeZoneController? zoneController,
}) async {
  tester.view.devicePixelRatio = 1;
  tester.view.physicalSize = size;

  addTearDown(tester.view.resetDevicePixelRatio);
  addTearDown(tester.view.resetPhysicalSize);

  final appearance = AppearanceController(
    initial: AppearanceSettings(
      mode: brightness == Brightness.dark
          ? ThemeMode.dark
          : ThemeMode.light,
      motion: MotionPreference.off,
      compactDensity: compact,
      reduceTransparency: reducedTransparency,
    ),
  );

  addTearDown(appearance.dispose);

  final zone = zoneController ??
      TimeZoneController(
        store: _FakeZoneStore(),
        detector: () async => 'Asia/Tokyo',
      );

  if (zoneController == null) {
    addTearDown(zone.dispose);

    await zone.refreshDeviceZone();
  }

  final backend = fixture ?? _SettingsFixture();

  final gateway = runtime ?? _FakeRuntime();

  final container = ProviderContainer(
    overrides: [
      runtimeGatewayProvider.overrideWithValue(
        gateway,
      ),
      workspaceTransportProvider.overrideWithValue(
        backend.request,
      ),
      notificationAccessProvider.overrideWithValue(
        notifications ??
            _FakeNotifications(
              available: size.width < 1024,
            ),
      ),
      planningDefaultsStoreProvider.overrideWithValue(
        planning ?? _FakePlanningStore(),
      ),
    ],
  );

  addTearDown(container.dispose);

  if (connected) {
    await container
        .read(runtimeControllerProvider.notifier)
        .connect();
  }

  await tester.pumpWidget(
    UncontrolledProviderScope(
      container: container,
      child: AppearanceScope(
        controller: appearance,
        child: TimeZoneScope(
          controller: zone,
          child: MaterialApp(
            debugShowCheckedModeBanner: false,
            locale: Locale(language),
            supportedLocales:
                AppLocalizations.supportedLocales,
            localizationsDelegates:
                AppLocalizations.localizationsDelegates,
            theme: AppTheme.build(
              ThemeFamily.champagneGold,
              brightness,
            ).copyWith(
              platform: size.width >= 1024
                  ? TargetPlatform.windows
                  : TargetPlatform.android,
            ),
            themeAnimationDuration: Duration.zero,
            builder: (context, child) {
              return MediaQuery(
                data: MediaQuery.of(context).copyWith(
                  textScaler: TextScaler.linear(scale),
                ),
                child: AdaptiveDesignHost(
                  child: RepaintBoundary(
                    key: const ValueKey(
                      'phase22d-boundary',
                    ),
                    child: child!,
                  ),
                ),
              );
            },
            home: Scaffold(
              body: SafeArea(
                child: SingleChildScrollView(
                  child: SizedBox(
                    width: double.infinity,
                    child: child,
                  ),
                ),
              ),
            ),
          ),
        ),
      ),
    ),
  );

  await _pumpFrames(tester);
}

AppLocalizations _strings(
  WidgetTester tester,
) {
  return tester.element(
    find.byType(Scaffold).first,
  ).l10n;
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  setUpAll(() async {
    initializeCalendarTime();

    final fonts = FontLoader(AppTypography.family)
      ..addFont(
        rootBundle.load(
          'assets/fonts/inter/Inter-Regular.ttf',
        ),
      )
      ..addFont(
        rootBundle.load(
          'assets/fonts/inter/Inter-Bold.ttf',
        ),
      );

    await fonts.load();

    final icons = FontLoader('MaterialIcons')
      ..addFont(
        rootBundle.load(
          'fonts/MaterialIcons-Regular.otf',
        ),
      );

    await icons.load();
  });

  group('Phase 22D ARB integrity', () {
    late Map<String, dynamic> english;
    late Map<String, dynamic> chinese;

    setUpAll(() {
      english = jsonDecode(
        File('lib/l10n/app_en.arb').readAsStringSync(),
      ) as Map<String, dynamic>;

      chinese = jsonDecode(
        File('lib/l10n/app_zh.arb').readAsStringSync(),
      ) as Map<String, dynamic>;
    });

    test('English and Chinese settings keys match', () {
      final en = english.keys
          .where((key) => key.startsWith('settings'))
          .toSet();

      final zh = chinese.keys
          .where((key) => key.startsWith('settings'))
          .toSet();

      expect(zh, unorderedEquals(en));
    });

    test('Required Phase 22D keys exist', () {
      const keys = [
        'settingsDateTime',
        'settingsDefaultTimeZone',
        'settingsDeviceTimeZone',
        'settingsRefreshTimeZone',
        'settingsPlanningDefaults',
        'settingsMaximumFocus',
        'settingsPreparationBuffer',
        'settingsRecoveryBreak',
        'settingsNotificationUnsupported',
        'settingsAllowNotifications',
        'settingsOptionalProviders',
        'settingsNotConfigured',
        'settingsAddApiKey',
        'settingsSecurityRecovery',
        'settingsLocalRuntimeConnected',
        'settingsAutomaticBackupAvailable',
        'settingsBackupRecovery',
        'settingsExportBackup',
        'settingsRestoreBackup',
        'settingsManageProfiles',
        'settingsNativeRuntime',
        'settingsProtocolVersion',
        'settingsSupportedOperations',
        'settingsConcurrencyLimit',
        'settingsDisconnect',
      ];

      for (final key in keys) {
        expect(
          english[key],
          isA<String>(),
          reason: 'Missing English key $key',
        );

        expect(
          chinese[key],
          isA<String>(),
          reason: 'Missing Chinese key $key',
        );
      }
    });

    test('Settings translations are not empty', () {
      for (final entry in english.entries) {
        if (!entry.key.startsWith('settings')) {
          continue;
        }

        expect(
          entry.value.toString().trim(),
          isNotEmpty,
          reason: entry.key,
        );

        expect(
          chinese[entry.key],
          isA<String>(),
          reason: entry.key,
        );

        expect(
          chinese[entry.key].toString().trim(),
          isNotEmpty,
          reason: entry.key,
        );
      }
    });

    test('Chinese settings translations contain Chinese text', () {
      final chineseCharacters = RegExp(
        r'[\u3400-\u9fff]',
      );

      for (final entry in chinese.entries) {
        if (!entry.key.startsWith('settings')) {
          continue;
        }

        if (entry.key == 'settingsPercent') {
          continue;
        }

        expect(
          chineseCharacters.hasMatch(
            entry.value.toString(),
          ),
          isTrue,
          reason: 'Untranslated setting ${entry.key}',
        );
      }
    });

    test('Parameterized messages preserve placeholders', () {
      const keys = [
        'settingsCurrentOffset',
        'settingsMinuteRange',
        'settingsVerifyProvider',
        'settingsProviderVerified',
        'settingsRemoveProviderKey',
        'settingsAddProviderKey',
        'settingsReplaceProviderKey',
      ];

      final placeholder = RegExp(
        r'\{([A-Za-z][A-Za-z0-9_]*)\}',
      );

      Set<String> extract(String text) {
        return placeholder
            .allMatches(text)
            .map((match) => match.group(1)!)
            .toSet();
      }

      for (final key in keys) {
        final en = extract(english[key] as String);
        final zh = extract(chinese[key] as String);

        expect(en, isNotEmpty);

        expect(
          zh,
          unorderedEquals(en),
          reason: key,
        );

        final metadata =
            english['@$key'] as Map<String, dynamic>;

        final placeholders =
            metadata['placeholders'] as Map<String, dynamic>;

        expect(
          placeholders.keys,
          unorderedEquals(en),
          reason: key,
        );
      }
    });
  });

  group('Phase 22D workspace localization', () {
    testWidgets(
      'Chinese date and time panel',
      (tester) async {
        await _mount(
          tester,
          child: const TimeZoneSettingsPanel(),
        );

        expect(find.text('日期与时间'), findsOneWidget);
        expect(find.text('使用设备时区'), findsWidgets);
        expect(find.text('Asia/Tokyo'), findsOneWidget);

        expect(
          find.byTooltip('刷新设备时区'),
          findsOneWidget,
        );

        expect(
          find.text('Date & time'),
          findsNothing,
        );

        expect(
          find.byTooltip('Refresh device time zone'),
          findsNothing,
        );
      },
    );

    testWidgets(
      'English date and time panel',
      (tester) async {
        await _mount(
          tester,
          language: 'en',
          child: const TimeZoneSettingsPanel(),
        );

        expect(
          find.text('Date & time'),
          findsOneWidget,
        );

        expect(
          find.byTooltip('Refresh device time zone'),
          findsOneWidget,
        );
      },
    );

    testWidgets(
      'Chinese UTC offset preserves its identifier',
      (tester) async {
        await _mount(
          tester,
          child: const TimeZoneSettingsPanel(),
        );

        final l = _strings(tester);

        expect(
          find.text(
            l.settingsCurrentOffset(
              timeZoneOffsetLabel('Asia/Tokyo'),
            ),
          ),
          findsOneWidget,
        );
      },
    );

    testWidgets(
      'Unavailable device zone shows Chinese fallback',
      (tester) async {
        final controller = TimeZoneController(
          detector: () async => null,
        );

        addTearDown(controller.dispose);

        await controller.refreshDeviceZone();

        await _mount(
          tester,
          zoneController: controller,
          child: const TimeZoneSettingsPanel(),
        );

        final l = _strings(tester);

        expect(
          find.text(l.settingsTimeZoneUnavailable),
          findsOneWidget,
        );

        expect(
          find.text(l.settingsTimeZoneFallback),
          findsOneWidget,
        );
      },
    );

    testWidgets(
      'Manual time zone picker is localized',
      (tester) async {
        await _mount(
          tester,
          child: AppTimeZoneInput(
            value: 'Asia/Tokyo',
            onChanged: (_) {},
          ),
        );

        await _tap(
          tester,
          find.byType(TextFormField),
        );

        final l = _strings(tester);

        expect(
          find.text(l.settingsSelectTimeZone),
          findsWidgets,
        );

        expect(
          find.text(l.cancel),
          findsOneWidget,
        );

        expect(
          find.text('Search time zones'),
          findsNothing,
        );
      },
    );

    testWidgets(
      'Chinese planning defaults',
      (tester) async {
        await _mount(
          tester,
          child: const PlanningSettingsPanel(),
        );

        expect(
          find.text('默认计划设置'),
          findsOneWidget,
        );

        expect(
          find.text('保存默认计划设置'),
          findsOneWidget,
        );

        expect(
          find.text('重置字段'),
          findsOneWidget,
        );

        expect(
          find.byType(TextFormField),
          findsNWidgets(3),
        );

        expect(
          find.text('Planning defaults'),
          findsNothing,
        );
      },
    );

    testWidgets(
      'Planning inputs use localized labels and units',
      (tester) async {
        await _mount(
          tester,
          child: const PlanningSettingsPanel(),
        );

        final l = _strings(tester);

        final fields = tester.widgetList<TextField>(
          find.byType(TextField),
        ).toList();

        expect(fields, hasLength(3));

        expect(
          fields[0].decoration?.labelText,
          l.settingsMaximumFocus,
        );

        expect(
          fields[1].decoration?.labelText,
          l.settingsPreparationBuffer,
        );

        expect(
          fields[2].decoration?.labelText,
          l.settingsRecoveryBreak,
        );

        for (final field in fields) {
          expect(
            field.decoration?.suffixText,
            l.settingsMinuteUnit,
          );
        }
      },
    );

    testWidgets(
      'Planning rejects excessive minutes in Chinese',
      (tester) async {
        final store = _FakePlanningStore();

        await _mount(
          tester,
          planning: store,
          child: const PlanningSettingsPanel(),
        );

        final l = _strings(tester);

        await tester.enterText(
          find.byType(TextFormField).first,
          '1441',
        );

        await _tap(
          tester,
          find.text(l.settingsPlanningSave),
        );

        expect(
          find.text(
            l.settingsMinuteRange(0, 1440),
          ),
          findsOneWidget,
        );

        expect(store.saves, 0);
      },
    );

    testWidgets(
      'Planning accepts boundary values',
      (tester) async {
        final store = _FakePlanningStore();

        await _mount(
          tester,
          planning: store,
          child: const PlanningSettingsPanel(),
        );

        final l = _strings(tester);

        await tester.enterText(
          find.byType(TextFormField).first,
          '1440',
        );

        await _tap(
          tester,
          find.text(l.settingsPlanningSave),
        );

        expect(store.saves, 1);

        expect(store.value.maxFocusMinutes, 1440);

        expect(
          find.text(l.settingsPlanningSaved),
          findsOneWidget,
        );
      },
    );

    testWidgets(
      'Planning save failure is localized',
      (tester) async {
        await _mount(
          tester,
          planning: _FakePlanningStore(
            failSave: true,
          ),
          child: const PlanningSettingsPanel(),
        );

        final l = _strings(tester);

        await _tap(
          tester,
          find.text(l.settingsPlanningSave),
        );

        expect(
          find.text(l.settingsPlanningSaveFailed),
          findsOneWidget,
        );
      },
    );

    testWidgets(
      'Planning load failure is localized',
      (tester) async {
        await _mount(
          tester,
          planning: _FakePlanningStore(
            failLoad: true,
          ),
          child: const PlanningSettingsPanel(),
        );

        final l = _strings(tester);

        expect(
          find.text(l.settingsPlanningLoadFailed),
          findsOneWidget,
        );
      },
    );
  });

  group('Phase 22D notifications', () {
    testWidgets(
      'Windows unsupported notice is localized',
      (tester) async {
        await _mount(
          tester,
          notifications: _FakeNotifications(
            available: false,
          ),
          child: const NotificationSettingsPanel(),
        );

        final l = _strings(tester);

        expect(find.text('通知'), findsOneWidget);

        expect(
          find.text(l.settingsNotificationUnsupported),
          findsOneWidget,
        );

        expect(
          find.text('Notifications'),
          findsNothing,
        );
      },
    );

    testWidgets(
      'Android permission controls are localized',
      (tester) async {
        final access = _FakeNotifications();

        await _mount(
          tester,
          size: _android,
          notifications: access,
          child: const NotificationSettingsPanel(),
        );

        final l = _strings(tester);

        expect(
          find.text(l.settingsPermissionUnchecked),
          findsOneWidget,
        );

        await _tap(
          tester,
          find.text(l.settingsCheckPermission),
        );

        expect(access.checks, 1);

        expect(
          find.text(l.settingsNotificationsDenied),
          findsOneWidget,
        );

        await _tap(
          tester,
          find.text(l.settingsAllowNotifications),
        );

        expect(access.requests, 1);

        expect(
          find.text(l.settingsNotificationsAllowed),
          findsOneWidget,
        );
      },
    );

    testWidgets(
      'Android permission failure is localized',
      (tester) async {
        await _mount(
          tester,
          size: _android,
          notifications: _FakeNotifications(
            fail: true,
          ),
          child: const NotificationSettingsPanel(),
        );

        final l = _strings(tester);

        await _tap(
          tester,
          find.text(l.settingsCheckPermission),
        );

        expect(
          find.text(l.settingsNotificationCheckFailed),
          findsOneWidget,
        );
      },
    );
  });

  group('Phase 22D AI providers', () {
    testWidgets(
      'Provider names remain unchanged in Chinese',
      (tester) async {
        await _mount(
          tester,
          child: const ProviderSettingsPanel(),
        );

        final l = _strings(tester);

        expect(
          find.text(l.settingsOptionalProviders),
          findsOneWidget,
        );

        expect(find.text('Groq'), findsOneWidget);
        expect(find.text('OpenRouter'), findsOneWidget);
        expect(find.text('DeepSeek'), findsOneWidget);

        expect(
          find.text(l.settingsNotConfigured),
          findsNWidgets(3),
        );

        expect(
          find.text(l.settingsAddApiKey),
          findsNWidgets(3),
        );

        expect(
          find.text('Not configured'),
          findsNothing,
        );

        expect(
          find.text('Add API key'),
          findsNothing,
        );
      },
    );

    testWidgets(
      'English provider descriptions remain available',
      (tester) async {
        await _mount(
          tester,
          language: 'en',
          child: const ProviderSettingsPanel(),
        );

        expect(
          find.text('Optional AI providers'),
          findsOneWidget,
        );

        expect(
          find.text('Add API key'),
          findsNWidgets(3),
        );
      },
    );

    testWidgets(
      'API credential dialog is localized and obscured',
      (tester) async {
        await _mount(
          tester,
          child: const ProviderSettingsPanel(),
        );

        final l = _strings(tester);

        await _tap(
          tester,
          find.text(l.settingsAddApiKey).first,
        );

        expect(
          find.text(l.settingsAddProviderKey('Groq')),
          findsOneWidget,
        );

        final field = tester.widget<TextField>(
          find.byKey(
            const ValueKey('provider-secret-input'),
          ),
        );

        expect(field.obscureText, isTrue);
        expect(field.autocorrect, isFalse);
        expect(field.enableSuggestions, isFalse);

        expect(
          field.decoration?.labelText,
          l.settingsApiKey,
        );

        expect(
          find.text(l.settingsSaveEncryptedKey),
          findsOneWidget,
        );
      },
    );

    testWidgets(
      'Empty credential does not make a native request',
      (tester) async {
        final fixture = _SettingsFixture();

        await _mount(
          tester,
          fixture: fixture,
          child: const ProviderSettingsPanel(),
        );

        final l = _strings(tester);

        await _tap(
          tester,
          find.text(l.settingsAddApiKey).first,
        );

        await _tap(
          tester,
          find.text(l.settingsSaveEncryptedKey),
        );

        expect(
          find.text(l.settingsEnterApiKey),
          findsOneWidget,
        );

        expect(
          fixture.calls,
          isNot(contains('settings.provider.save')),
        );
      },
    );

    testWidgets(
      'Provider verification confirmation is localized',
      (tester) async {
        final fixture = _SettingsFixture(
          configured: true,
        );

        await _mount(
          tester,
          fixture: fixture,
          child: const ProviderSettingsPanel(),
        );

        final l = _strings(tester);

        await _tap(
          tester,
          find.text(l.settingsVerify),
        );

        expect(
          find.text(l.settingsVerifyProvider('Groq')),
          findsOneWidget,
        );

        expect(
          find.text(l.settingsVerifyProviderDescription),
          findsOneWidget,
        );

        await _tap(
          tester,
          find.text(l.cancel),
        );

        expect(
          fixture.calls,
          isNot(contains('settings.provider.verify')),
        );
      },
    );

    testWidgets(
      'Provider removal cancellation preserves credentials',
      (tester) async {
        final fixture = _SettingsFixture(
          configured: true,
        );

        await _mount(
          tester,
          fixture: fixture,
          child: const ProviderSettingsPanel(),
        );

        final l = _strings(tester);

        await _tap(
          tester,
          find.text(l.settingsRemoveKey),
        );

        expect(
          find.text(l.settingsRemoveProviderKey('Groq')),
          findsOneWidget,
        );

        await _tap(
          tester,
          find.text(l.cancel),
        );

        expect(
          fixture.calls,
          isNot(contains('settings.provider.delete')),
        );
      },
    );

    testWidgets(
      'Provider order dialog is localized',
      (tester) async {
        await _mount(
          tester,
          child: const ProviderSettingsPanel(),
        );

        final l = _strings(tester);

        await _tap(
          tester,
          find.text(l.settingsManageProviderOrder),
        );

        expect(
          find.text(l.settingsProviderOrder),
          findsOneWidget,
        );

        expect(
          find.byTooltip(l.settingsMoveUp),
          findsWidgets,
        );

        expect(
          find.byTooltip(l.settingsMoveDown),
          findsWidgets,
        );

        expect(
          find.text(l.settingsRestoreProviderOrder),
          findsOneWidget,
        );

        expect(
          find.text(l.settingsSaveProviderOrder),
          findsOneWidget,
        );
      },
    );

    testWidgets(
      'Provider loading failure is localized',
      (tester) async {
        await _mount(
          tester,
          fixture: _SettingsFixture(
            failProviders: true,
          ),
          child: const ProviderSettingsPanel(),
        );

        final l = _strings(tester);

        expect(
          find.text(l.settingsProvidersUnavailable),
          findsOneWidget,
        );

        expect(
          find.text(l.settingsConnectionChanged),
          findsOneWidget,
        );

        expect(
          find.text('Fixture provider failure'),
          findsNothing,
        );
      },
    );
  });

  group('Phase 22D security', () {
    testWidgets(
      'Security services use Chinese labels',
      (tester) async {
        await _mount(
          tester,
          child: const SecuritySettingsPanel(),
        );

        final l = _strings(tester);

        expect(
          find.text('安全与恢复'),
          findsOneWidget,
        );

        expect(
          find.text(l.settingsLocalRuntimeConnected),
          findsOneWidget,
        );

        expect(
          find.text(
            l.settingsCredentialStorageAvailable,
          ),
          findsOneWidget,
        );

        expect(
          find.text(
            l.settingsAutomaticBackupAvailable,
          ),
          findsOneWidget,
        );

        expect(
          find.text(l.settingsCheckLocalBackup),
          findsOneWidget,
        );

        expect(
          find.text(l.settingsPortableRecovery),
          findsOneWidget,
        );

        expect(
          find.text('Security and recovery'),
          findsNothing,
        );
      },
    );

    testWidgets(
      'Unavailable services use localized warnings',
      (tester) async {
        await _mount(
          tester,
          fixture: _SettingsFixture(
            backupAvailable: false,
            credentialsAvailable: false,
          ),
          child: const SecuritySettingsPanel(),
        );

        final l = _strings(tester);

        expect(
          find.text(
            l.settingsAutomaticBackupUnavailable,
          ),
          findsOneWidget,
        );

        expect(
          find.text(
            l.settingsCredentialStorageUnavailable,
          ),
          findsOneWidget,
        );
      },
    );

    testWidgets(
      'Backup confirmation uses Chinese labels',
      (tester) async {
        final fixture = _SettingsFixture();

        await _mount(
          tester,
          fixture: fixture,
          child: const SecuritySettingsPanel(),
        );

        final l = _strings(tester);

        await _tap(
          tester,
          find.text(l.settingsCheckLocalBackup),
        );

        expect(
          find.text(l.settingsCheckBackupTitle),
          findsOneWidget,
        );

        expect(
          find.text(l.settingsCheckBackupDescription),
          findsOneWidget,
        );

        await _tap(
          tester,
          find.text(l.cancel),
        );

        expect(
          fixture.calls,
          isNot(contains('settings.backup.check')),
        );
      },
    );

    testWidgets(
      'Confirmed mock backup shows translated result',
      (tester) async {
        final fixture = _SettingsFixture();

        await _mount(
          tester,
          fixture: fixture,
          child: const SecuritySettingsPanel(),
        );

        final l = _strings(tester);

        await _tap(
          tester,
          find.text(l.settingsCheckLocalBackup),
        );

        await _tap(
          tester,
          find.text(l.settingsCheckBackup),
        );

        expect(
          fixture.calls.where(
            (action) => action == 'settings.backup.check',
          ),
          hasLength(1),
        );

        expect(
          find.text(l.settingsBackupCreated),
          findsOneWidget,
        );
      },
    );

    testWidgets(
      'Security status failure uses localized error',
      (tester) async {
        await _mount(
          tester,
          fixture: _SettingsFixture(
            failStatus: true,
          ),
          child: const SecuritySettingsPanel(),
        );

        final l = _strings(tester);

        expect(
          find.text(l.settingsSecurityUnavailable),
          findsOneWidget,
        );

        expect(
          find.text(l.settingsOperationUnavailable),
          findsOneWidget,
        );
      },
    );
  });

  group('Phase 22D backup panel', () {
    testWidgets(
      'Backup management actions use Chinese labels',
      (tester) async {
        await _mount(
          tester,
          child: const RecoverySettingsPanel(),
        );

        expect(
          find.text('备份与恢复'),
          findsOneWidget,
        );

        expect(
          find.text('导出备份'),
          findsOneWidget,
        );

        expect(
          find.text('恢复备份'),
          findsOneWidget,
        );

        expect(
          find.text('管理配置文件'),
          findsOneWidget,
        );

        expect(
          find.text('Export backup'),
          findsNothing,
        );

        expect(
          find.text('Restore backup'),
          findsNothing,
        );
      },
    );

    testWidgets(
      'Disconnected backup explanation is localized',
      (tester) async {
        await _mount(
          tester,
          connected: false,
          child: const RecoverySettingsPanel(),
        );

        final l = _strings(tester);

        expect(
          find.text(l.settingsBackupDisconnected),
          findsOneWidget,
        );
      },
    );
  });

  group('Phase 22D runtime', () {
    testWidgets(
      'Connected runtime uses translated information',
      (tester) async {
        await _mount(
          tester,
          child: const RuntimeScreen(),
        );

        final l = _strings(tester);

        expect(
          find.text(l.settingsNativeRuntime),
          findsOneWidget,
        );

        expect(
          find.text(l.settingsNativeRuntimeConnected),
          findsOneWidget,
        );

        expect(
          find.text(l.settingsProtocolVersion),
          findsOneWidget,
        );

        expect(
          find.text(l.settingsSupportedOperations),
          findsOneWidget,
        );

        expect(
          find.text(l.settingsConcurrencyLimit),
          findsOneWidget,
        );

        expect(
          find.text(l.settingsDisconnect),
          findsOneWidget,
        );

        expect(
          find.text('Native runtime'),
          findsNothing,
        );
      },
    );

    testWidgets(
      'Runtime operation identifiers remain unchanged',
      (tester) async {
        await _mount(
          tester,
          child: const RuntimeScreen(),
        );

        final l = _strings(tester);

        await _tap(
          tester,
          find.text(l.settingsNativeOperations),
        );

        expect(
          find.text('settings.status'),
          findsOneWidget,
        );

        expect(
          find.text('settings.provider.list'),
          findsOneWidget,
        );
      },
    );

    testWidgets(
      'Disconnected runtime is localized',
      (tester) async {
        await _mount(
          tester,
          connected: false,
          child: const RuntimeScreen(),
        );

        final l = _strings(tester);

        expect(
          find.text(l.settingsRuntimeDisconnected),
          findsOneWidget,
        );

        expect(
          find.text(l.settingsConnectRuntime),
          findsOneWidget,
        );
      },
    );

    testWidgets(
      'Runtime error hides untranslated native message',
      (tester) async {
        await _mount(
          tester,
          runtime: _FakeRuntime(fail: true),
          child: const RuntimeScreen(),
        );

        final l = _strings(tester);

        expect(
          find.text(l.settingsConnectionFailed),
          findsOneWidget,
        );

        expect(
          find.text(l.settingsWorkspaceOpenFailed),
          findsOneWidget,
        );

        expect(
          find.text('Mock native failure'),
          findsNothing,
        );

        expect(
          find.byKey(
            const PageStorageKey<String>(
              'runtime-error-code',
            ),
          ),
          findsOneWidget,
        );
      },
    );

    testWidgets(
      'Runtime disconnect preserves localized state',
      (tester) async {
        final runtime = _FakeRuntime();

        await _mount(
          tester,
          runtime: runtime,
          child: const RuntimeScreen(),
        );

        final l = _strings(tester);

        await _tap(
          tester,
          find.text(l.settingsDisconnect),
        );

        expect(runtime.closeCount, 1);

        expect(
          find.text(l.settingsRuntimeDisconnected),
          findsOneWidget,
        );
      },
    );
  });

  group('Phase 22D localized native errors', () {
    testWidgets(
      'Known native failures resolve through ARB',
      (tester) async {
        await _mount(
          tester,
          child: const SizedBox.shrink(),
        );

        final context = tester.element(
          find.byType(Scaffold),
        );

        final l = context.l10n;

        final expected = {
          'conflict': l.settingsOperationConflict,
          'invalid_argument': l.settingsInvalidInput,
          'failed_precondition':
              l.settingsOperationUnavailable,
          'not_found': l.settingsRecordUnavailable,
          'unknown_action': l.settingsRuntimeUpdateRequired,
          'session_changed': l.settingsConnectionChanged,
        };

        for (final entry in expected.entries) {
          expect(
            localizedSettingsError(
              context,
              NativeFailure(
                entry.key,
                'Untranslated native fixture',
              ),
            ),
            entry.value,
          );
        }
      },
    );

    testWidgets(
      'Unknown native errors use localized fallback',
      (tester) async {
        await _mount(
          tester,
          child: const SizedBox.shrink(),
        );

        final context = tester.element(
          find.byType(Scaffold),
        );

        expect(
          localizedSettingsError(
            context,
            const NativeFailure(
              'unknown_fixture_error',
              'English backend message',
            ),
          ),
          context.l10n.settingsOperationFailed,
        );
      },
    );
  });

  group('Phase 22D responsive localization', () {
    final panels = <String, Widget>{
      'timezone': const TimeZoneSettingsPanel(),
      'planning': const PlanningSettingsPanel(),
      'notifications': const NotificationSettingsPanel(),
      'providers': const ProviderSettingsPanel(),
      'security': const SecuritySettingsPanel(),
      'backup': const RecoverySettingsPanel(),
      'runtime': const RuntimeScreen(),
    };

    const sizes = [
      Size(320, 568),
      Size(390, 844),
      Size(844, 390),
      Size(768, 1024),
      Size(1024, 768),
      Size(1440, 900),
      Size(1920, 1080),
    ];

    for (final panel in panels.entries) {
      for (final size in sizes) {
        for (final brightness in Brightness.values) {
          for (final language in ['en', 'zh']) {
            testWidgets(
              '${panel.key} '
              '${size.width}x${size.height} '
              '${brightness.name} $language',
              (tester) async {
                await _mount(
                  tester,
                  size: size,
                  brightness: brightness,
                  language: language,
                  child: panel.value,
                );

                expect(
                  find.byType(panel.value.runtimeType),
                  findsOneWidget,
                );

                expect(
                  Localizations.localeOf(
                    tester.element(
                      find.byType(Scaffold),
                    ),
                  ).languageCode,
                  language,
                );

                expect(tester.takeException(), isNull);
              },
            );
          }
        }
      }
    }
  });

  group('Phase 22D accessibility scaling', () {
    final panels = <String, Widget>{
      'timezone': const TimeZoneSettingsPanel(),
      'planning': const PlanningSettingsPanel(),
      'notifications': const NotificationSettingsPanel(),
      'providers': const ProviderSettingsPanel(),
      'security': const SecuritySettingsPanel(),
      'backup': const RecoverySettingsPanel(),
      'runtime': const RuntimeScreen(),
    };

    for (final panel in panels.entries) {
      for (final scale in [1.3, 1.5, 2.0]) {
        for (final language in ['en', 'zh']) {
          testWidgets(
            '${panel.key} scale $scale $language',
            (tester) async {
              await _mount(
                tester,
                size: const Size(320, 568),
                language: language,
                scale: scale,
                compact: true,
                reducedTransparency: true,
                child: panel.value,
              );

              expect(
                find.byType(panel.value.runtimeType),
                findsOneWidget,
              );

              expect(tester.takeException(), isNull);
            },
          );
        }
      }
    }
  });
}
