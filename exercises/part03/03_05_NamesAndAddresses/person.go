package main

type Address struct {
	ID     int64
	Street string
}

type Person struct {
	ID        int64
	FirstName string
	LastName  string
	Address   Address
}

type personRepository struct {
	db *queryLogger
}

// FindAll returns all persons with their addresses, ordered by last name
// and first name.
func (repo *personRepository) FindAll() ([]Person, error) {
	rows, err := repo.db.Query("SELECT id, first_name, last_name, address_id FROM person ORDER BY last_name, first_name, id")
	if err != nil {
		return nil, err
	}
	var persons []Person
	for rows.Next() {
		var p Person
		if err := rows.Scan(&p.ID, &p.FirstName, &p.LastName, &p.Address.ID); err != nil {
			rows.Close()
			return nil, err
		}
		persons = append(persons, p)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Fetch the address of each person.
	for i := range persons {
		address := &persons[i].Address
		err := repo.db.QueryRow("SELECT street FROM address WHERE id = ?", address.ID).Scan(&address.Street)
		if err != nil {
			return nil, err
		}
	}
	return persons, nil
}
