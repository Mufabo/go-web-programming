package main

import (
	"io"
	"io/fs"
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

var pages = map[string]string{"/": "Welcome!", "/list": "See more cool sites!", "/form": "What site would you want to see listed?"}

func TestPagesShowSharedPartsAndOwnContent(t *testing.T) {
	for path, own := range pages {
		body := page(t, routes(), path)
		for _, shared := range []string{"<title>Supersite</title>", `<a href="/list">List</a>`, "Super site is one of the best sites", "Epic web developers paid by the hour!", own} {
			if !strings.Contains(body, shared) {
				t.Errorf("the page %s should contain %q", path, shared)
			}
		}
	}
}

// filesContaining returns the template files that contain text.
func filesContaining(t *testing.T, text string) []string {
	t.Helper()
	var files []string
	fs.WalkDir(templateFiles, "templates", func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			content, _ := fs.ReadFile(templateFiles, path)
			if strings.Contains(string(content), text) {
				files = append(files, path)
			}
		}
		return nil
	})
	return files
}

func TestSharedPartsAreWrittenOnlyOnce(t *testing.T) {
	for _, shared := range []string{"<title>Supersite</title>", `<a href="/list">List</a>`, "Super site is one of the best sites", "paid by the hour"} {
		if files := filesContaining(t, shared); len(files) != 1 {
			t.Errorf("%q should be written in exactly one template file and reused with {{template}}, found it in %v", shared, files)
		}
	}
}
