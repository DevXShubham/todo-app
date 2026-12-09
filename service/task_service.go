package service

import (
	"errors"
	"fmt"
	"time"
	"todo-app/model"
	"todo-app/repository"

	"github.com/google/uuid"
)

const (
	StatusCompleted = "completed"
	StatusPending   = "pending"
)

const MaxBulkDeleteIDs = 100

var (
	ErrInvalidStatus        = errors.New("status must be one of: completed, pending")
	ErrInvalidBulkDeleteIDs = fmt.Errorf("ids must contain between 1 and %d IDs", MaxBulkDeleteIDs)
)

type BulkDeleteResult struct {
	DeletedCount int      `json:"deleted_count"`
	DeletedIDs   []string `json:"deleted_ids"`
	NotFoundIDs  []string `json:"not_found_ids"`
}

type TaskService interface {
	CreateTask(title, description, status string) (model.Task, error)
	GetOneTask(id string) (model.Task, error)
	GetManyTasks() ([]model.Task, error)
	UpdateTask(task model.Task) (model.Task, error)
	UpdateTaskStatus(id, status string) (model.Task, error)
	DeleteTask(id string) error
	DeleteTasks(ids []string) (BulkDeleteResult, error)
}

type taskService struct {
	repo repository.TaskRepository
}

func NewTaskService(repo repository.TaskRepository) TaskService {
	return &taskService{
		repo: repo,
	}
}

func (s *taskService) CreateTask(title, description, status string) (model.Task, error) {
	now := time.Now().UTC()
	task := model.Task{
		Title:       title,
		Description: description,
		Status:      status,
		ID:          uuid.NewString(),
		CreatedAt:   now,
		UpdatedAt:   now,
		IsArchived:  false,
	}
	return s.repo.Create(task)
}

func (s *taskService) GetOneTask(id string) (model.Task, error) {
	return s.repo.GetOne(id)
}

func (s *taskService) GetManyTasks() ([]model.Task, error) {
	return s.repo.GetMany()
}

func (s *taskService) UpdateTask(task model.Task) (model.Task, error) {
	existing, err := s.repo.GetOne(task.ID)
	if err != nil {
		return model.Task{}, err
	}
	existing.Title = task.Title
	existing.Description = task.Description
	existing.UpdatedAt = time.Now().UTC()
	return s.repo.Update(existing)
}

func (s *taskService) UpdateTaskStatus(id, status string) (model.Task, error) {
	if status != StatusCompleted && status != StatusPending {
		return model.Task{}, ErrInvalidStatus
	}
	task, err := s.repo.GetOne(id)
	if err != nil {
		return model.Task{}, err
	}
	task.Status = status
	task.UpdatedAt = time.Now().UTC()
	return s.repo.Update(task)
}

func (s *taskService) DeleteTask(id string) error {
	return s.repo.Delete(id)
}

func (s *taskService) DeleteTasks(ids []string) (BulkDeleteResult, error) {
	unique := make([]string, 0, len(ids))
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		unique = append(unique, id)
	}
	if len(unique) == 0 || len(unique) > MaxBulkDeleteIDs {
		return BulkDeleteResult{}, ErrInvalidBulkDeleteIDs
	}

	deleted, notFound, err := s.repo.DeleteMany(unique)
	if err != nil {
		return BulkDeleteResult{}, err
	}
	return BulkDeleteResult{
		DeletedCount: len(deleted),
		DeletedIDs:   deleted,
		NotFoundIDs:  notFound,
	}, nil
}
