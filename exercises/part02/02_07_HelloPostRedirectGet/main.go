// Exercise 2.7: Hello POST/Redirect/GET
//
// Run with:  go run .   and open http://localhost:8080 in your browser.
// Test with: go test
//
// You do not need to change this file.
package main

import (
	"log"
	"net/http"
)

func main() {
	app := newApplication()
	log.Println("Listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", app.routes()))
}
