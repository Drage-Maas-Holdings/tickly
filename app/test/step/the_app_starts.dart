import 'package:flutter_test/flutter_test.dart';
import 'package:tickly/main.dart';

import 'clipboard.dart';
import 'fake_api.dart';

/// The clock the scenarios run at, so relative times never go stale.
final fixedNow = DateTime.utc(2026, 11, 24, 11);

/// Usage: the app starts
Future<void> theAppStarts(WidgetTester tester) async {
  watchClipboard(tester);
  await tester.pumpWidget(App(api: fakeApi.api, now: () => fixedNow));
  await tester.pumpAndSettle();
}
