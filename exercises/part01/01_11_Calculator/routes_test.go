package main

import (
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"strconv"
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

func TestAdd(t *testing.T) {
	for range 5 {
		first := rand.IntN(1_000_000) - 500_000
		second := rand.IntN(1_000_000) - 500_000
		target := fmt.Sprintf("/add?first=%d&second=%d", first, second)
		expectBody(t, target, strconv.Itoa(first+second))
	}
}

func TestMultiply(t *testing.T) {
	for range 5 {
		first := rand.IntN(1_000_000) - 500_000
		second := rand.IntN(1_000_000) - 500_000
		target := fmt.Sprintf("/multiply?first=%d&second=%d", first, second)
		expectBody(t, target, strconv.Itoa(first*second))
	}
}

func TestNonNumbersAreBadRequest(t *testing.T) {
	for _, target := range []string{"/add?first=1&second=two", "/multiply?first=x&second=2", "/add?first=1"} {
		if status, _ := get(t, target); status != http.StatusBadRequest {
			t.Errorf("GET %s: status should be 400, was %d", target, status)
		}
	}
}
