import 'package:flutter_test/flutter_test.dart';

import 'fake_api.dart';

/// Usage: the API has {'Printer jams'} resolved
Future<void> theApiHasResolved(WidgetTester tester, String subject) async {
  fakeApi = FakeTicketsApi();
  fakeApi.addTicket(subject, 'resolved');
}
