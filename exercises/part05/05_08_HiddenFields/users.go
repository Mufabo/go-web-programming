package main

// memoryUsers keeps the users of the application in the program's memory,
// not in the database. The methods below are placeholders: implement them.
type memoryUsers struct {
	// Add the users here
}

func newMemoryUsers() *memoryUsers {
	return &memoryUsers{}
}

// Authenticate checks a username and a password. It returns
// errInvalidCredentials if the user does not exist or the password is wrong.
func (u *memoryUsers) Authenticate(username, password string) error {
	return errInvalidCredentials
}

// Authorities returns the authorities of a user, such as ["POSTER"].
func (u *memoryUsers) Authorities(username string) []string {
	return nil
}
