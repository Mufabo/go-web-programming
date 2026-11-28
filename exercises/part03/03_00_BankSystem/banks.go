package main

import (
	"database/sql"
)

type Bank struct {
	ID       int64
	Name     string
	Branches []Branch
}

type Branch struct {
	ID      int64
	Address string
}

type bankRepository struct {
	db *sql.DB
}

// FindPage returns one page of banks, ordered by name. Pages are numbered
// from 0, and each has size banks.
func (repo *bankRepository) FindPage(page, size int) ([]Bank, error) {
	rows, err := repo.db.Query("SELECT id, name FROM bank ORDER BY name LIMIT ? OFFSET ?", size, page*size)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var banks []Bank
	for rows.Next() {
		var b Bank
		if err := rows.Scan(&b.ID, &b.Name); err != nil {
			return nil, err
		}
		banks = append(banks, b)
	}
	return banks, rows.Err()
}

// FindByID returns one bank together with its branches.
func (repo *bankRepository) FindByID(id int64) (Bank, error) {
	var b Bank
	if err := repo.db.QueryRow("SELECT id, name FROM bank WHERE id = ?", id).Scan(&b.ID, &b.Name); err != nil {
		return Bank{}, err
	}

	rows, err := repo.db.Query("SELECT id, address FROM branch WHERE bank_id = ? ORDER BY address", id)
	if err != nil {
		return Bank{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var br Branch
		if err := rows.Scan(&br.ID, &br.Address); err != nil {
			return Bank{}, err
		}
		b.Branches = append(b.Branches, br)
	}
	return b, rows.Err()
}

// FindAll returns all banks ordered by name. In SQLite, LIMIT -1 means
// "no limit".
func (repo *bankRepository) FindAll() ([]Bank, error) {
	return repo.FindPage(0, -1)
}

func (repo *bankRepository) Save(name string) error {
	_, err := repo.db.Exec("INSERT INTO bank (name) VALUES (?)", name)
	return err
}

// AddBranch adds a branch to the bank with the given id. The foreign key
// branch.bank_id makes the database reject a bank that does not exist;
// AddBranch reports that as errNoSuchBank.
func (repo *bankRepository) AddBranch(bankID int64, address string) error {
	_, err := repo.db.Exec("INSERT INTO branch (address, bank_id) VALUES (?, ?)", address, bankID)
	if isForeignKeyViolation(err) {
		return errNoSuchBank
	}
	return err
}
