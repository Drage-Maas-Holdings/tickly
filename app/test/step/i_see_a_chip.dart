import 'package:flutter_test/flutter_test.dart';
import 'package:tickly/widgets/status_chip.dart';

/// Usage: I see a {'Triaged'} chip
Future<void> iSeeAChip(WidgetTester tester, String status) async {
  expect(find.widgetWithText(StatusChip, status), findsOneWidget);
}
