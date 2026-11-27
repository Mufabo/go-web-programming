package main

import (
	"database/sql"

	_ "modernc.org/sqlite" // registers the "sqlite" driver with database/sql
)

// schema creates the tables the application needs, unless they exist already.
const schema = `
CREATE TABLE IF NOT EXISTS item (
	id    INTEGER PRIMARY KEY,
	name  TEXT NOT NULL,
	price INTEGER NOT NULL -- in cents
);

-- "order" is a reserved word in SQL, so the table has another name.
CREATE TABLE IF NOT EXISTS product_order (
	id      INTEGER PRIMARY KEY,
	name    TEXT NOT NULL,
	address TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS order_item (
	order_id INTEGER NOT NULL REFERENCES product_order (id),
	item_id  INTEGER NOT NULL REFERENCES item (id),
	count    INTEGER NOT NULL CHECK (count > 0),
	PRIMARY KEY (order_id, item_id)
);

INSERT OR IGNORE INTO item (id, name, price) VALUES
	(1, 'Pee Cola', 200),
	(2, 'Clay Modeling with Pooh', 1000),
	(3, 'Poke-a-Bone', 1200),
	(4, 'Bishops Finger', 500);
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
