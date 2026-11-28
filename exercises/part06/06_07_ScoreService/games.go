package main

import (
	"database/sql"
	"errors"
)

type Game struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type Score struct {
	ID       int64  `json:"id"`
	Game     string `json:"game"` // the name of the game
	Nickname string `json:"nickname"`
	Points   int64  `json:"points"`
}

var errDuplicate = errors.New("already exists")

type gameRepository struct{ db *sql.DB }

// Create stores a new game, or returns errDuplicate if the name is taken.
// The check and the insert are one statement, so two requests that create
// the same game at the same moment cannot both pass the check.
func (repo *gameRepository) Create(name string) (Game, error) {
	result, err := repo.db.Exec("INSERT INTO game (name) VALUES (?) ON CONFLICT (name) DO NOTHING", name)
	if err != nil {
		return Game{}, err
	}
	if n, err := result.RowsAffected(); err != nil {
		return Game{}, err
	} else if n == 0 {
		return Game{}, errDuplicate
	}
	id, err := result.LastInsertId()
	return Game{ID: id, Name: name}, err
}

func (repo *gameRepository) FindAll() ([]Game, error) {
	rows, err := repo.db.Query("SELECT id, name FROM game ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var games []Game
	for rows.Next() {
		var g Game
		if err := rows.Scan(&g.ID, &g.Name); err != nil {
			return nil, err
		}
		games = append(games, g)
	}
	return games, rows.Err()
}

// FindByName returns the game with the given name, or sql.ErrNoRows.
func (repo *gameRepository) FindByName(name string) (Game, error) {
	var g Game
	err := repo.db.QueryRow("SELECT id, name FROM game WHERE name = ?", name).Scan(&g.ID, &g.Name)
	return g, err
}

// Delete deletes a game and, through ON DELETE CASCADE, its scores.
func (repo *gameRepository) Delete(id int64) error {
	_, err := repo.db.Exec("DELETE FROM game WHERE id = ?", id)
	return err
}

type scoreRepository struct{ db *sql.DB }

func (repo *scoreRepository) Create(game Game, nickname string, points int64) (Score, error) {
	result, err := repo.db.Exec("INSERT INTO score (game_id, nickname, points) VALUES (?, ?, ?)", game.ID, nickname, points)
	if err != nil {
		return Score{}, err
	}
	id, err := result.LastInsertId()
	return Score{ID: id, Game: game.Name, Nickname: nickname, Points: points}, err
}

func (repo *scoreRepository) FindByGame(game Game) ([]Score, error) {
	rows, err := repo.db.Query("SELECT id, nickname, points FROM score WHERE game_id = ? ORDER BY id", game.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var scores []Score
	for rows.Next() {
		s := Score{Game: game.Name}
		if err := rows.Scan(&s.ID, &s.Nickname, &s.Points); err != nil {
			return nil, err
		}
		scores = append(scores, s)
	}
	return scores, rows.Err()
}

// FindByGameAndID returns a score of the game, or sql.ErrNoRows if the game
// has no score with that id.
func (repo *scoreRepository) FindByGameAndID(game Game, id int64) (Score, error) {
	s := Score{Game: game.Name}
	err := repo.db.QueryRow("SELECT id, nickname, points FROM score WHERE game_id = ? AND id = ?", game.ID, id).
		Scan(&s.ID, &s.Nickname, &s.Points)
	return s, err
}

func (repo *scoreRepository) Delete(id int64) error {
	_, err := repo.db.Exec("DELETE FROM score WHERE id = ?", id)
	return err
}
