import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import 'package:finishline/design_system/layout/adaptive_layout.dart';
import 'package:finishline/design_system/tokens/geometry.dart';

void main() {
  for (final size in [
    const Size(320, 640),
    const Size(390, 844),
    const Size(430, 932),
    const Size(800, 1280),
  ]) {
    testWidgets('workspace fills the mobile safe viewport at ${size.width}', (
      tester,
    ) async {
      tester.view.devicePixelRatio = 1;
      tester.view.physicalSize = size;

      tester.view.padding = const FakeViewPadding(top: 24, bottom: 26);

      tester.view.viewPadding = const FakeViewPadding(top: 24, bottom: 26);

      addTearDown(tester.view.resetDevicePixelRatio);
      addTearDown(tester.view.resetPhysicalSize);
      addTearDown(tester.view.resetPadding);
      addTearDown(tester.view.resetViewPadding);

      const contentKey = ValueKey('safe-viewport-content');

      await tester.pumpWidget(
        const MaterialApp(
          home: Scaffold(
            body: AppSafeContent(
              child: AppWorkspaceSurface(
                child: SizedBox.expand(key: contentKey),
              ),
            ),
          ),
        ),
      );

      await tester.pumpAndSettle();

      final rect = tester.getRect(find.byKey(contentKey));

      expect(rect.top, 24);
      expect(rect.bottom, size.height - 26);

      expect(rect.left, AppSpace.xs);
      expect(rect.right, size.width - AppSpace.xs);

      expect(tester.takeException(), isNull);
    });
  }
}
