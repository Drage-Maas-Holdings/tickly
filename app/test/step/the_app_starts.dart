import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:tickly/main.dart';

import 'clipboard.dart';
import 'fake_api.dart';

/// The clock the scenarios run at, so relative times never go stale.
final fixedNow = DateTime.utc(2026, 11, 24, 11);

/// Usage: the app starts
///
/// The scenarios run at the size of the phone the app is made for.
Future<void> theAppStarts(WidgetTester tester) async {
  tester.view.physicalSize = const Size(360, 640);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  watchClipboard(tester);
  await tester.pumpWidget(App(api: fakeApi.api, now: () => fixedNow));
  await tester.pumpAndSettle();
}
