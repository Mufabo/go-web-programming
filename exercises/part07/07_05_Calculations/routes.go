package main

import (
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	statusProcessing = "PROCESSING"
	statusDone       = "DONE"
	statusFailed     = "FAILED"
)

// maxRunning is the number of calculations that may do their slow work at
// the same time (Part 2 of the exercise).
const maxRunning = 4

type Calculation struct {
	ID      int
	Content string
	Result  int
	Status  string
}

type application struct {
	delay time.Duration // how long each calculation takes

	mu           sync.Mutex
	calculations []*Calculation
	running      int // how many calculations are doing their slow work right now
	peak         int // the highest value running has had

	background sync.WaitGroup // the calculations that are still running
}

func newApplication(delay time.Duration) *application {
	return &application{delay: delay}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/calculations", http.StatusSeeOther)
	})
	mux.HandleFunc("GET /calculations", app.list)
	mux.HandleFunc("POST /calculations", app.create)
	mux.HandleFunc("GET /calculations/{id}", app.show)
	return mux
}

func (app *application) list(w http.ResponseWriter, r *http.Request) {
	app.mu.Lock()
	calculations := make([]Calculation, len(app.calculations))
	for i, c := range app.calculations {
		calculations[i] = *c
	}
	app.mu.Unlock()
	slices.Reverse(calculations) // newest first
	render(w, "calculations.html", calculations)
}

func (app *application) show(w http.ResponseWriter, r *http.Request) {
	calculation, ok := app.find(r.PathValue("id"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	render(w, "calculation.html", calculation)
}

// find returns a copy of the calculation with the given id.
func (app *application) find(id string) (Calculation, bool) {
	n, err := strconv.Atoi(id)
	app.mu.Lock()
	defer app.mu.Unlock()
	if err != nil || n < 1 || n > len(app.calculations) {
		return Calculation{}, false
	}
	return *app.calculations[n-1], true
}

func (app *application) create(w http.ResponseWriter, r *http.Request) {
	content := strings.TrimSpace(r.FormValue("content"))
	if content == "" {
		http.Error(w, "write some numbers to add up", http.StatusBadRequest)
		return
	}

	app.mu.Lock()
	calculation := &Calculation{ID: len(app.calculations) + 1, Content: content, Status: statusProcessing}
	app.calculations = append(app.calculations, calculation)
	app.mu.Unlock()

	// The calculation is done before the user gets an answer. Part 1: move
	// the work to the background, so that the user is redirected right
	// away. Part 2: let at most maxRunning calculations be inside process
	// at the same time.
	app.process(calculation.ID)

	http.Redirect(w, r, "/calculations/"+strconv.Itoa(calculation.ID), http.StatusSeeOther)
}

// process does the slow work: it adds up the numbers of the calculation and
// stores the result.
func (app *application) process(id int) {
	app.mu.Lock()
	content := app.calculations[id-1].Content
	app.running++
	app.peak = max(app.peak, app.running)
	app.mu.Unlock()

	time.Sleep(app.delay) // the heavy work
	sum, status := 0, statusDone
	for _, field := range strings.Fields(content) {
		n, err := strconv.Atoi(field)
		if err != nil {
			status = statusFailed
			break
		}
		sum += n
	}

	app.mu.Lock()
	app.running--
	app.calculations[id-1].Result = sum
	app.calculations[id-1].Status = status
	app.mu.Unlock()
}

// peakRunning returns the highest number of calculations that have been
// doing their slow work at the same moment. The tests call it.
func (app *application) peakRunning() int {
	app.mu.Lock()
	defer app.mu.Unlock()
	return app.peak
}

// waitForBackgroundWork returns when every calculation that has been
// started in the background is done. The tests call it. A server that shuts
// down gracefully would call it too, after it has stopped taking new
// requests: background.Go must not be called while Wait is running on an
// empty group.
func (app *application) waitForBackgroundWork() {
	app.background.Wait()
}
