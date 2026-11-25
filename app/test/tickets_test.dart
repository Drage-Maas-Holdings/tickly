// GENERATED CODE - DO NOT MODIFY BY HAND
// ignore_for_file: type=lint, type=warning

import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';

import './step/the_api_has_no_tickets.dart';
import './step/the_app_starts.dart';
import './step/i_submit_in_with_priority.dart';
import './step/i_see_text.dart';
import './step/i_start_a_new_ticket.dart';
import './step/i_see_the_subject_and_description_fields.dart';
import './step/i_enter_and_press_next.dart';
import './step/i_see_the_category_and_priority_fields.dart';
import './step/i_pick_and_and_press_next.dart';
import './step/i_see_and_in_the_summary.dart';
import './step/i_see_a_button.dart';
import './step/next_is_disabled.dart';
import './step/i_enter.dart';
import './step/next_is_enabled.dart';
import './step/i_press.dart';
import './step/i_pick.dart';
import './step/i_am_on_the_summary_for.dart';
import './step/i_see_in_the_subject_field.dart';
import './step/the_api_has_with_priority_in_and_in.dart';
import './step/i_see_a_chip.dart';
import './step/i_do_not_see_text.dart';
import './step/the_tabs_read_and.dart';
import './step/i_see_a_button_in_the_empty_state.dart';
import './step/the_api_has20_tickets.dart';
import './step/i_scroll_to_the_end.dart';
import './step/the_last_cards_bottom_is_above_the_new_ticket_buttons_top.dart';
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
import './step/the_api_has_assigned_to.dart';
import './step/the_api_has_resolved_with.dart';
import './step/i_open_the_tab.dart';
import './step/the_api_has_resolved.dart';
import './step/i_confirm_the_close.dart';
import './step/i_cancel_the_close.dart';
import './step/the_api_has_in.dart';
import './step/i_see_no_button.dart';

void main() {
  group('''Tickets''', () {
    testWidgets('''Submitting a ticket shows its reference''', (tester) async {
      await theApiHasNoTickets(tester);
      await theAppStarts(tester);
      await iSubmitInWithPriority(tester, 'Printer jams', 'Hardware', 'High');
      await iSeeText(tester, 'TKT-0001');
    });
    testWidgets('''The wizard asks for the ticket in three steps''', (
      tester,
    ) async {
      await theApiHasNoTickets(tester);
      await theAppStarts(tester);
      await iStartANewTicket(tester);
      await iSeeTheSubjectAndDescriptionFields(tester);
      await iEnterAndPressNext(tester, 'Printer jams');
      await iSeeTheCategoryAndPriorityFields(tester);
      await iPickAndAndPressNext(tester, 'Hardware', 'High');
      await iSeeAndInTheSummary(tester, 'Printer jams', 'Hardware', 'High');
      await iSeeAButton(tester, 'Send');
    });
    testWidgets('''Next waits for the required fields''', (tester) async {
      await theApiHasNoTickets(tester);
      await theAppStarts(tester);
      await iStartANewTicket(tester);
      await nextIsDisabled(tester);
      await iEnter(tester, 'Printer jams');
      await nextIsEnabled(tester);
      await iPress(tester, 'Next');
      await iPick(tester, 'Hardware');
      await nextIsDisabled(tester);
      await iPick(tester, 'High');
      await nextIsEnabled(tester);
    });
    testWidgets('''Back keeps what I entered''', (tester) async {
      await iAmOnTheSummaryFor(tester, 'Printer jams');
      await iPress(tester, 'Back');
      await iPress(tester, 'Back');
      await iSeeInTheSubjectField(tester, 'Printer jams');
      await iPress(tester, 'Back');
      await iSeeText(tester, 'No open tickets');
    });
    testWidgets('''The Open tab shows open tickets as cards''', (tester) async {
      await theApiHasWithPriorityInAndIn(
        tester,
        'Printer jams',
        'High',
        'Triaged',
        'Old laptop',
        'Resolved',
      );
      await theAppStarts(tester);
      await iSeeText(tester, 'Printer jams');
      await iSeeAChip(tester, 'Triaged');
      await iSeeText(tester, 'TKT-0001 · 2 h ago');
      await iSeeText(tester, 'High');
      await iSeeText(tester, 'Field support');
      await iDoNotSeeText(tester, 'Old laptop');
      await theTabsReadAnd(tester, 'Open 1', 'Resolved 1');
    });
    testWidgets('''No open tickets invites a new one''', (tester) async {
      await theApiHasNoTickets(tester);
      await theAppStarts(tester);
      await iSeeText(tester, 'No open tickets');
      await iSeeAButtonInTheEmptyState(tester, 'New ticket');
    });
    testWidgets('''The last card stays clear of the New ticket button''', (
      tester,
    ) async {
      await theApiHas20Tickets(tester);
      await theAppStarts(tester);
      await iScrollToTheEnd(tester);
      await theLastCardsBottomIsAboveTheNewTicketButtonsTop(tester);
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
      await iSeeAndInTheSummary(tester, 'Printer jams', 'Hardware', 'High');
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
    testWidgets('''An assigned ticket shows its assignee''', (tester) async {
      await theApiHasAssignedTo(tester, 'Printer jams', 'Demo staff');
      await theAppStarts(tester);
      await iOpen(tester, 'Printer jams');
      await iSeeText(tester, 'Assigned to Demo staff');
    });
    testWidgets('''A resolved ticket shows its resolution note''', (
      tester,
    ) async {
      await theApiHasResolvedWith(
        tester,
        'Printer jams',
        'Replaced the fuser.',
      );
      await theAppStarts(tester);
      await iOpenTheTab(tester, 'Resolved');
      await iOpen(tester, 'Printer jams');
      await iSeeText(tester, 'Resolution');
      await iSeeText(tester, 'Replaced the fuser.');
    });
    testWidgets('''Closing a resolved ticket''', (tester) async {
      await theApiHasResolved(tester, 'Printer jams');
      await theAppStarts(tester);
      await iOpenTheTab(tester, 'Resolved');
      await iOpen(tester, 'Printer jams');
      await iPress(tester, 'Close');
      await iConfirmTheClose(tester);
      await iSeeAsItsStatus(tester, 'Closed');
      await iSeeInTheTimeline(tester, 'Closed');
    });
    testWidgets('''Cancelling the close keeps the ticket resolved''', (
      tester,
    ) async {
      await theApiHasResolved(tester, 'Printer jams');
      await theAppStarts(tester);
      await iOpenTheTab(tester, 'Resolved');
      await iOpen(tester, 'Printer jams');
      await iPress(tester, 'Close');
      await iCancelTheClose(tester);
      await iSeeAsItsStatus(tester, 'Resolved');
    });
    testWidgets('''An open ticket cannot be closed''', (tester) async {
      await theApiHasIn(tester, 'Printer jams', 'In progress');
      await theAppStarts(tester);
      await iOpen(tester, 'Printer jams');
      await iSeeNoButton(tester, 'Close');
    });
  });
}
