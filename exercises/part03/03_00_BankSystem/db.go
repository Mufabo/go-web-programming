package main

import (
	"database/sql"

	_ "modernc.org/sqlite" // registers the "sqlite" driver with database/sql
)

// schema creates the tables the application needs, unless they exist already.
const schema = `
CREATE TABLE IF NOT EXISTS bank (
	id   INTEGER PRIMARY KEY,
	name TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS branch (
	id      INTEGER PRIMARY KEY,
	address TEXT NOT NULL,
	bank_id INTEGER NOT NULL REFERENCES bank (id)
);

CREATE TABLE IF NOT EXISTS person (
	id   INTEGER PRIMARY KEY,
	name TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS account (
	id      INTEGER PRIMARY KEY,
	-- The balance is in cents, at most maxCents (see money.go).
	balance INTEGER NOT NULL DEFAULT 0 CHECK (balance BETWEEN 0 AND 100000000000000),
	bank_id INTEGER NOT NULL REFERENCES bank (id)
);

CREATE TABLE IF NOT EXISTS account_owner (
	account_id INTEGER NOT NULL REFERENCES account (id),
	person_id  INTEGER NOT NULL REFERENCES person (id),
	PRIMARY KEY (account_id, person_id)
);

INSERT OR IGNORE INTO person (id, name) VALUES (1, 'Huey'), (2, 'Dewey'), (3, 'Louie');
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
