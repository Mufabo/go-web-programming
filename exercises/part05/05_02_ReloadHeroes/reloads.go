package main

import (
	"database/sql"
)

type ReloadStatus struct {
	Name    string
	Reloads int
}

type reloadRepository struct {
	db *sql.DB
}

// FindAll returns every reload status in no particular order.
func (repo *reloadRepository) FindAll() ([]ReloadStatus, error) {
	rows, err := repo.db.Query("SELECT name, reloads FROM reload_status")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var statuses []ReloadStatus
	for rows.Next() {
		var s ReloadStatus
		if err := rows.Scan(&s.Name, &s.Reloads); err != nil {
			return nil, err
		}
		statuses = append(statuses, s)
	}
	return statuses, rows.Err()
}
