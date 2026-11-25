// GENERATED CODE - DO NOT MODIFY BY HAND
// ignore_for_file: type=lint, type=warning

import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';

import './step/the_api_has_no_tickets.dart';
import './step/the_app_starts.dart';
import './step/i_start_a_new_ticket.dart';
import './step/i_see_the_subject_and_description_fields.dart';
import './step/i_enter_and_press_next.dart';
import './step/i_see_the_category_and_priority_fields.dart';
import './step/i_pick_and_and_press_next.dart';
import './step/i_see_and_in_the_summary.dart';
import './step/i_see_a_button.dart';
import './step/i_press.dart';
import './step/i_see_text.dart';
import './step/i_pick.dart';
import './step/i_see_inside_the_viewport.dart';
import './step/i_am_on_the_review_for_in_with.dart';
import './step/i_go_back_twice_with.dart';
import './step/i_see_in_the_subject_field.dart';
import './step/i_press_twice.dart';
import './step/i_see_and_on_the_review.dart';
import './step/i_press_edit_on_the_problem_card.dart';
import './step/i_change_the_subject_to.dart';
import './step/the_review_shows.dart';
import './step/i_enter.dart';
import './step/i_tap_close.dart';
import './step/i_submit_in_with_priority.dart';
import './step/the_api_cannot_take_tickets.dart';
import './step/i_submit_a_ticket.dart';
import './step/i_see_with_a_action.dart';
import './step/the_api_has_with_priority_in_and_in.dart';
import './step/i_see_a_chip.dart';
import './step/i_do_not_see_text.dart';
import './step/the_tabs_read_and.dart';
import './step/i_see_a_button_in_the_empty_state.dart';
import './step/the_api_has20_tickets.dart';
import './step/i_scroll_to_the_end.dart';
import './step/the_last_cards_bottom_is_above_the_new_ticket_buttons_top.dart';
import './step/the_api_has_assigned_to.dart';
import './step/i_open.dart';
import './step/the_progress_step_is_current.dart';
import './step/i_see_above.dart';
import './step/appears_above_in_the_timeline.dart';
import './step/i_see_in_the_timeline.dart';
import './step/the_api_has_assigned_to_with_a_long_description.dart';
import './step/the_app_bar_shows.dart';
import './step/the_api_has_in.dart';
import './step/i_tap.dart';
import './step/the_clipboard_holds.dart';
import './step/i_am_viewing_in.dart';
import './step/staff_move_it_to.dart';
import './step/i_pull_down.dart';
import './step/i_see_as_its_status.dart';
import './step/i_see_an_event.dart';
import './step/i_go_back.dart';
import './step/i_see_on_the_open_tab.dart';
import './step/the_api_holds_a_sent_ticket_until_released.dart';
import './step/i_send_the_ticket.dart';
import './step/the_button_is_disabled.dart';
import './step/the_api_answers.dart';
import './step/the_api_refuses_tickets_with422_and.dart';
import './step/the_snackbar_shows.dart';
import './step/the_api_cannot_be_reached.dart';
import './step/i_see_under.dart';
import './step/the_api_has_resolved_with.dart';
import './step/i_open_the_tab.dart';
import './step/the_api_has_resolved.dart';
import './step/i_confirm_the_close.dart';
import './step/i_cancel_the_close.dart';
import './step/i_see_no_button.dart';

void main() {
  group('''Tickets''', () {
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
      await iSeeAButton(tester, 'Send ticket');
    });
    testWidgets('''Next with no subject says what is missing''', (
      tester,
    ) async {
      await theApiHasNoTickets(tester);
      await theAppStarts(tester);
      await iStartANewTicket(tester);
      await iPress(tester, 'Next');
      await iSeeText(tester, 'Enter a subject');
      await iSeeText(tester, 'Step 1 of 3');
    });
    testWidgets('''Next on step 2 points to the missing choice''', (
      tester,
    ) async {
      await theApiHasNoTickets(tester);
      await theAppStarts(tester);
      await iStartANewTicket(tester);
      await iEnterAndPressNext(tester, 'Printer jams');
      await iPress(tester, 'Next');
      await iSeeText(tester, 'Choose a category');
      await iPick(tester, 'Hardware');
      await iPress(tester, 'Next');
      await iSeeInsideTheViewport(tester, 'Choose a priority');
      await iSeeText(tester, 'Step 2 of 3');
    });
    testWidgets('''Going back keeps every value (Back)''', (tester) async {
      await iAmOnTheReviewForInWith(tester, 'Printer jams', 'Hardware', 'High');
      await iGoBackTwiceWith(tester, 'Back');
      await iSeeInTheSubjectField(tester, 'Printer jams');
      await iPressTwice(tester, 'Next');
      await iSeeAndOnTheReview(tester, 'Printer jams', 'Hardware', 'High');
    });
    testWidgets('''Going back keeps every value (Android back)''', (
      tester,
    ) async {
      await iAmOnTheReviewForInWith(tester, 'Printer jams', 'Hardware', 'High');
      await iGoBackTwiceWith(tester, 'Android back');
      await iSeeInTheSubjectField(tester, 'Printer jams');
      await iPressTwice(tester, 'Next');
      await iSeeAndOnTheReview(tester, 'Printer jams', 'Hardware', 'High');
    });
    testWidgets('''Editing the problem from the review''', (tester) async {
      await iAmOnTheReviewForInWith(tester, 'Printer jams', 'Hardware', 'High');
      await iPressEditOnTheProblemCard(tester);
      await iChangeTheSubjectTo(tester, 'Printer jams daily');
      await iPress(tester, 'Back to review');
      await theReviewShows(tester, 'Printer jams daily');
    });
    testWidgets('''Closing with typed text asks first''', (tester) async {
      await theApiHasNoTickets(tester);
      await theAppStarts(tester);
      await iStartANewTicket(tester);
      await iEnter(tester, 'Printer jams');
      await iTapClose(tester);
      await iSeeText(tester, 'Discard this ticket?');
    });
    testWidgets('''A sent ticket shows a confirmation''', (tester) async {
      await theApiHasNoTickets(tester);
      await theAppStarts(tester);
      await iSubmitInWithPriority(tester, 'Printer jams', 'Hardware', 'High');
      await iSeeText(tester, 'Ticket sent');
      await iSeeText(tester, 'TKT-0001');
      await iSeeAButton(tester, 'View ticket');
      await iSeeText(tester, 'Done');
    });
    testWidgets('''A failed send keeps the ticket''', (tester) async {
      await theApiCannotTakeTickets(tester);
      await theAppStarts(tester);
      await iSubmitATicket(tester);
      await iSeeWithAAction(
        tester,
        'Couldn\'t send. Check your connection and try again.',
        'Retry',
      );
      await iSeeAndOnTheReview(tester, 'Printer jams', 'Hardware', 'High');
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
    testWidgets('''A ticket's detail leads with its status''', (tester) async {
      await theApiHasAssignedTo(tester, 'Printer jams', 'Demo staff');
      await theAppStarts(tester);
      await iOpen(tester, 'Printer jams');
      await iSeeText(tester, 'Printer jams');
      await iSeeAChip(tester, 'Assigned');
      await theProgressStepIsCurrent(tester, 'Assigned');
      await iSeeAbove(tester, 'Team', 'Field support');
      await appearsAboveInTheTimeline(tester, 'Assigned', 'Triaged');
      await appearsAboveInTheTimeline(tester, 'Triaged', 'Submitted');
      await iSeeInTheTimeline(tester, '24 November 2026, 09:00');
    });
    testWidgets(
      '''The app bar names the ticket once its header scrolls off''',
      (tester) async {
        await theApiHasAssignedToWithALongDescription(
          tester,
          'Printer jams',
          'Demo staff',
        );
        await theAppStarts(tester);
        await iOpen(tester, 'Printer jams');
        await iScrollToTheEnd(tester);
        await theAppBarShows(tester, 'TKT-0001');
      },
    );
    testWidgets('''Tapping the reference copies it''', (tester) async {
      await theApiHasIn(tester, 'Printer jams', 'Triaged');
      await theAppStarts(tester);
      await iOpen(tester, 'Printer jams');
      await iTap(tester, 'TKT-0001');
      await theClipboardHolds(tester, 'TKT-0001');
      await iSeeText(tester, 'Copied');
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
    testWidgets('''A viewed ticket is listed when I go back''', (tester) async {
      await theApiHasNoTickets(tester);
      await theAppStarts(tester);
      await iSubmitInWithPriority(tester, 'Printer jams', 'Hardware', 'High');
      await iPress(tester, 'View ticket');
      await iGoBack(tester);
      await iSeeOnTheOpenTab(tester, 'Printer jams');
    });
    testWidgets('''Back is disabled while sending''', (tester) async {
      await theApiHoldsASentTicketUntilReleased(tester);
      await theAppStarts(tester);
      await iStartANewTicket(tester);
      await iEnterAndPressNext(tester, 'Printer jams');
      await iPickAndAndPressNext(tester, 'Hardware', 'High');
      await iSendTheTicket(tester);
      await theButtonIsDisabled(tester, 'Back');
      await theApiAnswers(tester);
      await iSeeText(tester, 'Ticket sent');
    });
    testWidgets('''A refused ticket shows the API's reason''', (tester) async {
      await theApiRefusesTicketsWith422And(
        tester,
        'Unprocessable Content',
        'the subject must be 1 to 200 characters',
      );
      await theAppStarts(tester);
      await iSubmitATicket(tester);
      await iSeeAndOnTheReview(tester, 'Printer jams', 'Hardware', 'High');
      await theSnackbarShows(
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
      await iSeeUnder(tester, 'Demo staff', 'Assigned to');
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
      await iScrollToTheEnd(tester);
      await iSeeText(tester, 'Resolution');
      await iSeeText(tester, 'Replaced the fuser.');
    });
    testWidgets('''Closing a resolved ticket''', (tester) async {
      await theApiHasResolved(tester, 'Printer jams');
      await theAppStarts(tester);
      await iOpenTheTab(tester, 'Resolved');
      await iOpen(tester, 'Printer jams');
      await iPress(tester, 'Close ticket');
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
      await iPress(tester, 'Close ticket');
      await iCancelTheClose(tester);
      await iSeeAsItsStatus(tester, 'Resolved');
    });
    testWidgets('''An open ticket cannot be closed''', (tester) async {
      await theApiHasIn(tester, 'Printer jams', 'In progress');
      await theAppStarts(tester);
      await iOpen(tester, 'Printer jams');
      await iSeeNoButton(tester, 'Close ticket');
    });
  });
}
