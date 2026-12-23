Feature: Update a todo
  As a user
  I want to change a todo or mark it done
  So that my list stays correct

  Background:
    Given I am logged in as "om@example.com"
    And a todo "Buy milk" exists

  Scenario: Mark as completed
    When I send "PATCH" request to "/todos/{id}" with body:
      """
      {"completed": true}
      """
    Then the response code should be 200
    And the response field "completed" should be "true"
    And the response field "title" should be "Buy milk"

  Scenario: Change title, description and due date
    When I send "PATCH" request to "/todos/{id}" with body:
      """
      {"title": "Buy bread", "description": "Brown", "dueDate": "2091-01-01T09:30:00Z"}
      """
    Then the response code should be 200
    When I send "GET" request to "/todos/{id}"
    Then the response field "title" should be "Buy bread"
    And the response field "description" should be "Brown"
    And the response field "dueDate" should be "2091-01-01T09:30:00Z"

  Scenario Outline: Wrong data
    When I send "PATCH" request to "/todos/{id}" with body:
      """
      <body>
      """
    Then the response code should be 400

    Examples:
      | body                                |
      | {"title": "   "}                    |
      | {"dueDate": "2020-01-01T09:30:00Z"} |
      | not a json                          |

  Scenario: Todo does not exist
    When I send "PATCH" request to "/todos/999999999" with body:
      """
      {"completed": true}
      """
    Then the response code should be 404

  Scenario: Todo of another user
    Given I am logged in as "other@example.com"
    When I send "PATCH" request to "/todos/{id}" with body:
      """
      {"completed": true}
      """
    Then the response code should be 404

  Scenario: Not logged in
    Given I am not logged in
    When I send "PATCH" request to "/todos/{id}" with body:
      """
      {"completed": true}
      """
    Then the response code should be 401
