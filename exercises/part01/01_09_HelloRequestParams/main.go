// Exercise 1.9: Hello Request Params
//
// Run with:  go run .   and open http://localhost:8080 in your browser.
// Test with: go test
//
// You do not need to change this file. Write your solution in routes.go.
package main

import (
	"log"
	"net/http"
)

func main() {
	log.Println("Listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", routes()))
}
