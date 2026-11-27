package main

import (
	"context"
	"database/sql"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

// send makes a request to handler and returns the recorded response.
// If form is not nil, it is sent as the body of the request, the way a
// browser sends a submitted HTML form.
func send(handler http.Handler, method, target string, form url.Values) *httptest.ResponseRecorder {
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	request := httptest.NewRequest(method, target, body)
	if form != nil {
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

// page fetches target with GET, checks that the status is 200 and returns the body.
func page(t *testing.T, handler http.Handler, target string) string {
	t.Helper()
	response := send(handler, http.MethodGet, target, nil)
	if response.Code != http.StatusOK {
		t.Fatalf("GET %s: status should be 200, was %d", target, response.Code)
	}
	return response.Body.String()
}

// submit posts form to target and checks that the server answers with a
// redirect to redirectTo, as the POST/Redirect/GET pattern requires.
func submit(t *testing.T, handler http.Handler, target string, form url.Values, redirectTo string) {
	t.Helper()
	response := send(handler, http.MethodPost, target, form)
	if response.Code != http.StatusSeeOther && response.Code != http.StatusFound {
		t.Fatalf("POST %s: status should be a redirect (303 See Other), was %d", target, response.Code)
	}
	if location := response.Header().Get("Location"); location != redirectTo {
		t.Fatalf("POST %s: should redirect to %q, redirected to %q", target, redirectTo, location)
	}
}

// fakeJokes always tells the same joke. It satisfies jokeSource.
type fakeJokes struct{ joke Joke }

func (f fakeJokes) RandomJoke(ctx context.Context) (Joke, error) { return f.joke, nil }

func testApp(t *testing.T, joke Joke) (*sql.DB, http.Handler) {
	t.Helper()
	db, err := openDatabase(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db, newApplication(db, fakeJokes{joke}).routes()
}

func TestApplicationDoesNotUseVoteRepositoryDirectly(t *testing.T) {
	repoType := reflect.TypeFor[*voteRepository]()
	appType := reflect.TypeFor[application]()
	for i := range appType.NumField() {
		if field := appType.Field(i); field.Type == repoType {
			t.Errorf("application should not have a field of type *voteRepository (found %q): use a voteService instead", field.Name)
		}
	}
}

func TestJokeIsShown(t *testing.T) {
	_, handler := testApp(t, Joke{ID: "fire", Text: "I can make fire using two ice cubes."})
	if body := page(t, handler, "/jokes"); !strings.Contains(body, "I can make fire using two ice cubes.") {
		t.Error("GET /jokes should show the joke")
	}
}

func TestVotesAreCountedAndShown(t *testing.T) {
	db, handler := testApp(t, Joke{ID: "skeleton", Text: "Skeletons never fight: they have no guts."})
	for range 3 {
		submit(t, handler, "/jokes/skeleton/vote", url.Values{"value": {"up"}}, "/jokes")
	}
	submit(t, handler, "/jokes/skeleton/vote", url.Values{"value": {"down"}}, "/jokes")

	body := page(t, handler, "/jokes")
	if !strings.Contains(body, `<span class="up">3</span>`) || !strings.Contains(body, `<span class="down">1</span>`) {
		t.Error("the page should show 3 up votes and 1 down vote")
	}

	var up, down int
	if err := db.QueryRow("SELECT up, down FROM vote WHERE joke_id = 'skeleton'").Scan(&up, &down); err != nil {
		t.Fatal(err)
	}
	if up != 3 || down != 1 {
		t.Errorf("the database should store 3 up votes and 1 down vote, stores %d and %d", up, down)
	}
}

func TestInvalidVoteIsRejected(t *testing.T) {
	_, handler := testApp(t, Joke{ID: "x", Text: "x"})
	if code := send(handler, http.MethodPost, "/jokes/x/vote", url.Values{"value": {"sideways"}}).Code; code != http.StatusBadRequest {
		t.Errorf("a vote that is neither up nor down should be answered with 400, was %d", code)
	}
}
