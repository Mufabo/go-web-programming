package main

import (
	"sync"
	"testing"
)

var (
	carrot = Item{ID: 101, Name: "Carrot", Price: 50}
	turnip = Item{ID: 102, Name: "Turnip", Price: 25}
)

func TestAddOneItem(t *testing.T) {
	cart := newShoppingCart()
	cart.Add(carrot)
	if n := cart.Items()[carrot]; n != 1 {
		t.Fatalf("after adding a carrot once, the cart should hold 1 carrot, holds %d", n)
	}
	cart.Add(carrot)
	cart.Add(carrot)
	if n := cart.Items()[carrot]; n != 3 {
		t.Errorf("after adding a carrot three times, the cart should hold 3 carrots, holds %d", n)
	}
}

func TestAddSeveralItems(t *testing.T) {
	cart := newShoppingCart()
	cart.Add(turnip)
	cart.Add(carrot)
	cart.Add(turnip)

	items := cart.Items()
	if len(items) != 2 || items[turnip] != 2 || items[carrot] != 1 {
		t.Errorf("the cart should hold 2 turnips and 1 carrot, holds %v", items)
	}
	entries := cart.Entries()
	if len(entries) != 2 || entries[0].Item != carrot || entries[1] != (CartEntry{turnip, 2}) {
		t.Errorf("Entries should list the items ordered by name, got %v", entries)
	}
	if total := cart.Total(); total != 100 {
		t.Errorf("2 turnips (0.25) and 1 carrot (0.50) cost 1.00, Total returned %v", total)
	}

	cart.Clear()
	if len(cart.Items()) != 0 || cart.Total() != 0 {
		t.Error("Clear should empty the cart")
	}
}

// Two requests of the same user can use the cart at the same time, for
// example from two browser tabs. Run this test with "go test -race": the
// race detector reports a cart that does not protect its data with its mutex.
func TestCartCanBeUsedByManyRequestsAtOnce(t *testing.T) {
	cart := newShoppingCart()
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			cart.Add(carrot)
			cart.Add(turnip)
			cart.Items()
			cart.Entries()
			cart.Total()
		})
	}
	wg.Wait()
	if items := cart.Items(); items[carrot] != 50 || items[turnip] != 50 {
		t.Errorf("after 50 simultaneous additions of a carrot and a turnip the cart should hold 50 of each, holds %v", items)
	}
}
