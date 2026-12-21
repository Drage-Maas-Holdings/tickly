import 'package:flutter_test/flutter_test.dart';

import 'fake_api.dart';

/// Usage: the API has 20 tickets
Future<void> theApiHas20Tickets(WidgetTester tester) async {
  fakeApi = FakeTicketsApi();
  for (var i = 1; i <= 20; i++) {
    fakeApi.addTicket('Ticket $i', 'triaged');
  }
}
