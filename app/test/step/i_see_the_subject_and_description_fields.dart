import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

/// Usage: I see the subject and description fields
Future<void> iSeeTheSubjectAndDescriptionFields(WidgetTester tester) async {
  expect(find.byKey(const Key('subject-field')), findsOneWidget);
  expect(find.byKey(const Key('description-field')), findsOneWidget);
}
