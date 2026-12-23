Feature: Login
  As a user
  I want to log in
  So that I can use the app

  Background:
    Given a user "om@example.com" with password "password123" exists

  Scenario: Right password
    When I login with email "om@example.com" and password "password123"
    Then the response code should be 200
    And the response should contain "token"

  Scenario: Wrong password
    When I login with email "om@example.com" and password "wrong-password"
    Then the response code should be 401
    And the response should contain "wrong email or password"

  Scenario: Unknown email
    When I login with email "nobody@example.com" and password "password123"
    Then the response code should be 401
    And the response should contain "wrong email or password"
