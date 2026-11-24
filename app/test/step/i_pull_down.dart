import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

/// Usage: I pull down
Future<void> iPullDown(WidgetTester tester) async {
  await tester.fling(
    find.byKey(const Key('ticket-view')),
    const Offset(0, 300),
    1000,
  );
  await tester.pumpAndSettle();
}
