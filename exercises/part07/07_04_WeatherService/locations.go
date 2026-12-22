package main

import (
	"database/sql"
)

type Location struct {
	ID        int64
	Name      string
	Latitude  float64
	Longitude float64
}

type locationRepository struct {
	db *sql.DB
}

func (repo *locationRepository) FindAll() ([]Location, error) {
	rows, err := repo.db.Query("SELECT id, name, latitude, longitude FROM location ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var locations []Location
	for rows.Next() {
		var l Location
		if err := rows.Scan(&l.ID, &l.Name, &l.Latitude, &l.Longitude); err != nil {
			return nil, err
		}
		locations = append(locations, l)
	}
	return locations, rows.Err()
}

// FindByID returns one location, or sql.ErrNoRows.
func (repo *locationRepository) FindByID(id int64) (Location, error) {
	var l Location
	err := repo.db.QueryRow("SELECT id, name, latitude, longitude FROM location WHERE id = ?", id).
		Scan(&l.ID, &l.Name, &l.Latitude, &l.Longitude)
	return l, err
}

func (repo *locationRepository) Save(l Location) error {
	_, err := repo.db.Exec("INSERT INTO location (name, latitude, longitude) VALUES (?, ?, ?)", l.Name, l.Latitude, l.Longitude)
	return err
}

// locationService is used by the handlers. Add the cache here. If the cache
// has maps, remember that a map must be made before anything is stored in
// it: newApplication in routes.go creates the service.
type locationService struct {
	locations *locationRepository
}

// List returns all locations.
func (s *locationService) List() ([]Location, error) {
	return s.locations.FindAll()
}

// Get returns one location, or sql.ErrNoRows.
func (s *locationService) Get(id int64) (Location, error) {
	return s.locations.FindByID(id)
}

// Add stores a new location.
func (s *locationService) Add(l Location) error {
	return s.locations.Save(l)
}

// Flush empties the cache, so that the next requests read the database.
func (s *locationService) Flush() {
}
