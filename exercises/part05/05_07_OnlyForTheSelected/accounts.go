package main

import (
	"database/sql"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

type accountRepository struct {
	db *sql.DB
}

// Create stores a new account with the given authorities. An existing
// account is left as it is.
func (repo *accountRepository) Create(username, password string, authorities ...string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	result, err := repo.db.Exec("INSERT OR IGNORE INTO account (username, password_hash) VALUES (?, ?)", username, hash)
	if err != nil {
		return err
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return nil // the account existed already
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	for _, authority := range authorities {
		if _, err := repo.db.Exec("INSERT INTO account_authority (account_id, authority) VALUES (?, ?)", id, authority); err != nil {
			return err
		}
	}
	return nil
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

// Authorities returns the authorities of the user, such as ["USER", "ADMIN"].
func (repo *accountRepository) Authorities(username string) ([]string, error) {
	rows, err := repo.db.Query(`SELECT account_authority.authority
		FROM account_authority JOIN account ON account.id = account_authority.account_id
		WHERE account.username = ? ORDER BY account_authority.authority`, username)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var authorities []string
	for rows.Next() {
		var a string
		if err := rows.Scan(&a); err != nil {
			return nil, err
		}
		authorities = append(authorities, a)
	}
	return authorities, rows.Err()
}
