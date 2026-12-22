package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func get(handler http.Handler, target string) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, target, nil))
	return recorder
}

func TestRandomBookIsJSON(t *testing.T) {
	app := newApplication()
	handler := app.routes()
	seen := map[string]bool{}
	for range 50 {
		response := get(handler, "/books/random")
		if response.Code != http.StatusOK || !strings.HasPrefix(response.Header().Get("Content-Type"), "application/json") {
			t.Fatalf("GET /books/random should answer 200 with JSON, got %d %q", response.Code, response.Header().Get("Content-Type"))
		}
		var book Book
		if err := json.Unmarshal(response.Body.Bytes(), &book); err != nil {
			t.Fatalf("the answer should be a JSON book: %v", err)
		}
		seen[book.Title] = true
	}
	for _, book := range app.books {
		if !seen[book.Title] {
			t.Errorf("in 50 tries, GET /books/random never returned %q: are the books really chosen at random?", book.Title)
		}
	}
	if len(seen) != len(app.books) {
		t.Errorf("GET /books/random returned books that do not exist: %v", seen)
	}
}

func TestNoBooksIsNotFound(t *testing.T) {
	app := newApplication()
	if code := get(app.routes(), "/books/random").Code; code != http.StatusOK {
		t.Fatalf("with books, GET /books/random should answer 200, was %d", code)
	}
	app.books = nil
	if code := get(app.routes(), "/books/random").Code; code != http.StatusNotFound {
		t.Errorf("with no books, GET /books/random should answer 404, was %d", code)
	}
}

// q matches the quote around a JavaScript string: ", ' or `.
const q = "[\"'`]"

var comments = regexp.MustCompile(`(?s:/\*.*?\*/)|(?m:(^|\s)//.*$)`)

func matches(text, pattern string) bool {
	return regexp.MustCompile(pattern).MatchString(text)
}

// Go tests cannot run JavaScript; this reads the script as text and checks
// that the parts the exercise asks for are in place. Quote style and spacing
// do not matter. Try it in the browser, too.
func TestScriptFetchesTheBook(t *testing.T) {
	script := comments.ReplaceAllString(get(newApplication().routes(), "/static/books.js").Body.String(), "$1")
	for pattern, hint := range map[string]string{
		`\bfetch\s*\(`:                            `call fetch`,
		q + `/books/random` + q:                   `contain the address "/books/random", in the call to fetch or in a variable that is passed to it`,
		`\bawait\b|\.then\s*\(`:                   `wait for the answer of fetch with await (or then)`,
		`\.json\(\s*\)`:                           `read the book from the response with response.json()`,
		`addEventListener\(\s*` + q + `click` + q: `register a click handler with addEventListener("click", ...)`,
		`\.textContent\s*=[^=]`:                   `show the values by assigning to textContent`,
		`getElementById\(\s*` + q + `random` + q + `\s*\)|querySelector\(\s*` + q + `#random` + q + `\s*\)`: `find the button with document.getElementById("random")`,
	} {
		if !matches(script, pattern) {
			t.Errorf("books.js should %s", hint)
		}
	}
	for _, id := range []string{"title", "author", "pages"} {
		if !matches(script, q+`#?`+id+q) {
			t.Errorf(`books.js should use the element with the id %q, for example document.getElementById("%s")`, id, id)
		}
	}
	if matches(script, `innerHTML|outerHTML|insertAdjacentHTML|document\.write`) {
		t.Error("do not write data from the server into the page as HTML: use textContent")
	}
}
