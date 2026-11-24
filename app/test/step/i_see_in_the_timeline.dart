import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

/// Usage: I see {'24 November 2026, 09:00'} in the timeline
Future<void> iSeeInTheTimeline(WidgetTester tester, String text) async {
  expect(
    find.descendant(
      of: find.byKey(const Key('timeline')),
      matching: find.text(text),
    ),
    findsWidgets,
  );
}
