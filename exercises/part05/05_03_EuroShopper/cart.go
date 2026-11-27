package main

import (
	"sync"
)

// CartEntry is one row of the cart page: an item and how many of it the
// cart holds.
type CartEntry struct {
	Item  Item
	Count int
}

// shoppingCart holds the items a user has picked. Each session has a cart
// of its own. The methods below are only placeholders: implement them.
type shoppingCart struct {
	mu sync.Mutex // two requests of the same user may use the cart at once
}

func newShoppingCart() *shoppingCart {
	return &shoppingCart{}
}

// Add puts one more of item in the cart.
func (c *shoppingCart) Add(item Item) {
}

// Items returns how many of each item the cart holds.
func (c *shoppingCart) Items() map[Item]int {
	return nil
}

// Entries returns the contents of the cart ordered by item name.
func (c *shoppingCart) Entries() []CartEntry {
	return nil
}

// Total returns the total price of the items in the cart.
func (c *shoppingCart) Total() Cents {
	return 0
}

// Clear empties the cart.
func (c *shoppingCart) Clear() {
}
