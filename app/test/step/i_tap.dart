import 'package:flutter_test/flutter_test.dart';

/// Usage: I tap {'TKT-0001'}
Future<void> iTap(WidgetTester tester, String text) async {
  await tester.tap(find.text(text));
  await tester.pumpAndSettle();
}
