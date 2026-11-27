package main

import (
	"database/sql"
)

type Registration struct {
	Name    string `form:"name"`
	Address string `form:"address"`
	Email   string `form:"email"`
}

// Validate checks the registration. It returns an error message for every
// invalid field, keyed by the name of the form field ("name", "address",
// "email"). A valid registration gives an empty map.
//
// Write this method.
func (r Registration) Validate() map[string]string {
	return map[string]string{}
}

type registrationRepository struct {
	db *sql.DB
}

func (repo *registrationRepository) Save(r Registration) error {
	_, err := repo.db.Exec("INSERT INTO registration (name, address, email) VALUES (?, ?, ?)", r.Name, r.Address, r.Email)
	return err
}
