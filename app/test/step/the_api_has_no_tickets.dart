import 'package:flutter_test/flutter_test.dart';

import 'fake_api.dart';

/// Usage: the API has no tickets
Future<void> theApiHasNoTickets(WidgetTester tester) async {
  fakeApi = FakeTicketsApi();
}
