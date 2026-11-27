package main

import (
	"database/sql"

	_ "modernc.org/sqlite" // registers the "sqlite" driver with database/sql
)

// schema creates the tables the application needs, unless they exist already.
const schema = `
CREATE TABLE IF NOT EXISTS actor (
	id   INTEGER PRIMARY KEY,
	name TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS movie (
	id             INTEGER PRIMARY KEY,
	name           TEXT NOT NULL,
	length_minutes INTEGER NOT NULL
);

-- ON DELETE CASCADE: deleting a movie or an actor also deletes their rows here.
CREATE TABLE IF NOT EXISTS movie_actor (
	movie_id INTEGER NOT NULL REFERENCES movie (id) ON DELETE CASCADE,
	actor_id INTEGER NOT NULL REFERENCES actor (id) ON DELETE CASCADE,
	PRIMARY KEY (movie_id, actor_id)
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
