import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

/// Usage: the last card's bottom is above the New ticket button's top
Future<void> theLastCardsBottomIsAboveTheNewTicketButtonsTop(
  WidgetTester tester,
) async {
  final lastCard = find.byType(Card).last;
  expect(lastCard, findsOneWidget);

  final cardBottom = tester.getBottomLeft(lastCard).dy;
  final buttonTop = tester
      .getTopLeft(find.byKey(const Key('new-ticket-button')))
      .dy;

  expect(cardBottom, lessThan(buttonTop));
}
