import 'package:flutter_test/flutter_test.dart';

import 'fake_api.dart';

/// Usage: the API has no items
Future<void> theApiHasNoItems(WidgetTester tester) async {
  fakeApi = apiWithItems([]);
}
