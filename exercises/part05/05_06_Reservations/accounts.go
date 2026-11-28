package main

import (
	"database/sql"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

type accountRepository struct {
	db *sql.DB
}

// Create stores a new account with a bcrypt hash of the password. An
// existing account is left as it is.
func (repo *accountRepository) Create(username, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = repo.db.Exec("INSERT OR IGNORE INTO account (username, password_hash) VALUES (?, ?)", username, hash)
	return err
}

// dummyHash is compared with the password when the username does not
// exist, so that a failed login takes as long for an unknown username as
// for a wrong password. Otherwise the answering time would tell an attacker
// which usernames exist.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("no such user"), bcrypt.DefaultCost)

// Authenticate checks a username and a password. It returns
// errInvalidCredentials if the user does not exist or the password is wrong.
func (repo *accountRepository) Authenticate(username, password string) error {
	var hash []byte
	err := repo.db.QueryRow("SELECT password_hash FROM account WHERE username = ?", username).Scan(&hash)
	if errors.Is(err, sql.ErrNoRows) {
		bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
		return errInvalidCredentials
	} else if err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword(hash, []byte(password)) != nil {
		return errInvalidCredentials
	}
	return nil
}
