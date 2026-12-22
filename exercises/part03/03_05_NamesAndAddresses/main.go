// Exercise 3.5: Names and Addresses
//
// Run with:  go run .   and open http://localhost:8080 in your browser.
//
//	Every SQL query the application runs is printed to the log.
//
// Test with: go test
//
// You do not need to change this file.
package main

import (
	"log"
	"net/http"
)

func main() {
	sqlDB, err := openDatabase("database.db")
	if err != nil {
		log.Fatal(err)
	}

	db := &queryLogger{DB: sqlDB, logger: log.Default()}
	app := newApplication(db)
	log.Println("Listening on http://localhost:8080")
	err = http.ListenAndServe(":8080", app.routes())
	sqlDB.Close() // not deferred: log.Fatal exits at once and skips deferred calls
	log.Fatal(err)
}
