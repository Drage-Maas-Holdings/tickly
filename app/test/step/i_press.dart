import 'package:flutter_test/flutter_test.dart';

/// Usage: I press {'Close'}
Future<void> iPress(WidgetTester tester, String label) async {
  await tester.tap(find.text(label));
  await tester.pumpAndSettle();
}
