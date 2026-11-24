import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

/// Usage: Next is enabled
Future<void> nextIsEnabled(WidgetTester tester) async {
  final next = tester.widget<FilledButton>(
    find.byKey(const Key('next-button')),
  );
  expect(next.onPressed, isNotNull);
}
