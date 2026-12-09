package transport

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"todo-app/api"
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

var ErrInvalidRequest = errors.New("invalid request")

func DecodeCreateTaskRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var req CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, fmt.Errorf("%w: failed to decode request body: %v", ErrInvalidRequest, err)
	}
	return req, nil
}

func DecodeGetTaskRequest(_ context.Context, r *http.Request) (interface{}, error) {
	return endpoint.GetTaskRequest{ID: mux.Vars(r)["id"]}, nil
}

func DecodeUpdateTaskRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var task model.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		return nil, fmt.Errorf("%w: failed to decode request body: %v", ErrInvalidRequest, err)
	}

	id := mux.Vars(r)["id"]
	if task.ID != "" && task.ID != id {
		return nil, fmt.Errorf("%w: URL ID does not match request ID", ErrInvalidRequest)
	}
	task.ID = id
	return task, nil
}

func DecodeUpdateTaskStatusRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var req endpoint.UpdateTaskStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, fmt.Errorf("%w: failed to decode request body: %v", ErrInvalidRequest, err)
	}
	req.ID = mux.Vars(r)["id"]
	return req, nil
}

func DecodeBulkDeleteTasksRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var req endpoint.BulkDeleteTasksRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, fmt.Errorf("%w: failed to decode request body: %v", ErrInvalidRequest, err)
	}
	return req, nil
}

func DecodeListTasksRequest(_ context.Context, _ *http.Request) (interface{}, error) {
	return nil, nil
}

func EncodeResponse(_ context.Context, w http.ResponseWriter, response interface{}) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	return json.NewEncoder(w).Encode(response)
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
	body := api.Error{Code: api.INTERNALERROR, Message: "internal server error"}

	switch {
	case errors.Is(err, ErrInvalidRequest):
		status = http.StatusBadRequest
		body = api.Error{Code: api.INVALIDREQUEST, Message: err.Error()}
	case errors.Is(err, service.ErrInvalidStatus), errors.Is(err, service.ErrInvalidBulkDeleteIDs):
		status = http.StatusBadRequest
		body = api.Error{Code: api.INVALIDREQUEST, Message: err.Error()}
	case errors.Is(err, repository.ErrTaskNotFound):
		status = http.StatusNotFound
		body = api.Error{Code: api.TODONOTFOUND, Message: "TODO with the specified ID was not found"}
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	json.NewEncoder(w).Encode(body)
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

	r.Methods("POST").Path("/todos/bulk-delete").Handler(httptransport.NewServer(
		e.BulkDeleteTasksEndpoint, DecodeBulkDeleteTasksRequest, EncodeResponse, options...,
	))

	r.Methods("GET").Path("/todos").Handler(httptransport.NewServer(
		e.GetManyTasksEndpoint, DecodeListTasksRequest, EncodeResponse, options...,
	))

	r.Methods("GET").Path("/todos/archived").Handler(httptransport.NewServer(
		e.GetArchivedTasksEndpoint, DecodeListTasksRequest, EncodeResponse, options...,
	))

	r.Methods("GET").Path("/todos/{id}").Handler(httptransport.NewServer(
		e.GetOneTaskEndpoint, DecodeGetTaskRequest, EncodeResponse, options...,
	))

	r.Methods("PATCH").Path("/todos/{id}").Handler(httptransport.NewServer(
		e.UpdateTaskEndpoint, DecodeUpdateTaskRequest, EncodeResponse, options...,
	))

	r.Methods("PATCH").Path("/todos/{id}/status").Handler(httptransport.NewServer(
		e.UpdateTaskStatusEndpoint, DecodeUpdateTaskStatusRequest, EncodeResponse, options...,
	))

	r.Methods("PATCH").Path("/todos/{id}/archive").Handler(httptransport.NewServer(
		e.ArchiveTaskEndpoint, DecodeGetTaskRequest, EncodeResponse, options...,
	))

	r.Methods("PATCH").Path("/todos/{id}/restore").Handler(httptransport.NewServer(
		e.RestoreTaskEndpoint, DecodeGetTaskRequest, EncodeResponse, options...,
	))

	r.Methods("DELETE").Path("/todos/{id}").Handler(httptransport.NewServer(
		e.DeleteTaskEndpoint, DecodeGetTaskRequest, EncodeNoContentResponse, options...,
	))

	return r
}
