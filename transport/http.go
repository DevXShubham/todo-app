package transport

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"todo-app/endpoint"
	"todo-app/model"
	"todo-app/repository"
	"todo-app/service"

	"github.com/go-kit/kit/transport"
	httptransport "github.com/go-kit/kit/transport/http"
	"github.com/go-kit/log"
	"github.com/gorilla/mux"
)

type CreateTaskRequest = endpoint.CreateTaskRequest

type CreateTaskResponse struct {
	Task interface{} `json:"task"`
	Err  string      `json:"error,omitempty"`
}

var ErrInvalidRequest = errors.New("invalid request")

func DecodeCreateTaskRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var req CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, fmt.Errorf("%w: failed to decode request body: %v", ErrInvalidRequest, err)
	}
	return req, nil
}

func DecodeGetTaskRequest(_ context.Context, r *http.Request) (interface{}, error) {
	return endpoint.GetTaskRequest{ID: r.PathValue("id")}, nil
}

func DecodeUpdateTaskRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var task model.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		return nil, fmt.Errorf("%w: failed to decode request body: %v", ErrInvalidRequest, err)
	}

	id := r.PathValue("id")
	if task.ID != "" && task.ID != id {
		return nil, fmt.Errorf("%w: URL ID does not match request ID", ErrInvalidRequest)
	}
	task.ID = id
	return task, nil
}

func DecodeListTasksRequest(_ context.Context, _ *http.Request) (interface{}, error) {
	return nil, nil
}

func EncodeResponse(_ context.Context, w http.ResponseWriter, response interface{}) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	return json.NewEncoder(w).Encode(response)
}

func EncodeCreateTaskResponse(_ context.Context, w http.ResponseWriter, response interface{}) error {
	resp := response.(CreateTaskResponse)
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		return fmt.Errorf("failed to encode response: %w", err)
	}
	return nil
}

func EncodeCreatedTaskResponse(_ context.Context, w http.ResponseWriter, response interface{}) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusCreated)
	return json.NewEncoder(w).Encode(response)
}

func EncodeNoContentResponse(_ context.Context, w http.ResponseWriter, _ interface{}) error {
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func EncodeError(_ context.Context, err error, w http.ResponseWriter) {
	status := http.StatusInternalServerError
	if errors.Is(err, ErrInvalidRequest) {
		status = http.StatusBadRequest
	} else if errors.Is(err, repository.ErrTaskNotFound) {
		status = http.StatusNotFound
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

func MakeHttpHandler(svc service.TaskService, logger log.Logger) http.Handler {
	r := mux.NewRouter()
	e := endpoint.MakeServerEndpoints(svc)

	options := []httptransport.ServerOption{
		httptransport.ServerErrorHandler(transport.NewLogErrorHandler(logger)),
		httptransport.ServerErrorEncoder(EncodeError),
	}

	r.Methods("POST").Path("/todos").Handler(httptransport.NewServer(
		e.CreateTaskEndpoint, DecodeCreateTaskRequest, EncodeCreatedTaskResponse, options...,
	))

	r.Methods("GET").Path("/todos").Handler(httptransport.NewServer(
		e.GetManyTasksEndpoint, DecodeListTasksRequest, EncodeResponse, options...,
	))

	r.Methods("GET").Path("/todos/{id}").Handler(httptransport.NewServer(
		e.GetOneTaskEndpoint, DecodeGetTaskRequest, EncodeResponse, options...,
	))

	r.Methods("PATCH").Path("/todos/{id}").Handler(httptransport.NewServer(
		e.UpdateTaskEndpoint, DecodeUpdateTaskRequest, EncodeResponse, options...,
	))

	r.Methods("DELETE").Path("/todos/{id}").Handler(httptransport.NewServer(
		e.DeleteTaskEndpoint, DecodeGetTaskRequest, EncodeNoContentResponse, options...,
	))

	return r
}
