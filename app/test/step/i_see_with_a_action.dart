import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

/// Usage: I see {'Couldn't send. Check your connection and try again.'} with a {'Retry'} action
Future<void> iSeeWithAAction(
  WidgetTester tester,
  String message,
  String action,
) async {
  final snackBar = find.byType(SnackBar);
  expect(snackBar, findsOneWidget);
  expect(
    find.descendant(of: snackBar, matching: find.text(message)),
    findsOneWidget,
  );
  expect(
    find.descendant(of: snackBar, matching: find.text(action)),
    findsOneWidget,
  );
}
