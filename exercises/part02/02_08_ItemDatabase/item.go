package main

import (
	"database/sql"
)

// Item is one row of the item table.
type Item struct {
	ID   int64
	Name string
}

// itemRepository reads and writes the item table.
type itemRepository struct {
	db *sql.DB
}

// FindAll returns all items in the order they were added.
func (repo *itemRepository) FindAll() ([]Item, error) {
	rows, err := repo.db.Query("SELECT id, name FROM item ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []Item
	for rows.Next() {
		var item Item
		if err := rows.Scan(&item.ID, &item.Name); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// Write a method Save here that inserts a new item with the given name
// into the table, like the Save method of the chapter's personRepository:
//
//	func (repo *itemRepository) Save(name string) error
