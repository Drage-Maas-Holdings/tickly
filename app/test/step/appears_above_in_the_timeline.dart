import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

/// Usage: {'Submitted'} appears above {'Triaged'} in the timeline
Future<void> appearsAboveInTheTimeline(
  WidgetTester tester,
  String above,
  String below,
) async {
  final timeline = find.byKey(const Key('timeline'));
  final top = tester.getTopLeft(
    find.descendant(of: timeline, matching: find.text(above)),
  );
  final bottom = tester.getTopLeft(
    find.descendant(of: timeline, matching: find.text(below)),
  );
  expect(top.dy, lessThan(bottom.dy));
}
