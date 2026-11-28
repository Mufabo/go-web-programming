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

// Add adds up and down to the vote counts of a joke, creating the row if the
// joke has no votes yet.
//
// The addition happens inside the statement (up = up + ...), as in the bank
// transfer of Chapter 3. Reading the counts, adding one in Go and writing
// the result back would lose votes when two people vote at the same moment:
// both would read 3, and both would write 4.
func (repo *voteRepository) Add(jokeID string, up, down int) error {
	_, err := repo.db.Exec(`
		INSERT INTO vote (joke_id, up, down) VALUES (?, ?, ?)
		ON CONFLICT (joke_id) DO UPDATE SET up = up + excluded.up, down = down + excluded.down`,
		jokeID, up, down)
	return err
}
