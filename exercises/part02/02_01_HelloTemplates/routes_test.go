package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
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

func TestIndexShownAtRoot(t *testing.T) {
	body := page(t, routes(), "/")
	if !strings.Contains(body, "Hello Templates") {
		t.Error("the page at / should be index.html, which contains the text \"Hello Templates\"")
	}
	if strings.Contains(body, "dQw4w9WgXcQ") {
		t.Error("the page at / should not be video.html")
	}
}

func TestVideoShownAtVideo(t *testing.T) {
	body := page(t, routes(), "/video")
	if !strings.Contains(body, "dQw4w9WgXcQ") {
		t.Error("the page at /video should be video.html")
	}
	if strings.Contains(body, "Hello Templates") {
		t.Error("the page at /video should not be index.html")
	}
}

func TestPagesAreHTML(t *testing.T) {
	response := send(routes(), http.MethodGet, "/", nil)
	if ct := response.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Errorf("Content-Type should be text/html, was %q", ct)
	}
}

func TestOtherPathsAreNotFound(t *testing.T) {
	if code := send(routes(), http.MethodGet, "/nothing-here", nil).Code; code != http.StatusNotFound {
		t.Errorf("GET /nothing-here: status should be 404, was %d", code)
	}
}
