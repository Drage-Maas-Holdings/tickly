import 'package:flutter_test/flutter_test.dart';

import 'fake_api.dart';

/// Usage: the API has {'Printer jams'} resolved with {'Replaced the fuser.'}
Future<void> theApiHasResolvedWith(
  WidgetTester tester,
  String subject,
  String note,
) async {
  fakeApi = FakeTicketsApi();
  fakeApi.addTicket(subject, 'resolved', resolutionNote: note);
}
