import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

/// Usage: I pick {'High'}
Future<void> iPick(WidgetTester tester, String label) async {
  final menu = find.byWidgetPredicate(
    (widget) =>
        widget is DropdownMenu<String> &&
        widget.dropdownMenuEntries.any((entry) => entry.label == label),
  );
  expect(menu, findsOneWidget);
  await tester.tap(find.descendant(of: menu, matching: find.byType(TextField)));
  await tester.pumpAndSettle();
  await tester.tap(find.text(label).last);
  await tester.pumpAndSettle();
}
