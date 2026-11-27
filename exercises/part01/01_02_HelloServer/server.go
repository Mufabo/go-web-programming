package main

import (
	"net"
)

// serve accepts connections from listener and handles them one at a time.
//
// For every request it reads the request line and the headers, and then
// writes a response with status 200 and page as the body. When the
// requested path is /quit, serve returns nil without waiting for more
// connections.
func serve(listener net.Listener, page []byte) error {
	// Write your server here

	return nil
}
