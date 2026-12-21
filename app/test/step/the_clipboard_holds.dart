import 'package:flutter_test/flutter_test.dart';

import 'clipboard.dart';

/// Usage: the clipboard holds {'TKT-0001'}
Future<void> theClipboardHolds(WidgetTester tester, String text) async {
  expect(copiedText, text);
}
