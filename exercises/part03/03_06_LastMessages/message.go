package main

import (
	"database/sql"
	"time"
)

type Message struct {
	ID      int64
	Content string
	Created time.Time
}

type messageRepository struct {
	db *sql.DB
}

// FindAll returns all messages in the order they were added.
func (repo *messageRepository) FindAll() ([]Message, error) {
	rows, err := repo.db.Query("SELECT id, content, created_at FROM message ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []Message
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.Content, &m.Created); err != nil {
			return nil, err
		}
		messages = append(messages, m)
	}
	return messages, rows.Err()
}

// Save stores a new message, stamped with the current time.
func (repo *messageRepository) Save(content string) error {
	_, err := repo.db.Exec("INSERT INTO message (content, created_at) VALUES (?, ?)", content, time.Now().UTC())
	return err
}
