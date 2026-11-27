package main

import (
	"bytes"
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

func filesContaining(text string) []string {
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

func TestPagesHaveTheirTitles(t *testing.T) {
	handler := newApplication().routes()
	for path, title := range map[string]string{"/": "Playlist service", "/playlists": "Playlists", "/tracks": "Tracks"} {
		if body := page(t, handler, path); !strings.Contains(body, "<title>"+title+"</title>") {
			t.Errorf("the page %s should have the title %q", path, title)
		}
	}
}

func TestHeadIsATemplateWithATitleParameter(t *testing.T) {
	if templates.Lookup("head") == nil {
		t.Fatal(`define a template called "head" in layout.html`)
	}
	var buf bytes.Buffer
	if err := templates.ExecuteTemplate(&buf, "head", "Some Title"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "<title>Some Title</title>") || !strings.Contains(buf.String(), "<head>") {
		t.Errorf(`{{template "head" "Some Title"}} should produce a <head> element with the title Some Title, produced:\n%s`, buf.String())
	}
	if files := filesContaining("<head>"); len(files) != 1 {
		t.Errorf("the <head> element should be written in one file only, found it in %v", files)
	}
}

func TestTrackTableIsATemplateWithTracksParameter(t *testing.T) {
	if templates.Lookup("trackTable") == nil {
		t.Fatal(`define a template called "trackTable" in layout.html`)
	}
	var buf bytes.Buffer
	tracks := []Track{{7, "Band X", "Song Y", "2020-02-02", 99}}
	if err := templates.ExecuteTemplate(&buf, "trackTable", tracks); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<table", "<td>Band X</td>", "<td>Song Y</td>", "<td>2020-02-02</td>", "<td>99</td>"} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf(`{{template "trackTable" .}} with one track should produce a table containing %q`, want)
		}
	}
	if files := filesContaining("<table"); len(files) != 1 || !strings.HasSuffix(files[0], "layout.html") {
		t.Errorf("the track table should be written only in layout.html, found <table in %v", files)
	}
}

func TestAddedTrackIsListed(t *testing.T) {
	handler := newApplication().routes()
	submit(t, handler, "/tracks", url.Values{"band": {"Gopher Band"}, "title": {"Defer It"}, "released": {"2026-11-27"}, "seconds": {"180"}}, "/tracks")
	if body := page(t, handler, "/tracks"); !strings.Contains(body, "<td>Defer It</td>") {
		t.Error("an added track should be listed in the table")
	}
}
