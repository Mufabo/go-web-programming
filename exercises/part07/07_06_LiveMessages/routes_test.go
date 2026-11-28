package main

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// Every step of these tests has a time limit, so that a handler that waits
// forever fails the test instead of hanging it.
const timeLimit = 3 * time.Second

func TestHub(t *testing.T) {
	h := newHub()
	a, b := h.subscribe(), h.subscribe()
	if h.count() != 2 {
		t.Fatalf("after two subscribes, count should be 2, was %d", h.count())
	}
	h.publish("hello")
	for _, ch := range []chan string{a, b} {
		select {
		case message := <-ch:
			if message != "hello" {
				t.Errorf("a subscriber got %q, want hello", message)
			}
		case <-time.After(time.Second):
			t.Fatal("every subscriber should get the published message")
		}
	}
	h.unsubscribe(a)
	if h.count() != 1 {
		t.Errorf("after an unsubscribe, count should be 1, was %d", h.count())
	}
}

func TestPublishDoesNotWaitForASlowSubscriber(t *testing.T) {
	h := newHub()
	slow := h.subscribe() // nobody reads this channel while the messages are published
	if cap(slow) == 0 {
		t.Fatal("subscribe should return a buffered channel, for example make(chan string, 16)")
	}
	done := make(chan struct{})
	go func() {
		for range cap(slow) + 100 {
			h.publish("spam")
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("publish got stuck on a subscriber whose buffer was full; skip such subscribers")
	}
	if len(slow) != cap(slow) {
		t.Errorf("the slow subscriber should have got the messages that fit in its buffer (%d), it has %d", cap(slow), len(slow))
	}
}

// startServer starts a real server for the application. When the test ends,
// the server is closed, which waits for the handlers that are still running.
// By then the test has closed its streams, so a handler that is still
// running has not noticed that its browser went away.
func startServer(t *testing.T, app *application) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(app.routes())
	t.Cleanup(func() {
		server.CloseClientConnections()
		closed := make(chan struct{})
		go func() {
			server.Close()
			close(closed)
		}()
		select {
		case <-closed:
		case <-time.After(timeLimit):
			t.Error("the events handler was still running after its browser had gone away: " +
				"its loop needs a case for <-r.Context().Done() that returns")
		}
	})
	return server
}

// eventStream opens GET /events and returns a reader for the stream. The
// stream is closed when ctx is cancelled.
func eventStream(t *testing.T, ctx context.Context, server *httptest.Server) *bufio.Reader {
	t.Helper()
	request, _ := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/events", nil)
	response, err := server.Client().Do(request)
	if err != nil {
		t.Fatalf("GET /events gave no response within %v: %v (does the handler flush the response right after subscribing?)", timeLimit, err)
	}
	t.Cleanup(func() { response.Body.Close() })
	if response.StatusCode != http.StatusOK {
		t.Fatalf("GET /events should answer 200, was %d", response.StatusCode)
	}
	if ct := response.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		t.Fatalf("GET /events should have the Content-Type text/event-stream, was %q", ct)
	}
	return bufio.NewReader(response.Body)
}

// waitFor checks condition every few milliseconds until it holds or a
// second has passed.
func waitFor(condition func() bool) bool {
	for range 100 {
		if condition() {
			return true
		}
		time.Sleep(10 * time.Millisecond)
	}
	return false
}

func TestEventsReachEveryBrowser(t *testing.T) {
	app := newApplication()
	server := startServer(t, app)

	ctx, cancel := context.WithTimeout(context.Background(), timeLimit)
	t.Cleanup(cancel)
	first := eventStream(t, ctx, server)
	second := eventStream(t, ctx, server)
	if !waitFor(func() bool { return app.hub.count() == 2 }) {
		t.Fatalf("two open streams should mean two subscribers, there were %d", app.hub.count())
	}

	response, err := server.Client().PostForm(server.URL+"/messages", url.Values{"message": {"Hello everyone"}})
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()

	for _, stream := range []*bufio.Reader{first, second} {
		line, err := stream.ReadString('\n')
		if err != nil {
			t.Fatalf("no event arrived within %v: %v (does the handler flush after writing each event?)", timeLimit, err)
		}
		if line != "data: Hello everyone\n" {
			t.Fatalf("the event should start with the line %q, got %q", "data: Hello everyone\n", line)
		}
		if blank, _ := stream.ReadString('\n'); blank != "\n" {
			t.Fatalf("an event should end with an empty line, got %q", blank)
		}
	}
}

func TestClosedStreamUnsubscribes(t *testing.T) {
	app := newApplication()
	server := startServer(t, app)

	ctx, cancel := context.WithTimeout(context.Background(), timeLimit)
	t.Cleanup(cancel)
	eventStream(t, ctx, server)
	if !waitFor(func() bool { return app.hub.count() == 1 }) {
		t.Fatal("an open stream should subscribe to the hub")
	}
	cancel() // the browser goes away
	if !waitFor(func() bool { return app.hub.count() == 0 }) {
		t.Errorf("when the browser goes away, the handler should return and unsubscribe; there are still %d subscribers", app.hub.count())
	}
}
