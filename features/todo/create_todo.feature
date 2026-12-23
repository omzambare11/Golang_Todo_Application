Feature: Create a todo
  As a user
  I want to create a todo
  So that I can remember my work

  Scenario: Title only
    Given I am logged in as "om@example.com"
    When I send "POST" request to "/todos" with body:
      """
      {"title": "Buy milk"}
      """
    Then the response code should be 201
    And the response field "title" should be "Buy milk"
    And the response field "completed" should be "false"

  Scenario: All fields
    Given I am logged in as "om@example.com"
    When I send "POST" request to "/todos" with body:
      """
      {"title": "Pay bill", "description": "Electricity", "dueDate": "2090-12-05T10:00:00Z"}
      """
    Then the response code should be 201
    And the response field "description" should be "Electricity"
    And the response field "dueDate" should be "2090-12-05T10:00:00Z"

  Scenario Outline: Wrong data
    Given I am logged in as "om@example.com"
    When I send "POST" request to "/todos" with body:
      """
      <body>
      """
    Then the response code should be 400

    Examples:
      | body                                                   |
      | {"title": ""}                                          |
      | {"title": "   "}                                       |
      | {"description": "no title"}                            |
      | {"title": "Buy milk", "dueDate": "2020-01-01T10:00:00Z"} |
      | {"title": "Buy milk", "dueDate": "05-12-2090"}         |
      | not a json                                             |

  Scenario: Title is too long
    Given I am logged in as "om@example.com"
    When I create a todo with a title of 101 characters
    Then the response code should be 400

  Scenario: Not logged in
    When I send "POST" request to "/todos" with body:
      """
      {"title": "Buy milk"}
      """
    Then the response code should be 401
