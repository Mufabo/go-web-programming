package main

import (
	"database/sql"
	"errors"
)

type Account struct {
	ID      int64
	IBAN    string
	Balance int
}

var errNoSuchAccount = errors.New("no such account")

type accountRepository struct {
	db *sql.DB
}

func (repo *accountRepository) FindAll() ([]Account, error) {
	rows, err := repo.db.Query("SELECT id, iban, balance FROM account ORDER BY iban")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []Account
	for rows.Next() {
		var a Account
		if err := rows.Scan(&a.ID, &a.IBAN, &a.Balance); err != nil {
			return nil, err
		}
		accounts = append(accounts, a)
	}
	return accounts, rows.Err()
}

// AddToBalance adds amount (which may be negative) to the balance of the
// account with the given IBAN.
func (repo *accountRepository) AddToBalance(iban string, amount int) error {
	result, err := repo.db.Exec("UPDATE account SET balance = balance + ? WHERE iban = ?", amount, iban)
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return errNoSuchAccount
	}
	return nil
}
