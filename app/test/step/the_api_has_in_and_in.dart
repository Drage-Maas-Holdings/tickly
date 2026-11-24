import 'package:flutter_test/flutter_test.dart';

import 'fake_api.dart';

/// Usage: the API has {'Printer jams'} in {'Triaged'} and {'Cannot sign in'} in {'Assigned'}
Future<void> theApiHasInAndIn(
  WidgetTester tester,
  String subject1,
  String status1,
  String subject2,
  String status2,
) async {
  fakeApi = FakeTicketsApi();
  fakeApi.addTicket(subject1, statusKey(status1));
  fakeApi.addTicket(subject2, statusKey(status2));
}
