package main

import (
	"errors"
	"log"
	"net/http"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// serverError logs err and answers with 500 Internal Server Error.
func serverError(w http.ResponseWriter, err error) {
	log.Print(err)
	http.Error(w, "Internal Server Error", http.StatusInternalServerError)
}

// isForeignKeyViolation reports whether err is the database refusing a
// statement because a foreign key would point to a row that does not exist.
// That is a mistake in the request, not in the server, so the repositories
// turn it into an error that the handlers can answer with a 4xx status.
//
// How a constraint violation is recognised depends on the database driver;
// this is how the SQLite driver of this book reports one.
func isForeignKeyViolation(err error) bool {
	var sqliteErr *sqlite.Error
	return errors.As(err, &sqliteErr) && sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY
}
