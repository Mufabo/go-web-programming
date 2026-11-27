package main

import (
	"database/sql"
)

type Actor struct {
	ID     int64
	Name   string
	Movies []Movie
}

type Movie struct {
	ID      int64
	Name    string
	Minutes int
	Actors  []Actor
}

type actorRepository struct{ db *sql.DB }

// FindAll returns all actors with the movies they appear in.
func (repo *actorRepository) FindAll() ([]Actor, error) {
	actors, err := queryActors(repo.db, "SELECT id, name FROM actor ORDER BY name")
	if err != nil {
		return nil, err
	}
	byID := map[int64]*Actor{}
	for i := range actors {
		byID[actors[i].ID] = &actors[i]
	}
	rows, err := repo.db.Query(`SELECT movie_actor.actor_id, movie.id, movie.name, movie.length_minutes
		FROM movie JOIN movie_actor ON movie_actor.movie_id = movie.id ORDER BY movie.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var actorID int64
		var m Movie
		if err := rows.Scan(&actorID, &m.ID, &m.Name, &m.Minutes); err != nil {
			return nil, err
		}
		if a := byID[actorID]; a != nil {
			a.Movies = append(a.Movies, m)
		}
	}
	return actors, rows.Err()
}

// FindByID returns one actor with the movies they appear in.
func (repo *actorRepository) FindByID(id int64) (Actor, error) {
	var a Actor
	if err := repo.db.QueryRow("SELECT id, name FROM actor WHERE id = ?", id).Scan(&a.ID, &a.Name); err != nil {
		return Actor{}, err
	}
	movies, err := queryMovies(repo.db, `SELECT movie.id, movie.name, movie.length_minutes
		FROM movie JOIN movie_actor ON movie_actor.movie_id = movie.id
		WHERE movie_actor.actor_id = ? ORDER BY movie.name`, id)
	a.Movies = movies
	return a, err
}

func (repo *actorRepository) Save(name string) error {
	_, err := repo.db.Exec("INSERT INTO actor (name) VALUES (?)", name)
	return err
}

func (repo *actorRepository) Delete(id int64) error {
	_, err := repo.db.Exec("DELETE FROM actor WHERE id = ?", id)
	return err
}

type movieRepository struct{ db *sql.DB }

// FindAll returns all movies with their actors.
func (repo *movieRepository) FindAll() ([]Movie, error) {
	movies, err := queryMovies(repo.db, "SELECT id, name, length_minutes FROM movie ORDER BY name")
	if err != nil {
		return nil, err
	}
	byID := map[int64]*Movie{}
	for i := range movies {
		byID[movies[i].ID] = &movies[i]
	}
	rows, err := repo.db.Query(`SELECT movie_actor.movie_id, actor.id, actor.name
		FROM actor JOIN movie_actor ON movie_actor.actor_id = actor.id ORDER BY actor.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var movieID int64
		var a Actor
		if err := rows.Scan(&movieID, &a.ID, &a.Name); err != nil {
			return nil, err
		}
		if m := byID[movieID]; m != nil {
			m.Actors = append(m.Actors, a)
		}
	}
	return movies, rows.Err()
}

// FindWithoutActor returns the movies the actor does not appear in.
func (repo *movieRepository) FindWithoutActor(actorID int64) ([]Movie, error) {
	return queryMovies(repo.db, `SELECT id, name, length_minutes FROM movie
		WHERE id NOT IN (SELECT movie_id FROM movie_actor WHERE actor_id = ?) ORDER BY name`, actorID)
}

func (repo *movieRepository) Save(name string, minutes int) error {
	_, err := repo.db.Exec("INSERT INTO movie (name, length_minutes) VALUES (?, ?)", name, minutes)
	return err
}

func (repo *movieRepository) Delete(id int64) error {
	_, err := repo.db.Exec("DELETE FROM movie WHERE id = ?", id)
	return err
}

func (repo *movieRepository) AddActor(movieID, actorID int64) error {
	_, err := repo.db.Exec("INSERT OR IGNORE INTO movie_actor (movie_id, actor_id) VALUES (?, ?)", movieID, actorID)
	return err
}

func queryActors(db *sql.DB, query string, args ...any) ([]Actor, error) {
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var actors []Actor
	for rows.Next() {
		var a Actor
		if err := rows.Scan(&a.ID, &a.Name); err != nil {
			return nil, err
		}
		actors = append(actors, a)
	}
	return actors, rows.Err()
}

func queryMovies(db *sql.DB, query string, args ...any) ([]Movie, error) {
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var movies []Movie
	for rows.Next() {
		var m Movie
		if err := rows.Scan(&m.ID, &m.Name, &m.Minutes); err != nil {
			return nil, err
		}
		movies = append(movies, m)
	}
	return movies, rows.Err()
}
