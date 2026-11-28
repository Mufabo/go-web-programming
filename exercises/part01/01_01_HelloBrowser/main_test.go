package main

import (
	"bytes"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestUnreachableAddressReturnsError(t *testing.T) {
	// Reserve a free port on this computer and close it again: nothing
	// listens there any more, so a connection attempt is refused at once.
	// (This keeps the test independent of the network and of DNS.)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	listener.Close()

	in := strings.NewReader(address + "\n")
	var out bytes.Buffer

	if err := run(in, &out); err == nil {
		t.Fatal("run should return an error when the address cannot be reached")
	}
}

func TestPrintsResponseFromServer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, "<h1>Hello from the test server</h1>")
	}))
	defer server.Close()

	// server.Listener.Addr() is something like 127.0.0.1:41234
	in := strings.NewReader(server.Listener.Addr().String() + "\n")
	var out bytes.Buffer

	done := make(chan error, 1)
	go func() { done <- run(in, &out) }()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("run returned an error: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("run did not finish within 5 seconds. Did you ask the server to close the connection with \"Connection: close\"?")
	}

	output := out.String()
	for _, want := range []string{"THE INTERNETS!", "Where to?", "RESPONSE", "<h1>Hello from the test server</h1>"} {
		if !strings.Contains(output, want) {
			t.Errorf("output should contain %q, but it was:\n%s", want, output)
		}
	}
	// The server answers in the HTTP version of the request, so the status
	// line is "HTTP/1.1 200 OK" for the HTTP/1.1 request the exercise asks for.
	if !regexp.MustCompile(`HTTP/1\.[01] 200 OK`).MatchString(output) {
		t.Errorf("output should contain the status line \"HTTP/1.1 200 OK\", but it was:\n%s", output)
	}
}
