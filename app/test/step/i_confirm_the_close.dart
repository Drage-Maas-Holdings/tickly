import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

/// Usage: I confirm the close
Future<void> iConfirmTheClose(WidgetTester tester) async {
  await tester.tap(find.byKey(const Key('confirm-close')));
  await tester.pumpAndSettle();
}
