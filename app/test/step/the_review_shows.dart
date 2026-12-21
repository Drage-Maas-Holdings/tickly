import 'package:flutter_test/flutter_test.dart';

/// Usage: the review shows {'Printer jams daily'}
Future<void> theReviewShows(WidgetTester tester, String text) async {
  expect(find.text('Step 3 of 3'), findsOneWidget);
  expect(find.text(text), findsOneWidget);
}
