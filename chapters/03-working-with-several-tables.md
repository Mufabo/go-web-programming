# Working with Several Tables

After this chapter you can build web applications that create and use several related database tables. You can model one-to-many and many-to-many relationships with foreign keys and join tables, and you know how to add data to such relationships from your application. You know how to group several queries into a database transaction. You know the N+1 query problem and some ways to avoid it. You can sort and limit the data you fetch from the database, and split long lists into pages.

The example application of this chapter, a bank system, is in the exercise folder `exercises/part03/03_00_BankSystem`. It is not an exercise: run it, read it, and experiment with it while you read the chapter.

The chapter is designed as about one week of work.

## 3.1 Several Tables and References Between Them

> **Learning objectives**
>
> - You can define database tables and the relationships between them.
> - You know how one-to-many and many-to-many relationships are represented with foreign keys and join tables.
> - You know how an ORM describes the same relationships, and what the "owner" of a relationship means.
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

### How an ORM describes relationships

In an object-oriented language, the natural way to express these relationships is with references between objects. The original version of this course wrote the bank system in Java like this:

```java
public class Bank {
    private String name;
    private List<Branch> branches = new ArrayList<>();
    private List<Account> accounts = new ArrayList<>();
}

public class Account {
    private BigDecimal balance = new BigDecimal(0);
    private Bank bank;
    private List<Person> owners = new ArrayList<>();
}
```

A bank has a list of its accounts, and an account has a reference to its bank. An ORM such as JPA turns these classes into tables, guided by annotations such as `@OneToMany`, `@ManyToOne` and `@ManyToMany`. The annotations also have to say which side of a two-way relationship is its *owner*, using a parameter called `mappedBy`: when the list of accounts of a bank and the bank of an account describe the same relationship, the ORM needs to know which one to store. If a program changes only the side that is not the owner, the change silently never reaches the database. Getting `mappedBy` right is a classic stumbling block in JPA.

The idea of an owner comes straight from how relational databases store relationships, and once you see the tables, it is no mystery at all. Since we write our SQL ourselves, let us look at the tables directly.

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

"The accounts of bank 3" is then simply a query: `SELECT ... FROM account WHERE bank_id = 3`. The bank's list of accounts in the Java class is not stored anywhere; it is derived from the foreign keys of the accounts. That is exactly why JPA calls the account side the owner of the relationship — it is the side that holds the column.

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

> **Money and floating-point numbers.** Notice that the balance is an `INTEGER` — a number of *cents*. Floating-point numbers cannot represent most decimal fractions exactly: with `a, b := 0.1, 0.2`, the comparison `a+b == 0.3` is `false` in Go, because the sum is 0.30000000000000004. (Written with the literals alone, `0.1 + 0.2 == 0.3` is `true`: Go calculates constant expressions exactly, and the rounding happens only once the numbers are stored in `float64` variables — as every number read from a form or a database is.) For money, that is unacceptable. Java programs use the class `BigDecimal`; a common and simple solution in Go is to count in the smallest unit of the currency. The example defines a type for it:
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

How should the Go structs look? An ORM wants one class per table, connected into a graph of objects that mirrors the relationships. Without an ORM, we are free to shape the structs around what the application needs to show. In the bank system:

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

This is a real difference in approach. An ORM fetches related objects for you, usually *lazily*: the first time a program touches `bank.getBranches()`, a query runs in the background. That is convenient, but it hides how many queries a page makes — a theme we return to in Section 3.3. In Go, every query is a line of code you wrote, and the cost of a page is visible in its repository methods.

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

If no bank has the id `bankID`, the foreign key makes the `INSERT` fail with an error, and the application cannot create a branch that belongs to nowhere. That error is not the server's fault, though: somebody asked for a bank that does not exist. The repository therefore translates it into an error of its own, `errNoSuchBank`, which the handler can tell apart from a real failure. `isForeignKeyViolation` is a three-line helper in `errors.go` of the example. It has to ask the database driver, because `database/sql` has no common way of saying which rule a statement broke.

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

`pathID` is a small helper of the example: it parses a path wildcard as an id, and answers 404 if it is not a number. A number that matches no bank gets the same answer, 404 Not Found, because the address `/banks/999/branches` names something that does not exist. Only an error we did not expect becomes a 500.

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

Without `OR IGNORE`, adding an existing pair would violate the primary key and fail with an error. `INSERT OR IGNORE` is SQLite's way of saying "insert unless the row would break a uniqueness rule"; PostgreSQL writes the same thing as `INSERT ... ON CONFLICT DO NOTHING`. It does not ignore foreign keys: a pair that names an account or a person that does not exist is still refused, and as with the branches, the handler answers that with a 404.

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

### Exercise 3.3: Airports and Aircraft

*Template: `exercises/part03/03_03_AirportsAndAircraft`*

The template contains an application for managing aircraft and airports: you can already add both. Your task is to make it possible to set the home airport of an aircraft. Every aircraft has at most one home airport, but many aircraft can share the same home airport. Do not change the HTML templates.

**Part 1: the data.**

1. Add a nullable column `airport_id` to the `aircraft` table. It is a foreign key to `airport`.
2. Change `aircraftRepository.FindAll` so that it also fills in the `Airport` field of every aircraft that has a home airport.
3. Change `airportRepository.FindAll` so that it also fills in the `Aircraft` field of every airport: the aircraft whose home airport it is.

**Part 2: assigning the airport.** The aircraft page already shows a form for every aircraft without a home airport. It sends a POST request to `/aircraft/{id}/airport`, where `{id}` is the id of the aircraft, with the form field `airportId`. Register a handler for it that sets the home airport of the aircraft, and then redirects the browser to `/aircraft`.

This exercise is worth two exercises.

## 3.2 Transactions

> **Learning objectives**
>
> - You know what a database transaction is and why it is needed.
> - You can run several statements in one transaction with `database/sql`.
> - You can write a program that uses transactions to keep its data consistent.

You may remember the definition of a transaction from a databases course: *a transaction consists of one or more database operations that are carried out, in order, as a single unit. If any of the operations fails, all of them are undone, and the database is returned to the state it was in before the transaction began.*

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

In `database/sql`, a transaction is started with `db.BeginTx`, which returns a `*sql.Tx`. A `Tx` has the same `Exec`, `Query` and `QueryRow` methods as a `DB` (and their `...Context` variants), but everything run through it belongs to the transaction. At the end, `tx.Commit()` makes the changes permanent, or `tx.Rollback()` throws them away.

Here is the transfer of the bank system:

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
	if err := credit(ctx, tx, toID, amount); err != nil {
		return err
	}

	return tx.Commit()
}
```

The deposit half is a function of its own, `credit`, because the deposit form of the account page uses it too. It runs `UPDATE account SET balance = balance + ? WHERE id = ? AND balance <= ?`, and reports whether the account was missing or already too full. It takes a small interface instead of a `*sql.Tx`, so it works both inside a transaction and directly on the database; see `accounts.go` in the example.

The pattern is always the same: begin, `defer tx.Rollback()`, do the work through `tx`, and `return tx.Commit()` at the end. Any `return` before the commit — because of an error, or because the transfer turned out to be impossible — leaves the deferred `Rollback` to undo whatever had been done. After a successful commit, the deferred `Rollback` does nothing. And if the program crashes in the middle, the database rolls the unfinished transaction back on its own.

Some details are worth a closer look.

**Checking that each update did something.** An `UPDATE` whose `WHERE` matches no rows is not an error: it simply changes nothing. `checkOneRow` looks at `result.RowsAffected()` and turns "zero rows" into an error, so a transfer to an account that does not exist fails — and rolls back the withdrawal. For the withdrawal itself, "zero rows" has two possible causes, so `Transfer` asks `accountExists` — a one-line `SELECT EXISTS` run through the same `tx` — whether the account is missing or merely short of money.

**Not trusting the caller.** `Transfer` begins by refusing an amount that is zero or negative. The handler checks the same thing, but a repository method that moves money should not depend on every future caller remembering to: with a negative amount, the two updates would quietly move the money in the opposite direction.

**Letting the database check the balance.** The withdrawal has the condition `AND balance >= ?`, so it only matches if the account has enough money. Checking the balance in the same statement that changes it means that no other request can spend the money between our check and our update. As a last line of defence, the schema has a `CHECK` on the balance, which makes the database refuse any update that would leave a negative balance.

**Limiting amounts.** Numbers in a computer have limits, and money code must respect them. An `int64` holds about nine quintillion, so the cents of a huge typed-in amount can overflow it: in Go, multiplying a large positive number by 100 can wrap around to a negative one. SQLite has its own surprise: when an integer sum overflows, it quietly turns the result into a floating-point number, which our code can no longer scan into `Cents`. The example avoids both with one business rule. No amount and no balance may exceed `maxCents`: one trillion in whole units of money, which is 100 trillion cents. `parseCents` accepts only digits on both sides of the decimal point — `strconv.ParseInt` alone would also take a sign, and read `1.+5` as 1.05 — and compares the whole units against the limit *before* multiplying, and `credit` adds money only `WHERE balance <= ?`, with the limit minus the amount as the argument. With both numbers at most 100 trillion cents, their sum is nowhere near the limits of `int64`. The schema's check is `CHECK (balance BETWEEN 0 AND 100000000000000)`, the same rule in cents, enforced by the database.

Changing a `CHECK` is a change to the schema, and `CREATE TABLE IF NOT EXISTS` does not change a table that already exists. A real application would *migrate* the table: create a new one with the new rule, copy and check the rows, and swap the tables in a transaction. Tools such as [goose](https://github.com/pressly/goose) and [golang-migrate](https://github.com/golang-migrate/migrate) keep track of which migrations a database has had. The example's data is disposable, so it does something simpler: when it starts, it reads the definition of the `account` table from `sqlite_master`, and if the table has an older check, it stops and asks you to delete `database.db`.

**The context.** The handler passes `r.Context()`, the *context* of the request. If the user closes the browser while the transfer is still running, the context is cancelled, and `database/sql` rolls the transaction back instead of finishing work nobody is waiting for. Most `database/sql` methods have a `...Context` variant for this; we look at contexts more closely later in the book.

**Everything through `tx`.** Inside a transaction, every statement must go through `tx`, not `repo.db`. A statement run with `repo.db` would use another connection and not be part of the transaction — and with our pool of one connection, it would wait forever for the connection that the transaction is holding. If a transaction ever seems to hang, look for a stray `db.` among the `tx.` calls.

The handler turns the expected errors into a `404 Not Found` or a `400 Bad Request`, and everything else into a 500:

```go
err = app.accounts.Transfer(r.Context(), fromID, toID, amount)
if errors.Is(err, errNoSuchAccount) {
	http.NotFound(w, r)
	return
} else if errors.Is(err, errInsufficientFunds) || errors.Is(err, errBalanceTooLarge) || errors.Is(err, errInvalidAmount) {
	http.Error(w, err.Error(), http.StatusBadRequest)
	return
} else if err != nil {
	serverError(w, err)
	return
}
```

### Where transactions belong

In Spring, a method marked `@Transactional` runs inside a transaction, which the framework begins before the method and commits after it. Spring also tracks every object loaded during the transaction and saves the changed ones automatically at the end — so a JPA program can change a balance with `account.setBalance(...)` and never call `save` at all.

Go does nothing behind your back. A transaction exists when you begin one, and a change reaches the database when you write the `UPDATE`. The question is only where to put the transaction. A good rule is that a transaction covers one *unit of work* — something that must happen completely or not at all, like a transfer — and that it lives in the repository method that carries out that unit, as above. The handler then does not need to know about transactions at all.

> **Read-only transactions and consistent reads.** A transaction is also useful for reading. Two queries run one after another can see different states of the database, if another request changes something in between. Run inside one transaction, they see a consistent snapshot. `db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})` *asks* for a transaction that is only allowed to read. What that means is up to the driver: PostgreSQL refuses every write in such a transaction and can run it more cheaply, but the SQLite driver of this book ignores the option, and an `INSERT` in a "read-only" transaction succeeds. Treat `ReadOnly` as a statement of intent and an optimisation, not as a safety net, unless you have checked what your database does with it.

### Exercise 3.4: Bank Transfer

*Template: `exercises/part03/03_04_BankTransfer`*

The template contains a simple application for managing accounts and transferring money between them. Its transfer has problems: under some circumstances money disappears, and under others it appears out of nowhere.

Find out what fixes the transfer needs, and make them. When you are done:

- A valid transfer moves the money from one account to the other.
- A transfer that cannot be carried out — the amount is zero or negative, the source account does not have enough money, or either account does not exist — is answered with `400 Bad Request` and changes no balance at all.
- No sequence of requests can create or destroy money.

Look closely at the order of the two updates in the template, and at the `CHECK` constraint in the schema. Try a few transfers in the browser before you change anything, and watch the total amount of money.

## 3.3 The N+1 Query Problem

> **Learning objectives**
>
> - You know what the N+1 query problem means.
> - You can give examples of situations where it can occur.
> - You know ways to avoid it.
> - You can see which queries your application runs.

A web page that shows a list often needs data from more than one table. There are two ways to fetch it: (1) fetch the related rows together with the main rows, or (2) fetch the main rows first, and then the related rows of each one separately, when they are needed.

ORMs usually do the second by default, and they do it *lazily*. In the Java version of the bank system, the account list page printed the number of owners of each account:

```html
<li th:each="account: ${accounts}">
    Account <span th:text="${account.id}">id</span>,
    owners: <span th:text="${account.owners.size()}">count</span>
</li>
```

The controller fetched the accounts with one query. But every time the template touched `account.owners`, the ORM ran another query in the background to fetch the owners of that one account. For a list of N accounts, the page made 1 + N queries. This is called the **N+1 query problem**: something that looks like showing a list turns into a flood of queries, one for each row.

The same thing happens in hand-written code, it is just easier to see. Here is a naive version of the account list in Go:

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

With ten accounts on the development database, nobody notices. With ten thousand accounts in production, the page makes ten thousand and one round trips to the database, and every user waits.

> **A trap with one connection.** Notice that the naive code finishes reading all the accounts before it starts the extra queries. Running a query *inside* a `for rows.Next()` loop would need a second connection while the first is still busy with the rows — and with a pool of one connection, the program would wait forever. With a bigger pool it would work, but slowly: the classic N+1.

### Fixing the problem

There are several ways out:

- **Remove the feature.** How important is it to show the number of owners on the list page? Sometimes the best query is the one you do not make.
- **Denormalize.** Add a column `owner_count` to the `account` table and keep it up to date whenever owners are added or removed. Reading becomes trivial, but writing becomes more complicated, and the copy can go out of sync with the real data.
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

**Two queries, then put them together in Go.** For a one-to-many list, such as airports and their aircraft, fetch all the airports with one query and all the aircraft with another, and attach each aircraft to its airport using a map from id to airport:

```go
byID := map[int64]*Airport{}
for i := range airports {
	byID[airports[i].ID] = &airports[i]
}
// ... then, for each aircraft row:
if airport := byID[aircraftAirportID]; airport != nil {
	airport.Aircraft = append(airport.Aircraft, aircraft)
}
```

That is two queries however many airports there are — a fixed number instead of N+1.

ORMs offer their own tools for the same purpose. In JPA, an *entity graph* tells the ORM to fetch certain relationships together with the main objects, using joins. The goal is the same in every environment: make the number of queries independent of the amount of data.

### Seeing the queries

How do you notice an N+1 problem? The simplest way is to look at the queries the application runs. Spring prints them when the setting `spring.jpa.show-sql=true` is on. With `database/sql`, you can wrap the database in a type of your own that logs every query before running it. Exercise 3.5 includes one:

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

The template contains an application with persons and addresses. Each person lives at one address, and many persons can live at the same address. The application lists all the persons in the database with their addresses. The database comes with 200 addresses and 1,000 persons.

The current solution suffers from the N+1 query problem. Start the application with `go run .`, open the page and look at the log.

Fix the problem: change `personRepository.FindAll` so that the list of persons and their addresses is fetched with **one** SQL query. The application uses the `queryLogger` described above, and the test counts the queries a page view makes.

On your own computer, with a database file on a fast disk, you may not notice any slowness at all. Over a network, with a database server in another building, each of those 1,001 queries costs a round trip.

## 3.4 Filtering, Ordering and Limiting Results

> **Learning objectives**
>
> - You can write repository methods that filter rows by criteria.
> - You can order the results of a query.
> - You can limit the number of results, and split long lists into pages.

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

Spring Data generates such queries from method *names*: declaring `List<Branch> findByAddress(String address)` in a repository interface is enough. In Go, the method is a few lines longer, but the query is right there to read, and you can write any query SQL allows: `LIKE` for partial matches, ranges with `BETWEEN`, and so on. To find addresses that *contain* a search term, for example, use `WHERE address LIKE '%' || ? || '%'` — `||` joins strings in SQL — and still pass the term itself as a parameter.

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

The bank system lists banks ten at a time. The page number comes from the request parameter `page`, and defaults to 0:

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
		Banks            []Bank
		Page, Prev, Next int
		HasPrev, HasNext bool
	}{banks, page, page - 1, page + 1, page > 0, len(banks) == banksPerPage})
}
```

A request to `/banks` shows the first ten banks, `/banks?page=1` the next ten, and so on. The page number is typed by the user, so it gets the same suspicion as an amount of money: `maxPage` is a constant of the example (a million), and a larger number is treated like a missing one. Without that limit, a page number near the top of `int` would overflow in `page*size` and `page + 1`. The template shows the links only when they lead somewhere:

```html
<p>
    {{if .HasPrev}}<a href="/banks?page={{.Prev}}">Previous page</a>{{end}}
    Page {{.Page}}
    {{if .HasNext}}<a href="/banks?page={{.Next}}">Next page</a>{{end}}
</p>
```

(A full page *probably* means there is a next one. To know for sure, fetch `size + 1` rows and show only `size` of them.)

The important point is that sorting and limiting happen in the database. Compared with fetching every bank and slicing the list in Go, the database sends ten rows instead of all of them — and with an *index* on the sorted column (`CREATE INDEX bank_name ON bank (name)`), it does not even need to look at the others.

> **Deep pages.** `OFFSET` has a weakness: to skip a million rows, the database still has to step over them. For very long lists, *keyset pagination* is faster: instead of a page number, the link carries the last value shown, and the next page asks for `WHERE name > ? ORDER BY name LIMIT 10`. For the lists in this book, `OFFSET` is perfectly fine.

### Exercise 3.6: Last Messages

*Template: `exercises/part03/03_06_LastMessages`*

The template contains an application for sending messages. Change it so that the answer to a GET request to `/messages` always contains the five newest messages, ordered by the time they were sent, newest first. Write a repository method that lets the database do the sorting and limiting, and use it in the handler.

Note that a message's id does not tell its age: messages may be imported from elsewhere with any ids. Order by the time stamp, `created_at`.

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

The pages of the next exercise also share a header with links. Instead of copying it into every page, `header.html` *defines* a named template:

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

Complete an application for managing exams and exam questions. The HTML templates are ready (do not change their structure), and so are the types `Exam` and `Question` and the routes, whose handlers do nothing useful yet. An exam can have many questions, and one question can appear in many exams.

1. In `db.go`, add the join table that connects exams and questions.
2. Write repositories for exams and questions.
3. Implement the handlers in `routes.go`:
    - `GET /questions` lists all questions, and `POST /questions` adds a question with the title and content from the form.
    - `GET /exams` lists all exams **ordered by the exam date**, earliest first, and `POST /exams` adds an exam with the subject and date from the form. A date that is not a valid `YYYY-MM-DD` date is answered with 400.
    - `GET /exams/{id}` shows one exam with its questions and a list of all questions that can be added to it. An exam that does not exist is answered with 404.
    - `POST /exams/{examID}/questions/{questionID}` adds the question to the exam and redirects the browser back to the page of the exam. Adding the same question twice must not cause an error.

Read the templates to see what data each one expects. Note that the exam page shows the *content* of a question only for the questions that belong to the exam.

This exercise is worth two exercises.

> **Escaping again.** The original Java version of this exercise printed the content of questions with Thymeleaf's `th:utext`, which inserts text *without* escaping, so that question authors could use HTML. That also lets any question author run scripts in the browser of everyone who views the exam. `html/template` escapes the content, and the templates show it inside `<pre>` to keep its line breaks. If you ever need to insert trusted HTML, `html/template` has a type for it, `template.HTML` — but think twice about where that HTML comes from.

## 3.5 Summary

In this chapter we built applications with several related tables. We modelled one-to-many relationships with foreign keys and many-to-many relationships with join tables, saw why an ORM talks about the "owner" of a relationship, and turned on foreign key checks in SQLite. We read related data with joins, handled optional relationships with `LEFT JOIN`, `sql.NullInt64` and pointer fields, and passed rich data to templates with anonymous structs and `$`. We grouped the two halves of a bank transfer into a transaction with `BeginTx`, `defer tx.Rollback()` and `Commit`, and let the database guard the balance. We met the N+1 query problem, learned to spot it in a query log, and fixed it with joins, aggregates and a fixed number of queries. Finally, we let the database filter, order and limit our results, and split a long list into pages.

In the next chapter we look at files and media types, how to structure larger applications, configuration, testing, and how to put an application on a server for others to use.

Before moving on, take a moment to reflect. Pick a page from any application you use daily — a shop, a social network, a mail client — and think about which tables it probably reads, and how many queries a naive implementation would need. Try writing a multiple-choice question about this chapter that tests whether a classmate understands why the withdrawal and the deposit of a transfer must be in the same transaction.
