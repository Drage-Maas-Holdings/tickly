import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

/// Usage: I enter {'Printer jams'} and press Next
Future<void> iEnterAndPressNext(WidgetTester tester, String subject) async {
  await tester.enterText(find.byKey(const Key('subject-field')), subject);
  await tester.pumpAndSettle();
  await tester.tap(find.byKey(const Key('next-button')));
  await tester.pumpAndSettle();
}
