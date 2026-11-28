package main

import (
	"database/sql"
	_ "embed"
	"log"
	"strings"
	"sync/atomic"

	_ "modernc.org/sqlite" // registers the "sqlite" driver with database/sql
)

const schema = `
CREATE TABLE IF NOT EXISTS address (
	id     INTEGER PRIMARY KEY,
	street TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS person (
	id         INTEGER PRIMARY KEY,
	first_name TEXT NOT NULL,
	last_name  TEXT NOT NULL,
	address_id INTEGER NOT NULL REFERENCES address (id)
);`

// seed.sql contains the test data. It is loaded into an empty database.
//
//go:embed seed.sql
var seed string

func openDatabase(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)

	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM address").Scan(&count); err != nil {
		db.Close()
		return nil, err
	}
	if count == 0 {
		if err := loadSeed(db); err != nil {
			db.Close()
			return nil, err
		}
	}
	return db, nil
}

// loadSeed runs seed.sql in one transaction. That is much faster than
// committing each of its 1200 INSERTs separately, and if the program is
// stopped halfway, the database stays empty instead of half filled -- so
// the next start loads the data again.
func loadSeed(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(seed); err != nil {
		return err
	}
	return tx.Commit()
}

// queryLogger wraps a *sql.DB. Every query that goes through its Query,
// QueryRow and Exec methods is counted and, if logger is not nil, printed
// to the log, so you can see exactly which SQL the application runs.
type queryLogger struct {
	*sql.DB
	logger  *log.Logger
	queries atomic.Int64
}

func (q *queryLogger) Query(query string, args ...any) (*sql.Rows, error) {
	q.record(query, args)
	return q.DB.Query(query, args...)
}

func (q *queryLogger) QueryRow(query string, args ...any) *sql.Row {
	q.record(query, args)
	return q.DB.QueryRow(query, args...)
}

func (q *queryLogger) Exec(query string, args ...any) (sql.Result, error) {
	q.record(query, args)
	return q.DB.Exec(query, args...)
}

// Count returns the number of queries run so far.
func (q *queryLogger) Count() int64 {
	return q.queries.Load()
}

func (q *queryLogger) record(query string, args []any) {
	q.queries.Add(1)
	if q.logger != nil {
		q.logger.Printf("SQL: %s %v", strings.Join(strings.Fields(query), " "), args)
	}
}
