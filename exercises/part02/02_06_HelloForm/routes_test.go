package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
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

func TestPageHasForm(t *testing.T) {
	body := page(t, newApplication().routes(), "/")
	checks := []struct{ pattern, message string }{
		// Attribute values may be written with double quotes, single quotes or no quotes.
		{`(?is)<form\b[^>]*\smethod\s*=\s*["']?post\b`, "the page should have a <form> whose method is post"},
		{`(?is)<form\b[^>]*\saction\s*=\s*("/"|'/'|/[\s>])`, "the form should be sent to the root path: action=\"/\""},
		{`(?is)<(input|textarea)\b[^>]*\sname\s*=\s*["']?content\b`, "the form should have a text field named content"},
		{`(?is)(<input\b[^>]*\stype\s*=\s*["']?submit\b|<button\b)`, "the form should have a button for sending it"},
	}
	for _, check := range checks {
		if !regexp.MustCompile(check.pattern).MatchString(body) {
			t.Error(check.message)
		}
	}
}

func TestTitleChangesOnFormSubmit(t *testing.T) {
	handler := newApplication().routes()
	first, second := "What did one computer say to the other?", "010101101010101010101"

	submit(t, handler, "/", url.Values{"content": {first}}, "/")
	if body := page(t, handler, "/"); !strings.Contains(body, first) {
		t.Errorf("the page should show %q after it was submitted", first)
	}

	submit(t, handler, "/", url.Values{"content": {second}}, "/")
	if body := page(t, handler, "/"); !strings.Contains(body, second) || strings.Contains(body, first) {
		t.Errorf("the page should show only the latest submitted text %q", second)
	}
}
