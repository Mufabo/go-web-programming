package main

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

const banksPerPage = 10

// maxPage is the last page of banks that can be asked for. It is far more
// pages than there will ever be banks, and it keeps page*banksPerPage and
// page+1 from overflowing when someone types a huge number in the address.
const maxPage = 1_000_000

type application struct {
	banks    *bankRepository
	accounts *accountRepository
	persons  *personRepository
}

func newApplication(db *sql.DB) *application {
	return &application{
		banks:    &bankRepository{db: db},
		accounts: &accountRepository{db: db},
		persons:  &personRepository{db: db},
	}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) { render(w, "index.html", nil) })

	mux.HandleFunc("GET /banks", app.listBanks)
	mux.HandleFunc("POST /banks", app.createBank)
	mux.HandleFunc("GET /banks/{id}", app.showBank)
	mux.HandleFunc("POST /banks/{id}/branches", app.addBranch)

	mux.HandleFunc("GET /accounts", app.listAccounts)
	mux.HandleFunc("POST /accounts", app.createAccount)
	mux.HandleFunc("GET /accounts/{id}", app.showAccount)
	mux.HandleFunc("POST /accounts/{id}/deposit", app.deposit)
	mux.HandleFunc("POST /accounts/{id}/transfer", app.transfer)
	mux.HandleFunc("POST /accounts/{id}/owners/{personID}", app.addOwner)
	return mux
}

// pathID parses the path wildcard name as an id. If it is not a number,
// it answers 404 and returns false.
func pathID(w http.ResponseWriter, r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return 0, false
	}
	return id, true
}

func (app *application) listBanks(w http.ResponseWriter, r *http.Request) {
	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || page < 0 || page > maxPage {
		page = 0
	}
	banks, err := app.banks.FindPage(page, banksPerPage)
	if err != nil {
		serverError(w, err)
		return
	}
	render(w, "banks.html", struct {
		Banks              []Bank
		Number, Prev, Next int // Number is for people, who count from 1
		HasPrev, HasNext   bool
	}{banks, page + 1, page - 1, page + 1, page > 0, len(banks) == banksPerPage})
}

func (app *application) createBank(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.FormValue("name"))
	if name == "" {
		http.Error(w, "the bank needs a name", http.StatusBadRequest)
		return
	}
	if err := app.banks.Save(name); err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, "/banks", http.StatusSeeOther)
}

func (app *application) showBank(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	bank, err := app.banks.FindByID(id)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	render(w, "bank.html", bank)
}

func (app *application) addBranch(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	address := strings.TrimSpace(r.FormValue("address"))
	if address == "" {
		http.Error(w, "the branch needs an address", http.StatusBadRequest)
		return
	}
	if err := app.banks.AddBranch(id, address); errors.Is(err, errNoSuchBank) {
		http.NotFound(w, r)
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/banks/%d", id), http.StatusSeeOther)
}

func (app *application) listAccounts(w http.ResponseWriter, r *http.Request) {
	accounts, err := app.accounts.FindAllWithOwnerCounts()
	if err != nil {
		serverError(w, err)
		return
	}
	banks, err := app.banks.FindAll()
	if err != nil {
		serverError(w, err)
		return
	}
	render(w, "accounts.html", struct {
		Accounts []Account
		Banks    []Bank
	}{accounts, banks})
}

func (app *application) createAccount(w http.ResponseWriter, r *http.Request) {
	bankID, err := strconv.ParseInt(r.FormValue("bankId"), 10, 64)
	if err != nil {
		http.Error(w, "choose a bank", http.StatusBadRequest)
		return
	}
	if err := app.accounts.Save(bankID); errors.Is(err, errNoSuchBank) {
		http.Error(w, "choose a bank", http.StatusBadRequest)
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, "/accounts", http.StatusSeeOther)
}

func (app *application) showAccount(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	account, err := app.accounts.FindByID(id)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	all, err := app.accounts.FindAllWithOwnerCounts()
	if err != nil {
		serverError(w, err)
		return
	}
	notOwners, err := app.persons.FindNotOwners(id)
	if err != nil {
		serverError(w, err)
		return
	}
	render(w, "account.html", struct {
		Account   Account
		Accounts  []Account
		NotOwners []Person
	}{account, all, notOwners})
}

func (app *application) deposit(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	amount, err := parseCents(r.FormValue("amount"))
	if err != nil || amount <= 0 {
		http.Error(w, "invalid amount", http.StatusBadRequest)
		return
	}
	if err := app.accounts.Deposit(r.Context(), id, amount); errors.Is(err, errNoSuchAccount) {
		http.NotFound(w, r)
		return
	} else if errors.Is(err, errBalanceTooLarge) || errors.Is(err, errInvalidAmount) {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/accounts/%d", id), http.StatusSeeOther)
}

func (app *application) transfer(w http.ResponseWriter, r *http.Request) {
	fromID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	toID, err := strconv.ParseInt(r.FormValue("toId"), 10, 64)
	if err != nil {
		http.Error(w, "choose the target account", http.StatusBadRequest)
		return
	}
	amount, err := parseCents(r.FormValue("amount"))
	if err != nil || amount <= 0 || fromID == toID {
		http.Error(w, "invalid transfer", http.StatusBadRequest)
		return
	}

	err = app.accounts.Transfer(r.Context(), fromID, toID, amount)
	switch {
	case errors.Is(err, errNoSuchAccount):
		// The account in the address does not exist.
		http.NotFound(w, r)
		return
	case errors.Is(err, errNoSuchTarget), errors.Is(err, errInsufficientFunds),
		errors.Is(err, errBalanceTooLarge), errors.Is(err, errInvalidAmount):
		// The form asked for something that cannot be done.
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	case err != nil:
		serverError(w, err)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/accounts/%d", fromID), http.StatusSeeOther)
}

func (app *application) addOwner(w http.ResponseWriter, r *http.Request) {
	accountID, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	personID, ok := pathID(w, r, "personID")
	if !ok {
		return
	}
	if err := app.accounts.AddOwner(accountID, personID); errors.Is(err, errNoSuchAccount) {
		http.NotFound(w, r)
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/accounts/%d", accountID), http.StatusSeeOther)
}
