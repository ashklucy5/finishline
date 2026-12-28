import 'package:finishline/app/navigation/workspace_navigation.dart';
import 'package:finishline/app/shell/workspace_deck.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  group('Workspace navigation regression', () {
    late WorkspaceNavigation navigation;

    setUp(() {
      navigation = WorkspaceNavigation();
    });

    tearDown(() {
      navigation.dispose();
    });

    test('starts at the existing dashboard destination', () {
      expect(navigation.current, WorkspaceDestination.today);

      expect(navigation.canGoBack, isFalse);
      expect(navigation.goBack(), isFalse);
    });

    test('opening the same destination twice is ignored', () {
      var notifications = 0;

      navigation.addListener(() {
        notifications++;
      });

      navigation.open(WorkspaceDestination.map);
      navigation.open(WorkspaceDestination.map);

      expect(notifications, 1);

      expect(navigation.current, WorkspaceDestination.map);

      expect(navigation.goBack(), isTrue);

      expect(navigation.current, WorkspaceDestination.today);

      expect(navigation.canGoBack, isFalse);
    });

    test('back navigation preserves destination order', () {
      navigation.open(WorkspaceDestination.map);
      navigation.open(WorkspaceDestination.tasks);
      navigation.open(WorkspaceDestination.focus);
      navigation.open(WorkspaceDestination.settings);

      expect(navigation.current, WorkspaceDestination.settings);

      expect(navigation.goBack(), isTrue);

      expect(navigation.current, WorkspaceDestination.focus);

      expect(navigation.goBack(), isTrue);

      expect(navigation.current, WorkspaceDestination.tasks);

      expect(navigation.goBack(), isTrue);

      expect(navigation.current, WorkspaceDestination.map);

      expect(navigation.goBack(), isTrue);

      expect(navigation.current, WorkspaceDestination.today);

      expect(navigation.goBack(), isFalse);
    });

    test('navigation history remains bounded', () {
      for (var index = 0; index < 500; index++) {
        navigation.open(
          index.isEven ? WorkspaceDestination.map : WorkspaceDestination.tasks,
        );
      }

      var count = 0;

      while (navigation.goBack()) {
        count++;

        expect(count, lessThan(WorkspaceNavigation.historyLimit));
      }

      expect(count, WorkspaceNavigation.historyLimit - 1);
    });

    test('primary destinations remain unique', () {
      final destinations = WorkspaceDestination.primary;

      expect(destinations.toSet().length, destinations.length);

      expect(
        destinations,
        containsAll([
          WorkspaceDestination.today,
          WorkspaceDestination.map,
          WorkspaceDestination.tasks,
          WorkspaceDestination.focus,
        ]),
      );
    });
  });

  group('Workspace destination retention', () {
    testWidgets('unvisited distant destinations are not built eagerly', (
      tester,
    ) async {
      final visited = <int>{};

      await tester.pumpWidget(
        MaterialApp(
          home: Scaffold(
            body: WorkspaceDeck(
              index: 0,
              itemCount: 6,
              itemBuilder: (context, index) {
                visited.add(index);

                return Center(child: Text('Destination $index'));
              },
            ),
          ),
        ),
      );

      await tester.pumpAndSettle();

      expect(visited, contains(0));
      expect(visited, isNot(contains(5)));

      expect(find.text('Destination 0'), findsOneWidget);

      expect(tester.takeException(), isNull);
    });

    testWidgets('switching destinations preserves unsaved text', (
      tester,
    ) async {
      final selected = ValueNotifier<int>(0);

      addTearDown(selected.dispose);

      await tester.pumpWidget(
        MaterialApp(
          home: Scaffold(
            body: ValueListenableBuilder<int>(
              valueListenable: selected,
              builder: (context, index, child) {
                return WorkspaceDeck(
                  index: index,
                  itemCount: 4,
                  itemBuilder: (context, destination) {
                    return Center(
                      child: TextField(key: ValueKey('editor-$destination')),
                    );
                  },
                );
              },
            ),
          ),
        ),
      );

      await tester.pumpAndSettle();

      final editor = find.byKey(const ValueKey('editor-0'));

      await tester.enterText(editor, 'Unsaved project description');

      await tester.pump();

      selected.value = 3;

      await tester.pumpAndSettle();

      expect(find.byKey(const ValueKey('editor-3')), findsOneWidget);

      selected.value = 0;

      await tester.pumpAndSettle();

      final editable = tester.widget<EditableText>(
        find.descendant(of: editor, matching: find.byType(EditableText)),
      );

      expect(editable.controller.text, 'Unsaved project description');

      expect(tester.takeException(), isNull);

      await tester.pumpWidget(const SizedBox.shrink());
    });
  });
}
