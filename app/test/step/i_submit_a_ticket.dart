import 'package:flutter_test/flutter_test.dart';

import 'i_submit_in_with_priority.dart';

/// Usage: I submit a ticket
Future<void> iSubmitATicket(WidgetTester tester) async {
  await fillTicketForm(
    tester,
    subject: 'Printer jams',
    category: 'Hardware',
    priority: 'High',
  );
  await tapSend(tester);
}
