import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

/// Usage: I see {'Printer jams'} in the Subject field
Future<void> iSeeInTheSubjectField(WidgetTester tester, String subject) async {
  expect(
    find.descendant(
      of: find.byKey(const Key('subject-field')),
      matching: find.text(subject),
    ),
    findsOneWidget,
  );
}
