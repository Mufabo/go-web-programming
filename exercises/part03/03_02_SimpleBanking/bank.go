package main

import (
	"database/sql"
	"errors"
)

type Client struct {
	ID   int64
	Name string
}

type Account struct {
	ID      int64
	IBAN    string
	Balance int
}

// AccountRow is one row of the table on the page: an account together
// with the name of the client who owns it.
type AccountRow struct {
	ClientName string
	IBAN       string
	Balance    int
}

type clientRepository struct {
	db *sql.DB
}

// FindOrCreate returns the client with the given name, creating it first
// if there is none.
func (repo *clientRepository) FindOrCreate(name string) (Client, error) {
	client := Client{Name: name}
	err := repo.db.QueryRow("SELECT id FROM client WHERE name = ?", name).Scan(&client.ID)
	if errors.Is(err, sql.ErrNoRows) {
		result, err := repo.db.Exec("INSERT INTO client (name) VALUES (?)", name)
		if err != nil {
			return Client{}, err
		}
		client.ID, err = result.LastInsertId()
		return client, err
	}
	return client, err
}

type accountRepository struct {
	db *sql.DB
}

// FindOrCreate returns the account with the given IBAN, creating it first
// with a balance of 100 if there is none.
//
// Notice that the new account is inserted without a client. If you declare
// account.client_id NOT NULL, this INSERT fails until you change the method
// so that it also stores the client; see the exercise text.
func (repo *accountRepository) FindOrCreate(iban string) (Account, error) {
	account := Account{IBAN: iban}
	err := repo.db.QueryRow("SELECT id, balance FROM account WHERE iban = ?", iban).Scan(&account.ID, &account.Balance)
	if errors.Is(err, sql.ErrNoRows) {
		account.Balance = 100
		result, err := repo.db.Exec("INSERT INTO account (iban, balance) VALUES (?, ?)", iban, account.Balance)
		if err != nil {
			return Account{}, err
		}
		account.ID, err = result.LastInsertId()
		return account, err
	}
	return account, err
}

// FindAllWithClients returns every account together with the name of its
// client, ordered by client name and IBAN.
//
// Write this method: use one query that joins the account and client tables.
func (repo *accountRepository) FindAllWithClients() ([]AccountRow, error) {
	return nil, nil
}
