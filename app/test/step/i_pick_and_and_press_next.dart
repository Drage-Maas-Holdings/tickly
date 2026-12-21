import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

import 'i_pick.dart';

/// Usage: I pick {'Hardware'} and {'High'} and press Next
Future<void> iPickAndAndPressNext(
  WidgetTester tester,
  String category,
  String priority,
) async {
  await iPick(tester, category);
  await iPick(tester, priority);
  await tester.tap(find.byKey(const Key('next-button')));
  await tester.pumpAndSettle();
}
