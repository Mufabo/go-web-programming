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

// Go tests cannot run JavaScript; the tests below read the script as text
// and check that the parts the exercise asks for are in place. Quote style
// and spacing do not matter. Try it in the browser, too.

// q matches the quote around a JavaScript string: ", ' or `.
const q = "[\"'`]"

var comments = regexp.MustCompile(`(?s:/\*.*?\*/)|(?m:(^|\s)//.*$)`)

// script returns tasks.js without its comments.
func script() string {
	body := send(newApplication().routes(), http.MethodGet, "/static/tasks.js", "").Body.String()
	return comments.ReplaceAllString(body, "$1")
}

// check reports the hint of every pattern that the script does not match.
func check(t *testing.T, script string, hints map[string]string) {
	t.Helper()
	for pattern, hint := range hints {
		if !regexp.MustCompile(pattern).MatchString(script) {
			t.Errorf("tasks.js should %s", hint)
		}
	}
}

func TestScriptListsTasks(t *testing.T) {
	script := script()
	check(t, script, map[string]string{
		`fetch\(\s*` + q + `/tasks` + q:                    `fetch the list with fetch("/tasks")`,
		`\.json\(\s*\)`:                                    `read the tasks from the response with response.json()`,
		q + `#?tasks` + q:                                  `find the list, for example with document.getElementById("tasks")`,
		`createElement\(\s*` + q + `li` + q + `\s*\)`:      `create a list item for each task with document.createElement("li")`,
		`\.textContent\s*=[^=]`:                            `set the textContent of each list item`,
		`\.(append|appendChild|prepend|insertBefore)\s*\(`: `add each list item to the list, for example with append`,
	})
	if regexp.MustCompile(`innerHTML|outerHTML|insertAdjacentHTML|document\.write`).MatchString(script) {
		t.Error("do not write data from the server into the page as HTML: a task name could contain HTML. Use textContent")
	}
}

func TestScriptAddsTasks(t *testing.T) {
	check(t, script(), map[string]string{
		q + `#?task-form` + q:                      `find the form, for example with document.getElementById("task-form")`,
		`addEventListener\(\s*` + q + `submit` + q: `listen for the submit event of the form with addEventListener("submit", ...)`,
		`preventDefault\(\s*\)`:                    `stop the normal submission with event.preventDefault()`,
		q + `#?task-name` + q:                      `find the text field, for example with document.getElementById("task-name")`,
		`\.value\b`:                                `read the name of the task from the value of the text field`,
		`(?i)method\s*:\s*` + q + `post` + q:       `send the task with method: "POST"`,
		`(?i)` + q + `content-type` + q + `\s*[:,]\s*` + q + `application/json`: `send the header "Content-Type": "application/json"`,
		`JSON\.stringify\(`: `make the body with JSON.stringify`,
	})
}
