package main

import (
	"sync"
)

// A hub passes every published message on to every subscriber. Each
// subscriber is a channel; the /events handler of each open connection
// reads its own channel and writes the messages to the browser.
//
// Several goroutines use the hub at the same time (one for each request),
// so the map of subscribers must be guarded by the mutex.
type hub struct {
	mu          sync.Mutex
	subscribers map[chan string]struct{}
}

func newHub() *hub {
	return &hub{subscribers: make(map[chan string]struct{})}
}

// subscribe creates a new channel, adds it to the subscribers and returns
// it. Give the channel a small buffer, for example make(chan string, 16),
// so that publish need not wait for a slow reader.
func (h *hub) subscribe() chan string {
	return make(chan string, 16)
}

// unsubscribe removes the channel from the subscribers.
func (h *hub) unsubscribe(ch chan string) {
}

// publish sends the message to every subscriber. If a subscriber's buffer
// is full, skip that subscriber rather than wait: one stuck browser must
// not stop the messages of everyone else. (A select with a default case
// sends only if the send can happen right away.)
func (h *hub) publish(message string) {
}

// count returns the number of subscribers.
func (h *hub) count() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.subscribers)
}
