import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

/// Usage: I add the item {'eggs'}
Future<void> iAddTheItem(WidgetTester tester, String param1) async {
  await tester.enterText(find.byKey(const Key('name-field')), param1);
  await tester.tap(find.byKey(const Key('add-button')));
  await tester.pumpAndSettle();
}
