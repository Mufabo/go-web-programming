package main

import (
	"database/sql"
	"net/http"
)

type application struct {
	sessions *sessionManager
	items    *itemRepository
	orders   *orderRepository
}

func newApplication(db *sql.DB) *application {
	return &application{
		sessions: newSessionManager(),
		items:    &itemRepository{db: db},
		orders:   &orderRepository{db: db},
	}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/items", http.StatusSeeOther)
	})
	mux.HandleFunc("GET /items", app.listItems)
	mux.HandleFunc("GET /orders", app.listOrders)

	// Register the handlers for the cart and for placing an order here

	return app.sessions.Middleware(mux)
}

func (app *application) listItems(w http.ResponseWriter, r *http.Request) {
	items, err := app.items.FindAll()
	if err != nil {
		serverError(w, err)
		return
	}
	render(w, "items.html", items)
}

func (app *application) listOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := app.orders.FindAll()
	if err != nil {
		serverError(w, err)
		return
	}
	render(w, "orders.html", orders)
}
