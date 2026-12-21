import 'package:flutter_test/flutter_test.dart';

/// Usage: I see {'Choose a priority'} inside the viewport
Future<void> iSeeInsideTheViewport(WidgetTester tester, String text) async {
  final finder = find.text(text);
  expect(finder, findsOneWidget);
  final rect = tester.getRect(finder);
  final view = tester.view.physicalSize / tester.view.devicePixelRatio;
  expect(
    rect.top,
    greaterThanOrEqualTo(0),
    reason: '"$text" is above the view',
  );
  expect(
    rect.bottom,
    lessThanOrEqualTo(view.height),
    reason: '"$text" is below the view',
  );
  expect(rect.left, greaterThanOrEqualTo(0), reason: '"$text" is off the left');
  expect(
    rect.right,
    lessThanOrEqualTo(view.width),
    reason: '"$text" is off the right',
  );
}
