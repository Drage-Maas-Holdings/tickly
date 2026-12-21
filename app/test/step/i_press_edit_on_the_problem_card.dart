import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

/// Usage: I press Edit on the Problem card
Future<void> iPressEditOnTheProblemCard(WidgetTester tester) async {
  final card = find.ancestor(
    of: find.text('Problem'),
    matching: find.byType(Card),
  );
  expect(card, findsOneWidget);
  await tester.tap(find.descendant(of: card, matching: find.text('Edit')));
  await tester.pumpAndSettle();
}
