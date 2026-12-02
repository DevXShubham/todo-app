package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"todo-app/model"
	"todo-app/repository"
	"todo-app/service"
	"todo-app/transport"

	"github.com/cucumber/godog"
	"github.com/go-kit/log"
)

type todoScenario struct {
	handler  http.Handler
	response *httptest.ResponseRecorder
}

func TestGherkinFeatures(t *testing.T) {
	suite := godog.TestSuite{
		ScenarioInitializer: initializeTodoScenario,
		Options: &godog.Options{
			Format: "pretty",
			Paths:  []string{"../features"},
		},
	}

	if status := suite.Run(); status != 0 {
		t.Fatal("Gherkin feature failed")
	}
}

func initializeTodoScenario(sc *godog.ScenarioContext) {
	state := &todoScenario{}

	sc.Given(`^the todo API is running$`, func() {
		svc := service.NewTaskService(repository.NewTaskRepository())
		state.handler = transport.MakeHttpHandler(svc, log.NewNopLogger())
	})

	sc.When(`^I create a todo with title "([^"]+)"$`, func(title string) error {
		body, err := json.Marshal(map[string]string{"title": title})
		if err != nil {
			return fmt.Errorf("encode todo request: %w", err)
		}

		request := httptest.NewRequest(http.MethodPost, "/todos", bytes.NewReader(body))
		state.response = httptest.NewRecorder()
		state.handler.ServeHTTP(state.response, request)
		return nil
	})

	sc.Then(`^the response status should be (\d+)$`, func(expected int) error {
		if state.response.Code != expected {
			return fmt.Errorf("expected status %d, got %d", expected, state.response.Code)
		}
		return nil
	})

	sc.Then(`^the response title should be "([^"]+)"$`, func(expected string) error {
		var task model.Task
		if err := json.NewDecoder(state.response.Body).Decode(&task); err != nil {
			return fmt.Errorf("decode todo response: %w", err)
		}
		if task.Title != expected {
			return fmt.Errorf("expected title %q, got %q", expected, task.Title)
		}
		return nil
	})
}
