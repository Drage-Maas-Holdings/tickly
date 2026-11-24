import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

/// Usage: I see an {'Assigned'} event
Future<void> iSeeAnEvent(WidgetTester tester, String status) async {
  expect(
    find.descendant(
      of: find.byKey(const Key('timeline')),
      matching: find.text(status),
    ),
    findsWidgets,
  );
}
