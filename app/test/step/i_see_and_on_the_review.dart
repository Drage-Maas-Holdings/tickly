import 'package:flutter_test/flutter_test.dart';

/// Usage: I see {'Printer jams'}, {'Hardware'} and {'High'} on the review
Future<void> iSeeAndOnTheReview(
  WidgetTester tester,
  String subject,
  String category,
  String priority,
) async {
  expect(find.text('Step 3 of 3'), findsOneWidget);
  expect(find.text(subject), findsOneWidget);
  expect(find.text(category), findsOneWidget);
  expect(find.text(priority), findsOneWidget);
}
