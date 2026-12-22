package main

import (
	"bufio"
	"fmt"
	"net"
	"net/http"
	"testing"
	"time"
)

func startServer(t *testing.T) (string, <-chan error) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })

	done := make(chan error, 1)
	go func() { done <- serve(listener) }()
	return listener.Addr().String(), done
}

func request(t *testing.T, addr, path string) *http.Response {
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
	resp.Body.Close()
	return resp
}

func TestRedirectsEveryRequest(t *testing.T) {
	addr, _ := startServer(t)

	for _, path := range []string{"/", "/hello", "/a/b/c"} {
		resp := request(t, addr, path)
		if resp.StatusCode != http.StatusFound {
			t.Errorf("GET %s: status should be 302, was %d", path, resp.StatusCode)
		}
		if got := resp.Header.Get("Location"); got != "http://localhost:8080" {
			t.Errorf("GET %s: Location header should be http://localhost:8080, was %q", path, got)
		}
		// ContentLength is -1 when the response has no Content-Length header.
		if resp.ContentLength != 0 {
			t.Errorf("GET %s: Content-Length header should be 0, because the response has no body, was %d (-1 means the header is missing)", path, resp.ContentLength)
		}
	}
}

// A server must read the whole request -- the request line and the headers,
// up to the empty line -- before it answers. Here the test sends everything
// but the empty line and waits: nothing may come back yet.
func TestAnswersOnlyAfterTheWholeRequest(t *testing.T) {
	addr, _ := startServer(t)

	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		t.Fatalf("could not connect to the server: %v", err)
	}
	defer conn.Close()

	fmt.Fprint(conn, "GET / HTTP/1.1\r\nHost: localhost\r\nUser-Agent: test\r\n")

	conn.SetReadDeadline(time.Now().Add(300 * time.Millisecond))
	if n, _ := conn.Read(make([]byte, 1)); n > 0 {
		t.Fatal("the server answered before the request had ended: read the header lines up to the empty line before writing the response")
	}

	fmt.Fprint(conn, "\r\n") // the empty line ends the request
	conn.SetDeadline(time.Now().Add(3 * time.Second))
	resp, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatalf("the server did not send a valid HTTP response after the empty line: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusFound {
		t.Errorf("status should be 302, was %d", resp.StatusCode)
	}
}

func TestQuitStopsServer(t *testing.T) {
	addr, done := startServer(t)

	request(t, addr, "/")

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
