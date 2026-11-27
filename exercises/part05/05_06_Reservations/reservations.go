package main

// Reservation is one reservation. The dates are in the form YYYY-MM-DD,
// and both the start and the end day belong to the reservation.
type Reservation struct {
	Username string
	Start    string
	End      string
}

// Write the reservation repository here.
