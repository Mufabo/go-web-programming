// Exercise 1.2: Hello Server!
//
// Run with:  go run .   and open http://localhost:8080 in your browser.
// Test with: go test
//
// You do not need to change this file. Write your solution in server.go.
package main

import (
	"log"
	"net"
	"os"
)

func main() {
	page, err := os.ReadFile("index.html")
	if err != nil {
		log.Fatal(err)
	}

	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	log.Println("Listening on http://localhost:8080 (open /quit to stop)")
	if err := serve(listener, page); err != nil {
		log.Fatal(err)
	}
	log.Println("Server stopped")
}
