package main

import (
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"testing"
)

// get sends a GET request for target to the application and returns the
// response status code and body. No real server or network is involved.
func get(t *testing.T, target string) (int, string) {
	t.Helper()
	recorder := httptest.NewRecorder()
	routes().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, target, nil))
	return recorder.Code, recorder.Body.String()
}

func expectBody(t *testing.T, target, want string) {
	t.Helper()
	status, body := get(t, target)
	if status != http.StatusOK {
		t.Errorf("GET %s: status should be 200, was %d", target, status)
	}
	if body != want {
		t.Errorf("GET %s: body should be %q, was %q", target, want, body)
	}
}

func expectNotFound(t *testing.T, target string) {
	t.Helper()
	if status, _ := get(t, target); status != http.StatusNotFound {
		t.Errorf("GET %s: status should be 404, was %d", target, status)
	}
}

func TestParamsListsAllParametersSortedByName(t *testing.T) {
	expectBody(t, "/params?ccc=3&aaa=1&ddd=4&bbb=2", "aaa=1\nbbb=2\nccc=3\nddd=4\n")
	expectBody(t, "/params?y=bbb&x=aaa", "x=aaa\ny=bbb\n")
}

func TestRepeatedParameterShowsItsFirstValue(t *testing.T) {
	expectBody(t, "/params?tag=go&tag=web", "tag=go\n")
	expectBody(t, "/params?b=2&a=1&b=3", "a=1\nb=2\n")
}

func TestParamsWithoutParametersIsEmpty(t *testing.T) {
	expectBody(t, "/params", "")
}

func TestOtherPathsAreNotFound(t *testing.T) {
	expectNotFound(t, "/"+rand.Text())
}
