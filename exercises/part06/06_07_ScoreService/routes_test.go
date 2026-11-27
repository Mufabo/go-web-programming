package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type api struct {
	t       *testing.T
	handler http.Handler
}

func newAPI(t *testing.T) *api {
	t.Helper()
	db, err := openDatabase(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return &api{t, newApplication(db).routes()}
}

// call sends a request with body (a JSON string, or "" for none) and
// decodes the JSON answer into out (if out is not nil).
func (a *api) call(method, target, body string, out any) *httptest.ResponseRecorder {
	a.t.Helper()
	request := httptest.NewRequest(method, target, strings.NewReader(body))
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	recorder := httptest.NewRecorder()
	a.handler.ServeHTTP(recorder, request)
	if ct := recorder.Header().Get("Content-Type"); recorder.Body.Len() > 0 && !strings.HasPrefix(ct, "application/json") {
		a.t.Errorf("%s %s: the answer should be JSON (Content-Type: application/json), was %q", method, target, ct)
	}
	if out != nil && recorder.Body.Len() > 0 {
		if err := json.Unmarshal(recorder.Body.Bytes(), out); err != nil {
			a.t.Errorf("%s %s: the answer is not valid JSON of the expected shape: %v\n%s", method, target, err, recorder.Body.String())
		}
	}
	return recorder
}

func (a *api) expectStatus(response *httptest.ResponseRecorder, want int, what string) {
	a.t.Helper()
	if response.Code != want {
		a.t.Fatalf("%s: status should be %d, was %d (%s)", what, want, response.Code, response.Body.String())
	}
}

func (a *api) createGame(name string) Game {
	a.t.Helper()
	var game Game
	response := a.call(http.MethodPost, "/games", fmt.Sprintf(`{"name": %q}`, name), &game)
	a.expectStatus(response, http.StatusCreated, "POST /games")
	if game.ID == 0 || game.Name != name {
		a.t.Fatalf("POST /games should answer with the created game with its id, got %+v", game)
	}
	return game
}

func (a *api) createScore(game, nickname string, points int) Score {
	a.t.Helper()
	var score Score
	body := fmt.Sprintf(`{"nickname": %q, "points": %d}`, nickname, points)
	response := a.call(http.MethodPost, "/games/"+game+"/scores", body, &score)
	a.expectStatus(response, http.StatusCreated, "POST /games/"+game+"/scores")
	if score.ID == 0 || score.Nickname != nickname || score.Points != int64(points) || score.Game != game {
		a.t.Fatalf("POST /games/%s/scores should answer with the created score, got %+v", game, score)
	}
	return score
}
