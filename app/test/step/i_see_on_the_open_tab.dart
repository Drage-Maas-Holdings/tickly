import 'package:flutter_test/flutter_test.dart';

/// Usage: I see {'Printer jams'} on the Open tab
Future<void> iSeeOnTheOpenTab(WidgetTester tester, String subject) async {
  // The Open tab is the one home shows first.
  expect(find.text(subject), findsOneWidget);
}
