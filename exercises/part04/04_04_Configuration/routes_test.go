package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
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

// env returns a getenv function that looks variables up in a map.
func env(vars map[string]string) func(string) string {
	return func(name string) string { return vars[name] }
}

func TestDefaults(t *testing.T) {
	cfg, err := loadConfig(nil, env(nil))
	if err != nil {
		t.Fatal(err)
	}
	want := config{Env: "development", Addr: ":8080", DBPath: "database.db"}
	if cfg != want {
		t.Errorf("without variables or flags the configuration should be %+v, was %+v", want, cfg)
	}
}

func TestEnvironmentVariables(t *testing.T) {
	cfg, err := loadConfig(nil, env(map[string]string{"APP_ENV": "production", "PORT": "9000", "DATABASE_PATH": "/data/app.db"}))
	if err != nil {
		t.Fatal(err)
	}
	want := config{Env: "production", Addr: ":9000", DBPath: "/data/app.db"}
	if cfg != want {
		t.Errorf("the environment variables should give %+v, gave %+v", want, cfg)
	}
}

func TestFlagsOverrideEnvironmentVariables(t *testing.T) {
	args := []string{"-env", "staging", "-addr", "127.0.0.1:7000", "-db", "staging.db"}
	cfg, err := loadConfig(args, env(map[string]string{"APP_ENV": "production", "PORT": "9000"}))
	if err != nil {
		t.Fatal(err)
	}
	want := config{Env: "staging", Addr: "127.0.0.1:7000", DBPath: "staging.db"}
	if cfg != want {
		t.Errorf("flags should override the environment variables: want %+v, got %+v", want, cfg)
	}
}

func TestUnknownFlagIsAnError(t *testing.T) {
	if _, err := loadConfig([]string{"-colour", "blue"}, env(nil)); err == nil {
		t.Error("an unknown flag should be an error")
	}
}

func TestEnvironmentEndpoint(t *testing.T) {
	for _, name := range []string{"test", "somethingcompletelyrandom"} {
		response := send(newApplication(config{Env: name}).routes(), http.MethodGet, "/environment", nil)
		if response.Code != http.StatusOK || response.Body.String() != name {
			t.Errorf("GET /environment should return %q, returned %d %q", name, response.Code, response.Body.String())
		}
	}
}

func TestPageShowsEnvironment(t *testing.T) {
	body := page(t, newApplication(config{Env: "somethingcompletelyrandom"}).routes(), "/")
	if !strings.Contains(body, "somethingcompletelyrandom") {
		t.Error("the page should show the name of the environment")
	}
	if strings.Contains(body, "PRODUCTION") {
		t.Error("the production warning should be shown only in production")
	}

	body = page(t, newApplication(config{Env: "production"}).routes(), "/")
	if !strings.Contains(body, `<p class="warning">PRODUCTION</p>`) {
		t.Error(`in production, the page should show the banner <p class="warning">PRODUCTION</p>`)
	}
}
