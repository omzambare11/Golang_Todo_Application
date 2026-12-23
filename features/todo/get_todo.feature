Feature: See one todo
  As a user
  I want to open one todo
  So that I can check its details

  Background:
    Given I am logged in as "om@example.com"
    And a todo "Buy milk" exists

  Scenario: My todo
    When I send "GET" request to "/todos/{id}"
    Then the response code should be 200
    And the response field "title" should be "Buy milk"

  Scenario: Todo does not exist
    When I send "GET" request to "/todos/999999999"
    Then the response code should be 404

  Scenario: Id is not a number
    When I send "GET" request to "/todos/abc"
    Then the response code should be 400

  Scenario: Todo of another user
    Given I am logged in as "other@example.com"
    When I send "GET" request to "/todos/{id}"
    Then the response code should be 404

  Scenario: Not logged in
    Given I am not logged in
    When I send "GET" request to "/todos/{id}"
    Then the response code should be 401
