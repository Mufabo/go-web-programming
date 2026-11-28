package main

import (
	"database/sql"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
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

func testApp(t *testing.T) (*sql.DB, http.Handler) {
	t.Helper()
	db, err := openDatabase(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db, newApplication(db).routes()
}

func addToCart(t *testing.T, c *client, itemID string) {
	t.Helper()
	code, location := c.post("/cart/items/"+itemID, url.Values{})
	if !isRedirect(code) || location != "/cart" {
		t.Fatalf("POST /cart/items/%s should redirect to /cart, got %d %q", itemID, code, location)
	}
}

func countInCart(t *testing.T, c *client, name string) string {
	t.Helper()
	code, body := c.get("/cart")
	if code != http.StatusOK {
		t.Fatalf("GET /cart: status should be 200, was %d", code)
	}
	match := regexp.MustCompile(`<span class="item">` + regexp.QuoteMeta(name) + `</span> - <span class="count">(\d+)</span>`).FindStringSubmatch(body)
	if match == nil {
		return "0"
	}
	return match[1]
}

func TestCartIsShown(t *testing.T) {
	_, handler := testApp(t)
	code, body := newClient(t, handler).get("/cart")
	if code != http.StatusOK || !strings.Contains(body, "Shopping cart") {
		t.Errorf("GET /cart should show cart.html, got %d", code)
	}
}

func TestItemsAreAddedToCart(t *testing.T) {
	_, handler := testApp(t)
	shopper := newClient(t, handler)
	addToCart(t, shopper, "1")
	if n := countInCart(t, shopper, "Pee Cola"); n != "1" {
		t.Fatalf("after adding Pee Cola once, the cart should show 1 unit, showed %s", n)
	}
	addToCart(t, shopper, "1")
	addToCart(t, shopper, "1")
	addToCart(t, shopper, "4")
	if n := countInCart(t, shopper, "Pee Cola"); n != "3" {
		t.Errorf("after adding Pee Cola three times, the cart should show 3 units, showed %s", n)
	}
	if _, body := shopper.get("/cart"); !strings.Contains(body, `<span id="total">11.00</span>`) {
		t.Error("3 Pee Colas (2.00) and a Bishops Finger (5.00) cost 11.00 in total")
	}
}

func TestEveryShopperHasOwnCart(t *testing.T) {
	_, handler := testApp(t)
	alice, bob := newClient(t, handler), newClient(t, handler)
	addToCart(t, alice, "2")
	if n := countInCart(t, bob, "Clay Modeling with Pooh"); n != "0" {
		t.Error("an item added by one shopper should not appear in another shopper's cart")
	}
}

func TestUnknownItemIsNotFound(t *testing.T) {
	_, handler := testApp(t)
	shopper := newClient(t, handler)
	addToCart(t, shopper, "1") // an item that exists can be added
	if code, _ := shopper.post("/cart/items/999", url.Values{}); code != http.StatusNotFound {
		t.Errorf("adding an item that does not exist should be answered with 404, was %d", code)
	}
}

func TestOrderSavesCartAndEmptiesIt(t *testing.T) {
	db, handler := testApp(t)
	shopper := newClient(t, handler)
	addToCart(t, shopper, "3")
	addToCart(t, shopper, "3")
	addToCart(t, shopper, "1")

	code, location := shopper.post("/orders", url.Values{"name": {"Ada"}, "address": {"1 Analytical Way"}})
	if !isRedirect(code) || location != "/orders" {
		t.Fatalf("POST /orders should redirect to /orders, got %d %q", code, location)
	}

	rows, err := db.Query(`SELECT item.name, order_item.count FROM product_order
		JOIN order_item ON order_item.order_id = product_order.id
		JOIN item ON item.id = order_item.item_id
		WHERE product_order.name = 'Ada' AND product_order.address = '1 Analytical Way'
		ORDER BY item.name`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got []string
	for rows.Next() {
		var name string
		var count int
		rows.Scan(&name, &count)
		got = append(got, name+"="+strings.Repeat("I", count))
	}
	if strings.Join(got, ",") != "Pee Cola=I,Poke-a-Bone=II" {
		t.Errorf("the order should contain 1 Pee Cola and 2 Poke-a-Bones, contains %v", got)
	}

	if _, body := shopper.get("/cart"); strings.Contains(body, `class="item"`) {
		t.Error("the cart should be empty after the order has been placed")
	}
	if _, body := shopper.get("/orders"); !strings.Contains(body, "<li>Ada</li>") {
		t.Error("the order should be listed on /orders")
	}
}

func TestEmptyCartIsNotOrdered(t *testing.T) {
	db, handler := testApp(t)
	code, location := newClient(t, handler).post("/orders", url.Values{"name": {"Nobody"}, "address": {"Nowhere"}})
	if !isRedirect(code) || location != "/cart" {
		t.Errorf("POST /orders with an empty cart should redirect back to /cart, got %d %q", code, location)
	}
	var n int
	db.QueryRow("SELECT COUNT(*) FROM product_order").Scan(&n)
	if n != 0 {
		t.Error("an order with an empty cart should not be saved")
	}
}
