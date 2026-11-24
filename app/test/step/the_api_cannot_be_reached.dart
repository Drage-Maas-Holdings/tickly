import 'package:flutter_test/flutter_test.dart';

import 'fake_api.dart';

/// Usage: the API cannot be reached
Future<void> theApiCannotBeReached(WidgetTester tester) async {
  fakeApi = FakeTicketsApi(unreachable: true);
}
