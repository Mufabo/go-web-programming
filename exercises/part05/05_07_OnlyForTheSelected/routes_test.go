package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// client is a test client that remembers cookies between requests, like a
// browser does. Each client is a different "user" with a session of its own.
type client struct {
	t       *testing.T
	handler http.Handler
	cookies map[string]*http.Cookie
}

func newClient(t *testing.T, handler http.Handler) *client {
	return &client{t: t, handler: handler, cookies: map[string]*http.Cookie{}}
}

// do sends a request with the client's cookies and stores the cookies the
// server sets. If form is not nil, it is sent as a submitted HTML form.
func (c *client) do(method, target string, form url.Values) *httptest.ResponseRecorder {
	c.t.Helper()
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	request := httptest.NewRequest(method, target, body)
	if form != nil {
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	for _, cookie := range c.cookies {
		request.AddCookie(cookie)
	}
	recorder := httptest.NewRecorder()
	c.handler.ServeHTTP(recorder, request)
	for _, cookie := range recorder.Result().Cookies() {
		if cookie.MaxAge < 0 {
			delete(c.cookies, cookie.Name)
		} else {
			c.cookies[cookie.Name] = cookie
		}
	}
	return recorder
}

// get fetches target and returns the status code and the body.
func (c *client) get(target string) (int, string) {
	c.t.Helper()
	response := c.do(http.MethodGet, target, nil)
	return response.Code, response.Body.String()
}

// post sends form to target and returns the status code and the Location
// header of the response.
func (c *client) post(target string, form url.Values) (int, string) {
	c.t.Helper()
	response := c.do(http.MethodPost, target, form)
	return response.Code, response.Header().Get("Location")
}

func isRedirect(code int) bool {
	return code == http.StatusSeeOther || code == http.StatusFound
}

func testHandler(t *testing.T) http.Handler {
	t.Helper()
	db, err := openDatabase(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return newApplication(db).routes()
}

func loggedIn(t *testing.T, handler http.Handler, username string) *client {
	t.Helper()
	c := newClient(t, handler)
	if code, _ := c.post("/login", url.Values{"username": {username}, "password": {username}}); !isRedirect(code) {
		t.Fatalf("logging in as %s failed with status %d", username, code)
	}
	return c
}

func TestAnyoneCanSeeHappyPath(t *testing.T) {
	if _, body := newClient(t, testHandler(t)).get("/happypath"); body != "Happy!" {
		t.Errorf("anyone should see /happypath, got %q", body)
	}
}

func TestAnonymousIsSentToLogin(t *testing.T) {
	handler := testHandler(t)
	for _, path := range []string{"/secretpath", "/adminpath"} {
		response := newClient(t, handler).do(http.MethodGet, path, nil)
		if strings.Contains(response.Body.String(), "!") || !isRedirect(response.Code) || !strings.HasPrefix(response.Header().Get("Location"), "/login") {
			t.Errorf("an anonymous visitor to %s should be redirected to the login page, got %d %q", path, response.Code, response.Header().Get("Location"))
		}
	}
}

func TestSecretPathForUsersAndAdmins(t *testing.T) {
	handler := testHandler(t)
	for _, name := range []string{"larry", "moe", "curly"} {
		if code, body := loggedIn(t, handler, name).get("/secretpath"); code != http.StatusOK || body != "Secret!" {
			t.Errorf("%s should see /secretpath, got %d %q", name, code, body)
		}
	}
}

func TestGuestSeesOnlyHappyPath(t *testing.T) {
	handler := testHandler(t)
	shemp := loggedIn(t, handler, "shemp")
	if code, body := shemp.get("/happypath"); code != http.StatusOK || body != "Happy!" {
		t.Errorf("shemp should see /happypath, got %d %q", code, body)
	}
	for _, path := range []string{"/secretpath", "/adminpath"} {
		if code, body := shemp.get(path); code != http.StatusForbidden || strings.Contains(body, "!") {
			t.Errorf("shemp is logged in but is neither a USER nor an ADMIN: %s should be answered with 403 Forbidden, got %d %q", path, code, body)
		}
	}
}

func TestAdminPathOnlyForAdmins(t *testing.T) {
	handler := testHandler(t)
	if code, body := loggedIn(t, handler, "larry").get("/adminpath"); code != http.StatusForbidden || strings.Contains(body, "Admin!") {
		t.Errorf("larry is not an ADMIN: /adminpath should be answered with 403 Forbidden, got %d %q", code, body)
	}
	for _, name := range []string{"moe", "curly"} {
		if code, body := loggedIn(t, handler, name).get("/adminpath"); code != http.StatusOK || body != "Admin!" {
			t.Errorf("%s is an ADMIN and should see /adminpath, got %d %q", name, code, body)
		}
	}
}
