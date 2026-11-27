package main

import (
	"context"
	"database/sql"
	"errors"
)

type Person struct {
	ID   int64
	Name string
}

type Account struct {
	ID         int64
	Balance    Cents
	BankName   string
	OwnerCount int
	Owners     []Person
}

var (
	errNoSuchAccount     = errors.New("no such account")
	errInsufficientFunds = errors.New("insufficient funds")
	errBalanceTooLarge   = errors.New("the balance would exceed the limit")
)

type accountRepository struct {
	db *sql.DB
}

// FindAllWithOwnerCounts returns all accounts with the name of their bank
// and the number of their owners -- all in one query.
func (repo *accountRepository) FindAllWithOwnerCounts() ([]Account, error) {
	rows, err := repo.db.Query(`
		SELECT account.id, account.balance, bank.name, COUNT(account_owner.person_id)
		FROM account
		JOIN bank ON bank.id = account.bank_id
		LEFT JOIN account_owner ON account_owner.account_id = account.id
		GROUP BY account.id
		ORDER BY account.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []Account
	for rows.Next() {
		var a Account
		if err := rows.Scan(&a.ID, &a.Balance, &a.BankName, &a.OwnerCount); err != nil {
			return nil, err
		}
		accounts = append(accounts, a)
	}
	return accounts, rows.Err()
}

// FindByID returns one account with the name of its bank and its owners.
func (repo *accountRepository) FindByID(id int64) (Account, error) {
	var a Account
	err := repo.db.QueryRow(`
		SELECT account.id, account.balance, bank.name
		FROM account JOIN bank ON bank.id = account.bank_id
		WHERE account.id = ?`, id).Scan(&a.ID, &a.Balance, &a.BankName)
	if err != nil {
		return Account{}, err
	}

	rows, err := repo.db.Query(`
		SELECT person.id, person.name
		FROM person JOIN account_owner ON account_owner.person_id = person.id
		WHERE account_owner.account_id = ?
		ORDER BY person.name`, id)
	if err != nil {
		return Account{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var p Person
		if err := rows.Scan(&p.ID, &p.Name); err != nil {
			return Account{}, err
		}
		a.Owners = append(a.Owners, p)
	}
	a.OwnerCount = len(a.Owners)
	return a, rows.Err()
}

func (repo *accountRepository) Save(bankID int64) error {
	_, err := repo.db.Exec("INSERT INTO account (bank_id) VALUES (?)", bankID)
	return err
}

// AddOwner makes a person an owner of an account. Adding the same owner
// twice does nothing.
func (repo *accountRepository) AddOwner(accountID, personID int64) error {
	_, err := repo.db.Exec("INSERT OR IGNORE INTO account_owner (account_id, person_id) VALUES (?, ?)", accountID, personID)
	return err
}

func (repo *accountRepository) Deposit(id int64, amount Cents) error {
	return credit(context.Background(), repo.db, id, amount)
}

// execQuerier is what *sql.DB and *sql.Tx have in common, so that credit
// works both on its own and inside a transaction.
type execQuerier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// credit adds amount (at most maxCents) to the balance of an account,
// unless the balance would then exceed maxCents. As with the withdrawal,
// the condition is part of the UPDATE itself.
func credit(ctx context.Context, q execQuerier, id int64, amount Cents) error {
	result, err := q.ExecContext(ctx,
		"UPDATE account SET balance = balance + ? WHERE id = ? AND balance <= ?", amount, id, maxCents-amount)
	if err := checkOneRow(result, err); !errors.Is(err, errNoSuchAccount) {
		return err // nil on success, or a database error
	}
	// No row changed: either the account is missing, or it is too full.
	var exists bool
	if err := q.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM account WHERE id = ?)", id).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return errNoSuchAccount
	}
	return errBalanceTooLarge
}

// Transfer moves amount from one account to another. Both updates happen
// in one transaction: either both succeed, or neither does.
func (repo *accountRepository) Transfer(ctx context.Context, fromID, toID int64, amount Cents) error {
	tx, err := repo.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	// Rollback does nothing if the transaction has been committed, so
	// deferring it undoes the transaction on every early return.
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx,
		"UPDATE account SET balance = balance - ? WHERE id = ? AND balance >= ?", amount, fromID, amount)
	if err := checkOneRow(result, err); errors.Is(err, errNoSuchAccount) {
		return errInsufficientFunds // the account is missing or does not have enough money
	} else if err != nil {
		return err
	}

	// If the deposit fails -- no such account, or a balance over the
	// limit -- the early return rolls back the withdrawal above.
	if err := credit(ctx, tx, toID, amount); err != nil {
		return err
	}

	return tx.Commit()
}

// checkOneRow turns the result of an UPDATE into an error unless exactly
// one row was changed.
func checkOneRow(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return errNoSuchAccount
	}
	return nil
}

type personRepository struct {
	db *sql.DB
}

// FindNotOwners returns the persons who do not own the given account.
func (repo *personRepository) FindNotOwners(accountID int64) ([]Person, error) {
	rows, err := repo.db.Query(`
		SELECT id, name FROM person
		WHERE id NOT IN (SELECT person_id FROM account_owner WHERE account_id = ?)
		ORDER BY name`, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var persons []Person
	for rows.Next() {
		var p Person
		if err := rows.Scan(&p.ID, &p.Name); err != nil {
			return nil, err
		}
		persons = append(persons, p)
	}
	return persons, rows.Err()
}
