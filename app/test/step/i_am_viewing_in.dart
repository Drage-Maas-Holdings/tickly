import 'package:flutter_test/flutter_test.dart';

import 'fake_api.dart';
import 'i_open.dart';
import 'the_app_starts.dart';

/// Usage: I am viewing {'Printer jams'} in {'Triaged'}
Future<void> iAmViewingIn(
  WidgetTester tester,
  String subject,
  String status,
) async {
  fakeApi = FakeTicketsApi();
  fakeApi.addTicket(subject, statusKey(status));
  await theAppStarts(tester);
  await iOpen(tester, subject);
}
