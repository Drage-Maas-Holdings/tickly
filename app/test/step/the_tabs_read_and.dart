import 'package:flutter_test/flutter_test.dart';

/// Usage: the tabs read {'Open 1'} and {'Resolved 1'}
Future<void> theTabsReadAnd(
  WidgetTester tester,
  String open,
  String resolved,
) async {
  expect(find.text(open), findsOneWidget);
  expect(find.text(resolved), findsOneWidget);
}
