package main

import (
	"log"
	"net/http"
)

// serverError logs err and answers with 500 Internal Server Error.
func serverError(w http.ResponseWriter, err error) {
	log.Print(err)
	http.Error(w, "Internal Server Error", http.StatusInternalServerError)
}
