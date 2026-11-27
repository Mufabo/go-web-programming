package main

import (
	"net/http"
)

// routes returns the handler that answers every request to the application.
func routes() http.Handler {
	mux := http.NewServeMux()

	// Register your handlers here

	return mux
}
