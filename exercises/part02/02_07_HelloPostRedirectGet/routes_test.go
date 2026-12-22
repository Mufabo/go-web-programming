package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
)

// send makes a request to handler and returns the recorded response.
// If form is not nil, it is sent as the body of the request, the way a
// browser sends a submitted HTML form.
func send(handler http.Handler, method, target string, form url.Values) *httptest.ResponseRecorder {
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	request := httptest.NewRequest(method, target, body)
	if form != nil {
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

// page fetches target with GET, checks that the status is 200 and returns the body.
func page(t *testing.T, handler http.Handler, target string) string {
	t.Helper()
	response := send(handler, http.MethodGet, target, nil)
	if response.Code != http.StatusOK {
		t.Fatalf("GET %s: status should be 200, was %d", target, response.Code)
	}
	return response.Body.String()
}

// submit posts form to target and checks that the server answers with a
// redirect to redirectTo, as the POST/Redirect/GET pattern requires.
func submit(t *testing.T, handler http.Handler, target string, form url.Values, redirectTo string) {
	t.Helper()
	response := send(handler, http.MethodPost, target, form)
	if response.Code != http.StatusSeeOther && response.Code != http.StatusFound {
		t.Fatalf("POST %s: status should be a redirect (303 See Other), was %d", target, response.Code)
	}
	if location := response.Header().Get("Location"); location != redirectTo {
		t.Fatalf("POST %s: should redirect to %q, redirected to %q", target, redirectTo, location)
	}
}

func TestPostAddsNoteAndRedirects(t *testing.T) {
	handler := newApplication().routes()
	notes := []string{"Buy milk", "Learn Go", "Call grandma"}
	for i, note := range notes {
		submit(t, handler, "/", url.Values{"data": {note}}, "/")
		body := page(t, handler, "/")
		for _, earlier := range notes[:i+1] {
			if !strings.Contains(body, earlier) {
				t.Fatalf("the page should show the note %q", earlier)
			}
		}
	}
}

func TestPostDoesNotRenderPage(t *testing.T) {
	response := send(newApplication().routes(), http.MethodPost, "/", url.Values{"data": {"Hello"}})
	if strings.Contains(response.Body.String(), "<html") {
		t.Error("the answer to a POST request should be a redirect, not the page itself")
	}
}

// The server runs handlers at the same time, in different goroutines. This
// test makes many requests at once. Run it with "go test -race": Go then
// reports every place where the slice of notes is used without the mutex.
func TestRequestsAtTheSameTime(t *testing.T) {
	handler := newApplication().routes()

	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			send(handler, http.MethodPost, "/", url.Values{"data": {fmt.Sprintf("note-%02d", i)}})
			send(handler, http.MethodGet, "/", nil)
		})
	}
	wg.Wait()

	body := page(t, handler, "/")
	for i := range 20 {
		if want := fmt.Sprintf("note-%02d", i); !strings.Contains(body, want) {
			t.Errorf("the page should show %q, which was added while other requests were running", want)
		}
	}
}
