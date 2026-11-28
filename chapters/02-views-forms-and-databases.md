# Views, Forms and Databases

After this chapter you can build HTML views from templates and use Go's `html/template` package to create the pages your application sends to its users. You can send data to the server with HTML forms and write handlers that process the submitted data. You know the POST/Redirect/GET pattern and can answer a request with a redirect. You know how web applications use databases, what object-relational mapping means, and how to read and write an SQL database from Go with `database/sql`. You build web applications that use one database table. Finally, you know the concept *path variable* and use path variables in your applications.

The chapter is designed as about one week of work.

## 2.1 Views and Data

> **Learning objectives**
>
> - You practise HTML and know its basic elements.
> - You know the concept *view template*.
> - You know the `html/template` package and can write HTML templates that use it.
> - You can show data from the server on an HTML page: values, lists and structs.
> - You know why `html/template` escapes data, and what would happen if it did not.

So far our applications have received a request to some path and answered with a piece of text. A server can also build a *view* — a whole HTML page — which the browser then shows to the user.

Views are usually built with the help of a library. The programmer writes the HTML of the page and embeds special commands in it, which the library carries out when the page is built: insert this value here, repeat this element for every item in that list. An HTML page with embedded commands like these is called a *view template*, or just a *template*.

Go's standard library includes a template engine, the [`html/template`](https://pkg.go.dev/html/template) package. A template is an ordinary HTML file in which the commands — called *actions* — are written between double curly braces: `{{` and `}}`. When the template is *executed*, the engine copies the HTML as it is and replaces each action with its result.

### Templates in a project

In the exercise templates of this book, the HTML templates live in a folder called `templates` next to the Go files, and a ready-made file `templates.go` loads them:

```go
package main

import (
	"bytes"
	"embed"
	"html/template"
	"log"
	"net/http"
)

//go:embed templates
var templateFiles embed.FS

var templates = template.Must(template.ParseFS(templateFiles, "templates/*.html"))

func render(w http.ResponseWriter, name string, data any) {
	var buf bytes.Buffer
	if err := templates.ExecuteTemplate(&buf, name, data); err != nil {
		log.Printf("rendering %s: %v", name, err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	buf.WriteTo(w)
}
```

There are three ideas in these few lines.

**Embedding.** The comment `//go:embed templates` is a *directive* for the Go compiler: it copies the folder `templates` into the compiled program and makes its files available through the variable `templateFiles`, of type [`embed.FS`](https://pkg.go.dev/embed). The program therefore finds its templates no matter which directory it is started in, and the finished program is a single file that you can copy to a server. The directive must be written directly above the variable, with no space between `//` and `go:embed`.

**Parsing once.** `template.ParseFS` reads every file that matches `templates/*.html` and *parses* it — checks its syntax and turns it into a structure that can be executed quickly. Parsing happens once, when the program starts, not on every request. Each template gets the name of its file, such as `index.html`. `template.Must` stops the program immediately if parsing fails: a broken template is a programming error, and it is better to find out at startup than when the first user visits the page.

**Executing.** `templates.ExecuteTemplate(w, "index.html", data)` executes the template called `index.html` with the given data and writes the result to `w`. Our `render` helper does not write directly to the `ResponseWriter`, though. It writes into a buffer first, and only if execution succeeds does it send the buffer to the browser. If a template fails halfway — say it refers to a field that does not exist — the user gets a clean `500 Internal Server Error` instead of half a page followed by nothing.

With `render` in place, a handler that shows a page is a single line:

```go
func routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		render(w, "index.html", nil)
	})
	return mux
}
```

The pattern `/{$}` matches only the root path. A template that needs no data gets `nil`.

> **When the templates change.** Because the templates are embedded when the program is compiled, a change to an HTML file shows up only after you restart the program. Stop it with Ctrl+C and run `go run .` again. (Tools such as [air](https://github.com/air-verse/air) can restart a Go program automatically whenever a file changes.)

### Exercise 2.1: Hello Templates

*Template: `exercises/part02/02_01_HelloTemplates`*

Implement `routes` in `routes.go`:

- A GET request to the root path `/` shows the page `templates/index.html`.
- A GET request to the path `/video` shows the page `templates/video.html`.

Requests to other paths are answered with 404.

> **HTML.** If you want to brush up your HTML, now is a good moment. The [MDN Learn web development](https://developer.mozilla.org/en-US/docs/Learn_web_development) pages contain a thorough introduction, and the [MDN HTML element reference](https://developer.mozilla.org/en-US/docs/Web/HTML/Element) describes every element.

### Exercise 2.2: HTML Practice

*Template: `exercises/part02/02_02_HtmlPractice`*

The Go code of this exercise is ready. Write a page in `templates/index.html` that uses the elements `h1`, `h2`, `ul`, `li`, `p`, `table`, `tr` and `td` sensibly. You can write about anything you like: your favourite food, a book, a city.

The test only checks that the elements are there. Whether they are used *sensibly* — headings as headings, a list as a list, a table for tabular data — is up to you: open the page in the browser and judge for yourself.

### Adding data to a view

A template becomes useful when it shows data that the server has created or fetched. The data is passed as the third argument of `ExecuteTemplate` — in our helper, `render`. Inside the template, the data is called *dot* and written `.`.

If the data is a string, `{{.}}` inserts it:

```go
render(w, "index.html", "Hello, gopher!")
```

```html
<h1>{{.}}</h1>
```

The page the browser receives contains `<h1>Hello, gopher!</h1>`.

Usually a page needs several values. Then the data is a struct, and the template reaches its fields with `.FieldName`:

```go
type homePage struct {
	Text   string
	Visits int
}

func home(w http.ResponseWriter, r *http.Request) {
	render(w, "index.html", homePage{Text: "Hello, gopher!", Visits: 42})
}
```

```html
<!DOCTYPE html>
<html lang="en">
    <head>
        <meta charset="UTF-8">
        <title>Title</title>
    </head>
    <body>
        <h1>Hello world!</h1>
        <h2>{{.Text}}</h2>
        <p>This page has been visited {{.Visits}} times.</p>
    </body>
</html>
```

When the template is executed, `{{.Text}}` is replaced with the value of the `Text` field and `{{.Visits}}` with the value of `Visits`. Everything outside the curly braces is copied as it is.

Only **exported** fields — those whose names start with a capital letter — are visible to the template engine, because it lives in another package. If the struct above had a field `text` with a small letter, executing the template would fail with an error saying that `text` is an unexported field. When a template refuses to show a field, check its first letter.

A map works too: with `map[string]any{"Text": "Hello"}` as the data, `{{.Text}}` finds the value with the key `"Text"`. Structs are usually the better choice, because the compiler checks their field names in your Go code. Maps are handy for quick experiments.

### Escaping: why html/template is safe

What if a value contains HTML? Suppose a page greets its visitor using a request parameter, and somebody sends the following request:

```
/hello?name=<script>alert('Gotcha!')</script>
```

If the server pasted the parameter into the page as it is, the browser would run the script. That is a security hole called *cross-site scripting* (XSS), and Chapter 7 returns to it in detail: an attacker who can make a page run their JavaScript can, for example, act in the name of anyone who opens the page.

`html/template` prevents this automatically. Every value it inserts is *escaped*: characters that have a special meaning in HTML are replaced with harmless *character references*. The `<` becomes `&lt;`, the `>` becomes `&gt;` and so on, and the browser shows the text instead of interpreting it:

```html
<p>Hello, &lt;script&gt;alert(&#39;Gotcha!&#39;)&lt;/script&gt;</p>
```

The escaping is also *contextual*: the engine understands where in the HTML a value is inserted and escapes it accordingly. A value inside an attribute, a URL, a piece of JavaScript or a CSS rule is each escaped by the rules of its context. For example, a value inserted into an `href` attribute that starts with `javascript:` is replaced with a harmless placeholder.

There is a package called `text/template` with exactly the same syntax but no escaping. It is meant for generating plain text, such as e-mails or configuration files. Never use it, or `fmt.Fprintf`, to build HTML from data that users can influence.

### Exercise 2.3: Hello Model

*Template: `exercises/part02/02_03_HelloModel`*

The exercise's HTML template, `templates/index.html`, contains a story that needs a title and a main character. It refers to them as `{{.Title}}` and `{{.Person}}`.

Implement `routes` in `routes.go` so that a GET request to the root path shows the story, completed with the values of the request parameters `title` and `person`. Define a struct type with the fields `Title` and `Person`, fill in the values from the request, and pass it to `render`.

For example, a request to `/?title=Cabin%20Life&person=Leena` shows a story called "Cabin Life" about Leena.

One of the tests sends HTML in the `person` parameter and checks that it is shown as text. With `html/template`, that happens automatically.

### Showing collections

The data can contain collections too, such as slices. The `range` action repeats a part of the template for every element of a slice. Inside `range`, dot means the current element:

```go
render(w, "index.html", []string{
	"Hello world!",
	"+[-[<<[+[--->]-[<<<]]]>>>-]>-.---.>..>.<<<<-.<+.>>>>>.>.<<.<-.",
})
```

```html
<ul>
    {{range .}}
    <li>{{.}}</li>
    {{end}}
</ul>
```

The result has one `li` element for each string in the slice. A `range` can have an `{{else}}` part, which is shown when the collection is empty:

```html
<ul>
    {{range .}}
    <li>{{.}}</li>
    {{else}}
    <li>Nothing here yet.</li>
    {{end}}
</ul>
```

Other useful actions are `{{if .Something}} ... {{else}} ... {{end}}`, which shows a part only if the value is not empty, zero or false; `{{len .}}`, which gives the length of a collection; and `{{with .Something}} ... {{end}}`, which sets dot to a value for a while. The documentation of [`text/template`](https://pkg.go.dev/text/template) — the two packages share their syntax — lists them all.

A classic mistake is to write `{{range list}}` instead of `{{range .List}}`. Without the dot, `list` would be the name of a *function*, and the template does not parse.

### Applications with state

The list in the example above was created anew in every request. Usually an application keeps its data between requests: a list of notes, a set of items. In Go, the natural place for such data is a struct that represents the application, with the handlers as its *methods*:

```go
type application struct {
	mu   sync.Mutex // guards list
	list []string
}

func newApplication() *application {
	return &application{list: []string{"Hello world!"}}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", app.home)
	return mux
}

func (app *application) home(w http.ResponseWriter, r *http.Request) {
	app.mu.Lock()
	list := slices.Clone(app.list)
	app.mu.Unlock()

	render(w, "index.html", list)
}
```

`app.home` is a *method value*: a function that remembers which `application` it belongs to. Passing it to `HandleFunc` works because its signature is exactly that of a handler function. `main` creates the application and starts the server:

```go
func main() {
	app := newApplication()
	log.Fatal(http.ListenAndServe(":8080", app.routes()))
}
```

This is the hand-written dependency injection from Chapter 1 at work: the application's state is created in one place and handed to the code that needs it, and the tests can create as many independent applications as they like with `newApplication()`.

What about the *mutex*, `mu`? Recall from Chapter 1 that Go's HTTP server handles every connection in its own goroutine. When two users load a page at the same moment, two handlers run *at the same time* and access the same `list`. If one of them is adding to the slice while the other is reading it, the result is a *data race*, and the program can behave unpredictably or crash. A [`sync.Mutex`](https://pkg.go.dev/sync#Mutex) prevents this: only one goroutine at a time can hold the lock, and the others wait at `Lock` until it is released with `Unlock`.

The handler above holds the lock only as long as it takes to copy the list with `slices.Clone`, and executes the template on the copy after releasing the lock. That keeps the time other requests have to wait as short as possible. You can ask Go to look for data races by running a program or its tests with the `-race` flag, for example `go test -race`.

> **Spring and concurrency.** Spring creates one controller object that serves all requests, exactly like our `application`, and the same rule applies there: shared mutable data needs protection. It is easy to forget in any language. In Go the concurrency is just as easy to overlook, because you never start the goroutines yourself: as Chapter 1 mentioned, the server in `net/http` starts one for every connection.

### Exercise 2.4: Hello List

*Template: `exercises/part02/02_04_HelloList`*

The template contains the beginning of an application that keeps a list of values and can add values to it. The handler that adds values, and the form that sends them, are ready; we look at forms in the next section.

1. Change the handler `home` in `routes.go` so that it gives the list to the template. Remember the mutex.
2. Add a `range` to `templates/index.html` that shows the values of the list.

### Structs in templates

Struct values are shown in templates by their fields, as we saw above. Suppose we have a type that describes a person:

```go
type Person struct {
	Name string
}
```

Showing a single person is straightforward:

```go
render(w, "index.html", Person{Name: "Le Pigeon"})
```

```html
<h2>{{.Name}}</h2>
```

The same works for a slice of structs. Inside `range`, dot is the current element, so `{{.Name}}` is the name of the current person:

```go
type application struct {
	persons []Person
}

func newApplication() *application {
	return &application{
		persons: []Person{{Name: "Robert Griesemer"}, {Name: "Rob Pike"}, {Name: "Ken Thompson"}},
	}
}

func (app *application) home(w http.ResponseWriter, r *http.Request) {
	render(w, "index.html", app.persons)
}
```

```html
<p>The designers of Go:</p>
<ol>
    {{range .}}
    <li>{{.Name}}</li>
    {{end}}
</ol>
```

After the server has executed the template, the page sent to the browser looks like this (the template engine keeps the whitespace around the actions, which the browser ignores):

```html
<p>The designers of Go:</p>
<ol>
    <li>Robert Griesemer</li>
    <li>Rob Pike</li>
    <li>Ken Thompson</li>
</ol>
```

(This handler needs no mutex, because nothing ever changes `persons` after `newApplication` returns. Data that is only read can be shared freely.)

A template can also call a method of the data, if the method has no parameters (or only the ones you pass in the template) and returns one value, or a value and an error: with a method `func (p Person) Initials() string`, the template can write `{{.Initials}}`.

> **No getters needed.** In Java, a template engine reaches the data of an object through *getter* methods such as `getName()`, and a simple class needs a constructor, getters and setters for every field — so much repetitive *boilerplate* code that libraries like Lombok exist to generate it. Go has no such ceremony. A struct with exported fields is all a template needs, and a *composite literal* such as `Person{Name: "Rob Pike"}` works as a constructor. When a type needs to guarantee something about its values, you write a constructor function like `newItem` in Exercise 2.11 — but only then.

### Exercise 2.5: Hello Objects

*Template: `exercises/part02/02_05_HelloObjects`*

The template contains an application that handles values of the type `Item`, which has a name and a type. Add the following to it:

- When the user opens the root path of the application in the browser — makes a GET request to it — the page shows the existing form and, above it, a list of the items. The name and the type of every item must be visible.

You need a handler for the root path in `routes.go` and a `range` in `templates/index.html`. Try the form: add a [party hat](https://en.wikipedia.org/wiki/Party_hat) next to the existing wizard hat.

## 2.2 Sending Data to the Server

> **Learning objectives**
>
> - You can create an HTML form and know what the form attributes `action` and `method` do.
> - You understand in what format the data of a form is sent to the server.
> - You can write a handler that processes the data sent with a form.
> - You know what the POST/Redirect/GET pattern means and why it is used.
> - You can write programs that follow the POST/Redirect/GET pattern.

HTML pages can contain [forms](https://developer.mozilla.org/en-US/docs/Learn_web_development/Extensions/Forms), which let the user send data to the server. A form is defined with the `form` element. Its attributes tell where the data is sent (`action`) and with which HTTP method (`method`). For now, we always use POST.

A form contains fields, such as a text field (`<input type="text">`), and a button for sending the form (`<input type="submit">` or `<button>`). Below, the text field has the attribute `name` with the value `name`. When the form is sent, the request contains a parameter called `name`, whose value is the text typed into the field.

```html
<form action="/" method="post">
    <input type="text" name="name">
    <input type="submit" value="Send">
</form>
```

When the browser shows this form, the user sees a text field and a button. When the user presses the button, the browser sends the data of the form to the root path of the server (`action="/"`) in a POST request. To send the data somewhere else, change the value of `action`.

The parameters travel in the *body* of the request, encoded in the same way as parameters in an address. If the user types *Ada Lovelace* into the field, the request looks like this:

```
POST / HTTP/1.1
Host: localhost:8080
Content-Type: application/x-www-form-urlencoded
Content-Length: 17

name=Ada+Lovelace
```

The `Content-Type` header tells the server how the body is encoded: `application/x-www-form-urlencoded` is the encoding of form data, in which a space is written as `+` and special characters as `%` codes.

### Handling form data in Go

On the server side, a handler for POST requests is registered with a pattern that starts with `POST`:

```go
mux.HandleFunc("POST /{$}", create)
```

and the handler reads the submitted value with `r.FormValue`:

```go
func create(w http.ResponseWriter, r *http.Request) {
	name := r.FormValue("name")
	log.Println("Received:", name)
	// ...
}
```

`r.FormValue` parses the body of the request the first time it is called, decodes the values and returns the first value of the named field — or the empty string, if the form had no such field. It also finds parameters in the address, which is usually what you want; if the same name is in both the body and the address, the value in the body comes first. If you need only the values from the body, use `r.PostFormValue`. To parse the form yourself and handle a malformed body as an error, call `r.ParseForm()` and read `r.PostForm`, which is a `url.Values` map like the one you used in Chapter 1.

The same path can have different handlers for different methods. A typical page has a GET handler that shows the page with a form on it and a POST handler that receives the form:

```go
mux.HandleFunc("GET /{$}", app.show)
mux.HandleFunc("POST /{$}", app.create)
```

> **Applications that do not live at the root.** Not every application is served from the root of its server. A company might run several applications on one host name: `https://example.com/app1/` and `https://example.com/app2/`. If a form in the second one says `action="/"`, the browser sends it to `https://example.com/` — the wrong place. One common solution is to write addresses in templates without the leading slash, *relative* to the current page (`action="items"`), and to mount the whole application under its prefix with [`http.StripPrefix`](https://pkg.go.dev/net/http#StripPrefix): `http.Handle("/app2/", http.StripPrefix("/app2", app.routes()))`. The redirects that the handlers send need the same care: `http.Redirect(w, r, "/", ...)` also points at the root of the host, so such an application must add its prefix to the targets of its redirects. In this book, our applications always run at the root, and we use absolute paths such as `/`.

### Exercise 2.6: Hello Form

*Template: `exercises/part02/02_06_HelloForm`*

The Go code of this exercise is ready: it shows a piece of text on the page and has a handler that changes the text. What is missing is a form for sending the new text.

Write a form in `templates/index.html`. The form must have a text field called `content` and a button for sending the form. The data must be sent to the root path in a POST request.

When it works, you can change the heading of the page with the form.

### The POST/Redirect/GET pattern

The POST handler of the previous exercise did not show a page. Instead, it ended like this:

```go
http.Redirect(w, r, "/", http.StatusSeeOther)
```

What is going on?

Any request that sends data to the server is problematic if its response is a page to be shown. When the user reloads the page — by pressing F5, say — the browser repeats the last request, *including the data*. The same message is posted twice, the same order is placed twice. Browsers try to warn about this with a dialog asking whether to resend the form, which most users do not understand.

A handler that receives data should therefore answer with a *redirect* after it has processed the data. The browser then makes a new GET request to the address given in the redirect, and that request shows the page. This is called the [Post/Redirect/Get](https://en.wikipedia.org/wiki/Post/Redirect/Get) pattern, often PRG for short. It prevents forms from being sent twice by accident, and it also avoids repetition in the code: there is only one handler that shows the page, the GET handler, and every POST handler simply sends the browser back to it.

`http.Redirect` writes a redirect response: it sets the status code and a `Location` header with the new address. The status code we use is `303 See Other`, which means "the result of your request is over there — fetch it with GET". The older code `302 Found` works in practice too, as browsers follow it with a GET request, but 303 says exactly what we mean.

Here is a complete application that keeps one message and follows the pattern:

```go
type application struct {
	mu      sync.Mutex
	message string
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", app.home)
	mux.HandleFunc("POST /{$}", app.post)
	return mux
}

func (app *application) home(w http.ResponseWriter, r *http.Request) {
	app.mu.Lock()
	message := app.message
	app.mu.Unlock()

	render(w, "index.html", message)
}

func (app *application) post(w http.ResponseWriter, r *http.Request) {
	app.mu.Lock()
	app.message = r.FormValue("content")
	app.mu.Unlock()

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
```

Step by step, sending a form with POST/Redirect/GET goes like this:

1. The user types an address into the browser and presses Enter. The browser sends `GET / HTTP/1.1`.
2. The server answers `200 OK` with an HTML page that contains a form.
3. The user fills in the form and presses the button. The browser sends `POST / HTTP/1.1` with the form data in the body.
4. The server processes the data and answers `303 See Other` with the header `Location: /`. This response is never shown to the user.
5. The browser immediately sends a new request, `GET / HTTP/1.1`, to the address in the `Location` header.
6. The server answers `200 OK` with the updated page, which the browser shows.

If the user now reloads the page, the browser repeats the last request — the harmless GET from step 5.

You can watch this happen on the Network tab of the browser's developer tools: submitting the form produces a POST request with the status 303, followed by a GET request.

### Exercise 2.7: Hello POST/Redirect/GET

*Template: `exercises/part02/02_07_HelloPostRedirectGet`*

The template contains an application that lists notes and a form for sending new ones. Add the missing piece: a handler for POST requests to the root path. It adds the value of the form field `data` to the list of notes and redirects the browser to the root path with a GET request, as the POST/Redirect/GET pattern requires.

## 2.3 Using a Database

> **Learning objectives**
>
> - You know the concept object-relational mapping (ORM) and what it means.
> - You can read and write an SQL database from Go with the `database/sql` package.
> - You can write a *repository*: a type that handles one database table for the rest of the application.
> - You can write a web application that uses one database table, and can add data to it and list data from it.

The data of our applications has so far lived in slices and maps — in the memory of the running program. When the program stops, the data is gone. Real applications store their data in a database.

Database tables and structs are much alike. A table has columns, a struct has fields; a row of a table corresponds to a struct value. Not surprisingly, programs often describe each table with a type.

Converting values into table rows and back is such a common need that many programming environments have tools for it. The technique is called *object-relational mapping* ([ORM](https://en.wikipedia.org/wiki/Object-relational_mapping)). An ORM library can create tables from type definitions, build queries for you, load related rows automatically and keep track of changed objects. In Java, ORM is standardised by the Jakarta Persistence API (JPA), implemented by libraries such as Hibernate, and Spring Data goes one step further: you declare an interface such as `PersonRepository extends JpaRepository<Person, Long>`, and the framework generates the code for saving, loading and deleting rows when the application starts.

Go has ORM libraries as well — [GORM](https://gorm.io/) and [ent](https://entgo.io/) are popular — but much of the Go community prefers to write SQL by hand. SQL is a powerful language in its own right, a hand-written query does exactly what it says, and there is no hidden machinery that might send a hundred queries where one would do (Chapter 3 shows how easily that happens). A middle way is a tool like [sqlc](https://sqlc.dev/), which reads your SQL queries and *generates* type-safe Go code for them.

In this book we use the standard library's [`database/sql`](https://pkg.go.dev/database/sql) package and write our own SQL. That way you see every query your application makes, and you can use the SQL you already know.

### database/sql and a driver

`database/sql` defines a common interface to SQL databases. It does not talk to any particular database itself; that is the job of a *driver*, a package that knows the protocol of one database system. You choose the driver, and the rest of your code uses only `database/sql`.

We use [SQLite](https://www.sqlite.org/), a small database engine that stores a whole database in a single file and runs inside your program — no database server to install or start. The driver we use, [`modernc.org/sqlite`](https://pkg.go.dev/modernc.org/sqlite), is SQLite translated into pure Go, so it needs no C compiler. In your own projects you add it with

```
$ go get modernc.org/sqlite
```

which downloads the package and records it in `go.mod` and `go.sum`. In the exercises this has been done for you.

A driver is registered with `database/sql` by importing its package. Our code never calls the driver directly, so the import uses the *blank identifier* `_`, which tells the compiler that we import the package only for its side effect of registering itself:

```go
import (
	"database/sql"

	_ "modernc.org/sqlite" // registers the "sqlite" driver
)
```

The database is opened with `sql.Open`, giving the name of the driver and a *data source name* — for SQLite, the path of the database file:

```go
db, err := sql.Open("sqlite", "database.db")
if err != nil {
	log.Fatal(err)
}
defer db.Close()
```

The returned `*sql.DB` is not a single connection but a *pool* of connections, which `database/sql` opens and reuses as needed. It is safe to use from many goroutines at once, so the whole application shares one `*sql.DB`, created in `main` when the program starts. (`sql.Open` does not even connect yet; it only checks its arguments. The first query, or a call to `db.Ping()`, makes the first connection.)

> **Other databases.** Switching to another database means choosing another driver and adjusting the SQL where the dialects differ. For PostgreSQL, for example, a common choice is [`github.com/jackc/pgx`](https://github.com/jackc/pgx), and its queries use the placeholders `$1`, `$2` instead of `?`. The structure of the Go code stays the same.

### Creating the tables

A database needs tables before data can be stored in it. The simplest approach, and the one the exercises use, is to run `CREATE TABLE IF NOT EXISTS` statements every time the program starts. On the first start they create the tables; after that they do nothing. The exercises have a ready-made file `db.go` with a function `openDatabase`:

```go
const schema = `
CREATE TABLE IF NOT EXISTS person (
	id   INTEGER PRIMARY KEY,
	name TEXT NOT NULL
);`

func openDatabase(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)

	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}
```

In SQLite, a column declared `INTEGER PRIMARY KEY` gets its value automatically: when you insert a row without an `id`, the database assigns the next free number. This plays the role of the generated primary key that JPA configures with annotations.

`db.SetMaxOpenConns(1)` limits the pool to a single connection. SQLite allows only one connection to write at a time anyway, and the special path `":memory:"`, which the tests use for a fresh database that lives only in memory, would otherwise give every new connection a different, empty database. For a large production application you would choose differently; for us, one connection is simple and reliable.

As an application evolves, its tables change, and running `CREATE TABLE IF NOT EXISTS` is no longer enough. Real projects use *migrations* — numbered SQL scripts that take the database from one version of the schema to the next. We come back to them later in the book.

### Writing and reading data

`database/sql` has three methods for running SQL, depending on what the statement returns.

**`Exec`** runs a statement that returns no rows, such as `INSERT`, `UPDATE` or `DELETE`:

```go
result, err := db.Exec("INSERT INTO person (name) VALUES (?)", "Ada Lovelace")
if err != nil {
	return err
}
id, err := result.LastInsertId() // the id the database gave the new row
```

The `?` in the statement is a *placeholder*. The values for the placeholders are given as extra arguments, and the driver sends them to the database separately from the SQL text. **Always use placeholders for values; never build SQL by gluing strings together.** If you wrote

```go
db.Exec("INSERT INTO person (name) VALUES ('" + name + "')") // NEVER do this
```

a user who types `x'); DROP TABLE person; --` into the form would run their own SQL in your database. This attack is called *SQL injection*, and it is one of the most common security holes in web applications. With placeholders, the value is always treated as data, whatever it contains.

**`Query`** runs a statement that returns rows, such as `SELECT`. The result is iterated with `Next`, and each row's columns are copied into variables with `Scan`:

```go
rows, err := db.Query("SELECT id, name FROM person ORDER BY id")
if err != nil {
	return nil, err
}
defer rows.Close()

var persons []Person
for rows.Next() {
	var p Person
	if err := rows.Scan(&p.ID, &p.Name); err != nil {
		return nil, err
	}
	persons = append(persons, p)
}
return persons, rows.Err()
```

`Scan` takes pointers to the variables in the same order as the columns in the `SELECT`. Two details are easy to forget. `rows.Close()` must be called, or the connection stays reserved — with our pool of one, the next query would wait forever. `defer` takes care of that. And `rows.Err()` must be checked after the loop, because `Next` returns `false` both when the rows run out and when something goes wrong.

**`QueryRow`** runs a query that returns at most one row:

```go
var p Person
err := db.QueryRow("SELECT id, name FROM person WHERE id = ?", id).Scan(&p.ID, &p.Name)
if errors.Is(err, sql.ErrNoRows) {
	// there is no person with that id
}
```

If the query returns no rows, `Scan` returns the special error `sql.ErrNoRows`, which lets you tell "not found" apart from real errors. We use it in Section 2.4.

### A repository for a table

Scattering SQL all over the handlers makes an application hard to read and hard to change. A common solution is to collect all the code that handles one table into one type, a *repository*. The rest of the application asks the repository for data and gives it data to save, without knowing any SQL:

```go
type Person struct {
	ID   int64
	Name string
}

type personRepository struct {
	db *sql.DB
}

func (repo *personRepository) FindAll() ([]Person, error) {
	// the Query loop from above
}

func (repo *personRepository) Save(name string) error {
	_, err := repo.db.Exec("INSERT INTO person (name) VALUES (?)", name)
	return err
}
```

This is the same idea as a Spring Data repository, only written out: where Spring generates `findAll` and `save` from an interface declaration, we write them ourselves, in a few lines each.

The application gets the repository through its constructor. `main` opens the database and passes it in — dependency injection once more:

```go
type application struct {
	persons *personRepository
}

func newApplication(db *sql.DB) *application {
	return &application{persons: &personRepository{db: db}}
}

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", app.list)
	mux.HandleFunc("POST /{$}", app.create)
	return mux
}

func (app *application) list(w http.ResponseWriter, r *http.Request) {
	persons, err := app.persons.FindAll()
	if err != nil {
		serverError(w, err)
		return
	}
	render(w, "persons.html", persons)
}

func (app *application) create(w http.ResponseWriter, r *http.Request) {
	if err := app.persons.Save(r.FormValue("name")); err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func serverError(w http.ResponseWriter, err error) {
	log.Print(err)
	http.Error(w, "Internal Server Error", http.StatusInternalServerError)
}
```

```go
func main() {
	db, err := openDatabase("database.db")
	if err != nil {
		log.Fatal(err)
	}

	app := newApplication(db)
	err = http.ListenAndServe(":8080", app.routes())
	db.Close()
	log.Fatal(err)
}
```

Notice that the database is closed with an ordinary call, not with `defer`. `log.Fatal` ends the program with `os.Exit`, which does not run deferred calls, so a `defer db.Close()` above `log.Fatal(http.ListenAndServe(...))` would never be executed.

Every database call can fail — the disk is full, the file is locked — so every handler checks the error. A failed database call is not the user's fault, so the answer is `500 Internal Server Error`, and the details go to the server's log, not to the user's browser: error messages can reveal things about the system that strangers should not see.

Notice also that the application no longer needs a mutex. The data is in the database, and `*sql.DB` handles concurrent use by itself.

The tests of the database exercises create the application with an in-memory database:

```go
db, err := openDatabase(":memory:")
// ...
handler := newApplication(db).routes()
```

Each test gets a fresh, empty database, and nothing is left behind on the disk. This is one of the practical benefits of passing dependencies in instead of creating them inside the application: the tests decide which database the application uses.

> **Looking inside the database.** The exercises store their data in the file `database.db` in the exercise folder. To start over with an empty database, stop the application and delete the file. To see what is in the database, use the `sqlite3` command-line tool (available for all operating systems from [sqlite.org](https://www.sqlite.org/download.html), and preinstalled on macOS and many Linux systems) or a graphical tool such as [DB Browser for SQLite](https://sqlitebrowser.org/):
>
> ```
> $ sqlite3 database.db
> sqlite> .tables
> item
> sqlite> SELECT * FROM item;
> 1|Wizard hat
> 2|Party hat
> sqlite> .quit
> ```

### Exercise 2.8: Item Database

*Template: `exercises/part02/02_08_ItemDatabase`*

The database code and the listing of items are ready. Add the possibility to save items with the form on the page.

1. Write a method `Save` for `itemRepository` in `item.go`. It inserts a new item with the given name into the `item` table.
2. Register a handler for POST requests to the root path in `routes.go`. It saves an item whose name comes from the form, and redirects the browser back to the root path. Check the name of the form field in `templates/index.html`.

Do not change the HTML page.

### Exercise 2.9: Person Database

*Template: `exercises/part02/02_09_PersonDatabase`*

Following the example above, build an application for saving and listing persons. The template includes `templates/index.html`, which lists the persons and has a form for adding a new one, and `db.go`, which creates a `person` table with the columns `id` and `name`.

1. In `person.go`, write a type `Person` with the fields `ID` and `Name`.
2. In `person.go`, write a type `personRepository` that holds a `*sql.DB`, with a method that returns all persons and a method that saves a new person.
3. In `routes.go`, add the repository to `application` and create it in `newApplication`. Then register two handlers:
    - A handler for GET requests to the root path, which fetches all persons from the database and shows them with `templates/index.html`.
    - A handler for POST requests to the root path, which saves a new person with the name from the form and redirects the browser back to the root path.

This exercise is worth two exercises.

## 2.4 Path Variables

> **Learning objectives**
>
> - You know that paths are used to identify resources.
> - You know the concept *path variable*.
> - You can define path variables in the patterns of your handlers.
> - You can use path variables in web applications that use a database.

Paths identify resources. Often, though, the resources are created while the application runs, and we cannot know their paths in advance: we cannot register a pattern for a person who has not been added yet.

One solution is to handle all such requests in one handler for a fixed path and identify the resource with a request parameter. A request to `/persons?id=3` would then show the person whose `id` is `3`.

Another solution is to treat the path itself as the identifier of the resource: `/persons/3`. Patterns can contain *wildcards*, written in curly braces, which match any one *segment* of a path — the part between two slashes. The pattern `GET /persons/{id}` matches `/persons/3`, `/persons/42` and `/persons/ada`, and the handler gets the value of the segment with `r.PathValue("id")`:

```go
mux.HandleFunc("GET /persons/{id}", app.show)
```

```go
func (app *application) show(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id") // "3" for the path /persons/3
	// ...
}
```

The value is always a string, even when it looks like a number. Paths are meant to be read by humans as well as machines, and `/persons/3` is easier on the eye than `/persons?id=3`. Wildcards were added to Go's `ServeMux` in Go 1.22.

A few more details about wildcards are worth knowing:

- A wildcard matches exactly one non-empty segment. `GET /persons/{id}` does not match `/persons/` or `/persons/3/edit`.
- A wildcard that ends in `...`, such as `/files/{path...}`, matches all the remaining segments: for `/files/a/b/c.txt`, `r.PathValue("path")` returns `a/b/c.txt`.
- A pattern can contain several wildcards: `/persons/{id}/books/{bookID}`.
- When patterns overlap, the most specific one wins. If an application registers both `GET /{$}` and `GET /{id}`, the root path goes to the first handler, because `{id}` never matches an empty segment, and every other one-segment path goes to the second.

### Path variables and the database

Let us add a page for a single person to the person application. The repository gets a method that finds a person by id:

```go
func (repo *personRepository) FindByID(id int64) (Person, error) {
	var p Person
	err := repo.db.QueryRow("SELECT id, name FROM person WHERE id = ?", id).Scan(&p.ID, &p.Name)
	return p, err
}
```

and the application a handler for the path `/{id}`:

```go
func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", app.list)
	mux.HandleFunc("POST /{$}", app.create)
	mux.HandleFunc("GET /{id}", app.show)
	return mux
}

func (app *application) show(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	person, err := app.persons.FindByID(id)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	} else if err != nil {
		serverError(w, err)
		return
	}

	render(w, "person.html", person)
}
```

The handler converts the path value to an `int64` with `strconv.ParseInt` (base 10, 64 bits), because the ids in the database are integers. If the conversion fails, the path does not name any person, and the right answer is `404 Not Found` — the resource does not exist. The same goes for a valid number that has no row in the database: `FindByID` returns `sql.ErrNoRows`, which `errors.Is` recognises. Every other error is a problem on the server, so it gets a 500.

On the list page, each person links to their own page. The template builds the addresses from the ids:

```html
<ul>
    {{range .}}
    <li><a href="/{{.ID}}">{{.Name}}</a></li>
    {{end}}
</ul>
```

### Exercise 2.10: Hello Path Variables

*Template: `exercises/part02/02_10_HelloPathVariables`*

The template contains an application that handles values of the type `Item`. A request to the root path shows the default hat. The application also has a map with a variety of hats in it.

Add the possibility to look up hats from the map by path. For example, a request to the path `/ascot` shows the details of the hat "Ascot cap", and a request to `/bicorne` the details of the hat "Bicorne".

Register a handler for one-segment paths with a wildcard, and show the hat whose key in the map is the value of the wildcard. Use the same template, `templates/index.html`, as the root path. If the map has no hat with that key, answer with 404 (`http.NotFound`).

### Exercise 2.11: Hello Individual Pages

*Template: `exercises/part02/02_11_HelloIndividualPages`*

In the previous exercise, all hats were shown on the same page. It would be nicer if every hat had its own page — at least from the user's point of view. The template contains an application that lists the existing hats and lets the user add new ones. Next to each hat is a link that should lead to the hat's own page.

1. Write a new template, `templates/single.html`, that shows the name and the type of one item.
2. Register a handler for the page of a single item. As in the previous exercise, it handles one-segment paths with a wildcard, and finds the item whose `Identifier` matches the value of the wildcard. If there is none, answer with 404.

Unlike in the previous exercise, the identifier of an item is not a fixed word: `newItem` creates a random identifier for every new item with `crypto/rand.Text()`. Look at the links on the list page to see what the identifiers look like.

### Exercise 2.12: Todo Application

*Template: `exercises/part02/02_12_TodoApplication`*

In this exercise you build an application for managing tasks, with the tasks stored in a database. The HTML templates (`templates/index.html` and `templates/todo.html`), the database schema (`db.go`) and the type `Todo` are ready; you write the rest.

The application needs the following features:

- **Listing all tasks.** A GET request to the root path shows the page `index.html` with all the tasks. The template expects a slice of `Todo` values and links each task to the path `/` followed by its id.
- **Adding a task.** When the user fills in the form and sends it, the application saves a new task with the name from the form and redirects the browser back to the list.
- **Showing a single task.** When the user clicks a task, the application shows the page `todo.html` with the details of that one task. In addition, every time the page of a task is shown, its counter `Checked` grows by one. Implement this by fetching the task from the database, increasing its `Checked` field, and saving the changed task back to the database with an `UPDATE` statement — then show the page with the updated value. If the task does not exist, or the path is not a number, answer with 404.

Write a `todoRepository` type in `todo.go` with the methods you need (for example `FindAll`, `Save`, `FindByID` and `Update`), and the handlers in `routes.go`.

> **Think about it.** If two users open the page of the same task at the same moment, both handlers may fetch the task with `Checked` equal to 5, both increase it to 6 and both save 6: one view is lost. Even our single database connection does not prevent this: it runs one statement at a time, but the other request's statements can run between our `SELECT` and our `UPDATE`. A single statement, `UPDATE todo SET checked = checked + 1 WHERE id = ?`, does the increase inside the database, which never loses an update. For this exercise, the fetch–change–save approach is fine, but keep the problem in mind: Chapter 3 discusses transactions, the general tool for such situations.

This exercise is worth two exercises.

## 2.5 Summary

In this chapter we built views from templates with `html/template` and showed data from the server on them: single values, structs, and slices with `range`. We saw that `html/template` escapes everything it inserts, which protects our pages from cross-site scripting. We created forms, processed their data with `r.FormValue`, and learned the POST/Redirect/GET pattern, which prevents forms from being sent twice. We kept application state in a struct, protected shared data with a mutex, and then moved the data into an SQLite database: we opened it with `database/sql`, wrote queries with placeholders, collected the SQL of each table into a repository and passed the database to the application from `main`. Finally, we used path variables to give every resource its own address.

In the next chapter, our databases grow from one table to several related tables, and we look at what that means for queries, consistency and performance.

Before moving on, take a moment to reflect. What happens, step by step, between the moment a user presses the button of a form and the moment they see the updated page? Try writing a multiple-choice question about this chapter that tests whether a classmate understands why the POST handler answers with a redirect.
