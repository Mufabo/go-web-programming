// Exercise 4.3: Jokes
//
// Run with:  go run .   and open http://localhost:8080 in your browser.
//
//	The jokes come from https://icanhazdadjoke.com, so you need
//	a network connection.
//
// Test with: go test   (the tests use a fake joke source and no network)
//
// You do not need to change this file.
package main

import (
	"log"
	"net/http"
	"time"
)

func main() {
	db, err := openDatabase("database.db")
	if err != nil {
		log.Fatal(err)
	}
	jokes := &dadJokes{
		client:  &http.Client{Timeout: 5 * time.Second},
		baseURL: "https://icanhazdadjoke.com",
	}
	app := newApplication(db, jokes)
	log.Println("Listening on http://localhost:8080")
	err = http.ListenAndServe(":8080", app.routes())
	db.Close() // not deferred: log.Fatal exits at once and skips deferred calls
	log.Fatal(err)
}
