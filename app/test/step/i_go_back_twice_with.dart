import 'package:flutter_test/flutter_test.dart';

import 'i_press.dart';

/// Usage: I go back twice with {'Back'}
Future<void> iGoBackTwiceWith(WidgetTester tester, String how) async {
  for (var i = 0; i < 2; i++) {
    if (how == 'Android back') {
      await tester.binding.handlePopRoute();
      await tester.pumpAndSettle();
    } else {
      await iPress(tester, how);
    }
  }
}
