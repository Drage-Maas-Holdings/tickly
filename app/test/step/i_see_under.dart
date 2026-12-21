import 'package:flutter_test/flutter_test.dart';

/// Usage: I see {'Demo staff'} under {'Assigned to'}
Future<void> iSeeUnder(WidgetTester tester, String value, String label) async {
  expect(find.text(label), findsOneWidget);
  expect(find.text(value), findsOneWidget);
  expect(
    tester.getTopLeft(find.text(value)).dy,
    greaterThan(tester.getTopLeft(find.text(label)).dy),
  );
}
