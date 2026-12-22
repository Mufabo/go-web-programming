package main

import (
	"database/sql"
)

type Airport struct {
	ID         int64
	Identifier string
	Name       string
	Aircraft   []Aircraft // the aircraft whose home airport this is
}

type Aircraft struct {
	ID      int64
	Name    string
	Airport *Airport // the home airport, or nil if none has been assigned
}

type airportRepository struct {
	db *sql.DB
}

// FindAll returns all airports ordered by name. The Aircraft field of the
// airports is not filled in yet: change this method so that it is.
//
// Do not run a query for the aircraft while the loop below is still reading
// the airports: there is only one database connection, and the second query
// would wait for it forever. Read all the airports first, as this method
// does, and fetch the aircraft after the loop.
func (repo *airportRepository) FindAll() ([]Airport, error) {
	rows, err := repo.db.Query("SELECT id, identifier, name FROM airport ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var airports []Airport
	for rows.Next() {
		var a Airport
		if err := rows.Scan(&a.ID, &a.Identifier, &a.Name); err != nil {
			return nil, err
		}
		airports = append(airports, a)
	}
	return airports, rows.Err()
}

func (repo *airportRepository) Save(identifier, name string) error {
	_, err := repo.db.Exec("INSERT INTO airport (identifier, name) VALUES (?, ?)", identifier, name)
	return err
}

type aircraftRepository struct {
	db *sql.DB
}

// FindAll returns all aircraft ordered by id. The Airport field of the
// aircraft is not filled in yet: change this method so that it is.
func (repo *aircraftRepository) FindAll() ([]Aircraft, error) {
	rows, err := repo.db.Query("SELECT id, name FROM aircraft ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var aircraft []Aircraft
	for rows.Next() {
		var a Aircraft
		if err := rows.Scan(&a.ID, &a.Name); err != nil {
			return nil, err
		}
		aircraft = append(aircraft, a)
	}
	return aircraft, rows.Err()
}

func (repo *aircraftRepository) Save(name string) error {
	_, err := repo.db.Exec("INSERT INTO aircraft (name) VALUES (?)", name)
	return err
}
