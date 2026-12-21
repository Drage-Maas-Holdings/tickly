import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

/// Usage: I see no {'Close'} button
Future<void> iSeeNoButton(WidgetTester tester, String label) async {
  expect(find.widgetWithText(FilledButton, label), findsNothing);
}
