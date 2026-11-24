import 'package:flutter_test/flutter_test.dart';

/// Usage: I open {'Printer jams'}
Future<void> iOpen(WidgetTester tester, String subject) async {
  await tester.tap(find.text(subject));
  await tester.pumpAndSettle();
}
