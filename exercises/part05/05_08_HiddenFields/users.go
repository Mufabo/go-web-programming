package main

// memoryUsers keeps the users of the application in the program's memory,
// not in the database. The methods below are placeholders: implement them.
type memoryUsers struct {
	hashes      map[string][]byte   // username -> bcrypt hash of the password
	authorities map[string][]string // username -> authorities
}

// newMemoryUsers creates the users of the application. Add them here.
func newMemoryUsers() *memoryUsers {
	return &memoryUsers{hashes: map[string][]byte{}, authorities: map[string][]string{}}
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
