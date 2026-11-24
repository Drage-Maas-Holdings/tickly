Feature: Tickets

  Scenario: Submitting a ticket shows its reference
    Given the API has no tickets
    When the app starts
    And I submit {'Printer jams'} in {'Hardware'} with priority {'High'}
    Then I see {'TKT-0001'} text

  Scenario: The wizard asks for the ticket in three steps
    Given the API has no tickets
    When the app starts
    And I start a new ticket
    Then I see the subject and description fields
    When I enter {'Printer jams'} and press Next
    Then I see the category and priority fields
    When I pick {'Hardware'} and {'High'} and press Next
    Then I see {'Printer jams'}, {'Hardware'} and {'High'} in the summary
    And I see a {'Send'} button

  Scenario: Next waits for the required fields
    Given the API has no tickets
    When the app starts
    And I start a new ticket
    Then Next is disabled
    When I enter {'Printer jams'}
    Then Next is enabled
    When I press {'Next'}
    And I pick {'Hardware'}
    Then Next is disabled
    When I pick {'High'}
    Then Next is enabled

  Scenario: Back keeps what I entered
    Given I am on the summary for {'Printer jams'}
    When I press {'Back'}
    And I press {'Back'}
    Then I see {'Printer jams'} in the Subject field
    When I press {'Back'}
    Then I see {'Tickets'} text

  Scenario: The list shows my tickets
    Given the API has {'Printer jams'} in {'Triaged'} and {'Cannot sign in'} in {'Assigned'}
    When the app starts
    Then I see {'TKT-0001'} text
    And I see {'Printer jams'} text
    And I see {'Triaged'} text
    And I see {'TKT-0002'} text
    And I see {'Cannot sign in'} text
    And I see {'Assigned'} text

  Scenario: A ticket shows its team and timeline
    Given the API has {'Printer jams'} submitted and triaged at {'2026-11-24T09:00:00Z'}
    When the app starts
    And I open {'Printer jams'}
    Then I see {'Triaged'} as its status
    And I see {'Field support'} text
    And {'Submitted'} appears above {'Triaged'} in the timeline
    And I see {'24 November 2026, 09:00'} in the timeline

  Scenario: Pulling down shows a move staff have made
    Given I am viewing {'Printer jams'} in {'Triaged'}
    When staff move it to {'Assigned'}
    And I pull down
    Then I see {'Assigned'} as its status
    And I see an {'Assigned'} event

  Scenario: A refused ticket shows the API's reason
    Given the API refuses tickets with 422 {'Unprocessable Content'} and {'the subject must be 1 to 200 characters'}
    When the app starts
    And I submit a ticket
    Then I see {'Printer jams'}, {'Hardware'} and {'High'} in the summary
    And I see {'Unprocessable Content: the subject must be 1 to 200 characters'} text

  Scenario: An unreachable API shows an error and a retry button
    Given the API cannot be reached
    When the app starts
    Then I see {'Retry'} text

  Scenario: An assigned ticket shows its assignee
    Given the API has {'Printer jams'} assigned to {'Demo staff'}
    And the app starts
    When I open {'Printer jams'}
    Then I see {'Assigned to Demo staff'} text

  Scenario: A resolved ticket shows its resolution note
    Given the API has {'Printer jams'} resolved with {'Replaced the fuser.'}
    And the app starts
    When I open {'Printer jams'}
    Then I see {'Resolution'} text
    And I see {'Replaced the fuser.'} text

  Scenario: Closing a resolved ticket
    Given the API has {'Printer jams'} resolved
    And the app starts
    When I open {'Printer jams'}
    And I press {'Close'}
    And I confirm the close
    Then I see {'Closed'} as its status
    And I see {'Closed'} in the timeline

  Scenario: Cancelling the close keeps the ticket resolved
    Given the API has {'Printer jams'} resolved
    And the app starts
    When I open {'Printer jams'}
    And I press {'Close'}
    And I cancel the close
    Then I see {'Resolved'} as its status

  Scenario: An open ticket cannot be closed
    Given the API has {'Printer jams'} in {'In progress'}
    And the app starts
    When I open {'Printer jams'}
    Then I see no {'Close'} button
