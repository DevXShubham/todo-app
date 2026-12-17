Feature: Todos

  Background:
    Given the todo API is running

  Scenario: Create a todo
    When I create a todo with title "Learn Gherkin"
    Then the response status should be 201
    And the response title should be "Learn Gherkin"

  Scenario: List todos
    Given a todo exists with title "Buy groceries"
    When I list todos
    Then the response status should be 200
    And the response should contain a todo titled "Buy groceries"

  Scenario: Get a todo
    Given a todo exists with title "Read a book"
    When I fetch that todo
    Then the response status should be 200
    And the response title should be "Read a book"

  Scenario: Update a todo
    Given a todo exists with title "Draft a note"
    When I change its title to "Review the note"
    Then the response status should be 200
    And the response title should be "Review the note"

  Scenario: Delete a todo
    Given a todo exists with title "Remove this task"
    When I delete that todo
    Then the response status should be 204
    When I fetch that todo
    Then the response status should be 404
