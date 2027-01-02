import 'dart:convert';

import 'package:finishline/app/navigation/workspace_navigation.dart';
import 'package:finishline/design_system/adaptive/adaptive_design_host.dart';
import 'package:finishline/design_system/surfaces/electric_border.dart';
import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/theme/appearance.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/features/guide/workspace_guide.dart';
import 'package:finishline/features/search/search_glass.dart';
import 'package:finishline/l10n/generated/app_localizations.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

class _Memory implements GuideStore {
  String? value;
  bool fail = false;
  final opened = <WorkspaceDestination>[];

  @override
  Future<String?> read() async => value;

  @override
  Future<void> write(String data) async {
    if (fail) throw StateError('offline');
    value = data;
  }
}

Finder _key(String name) => find.byKey(ValueKey('guide-$name'));

Future<void> _pump(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.pump(const Duration(milliseconds: 60));
  }
  expect(t.takeException(), isNull);
}

Future<void> _tap(WidgetTester t, String name) async {
  final target = _key(name);
  await t.ensureVisible(target);
  await t.tap(target);
  await _pump(t);
}

Future<void> _mount(
  WidgetTester t,
  _Memory store, {
  WorkspaceDestination page = WorkspaceDestination.today,
  String lang = 'en',
  Size size = const Size(1440, 900),
  Brightness mode = Brightness.dark,
  ThemeFamily family = ThemeFamily.glacierLime,
  double scale = 1,
  bool ready = true,
  bool mobile = false,
}) async {
  t.view.devicePixelRatio = 1;
  t.view.physicalSize = size;
  addTearDown(t.view.resetPhysicalSize);
  addTearDown(t.view.resetDevicePixelRatio);
  await t.pumpWidget(
    AppearanceHost(
      key: UniqueKey(),
      initial: AppearanceSettings(
        family: family,
        motion: mobile ? MotionPreference.off : MotionPreference.system,
        reduceTransparency: scale > 1,
      ),
      child: MaterialApp(
        theme: AppTheme.build(family, mode).copyWith(
          platform: mobile ? TargetPlatform.android : TargetPlatform.windows,
        ),
        locale: Locale(lang),
        supportedLocales: AppLocalizations.supportedLocales,
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        builder: (context, child) => MediaQuery(
          data: MediaQuery.of(context).copyWith(
            textScaler: TextScaler.linear(scale),
          ),
          child: AdaptiveDesignHost(child: child!),
        ),
        home: Scaffold(
          body: WorkspaceGuide(
            store: store,
            ready: ready,
            selected: page,
            onOpen: store.opened.add,
            child: const Column(
              children: [
                GuideBar(),
                Expanded(child: SingleChildScrollView(child: GuideHelp())),
              ],
            ),
          ),
        ),
      ),
    ),
  );
  await _pump(t);
}

void main() {
  testWidgets('ready gate, skip, relaunch and manual replay', (t) async {
    final m = _Memory();
    await _mount(t, m, ready: false);
    expect(_key('bar'), findsNothing);
    await _mount(t, m);
    await _tap(t, 'dismiss');
    await _mount(t, m);
    expect(_key('bar'), findsNothing);
    await _tap(t, 'replay');
    await _tap(t, 'next');
    await _tap(t, 'back');
    expect(_key('today'), findsOneWidget);
    await _tap(t, 'skip');
    expect(find.byType(SearchGlass), findsNothing);
    expect(m.opened, isEmpty);
    expect(jsonDecode(m.value!)['hints'], isFalse);
  });

  testWidgets('system back preserves position and open uses real destination',
      (t) async {
    final m = _Memory();
    await _mount(t, m);
    await _tap(t, 'bar');
    await _tap(t, 'next');
    await t.binding.handlePopRoute();
    await _pump(t);
    await _mount(t, m);
    await _tap(t, 'bar');
    expect(_key('map'), findsOneWidget);
    await _tap(t, 'open');
    expect(m.opened, [WorkspaceDestination.map]);
    expect(jsonDecode(m.value!)['page'], 'tasks');
  });

  testWidgets('tips can be dismissed, restored and disabled', (t) async {
    final m = _Memory()..value = '{"hints":true}';
    await _mount(t, m, page: WorkspaceDestination.tasks);
    await _tap(t, 'bar');
    expect(_key('tasks'), findsOneWidget);
    expect(_key('open'), findsNothing);
    await _tap(t, 'next');
    await _mount(t, m, page: WorkspaceDestination.tasks);
    expect(_key('bar'), findsNothing);
    await t.tap(find.text('Show dismissed tips again'));
    await _pump(t);
    expect(_key('bar'), findsOneWidget);
    await _tap(t, 'hints');
    expect(_key('bar'), findsNothing);
    await _tap(t, 'hints');
    await _mount(t, m, page: WorkspaceDestination.focus);
    expect(_key('bar'), findsNothing);
  });

  testWidgets('corrupt data and write failures leave replay usable', (t) async {
    final m = _Memory()..value = '{'
      ..fail = true;
    await _mount(t, m);
    expect(_key('bar'), findsNothing);
    await _tap(t, 'replay');
    await _tap(t, 'skip');
    expect(find.textContaining('this session only'), findsOneWidget);
    m.fail = false;
    await _tap(t, 'hints');
    expect(find.textContaining('this session only'), findsNothing);
  });

  testWidgets('landscape help supports replay at large text', (t) async {
    await _mount(t, _Memory(), size: const Size(844, 390),
        mobile: true, scale: 2, lang: 'zh');
    expect(_key('bar'), findsNothing);
    await _tap(t, 'replay');
    await _tap(t, 'next');
    expect(_key('map'), findsOneWidget);
    await _tap(t, 'skip');
    expect(find.byType(SearchGlass), findsNothing);
  });

  for (final family in ThemeFamily.values) {
    for (final mode in Brightness.values) {
      for (final mobile in [true, false]) {
        for (final lang in ['en', 'zh']) {
          testWidgets('tour ${family.name} ${mode.name} ${mobile ? "Android" : "Windows"} $lang',
              (t) async {
            final m = _Memory();
            await _mount(t, m, family: family, mode: mode, lang: lang,
                mobile: mobile, size: mobile
                    ? const Size(320, 568) : const Size(1440, 900),
                scale: mobile ? 2 : 1);
            await _tap(t, 'bar');
            final s = await AppLocalizations.delegate.load(Locale(lang));
            expect(find.text(s.guideTodayBody), findsOneWidget);
            expect(find.byType(SearchGlass), findsOneWidget);
            expect(find.descendant(of: _key('next'),
                matching: find.byType(ElectricBorder)), findsWidgets);
            for (final page in ['today','map','tasks','plan','focus','search','settings']) {
              expect(_key(page), findsOneWidget);
              if (page == 'search') {
                expect(find.text(s.guideShortcut),
                    mobile ? findsNothing : findsOneWidget);
              }
              await _tap(t, 'next');
            }
            expect(find.byType(SearchGlass), findsNothing);
            expect(m.opened, isEmpty);
            expect(jsonDecode(m.value!)['page'], isNull);
            expect(jsonDecode(m.value!)['hints'], isTrue);
          });
        }
      }
    }
  }
}
