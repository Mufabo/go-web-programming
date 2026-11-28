package main

import (
	"net"
)

// serve accepts connections from listener and handles them one at a time.
//
// Every request is answered with the redirect
//
//	HTTP/1.1 302 Found
//	Location: http://localhost:8080
//	Content-Length: 0
//
// except a request to /quit, after which serve returns nil.
func serve(listener net.Listener) error {
	// Write your server here

	return nil
}
