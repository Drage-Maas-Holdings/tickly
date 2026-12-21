import 'package:flutter_test/flutter_test.dart';

import 'fake_api.dart';

/// Usage: the API has {'Printer jams'} assigned to {'Demo staff'}
Future<void> theApiHasAssignedTo(
  WidgetTester tester,
  String subject,
  String assignee,
) async {
  fakeApi = FakeTicketsApi();
  fakeApi.addTicket(subject, 'assigned', assignee: assignee);
}
