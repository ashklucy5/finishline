import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/features/today/presentation/overview_components.dart';
import 'package:finishline/l10n/generated/app_localizations.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/overview_fixtures.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  group('Phase 14 populated Overview', () {
    for (final brightness in Brightness.values) {
      for (final locale in const [
        Locale('en'),
        Locale('zh'),
      ]) {
        for (final size in const [
          Size(320, 640),
          Size(390, 844),
          Size(412, 915),
          Size(768, 1024),
          Size(1024, 768),
          Size(1440, 900),
        ]) {
          testWidgets(
            '${brightness.name} '
            '${locale.languageCode} '
            '${size.width.toInt()}',
            (tester) async {
              tester.view.devicePixelRatio = 1;
              tester.view.physicalSize = size;

              addTearDown(tester.view.resetPhysicalSize);
              addTearDown(tester.view.resetDevicePixelRatio);

              await tester.pumpWidget(
                _OverviewFixtureApp(
                  brightness: brightness,
                  locale: locale,
                ),
              );

              await tester.pumpAndSettle();

              expect(tester.takeException(), isNull);

              expect(
                find.byKey(const ValueKey('overview-hero')),
                findsOneWidget,
              );

              expect(
                find.byKey(const ValueKey('overview-priorities')),
                findsOneWidget,
              );

              expect(
                find.byKey(const ValueKey('overview-projects')),
                findsOneWidget,
              );

              expect(
                find.byKey(const ValueKey('overview-schedule')),
                findsOneWidget,
              );

              expect(
                find.text('Finalize product design'),
                findsWidgets,
              );

              expect(
                find.text('Marketing site'),
                findsOneWidget,
              );

              expect(
                find.text('User research'),
                findsOneWidget,
              );

              expect(
                find.text('Team sync'),
                findsOneWidget,
              );

              if (brightness == Brightness.dark) {
                expect(
                  find.byKey(
                    const ValueKey('overview-dark-metrics'),
                  ),
                  findsOneWidget,
                );
              } else {
                expect(
                  find.byKey(
                    const ValueKey('overview-day-summary'),
                  ),
                  findsOneWidget,
                );
              }

              if (locale.languageCode == 'zh') {
                expect(find.text('优先事项'), findsOneWidget);

                expect(find.text('新建任务'), findsOneWidget);

                expect(find.text('开始专注'), findsOneWidget);
              } else {
                expect(find.text('Priorities'), findsOneWidget);

                expect(find.text('New task'), findsOneWidget);

                expect(find.text('Start focus'), findsOneWidget);
              }

              await tester.pumpWidget(
                const SizedBox.shrink(),
              );
            },
          );
        }
      }
    }
  });

  testWidgets('Start focus invokes its callback once', (
    tester,
  ) async {
    var started = 0;

    await tester.pumpWidget(
      _OverviewFixtureApp(
        brightness: Brightness.light,
        locale: const Locale('en'),
        onStart: () {
          started++;
        },
      ),
    );

    await tester.pumpAndSettle();

    await tester.tap(
      find.byKey(const ValueKey('overview-start-focus')),
    );

    await tester.pump();

    expect(started, 1);

    expect(tester.takeException(), isNull);
  });

  testWidgets('priorities invoke completion review', (
    tester,
  ) async {
    var reviewed = 0;

    await tester.pumpWidget(
      _OverviewFixtureApp(
        brightness: Brightness.light,
        locale: const Locale('en'),
        onComplete: () {
          reviewed++;
        },
      ),
    );

    await tester.pumpAndSettle();

    final checkbox = find.byKey(
      const ValueKey(
        'overview-complete-$overviewTaskOne',
      ),
    );

    await tester.ensureVisible(checkbox);

    await tester.tap(checkbox);

    await tester.pump();

    expect(reviewed, 1);

    expect(tester.takeException(), isNull);
  });
}

class _OverviewFixtureApp extends StatelessWidget {
  const _OverviewFixtureApp({
    required this.brightness,
    required this.locale,
    this.onStart,
    this.onComplete,
  });

  final Brightness brightness;
  final Locale locale;
  final VoidCallback? onStart;
  final VoidCallback? onComplete;

  @override
  Widget build(BuildContext context) {
    final dark = brightness == Brightness.dark;

    final palette = AppColors(
      canvas: dark
          ? const Color(0xFF141518)
          : const Color(0xFFFFFFFF),
      surface: dark
          ? const Color(0xFF1D1E21)
          : const Color(0xFFFFFFFF),
      panel: dark
          ? const Color(0xFF232429)
          : const Color(0xFFFFFFFF),
      tint: dark
          ? const Color(0xFF34363A)
          : const Color(0xFFF0F1F3),
      accent: const Color(0xFF6A8F59),
      highlight: const Color(0xFFA8E678),
      action: const Color(0xFF668A54),
      onAction: const Color(0xFFFFFFFF),
      text: dark
          ? const Color(0xFFF5F5F7)
          : const Color(0xFF232428),
      muted: dark
          ? const Color(0xFFC0C3CA)
          : const Color(0xFF64666C),
      focus: const Color(0xFF6A8F59),
      success: const Color(0xFF568449),
      warning: const Color(0xFFD29D48),
      danger: const Color(0xFFBD5555),
      blocked: const Color(0xFF888B90),
    );

    final snapshot = overviewSnapshotFixture();

    final data = populatedOverviewFixture();

    return MaterialApp(
      locale: locale,
      supportedLocales: AppLocalizations.supportedLocales,
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      theme: ThemeData(
        useMaterial3: true,
        brightness: brightness,
        extensions: [palette],
        scaffoldBackgroundColor: palette.canvas,
      ),
      home: Scaffold(
        body: Builder(
          builder: (context) {
            final desktop = MediaQuery.sizeOf(context).width >= 1024;

            final hero = OverviewHero(
              dashboard: snapshot.dashboard,
              data: data,
              onStart: onStart ?? () {},
              onReview: () {},
              onOpenFocus: () {},
              onCreate: () {},
              canStart: true,
              busy: false,
            );

            final summary = OverviewSummary(
              data: data,
              onEvidence: () {},
            );

            final priorities = OverviewPriorities(
              data: data,
              onReview: (_) {},
              onComplete: (_) => onComplete?.call(),
            );

            final projects = OverviewProjects(
              data: data,
              onProject: (_) {},
              onCreate: () {},
            );

            return SingleChildScrollView(
              padding: const EdgeInsets.all(12),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  OverviewHeader(
                    day: data.day,
                    onCreate: () {},
                    onRefresh: () {},
                    onEvidence: () {},
                  ),
                  const SizedBox(height: 12),
                  if (dark && desktop)
                    Row(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Expanded(child: hero),
                        const SizedBox(width: 16),
                        Expanded(child: summary),
                      ],
                    )
                  else ...[
                    hero,
                    const SizedBox(height: 12),
                    summary,
                  ],
                  const SizedBox(height: 12),
                  if (desktop)
                    Row(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Expanded(child: priorities),
                        const SizedBox(width: 16),
                        Expanded(child: projects),
                      ],
                    )
                  else ...[
                    priorities,
                    const SizedBox(height: 12),
                    projects,
                  ],
                  const SizedBox(height: 12),
                  OverviewSchedule(
                    data: data,
                    onTask: (_) {},
                  ),
                ],
              ),
            );
          },
        ),
      ),
    );
  }
}
