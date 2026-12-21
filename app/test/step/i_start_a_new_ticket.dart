import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

/// Usage: I start a new ticket
Future<void> iStartANewTicket(WidgetTester tester) async {
  await tester.tap(find.byKey(const Key('new-ticket-button')));
  await tester.pumpAndSettle();
}
