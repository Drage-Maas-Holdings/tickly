import 'package:flutter_test/flutter_test.dart';

/// Usage: I see {'Team'} above {'Field support'}
Future<void> iSeeAbove(WidgetTester tester, String above, String below) async {
  expect(find.text(above), findsOneWidget);
  expect(find.text(below), findsOneWidget);
  expect(
    tester.getTopLeft(find.text(above)).dy,
    lessThan(tester.getTopLeft(find.text(below)).dy),
  );
}
