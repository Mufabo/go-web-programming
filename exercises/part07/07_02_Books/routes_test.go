package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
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
	app.books = nil
	if code := get(app.routes(), "/books/random").Code; code != http.StatusNotFound {
		t.Errorf("with no books, GET /books/random should answer 404, was %d", code)
	}
}

// Go tests cannot run JavaScript; this checks that the script is written as
// the exercise asks. Try it in the browser, too.
func TestScriptFetchesTheBook(t *testing.T) {
	script := get(newApplication().routes(), "/static/books.js").Body.String()
	for _, want := range []string{"fetch(", "/books/random", `getElementById("random").addEventListener("click"`} {
		if !strings.Contains(script, want) {
			t.Errorf("books.js should contain %s", want)
		}
	}
	for _, id := range []string{"title", "author", "pages"} {
		if !strings.Contains(script, `getElementById("`+id+`").textContent`) {
			t.Errorf(`books.js should show the %s with document.getElementById("%s").textContent`, id, id)
		}
	}
	if strings.Contains(script, "innerHTML") {
		t.Error("do not use innerHTML for data from the server: use textContent")
	}
}
