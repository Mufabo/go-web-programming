package main

import (
	"database/sql"
	"errors"
	"strings"

	_ "modernc.org/sqlite" // registers the "sqlite" driver with database/sql
)

// balanceCheck keeps every balance between 0 and maxCents (see money.go).
// openDatabase looks for it to recognise databases made by older versions.
const balanceCheck = "CHECK (balance BETWEEN 0 AND 100000000000000)"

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
	balance INTEGER NOT NULL DEFAULT 0 ` + balanceCheck + `,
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

	// Check first: the schema below also inserts rows, and a database that
	// is going to be refused must be left exactly as it was.
	if err := checkSchema(db); err != nil {
		db.Close()
		return nil, err
	}
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// checkSchema refuses a database whose account table was created by an
// older version of this example. CREATE TABLE IF NOT EXISTS leaves an
// existing table as it is, so such a table would still have the old, looser
// check on the balance. A real application would migrate the table; the
// data of this example is disposable, so it asks you to start over.
//
// checkSchema only reads. A database without an account table is new, and
// passes: the schema creates the table with the current check.
func checkSchema(db *sql.DB) error {
	var definition string
	err := db.QueryRow("SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'account'").Scan(&definition)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	} else if err != nil {
		return err
	}
	if !strings.Contains(definition, balanceCheck) {
		return errors.New("the database was created by an older version of this example: delete the file database.db and start again")
	}
	return nil
}
