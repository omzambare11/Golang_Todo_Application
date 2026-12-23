Feature: Delete a todo
  As a user
  I want to delete a todo
  So that I can remove work I don't need

  Background:
    Given I am logged in as "om@example.com"
    And a todo "Buy milk" exists

  Scenario: My todo
    When I send "DELETE" request to "/todos/{id}"
    Then the response code should be 204
    When I send "GET" request to "/todos/{id}"
    Then the response code should be 404

  Scenario: Todo does not exist
    When I send "DELETE" request to "/todos/999999999"
    Then the response code should be 404

  Scenario: Todo of another user
    Given I am logged in as "other@example.com"
    When I send "DELETE" request to "/todos/{id}"
    Then the response code should be 404

  Scenario: Not logged in
    Given I am not logged in
    When I send "DELETE" request to "/todos/{id}"
    Then the response code should be 401
