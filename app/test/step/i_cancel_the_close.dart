import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

/// Usage: I cancel the close
Future<void> iCancelTheClose(WidgetTester tester) async {
  await tester.tap(find.byKey(const Key('cancel-close')));
  await tester.pumpAndSettle();
}
