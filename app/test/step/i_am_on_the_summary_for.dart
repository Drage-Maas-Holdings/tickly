import 'package:flutter_test/flutter_test.dart';

import 'fake_api.dart';
import 'i_enter_and_press_next.dart';
import 'i_pick_and_and_press_next.dart';
import 'i_start_a_new_ticket.dart';
import 'the_app_starts.dart';

/// Usage: I am on the summary for {'Printer jams'}
Future<void> iAmOnTheSummaryFor(WidgetTester tester, String subject) async {
  fakeApi = FakeTicketsApi();
  await theAppStarts(tester);
  await iStartANewTicket(tester);
  await iEnterAndPressNext(tester, subject);
  await iPickAndAndPressNext(tester, 'Hardware', 'High');
}
