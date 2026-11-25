import 'package:flutter_test/flutter_test.dart';

import 'fake_api.dart';

/// Usage: the API cannot take tickets
Future<void> theApiCannotTakeTickets(WidgetTester tester) async {
  fakeApi = FakeTicketsApi(takeTickets: false);
}
