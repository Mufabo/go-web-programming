package main

import (
	"net/http"
	"strings"
	"sync"
)

// application holds the state of the application: the list of values.
type application struct {
	mu   sync.Mutex // guards list: handlers run concurrently
	list []string
}

func newApplication() *application {
	return &application{
		list: []string{
			"Hello world!",
			"+[-[<<[+[--->]-[<<<]]]>>>-]>-.---.>..>.<<<<-.<+.>>>>>.>.<<.<-.",
		},
	}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", app.home)
	mux.HandleFunc("POST /{$}", app.addContent)
	return mux
}

// home shows the page. Give the list to the template here.
func (app *application) home(w http.ResponseWriter, r *http.Request) {
	render(w, "index.html", nil)
}

// addContent adds a value to the list. Do not change it yet: forms are the
// topic of Section 2.2.
func (app *application) addContent(w http.ResponseWriter, r *http.Request) {
	content := strings.TrimSpace(r.FormValue("content"))

	app.mu.Lock()
	app.list = append(app.list, content)
	app.mu.Unlock()

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
