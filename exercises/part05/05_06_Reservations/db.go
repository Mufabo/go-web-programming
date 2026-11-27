package main

import (
	"database/sql"

	_ "modernc.org/sqlite" // registers the "sqlite" driver with database/sql
)

// schema creates the tables the application needs, unless they exist already.
const schema = `
CREATE TABLE IF NOT EXISTS account (
	id            INTEGER PRIMARY KEY,
	username      TEXT NOT NULL UNIQUE,
	password_hash TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS reservation (
	id         INTEGER PRIMARY KEY,
	username   TEXT NOT NULL REFERENCES account (username),
	start_date TEXT NOT NULL, -- YYYY-MM-DD
	end_date   TEXT NOT NULL  -- YYYY-MM-DD, the last day of the reservation
);
`

// openDatabase opens the SQLite database in the file at path, creating the
// file if needed, and makes sure that the tables exist. The path ":memory:"
// gives a database that lives only in memory; the tests use it.
//
// SQLite checks foreign keys only when asked to, so the connection string
// switches the check on with the foreign_keys pragma.
func openDatabase(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	if err != nil {
		return nil, err
	}

	// SQLite lets only one connection write at a time, and every new
	// connection to ":memory:" would see a different, empty database.
	// One shared connection avoids both problems.
	db.SetMaxOpenConns(1)

	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}
