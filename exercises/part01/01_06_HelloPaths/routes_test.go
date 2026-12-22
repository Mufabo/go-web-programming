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

func TestHello(t *testing.T) {
	expectBody(t, "/hello", "Hello")
}

func TestPaths(t *testing.T) {
	expectBody(t, "/paths", "Paths")
}

func TestRoot(t *testing.T) {
	expectBody(t, "/", "Root")
}

// Only the root path itself says Root: a pattern that ends in a slash would
// also match every path below it.
func TestOtherPathsAreNotFound(t *testing.T) {
	expectNotFound(t, "/"+rand.Text())
	expectNotFound(t, "/hello/"+rand.Text())
	expectNotFound(t, "/paths/more")
}
