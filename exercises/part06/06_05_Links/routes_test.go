package main

import (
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

func TestLinkHasFormTags(t *testing.T) {
	linkType := reflect.TypeFor[Link]()
	for field, tag := range map[string]string{"Title": "title", "Description": "description", "URL": "url"} {
		f, ok := linkType.FieldByName(field)
		if !ok {
			t.Fatalf("Link should have a field %s", field)
		}
		if got := f.Tag.Get("form"); got != tag {
			t.Errorf("the field %s should have the tag form:%q, has %q", field, tag, got)
		}
	}
}

func TestBindFormFillsALink(t *testing.T) {
	form := url.Values{"title": {" Go "}, "description": {"The language"}, "url": {"https://go.dev"}}
	request := httptest.NewRequest(http.MethodPost, "/links", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	var link Link
	if err := bindForm(request, &link); err != nil {
		t.Fatal(err)
	}
	if link != (Link{"Go", "The language", "https://go.dev"}) {
		t.Errorf("bindForm should fill every field of Link from the form, got %+v", link)
	}
}

func TestAddedLinkIsListed(t *testing.T) {
	handler := newApplication().routes()
	submit(t, handler, "/links", url.Values{"title": {"MDN"}, "description": {"Web docs"}, "url": {"https://developer.mozilla.org"}}, "/links")
	body := page(t, handler, "/links")
	if !strings.Contains(body, `<a href="https://developer.mozilla.org">MDN</a>`) || !strings.Contains(body, "<p>Web docs</p>") {
		t.Error("the new link should be listed with its title, address and description")
	}
}

func TestJavaScriptLinksAreNeutralised(t *testing.T) {
	handler := newApplication().routes()
	submit(t, handler, "/links", url.Values{"title": {"Click me"}, "url": {"javascript:alert(1)"}}, "/links")
	if body := page(t, handler, "/links"); strings.Contains(body, `href="javascript:`) {
		t.Error("html/template should have replaced the javascript: address")
	}
}
