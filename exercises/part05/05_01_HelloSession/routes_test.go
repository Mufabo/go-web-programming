package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// client is a test client that remembers cookies between requests, like a
// browser does. Each client is a different "user" with a session of its own.
type client struct {
	t       *testing.T
	handler http.Handler
	cookies map[string]*http.Cookie
}

func newClient(t *testing.T, handler http.Handler) *client {
	return &client{t: t, handler: handler, cookies: map[string]*http.Cookie{}}
}

// do sends a request with the client's cookies and stores the cookies the
// server sets. If form is not nil, it is sent as a submitted HTML form.
func (c *client) do(method, target string, form url.Values) *httptest.ResponseRecorder {
	c.t.Helper()
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	request := httptest.NewRequest(method, target, body)
	if form != nil {
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	for _, cookie := range c.cookies {
		request.AddCookie(cookie)
	}
	recorder := httptest.NewRecorder()
	c.handler.ServeHTTP(recorder, request)
	for _, cookie := range recorder.Result().Cookies() {
		if cookie.MaxAge < 0 {
			delete(c.cookies, cookie.Name)
		} else {
			c.cookies[cookie.Name] = cookie
		}
	}
	return recorder
}

// get fetches target and returns the status code and the body.
func (c *client) get(target string) (int, string) {
	c.t.Helper()
	response := c.do(http.MethodGet, target, nil)
	return response.Code, response.Body.String()
}

// post sends form to target and returns the status code and the Location
// header of the response.
func (c *client) post(target string, form url.Values) (int, string) {
	c.t.Helper()
	response := c.do(http.MethodPost, target, form)
	return response.Code, response.Header().Get("Location")
}

func isRedirect(code int) bool {
	return code == http.StatusSeeOther || code == http.StatusFound
}

func TestFirstVisitAndReturn(t *testing.T) {
	handler := newApplication().routes()
	visitor := newClient(t, handler)

	if _, body := visitor.get("/"); body != "Hello there!" {
		t.Fatalf("the first visit should get \"Hello there!\", got %q", body)
	}
	for range 2 {
		if _, body := visitor.get("/"); body != "Hello again!" {
			t.Fatalf("a returning visitor should get \"Hello again!\", got %q", body)
		}
	}

	// Another browser has a session of its own.
	if _, body := newClient(t, handler).get("/"); body != "Hello there!" {
		t.Errorf("a new visitor should get \"Hello there!\", got %q", body)
	}
}

func TestAnyPathCounts(t *testing.T) {
	visitor := newClient(t, newApplication().routes())
	visitor.get("/first")
	if _, body := visitor.get("/second/page"); body != "Hello again!" {
		t.Errorf("a visit to any path should count, got %q", body)
	}
}
