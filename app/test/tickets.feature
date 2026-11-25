Feature: Tickets

  Scenario: The wizard asks for the ticket in three steps
    Given the API has no tickets
    When the app starts
    And I start a new ticket
    Then I see the subject and description fields
    When I enter {'Printer jams'} and press Next
    Then I see the category and priority fields
    When I pick {'Hardware'} and {'High'} and press Next
    Then I see {'Printer jams'}, {'Hardware'} and {'High'} in the summary
    And I see a {'Send ticket'} button

  Scenario: Next with no subject says what is missing
    Given the API has no tickets
    When the app starts
    And I start a new ticket
    And I press {'Next'}
    Then I see {'Enter a subject'} text
    And I see {'Step 1 of 3'} text

  Scenario: Next on step 2 points to the missing choice
    Given the API has no tickets
    When the app starts
    And I start a new ticket
    And I enter {'Printer jams'} and press Next
    And I press {'Next'}
    Then I see {'Choose a category'} text
    When I pick {'Hardware'}
    And I press {'Next'}
    Then I see {'Choose a priority'} inside the viewport
    And I see {'Step 2 of 3'} text

  Scenario Outline: Going back keeps every value
    Given I am on the review for {'Printer jams'} in {'Hardware'} with {'High'}
    When I go back twice with {'<how>'}
    Then I see {'Printer jams'} in the Subject field
    When I press {'Next'} twice
    Then I see {'Printer jams'}, {'Hardware'} and {'High'} on the review

    Examples:
      | how          |
      | Back         |
      | Android back |

  Scenario: Editing the problem from the review
    Given I am on the review for {'Printer jams'} in {'Hardware'} with {'High'}
    When I press Edit on the Problem card
    And I change the subject to {'Printer jams daily'}
    And I press {'Back to review'}
    Then the review shows {'Printer jams daily'}

  Scenario: Closing with typed text asks first
    Given the API has no tickets
    When the app starts
    And I start a new ticket
    And I enter {'Printer jams'}
    And I tap close
    Then I see {'Discard this ticket?'} text

  Scenario: A sent ticket shows a confirmation
    Given the API has no tickets
    When the app starts
    And I submit {'Printer jams'} in {'Hardware'} with priority {'High'}
    Then I see {'Ticket sent'} text
    And I see {'TKT-0001'} text
    And I see a {'View ticket'} button
    And I see {'Done'} text

  Scenario: A failed send keeps the ticket
    Given the API cannot take tickets
    When the app starts
    And I submit a ticket
    Then I see {'Couldn\'t send. Check your connection and try again.'} with a {'Retry'} action
    And I see {'Printer jams'}, {'Hardware'} and {'High'} on the review

  Scenario: The Open tab shows open tickets as cards
    Given the API has {'Printer jams'} with priority {'High'} in {'Triaged'} and {'Old laptop'} in {'Resolved'}
    When the app starts
    Then I see {'Printer jams'} text
    And I see a {'Triaged'} chip
    And I see {'TKT-0001 · 2 h ago'} text
    And I see {'High'} text
    And I see {'Field support'} text
    And I do not see {'Old laptop'} text
    And the tabs read {'Open 1'} and {'Resolved 1'}

  Scenario: No open tickets invites a new one
    Given the API has no tickets
    When the app starts
    Then I see {'No open tickets'} text
    And I see a {'New ticket'} button in the empty state

  Scenario: The last card stays clear of the New ticket button
    Given the API has 20 tickets
    When the app starts
    And I scroll to the end
    Then the last card's bottom is above the New ticket button's top

  Scenario: A ticket's detail leads with its status
    Given the API has {'Printer jams'} assigned to {'Demo staff'}
    When the app starts
    And I open {'Printer jams'}
    Then I see {'Printer jams'} text
    And I see a {'Assigned'} chip
    And the progress step {'Assigned'} is current
    And I see {'Team'} above {'Field support'}
    And {'Assigned'} appears above {'Triaged'} in the timeline
    And {'Triaged'} appears above {'Submitted'} in the timeline
    And I see {'24 November 2026, 09:00'} in the timeline

  Scenario: The app bar names the ticket once its header scrolls off
    Given the API has {'Printer jams'} assigned to {'Demo staff'} with a long description
    When the app starts
    And I open {'Printer jams'}
    And I scroll to the end
    Then the app bar shows {'TKT-0001'}

  Scenario: Tapping the reference copies it
    Given the API has {'Printer jams'} in {'Triaged'}
    When the app starts
    And I open {'Printer jams'}
    And I tap {'TKT-0001'}
    Then the clipboard holds {'TKT-0001'}
    And I see {'Copied'} text

  Scenario: Pulling down shows a move staff have made
    Given I am viewing {'Printer jams'} in {'Triaged'}
    When staff move it to {'Assigned'}
    And I pull down
    Then I see {'Assigned'} as its status
    And I see an {'Assigned'} event

  Scenario: A viewed ticket is listed when I go back
    Given the API has no tickets
    When the app starts
    And I submit {'Printer jams'} in {'Hardware'} with priority {'High'}
    And I press {'View ticket'}
    And I go back
    Then I see {'Printer jams'} on the Open tab

  Scenario: Back is disabled while sending
    Given the API holds a sent ticket until released
    When the app starts
    And I start a new ticket
    And I enter {'Printer jams'} and press Next
    And I pick {'Hardware'} and {'High'} and press Next
    And I send the ticket
    Then the {'Back'} button is disabled
    When the API answers
    Then I see {'Ticket sent'} text

  Scenario: A refused ticket shows the API's reason
    Given the API refuses tickets with 422 {'Unprocessable Content'} and {'the subject must be 1 to 200 characters'}
    When the app starts
    And I submit a ticket
    Then I see {'Printer jams'}, {'Hardware'} and {'High'} on the review
    And the snackbar shows {'Unprocessable Content: the subject must be 1 to 200 characters'}

  Scenario: An unreachable API shows an error and a retry button
    Given the API cannot be reached
    When the app starts
    Then I see {'Retry'} text

  Scenario: An assigned ticket shows its assignee
    Given the API has {'Printer jams'} assigned to {'Demo staff'}
    And the app starts
    When I open {'Printer jams'}
    Then I see {'Demo staff'} under {'Assigned to'}

  Scenario: A resolved ticket shows its resolution note
    Given the API has {'Printer jams'} resolved with {'Replaced the fuser.'}
    And the app starts
    When I open the {'Resolved'} tab
    And I open {'Printer jams'}
    And I scroll to the end
    Then I see {'Resolution'} text
    And I see {'Replaced the fuser.'} text

  Scenario: Closing a resolved ticket
    Given the API has {'Printer jams'} resolved
    And the app starts
    When I open the {'Resolved'} tab
    And I open {'Printer jams'}
    And I press {'Close ticket'}
    And I confirm the close
    Then I see {'Closed'} as its status
    And I see {'Closed'} in the timeline

  Scenario: Cancelling the close keeps the ticket resolved
    Given the API has {'Printer jams'} resolved
    And the app starts
    When I open the {'Resolved'} tab
    And I open {'Printer jams'}
    And I press {'Close ticket'}
    And I cancel the close
    Then I see {'Resolved'} as its status

  Scenario: An open ticket cannot be closed
    Given the API has {'Printer jams'} in {'In progress'}
    And the app starts
    When I open {'Printer jams'}
    Then I see no {'Close ticket'} button
