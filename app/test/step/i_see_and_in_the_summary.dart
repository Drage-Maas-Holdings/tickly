import 'package:flutter_test/flutter_test.dart';

/// Usage: I see {'Printer jams'}, {'Hardware'} and {'High'} in the summary
Future<void> iSeeAndInTheSummary(
  WidgetTester tester,
  String subject,
  String category,
  String priority,
) async {
  expect(find.text(subject), findsOneWidget);
  expect(find.text(category), findsOneWidget);
  expect(find.text(priority), findsOneWidget);
}
