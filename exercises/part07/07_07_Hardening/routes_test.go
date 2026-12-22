package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// post sends the form of the notice board with the given note, and with
// the extra headers a browser would add.
func post(handler http.Handler, note string, headers map[string]string) *httptest.ResponseRecorder {
	form := url.Values{"note": {note}}
	request := httptest.NewRequest(http.MethodPost, "http://board.example/notes", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func page(handler http.Handler, headers map[string]string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodGet, "http://board.example/", nil)
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func TestPostFromAnotherSiteIsForbidden(t *testing.T) {
	forged := map[string]map[string]string{
		"with Sec-Fetch-Site: cross-site":                   {"Sec-Fetch-Site": "cross-site", "Origin": "https://attacker.example"},
		"with an Origin header of another host":             {"Origin": "https://attacker.example"},
		"with Sec-Fetch-Site: same-site (a sibling domain)": {"Sec-Fetch-Site": "same-site", "Origin": "http://other.board.example"},
	}
	for name, headers := range forged {
		handler := newApplication().routes()
		if response := post(handler, "You have won a prize", headers); response.Code != http.StatusForbidden {
			t.Errorf("a POST %s should be answered with 403 Forbidden, was %d", name, response.Code)
		}
		if body := page(handler, nil).Body.String(); strings.Contains(body, "You have won a prize") {
			t.Errorf("a POST %s must not add a note", name)
		}
	}
}

func TestPostFromTheApplicationWorks(t *testing.T) {
	own := map[string]map[string]string{
		"from the application's own form":                     {"Sec-Fetch-Site": "same-origin", "Origin": "http://board.example"},
		"without Sec-Fetch-Site and Origin, as curl sends it": {},
	}
	for name, headers := range own {
		handler := newApplication().routes()
		response := post(handler, "Sauna on Friday", headers)
		if response.Code != http.StatusSeeOther || response.Header().Get("Location") != "/" {
			t.Errorf("a POST %s should add the note and redirect to / with 303, got %d %q", name, response.Code, response.Header().Get("Location"))
		}
		if body := page(handler, nil).Body.String(); !strings.Contains(body, "Sauna on Friday") {
			t.Errorf("after a POST %s, the page should show the new note", name)
		}
	}
}

// A GET changes nothing, so it is let through wherever it comes from: a
// link to the notice board on another site must work.
func TestGetFromAnotherSiteWorks(t *testing.T) {
	handler := newApplication().routes()
	response := page(handler, map[string]string{"Sec-Fetch-Site": "cross-site"})
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "Welcome to the notice board!") {
		t.Errorf("a GET that comes from another site should show the page, got %d", response.Code)
	}
}

func TestSecurityHeaders(t *testing.T) {
	want := map[string]string{
		"Content-Security-Policy":   "default-src 'self'; frame-ancestors 'none'",
		"X-Content-Type-Options":    "nosniff",
		"Referrer-Policy":           "strict-origin-when-cross-origin",
		"Strict-Transport-Security": "max-age=31536000",
	}
	handler := newApplication().routes()
	responses := map[string]*httptest.ResponseRecorder{
		"the page":                      page(handler, nil),
		"the redirect after adding":     post(handler, "Sauna on Friday", nil),
		"the 403 of a forged POST":      post(handler, "You have won a prize", map[string]string{"Sec-Fetch-Site": "cross-site"}),
		"the 404 of an unknown address": httptest.NewRecorder(),
	}
	handler.ServeHTTP(responses["the 404 of an unknown address"], httptest.NewRequest(http.MethodGet, "http://board.example/nothing-here", nil))

	for name, response := range responses {
		for header, value := range want {
			if got := response.Header().Get(header); got != value {
				t.Errorf("%s should have the header %s: %s, got %q", name, header, value, got)
			}
		}
	}
}

// The page must work under its own Content Security Policy.
func TestPageHasNoInlineScriptOrStyle(t *testing.T) {
	body := strings.ToLower(page(newApplication().routes(), nil).Body.String())
	for _, forbidden := range []string{"<script>", "<style", "style=", "onclick=", "onsubmit="} {
		if strings.Contains(body, forbidden) {
			t.Errorf("the page contains %q, which the Content Security Policy forbids", forbidden)
		}
	}
}
