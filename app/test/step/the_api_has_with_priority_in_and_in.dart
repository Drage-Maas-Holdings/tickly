import 'package:flutter_test/flutter_test.dart';

import 'fake_api.dart';

/// Usage: the API has {'Printer jams'} with priority {'High'} in {'Triaged'} and {'Old laptop'} in {'Resolved'}
Future<void> theApiHasWithPriorityInAndIn(
  WidgetTester tester,
  String subject1,
  String priority1,
  String status1,
  String subject2,
  String status2,
) async {
  fakeApi = FakeTicketsApi();
  fakeApi.addTicket(
    subject1,
    statusKey(status1),
    priority: priorityKey(priority1),
  );
  fakeApi.addTicket(subject2, statusKey(status2));
}
