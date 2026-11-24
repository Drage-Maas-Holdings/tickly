Feature: Items

  Scenario: The list shows the items the API returns
    Given the API has the items {'milk'} and {'bread'}
    When the app starts
    Then I see {'milk'} text
    And I see {'bread'} text

  Scenario: Adding an item shows it in the list
    Given the API has no items
    When the app starts
    And I add the item {'eggs'}
    Then I see {'eggs'} text

  Scenario: An unreachable API shows an error and a retry button
    Given the API cannot be reached
    When the app starts
    Then I see {'Retry'} text
