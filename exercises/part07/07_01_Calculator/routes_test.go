package main

// Go tests cannot run the JavaScript in a browser. These tests read the page
// and the script as text and check that the parts the exercise asks for are
// in place. Quote style and spacing do not matter. Try the calculator in
// your browser to see that it really works.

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

// q matches the quote around a JavaScript string: ", ' or `.
const q = "[\"'`]"

var comments = regexp.MustCompile(`(?s:/\*.*?\*/)|(?m:(^|\s)//.*$)`)

// script returns calculator.js without its comments.
func script(t *testing.T) string {
	t.Helper()
	return comments.ReplaceAllString(get(t, "/static/calculator.js").Body.String(), "$1")
}

func matches(text, pattern string) bool {
	return regexp.MustCompile(pattern).MatchString(text)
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
		button := `<button\b[^>]*\bid\s*=\s*["']?` + id + `["']?(\s[^>]*)?>\s*` + regexp.QuoteMeta(label) + `\s*</button>`
		if !matches(body, button) {
			t.Errorf(`the page should have the button <button type="button" id="%s">%s</button>`, id, label)
		}
	}
}

func TestScriptHasAllOperations(t *testing.T) {
	script := script(t)
	for _, name := range []string{"minus", "divide"} {
		declared := `function\s+` + name + `\s*\(`
		assigned := `\b(const|let|var)\s+` + name + `\s*=\s*(function\b|\(|\w+\s*=>)`
		if !matches(script, declared) && !matches(script, assigned) {
			t.Errorf("calculator.js should define a function called %s", name)
			continue
		}
		if matches(script, `\b`+name+`\s*(=\s*(function\s*)?)?\([^)]*\)\s*(=>\s*)?\{\s*\}`) {
			t.Errorf("the function %s is empty: it should show the result", name)
		}
		if !matches(script, `getElementById\(\s*`+q+name+q+`\s*\)`) && !matches(script, `querySelector\(\s*`+q+`#`+name+q+`\s*\)`) {
			t.Errorf(`calculator.js should find the button with document.getElementById("%s")`, name)
		}
		if !matches(script, `addEventListener\(\s*`+q+`click`+q+`\s*,[^;\n]*\b`+name+`\b`) {
			t.Errorf(`calculator.js should register %s as a click handler: addEventListener("click", %s)`, name, name)
		}
	}
	// An operator between two values, such as a - b or f(x) / f(y).
	for operator, name := range map[string]string{"-": "minus", "/": "divide"} {
		if !matches(script, `[\w)\]]\s*`+operator+`\s*[\w(]`) {
			t.Errorf("calculator.js never uses the operator %s: what does %s calculate?", operator, name)
		}
	}
}
