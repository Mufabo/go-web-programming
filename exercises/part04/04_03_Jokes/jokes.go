package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type Joke struct {
	ID   string
	Text string
}

// jokeSource is anything that can come up with a random joke. The
// application only depends on this interface, so the tests can give it a
// fake source that needs no network.
type jokeSource interface {
	RandomJoke(ctx context.Context) (Joke, error)
}

// dadJokes fetches jokes from the icanhazdadjoke.com API.
type dadJokes struct {
	client  *http.Client
	baseURL string
}

func (d *dadJokes) RandomJoke(ctx context.Context) (Joke, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, d.baseURL+"/", nil)
	if err != nil {
		return Joke{}, err
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", "web-server-programming-with-go exercise")

	response, err := d.client.Do(request)
	if err != nil {
		return Joke{}, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return Joke{}, fmt.Errorf("joke API answered %s", response.Status)
	}

	var body struct {
		ID   string `json:"id"`
		Joke string `json:"joke"`
	}
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		return Joke{}, err
	}
	return Joke{ID: body.ID, Text: body.Joke}, nil
}
