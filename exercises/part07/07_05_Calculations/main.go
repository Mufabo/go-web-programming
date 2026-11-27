// Exercise 7.5: Calculations
//
// Run with:  go run .   and open http://localhost:8080 in your browser.
// Test with: go test
//
// You do not need to change this file.
package main

import (
	"log"
	"net/http"
	"time"
)

func main() {
	// Every calculation takes at least two seconds: the application
	// pretends that the work is heavy.
	app := newApplication(2 * time.Second)
	log.Println("Listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", app.routes()))
}
