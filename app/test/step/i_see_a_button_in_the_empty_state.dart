import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:tickly/widgets/empty_state.dart';

/// Usage: I see a {'New ticket'} button in the empty state
Future<void> iSeeAButtonInTheEmptyState(
  WidgetTester tester,
  String label,
) async {
  expect(
    find.descendant(
      of: find.byType(EmptyState),
      matching: find.widgetWithText(FilledButton, label),
    ),
    findsOneWidget,
  );
}
