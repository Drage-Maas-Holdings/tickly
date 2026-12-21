import 'package:flutter_test/flutter_test.dart';

import 'i_press.dart';

/// Usage: I press {'Next'} twice
Future<void> iPressTwice(WidgetTester tester, String label) async {
  await iPress(tester, label);
  await iPress(tester, label);
}
