package main

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestCreateGetAndListScores(t *testing.T) {
	a := newAPI(t)
	a.createGame("pacman")
	first := a.createScore("pacman", "inky", 3333)
	second := a.createScore("pacman", "blinky", 9999)

	var got Score
	a.expectStatus(a.call(http.MethodGet, fmt.Sprintf("/games/pacman/scores/%d", second.ID), "", &got), http.StatusOK, "GET a score")
	if got != second {
		t.Errorf("GET /games/pacman/scores/%d should return %+v, got %+v", second.ID, second, got)
	}

	var scores []Score
	a.expectStatus(a.call(http.MethodGet, "/games/pacman/scores", "", &scores), http.StatusOK, "GET /games/{name}/scores")
	if len(scores) != 2 || scores[0] != first || scores[1] != second {
		t.Errorf("GET /games/pacman/scores should list both scores, got %+v", scores)
	}
}

func TestScoresBelongToTheirGame(t *testing.T) {
	a := newAPI(t)
	a.createGame("a")
	a.createGame("b")
	score := a.createScore("a", "player", 1)
	a.expectStatus(a.call(http.MethodGet, fmt.Sprintf("/games/b/scores/%d", score.ID), "", nil), http.StatusNotFound, "GET a score through another game")

	var empty []Score
	if response := a.call(http.MethodGet, "/games/b/scores", "", &empty); strings.TrimSpace(response.Body.String()) != "[]" {
		t.Errorf("a game without scores should list an empty array [], got %s", response.Body.String())
	}
	a.expectStatus(a.call(http.MethodGet, "/games/nonexistent/scores", "", nil), http.StatusNotFound, "scores of a missing game")
	a.expectStatus(a.call(http.MethodPost, "/games/nonexistent/scores", `{"nickname": "x", "points": 1}`, nil), http.StatusNotFound, "a score for a missing game")
}

func TestDeleteScores(t *testing.T) {
	a := newAPI(t)
	a.createGame("galaga")
	var ids []int64
	for i := range 4 {
		ids = append(ids, a.createScore("galaga", fmt.Sprint("p", i), i*100).ID)
	}

	var deleted Score
	a.expectStatus(a.call(http.MethodDelete, fmt.Sprintf("/games/galaga/scores/%d", ids[1]), "", &deleted), http.StatusOK, "DELETE a score")
	if deleted.ID != ids[1] || deleted.Nickname != "p1" {
		t.Errorf("DELETE should answer with the deleted score, got %+v", deleted)
	}

	var scores []Score
	a.call(http.MethodGet, "/games/galaga/scores", "", &scores)
	if len(scores) != 3 {
		t.Errorf("after deleting one of four scores, three should remain; found %d", len(scores))
	}
	for _, s := range scores {
		if s.ID == ids[1] {
			t.Error("the deleted score should not be listed")
		}
	}
	a.expectStatus(a.call(http.MethodDelete, fmt.Sprintf("/games/galaga/scores/%d", ids[1]), "", nil), http.StatusNotFound, "DELETE of a deleted score")
}

func TestInvalidScores(t *testing.T) {
	a := newAPI(t)
	a.createGame("snake")
	cases := []struct {
		body   string
		status int
	}{
		// Well-formed JSON of the right shape that fails validation: 422.
		{`{"nickname": "", "points": 5}`, http.StatusUnprocessableEntity},
		{`{"points": 5}`, http.StatusUnprocessableEntity},
		// A body that readJSON does not accept: 400.
		{`{"nickname": "x", "points": "many"}`, http.StatusBadRequest},
		{`{"nickname": "x", "points": 5, "cheat": true}`, http.StatusBadRequest},
	}
	for _, c := range cases {
		var body map[string]string
		response := a.call(http.MethodPost, "/games/snake/scores", c.body, &body)
		if response.Code != c.status {
			t.Errorf("POST /games/snake/scores with %s should be answered with %d, was %d", c.body, c.status, response.Code)
		}
		if body["error"] == "" {
			t.Errorf("POST /games/snake/scores with %s should answer with a JSON object with an error message, got %s", c.body, response.Body.String())
		}
	}
	a.expectStatus(a.call(http.MethodGet, "/games/snake/scores/first", "", nil), http.StatusNotFound, "GET a score whose id is not a number")
}
