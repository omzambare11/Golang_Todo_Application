Feature: See my account
  As a logged-in user
  I want to see my account
  So that I know who is logged in

  Scenario: Valid token
    Given I am logged in as "om@example.com"
    When I send "GET" request to "/auth/me"
    Then the response code should be 200
    And the response field "email" should be "om@example.com"

  Scenario: No token
    When I send "GET" request to "/auth/me"
    Then the response code should be 401

  Scenario: Wrong token
    Given I use the token "wrong.token.value"
    When I send "GET" request to "/auth/me"
    Then the response code should be 401
