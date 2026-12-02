package repository

import (
	"errors"
	"sync"
	"todo-app/model"
)

var ErrTaskNotFound = errors.New("task not found")

type TaskRepository interface {
	Create(task model.Task) (model.Task, error)
	GetOne(id string) (model.Task, error)
	GetMany() ([]model.Task, error)
	Update(task model.Task) (model.Task, error)
	Delete(id string) error
}

type taskRepository struct {
	mtx   sync.RWMutex
	tasks map[string]model.Task
}

func NewTaskRepository() *taskRepository {
	return &taskRepository{
		tasks: make(map[string]model.Task),
	}
}

func (r *taskRepository) Create(task model.Task) (model.Task, error) {
	r.mtx.Lock()
	defer r.mtx.Unlock()

	r.tasks[task.ID] = task
	return task, nil
}

func (r *taskRepository) GetOne(id string) (model.Task, error) {
	r.mtx.RLock()
	defer r.mtx.RUnlock()

	task, exists := r.tasks[id]
	if !exists {
		return model.Task{}, ErrTaskNotFound
	}
	return task, nil
}

func (r *taskRepository) GetMany() ([]model.Task, error) {
	r.mtx.RLock()
	defer r.mtx.RUnlock()

	tasks := make([]model.Task, 0, len(r.tasks))
	for _, task := range r.tasks {
		tasks = append(tasks, task)
	}
	return tasks, nil
}

func (r *taskRepository) Update(task model.Task) (model.Task, error) {
	r.mtx.Lock()
	defer r.mtx.Unlock()

	_, exists := r.tasks[task.ID]
	if !exists {
		return model.Task{}, ErrTaskNotFound
	}
	r.tasks[task.ID] = task
	return task, nil
}

func (r *taskRepository) Delete(id string) error {
	r.mtx.Lock()
	defer r.mtx.Unlock()

	if _, exists := r.tasks[id]; !exists {
		return ErrTaskNotFound
	}
	delete(r.tasks, id)
	return nil
}
