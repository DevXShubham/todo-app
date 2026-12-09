# TODO Application — User Stories

## Current implementation

The current service stores tasks in memory; they are lost when the process
restarts. A task contains an ID, title, description, and status. IDs are
generated as UUID strings. The service does not validate field values, and
omitted string fields are treated as empty strings. The task list is not
sorted or paginated. Deleting a missing ID returns a not-found error.

US-01 through US-05 describe current service behavior. US-06 through US-12
describe planned behavior that is not implemented yet.

## US-01: Create a TODO

As a user, I want to create a TODO task so that I can keep track of work.

### Acceptance criteria

1. A user can create a task with a title, description, and status.
2. The system assigns the task a unique UUID string ID.
3. The created task is returned.
4. Empty and omitted string fields are accepted; the service does not validate
   task values.

## US-02: Retrieve all TODO tasks

As a user, I want to view all TODO tasks so that I can see the tasks currently
stored by the application.

### Acceptance criteria

1. A user can retrieve all stored tasks.
2. Each task includes its ID, title, description, and status.
3. If there are no tasks, the result is an empty list.
4. The current result is not paginated or sorted; its order is unspecified.
5. Pagination and sorting may be added as planned enhancements.

## US-03: Retrieve a TODO task by ID

As a user, I want to retrieve a task by its ID so that I can see its details.

### Acceptance criteria

1. A user can retrieve a task by its ID.
2. The system returns the task's ID, title, description, and status.
3. If the ID is not present, the service returns an error.
4. IDs are not separately validated; an unrecognized ID produces the same
   not-found error.

## US-04: Update a TODO task

As a user, I want to update a task so that I can change its title or
description.

### Acceptance criteria

1. A user can update an existing task by submitting its ID and task fields.
2. The ID must identify an existing task and remains unchanged.
3. Submitted title and description replace the stored values. Omitted string
   fields are treated as empty strings. Status, archive state, and creation
   time are left unchanged; status is changed through US-06.
4. If the ID is not present, the service returns an error.
5. The service does not validate field values.

## US-05: Delete a TODO task

As a user, I want to delete a task so that it is removed from the current list.

### Acceptance criteria

1. A user can request deletion by task ID.
2. A deleted task no longer appears in the task list.
3. If the ID does not exist, the service returns a not-found error.

## US-06: Mark a TODO as completed or pending

As a user, I want to mark a TODO as completed or pending so that I can track
my progress.

### Planned acceptance criteria

1. A user can mark a TODO as completed or pending.
2. The updated task and status are returned.
3. A missing task is reported to the user.
4. Status values other than `completed` and `pending` are rejected.

The current service has a free-form string status and no dedicated status
operation.

## US-07: Delete multiple TODOs

As a user, I want to delete several TODO tasks in one operation so that I can
clean up my task list without deleting tasks one at a time.

### Planned acceptance criteria

1. A user can delete multiple TODOs in one operation by submitting a list of
   task IDs.
2. The list must contain between 1 and 100 IDs; an empty or oversized list is
   rejected.
3. Duplicate IDs are treated as a single ID.
4. Every listed task that exists is deleted and no longer appears in the task
   list; tasks not in the list remain.
5. IDs that do not exist do not fail the operation; they are reported back to
   the user as not found.
6. The system reports the number of deleted tasks, the deleted IDs, and the
   IDs that were not found.
7. Audit history is retained for each deleted task, as in US-05.

## US-08: Sort TODO tasks

As a user, I want to sort tasks so that I can organize and find them easily.

### Planned acceptance criteria

1. A user can sort tasks by status or creation date.
2. A user can choose ascending or descending order.
3. Sorting is applied before pagination.
4. Unsupported sort fields or directions are rejected.
5. Equal sort values use a deterministic tie-breaker.

## US-09: Archive a TODO task

As a user, I want to archive a task so that it is removed from the active list
without being permanently deleted.

### Planned acceptance criteria

1. A user can archive an existing task.
2. Archived tasks are excluded from the active list and remain available in
   the archive.
3. The system reports the updated task.
4. A missing task is reported to the user.

## US-10: View archived TODO tasks

As a user, I want to view archived TODO tasks so that I can access tasks I have
previously archived.

### Planned acceptance criteria

1. A user can retrieve archived tasks.
2. Archived tasks include their task details.
3. If there are no archived tasks, the result is an empty list.
4. The result supports pagination and sorting.

## US-11: Restore an archived TODO task

As a user, I want to restore an archived task so that I can return it to my
active task list.

### Planned acceptance criteria

1. A user can restore an archived task.
2. A restored task appears in the active list.
3. The system returns the restored task.
4. A missing task is reported to the user.

## US-12: View TODO audit history

As a user, I want to view the history of changes to a TODO task so that I can
understand what actions have been performed on it.

### Planned acceptance criteria

1. A user can retrieve a task's audit history.
2. History records the action, the actor, and when the action occurred.
3. History is returned newest first and remains available after task deletion.
4. If there is no history, the result is an empty list.

The planned API uses `X-User-Id` to identify the actor for audit records. This
header identifies a claimed actor; it does not authenticate that user.
