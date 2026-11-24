import 'package:flutter_test/flutter_test.dart';

import 'fake_api.dart';

/// Usage: the API has {'Printer jams'} submitted and triaged at {'2026-11-24T09:00:00Z'}
Future<void> theApiHasSubmittedAndTriagedAt(
  WidgetTester tester,
  String subject,
  String at,
) async {
  fakeApi = FakeTicketsApi();
  fakeApi.addTicket(subject, 'triaged', at: at);
}
