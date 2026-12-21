import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

/// Usage: the snackbar shows {'Unprocessable Content: the subject must be 1 to 200 characters'}
Future<void> theSnackbarShows(WidgetTester tester, String message) async {
  final snackBar = find.byType(SnackBar);
  expect(snackBar, findsOneWidget);
  expect(
    find.descendant(of: snackBar, matching: find.text(message)),
    findsOneWidget,
  );
}
