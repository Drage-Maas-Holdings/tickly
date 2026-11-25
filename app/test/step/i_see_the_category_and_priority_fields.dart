import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

/// Usage: I see the category and priority fields
Future<void> iSeeTheCategoryAndPriorityFields(WidgetTester tester) async {
  expect(find.byKey(const Key('category-field')), findsOneWidget);
  expect(find.byKey(const Key('priority-field')), findsOneWidget);
}
