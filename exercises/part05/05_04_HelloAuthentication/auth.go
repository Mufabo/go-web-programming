package main

// loginPage is the data of login.html: an error message to show (if any),
// and the address to return to after logging in.
type loginPage struct {
	Error string
	Next  string
}

// Write the login and logout handlers and the requireLogin middleware here.
