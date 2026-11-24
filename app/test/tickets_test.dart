// GENERATED CODE - DO NOT MODIFY BY HAND
// ignore_for_file: type=lint, type=warning

import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';

import './step/the_api_has_no_tickets.dart';
import './step/the_app_starts.dart';
import './step/i_submit_in_with_priority.dart';
import './step/i_see_text.dart';
import './step/the_api_has_in_and_in.dart';
import './step/the_api_has_submitted_and_triaged_at.dart';
import './step/i_open.dart';
import './step/i_see_as_its_status.dart';
import './step/appears_above_in_the_timeline.dart';
import './step/i_see_in_the_timeline.dart';
import './step/i_am_viewing_in.dart';
import './step/staff_move_it_to.dart';
import './step/i_pull_down.dart';
import './step/i_see_an_event.dart';
import './step/the_api_refuses_tickets_with422_and.dart';
import './step/i_submit_a_ticket.dart';
import './step/the_api_cannot_be_reached.dart';

void main() {
  group('''Tickets''', () {
    testWidgets('''Submitting a ticket shows its reference''', (tester) async {
      await theApiHasNoTickets(tester);
      await theAppStarts(tester);
      await iSubmitInWithPriority(tester, 'Printer jams', 'Hardware', 'High');
      await iSeeText(tester, 'TKT-0001');
    });
    testWidgets('''The list shows my tickets''', (tester) async {
      await theApiHasInAndIn(
        tester,
        'Printer jams',
        'Triaged',
        'Cannot sign in',
        'Assigned',
      );
      await theAppStarts(tester);
      await iSeeText(tester, 'TKT-0001');
      await iSeeText(tester, 'Printer jams');
      await iSeeText(tester, 'Triaged');
      await iSeeText(tester, 'TKT-0002');
      await iSeeText(tester, 'Cannot sign in');
      await iSeeText(tester, 'Assigned');
    });
    testWidgets('''A ticket shows its team and timeline''', (tester) async {
      await theApiHasSubmittedAndTriagedAt(
        tester,
        'Printer jams',
        '2026-11-24T09:00:00Z',
      );
      await theAppStarts(tester);
      await iOpen(tester, 'Printer jams');
      await iSeeAsItsStatus(tester, 'Triaged');
      await iSeeText(tester, 'Field support');
      await appearsAboveInTheTimeline(tester, 'Submitted', 'Triaged');
      await iSeeInTheTimeline(tester, '24 November 2026, 09:00');
    });
    testWidgets('''Pulling down shows a move staff have made''', (
      tester,
    ) async {
      await iAmViewingIn(tester, 'Printer jams', 'Triaged');
      await staffMoveItTo(tester, 'Assigned');
      await iPullDown(tester);
      await iSeeAsItsStatus(tester, 'Assigned');
      await iSeeAnEvent(tester, 'Assigned');
    });
    testWidgets('''A refused ticket shows the API's reason''', (tester) async {
      await theApiRefusesTicketsWith422And(
        tester,
        'Unprocessable Content',
        'the subject must be 1 to 200 characters',
      );
      await theAppStarts(tester);
      await iSubmitATicket(tester);
      await iSeeText(
        tester,
        'Unprocessable Content: the subject must be 1 to 200 characters',
      );
    });
    testWidgets('''An unreachable API shows an error and a retry button''', (
      tester,
    ) async {
      await theApiCannotBeReached(tester);
      await theAppStarts(tester);
      await iSeeText(tester, 'Retry');
    });
  });
}
