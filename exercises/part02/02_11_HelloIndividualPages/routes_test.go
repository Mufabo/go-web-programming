package main

import (
	"crypto/rand"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"sync"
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

// linkTo finds the address of the link whose text is name on the list page.
func linkTo(t *testing.T, handler http.Handler, name string) string {
	t.Helper()
	body := page(t, handler, "/")
	match := regexp.MustCompile(`<a href="(/[^"]+)">` + regexp.QuoteMeta(name) + `</a>`).FindStringSubmatch(body)
	if match == nil {
		t.Fatalf("the list page should contain a link to %q", name)
	}
	return match[1]
}

func TestEachItemHasItsOwnPage(t *testing.T) {
	handler := newApplication().routes()
	var items []Item
	for range 4 {
		item := Item{Name: "NAME-" + rand.Text(), Type: "TYPE-" + rand.Text()}
		submit(t, handler, "/", url.Values{"name": {item.Name}, "type": {item.Type}}, "/")
		items = append(items, item)
	}

	for _, item := range items {
		body := page(t, handler, linkTo(t, handler, item.Name))
		if !strings.Contains(body, item.Name) || !strings.Contains(body, item.Type) {
			t.Errorf("the page of %q should show its name and type", item.Name)
		}
		for _, other := range items {
			if other != item && strings.Contains(body, other.Name) {
				t.Errorf("the page of %q should not show %q", item.Name, other.Name)
			}
		}
	}
}

func TestWizardHatHasAPage(t *testing.T) {
	handler := newApplication().routes()
	if body := page(t, handler, linkTo(t, handler, "Wizard hat")); !strings.Contains(body, "pointy") {
		t.Error("the page of the wizard hat should show its type, pointy")
	}
}

func TestUnknownItemIsNotFound(t *testing.T) {
	if code := send(newApplication().routes(), http.MethodGet, "/no-such-item", nil).Code; code != http.StatusNotFound {
		t.Errorf("GET /no-such-item: status should be 404, was %d", code)
	}
}

// The server runs handlers at the same time, in different goroutines. This
// test makes many requests at once. Run it with "go test -race": Go then
// reports every place where the slice of items is used without the mutex.
func TestRequestsAtTheSameTime(t *testing.T) {
	handler := newApplication().routes()
	wizardHat := linkTo(t, handler, "Wizard hat")

	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			send(handler, http.MethodPost, "/", url.Values{"name": {fmt.Sprintf("hat-%02d", i)}, "type": {"busy"}})
			send(handler, http.MethodGet, wizardHat, nil)
		})
	}
	wg.Wait()

	if body := page(t, handler, wizardHat); !strings.Contains(body, "pointy") {
		t.Error("the page of the wizard hat should still show its type, pointy")
	}

	body := page(t, handler, "/")
	for i := range 20 {
		if want := fmt.Sprintf("hat-%02d", i); !strings.Contains(body, want) {
			t.Errorf("the page should show %q, which was added while other requests were running", want)
		}
	}
}
