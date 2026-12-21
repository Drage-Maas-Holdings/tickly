import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

/// Usage: I enter {'Printer jams'}
Future<void> iEnter(WidgetTester tester, String subject) async {
  await tester.enterText(find.byKey(const Key('subject-field')), subject);
  await tester.pumpAndSettle();
}
