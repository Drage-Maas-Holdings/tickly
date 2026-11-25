import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

/// Usage: I change the subject to {'Printer jams daily'}
Future<void> iChangeTheSubjectTo(WidgetTester tester, String subject) async {
  await tester.enterText(find.byKey(const Key('subject-field')), subject);
  await tester.pumpAndSettle();
}
