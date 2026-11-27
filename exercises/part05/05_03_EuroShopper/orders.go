package main

import (
	"database/sql"
)

type Order struct {
	ID      int64
	Name    string
	Address string
}

type orderRepository struct {
	db *sql.DB
}

func (repo *orderRepository) FindAll() ([]Order, error) {
	rows, err := repo.db.Query("SELECT id, name, address FROM product_order ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []Order
	for rows.Next() {
		var o Order
		if err := rows.Scan(&o.ID, &o.Name, &o.Address); err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	return orders, rows.Err()
}

// Write a method that saves an order together with its items here.
