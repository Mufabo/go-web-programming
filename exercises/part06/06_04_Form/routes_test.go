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

func TestAllPagesWork(t *testing.T) {
	for _, path := range []string{"/", "/table1", "/table2", "/form1", "/form2"} {
		if body := page(t, routes(), path); !strings.Contains(body, "navbar") {
			t.Errorf("the page %s should show the navigation bar", path)
		}
	}
}

func TestForm2IsStyledWithBootstrap(t *testing.T) {
	body := page(t, routes(), "/form2")
	form := regexp.MustCompile(`(?s)<form[^>]*action="/form"[^>]*>(.*?)</form>`).FindStringSubmatch(body)
	if form == nil {
		t.Fatal(`form2 should contain a form that is sent to /form, like form1`)
	}
	var nameInput string
	for _, input := range regexp.MustCompile(`<input[^>]*>`).FindAllString(form[1], -1) {
		if strings.Contains(input, `name="name"`) {
			nameInput = input
		}
	}
	if nameInput == "" {
		t.Fatal(`the form should have a text field named name`)
	}
	if !strings.Contains(nameInput, "form-control") {
		t.Error(`the text field should have the Bootstrap class form-control`)
	}
	id := regexp.MustCompile(`id="([^"]+)"`).FindStringSubmatch(nameInput)
	if id == nil {
		t.Fatal(`the text field should have an id, so that a label can refer to it`)
	}
	label := regexp.MustCompile(`<label[^>]*>`).FindAllString(form[1], -1)
	found := false
	for _, l := range label {
		if strings.Contains(l, `for="`+id[1]+`"`) && strings.Contains(l, "form-label") {
			found = true
		}
	}
	if !found {
		t.Errorf(`the form should have a <label class="form-label" for="%s">`, id[1])
	}
	if !strings.Contains(form[1], "btn btn-primary") {
		t.Error(`the submit button should have the classes btn btn-primary`)
	}
}
