package main

import (
	"database/sql"
	"errors"
)

type Vote struct {
	JokeID string
	Up     int
	Down   int
}

type voteRepository struct {
	db *sql.DB
}

// FindByJokeID returns the votes of a joke. A joke that has never been
// voted on has zero votes.
func (repo *voteRepository) FindByJokeID(jokeID string) (Vote, error) {
	vote := Vote{JokeID: jokeID}
	err := repo.db.QueryRow("SELECT up, down FROM vote WHERE joke_id = ?", jokeID).Scan(&vote.Up, &vote.Down)
	if errors.Is(err, sql.ErrNoRows) {
		return vote, nil
	}
	return vote, err
}

// Save stores the votes of a joke, replacing any earlier counts.
func (repo *voteRepository) Save(vote Vote) error {
	_, err := repo.db.Exec(`
		INSERT INTO vote (joke_id, up, down) VALUES (?, ?, ?)
		ON CONFLICT (joke_id) DO UPDATE SET up = excluded.up, down = excluded.down`,
		vote.JokeID, vote.Up, vote.Down)
	return err
}
