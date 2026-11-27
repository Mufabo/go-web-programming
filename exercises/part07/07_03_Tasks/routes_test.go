package main

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func send(handler http.Handler, method, target, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, target, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

// The API is ready; this test only makes sure it stays that way.
func TestAPI(t *testing.T) {
	handler := newApplication().routes()
	if response := send(handler, http.MethodPost, "/tasks", `{"name": "Write tests"}`); response.Code != http.StatusCreated {
		t.Fatalf("POST /tasks should answer 201, was %d", response.Code)
	}
	if body := send(handler, http.MethodGet, "/tasks", "").Body.String(); !strings.Contains(body, `"name":"Write tests"`) {
		t.Errorf("GET /tasks should list the new task, got %s", body)
	}
}

// Go tests cannot run JavaScript; these check that the script is written as
// the exercise asks. Try it in the browser, too.
func TestScriptListsTasks(t *testing.T) {
	script := send(newApplication().routes(), http.MethodGet, "/static/tasks.js", "").Body.String()
	if !regexp.MustCompile(`fetch\(\s*"/tasks"\s*\)`).MatchString(script) {
		t.Error(`tasks.js should fetch the list with fetch("/tasks")`)
	}
	if !strings.Contains(script, `createElement("li")`) || !strings.Contains(script, ".textContent") {
		t.Error(`tasks.js should add a list item for each task with document.createElement("li") and set its textContent`)
	}
	if strings.Contains(script, "innerHTML") {
		t.Error("do not use innerHTML for data from the server: a task name could contain HTML. Use textContent")
	}
}

func TestScriptAddsTasks(t *testing.T) {
	script := send(newApplication().routes(), http.MethodGet, "/static/tasks.js", "").Body.String()
	for _, want := range []string{
		`getElementById("task-form").addEventListener("submit"`,
		"preventDefault()",
		`method: "POST"`,
		`"Content-Type": "application/json"`,
		"JSON.stringify(",
	} {
		if !strings.Contains(script, want) {
			t.Errorf("tasks.js should contain %s", want)
		}
	}
}
