Feature: Todos
  Scenario: Create a todo
    Given the todo API is running
    When I create a todo with title "Learn Gherkin"
    Then the response status should be 201
    And the response title should be "Learn Gherkin"
