import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

/// Usage: I tap close
Future<void> iTapClose(WidgetTester tester) async {
  await tester.tap(find.byKey(const Key('close-button')));
  await tester.pumpAndSettle();
}
