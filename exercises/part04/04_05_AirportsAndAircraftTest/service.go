package main

import "errors"

// errDuplicateAirport is what Create returns when an airport with the
// given identifier exists already. The handler createAirport answers it
// with 400 Bad Request.
var errDuplicateAirport = errors.New("an airport with this identifier exists already")

// airportService contains the application logic for airports. The
// handlers use it instead of the repository.
type airportService struct {
	airports *airportRepository
}

// List returns all airports, each with its aircraft.
func (s *airportService) List() ([]Airport, error) {
	return s.airports.FindAll()
}

// Create adds an airport with the given identifier and name.
//
// It should return errDuplicateAirport, and add nothing, when an airport
// with the identifier exists already. That check is missing: write a test
// that shows it, and then add the check. The repository method
// ExistsByIdentifier is there for it.
func (s *airportService) Create(identifier, name string) error {
	return s.airports.Save(identifier, name)
}
