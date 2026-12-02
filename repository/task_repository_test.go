package repository

import (
	"errors"
	"testing"
	"todo-app/model"
)

func TestDeleteMissingTaskReturnsNotFound(t *testing.T) {
	repo := NewTaskRepository()

	err := repo.Delete("missing")
	if !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("Delete() error = %v, want %v", err, ErrTaskNotFound)
	}
}

func TestDeleteExistingTaskRemovesIt(t *testing.T) {
	repo := NewTaskRepository()
	task := model.Task{ID: "task-id"}
	if _, err := repo.Create(task); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if err := repo.Delete(task.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if _, err := repo.GetOne(task.ID); !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("GetOne() error after Delete() = %v, want %v", err, ErrTaskNotFound)
	}
}
