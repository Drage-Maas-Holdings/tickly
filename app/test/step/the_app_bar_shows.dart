import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

/// Usage: the app bar shows {'TKT-0001'}
Future<void> theAppBarShows(WidgetTester tester, String text) async {
  expect(
    find.descendant(of: find.byType(AppBar), matching: find.text(text)),
    findsOneWidget,
  );
}
