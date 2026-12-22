package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"
)

const testDelay = 300 * time.Millisecond

func post(handler http.Handler, content string) *httptest.ResponseRecorder {
	form := url.Values{"content": {content}}
	request := httptest.NewRequest(http.MethodPost, "/calculations", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func get(handler http.Handler, target string) string {
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, target, nil))
	return recorder.Body.String()
}

func TestCreateAnswersRightAway(t *testing.T) {
	app := newApplication(testDelay)
	handler := app.routes()
	defer app.waitForBackgroundWork()

	start := time.Now()
	response := post(handler, "1 2 3")
	if took := time.Since(start); took >= testDelay/2 {
		t.Fatalf("POST /calculations took %v: the calculation should run in the background, and the user should be redirected right away", took)
	}
	if response.Code != http.StatusSeeOther || response.Header().Get("Location") != "/calculations/1" {
		t.Fatalf("POST /calculations should redirect to /calculations/1, got %d %q", response.Code, response.Header().Get("Location"))
	}
	if body := get(handler, "/calculations/1"); !strings.Contains(body, `<span id="status">PROCESSING</span>`) {
		t.Error("right after the redirect, the calculation should still be PROCESSING")
	}
}

func TestCalculationFinishesInTheBackground(t *testing.T) {
	app := newApplication(testDelay)
	handler := app.routes()
	post(handler, "1 2 3")
	post(handler, "10 x")

	app.waitForBackgroundWork()
	body := get(handler, "/calculations/1")
	if !strings.Contains(body, `<span id="status">DONE</span>`) || !strings.Contains(body, `<span id="result">6</span>`) {
		t.Errorf("after the background work is done, calculation 1 should be DONE with result 6, the page was:\n%s", body)
	}
	if body := get(handler, "/calculations/2"); !strings.Contains(body, `<span id="status">FAILED</span>`) {
		t.Error(`"10 x" is not a list of numbers, so calculation 2 should be FAILED`)
	}
}

func TestCalculationsRunAtTheSameTime(t *testing.T) {
	app := newApplication(testDelay)
	handler := app.routes()
	start := time.Now()
	for range 5 {
		post(handler, "1 1")
	}
	app.waitForBackgroundWork()
	if took := time.Since(start); took >= 3*testDelay {
		t.Errorf("five calculations took %v: each should run in a goroutine of its own, side by side", took)
	}
	for _, id := range []string{"1", "5"} {
		if body := get(handler, "/calculations/"+id); !strings.Contains(body, `<span id="result">2</span>`) {
			t.Errorf("calculation %s should be done with result 2", id)
		}
	}
}

// Part 2: the work is limited to maxRunning calculations at a time.
func TestAtMostMaxRunningCalculationsWorkAtOnce(t *testing.T) {
	app := newApplication(testDelay / 3)
	handler := app.routes()
	const count = 3 * maxRunning
	for range count {
		post(handler, "2 3")
	}
	app.waitForBackgroundWork()

	if peak := app.peakRunning(); peak > maxRunning {
		t.Errorf("%d calculations were doing their slow work at the same moment: at most maxRunning (%d) may", peak, maxRunning)
	} else if peak < 2 {
		t.Errorf("at most %d calculation was working at a time: up to maxRunning (%d) should run side by side", peak, maxRunning)
	}
	for _, id := range []string{"1", strconv.Itoa(count)} {
		if body := get(handler, "/calculations/"+id); !strings.Contains(body, `<span id="result">5</span>`) {
			t.Errorf("calculation %s should be done with result 5: the calculations that had to wait must still be processed", id)
		}
	}
}
