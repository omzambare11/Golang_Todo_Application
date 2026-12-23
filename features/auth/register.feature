Feature: Register
  As a new user
  I want to create an account
  So that I can save my own todos

  Scenario: Register with a valid email and password
    When I register with email "new@example.com" and password "password123"
    Then the response code should be 201
    And the response field "email" should be "new@example.com"
    And the response should not contain "password"

  Scenario: Email is already used
    Given a user "old@example.com" with password "password123" exists
    When I register with email "old@example.com" and password "password123"
    Then the response code should be 409

  Scenario Outline: Register with wrong data
    When I send "POST" request to "/auth/register" with body:
      """
      <body>
      """
    Then the response code should be 400

    Examples:
      | body                                                |
      | {"email": "", "password": "password123"}            |
      | {"email": "not-an-email", "password": "password123"} |
      | {"email": "a@example.com", "password": "short"}     |
      | {"email": "a@example.com"}                          |
      | not a json                                          |

  Scenario: Password is too long
    When I register with a password of 73 characters
    Then the response code should be 400
