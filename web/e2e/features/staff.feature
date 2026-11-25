Feature: The staff web screen

  Scenario: The list shows every ticket
    Given the tickets "Printer jams" (Hardware, High) and "Cannot sign in" (Access, Low)
    When I open the screen
    Then I see TKT-0002 above TKT-0001 with their subjects, statuses, teams and priorities

  Scenario: Filters narrow the list
    Given the tickets "Printer jams" (Hardware, High) and "Cannot sign in" (Access, Low)
    When I open the screen
    And I pick team Field support and priority High
    Then I see "Printer jams" and not "Cannot sign in"

  Scenario: My tickets
    Given the tickets "Printer jams" (Hardware, High) and "Cannot sign in" (Access, Low)
    And "Cannot sign in" is assigned to Demo staff
    When I open the screen
    And I turn on My tickets
    Then I see only "Cannot sign in"

  Scenario: A filter applies as soon as it changes
    Given the tickets "Printer jams" (Hardware, High) and "Cannot sign in" (Access, Low)
    When I open the screen
    And I pick team Field support
    Then I see only "Printer jams"
    And the toolbar reads "1 ticket"
    And the address has team=Field+support
    And Clear filters shows
    And no Apply button shows

  Scenario: A reload keeps the filters
    Given the tickets "Printer jams" (Hardware, High) and "Cannot sign in" (Access, Low)
    And I picked team Field support
    When I reload
    Then the filter still shows Field support and only "Printer jams" shows

  Scenario: A row opens its ticket
    Given a ticket "Printer jams" (Hardware, High) described as "The printer on the second floor jams every morning"
    When I open the screen
    And I click the Team cell of the "Printer jams" row
    Then I see its description and its Submitted and Triaged events

  Scenario: Keyboard focus highlights the row
    Given a ticket "Printer jams" (Hardware, High) described as "The printer on the second floor jams every morning"
    When I open the screen
    And I focus the first row's link
    Then the first row's background is the raised surface

  Scenario: A narrow window stacks the rows
    Given a ticket "Printer jams" (Hardware, High) described as "The printer on the second floor jams every morning"
    When I open the screen at 600 pixels wide
    Then the row's subject sits above its status pill and reference, and the table header is hidden

  Scenario: Search opens a ticket
    Given a ticket "Printer jams" (Hardware, High) described as "The printer on the second floor jams every morning"
    When I open the screen
    And I search for "TKT-0001"
    Then I see the "Printer jams" ticket page
    And no "Find" button shows

  Scenario: Slash focuses the search
    Given the list is open
    When I use the slash shortcut
    Then the search field has focus

  Scenario: The board
    Given "Printer jams" (Hardware) triaged, "Cannot sign in" (Access) assigned and "Old laptop" (Hardware) closed
    When I switch to Board and pick team Field support
    Then "Printer jams" is in the Triaged column and the other two do not show
    And each column's bottom is within 2 px of the window's bottom
    When I reload
    Then the board and the filter are still there
    When I click "Printer jams"
    Then its ticket page opens

  Scenario: The poll keeps my place
    Given 15 triaged tickets and the board open
    When I scroll the Triaged column down 300 px and focus a card link
    And 12 seconds pass
    Then the column's scrollTop is still 300 and the same link has focus
    When I focus the Team filter
    And 12 seconds pass
    Then no "/rows" request was sent

  Scenario: Clear filters keeps the board
    Given the tickets "Printer jams" (Hardware, High) and "Cannot sign in" (Access, Low)
    When I open the screen
    And I switch to Board
    And I pick team Field support
    When I clear the filters
    Then the Team filter reads All teams
    And the board still shows
    And Clear filters is gone

  Scenario: The board hides the status filter in place
    Given the tickets "Printer jams" (Hardware, High) and "Cannot sign in" (Access, Low)
    When I open the screen
    And I pick team Field support and status Triaged
    And I switch to Board
    Then the Status filter is hidden
    And the Team filter reads Field support
    And the Team filter has not moved

  Scenario: Working a ticket to Closed
    Given a ticket "Printer jams" (Hardware, High) described as "The printer on the second floor jams every morning"
    When I open its ticket page
    And I press Assign to me
    Then the ticket page shows Assigned
    When I press Start work
    Then the ticket page shows In progress
    When I type "Replaced the fuser." and press Resolve
    Then the ticket page shows Resolved
    When I press Close
    Then the ticket page shows Closed
    And the requester's timeline lists Assigned, In progress, Resolved and Closed

  Scenario: A new ticket appears with a badge
    Given the list is open with team Field support
    When a requester submits "Printer jams" in Hardware through the API
    Then within 12 seconds "Printer jams" is in the list and the badge reads "1 new"

  Scenario: Pressing the badge clears it
    Given the badge reads "1 new" with team Field support picked
    When I click the badge
    Then no filter is picked and no badge shows

  Scenario: The API goes away and comes back
    Given the list is open
    When the API process stops
    Then within 12 seconds the banner shows and the rows stay
    When it starts again on the same port and file
    Then within 12 seconds the banner is gone

  Scenario: A stale page shows the API's reason
    Given a ticket "Printer jams" (Hardware, High) described as "The printer on the second floor jams every morning"
    And its ticket page is open
    When the ticket is assigned through the API
    And I press Assign to me
    Then I see the API's reason and the status Assigned

  Scenario: A missing ticket's message stays
    When I open the screen
    And I search for "TKT-0099"
    Then "No ticket TKT-0099" shows in the toolbar's search form, and 12 seconds later it still shows
