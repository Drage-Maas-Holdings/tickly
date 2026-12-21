import 'package:flutter_test/flutter_test.dart';

/// Usage: I open the {'Resolved'} tab
Future<void> iOpenTheTab(WidgetTester tester, String tab) async {
  // Each segment's label ends with its count, such as "Resolved 1".
  await tester.tap(find.textContaining('$tab '));
  await tester.pumpAndSettle();
}
