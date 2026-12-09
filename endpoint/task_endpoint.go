package endpoint

import (
	"context"
	"todo-app/model"
	"todo-app/service"

	"github.com/go-kit/kit/endpoint"
)

type CreateTaskRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

type GetTaskRequest struct {
	ID string `json:"id"`
}

type UpdateTaskStatusRequest struct {
	ID     string `json:"-"`
	Status string `json:"status"`
}

type BulkDeleteTasksRequest struct {
	IDs []string `json:"ids"`
}

func MakeCreateTaskEndpoint(svc service.TaskService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(CreateTaskRequest)

		task, err := svc.CreateTask(req.Title, req.Description, req.Status)
		if err != nil {
			return nil, err
		}
		return task, nil
	}
}

func MakeGetOneTaskEndpoint(svc service.TaskService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(GetTaskRequest)
		task, err := svc.GetOneTask(req.ID)
		if err != nil {
			return nil, err
		}
		return task, nil
	}
}

func MakeGetManyTasksEndpoint(svc service.TaskService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		tasks, err := svc.GetManyTasks()
		if err != nil {
			return nil, err
		}
		return tasks, nil
	}
}

func MakeUpdateTaskEndpoint(svc service.TaskService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(model.Task)
		task, err := svc.UpdateTask(req)
		if err != nil {
			return nil, err
		}
		return task, nil
	}
}

func MakeUpdateTaskStatusEndpoint(svc service.TaskService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(UpdateTaskStatusRequest)
		task, err := svc.UpdateTaskStatus(req.ID, req.Status)
		if err != nil {
			return nil, err
		}
		return task, nil
	}
}

func MakeDeleteTaskEndpoint(svc service.TaskService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(GetTaskRequest)
		err := svc.DeleteTask(req.ID)
		if err != nil {
			return nil, err
		}
		return nil, nil
	}
}

func MakeBulkDeleteTasksEndpoint(svc service.TaskService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(BulkDeleteTasksRequest)
		result, err := svc.DeleteTasks(req.IDs)
		if err != nil {
			return nil, err
		}
		return result, nil
	}
}

type Endpoints struct {
	CreateTaskEndpoint   endpoint.Endpoint
	GetOneTaskEndpoint   endpoint.Endpoint
	GetManyTasksEndpoint endpoint.Endpoint
	UpdateTaskEndpoint       endpoint.Endpoint
	UpdateTaskStatusEndpoint endpoint.Endpoint
	DeleteTaskEndpoint       endpoint.Endpoint
	BulkDeleteTasksEndpoint  endpoint.Endpoint
}

func MakeServerEndpoints(s service.TaskService) Endpoints {
	return Endpoints{
		CreateTaskEndpoint:   MakeCreateTaskEndpoint(s),
		GetOneTaskEndpoint:   MakeGetOneTaskEndpoint(s),
		GetManyTasksEndpoint: MakeGetManyTasksEndpoint(s),
		UpdateTaskEndpoint:       MakeUpdateTaskEndpoint(s),
		UpdateTaskStatusEndpoint: MakeUpdateTaskStatusEndpoint(s),
		DeleteTaskEndpoint:       MakeDeleteTaskEndpoint(s),
		BulkDeleteTasksEndpoint:  MakeBulkDeleteTasksEndpoint(s),
	}
}
