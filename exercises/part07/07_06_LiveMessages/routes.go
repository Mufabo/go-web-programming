package main

import (
	"net/http"
	"strings"
)

type application struct {
	hub *hub
}

func newApplication() *application {
	return &application{hub: newHub()}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) { render(w, "messages.html", nil) })
	mux.HandleFunc("POST /messages", app.send)
	mux.HandleFunc("GET /events", app.events)
	return mux
}

// send publishes the message from the form to everyone listening.
func (app *application) send(w http.ResponseWriter, r *http.Request) {
	// A line break would end the "data:" line of the event early, so the
	// message is kept on one line.
	message := strings.Join(strings.Fields(r.FormValue("message")), " ")
	if message == "" {
		http.Error(w, "the message is empty", http.StatusBadRequest)
		return
	}
	app.hub.publish(message)
	w.WriteHeader(http.StatusNoContent)
}

// events keeps the connection open and sends every published message to the
// browser as a server-sent event:
//
//	data: the message
//	(an empty line)
//
// Set the Content-Type to text/event-stream, subscribe to the hub, and flush
// the response right away, so that the browser knows the stream is open.
// Then wait in a loop for either a message from the channel (write it as an
// event and flush) or the end of the request, r.Context().Done(), which
// happens when the browser goes away. Unsubscribe before returning.
func (app *application) events(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "not implemented yet", http.StatusNotImplemented)
}
