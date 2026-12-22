# Working with Several Tables

After this chapter you can build web applications that create and use several related database tables. You can model one-to-many and many-to-many relationships with foreign keys and join tables, and you know how to add data to such relationships from your application. You know how to group several queries into a database transaction. You know the N+1 query problem and some ways to avoid it. You can sort and limit the data you fetch from the database, and you know how to split long lists into pages.

The example application of this chapter, a bank system, is in the exercise folder `exercises/part03/03_00_BankSystem`. It is not an exercise: run it, read it, and experiment with it while you read the chapter.

Plan about a week for this chapter.

## 3.1 Several Tables and References Between Them

> **Learning objectives**
>
> - You can define database tables and the relationships between them.
> - You know how one-to-many and many-to-many relationships are represented with foreign keys and join tables.
> - You can save rows that refer to other rows, and read related rows with joins.

In the previous chapter we took our first steps with databases. Each application used a single table, described by one struct type and one repository:

```go
type Person struct {
	ID   int64
	Name string
}
```

```sql
CREATE TABLE IF NOT EXISTS person (
	id   INTEGER PRIMARY KEY,
	name TEXT NOT NULL
);
```

Real applications have many tables, and the rows of one table refer to rows of others. In this chapter we build an application with several tables. Its theme is a bank system.

### The bank system

Our bank system has persons, accounts, banks and the branches of banks. Every person can have one or more accounts, and every account can have one or more owners. An account always belongs to one bank, and a bank can have many accounts. A bank has branches, and every branch belongs to one bank.

As a diagram, the concepts and their relationships look like this. A `1` means "exactly one" and a `*` means "any number":

```
Branch *───1 Bank 1───* Account *───* Person
```

- A person and an account have a **many-to-many** relationship.
- An account and a bank have a **many-to-one** relationship. Seen from the other side, a bank and its accounts have a **one-to-many** relationship.
- A bank and its branches have a **one-to-many** relationship; a branch and its bank, many-to-one.

### Relationships in SQL

A relational database has no lists. A row cannot contain "the accounts of this bank". Instead, relationships are stored with **foreign keys**: a column whose value is the primary key of a row in another table.

**One-to-many.** The foreign key goes to the "many" side. Every account belongs to one bank, so every row of the `account` table stores the id of its bank:

```sql
CREATE TABLE IF NOT EXISTS bank (
	id   INTEGER PRIMARY KEY,
	name TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS account (
	id      INTEGER PRIMARY KEY,
	balance INTEGER NOT NULL DEFAULT 0 CHECK (balance >= 0), -- in cents
	bank_id INTEGER NOT NULL REFERENCES bank (id)
);
```

The clause `REFERENCES bank (id)` declares `bank_id` a foreign key. The database then refuses any account whose `bank_id` does not match an existing bank, and refuses to delete a bank that still has accounts. This is called *referential integrity*: references never point to nothing. `NOT NULL` adds that every account must have a bank.

Refusing to delete a bank that still has accounts is the default, and the choice of this book. A foreign key can ask for something else: `REFERENCES bank (id) ON DELETE CASCADE` deletes the accounts together with their bank, and `ON DELETE SET NULL` keeps them and empties their `bank_id`, which must then allow `NULL`. Cascading suits rows that mean nothing without their parent, such as the rows of a join table. For anything like a bank account, refusing is the safer default.

"The accounts of bank 3" is then simply a query: `SELECT ... FROM account WHERE bank_id = 3`. No table stores a bank's list of accounts; the list is derived from the foreign keys of the accounts.

> **Coming from Spring?** JPA describes the same relationships as references between objects — a `Bank` with a `List<Account>`, an `Account` with a `Bank` — guided by the annotations `@OneToMany`, `@ManyToOne` and `@ManyToMany`. With `mappedBy` it also asks which side of a two-way relationship is its *owner*. The owner is simply the side whose table holds the foreign key column: here, the account. Nothing else in this chapter depends on JPA, so skip this box if the words mean nothing to you.

**Many-to-many.** An account can have many owners and a person can own many accounts, so neither table can hold a single foreign key for the relationship. Instead, a third table — a *join table* — stores one row for each pair:

```sql
CREATE TABLE IF NOT EXISTS person (
	id   INTEGER PRIMARY KEY,
	name TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS account_owner (
	account_id INTEGER NOT NULL REFERENCES account (id),
	person_id  INTEGER NOT NULL REFERENCES person (id),
	PRIMARY KEY (account_id, person_id)
);
```

If Huey and Dewey both own account 1, the table has the rows `(1, 1)` and `(1, 2)`. The primary key is the *pair* of columns, which guarantees that the same person cannot be added as an owner of the same account twice.

**Many-to-one** is one-to-many seen from the other side, and the branches of a bank work exactly like its accounts. The complete schema of the bank system is in `db.go` of the example.

> **SQLite and foreign keys.** For historical reasons, SQLite checks foreign keys only when asked to, separately for every connection. From this chapter on, `openDatabase` asks for it in the connection string:
>
> ```go
> db, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
> ```
>
> The `_pragma` parameter makes the driver run `PRAGMA foreign_keys = ON` on every connection it opens. Most other databases enforce foreign keys without being asked: PostgreSQL always does, and so does MySQL with its default storage engine, InnoDB.

> **Money and floating-point numbers.** Notice that the balance is an `INTEGER` — a number of *cents*. Floating-point numbers cannot represent most decimal fractions exactly: with `a, b := 0.1, 0.2`, the comparison `a+b == 0.3` is `false` in Go, because the sum is 0.30000000000000004. (Written with the literals alone, `0.1 + 0.2 == 0.3` is `true`: Go calculates constant expressions exactly, and the rounding happens only once the numbers are stored in `float64` variables — as every number read from a form or a database is.) For money, that is unacceptable. A common and simple solution is to count in the smallest unit of the currency. The example defines a type for it:
>
> ```go
> // Cents is an amount of money in cents.
> type Cents int64
>
> func (c Cents) String() string {
> 	sign := ""
> 	if c < 0 {
> 		sign, c = "-", -c
> 	}
> 	return fmt.Sprintf("%s%d.%02d", sign, c/100, c%100)
> }
> ```
>
> Because `Cents` has a `String` method, a template that prints a balance shows `1234.56` instead of `123456`.

### Structs for related tables

How should the Go structs look? There does not have to be one struct per table. Since we write the queries ourselves, we are free to shape the structs around what the application needs to show. In the bank system:

```go
type Bank struct {
	ID       int64
	Name     string
	Branches []Branch
}

type Branch struct {
	ID      int64
	Address string
}

type Account struct {
	ID         int64
	Balance    Cents
	BankName   string
	OwnerCount int
	Owners     []Person
}
```

A `Bank` can carry its branches, because the bank page lists them. An `Account` carries the *name* of its bank rather than a whole `Bank`, because that is all any page shows. `OwnerCount` exists because the account list shows how many owners each account has, and `Owners` because the page of a single account lists them. A repository method fills in what its callers need — and an empty field simply means that the query did not fetch it.

Every query is a line of code you wrote, so the cost of a page is visible in its repository methods. Section 3.3 returns to that cost.

> **Coming from Spring?** An ORM wants one class per table, connected into a graph of objects, and fetches related objects for you, usually *lazily*: the first time a program touches `bank.getBranches()`, a query runs in the background. That is convenient, but it hides how many queries a page makes.

### Exercise 3.1: New Tables

*Template: `exercises/part03/03_01_NewTables`*

Write the schema of a small course registry in the constant `schema` in `db.go`. The database must contain two tables and a join table between them:

- `student`, with the columns `id`, `first_name` and `last_name`. The database must generate the id of a new student.
- `course`, with the columns `id` and `name`, also with a generated id.
- `enrollment`, with the columns `student_id` and `course_id`. They are foreign keys to the primary keys of `student` and `course`. The same student must not be able to enroll in the same course twice.

`go run .` creates the tables in `database.db`. You can inspect the result with `sqlite3 database.db .schema`. Delete the file if you want to start over. The tests check the tables in a fresh in-memory database.

### Adding to a one-to-many relationship

Rows on the "many" side are created with the foreign key filled in. A new branch, for example, is created for a particular bank:

```go
// AddBranch adds a branch to the bank with the given id.
func (repo *bankRepository) AddBranch(bankID int64, address string) error {
	_, err := repo.db.Exec("INSERT INTO branch (address, bank_id) VALUES (?, ?)", address, bankID)
	if isForeignKeyViolation(err) {
		return errNoSuchBank
	}
	return err
}
```

If no bank has the id `bankID`, the foreign key makes the `INSERT` fail with an error, and the application cannot create a branch that belongs to nowhere. That error is not the server's fault, though: somebody asked for a bank that does not exist. The repository therefore translates it into an error of its own, `errNoSuchBank`, which the handler can tell apart from a real failure.

`isForeignKeyViolation` is a short helper in `errors.go` of the example:

```go
func isForeignKeyViolation(err error) bool {
	var sqliteErr *sqlite.Error
	return errors.As(err, &sqliteErr) && sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY
}
```

It has to ask the database driver, because `database/sql` has no common way of saying which rule a statement broke. `errors.As` looks for the driver's own error type, `*sqlite.Error`, inside `err`, and `Code` is the number SQLite gives to the broken rule. The two packages are imported as `"modernc.org/sqlite"` and `sqlite3 "modernc.org/sqlite/lib"`. With another database the body of the helper would be different, and the code that calls it would stay the same. The exercises that need the helper have it in their own `errors.go`.

In the bank system, banks and their branches are handled by these routes:

- A GET request to `/banks` lists the banks.
- A POST request to `/banks` adds a bank.
- A GET request to `/banks/{id}` shows a bank and its branches.
- A POST request to `/banks/{id}/branches` adds a branch to that bank.

The path of the last route says what it does: it adds to the branches of bank `{id}`. Designing paths like this, so that they mirror the relationships between resources, makes an application easy to understand. Its handler reads both the path and the form:

```go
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
```

`pathID` is a small helper of the example: it parses a path variable as an id, and answers 404 if it is not a number. A number that matches no bank gets the same answer, 404 Not Found, because the address `/banks/999/branches` names something that does not exist.

An id that arrives in a *form* is treated differently. Opening an account sends the id of its bank as a form field to `/accounts`. That address exists; if the id matches no bank, it is the form that cannot be accepted, and the answer is 400 Bad Request. The examples and exercises of this chapter all follow the same rule:

- an id in the **path** that matches nothing is answered with **404 Not Found**;
- an id in the **form** that matches nothing is answered with **400 Bad Request**, like any other input that cannot be accepted;
- only an error we did not expect becomes a 500.

To show a bank with its branches, the repository runs two queries — one for the bank, one for its branches:

```go
func (repo *bankRepository) FindByID(id int64) (Bank, error) {
	var b Bank
	if err := repo.db.QueryRow("SELECT id, name FROM bank WHERE id = ?", id).Scan(&b.ID, &b.Name); err != nil {
		return Bank{}, err
	}

	rows, err := repo.db.Query("SELECT id, address FROM branch WHERE bank_id = ? ORDER BY address", id)
	if err != nil {
		return Bank{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var br Branch
		if err := rows.Scan(&br.ID, &br.Address); err != nil {
			return Bank{}, err
		}
		b.Branches = append(b.Branches, br)
	}
	return b, rows.Err()
}
```

and the template shows them, with a form for adding one more:

```html
<h1>{{.Name}}</h1>
<p>Branches:</p>
<ul>
    {{range .Branches}}
    <li>{{.Address}}</li>
    {{else}}
    <li>No branches yet.</li>
    {{end}}
</ul>

<h2>Create a branch</h2>
<form action="/banks/{{.ID}}/branches" method="post">
    <input type="text" name="address">
    <input type="submit" value="Add!">
</form>
```

### Reading with joins

When a page shows data from several tables side by side, a single query with a *join* fetches it all at once. The account list of the bank system shows each account with the name of its bank:

```sql
SELECT account.id, account.balance, bank.name
FROM account
JOIN bank ON bank.id = account.bank_id
ORDER BY account.id
```

`JOIN bank ON bank.id = account.bank_id` combines each account row with the bank row its foreign key points to. Each result row then has columns from both tables, and `Scan` copies them into one struct:

```go
var a Account
err := rows.Scan(&a.ID, &a.Balance, &a.BankName)
```

`Scan` can store an `INTEGER` column straight into a `Cents` field, because `Cents` is an integer type underneath.

### Exercise 3.2: Simple Banking

*Template: `exercises/part03/03_02_SimpleBanking`*

The application has tables for clients and accounts, but nothing connects them. Change it so that a client can have many accounts, and every account added through the application belongs to one client.

1. Add a column `client_id` to the `account` table in `db.go`. It is a foreign key to `client`. (If you have run the application before, delete `database.db`: `CREATE TABLE IF NOT EXISTS` does not change a table that already exists.)
2. In the handler `add` in `routes.go`, connect the account to the client. There are two ways to do it. You can write a new repository method that sets the `client_id` of an account that already exists; the column must then allow `NULL`, because the provided `accountRepository.FindOrCreate` inserts the account before it has a client. Or you can change `FindOrCreate` so that it takes the client and stores its id in the same `INSERT`; then the column can be `NOT NULL`, and the database itself guarantees that no account is without a client.
3. Write `FindAllWithClients` in `bank.go`. It returns every account with the name of its client, using one query that joins the two tables.

A client with the same name is stored only once, so adding several accounts with the same client name gives that client several accounts.

The two provided `FindOrCreate` methods insert first and look the row up afterwards: `INSERT ... ON CONFLICT (name) DO NOTHING` inserts the row unless one with that name is already there, and the `SELECT` after it finds the row either way. Looking first and inserting only when nothing was found seems more natural, but two requests that arrive together with the same new name could then both find nothing and both insert. Keep the order if you change the methods.

### Adding to a many-to-many relationship

A many-to-many relationship gets a new pair by inserting a row into the join table:

```go
// AddOwner makes a person an owner of an account. Adding the same owner
// twice does nothing.
func (repo *accountRepository) AddOwner(accountID, personID int64) error {
	_, err := repo.db.Exec(
		"INSERT OR IGNORE INTO account_owner (account_id, person_id) VALUES (?, ?)",
		accountID, personID)
	if isForeignKeyViolation(err) {
		return errNoSuchAccount
	}
	return err
}
```

Without `OR IGNORE`, adding an existing pair would violate the primary key and fail with an error. `INSERT OR IGNORE` is SQLite's way of saying "insert unless the row would break a uniqueness rule"; PostgreSQL writes the same thing as `INSERT ... ON CONFLICT DO NOTHING`. It does not ignore foreign keys: a pair that names an account or a person that does not exist is still refused. Both ids come from the path, so the handler answers that with a 404, as with the branches.

Reading the owners of an account joins the join table with the `person` table:

```sql
SELECT person.id, person.name
FROM person
JOIN account_owner ON account_owner.person_id = person.id
WHERE account_owner.account_id = ?
ORDER BY person.name
```

The page of an account offers to add every person who is *not* yet an owner. A subquery finds them:

```sql
SELECT id, name FROM person
WHERE id NOT IN (SELECT person_id FROM account_owner WHERE account_id = ?)
ORDER BY name
```

In the bank system, accounts are handled by these routes:

- A GET request to `/accounts` lists all accounts, with a form for opening a new account in a chosen bank.
- A POST request to `/accounts` opens an account. The bank comes from the form.
- A GET request to `/accounts/{id}` shows one account: its balance, bank and owners, and forms for depositing money, transferring money and adding owners.
- A POST request to `/accounts/{id}/owners/{personID}` makes the person an owner of the account.

The form for opening an account uses a `select` element, which shows a drop-down list. The browser sends the `value` of the chosen `option`:

```html
<form action="/accounts" method="post">
    <select name="bankId">
        {{range .Banks}}<option value="{{.ID}}">{{.Name}}</option>{{end}}
    </select>
    <input type="submit" value="Add!">
</form>
```

The field is called `bankId`, in the camelCase that is usual for the names of form fields and that the original course used. To the server the name is just a string: the handler must ask for exactly `r.FormValue("bankId")`. The Go variable that receives the value follows Go's own spelling, `bankID`.

On the page of an account, each person who could become an owner gets a small form of their own, whose address contains both ids:

```html
{{range .NotOwners}}
<li>
    <form action="/accounts/{{$.Account.ID}}/owners/{{.ID}}" method="post">
        <input type="submit" value="Add {{.Name}} as an owner">
    </form>
</li>
{{end}}
```

Inside `range`, dot is the current person, so `{{.ID}}` is the id of the person. To reach the account, which is outside the loop, the template uses `$`: it always means the data that was passed to the template, whatever dot happens to be. `{{$.Account.ID}}` is therefore the id of the account on the page.

The data of this template has three parts, and the handler collects them into an anonymous struct:

```go
render(w, "account.html", struct {
	Account   Account
	Accounts  []Account
	NotOwners []Person
}{account, all, notOwners})
```

An anonymous struct is handy for data that only one template uses: there is no need to name a type for it.

### Optional relationships and NULL

Not every relationship is mandatory. Suppose an aircraft may have a home airport, but does not need one. The foreign key column is then allowed to be `NULL`:

```sql
CREATE TABLE IF NOT EXISTS aircraft (
	id         INTEGER PRIMARY KEY,
	name       TEXT NOT NULL,
	airport_id INTEGER REFERENCES airport (id) -- NULL: no home airport
);
```

To list all aircraft with their home airports, an ordinary `JOIN` is not enough: it only returns rows that have a match on both sides, so aircraft without a home airport would disappear. A `LEFT JOIN` keeps every row of the left table and fills the columns of the right table with `NULL` when there is no match:

```sql
SELECT aircraft.id, aircraft.name, airport.id, airport.name
FROM aircraft
LEFT JOIN airport ON airport.id = aircraft.airport_id
```

A `NULL` cannot be scanned into an ordinary `int64` or `string`; `Scan` returns an error. The `database/sql` package has types for columns that may be `NULL`: `sql.NullInt64`, `sql.NullString` and so on, or the generic `sql.Null[T]`. Each has a `Valid` field that tells whether the value was present:

```go
var a Aircraft
var airportID sql.NullInt64
var airportName sql.NullString
if err := rows.Scan(&a.ID, &a.Name, &airportID, &airportName); err != nil {
	return nil, err
}
if airportID.Valid {
	a.Airport = &Airport{ID: airportID.Int64, Name: airportName.String}
}
```

In the struct, a pointer field expresses "maybe": `Airport *Airport` is `nil` when the aircraft has no home airport. A template can test it with `{{if .Airport}}`.

### Related lists: two queries and a map

The bank page needed the branches of *one* bank, and fetched them with a second query. A page that lists *every* airport with its aircraft needs the related rows of many rows at once. Running one query per airport would work, but the number of queries would grow with the number of airports. Instead, fetch all the airports with one query and all the aircraft that have a home airport with another, and put them together in Go:

```go
// Query 1 has filled the slice airports, and its rows are closed.
byID := map[int64]*Airport{}
for i := range airports {
	byID[airports[i].ID] = &airports[i]
}

// Query 2 fetches every aircraft that has a home airport, with its
// airport_id. Then, for each of its rows:
if airport := byID[airportID]; airport != nil {
	airport.Aircraft = append(airport.Aircraft, aircraft)
}
```

1. The map leads from the id of an airport to the airport itself. It holds *pointers* into the slice, `&airports[i]`, so that a change made through the map changes the airport in the slice and not a copy of it.
2. Each aircraft row carries the id of its home airport. `byID[airportID]` finds that airport without searching the slice, and the aircraft is appended to its list.
3. After the second loop, every airport in the slice has its aircraft. That took two queries, however many airports there are.

> **A trap with one connection.** Finish reading the rows of one query before you run the next. `openDatabase` gives the application exactly one database connection, and that connection is busy for as long as a `rows` is open. A query run *inside* a `for rows.Next()` loop therefore waits for a connection that its own loop is holding, and it waits forever: the page never answers. Read all the rows into a slice, let `rows.Close()` run, and only then run the next query. The tests of this chapter give a handler five seconds, and then stop with a message that points here.

### Exercise 3.3: Airports and Aircraft

*Template: `exercises/part03/03_03_AirportsAndAircraft`*

The starter code contains an application for managing aircraft and airports: you can already add both. Your task is to make it possible to set the home airport of an aircraft. Every aircraft has at most one home airport, but many aircraft can share the same home airport. Do not change the HTML templates.

**Part 1: the data.**

1. Add a nullable column `airport_id` to the `aircraft` table. It is a foreign key to `airport`.
2. Change `aircraftRepository.FindAll` so that it also fills in the `Airport` field of every aircraft that has a home airport.
3. Change `airportRepository.FindAll` so that it also fills in the `Aircraft` field of every airport: the aircraft whose home airport it is. Use the two queries and the map of the previous section, and mind the trap described there: a query for the aircraft inside the loop that reads the airports never returns.

**Part 2: assigning the airport.** The aircraft page already shows a form for every aircraft without a home airport. It sends a POST request to `/aircraft/{id}/airport`, where `{id}` is the id of the aircraft, with the form field `airportId`. Register a handler for it that sets the home airport of the aircraft, and then redirects the browser to `/aircraft`.

A request that names something that does not exist follows the rule of this chapter:

- An aircraft id that is not a number, or that matches no aircraft, is answered with 404: it is in the path.
- An `airportId` that is not a number, or that matches no airport, is answered with 400: it comes from the form.

Two things help here. `errors.go` contains `isForeignKeyViolation`, which recognises an `UPDATE` that the foreign key refused. And an `UPDATE` whose `WHERE` matches no row is not an error at all: it simply changes nothing. The result of `Exec` tells how many rows were changed:

```go
result, err := repo.db.Exec("UPDATE aircraft SET ... WHERE id = ?", ...)
if err != nil {
	return err
}
n, err := result.RowsAffected() // 0 means that no aircraft has that id
```

This is a longer exercise: plan about twice the time of the others.

## 3.2 Transactions

> **Learning objectives**
>
> - You know what a database transaction is and why it is needed.
> - You can run several statements in one transaction with `database/sql`.
> - You can write a program that uses transactions to keep its data consistent.

The usual definition of a transaction is this: *a transaction consists of one or more database operations that are carried out, in order, as a single unit. If any of the operations fails, all of them are undone, and the database is returned to the state it was in before the transaction began.*

Transactions keep a database consistent, and they make sure that nobody ever sees a half-finished change.

The classic example is a bank transfer. Moving money takes two updates: subtracting from one account and adding to another. Here is a first attempt:

```go
func (repo *accountRepository) Transfer(fromID, toID int64, amount Cents) error {
	if _, err := repo.db.Exec("UPDATE account SET balance = balance - ? WHERE id = ?", amount, fromID); err != nil {
		return err
	}

	// If the program fails here -- the server crashes, the power goes,
	// the second statement hits an error -- the money is gone.

	_, err := repo.db.Exec("UPDATE account SET balance = balance + ? WHERE id = ?", amount, toID)
	return err
}
```

Each `Exec` on its own is atomic: an `UPDATE` either happens completely or not at all. But nothing ties the two statements together. If the first succeeds and the second does not, money has been taken from one account and never added to the other.

### Transactions in Go

In `database/sql`, a transaction is started with `db.Begin`, which returns a `*sql.Tx`. A `Tx` has the same `Exec`, `Query` and `QueryRow` methods as a `DB`, but everything run through it belongs to the transaction. At the end, `tx.Commit()` makes the changes permanent, or `tx.Rollback()` throws them away.

Here is the smallest transfer that is a transaction:

```go
func (repo *accountRepository) Transfer(fromID, toID int64, amount Cents) error {
	tx, err := repo.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec("UPDATE account SET balance = balance - ? WHERE id = ?", amount, fromID); err != nil {
		return err
	}
	if _, err := tx.Exec("UPDATE account SET balance = balance + ? WHERE id = ?", amount, toID); err != nil {
		return err
	}
	return tx.Commit()
}
```

1. `Begin` starts the transaction. From here until the commit or the rollback, the database connection belongs to `tx`.
2. `defer tx.Rollback()` is the safety net. It runs when the function returns, whichever `return` that is. After a successful commit it does nothing, so it is safe to defer it unconditionally.
3. Both updates go through `tx`. Nobody else sees their effect yet. If the second one fails, the function returns, and the deferred rollback undoes the first.
4. `tx.Commit()` makes both changes permanent at the same moment. A commit can fail too, so its error is returned.

The pattern is always the same: begin, `defer tx.Rollback()`, do the work through `tx`, and `return tx.Commit()` at the end. Any `return` before the commit leaves the deferred `Rollback` to undo whatever had been done. And if the program crashes in the middle, the database rolls the unfinished transaction back on its own.

**Everything through `tx`.** Inside a transaction, every statement must go through `tx`, not `repo.db`. A statement run with `repo.db` would need another connection and would not be part of the transaction. With our pool of one connection it is worse: the statement waits forever for the connection that the transaction is holding. If a transaction ever seems to hang, look for a stray `db.` among the `tx.` calls.

### A transfer that can be trusted

The small version ties the two updates together, but it still carries out transfers it should refuse. A negative amount moves money backwards. Nothing checks that the source account has enough money. And an `UPDATE` whose `WHERE` matches no row is not an error, so a transfer to an account that does not exist takes the money and commits.

The transfer of the bank system, in `accounts.go` of the example, closes these gaps:

```go
func (repo *accountRepository) Transfer(ctx context.Context, fromID, toID int64, amount Cents) error {
	if amount <= 0 {
		return errInvalidAmount // a negative amount would move money backwards
	}
	tx, err := repo.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	// Rollback does nothing if the transaction has been committed, so
	// deferring it undoes the transaction on every early return.
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx,
		"UPDATE account SET balance = balance - ? WHERE id = ? AND balance >= ?", amount, fromID, amount)
	if err := checkOneRow(result, err); errors.Is(err, errNoSuchAccount) {
		// No row changed: the account is missing, or it is short of money.
		if exists, err := accountExists(ctx, tx, fromID); err != nil {
			return err
		} else if !exists {
			return errNoSuchAccount
		}
		return errInsufficientFunds
	} else if err != nil {
		return err
	}

	// If the deposit fails -- no such account, or a balance over the
	// limit -- the early return rolls back the withdrawal above.
	if err := credit(ctx, tx, toID, amount); errors.Is(err, errNoSuchAccount) {
		return errNoSuchTarget
	} else if err != nil {
		return err
	}

	return tx.Commit()
}
```

The skeleton is the one from above: begin, deferred rollback, two updates, commit. What is new, from top to bottom:

1. **Not trusting the caller.** `Transfer` begins by refusing an amount that is zero or negative. The handler checks the same thing, but a repository method that moves money should not depend on every future caller remembering to.
2. **A context.** `BeginTx` and `ExecContext` do what `Begin` and `Exec` do, and take a `ctx` as their first argument. The box below says what it is for.
3. **Letting the database check the balance.** The withdrawal has the condition `AND balance >= ?`, so it matches only if the account has enough money. Checking the balance in the same statement that changes it means that no other request can spend the money between our check and our update. As a last line of defence, the schema has a `CHECK` on the balance, which makes the database refuse any update that would leave it negative.
4. **Checking that the update did something.** `checkOneRow` is a helper of the example. It looks at `result.RowsAffected()` and returns `errNoSuchAccount` unless exactly one row was changed. For the withdrawal, "no row" has two possible causes, so `Transfer` asks `accountExists` — one `SELECT EXISTS (...)`, run through the same `tx` — whether the account is missing or merely short of money.
5. **The deposit.** `credit` is the deposit half. It is a function of its own because the deposit form of the account page uses it too. It runs `UPDATE account SET balance = balance + ? WHERE id = ? AND balance <= ?`, and reports whether the account was missing or already too full. It takes a small interface instead of a `*sql.Tx`, so it works both inside a transaction and directly on the database. `Transfer` renames its "missing" to `errNoSuchTarget`, so that the handler can tell the two accounts apart. Whatever goes wrong here, the `return` rolls back the withdrawal.

> **What is a context?** A `context.Context` is a value that travels with a request and carries its *cancellation*. When the browser goes away, the context of the request is cancelled, and code that is waiting — here, for the database — can stop instead of finishing work nobody is waiting for: `database/sql` rolls the transaction back. The rule of thumb is short. A handler passes `r.Context()` down to the functions it calls, as their first parameter, which is called `ctx` by convention. Code that has no request, such as a test or `main`, passes `context.Background()`, a context that is never cancelled. Most `database/sql` methods have a `...Context` variant that takes one. Sections 5.1 and 7.4 look at contexts more closely.

> **Limits on amounts.** Numbers in a computer have limits, and money code must respect them. An `int64` holds about nine quintillion, so the cents of a huge typed-in amount can overflow it: in Go, multiplying a large positive number by 100 can wrap around to a negative one. SQLite has its own surprise: when an integer sum overflows, it quietly turns the result into a floating-point number, which our code can no longer scan into `Cents`.
>
> The example avoids both with one business rule: no amount and no balance may exceed `maxCents`, one trillion in whole units of money, which is 100 trillion cents. Three places enforce it:
>
> - `parseCents` accepts `12`, `12.3` and `12.30`: digits, and if there is a decimal point, one or two digits after it. It refuses `12.` and `.5`, and it refuses any sign: `strconv.ParseInt` alone would read `1.+5` as 1.05. It compares the whole units against the limit *before* multiplying by 100.
> - `credit` adds money only `WHERE balance <= ?`, with the limit minus the amount as the argument.
> - The schema has `CHECK (balance BETWEEN 0 AND 100000000000000)`, the same rule in cents, enforced by the database.
>
> With both numbers at most 100 trillion cents, their sum is nowhere near the limits of `int64`.
>
> Changing a `CHECK` is a change to the schema, and `CREATE TABLE IF NOT EXISTS` does not change a table that already exists. A real application would *migrate* the table: create a new one with the new rule, copy and check the rows, and swap the tables in a transaction. Tools such as [goose](https://github.com/pressly/goose) and [golang-migrate](https://github.com/golang-migrate/migrate) keep track of which migrations a database has had. The example's data is disposable, so it does something simpler: when it starts, it reads the definition of the `account` table from `sqlite_master`, and if the table has an older check, it stops and asks you to delete `database.db`.

The handler turns the expected errors into a status by the rule of Section 3.1. The source account is named in the path, `/accounts/{id}/transfer`, so a missing one is a 404. The target account comes from the form field `toId`, so a missing one is a 400, like every other transfer that the form asks for and that cannot be carried out. Everything else is a 500:

```go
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
```

A `switch` without a value runs the first `case` whose condition is true, and a `case` with several conditions separated by commas runs if any of them is.

### Where transactions belong

Go does nothing behind your back. A transaction exists when you begin one, and a change reaches the database when you write the `UPDATE`. The question is only where to put the transaction. A good rule is that a transaction covers one *unit of work* — something that must happen completely or not at all, like a transfer — and that it lives in the repository method that carries out that unit, as above. The handler then does not need to know about transactions at all.

> **Coming from Spring?** A method marked `@Transactional` runs inside a transaction, which the framework begins before the method and commits after it. Spring also tracks every object loaded during the transaction and saves the changed ones at the end, so a JPA program can change a balance with `account.setBalance(...)` and never call `save`. In Go you write the `Begin`, the `UPDATE` and the `Commit` yourself.

> **Read-only transactions and consistent reads.** A transaction is also useful for reading. Two queries run one after another can see different states of the database, if another request changes something in between. Run inside one transaction, they see a consistent snapshot. `db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})` *asks* for a transaction that is only allowed to read. What that means is up to the driver: PostgreSQL refuses every write in such a transaction and can run it more cheaply, but the SQLite driver of this book ignores the option, and an `INSERT` in a "read-only" transaction succeeds. Treat `ReadOnly` as a statement of intent and an optimisation, not as a safety net, unless you have checked what your database does with it.

### Exercise 3.4: Bank Transfer

*Template: `exercises/part03/03_04_BankTransfer`*

The starter code contains a simple application for managing accounts and transferring money between them. Its transfer has problems: under some circumstances money disappears, and under others it appears out of nowhere.

Find out what fixes the transfer needs, and make them. When you are done:

- A valid transfer moves the money from one account to the other.
- A transfer that cannot be carried out — the amount is zero or negative, the source account does not have enough money, or either account does not exist — is answered with `400 Bad Request` and changes no balance at all.
- No sequence of requests can create or destroy money. That includes a transfer from an account to itself: refuse it with 400 or let it through, as you like, but the balance must not change.

Both accounts are named in the form here, which is why a missing one is a 400 and not a 404. Look closely at the order of the two updates in the starter code, and at the `CHECK` constraint in the schema. Try a few transfers in the browser before you change anything, and watch the total amount of money.

## 3.3 The N+1 Query Problem

> **Learning objectives**
>
> - You know what the N+1 query problem means.
> - You can give examples of situations where it can occur.
> - You know ways to avoid it.
> - You can see which queries your application runs.

A web page that shows a list often needs data from more than one table. There are two ways to fetch it: (1) fetch the related rows together with the main rows, or (2) fetch the main rows first, and then the related rows of each one separately, when they are needed.

The second way is a trap. Here is a naive version of the account list of the bank system, which shows the number of owners of each account:

```go
accounts, err := repo.findAccounts() // 1 query
if err != nil {
	return nil, err
}
for i := range accounts {
	// 1 more query for every account
	err := repo.db.QueryRow(
		"SELECT COUNT(*) FROM account_owner WHERE account_id = ?", accounts[i].ID,
	).Scan(&accounts[i].OwnerCount)
	if err != nil {
		return nil, err
	}
}
```

The first query fetches the accounts. Then every account costs one more query, so a list of N accounts takes 1 + N queries. This is called the **N+1 query problem**: something that looks like showing a list turns into a flood of queries, one for each row.

With ten accounts on the development database, nobody notices. With ten thousand accounts in production, the page makes ten thousand and one round trips to the database, and every user waits.

Notice that the naive code finishes reading all the accounts before it starts the extra queries. That is the trap with one connection from Section 3.1: with our pool of one connection, the extra queries inside a `for rows.Next()` loop would wait forever. With a bigger pool they would run, and the page would have the same N+1 problem.

> **Coming from Spring?** An ORM makes N+1 easy to cause without writing a single query. Related objects are loaded *lazily*, so a template that prints `account.owners.size()` for every account runs one hidden query per account. JPA's answer is an *entity graph*, which tells the ORM to fetch a relationship together with the main objects, and the setting `spring.jpa.show-sql=true` prints the queries so that you can see them. The fixes below are the same ideas, written by hand.

### Fixing the problem

There are several ways out:

- **Remove the feature.** How important is it to show the number of owners on the list page? Sometimes the best query is the one you do not make.
- **Denormalise.** Add a column `owner_count` to the `account` table and keep it up to date whenever owners are added or removed. Reading becomes trivial, but writing becomes more complicated, and the copy can go out of sync with the real data.
- **Let the database do the work in one query.** This is usually the best option. SQL can count the owners of every account in the same query that fetches the accounts.

Here is the account list of the bank system, with one query:

```go
rows, err := repo.db.Query(`
	SELECT account.id, account.balance, bank.name, COUNT(account_owner.person_id)
	FROM account
	JOIN bank ON bank.id = account.bank_id
	LEFT JOIN account_owner ON account_owner.account_id = account.id
	GROUP BY account.id
	ORDER BY account.id`)
```

The `LEFT JOIN` keeps accounts without owners, `GROUP BY account.id` collapses the rows of each account into one, and `COUNT(account_owner.person_id)` counts the owners — zero for an account without any, because `COUNT` of a column skips `NULL` values.

When a page needs the related rows themselves, not just a count, there are two common approaches:

**One query with a join.** Join the tables and assemble the structs while reading the rows. For a one-to-one or many-to-one relationship, such as a person and their address, each row of the result is complete in itself:

```sql
SELECT person.id, person.first_name, address.street
FROM person
JOIN address ON address.id = person.address_id
```

**Two queries, then put them together in Go.** For a one-to-many list, such as airports and their aircraft, use the technique of "Related lists: two queries and a map" in Section 3.1: one query for all the airports, one for all the aircraft, and a map from id to airport to attach each aircraft to its airport. That is two queries however many airports there are — a fixed number instead of N+1.

Whichever way you choose, the goal is the same: make the number of queries independent of the amount of data.

### Seeing the queries

How do you notice an N+1 problem? The simplest way is to look at the queries the application runs. With `database/sql`, you can wrap the database in a type of your own that logs every query before running it. Exercise 3.5 includes one:

```go
type queryLogger struct {
	*sql.DB
	logger  *log.Logger
	queries atomic.Int64
}

func (q *queryLogger) Query(query string, args ...any) (*sql.Rows, error) {
	q.record(query, args)
	return q.DB.Query(query, args...)
}

// QueryRow and Exec are wrapped in the same way.
```

`queryLogger` *embeds* a `*sql.DB`: all the methods of `sql.DB` become methods of `queryLogger`, except the ones it defines itself. Its own `Query` counts the query, logs it, and then calls the embedded `DB`'s `Query`. Code that uses a `*queryLogger` can call `Query` as before, and every call shows up in the log:

```
2026/11/27 09:12:01 SQL: SELECT id, first_name, last_name, address_id FROM person ORDER BY ... []
2026/11/27 09:12:01 SQL: SELECT street FROM address WHERE id = ? [1]
2026/11/27 09:12:01 SQL: SELECT street FROM address WHERE id = ? [2]
2026/11/27 09:12:01 SQL: SELECT street FROM address WHERE id = ? [3]
...
```

A screenful of nearly identical queries for one page view is the unmistakable signature of N+1.

At the same time, do not spend your time optimising things that do not matter. Donald Knuth's famous warning — "premature optimization is the root of all evil" — is about exactly this: most code is fast enough, and the effort belongs in the few places that are not. Fix N+1 problems when you find them, and look for them in pages that list many rows; but write the simple version first, and measure.

### Exercise 3.5: Names and Addresses

*Template: `exercises/part03/03_05_NamesAndAddresses`*

The starter code contains an application with persons and addresses. Each person lives at one address, and many persons can live at the same address. The application lists all the persons in the database with their addresses. The database comes with 200 addresses and 1,000 persons.

The current solution suffers from the N+1 query problem. Start the application with `go run .`, open the page and look at the log.

Fix the problem: change `personRepository.FindAll` so that the list of persons and their addresses is fetched with **one** SQL query. Keep the order of the list: by last name, and by first name within the same last name. The application uses the `queryLogger` described above, and the tests count the queries a page view makes and check the order.

On your own computer, with a database file on a fast disk, you may not notice any slowness at all. Over a network, with a database server in another building, each of those 1,001 queries costs a round trip.

## 3.4 Filtering, Ordering and Limiting Results

> **Learning objectives**
>
> - You know how to write repository methods that filter rows by criteria.
> - You can order the results of a query and limit their number.
> - You know how to split long lists into pages.

We often want the results of a query in a particular order, or only some of them. It is tempting to fetch everything and sort or filter it in Go, but then the application does exactly the work that databases are built for — and copies every row from the database into the program just to throw most of them away. Let the database do it: it can use indexes, and it sends only the rows you need.

### Filtering

A query that returns only the rows matching a criterion has a `WHERE` clause. In the bank system, a user might search for branches by address:

```go
func (repo *branchRepository) FindByAddress(address string) ([]Branch, error) {
	rows, err := repo.db.Query("SELECT id, address FROM branch WHERE address = ?", address)
	// ... the usual loop
}
```

and the branch at an address of a particular bank:

```go
func (repo *branchRepository) FindByAddressAndBank(address string, bankID int64) (Branch, error) {
	var b Branch
	err := repo.db.QueryRow(
		"SELECT id, address FROM branch WHERE address = ? AND bank_id = ?", address, bankID,
	).Scan(&b.ID, &b.Address)
	return b, err
}
```

The query is right there to read, and you can write any query SQL allows: `LIKE` for partial matches, ranges with `BETWEEN`, and so on. To find addresses that *contain* a search term, for example, use `WHERE address LIKE '%' || ? || '%'` — `||` joins strings in SQL — and still pass the term itself as a parameter.

> **Coming from Spring?** Spring Data generates such queries from method *names*: declaring `List<Branch> findByAddress(String address)` in a repository interface is enough. In Go the method is a few lines longer, and the SQL is yours to write.

### Ordering and limiting

`ORDER BY` sorts the results, `DESC` reverses the order, and `LIMIT` caps the number of rows:

```sql
SELECT id, name FROM bank ORDER BY name DESC LIMIT 10
```

returns the first ten banks in reverse alphabetical order. An `ORDER BY` can have several columns — `ORDER BY last_name, first_name` sorts by first name within each last name — and without any `ORDER BY`, the database may return rows in whatever order is convenient for it, which can change from one query to the next. If the order matters, say so.

### Pages

A list with thousands of rows is not useful on one page. *Pagination* shows a fixed number of rows at a time, with links to the next and previous pages. `OFFSET` skips a number of rows before `LIMIT` starts counting, so page `p` of size `n` is:

```sql
SELECT id, name FROM bank ORDER BY name LIMIT ? OFFSET ?   -- n, p*n
```

The bank system lists banks ten at a time. The page number comes from the query parameter `page`, and defaults to 0:

```go
const banksPerPage = 10

func (repo *bankRepository) FindPage(page, size int) ([]Bank, error) {
	rows, err := repo.db.Query("SELECT id, name FROM bank ORDER BY name LIMIT ? OFFSET ?", size, page*size)
	// ... the usual loop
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
```

A request to `/banks` shows the first ten banks, `/banks?page=1` the next ten, and so on. Counting pages from 0 in the address keeps the arithmetic simple: the offset is `page*size`. People count from 1, so the template gets `Number`, which is `page + 1`, to show: `/banks?page=1` says "Page 2".

The page number is typed by the user, so it gets the same suspicion as an amount of money: `maxPage` is a constant of the example (a million), and a larger number is treated like a missing one. Without that limit, a page number near the top of `int` would overflow in `page*size` and `page + 1`. The template shows the links only when they lead somewhere:

```html
<p>
    {{if .HasPrev}}<a href="/banks?page={{.Prev}}">Previous page</a>{{end}}
    Page {{.Number}}
    {{if .HasNext}}<a href="/banks?page={{.Next}}">Next page</a>{{end}}
</p>
```

(A full page *probably* means there is a next one. To know for sure, fetch `size + 1` rows and show only `size` of them.)

The important point is that sorting and limiting happen in the database. Compared with fetching every bank and slicing the list in Go, the database sends ten rows instead of all of them — and with an *index* on the sorted column (`CREATE INDEX bank_name ON bank (name)`), it does not even need to look at the others.

> **Deep pages.** `OFFSET` has a weakness: to skip a million rows, the database still has to step over them. For very long lists, *keyset pagination* is faster: instead of a page number, the link carries the last value shown, and the next page asks for `WHERE name > ? ORDER BY name LIMIT 10`. For the lists in this book, `OFFSET` is perfectly fine.

### Exercise 3.6: Last Messages

*Template: `exercises/part03/03_06_LastMessages`*

The starter code contains an application for sending messages. Change it so that the answer to a GET request to `/messages` always contains the five newest messages, ordered by the time they were sent, newest first. Write a repository method that lets the database do the sorting and limiting, and use it in the handler.

Note that a message's id does not tell its age: messages may be imported from elsewhere with any ids. Order by the time stamp, `created_at`.

**Optional: pages.** When the five newest messages work, add pages in the way `listBanks` does it: `/messages?page=1` shows the next five messages, `/messages?page=2` the five after those, with links to the previous and the next page. You will need to pass the template more than the list of messages, so this is the one time you change `messages.html`. The tests do not check the pages, but they must keep passing: without a `page` parameter, the answer contains the five newest messages.

### Dates

The last exercise of the chapter stores dates. SQLite has no special date type; the usual approach is to store a date as text in the form `YYYY-MM-DD`, which also sorts correctly as text. Go's `time` package has a ready-made layout for that format, `time.DateOnly`:

```go
date, err := time.Parse(time.DateOnly, r.FormValue("examDate")) // "2027-05-20"
if err != nil {
	http.Error(w, "the date must be in the form YYYY-MM-DD", http.StatusBadRequest)
	return
}
_, err = db.Exec("INSERT INTO exam (subject, exam_date) VALUES (?, ?)", subject, date.Format(time.DateOnly))
```

Reading works the other way around: scan the column into a `string`, then `time.Parse` it. A browser's `<input type="date">` sends its value in exactly this format.

Go writes date layouts as an example of one particular moment, *Mon Jan 2 15:04:05 MST 2006*: `time.DateOnly` is just the string `"2006-01-02"`. A template can format a `time.Time` the same way, by calling its `Format` method: `{{.Date.Format "2006-01-02"}}`.

### Named templates

The pages of the next exercise share a header with links. Instead of copying it into every page, `header.html` *defines* a named template:

```html
{{define "header"}}
<header>
    <ul>
        <li><a href="/exams">Exams</a></li>
        <li><a href="/questions">Questions</a></li>
    </ul>
</header>
{{end}}
```

and every page includes it with `{{template "header"}}`. Because `render` parses all the files of the `templates` folder into one set, every page can use the templates defined in the others. Chapter 6 builds whole page layouts this way.

### Exercise 3.7: Exams and Questions

*Template: `exercises/part03/03_07_ExamsAndQuestions`*

Complete an application for managing exams and exam questions. The HTML templates are ready (do not change their structure), and so are the types `Exam` and `Question` and the routes, whose handlers do nothing useful yet. `errors.go` contains `isForeignKeyViolation`. An exam can have many questions, and one question can appear in many exams.

1. In `db.go`, add the join table that connects exams and questions.
2. Write repositories for exams and questions.
3. Implement the handlers in `routes.go`:
    - `GET /questions` lists all questions, and `POST /questions` adds a question with the title and content from the form.
    - `GET /exams` lists all exams **ordered by the exam date**, earliest first, and `POST /exams` adds an exam with the subject and date from the form. A date that is not a valid `YYYY-MM-DD` date is answered with 400.
    - `GET /exams/{id}` shows one exam with the questions that belong to it, and below them the list of *all* the questions in the database, each with a button that adds it to the exam. The second list is not filtered: a question that is already in the exam is listed there too. An exam that does not exist is answered with 404.
    - `POST /exams/{examID}/questions/{questionID}` adds the question to the exam and redirects the browser back to the page of the exam. Adding the same question twice must not cause an error. Both ids are in the path, so an exam or a question that does not exist is answered with 404, and so is an id that is not a number.

Read the templates to see what data each one expects. Note that the exam page shows the *content* of a question only for the questions that belong to the exam.

This is a longer exercise: plan about twice the time of the others.

> **Escaping again.** It is tempting to insert the content of a question into the page *without* escaping, so that question authors can use HTML. That would also let any question author run scripts in the browser of everyone who views the exam. `html/template` escapes the content, and the templates show it inside `<pre>` to keep its line breaks. If you ever need to insert trusted HTML, `html/template` has a type for it, `template.HTML` — but think twice about where that HTML comes from.

## 3.5 Summary

In this chapter we built applications with several related tables. We modelled one-to-many relationships with foreign keys and many-to-many relationships with join tables, and turned on foreign key checks in SQLite. We read related data with joins, handled optional relationships with `LEFT JOIN`, `sql.NullInt64` and pointer fields, and passed rich data to templates with anonymous structs and `$`. We agreed on one rule for things that do not exist: 404 for an id in the path, 400 for an id in a form. We grouped the two halves of a bank transfer into a transaction with `BeginTx`, `defer tx.Rollback()` and `Commit`, and let the database guard the balance. We met the N+1 query problem, learned to spot it in a query log, and fixed it with joins, aggregates and a fixed number of queries. Finally, we let the database filter, order and limit our results, and split a long list into pages.

In the next chapter we look at files and media types, how to structure larger applications, configuration, testing, and how to put an application on a server for others to use.

Before moving on, take a moment to reflect. Pick a page from any application you use daily — a shop, a social network, a mail client — and think about which tables it probably reads, and how many queries a naive implementation would need. Then write a multiple-choice question that would test whether another reader has understood why the withdrawal and the deposit of a transfer must be in the same transaction, and answer it.
