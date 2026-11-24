import 'package:flutter_test/flutter_test.dart';

import 'fake_api.dart';

/// Usage: staff move it to {'Assigned'}
Future<void> staffMoveItTo(WidgetTester tester, String status) async {
  fakeApi.moveLatestTo(statusKey(status));
}
