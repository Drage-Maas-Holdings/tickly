import 'package:flutter_test/flutter_test.dart';

import 'fake_api.dart';

/// Usage: the API answers
Future<void> theApiAnswers(WidgetTester tester) async {
  fakeApi.release();
  await tester.pumpAndSettle();
}
