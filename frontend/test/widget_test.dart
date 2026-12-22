import 'package:finishline/app/finishline_app.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  testWidgets('application opens without initializing the native runtime', (
    tester,
  ) async {
    await tester.pumpWidget(const ProviderScope(child: FinishlineApp()));

    await tester.pumpAndSettle();

    expect(find.text('FINISHLINE'), findsOneWidget);

    expect(find.text('Connect native runtime'), findsOneWidget);

    expect(find.text('Native runtime connected'), findsNothing);
  });
}
