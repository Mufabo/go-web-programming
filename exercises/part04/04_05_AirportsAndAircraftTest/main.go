// Exercise 4.5: Airports and Aircraft Test
//
// Run with:  go run .   and open http://localhost:8080 in your browser.
// Test with: go test   (once you have written the tests)
//
// The data is stored in the file database.db in this folder. Delete the
// file to start over with an empty database.
//
// You do not need to change this file.
package main

import (
	"log"
	"net/http"
)

func main() {
	db, err := openDatabase("database.db")
	if err != nil {
		log.Fatal(err)
	}
	app := newApplication(db)
	log.Println("Listening on http://localhost:8080")
	err = http.ListenAndServe(":8080", app.routes())
	db.Close() // not deferred: log.Fatal exits at once and skips deferred calls
	log.Fatal(err)
}
