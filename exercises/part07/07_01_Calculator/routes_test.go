package main

// Go tests cannot run the JavaScript in a browser. These tests check that
// the page and the script are in place; try the calculator in your browser
// to see that it really works.

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func get(t *testing.T, target string) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	routes().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, target, nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("GET %s: status should be 200, was %d", target, recorder.Code)
	}
	return recorder
}

func TestScriptIsServedAsJavaScript(t *testing.T) {
	response := get(t, "/static/calculator.js")
	if ct := response.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/javascript") {
		t.Errorf("the script should be served as text/javascript, was %q", ct)
	}
}

func TestPageHasButtonsForAllOperations(t *testing.T) {
	body := get(t, "/").Body.String()
	for id, label := range map[string]string{"plus": "+", "times": "*", "minus": "-", "divide": "/"} {
		if !strings.Contains(body, `id="`+id+`">`+label+`</button>`) {
			t.Errorf(`the page should have the button <button type="button" id="%s">%s</button>`, id, label)
		}
	}
}

func TestScriptHasAllOperations(t *testing.T) {
	script := get(t, "/static/calculator.js").Body.String()
	for _, name := range []string{"minus", "divide"} {
		if !regexp.MustCompile(`function\s+` + name + `\s*\(`).MatchString(script) {
			t.Errorf("calculator.js should define a function %s", name)
		}
		if !strings.Contains(script, `getElementById("`+name+`").addEventListener("click", `+name+`)`) {
			t.Errorf(`calculator.js should register %s as the click handler of the button with the id %q`, name, name)
		}
	}
}
