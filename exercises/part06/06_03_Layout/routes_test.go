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

func TestStylesheetIsServed(t *testing.T) {
	response := send(routes(), http.MethodGet, "/static/style.css", nil)
	if response.Code != http.StatusOK || !strings.HasPrefix(response.Header().Get("Content-Type"), "text/css") {
		t.Errorf("GET /static/style.css should return the stylesheet as text/css, got %d %q", response.Code, response.Header().Get("Content-Type"))
	}
}

func TestPageLoadsBootstrapAndOwnStyles(t *testing.T) {
	body := page(t, routes(), "/")
	if !strings.Contains(body, "bootstrap") || !strings.Contains(body, `href="/static/style.css"`) {
		t.Error("the page should load Bootstrap and /static/style.css")
	}
}

func TestGrid(t *testing.T) {
	body := page(t, routes(), "/")
	cells := regexp.MustCompile(`<div class="(col-\d+)[^"]*">([A-K])</div>`).FindAllStringSubmatch(body, -1)
	var got []string
	for _, c := range cells {
		got = append(got, c[2]+":"+c[1])
	}
	want := "A:col-4 B:col-4 C:col-4 D:col-2 E:col-10 F:col-10 G:col-2 H:col-2 I:col-4 J:col-4 K:col-2"
	if strings.Join(got, " ") != want {
		t.Errorf("the cells should be\n  %s\nbut were\n  %s", want, strings.Join(got, " "))
	}
	if n := strings.Count(body, `<div class="row">`); n != 4 {
		t.Errorf("the grid should have 4 rows, each a <div class=\"row\">; found %d", n)
	}
}
