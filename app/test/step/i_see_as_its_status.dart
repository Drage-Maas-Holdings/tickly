import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

/// Usage: I see {'Triaged'} as its status
Future<void> iSeeAsItsStatus(WidgetTester tester, String status) async {
  expect(
    tester.widget<Text>(find.byKey(const Key('ticket-status'))).data,
    status,
  );
}
