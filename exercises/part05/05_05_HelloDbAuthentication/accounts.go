package main

import (
	"database/sql"
	"errors"
)

type accountRepository struct {
	db *sql.DB
}

// Usernames returns the names of all accounts.
func (repo *accountRepository) Usernames() ([]string, error) {
	rows, err := repo.db.Query("SELECT username FROM account ORDER BY username")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, rows.Err()
}

// Create stores a new account.
//
// FIX ME: the password is stored as it is, in plain text.
func (repo *accountRepository) Create(username, password string) error {
	_, err := repo.db.Exec("INSERT OR IGNORE INTO account (username, password_hash) VALUES (?, ?)", username, password)
	return err
}

// Authenticate checks a username and a password. It returns
// errInvalidCredentials if the user does not exist or the password is wrong.
//
// FIX ME: this compares plain-text passwords.
func (repo *accountRepository) Authenticate(username, password string) error {
	var stored string
	err := repo.db.QueryRow("SELECT password_hash FROM account WHERE username = ?", username).Scan(&stored)
	if errors.Is(err, sql.ErrNoRows) {
		return errInvalidCredentials
	} else if err != nil {
		return err
	}
	if stored != password {
		return errInvalidCredentials
	}
	return nil
}
