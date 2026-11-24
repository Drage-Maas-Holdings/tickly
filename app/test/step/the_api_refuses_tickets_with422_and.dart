import 'package:flutter_test/flutter_test.dart';

import 'fake_api.dart';

/// Usage: the API refuses tickets with 422 {'Unprocessable Content'} and {'the subject must be 1 to 200 characters'}
Future<void> theApiRefusesTicketsWith422And(
  WidgetTester tester,
  String title,
  String detail,
) async {
  fakeApi = FakeTicketsApi();
  fakeApi.refuse(status: 422, title: title, detail: detail);
}
