import 'package:flutter_test/flutter_test.dart';

import 'fake_api.dart';

/// Usage: the API holds a sent ticket until released
Future<void> theApiHoldsASentTicketUntilReleased(WidgetTester tester) async {
  fakeApi = FakeTicketsApi(holdSend: true);
}
