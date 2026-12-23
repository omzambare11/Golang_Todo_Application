Feature: See all my todos
  As a user
  I want to see all my todos
  So that I know what is pending

  Scenario: No todos
    Given I am logged in as "om@example.com"
    When I send "GET" request to "/todos"
    Then the response code should be 200
    And the response should have 0 todos

  Scenario: The list is correct after every change
    Given I am logged in as "om@example.com"
    And a todo "Buy milk" exists
    When I send "GET" request to "/todos"
    Then the response should have 1 todos
    Given a todo "Pay bill" exists
    When I send "GET" request to "/todos"
    Then the response code should be 200
    And the response should have 2 todos
    And todo 1 in the list should be "Buy milk"
    And todo 2 in the list should be "Pay bill"
    When I send "DELETE" request to "/todos/{id}"
    And I send "GET" request to "/todos"
    Then the response should have 1 todos

  Scenario: Other users cannot see my todos
    Given I am logged in as "om@example.com"
    And a todo "My secret" exists
    And I am logged in as "other@example.com"
    When I send "GET" request to "/todos"
    Then the response should have 0 todos

  Scenario: Not logged in
    When I send "GET" request to "/todos"
    Then the response code should be 401
