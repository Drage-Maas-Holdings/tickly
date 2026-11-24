Feature: Tickets

  Scenario: Submitting a ticket shows its reference
    Given the API has no tickets
    When the app starts
    And I submit {'Printer jams'} in {'Hardware'} with priority {'High'}
    Then I see {'TKT-0001'} text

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
    Then I see {'Unprocessable Content: the subject must be 1 to 200 characters'} text

  Scenario: An unreachable API shows an error and a retry button
    Given the API cannot be reached
    When the app starts
    Then I see {'Retry'} text
