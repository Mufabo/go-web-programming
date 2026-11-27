package main

import (
	"net/http"
	"sync"
)

// The Go code is ready. Your work in this exercise is templates/index.html.

type application struct {
	mu      sync.Mutex // guards content
	content string
}

func newApplication() *application {
	return &application{content: "Hello world!"}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", app.show)
	mux.HandleFunc("POST /{$}", app.change)
	return mux
}

func (app *application) show(w http.ResponseWriter, r *http.Request) {
	app.mu.Lock()
	content := app.content
	app.mu.Unlock()

	render(w, "index.html", content)
}

func (app *application) change(w http.ResponseWriter, r *http.Request) {
	app.mu.Lock()
	app.content = r.FormValue("content")
	app.mu.Unlock()

	// You will learn what this does in a moment!
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
