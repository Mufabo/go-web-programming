// Exercise 1.3: Hello Redirect Loop!
//
// Run with:  go run .   and open http://localhost:8080 in your browser.
// Test with: go test
//
// You do not need to change this file. Write your solution in server.go.
package main

import (
	"log"
	"net"
)

func main() {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	log.Println("Listening on http://localhost:8080 (open /quit to stop)")
	if err := serve(listener); err != nil {
		log.Fatal(err)
	}
	log.Println("Server stopped")
}
