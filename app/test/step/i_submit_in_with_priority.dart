import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

/// Usage: I submit {'Printer jams'} in {'Hardware'} with priority {'High'}
Future<void> iSubmitInWithPriority(
  WidgetTester tester,
  String subject,
  String category,
  String priority,
) async {
  await fillTicketForm(
    tester,
    subject: subject,
    category: category,
    priority: priority,
  );
  await tapSend(tester);
}

/// Opens the form if it is not open, fills in its fields and steps through the
/// wizard to the summary.
Future<void> fillTicketForm(
  WidgetTester tester, {
  required String subject,
  required String category,
  required String priority,
}) async {
  if (find.byKey(const Key('subject-field')).evaluate().isEmpty) {
    await tester.tap(find.byKey(const Key('new-ticket-button')));
    await tester.pumpAndSettle();
  }
  await tester.enterText(find.byKey(const Key('subject-field')), subject);
  await tester.enterText(
    find.byKey(const Key('description-field')),
    'Paper jams on every page',
  );
  await _next(tester);
  await _select(tester, const Key('category-field'), category);
  await _select(tester, const Key('priority-field'), priority);
  await _next(tester);
}

Future<void> _next(WidgetTester tester) async {
  await tester.tap(find.byKey(const Key('next-button')));
  await tester.pumpAndSettle();
}

Future<void> _select(WidgetTester tester, Key key, String label) async {
  await tester.tap(
    find.descendant(of: find.byKey(key), matching: find.byType(TextField)),
  );
  await tester.pumpAndSettle();
  await tester.tap(find.text(label).last);
  await tester.pumpAndSettle();
}

/// Scolls the form to its Send button and taps it.
Future<void> tapSend(WidgetTester tester) async {
  final send = find.byKey(const Key('send-button'));
  await tester.ensureVisible(send);
  await tester.pumpAndSettle();
  await tester.tap(send);
  await tester.pumpAndSettle();
}
