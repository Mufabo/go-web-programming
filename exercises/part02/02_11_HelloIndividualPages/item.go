package main

import (
	"crypto/rand"
)

type Item struct {
	Identifier string
	Name       string
	Type       string
}

// newItem creates an item with a new random identifier.
func newItem(name, itemType string) Item {
	return Item{Identifier: rand.Text(), Name: name, Type: itemType}
}
