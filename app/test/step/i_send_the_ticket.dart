import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

/// Usage: I send the ticket
///
/// Pumps once instead of settling, because the API holds its answer and the
/// sending spinner never stops animating.
Future<void> iSendTheTicket(WidgetTester tester) async {
  await tester.tap(find.byKey(const Key('send-button')));
  await tester.pump();
}
