package main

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
func (s *airportService) Create(identifier, name string) error {
	return s.airports.Save(identifier, name)
}
