package main

import (
	"errors"
	"log"
	"net/http"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

var (
	errNoSuchAircraft = errors.New("no such aircraft")
	errNoSuchAirport  = errors.New("no such airport")
)

// serverError logs err and answers with 500 Internal Server Error.
func serverError(w http.ResponseWriter, err error) {
	log.Print(err)
	http.Error(w, "Internal Server Error", http.StatusInternalServerError)
}

// isForeignKeyViolation reports whether err is the database refusing a
// statement because a foreign key would point to a row that does not exist,
// as in the bank system of Chapter 3. That is a mistake in the request, not
// in the server.
func isForeignKeyViolation(err error) bool {
	var sqliteErr *sqlite.Error
	return errors.As(err, &sqliteErr) && sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY
}
