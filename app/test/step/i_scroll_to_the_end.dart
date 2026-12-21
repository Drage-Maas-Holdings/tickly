import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

/// Usage: I scroll to the end
Future<void> iScrollToTheEnd(WidgetTester tester) async {
  await tester.drag(find.byType(CustomScrollView), const Offset(0, -10000));
  await tester.pumpAndSettle();
}
