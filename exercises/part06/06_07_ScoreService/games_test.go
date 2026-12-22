package main

import (
	"net/http"
	"slices"
	"strings"
	"testing"
)

func TestCreateAndGetGame(t *testing.T) {
	a := newAPI(t)
	response := a.call(http.MethodPost, "/games", `{"name": "Space Invaders"}`, nil)
	a.expectStatus(response, http.StatusCreated, "POST /games")
	if location := response.Header().Get("Location"); location != "/games/Space%20Invaders" {
		t.Errorf("the Location header should be the address of the new game, /games/Space%%20Invaders; was %q", location)
	}

	var game Game
	a.expectStatus(a.call(http.MethodGet, "/games/Space%20Invaders", "", &game), http.StatusOK, "GET /games/{name}")
	if game.Name != "Space Invaders" || game.ID == 0 {
		t.Errorf("GET /games/Space%%20Invaders should return the game, got %+v", game)
	}
}

func TestListGames(t *testing.T) {
	a := newAPI(t)
	var games []Game
	response := a.call(http.MethodGet, "/games", "", &games)
	a.expectStatus(response, http.StatusOK, "GET /games")
	if strings.TrimSpace(response.Body.String()) != "[]" {
		t.Errorf("with no games, GET /games should return an empty JSON array [], returned %s", response.Body.String())
	}
	tetris, pong := a.createGame("tetris"), a.createGame("pong")
	a.call(http.MethodGet, "/games", "", &games)
	if len(games) != 2 || !slices.Contains(games, tetris) || !slices.Contains(games, pong) {
		t.Errorf("GET /games should list both games, got %+v", games)
	}
}

func TestDeleteGame(t *testing.T) {
	a := newAPI(t)
	game := a.createGame("doomed")
	a.createScore("doomed", "player", 10)
	var deleted Game
	a.expectStatus(a.call(http.MethodDelete, "/games/doomed", "", &deleted), http.StatusOK, "DELETE /games/{name}")
	if deleted != game {
		t.Errorf("DELETE should answer with the deleted game %+v, got %+v", game, deleted)
	}
	a.expectStatus(a.call(http.MethodGet, "/games/doomed", "", nil), http.StatusNotFound, "GET of a deleted game")
	a.expectStatus(a.call(http.MethodDelete, "/games/doomed", "", nil), http.StatusNotFound, "DELETE of a missing game")
}

func TestInvalidGames(t *testing.T) {
	a := newAPI(t)
	a.createGame("chess")
	cases := []struct {
		body   string
		status int
	}{
		// The name is taken.
		{`{"name": "chess"}`, http.StatusConflict},
		// Well-formed JSON of the right shape that fails validation: 422.
		{`{"name": ""}`, http.StatusUnprocessableEntity},
		{`{}`, http.StatusUnprocessableEntity},
		// A body that readJSON does not accept: 400.
		{`{"name": "go", "colour": "black"}`, http.StatusBadRequest},
		{`not json`, http.StatusBadRequest},
	}
	for _, c := range cases {
		var body map[string]string
		response := a.call(http.MethodPost, "/games", c.body, &body)
		if response.Code != c.status {
			t.Errorf("POST /games with %s should be answered with %d, was %d", c.body, c.status, response.Code)
		}
		if body["error"] == "" {
			t.Errorf("POST /games with %s should answer with a JSON object with an error message, got %s", c.body, response.Body.String())
		}
	}
}
