package main

import (
	"net/http"
	"slices"
	"strings"
	"sync"
)

type Link struct {
	Title       string
	Description string
	URL         string
}

type application struct {
	mu    sync.Mutex
	links []Link
}

func newApplication() *application {
	return &application{links: []Link{{"The Go Blog", "News from the Go team", "https://go.dev/blog/"}}}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/links", http.StatusSeeOther)
	})
	mux.HandleFunc("GET /links", app.list)
	mux.HandleFunc("POST /links", app.create)
	return mux
}

func (app *application) list(w http.ResponseWriter, r *http.Request) {
	app.mu.Lock()
	links := slices.Clone(app.links)
	app.mu.Unlock()
	render(w, "links.html", links)
}

func (app *application) create(w http.ResponseWriter, r *http.Request) {
	link := Link{
		Title:       strings.TrimSpace(r.FormValue("title")),
		Description: strings.TrimSpace(r.FormValue("description")),
		URL:         strings.TrimSpace(r.FormValue("url")),
	}

	app.mu.Lock()
	app.links = append(app.links, link)
	app.mu.Unlock()
	http.Redirect(w, r, "/links", http.StatusSeeOther)
}
