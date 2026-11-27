package main

// A tiny "browser" for system tests. It talks to a real HTTP server over a
// real network connection, follows redirects like a browser does, and
// remembers the last page it saw. You can use it as it is, or extend it.

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

type browser struct {
	t      *testing.T
	server *httptest.Server
	client *http.Client
	page   string // the HTML of the page the browser is on
}

// startBrowser starts the application on a test server with an empty
// in-memory database and returns a browser that talks to it. Both are
// shut down when the test ends.
func startBrowser(t *testing.T) *browser {
	t.Helper()
	db, err := openDatabase(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(newApplication(db).routes())
	t.Cleanup(func() {
		server.Close()
		db.Close()
	})
	return &browser{t: t, server: server, client: server.Client()}
}

// visit opens the page at path, for example "/actors".
func (b *browser) visit(path string) {
	b.t.Helper()
	b.load(b.client.Get(b.server.URL + path))
}

// submit sends a form to action with the given values, the way pressing
// a submit button does, and follows the redirect to the next page.
func (b *browser) submit(action string, values url.Values) {
	b.t.Helper()
	b.load(b.client.PostForm(b.server.URL+action, values))
}

func (b *browser) load(response *http.Response, err error) {
	b.t.Helper()
	if err != nil {
		b.t.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		b.t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK {
		b.t.Fatalf("%s %s: status %d", response.Request.Method, response.Request.URL.Path, response.StatusCode)
	}
	b.page = string(body)
}

// contains tells whether the current page contains text.
func (b *browser) contains(text string) bool {
	return strings.Contains(b.page, text)
}

// linkTo returns the address of the link whose text is text.
func (b *browser) linkTo(text string) string {
	b.t.Helper()
	match := regexp.MustCompile(`<a href="([^"]+)">` + regexp.QuoteMeta(text) + `</a>`).FindStringSubmatch(b.page)
	if match == nil {
		b.t.Fatalf("the page has no link with the text %q", text)
	}
	return match[1]
}

// actionOf returns the action of the form that contains the element with
// the given id, for example the id of its submit button.
func (b *browser) actionOf(id string) string {
	b.t.Helper()
	for _, form := range strings.Split(b.page, "<form")[1:] {
		form, _, _ = strings.Cut(form, "</form>")
		if strings.Contains(form, `id="`+id+`"`) {
			if match := regexp.MustCompile(`action="([^"]+)"`).FindStringSubmatch(form); match != nil {
				return match[1]
			}
		}
	}
	b.t.Fatalf("the page has no form containing an element with the id %q", id)
	return ""
}

// optionValue returns the value of the <option> whose text is text.
func (b *browser) optionValue(text string) string {
	b.t.Helper()
	match := regexp.MustCompile(`<option value="([^"]+)">` + regexp.QuoteMeta(text) + `</option>`).FindStringSubmatch(b.page)
	if match == nil {
		b.t.Fatalf("the page has no option with the text %q", text)
	}
	return match[1]
}
