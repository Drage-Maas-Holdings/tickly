import 'package:flutter_test/flutter_test.dart';

import 'fake_api.dart';

/// Usage: the API has the items {'milk'} and {'bread'}
Future<void> theApiHasTheItemsAnd(
  WidgetTester tester,
  String param1,
  String param2,
) async {
  fakeApi = apiWithItems([param1, param2]);
}
