package main

import (
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// The Go code is ready. Your work in this exercise is in the templates folder.

type Track struct {
	ID       int
	Band     string
	Title    string
	Released string // YYYY-MM-DD
	Seconds  int
}

type Playlist struct {
	ID     int
	Name   string
	Tracks []Track
}

type application struct {
	mu        sync.Mutex
	tracks    []Track
	playlists []Playlist
}

func newApplication() *application {
	return &application{
		tracks: []Track{
			{1, "The Gophers", "Concurrency Is Not Parallelism", "2012-01-11", 1960},
			{2, "Nil Pointers", "Panic at the Goroutine", "2015-08-19", 213},
		},
		playlists: []Playlist{{ID: 1, Name: "Coding"}},
	}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) { render(w, "index.html", nil) })
	mux.HandleFunc("GET /tracks", app.listTracks)
	mux.HandleFunc("POST /tracks", app.addTrack)
	mux.HandleFunc("GET /playlists", app.listPlaylists)
	mux.HandleFunc("POST /playlists", app.addPlaylist)
	mux.HandleFunc("POST /playlists/{id}/tracks", app.addToPlaylist)
	return mux
}

func (app *application) listTracks(w http.ResponseWriter, r *http.Request) {
	app.mu.Lock()
	tracks := slices.Clone(app.tracks)
	app.mu.Unlock()
	render(w, "tracks.html", tracks)
}

func (app *application) addTrack(w http.ResponseWriter, r *http.Request) {
	seconds, err := strconv.Atoi(r.FormValue("seconds"))
	if err != nil {
		http.Error(w, "the duration must be a whole number", http.StatusBadRequest)
		return
	}
	app.mu.Lock()
	app.tracks = append(app.tracks, Track{len(app.tracks) + 1, strings.TrimSpace(r.FormValue("band")),
		strings.TrimSpace(r.FormValue("title")), r.FormValue("released"), seconds})
	app.mu.Unlock()
	http.Redirect(w, r, "/tracks", http.StatusSeeOther)
}

func (app *application) listPlaylists(w http.ResponseWriter, r *http.Request) {
	app.mu.Lock()
	data := struct {
		Playlists []Playlist
		Tracks    []Track
	}{slices.Clone(app.playlists), slices.Clone(app.tracks)}
	app.mu.Unlock()
	render(w, "playlists.html", data)
}

func (app *application) addPlaylist(w http.ResponseWriter, r *http.Request) {
	app.mu.Lock()
	app.playlists = append(app.playlists, Playlist{ID: len(app.playlists) + 1, Name: strings.TrimSpace(r.FormValue("name"))})
	app.mu.Unlock()
	http.Redirect(w, r, "/playlists", http.StatusSeeOther)
}

func (app *application) addToPlaylist(w http.ResponseWriter, r *http.Request) {
	playlistID, err1 := strconv.Atoi(r.PathValue("id"))
	trackID, err2 := strconv.Atoi(r.FormValue("trackId"))
	app.mu.Lock()
	defer app.mu.Unlock()
	if err1 != nil || err2 != nil || playlistID < 1 || playlistID > len(app.playlists) || trackID < 1 || trackID > len(app.tracks) {
		http.NotFound(w, r)
		return
	}
	playlist := &app.playlists[playlistID-1]
	playlist.Tracks = append(slices.Clone(playlist.Tracks), app.tracks[trackID-1])
	http.Redirect(w, r, "/playlists", http.StatusSeeOther)
}
