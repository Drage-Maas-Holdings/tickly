import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

/// Usage: I pick {'High'}
///
/// Picks the category card or the priority segment that carries the label.
Future<void> iPick(WidgetTester tester, String label) async {
  final inCategory = find.descendant(
    of: find.byKey(const Key('category-field')),
    matching: find.text(label),
  );
  final finder = inCategory.evaluate().isNotEmpty
      ? inCategory
      : find.descendant(
          of: find.byKey(const Key('priority-field')),
          matching: find.text(label),
        );
  expect(finder, findsOneWidget);
  await tester.ensureVisible(finder);
  await tester.pumpAndSettle();
  await tester.tap(finder);
  await tester.pumpAndSettle();
}
