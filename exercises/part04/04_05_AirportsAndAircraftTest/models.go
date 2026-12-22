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

// FindAll returns all airports ordered by name, each with the aircraft
// whose home airport it is in its Aircraft field.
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
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	byID := map[int64]*Airport{}
	for i := range airports {
		byID[airports[i].ID] = &airports[i]
	}
	arows, err := repo.db.Query("SELECT id, name, airport_id FROM aircraft WHERE airport_id IS NOT NULL ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer arows.Close()
	for arows.Next() {
		var a Aircraft
		var apID int64
		if err := arows.Scan(&a.ID, &a.Name, &apID); err != nil {
			return nil, err
		}
		if ap := byID[apID]; ap != nil {
			ap.Aircraft = append(ap.Aircraft, a)
		}
	}
	return airports, arows.Err()
}

func (repo *airportRepository) Save(identifier, name string) error {
	_, err := repo.db.Exec("INSERT INTO airport (identifier, name) VALUES (?, ?)", identifier, name)
	return err
}

// ExistsByIdentifier tells whether there is an airport with the identifier.
func (repo *airportRepository) ExistsByIdentifier(identifier string) (bool, error) {
	var n int
	err := repo.db.QueryRow("SELECT COUNT(*) FROM airport WHERE identifier = ?", identifier).Scan(&n)
	return n > 0, err
}

type aircraftRepository struct {
	db *sql.DB
}

// FindAll returns all aircraft ordered by id. The Airport field of an
// aircraft is its home airport, or nil if none has been assigned.
func (repo *aircraftRepository) FindAll() ([]Aircraft, error) {
	rows, err := repo.db.Query(`SELECT aircraft.id, aircraft.name, airport.id, airport.identifier, airport.name
		FROM aircraft LEFT JOIN airport ON airport.id = aircraft.airport_id ORDER BY aircraft.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var aircraft []Aircraft
	for rows.Next() {
		var a Aircraft
		var apID sql.NullInt64
		var apIdent, apName sql.NullString
		if err := rows.Scan(&a.ID, &a.Name, &apID, &apIdent, &apName); err != nil {
			return nil, err
		}
		if apID.Valid {
			a.Airport = &Airport{ID: apID.Int64, Identifier: apIdent.String, Name: apName.String}
		}
		aircraft = append(aircraft, a)
	}
	return aircraft, rows.Err()
}

func (repo *aircraftRepository) Save(name string) error {
	_, err := repo.db.Exec("INSERT INTO aircraft (name) VALUES (?)", name)
	return err
}

// SetAirport makes the airport the home airport of the aircraft. It returns
// errNoSuchAirport or errNoSuchAircraft if one of them does not exist.
func (repo *aircraftRepository) SetAirport(aircraftID, airportID int64) error {
	result, err := repo.db.Exec("UPDATE aircraft SET airport_id = ? WHERE id = ?", airportID, aircraftID)
	if isForeignKeyViolation(err) {
		return errNoSuchAirport
	}
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return errNoSuchAircraft
	}
	return nil
}
