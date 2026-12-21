import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

/// Usage: the {'Back'} button is disabled
Future<void> theButtonIsDisabled(WidgetTester tester, String label) async {
  final button = find.widgetWithText(OutlinedButton, label);
  expect(button, findsOneWidget);
  expect(tester.widget<OutlinedButton>(button).onPressed, isNull);
}
