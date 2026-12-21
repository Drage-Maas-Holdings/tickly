import 'package:flutter_test/flutter_test.dart';

import 'fake_api.dart';

/// Usage: the API has {'Printer jams'} in {'In progress'}
Future<void> theApiHasIn(
  WidgetTester tester,
  String subject,
  String status,
) async {
  fakeApi = FakeTicketsApi();
  fakeApi.addTicket(subject, statusKey(status));
}
