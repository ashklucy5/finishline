import 'package:finishline/app/navigation/workspace_navigation.dart';
import 'package:finishline/app/shell/workspace_navigation_bar.dart';
import 'package:finishline/design_system/layout/adaptive_layout.dart';
import 'package:finishline/design_system/theme/app_theme.dart';
import 'package:finishline/design_system/tokens/colors.dart';
import 'package:finishline/design_system/tokens/geometry.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  const viewports = [
    Size(320, 640),
    Size(390, 844),
    Size(1024, 768),
    Size(1440, 900),
  ];

  for (final family in ThemeFamily.values) {
    for (final brightness in Brightness.values) {
      for (final viewport in viewports) {
        testWidgets('${family.name} ${brightness.name} '
            '${viewport.width.toInt()} logical pixels '
            'supports increased text size', (tester) async {
          tester.view.devicePixelRatio = 2;

          tester.view.physicalSize = viewport * 2;

          tester.view.padding = const FakeViewPadding(top: 48, bottom: 32);

          tester.view.viewPadding = const FakeViewPadding(top: 48, bottom: 32);

          addTearDown(tester.view.resetPhysicalSize);

          addTearDown(tester.view.resetDevicePixelRatio);

          addTearDown(tester.view.resetPadding);

          addTearDown(tester.view.resetViewPadding);

          final desktop = viewport.width >= AppBreakpoint.expanded;

          WorkspaceDestination? selected;

          await tester.pumpWidget(
            MaterialApp(
              theme: AppTheme.build(family, brightness),
              builder: (context, child) {
                return MediaQuery(
                  data: MediaQuery.of(
                    context,
                  ).copyWith(textScaler: TextScaler.linear(2)),
                  child: child!,
                );
              },
              home: Scaffold(
                body: AppSafeContent(
                  child: Column(
                    children: [
                      WorkspaceHeader(
                        desktop: desktop,
                        selected: WorkspaceDestination.today,
                        onSelected: (value) {
                          selected = value;
                        },
                      ),

                      const Expanded(child: SizedBox.shrink()),

                      if (!desktop)
                        WorkspaceBottomNavigation(
                          selected: WorkspaceDestination.today,
                          onSelected: (value) {
                            selected = value;
                          },
                        ),
                    ],
                  ),
                ),
              ),
            ),
          );

          await tester.pumpAndSettle();

          expect(tester.takeException(), isNull);

          final map = find.byKey(const ValueKey(WorkspaceDestination.map));

          expect(map, findsOneWidget);

          await tester.tap(map);

          await tester.pumpAndSettle();

          expect(selected, WorkspaceDestination.map);

          expect(tester.takeException(), isNull);
        });
      }
    }
  }
}
