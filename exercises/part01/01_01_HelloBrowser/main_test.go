package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestUnknownAddressReturnsError(t *testing.T) {
	// The .invalid top-level domain is reserved and never resolves.
	in := strings.NewReader("completely-random-address-that-does-not-exist.invalid\n")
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
	for _, want := range []string{"THE INTERNETS!", "Where to?", "RESPONSE", "HTTP/1.1 200 OK", "<h1>Hello from the test server</h1>"} {
		if !strings.Contains(output, want) {
			t.Errorf("output should contain %q, but it was:\n%s", want, output)
		}
	}
}
