import 'package:flutter_test/flutter_test.dart';
import 'package:tickly/main.dart';

import 'fake_api.dart';

/// Usage: the app starts
Future<void> theAppStarts(WidgetTester tester) async {
  await tester.pumpWidget(App(api: fakeApi.api));
  await tester.pumpAndSettle();
}
