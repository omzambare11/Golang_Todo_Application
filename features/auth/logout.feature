Feature: Logout
  As a logged-in user
  I want to log out
  So that nobody can use my token again

  Scenario: Token stops working in both services
    Given I am logged in as "om@example.com"
    When I send "POST" request to "/auth/logout"
    Then the response code should be 204
    When I send "GET" request to "/auth/me"
    Then the response code should be 401
    When I send "GET" request to "/todos"
    Then the response code should be 401

  Scenario: No token
    When I send "POST" request to "/auth/logout"
    Then the response code should be 401
