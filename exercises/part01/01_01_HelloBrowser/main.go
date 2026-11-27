// Exercise 1.1: Hello Browser!
//
// Run with:  go run .
// Test with: go test
package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// run asks the user for an address, sends an HTTP GET request for the root
// path "/" to that address and copies the server's raw response to out.
//
// The address is a host name such as "example.com" (port 80 is used) or a
// host and port such as "localhost:8080". If the connection cannot be made,
// run returns the error.
func run(in io.Reader, out io.Writer) error {
	// Write your program here

	return nil
}
