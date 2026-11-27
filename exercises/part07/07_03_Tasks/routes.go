package main

import (
	"net/http"
	"slices"
	"strings"
	"sync"
)

// The Go code is ready: it offers a small JSON API. Your work in this
// exercise is static/tasks.js.

type Task struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type application struct {
	mu    sync.Mutex
	tasks []Task
}

func newApplication() *application {
	return &application{tasks: []Task{{1, "Learn JavaScript"}}}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.FileServerFS(staticFiles))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) { render(w, "tasks.html", nil) })
	mux.HandleFunc("GET /tasks", app.list)
	mux.HandleFunc("POST /tasks", app.create)
	return mux
}

func (app *application) list(w http.ResponseWriter, r *http.Request) {
	app.mu.Lock()
	tasks := slices.Clone(app.tasks)
	app.mu.Unlock()
	if tasks == nil {
		tasks = []Task{}
	}
	writeJSON(w, http.StatusOK, tasks)
}

func (app *application) create(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name string `json:"name"`
	}
	if err := readJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(input.Name) == "" {
		writeError(w, http.StatusBadRequest, "the name is required")
		return
	}
	app.mu.Lock()
	task := Task{ID: len(app.tasks) + 1, Name: strings.TrimSpace(input.Name)}
	app.tasks = append(app.tasks, task)
	app.mu.Unlock()
	writeJSON(w, http.StatusCreated, task)
}
