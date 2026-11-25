import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

/// Usage: I see a {'Send'} button
Future<void> iSeeAButton(WidgetTester tester, String label) async {
  expect(find.widgetWithText(FilledButton, label), findsOneWidget);
}
