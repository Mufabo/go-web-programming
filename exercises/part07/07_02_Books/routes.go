package main

import (
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type Book struct {
	Title  string `json:"title"`
	Author string `json:"author"`
	Pages  int    `json:"pages"`
}

type application struct {
	mu    sync.Mutex
	books []Book
}

func newApplication() *application {
	return &application{books: []Book{
		{"The Go Programming Language", "Alan Donovan and Brian Kernighan", 380},
		{"Learning Go", "Jon Bodner", 494},
	}}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.FileServerFS(staticFiles))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) { render(w, "books.html", nil) })
	mux.HandleFunc("POST /books", app.addBook)
	// Register the handler for GET /books/random here
	return mux
}

func (app *application) addBook(w http.ResponseWriter, r *http.Request) {
	pages, err := strconv.Atoi(r.FormValue("pages"))
	if err != nil {
		http.Error(w, "the number of pages must be a whole number", http.StatusBadRequest)
		return
	}
	app.mu.Lock()
	app.books = append(app.books, Book{strings.TrimSpace(r.FormValue("title")), strings.TrimSpace(r.FormValue("author")), pages})
	app.mu.Unlock()
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
