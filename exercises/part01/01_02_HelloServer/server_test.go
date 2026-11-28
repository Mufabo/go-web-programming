package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

var testPage = []byte("<!DOCTYPE html><html><body><h1>Test page</h1></body></html>")

// startServer runs serve on a free port and returns the address it
// listens on and a channel that receives serve's return value.
func startServer(t *testing.T) (string, <-chan error) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })

	done := make(chan error, 1)
	go func() { done <- serve(listener, testPage) }()
	return listener.Addr().String(), done
}

// request sends a raw HTTP/1.1 GET request and parses the response.
func request(t *testing.T, addr, path string) (*http.Response, string) {
	t.Helper()
	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.Fatalf("could not connect to the server: %v", err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(3 * time.Second))

	fmt.Fprintf(conn, "GET %s HTTP/1.1\r\nHost: localhost\r\n\r\n", path)

	resp, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatalf("GET %s: the server did not send a valid HTTP response: %v", path, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("GET %s: could not read the response body: %v", path, err)
	}
	return resp, string(body)
}

func TestServesPageForAnyPath(t *testing.T) {
	addr, _ := startServer(t)

	for _, path := range []string{"/", "/index.html", "/some/other/path"} {
		resp, body := request(t, addr, path)
		if resp.StatusCode != http.StatusOK {
			t.Errorf("GET %s: status should be 200, was %d", path, resp.StatusCode)
		}
		if got := resp.Header.Get("Content-Type"); got != "text/html; charset=utf-8" {
			t.Errorf("GET %s: Content-Type header should be \"text/html; charset=utf-8\", was %q", path, got)
		}
		// ContentLength is -1 when the response has no Content-Length header.
		if got, want := resp.ContentLength, int64(len(testPage)); got != want {
			t.Errorf("GET %s: Content-Length header should be %d, the length of the body in bytes, was %d (-1 means the header is missing)", path, want, got)
		}
		if body != string(testPage) {
			t.Errorf("GET %s: body should be the page\n%s\nbut was\n%s", path, testPage, body)
		}
	}
}

func TestQuitStopsServer(t *testing.T) {
	addr, done := startServer(t)

	request(t, addr, "/") // the server must still be running here

	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.Fatalf("could not connect to the server: %v", err)
	}
	fmt.Fprint(conn, "GET /quit HTTP/1.1\r\nHost: localhost\r\n\r\n")
	defer conn.Close()

	select {
	case err := <-done:
		if err != nil {
			t.Errorf("serve should return nil after /quit, returned %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("serve did not return after a request to /quit")
	}
}
