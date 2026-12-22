package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
)

func testApp(t *testing.T) (*sql.DB, http.Handler) {
	t.Helper()
	db, err := openDatabase(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db, newApplication(db).routes()
}

func get(t *testing.T, handler http.Handler, target string) string {
	t.Helper()
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, target, nil))
	if recorder.Code != http.StatusOK && recorder.Code != http.StatusSeeOther {
		t.Fatalf("GET %s: unexpected status %d", target, recorder.Code)
	}
	return recorder.Body.String()
}

// insert adds a location directly to the database, past the application,
// the way the weather institute's other systems do.
func insert(t *testing.T, db *sql.DB, name string) int64 {
	t.Helper()
	result, err := db.Exec("INSERT INTO location (name, latitude, longitude) VALUES (?, 60.2, 24.9)", name)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := result.LastInsertId()
	return id
}

func TestListIsCached(t *testing.T) {
	db, handler := testApp(t)
	insert(t, db, "Kumpula")
	if body := get(t, handler, "/locations"); !strings.Contains(body, "Kumpula") {
		t.Fatal("the list should show Kumpula")
	}
	insert(t, db, "Otaniemi")
	if body := get(t, handler, "/locations"); strings.Contains(body, "Otaniemi") {
		t.Error("the list should come from the cache: a location added directly to the database should not show up yet")
	}
}

func TestSingleLocationIsCached(t *testing.T) {
	db, handler := testApp(t)
	id := insert(t, db, "Kumpula")
	target := fmt.Sprintf("/locations/%d", id)
	if body := get(t, handler, target); !strings.Contains(body, "<h2>Kumpula</h2>") {
		t.Fatal("the page should show Kumpula")
	}
	db.Exec("UPDATE location SET name = 'Porkkana' WHERE id = ?", id)
	if body := get(t, handler, target); !strings.Contains(body, "<h2>Kumpula</h2>") {
		t.Error("the location should come from the cache: a change made directly in the database should not show up yet")
	}
}

func TestAddingALocationEmptiesTheCache(t *testing.T) {
	db, handler := testApp(t)
	insert(t, db, "Kumpula")
	get(t, handler, "/locations")
	insert(t, db, "Otaniemi")

	form := url.Values{"name": {"Bamboo Forest"}, "latitude": {"35.0"}, "longitude": {"135.6"}}
	request := httptest.NewRequest(http.MethodPost, "/locations", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusSeeOther {
		t.Fatalf("POST /locations should redirect, was %d", recorder.Code)
	}

	body := get(t, handler, "/locations")
	if !strings.Contains(body, "Bamboo Forest") || !strings.Contains(body, "Otaniemi") {
		t.Error("after adding a location, the cache should be emptied, so the list shows every location in the database")
	}
}

func TestFlushCaches(t *testing.T) {
	db, handler := testApp(t)
	id := insert(t, db, "Kumpula")
	get(t, handler, "/locations")
	get(t, handler, fmt.Sprintf("/locations/%d", id))
	insert(t, db, "Otaniemi")
	db.Exec("UPDATE location SET name = 'Kumpula campus' WHERE id = ?", id)

	// A GET must not change anything, so it must not empty the cache.
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/flushcaches", nil))
	if recorder.Code != http.StatusMethodNotAllowed && recorder.Code != http.StatusNotFound {
		t.Errorf("GET /flushcaches should not be allowed (405): emptying the cache is a POST. Got %d", recorder.Code)
	}

	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/flushcaches", nil))
	if recorder.Code != http.StatusSeeOther || recorder.Header().Get("Location") != "/locations" {
		t.Fatalf("POST /flushcaches should empty the cache and redirect to /locations with 303, got %d %q", recorder.Code, recorder.Header().Get("Location"))
	}
	if body := get(t, handler, "/locations"); !strings.Contains(body, "Otaniemi") {
		t.Error("after POST /flushcaches, the list should be read from the database again")
	}
	if body := get(t, handler, fmt.Sprintf("/locations/%d", id)); !strings.Contains(body, "Kumpula campus") {
		t.Error("after POST /flushcaches, single locations should be read from the database again")
	}
}

// A location that does not exist must not be remembered as missing: the
// institute's other systems may add it a moment later.
func TestMissingLocationIsNotCached(t *testing.T) {
	db, handler := testApp(t)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/locations/7", nil))
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("GET /locations/7 should answer 404 while there is no such location, was %d", recorder.Code)
	}
	if _, err := db.Exec("INSERT INTO location (id, name, latitude, longitude) VALUES (7, 'Viikki', 60.2, 25.0)"); err != nil {
		t.Fatal(err)
	}
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/locations/7", nil))
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "<h2>Viikki</h2>") {
		t.Errorf("a location that did not exist must not be cached: once it is in the database, GET /locations/7 should show it, got status %d", recorder.Code)
	}
}

// Many requests use the service at the same time. Without a mutex around
// the cache this test fails when the race detector is on: go test -race
func TestServiceIsSafeForConcurrentUse(t *testing.T) {
	db, handler := testApp(t)
	first := insert(t, db, "Kumpula")
	second := insert(t, db, "Otaniemi")

	request := func(method, target, body string) {
		r := httptest.NewRequest(method, target, strings.NewReader(body))
		if body != "" {
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		handler.ServeHTTP(httptest.NewRecorder(), r)
	}

	var group sync.WaitGroup
	for worker := range 8 {
		group.Go(func() {
			for round := range 25 {
				request(http.MethodGet, "/locations", "")
				request(http.MethodGet, fmt.Sprintf("/locations/%d", first), "")
				request(http.MethodGet, fmt.Sprintf("/locations/%d", second), "")
				if round%5 == 0 {
					name := fmt.Sprintf("Station %d-%d", worker, round)
					request(http.MethodPost, "/locations", url.Values{"name": {name}, "latitude": {"60"}, "longitude": {"25"}}.Encode())
				}
				if round%7 == 0 {
					request(http.MethodPost, "/flushcaches", "")
				}
			}
		})
	}
	group.Wait()

	// One more location, added when everything is quiet, empties the cache.
	request(http.MethodPost, "/locations", url.Values{"name": {"Last"}, "latitude": {"60"}, "longitude": {"25"}}.Encode())
	body := get(t, handler, "/locations")
	for worker := range 8 {
		for round := 0; round < 25; round += 5 {
			if name := fmt.Sprintf("Station %d-%d", worker, round); !strings.Contains(body, name) {
				t.Fatalf("after the concurrent requests, the list should show every location that was added; %q is missing", name)
			}
		}
	}
}

func TestNameIsSafeInsideTheScript(t *testing.T) {
	db, handler := testApp(t)
	id := insert(t, db, `</script><script>alert("x")</script>`)
	body := get(t, handler, fmt.Sprintf("/locations/%d", id))
	if strings.Contains(body, `<script>alert("x")`) {
		t.Error("html/template should have escaped the name inside the script")
	}
}
