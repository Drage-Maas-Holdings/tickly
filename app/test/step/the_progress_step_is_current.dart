import 'package:flutter_test/flutter_test.dart';

/// Usage: the progress step {'Assigned'} is current
Future<void> theProgressStepIsCurrent(WidgetTester tester, String step) async {
  final semantics = tester.ensureSemantics();
  expect(find.bySemanticsLabel('$step, current step'), findsOneWidget);
  semantics.dispose();
}
