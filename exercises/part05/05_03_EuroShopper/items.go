package main

import (
	"database/sql"
)

type Item struct {
	ID    int64
	Name  string
	Price Cents
}

type itemRepository struct {
	db *sql.DB
}

func (repo *itemRepository) FindAll() ([]Item, error) {
	rows, err := repo.db.Query("SELECT id, name, price FROM item ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []Item
	for rows.Next() {
		var i Item
		if err := rows.Scan(&i.ID, &i.Name, &i.Price); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

// FindByID returns the item with the given id, or sql.ErrNoRows.
func (repo *itemRepository) FindByID(id int64) (Item, error) {
	var i Item
	err := repo.db.QueryRow("SELECT id, name, price FROM item WHERE id = ?", id).Scan(&i.ID, &i.Name, &i.Price)
	return i, err
}
