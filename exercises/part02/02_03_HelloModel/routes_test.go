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

func TestTitleAndPersonShownOnPage(t *testing.T) {
	body := page(t, routes(), "/?title=HelloWorld&person=Robot")
	for _, want := range []string{"<title>HelloWorld</title>", "<h1>HelloWorld</h1>", "called Robot,"} {
		if !strings.Contains(body, want) {
			t.Errorf("the page should contain %q", want)
		}
	}

	body = page(t, routes(), "/?title=SuperStory&person=Girl")
	if !strings.Contains(body, "SuperStory") || !strings.Contains(body, "Girl") {
		t.Error("the page should show the title and person of the current request")
	}
	if strings.Contains(body, "HelloWorld") || strings.Contains(body, "Robot") {
		t.Error("the page should not show the title or person of an earlier request")
	}
}

func TestParametersAreEscaped(t *testing.T) {
	body := page(t, routes(), "/?title=Story&person="+url.QueryEscape("<b>Bold</b>"))
	if strings.Contains(body, "<b>Bold</b>") {
		t.Error("HTML in parameters must be escaped. Are you building the page with html/template?")
	}
	if !strings.Contains(body, "&lt;b&gt;Bold&lt;/b&gt;") {
		t.Error("the person should be shown as escaped text")
	}
}
