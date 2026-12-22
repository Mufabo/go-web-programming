# Files, Structure, Testing and Deployment

After this chapter you know what a media type is, and you can build applications that receive files from users, store them, and send them back. You know how version control and continuous integration support a team that develops software. You know the MVC and layered architectures and the front controller pattern, and you can split an application into handlers, services and repositories. You can configure an application differently for different environments. You know the difference between unit, integration and system tests and can write all three in Go. Finally, you know what it takes to run an application on a server in the cloud, and how to package a Go application for it.

Plan about a week for this chapter.

## 4.1 Media Types and Files

> **Learning objectives**
>
> - You can explain what a *media type* is.
> - You can handle data in different formats.
> - You can build an application that lets users send files to the server.
> - You can build an application that sends files from the server.
> - You can store files in a database.

Requests to a server and its responses can carry data in many formats: a text document, an image, a PDF file, a piece of JSON. The sender says what the body contains with the `Content-Type` header.

This description of the format of the data is called a [media type](https://en.wikipedia.org/wiki/Media_type) (it used to be called a *MIME type*, and you will still see that name). The program that receives the data decides how to handle it based on the media type. A media type has two parts, a *type* and a *subtype*, separated by a slash, and can have parameters after a semicolon: `text/html; charset=utf-8`. Common media types are images (`image/png`, `image/gif`, `image/webp`), video (`video/mp4`), audio (`audio/mpeg`) and text formats such as HTML (`text/html`) and JSON (`application/json`). The organisation IANA maintains the [official list](https://www.iana.org/assignments/media-types/media-types.xhtml).

A web application can send practically any kind of file. The browser looks at the media type of the response to decide what to do with it: show an HTML page, display an image, play a video, or offer to save the file.

So far our handlers have mostly let Go decide the media type. If a handler writes a body without setting `Content-Type`, the server looks at the first 512 bytes and guesses, using the function [`http.DetectContentType`](https://pkg.go.dev/net/http#DetectContentType). That is why our first applications were sent as `text/plain; charset=utf-8`, and why `render` sets `text/html` explicitly. When you know the type, say so.

### Sending a file

Suppose there is a PNG image on the server's disk, at `/media/data/architecture.png`. A handler that sends it looks like this:

```go
mux.HandleFunc("GET /images/architecture.png", func(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "/media/data/architecture.png")
})
```

[`http.ServeFile`](https://pkg.go.dev/net/http#ServeFile) opens the file, sets `Content-Type` from the file extension (and from the content, if the extension is unknown), sets `Content-Length` and `Last-Modified`, and copies the file into the response. It even answers requests for a part of the file, which video players use to jump around in a long video.

A page can show the image with an `img` element. When the browser loads the page, it fetches the image from the address in the `src` attribute with a separate request:

```html
<img src="/images/architecture.png" alt="The architecture of the system">
```

### Static files

Files that never change while the application runs — the logo, stylesheets, scripts — are called *static files*, and they do not need a handler of their own each. [`http.FileServer`](https://pkg.go.dev/net/http#FileServer) serves a whole folder, and combined with `embed`, the files travel inside the compiled program:

```go
//go:embed static
var staticFiles embed.FS

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.FileServerFS(staticFiles))
	// ... other routes
	return mux
}
```

With a file `static/logo.png` in the project, a request to `/static/logo.png` returns the logo. The pattern `/static/` ends in a slash, so it matches every path below it, and `http.FileServerFS` looks the rest of the path up in the embedded files. Notice that the route is registered with `mux.Handle` and not with `mux.HandleFunc`: `HandleFunc` takes a function, while `Handle` takes a ready-made value that is an `http.Handler` already, which is what `http.FileServerFS` returns. We use static files for stylesheets in Section 6.2.

> **Coming from Spring?** Spring serves everything in the folder `src/main/resources/public` automatically. The file server above is the same thing, said explicitly.

### Receiving files

A form can send files when it has an `input` element of type `file`. The form must also say that its data contains files, with the attribute `enctype="multipart/form-data"`:

```html
<form action="/files" method="post" enctype="multipart/form-data">
    <input type="file" name="file">
    <input type="submit" value="Send!">
</form>
```

Without the `enctype`, the browser would send only the *name* of the file. With it, the body of the request is in the [multipart](https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/MIME_types#multipartform-data) format: it is split into parts, one for each form field, separated by a boundary string, and each part has headers of its own. The part of a file contains its file name, its media type (as the browser guesses it from the extension) and its bytes:

```
POST /files HTTP/1.1
Content-Type: multipart/form-data; boundary=----geckoformboundary7c4f

------geckoformboundary7c4f
Content-Disposition: form-data; name="file"; filename="cat.gif"
Content-Type: image/gif

GIF89a... the bytes of the image ...
------geckoformboundary7c4f--
```

On the server, [`r.FormFile`](https://pkg.go.dev/net/http#Request.FormFile) parses the body and returns the file of the named field: a `multipart.File`, which is an `io.Reader`, and a `*multipart.FileHeader` with its details:

```go
func (app *application) upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 10<<20) // at most 10 MiB

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "no file, or the file is too large", http.StatusBadRequest)
		return
	}
	defer file.Close()

	log.Println(header.Filename, header.Size, header.Header.Get("Content-Type"))
	// ...
	http.Redirect(w, r, "/files", http.StatusSeeOther)
}
```

The first line deserves attention. Without a limit, anyone could send your server a request with a body of a hundred gigabytes. [`http.MaxBytesReader`](https://pkg.go.dev/net/http#MaxBytesReader) wraps the body so that reading more than the limit fails — `10<<20` is 10 × 2²⁰ bytes, 10 MiB (a mebibyte is 1024 × 1024 bytes, a little more than a megabyte). When the body is larger, `r.FormFile` returns an error, exactly as it does when the form has no file at all, and the handler answers with 400. Always limit the size of what you accept.

### Storing files in a database

The bytes of a file are read with `io.ReadAll(file)`, which returns a `[]byte`, and a `[]byte` can be stored in a database column of type `BLOB` (*binary large object*):

```sql
CREATE TABLE IF NOT EXISTS image (
	id      INTEGER PRIMARY KEY,
	content BLOB NOT NULL
);
```

```go
content, err := io.ReadAll(file)
if err != nil {
	http.Error(w, "the file could not be read", http.StatusBadRequest)
	return
}
_, err = app.db.Exec("INSERT INTO image (content) VALUES (?)", content)
```

Sending it back is a matter of reading the column into a `[]byte`, setting the media type and writing the bytes:

```go
var content []byte
err := app.db.QueryRow("SELECT content FROM image WHERE id = ?", id).Scan(&content)
// ... handle sql.ErrNoRows with a 404 and other errors with a 500
w.Header().Set("Content-Type", "image/png")
w.Write(content)
```

> **Do not trust the browser.** The media type in the file's part of the form, like the file name, comes from the user's browser — or from whatever program the user chose to send the request with. It can claim anything. If your application must only accept images of a certain type, look at the bytes themselves: `http.DetectContentType(content)` recognises the *magic numbers* that common file formats start with. A GIF image, for example, always begins with the characters `GIF87a` or `GIF89a`.

### Exercise 4.1: GifBin

*Template: `exercises/part04/04_01_GifBin`*

In this exercise you build an application for storing and browsing GIF images. The page `templates/gifs.html` in the exercise folder shows one image at a time, with links to the previous and next images. Most of the application is yours to write: design the table and the code so that they fit the page.

Implement the following:

- A GET request to `/gifs` redirects the browser to `/gifs/1`.
- A GET request to `/gifs/{id}` shows the page `gifs.html`. Give it a `gifPage` (defined in `routes.go`) with the number of images in the database (`Count`), the id of the image if it exists (`Current`), the id of the previous image if there is one (`Previous`), and the id of the next image if there is one (`Next`). An id of 0 means "none". The previous image is the one with the largest id smaller than `{id}`; the next, the one with the smallest id larger than `{id}`. The page is shown with the status 200 also when there is no image with the id `{id}`: it is where the upload form is, so an empty GifBin must show it too. (This is an exception to the rule of Section 2.4 that an address which names nothing is answered with 404. Here only the address of the content, below, follows that rule.)
- A GET request to `/gifs/{id}/content` returns the image with the id `{id}` with the media type `image/gif`, or 404 if there is none.
- A POST request to `/gifs` takes the file from the form field `file` and stores it in the database — but only if it really is a GIF image. Do not trust the media type the browser sends; check the content with `http.DetectContentType`. Accept at most 5 MiB (`5<<20` bytes) in one request. The browser is always redirected to `/gifs` afterwards — also when the form had no file, when the file was too large and when it was not a GIF image; in those cases nothing is stored.

Write the table in `db.go`. Delete `database.db` whenever you change the schema.

> **Hint.** `SELECT MAX(id) FROM gif WHERE id < ?` finds the previous id. When there is no such row, `MAX` returns `NULL`, so scan it into a `sql.NullInt64`.

### Loading big columns only when needed

Files can be large, and a page that lists files should not load the contents of every one of them just to show their names. With hand-written SQL, the solution is simple: do not `SELECT` the column. The list query asks for the name and the size; only the download query asks for the content.

```sql
SELECT id, name, content_type, size FROM file ORDER BY id   -- for the list
SELECT name, content_type, content FROM file WHERE id = ?   -- for the download
```

> **Coming from Spring?** JPA programs mark such columns with `@Basic(fetch = FetchType.LAZY)`, so that the ORM loads them only when the program asks for the content. Leaving the column out of the query does the same.

### Storing and sending any kind of file

A file server should handle any kind of file and tell the browser what it is sending. For that, the application stores the media type and the name of each file along with its content — and its size, so that the list can show it without loading the content:

```sql
CREATE TABLE IF NOT EXISTS file (
	id           INTEGER PRIMARY KEY,
	name         TEXT NOT NULL,
	content_type TEXT NOT NULL,
	size         INTEGER NOT NULL,
	content      BLOB NOT NULL
);
```

All of these come from the upload:

```go
_, err = app.db.Exec(
	"INSERT INTO file (name, content_type, size, content) VALUES (?, ?, ?, ?)",
	header.Filename, header.Header.Get("Content-Type"), len(content), content)
```

When the file is downloaded, the handler sends the stored media type and size as headers:

```go
w.Header().Set("Content-Type", contentType)
w.Header().Set("Content-Length", strconv.Itoa(len(content)))
w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
w.Write(content)
```

The [`Content-Disposition`](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Content-Disposition) header tells the browser what to do with the body. With `inline`, the default, the browser shows the file if it can, as it would show an image. With `attachment`, it saves the file, and the `filename` parameter suggests a name for it. Building the header with `mime.FormatMediaType` writes the file name in the form the header needs — a simple name as it is (`attachment; filename=cat.gif`), a name with spaces or quotation marks inside quotation marks, and a name with non-ASCII characters in the encoded form `filename*=utf-8''...` — and file names come from users, so they can contain anything.

Headers must be set *before* the first call to `Write`. The first `Write` (or an explicit `w.WriteHeader(status)`) sends the status line and the headers, and changes to the headers after that have no effect.

> **Where should files live?** Storing files in the database keeps everything in one place and makes backups simple, which is why the exercises do it. Large applications often store files elsewhere — on a disk, or in an *object storage* service such as Amazon S3, Google Cloud Storage or an S3-compatible alternative — and keep only the metadata and the location of each file in the database. That keeps the database small and lets the storage service send the files directly to the browser.

> **Forms and DELETE.** HTML forms can only send GET and POST requests, so a "delete" button cannot send a DELETE request on its own. In this book, a delete button sends a POST request to an address that says what it does, such as `/files/{id}/delete`. In Section 6.4 we build APIs for JavaScript and other programs, which can use DELETE directly.

### Exercise 4.2: File Manager

*Template: `exercises/part04/04_02_FileManager`*

In this exercise you build a more general application for storing files and downloading them. As in the previous exercise, most of the application is yours to write: make sure your types fit the page `templates/files.html` in the exercise folder.

Implement the following:

- A GET request to `/files` shows the page `files.html` with all the files in the database: the name, the size in bytes and the media type of each. Use the type `File` in `file.go`, and do not load the contents of the files for this page.
- A POST request to `/files` stores the file sent in the form field `file` — its name, media type, size and content — and redirects the browser to `/files`. Accept at most 10 MiB in one request. A request without a file, or with too large a file, is answered with `400 Bad Request` and stores nothing, as in the `upload` handler above.
- A GET request to `/files/{id}` sends the file to the browser, with its stored media type as `Content-Type` and a `Content-Disposition` header of the type `attachment` whose `filename` parameter suggests the original file name; build it with `mime.FormatMediaType`, as above. If there is no such file, answer with 404.
- A POST request to `/files/{id}/delete` deletes the file and redirects the browser to `/files`.

## 4.2 A Few Words About Software Development

> **Learning objectives**
>
> - You know what version control, branches and pull requests are for.
> - You know what continuous integration means, and what a workflow that tests a Go project looks like.
> - You know why an application has separate staging and production environments.

This short section is background: it has no exercises, and you can skim it if you already work with Git and a CI service. It is here because the rest of the chapter — configuration, tests, deployment — only makes sense when you see where they sit in the daily work of a team.

Software is rarely built in one pass from a finished plan. A team finds out what the users need, builds a small part, shows it, and adjusts the plan to what it learned. The needs are often written down as short *user stories* — "As a user I want to see the newest messages first, so that I know what is going on" — and the team picks the most important few to build next. For this way of working to be safe, three things must be easy: changing the code without breaking what already works, checking that it still works, and getting a new version in front of users. Version control, automated tests and automated deployment are the tools for them.

### Version control

The source code of a project is kept in *version control*, from where everyone in the team can fetch the latest version and to which they send their changes. Every developer works on a copy of the project on their own computer, where changes disturb nobody else.

To work on a feature, a developer fetches the newest version of the project and creates a *branch*: a line of development separate from the main branch (usually called `main`). When the feature is done and tested locally, they send the branch to the shared repository and open a *pull request* (GitLab calls it a *merge request*): a proposal to merge the branch into `main`. Other developers review the changes and comment on them, and when everyone is satisfied, the branch is merged. Released versions are marked with *tags*, such as `v1.2.0`.

By far the most common version control system is [Git](https://git-scm.com/), and the most popular hosting services for Git repositories are [GitHub](https://github.com/) and [GitLab](https://about.gitlab.com/). The [Pro Git](https://git-scm.com/book/en/v2) book is a free and thorough guide.

### Continuous integration

The shared repository is typically connected to a *continuous integration* (CI) service, which builds the software and runs its tests every time something changes, and reports the results — on the pull request, for example, before anything is merged.

Running the tests on a separate machine as well as on the developer's own catches problems that do not show up locally: a different operating system, a file the developer forgot to commit, a dependency that only happened to be installed on their computer. If the tests fail on the CI machine, the developer knows that the change does not work everywhere yet.

GitHub's CI service is called [GitHub Actions](https://docs.github.com/en/actions). A *workflow* is a YAML file in the folder `.github/workflows` of the repository. A minimal workflow for a Go project looks like this:

```yaml
name: Test

on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v5
      - uses: actions/setup-go@v6
        with:
          go-version-file: go.mod
      - run: go vet ./...
      - run: go test -race ./...
```

On every push and pull request, GitHub starts a fresh virtual machine, checks out the code, installs the Go version named in `go.mod`, and runs `go vet` and the tests with the race detector. This book has a workflow of its own: it checks every exercise folder and builds the book you are reading. Other popular CI services include GitLab CI/CD and CircleCI. We write the tests that such a workflow runs in Section 4.5.

### Staging and production

When a feature is done, it is worth putting it somewhere people can try it and give feedback. Most applications have at least a *staging* environment and a *production* environment. Production is the one the real users use. Staging is as close to production as possible: it may get a copy of the production data from time to time (anonymised, if it contains personal information), and it is the last place to test a new version, and a good place for demos and training. When the version in staging is judged to work, it is moved to production. Production is kept separate from the other environments so that a mistake made while developing or testing cannot damage real data.

Moving a new version to production is often automated. A CI workflow can be set up so that when all tests pass on `main`, the new version is deployed automatically — this is called *continuous delivery* or *continuous deployment*. We look at how an application is told which environment it runs in in Section 4.4, and at deployment in Section 4.6.

## 4.3 Application Structure

> **Learning objectives**
>
> - You know the MVC architecture and the layered architecture.
> - You know what the front controller pattern means.
> - You can split an application into smaller internal services.

Several architectural patterns are used in designing web applications. The most typical are the MVC architecture and the layered architecture. Both are based on dividing responsibilities into clear parts.

### The MVC architecture

The MVC architecture aims to separate the user interface from the logic of the application, so that the user interface does not contain logic that matters for how the application works. In MVC, software is divided into three parts: the *model* (storing and retrieving data), the *view* (how the user interface looks and how data is presented) and the *controller* (handling the user's commands, and the application logic).

MVC originated in desktop applications, where the controller can be in constant contact with the view and the model: a single action in the user interface, such as editing a text field, triggers an event handler that updates the model, which may in turn ask the view to update itself.

In web applications, the controller code runs only when the browser sends a request. The code fetches data, for example from a database, and passes it to the part of the application that builds the view. When the view is ready, it is returned to the browser as the response. In our Go applications, the handlers play the part of the controller, the templates are the views, and the repositories and data types are the model.

The benefits of MVC come from the clear division of responsibilities. The views can be designed and built separately from the application logic, even by different people at the same time. The code becomes clearer, because the views contain no logic, the handlers receive requests and pass them on, and the model takes care of the data. And the same logic can serve several user interfaces — for example, HTML pages for people and a JSON API for programs.

### The front controller pattern

In a web application, all requests enter through one place. A single component receives every request and decides which code handles it. This is called the *front controller* pattern. In Go, the front controller is the `ServeMux`: the one handler that `ListenAndServe` gets, which matches the path and the method and calls the handler registered for them. A front controller is also the natural place for anything that concerns *every* request — logging, security checks, recovering from crashes — and we return to that idea with middleware in Section 5.2.

> **Coming from Spring?** In Spring, the front controller is a class called `DispatcherServlet`, which looks at each request and calls the controller method whose annotations match it.

### The layered architecture

When an application is divided into clear areas of responsibility, the way a request flows through the application also becomes clear. The layered architecture divides an application into layers, each of which uses the layer below it. In web applications, the layers are typically:

- the **view** layer: the templates;
- the **handler** layer: receiving requests and sending responses;
- the **service** layer: the application logic;
- the **storage** layer: repositories and other code that talks to databases and other storage.

An upper layer uses the services of the layer below it, but a lower layer never uses the layers above it: a repository does not know about HTTP, and a service does not render templates. In a strict layered architecture, calls never skip a layer on their way down. In this book we use an *open* layered architecture, where skipping is allowed: if a handler just needs to list some rows, it can call a repository directly. Adding a service that only forwards calls would add code without adding clarity.

### The handler layer

The main responsibilities of handlers are to receive requests, pass the work on to the right services, and pass the results on to the right view. Handlers also check the parameters of the request, so that services do not receive nonsense, such as a number that is not a number. We look at validating input in detail in Section 6.3.

### The service layer

The service layer provides services to the handlers. A service can wrap a component or an interface provided by a third party, or contain logic that would not belong in a handler: the rules of the application, the things that must hold no matter which handler asks. In Go, a service is an ordinary struct that holds the repositories it uses, created in `main` or in `newApplication` like everything else.

> **Coming from Spring?** Spring marks service classes with `@Service`, and the framework creates them and injects them where they are needed. Here you create the struct yourself and pass it on: there is no container.

Let us look at the application of Exercise 3.4 once more: the one with the accounts `0000`, `0001` and `0002`, where an account is named by its IBAN (a string) and an amount is a whole number. Suppose your solution gave the repository a method `Transfer(ctx, from, to, amount)` that moves the money in one transaction, as in Section 3.2. Now the bank gets two rules of its own: one transfer may move at most 10 000, and money cannot be transferred from an account to itself. Where do the rules go?

Not into the handler: tomorrow there may be a second handler that moves money, a JSON API for example, and it would have to repeat them. Not into the repository either: the repository protects the *data* (no money is created or destroyed), and a limit that the bank may change next month is not about the data. Rules like these are application logic, and the service is their home:

```go
// bankingService contains the rules of the bank.
type bankingService struct {
	accounts *accountRepository
}

const maxTransfer = 10_000

var (
	errSameAccount   = errors.New("the accounts must be different")
	errOverTheLimit  = errors.New("one transfer can move at most 10 000")
	errInvalidAmount = errors.New("the amount must be positive")
)

// Transfer moves amount from one account to another.
func (s *bankingService) Transfer(ctx context.Context, from, to string, amount int) error {
	switch {
	case amount <= 0:
		return errInvalidAmount
	case amount > maxTransfer:
		return errOverTheLimit
	case from == to:
		return errSameAccount
	}
	return s.accounts.Transfer(ctx, from, to, amount) // one transaction
}
```

The service checks that the amount is positive because it cannot compare a nonsense amount with the limit — but the repository's `Transfer` **keeps its own check**, exactly as Section 3.2 demands. The repository must never move a negative amount, whoever calls it; it cannot rely on every caller having gone through the service. The two checks do not replace each other: the lower layer guards the data, the upper layer adds the rules.

The handler becomes short. It reads the request, calls the service, and turns the result into a response:

```go
type application struct {
	accounts *accountRepository // for listing
	banking  *bankingService    // for moving money
}

func (app *application) transfer(w http.ResponseWriter, r *http.Request) {
	amount, err := strconv.Atoi(r.FormValue("amount"))
	if err != nil {
		http.Error(w, "the amount must be a whole number", http.StatusBadRequest)
		return
	}

	err = app.banking.Transfer(r.Context(), r.FormValue("from"), r.FormValue("to"), amount)
	switch {
	case errors.Is(err, errInvalidAmount), errors.Is(err, errOverTheLimit), errors.Is(err, errSameAccount),
		errors.Is(err, errInsufficientFunds), errors.Is(err, errNoSuchAccount):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case err != nil:
		serverError(w, err)
	default:
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}
```

Every error that means "this request cannot be carried out" becomes 400, also `errNoSuchAccount`: the accounts are named in the form, not in the address, so an account that does not exist is a mistake in the data that was sent, and 404 would wrongly say that the address `/` does not exist.

The most important benefit is that the rules of a transfer now live in one place. Any other part of the application that needs to move money — a scheduled job, a JSON API — calls `bankingService.Transfer` and gets exactly the same checks. Notice also what the service does *not* have: a `List` method that only calls `accounts.FindAll()`. In our open layered architecture the handler that lists the accounts keeps calling the repository directly, which is why `application` holds both. In a strict architecture the service would offer such a forwarding method, and the handlers would know only the service.

### Interfaces for dependencies

A service often depends on something outside the application: another web service, an e-mail server, a payment provider. Such dependencies are slow, cost money or need a network, and you do not want your tests to call them. The Go way to deal with this is to make the code depend on a small **interface** instead of a concrete type, and to define that interface where it is *used*:

```go
// jokeSource is anything that can come up with a random joke.
type jokeSource interface {
	RandomJoke(ctx context.Context) (Joke, error)
}

type application struct {
	jokes jokeSource
	// ...
}
```

In production, `main` passes a type that fetches jokes from a web API. In the tests, a few lines of fake do the job:

```go
type fakeJokes struct{ joke Joke }

func (f fakeJokes) RandomJoke(ctx context.Context) (Joke, error) { return f.joke, nil }

app := newApplication(db, fakeJokes{Joke{ID: "1", Text: "..."}})
```

Go interfaces are satisfied implicitly: `fakeJokes` never declares that it implements `jokeSource`; having the right method is enough. A common piece of Go advice sums up the approach: *accept interfaces, return structs*. A function asks for the smallest interface it needs, and gives back concrete types that callers can use fully. Do not define interfaces "just in case", though — introduce one when you have a second implementation, such as a test fake, that needs it.

### Exercise 4.3: Jokes

*Template: `exercises/part04/04_03_Jokes`*

The exercise folder contains an application that fetches jokes from a third-party web service, shows them to the user and lets the user vote on whether a joke was good. At the moment, the handlers in `routes.go` contain the voting logic themselves and use `voteRepository` directly.

Refactor the application: create a type `voteService` in `vote_service.go` that encapsulates the voting logic, and change the application so that it uses the repository only through the service. After the change, `application` must not have a field of type `*voteRepository`. The behaviour of the application must not change: a vote that is neither `up` nor `down` is still answered with 400. Keep using `voteRepository.Add`, which adds to the counts inside one SQL statement. Reading the counts, adding one in Go and saving the result would lose votes when two people vote at the same moment, which is why the bank transfer of Section 3.2 also changes the balance inside the `UPDATE` itself.

Notice how the application gets its jokes through the interface `jokeSource`: the tests use a fake joke source, so they need no network.

### The storage layer

The storage layer contains the code that stores and retrieves data. In our applications, that means the repositories and the SQL in them. Applications can use other kinds of storage too — a document database such as MongoDB, a key–value store such as Redis, or an object storage service for files — and each gets its own small layer of code that hides the details from the rest of the application.

### Data types across the layers

The types that describe the data, such as `Account` or `Movie`, live beside the layers rather than in one of them: the storage layer fills them, the service layer works with them, the handlers pass them to the templates. Some projects also define separate types for views — like the anonymous structs we have passed to templates — so that a change in the database does not force a change in every page. There is no single right way; teams choose an approach that fits their application.

> **Packages.** All our exercises are small enough to live in a single `main` package, and that is also the right choice for many real applications: split code into packages only when it helps. A larger Go web application might look like this:
>
> ```
> myapp/
> ├── go.mod
> ├── cmd/
> │   └── web/
> │       └── main.go         reads the configuration and starts the server
> └── internal/
>     ├── bank/               services and domain types
>     ├── storage/            repositories
>     └── web/                handlers, templates, routes
> ```
>
> The `internal` directory is special in Go: packages inside it can only be imported by code in the module that contains it. It lets you organise your code into packages without making them a public library that other modules could depend on.

## 4.4 Configuration

> **Learning objectives**
>
> - You know that applications run in several different environments.
> - You can configure an application with environment variables and command-line flags.
> - You can make an application behave differently in different environments.

Every developer has an environment of their own in which they develop and test the application. The source code lives in version control, and it must not depend on the environment: moving the application from one computer to another should not require changes to the source code. The same goes for releasing a new version to users. When an application is in production, it typically has a different database address than during development, perhaps a different database system altogether, and different passwords and logging settings.

So we need a way to give the application settings that depend on the environment.

### Environment variables

Most Go applications follow a simple rule popularised by the [Twelve-Factor App](https://12factor.net/config) methodology: **configuration lives in the environment**. Each setting is read from an *environment variable*, which is set differently on each machine: on your computer, in the CI service, on the staging and production servers.

```go
dbPath := os.Getenv("DATABASE_PATH") // "" if the variable is not set
if dbPath == "" {
	dbPath = "database.db"
}
```

`os.Getenv` returns the empty string for a variable that is not set; `os.LookupEnv` also tells you whether the variable exists at all. On Linux and macOS, a variable is set for one command by writing it in front of it, or for the whole terminal session with `export`:

```
$ DATABASE_PATH=/tmp/test.db go run .
$ export APP_ENV=production
```

In PowerShell, use `$env:APP_ENV = "production"`.

> **Coming from Spring?** Spring has *profiles*: configuration files such as `application-production.properties`, of which the one matching the active profile — chosen with the environment variable `SPRING_PROFILES_ACTIVE` — is loaded on top of the defaults. Go has no built-in profiles; one variable per setting does the same job.

### Command-line flags

Settings can also be given as command-line flags, which are handy during development. The standard library's [`flag`](https://pkg.go.dev/flag) package parses them:

```go
addr := flag.String("addr", ":8080", "the address to listen on")
flag.Parse()
log.Fatal(http.ListenAndServe(*addr, app.routes()))
```

`go run . -addr :9000` starts the server on port 9000, and `go run . -h` prints the available flags with their descriptions — documentation for free.

A common combination is to give every setting a default, let an environment variable override the default, and let a flag override the environment variable. The function that reads the configuration is easiest to test if it does not touch the real environment directly, but receives the arguments and a lookup function as parameters:

```go
func loadConfig(args []string, getenv func(string) string) (config, error)
```

`main` calls it with `os.Args[1:]` and `os.Getenv`; tests call it with whatever they like. The package-level `flag.String` and `flag.Parse` always read the real command line, so the function needs a `flag.FlagSet` of its own. Here is the whole function for a configuration with a single setting:

```go
type config struct {
	Addr string
}

func loadConfig(args []string, getenv func(string) string) (config, error) {
	addr := ":8080" // 1. the default
	if port := getenv("PORT"); port != "" {
		addr = ":" + port // 2. the environment overrides the default
	}

	fs := flag.NewFlagSet("myapp", flag.ContinueOnError)
	addrFlag := fs.String("addr", addr, "the address to listen on")
	if err := fs.Parse(args); err != nil { // 3. a flag overrides the environment
		return config{}, err
	}
	return config{Addr: *addrFlag}, nil
}
```

1. The setting starts from its default.
2. If the environment variable is set, its value replaces the default. Hosting platforms give the port as a bare number in `PORT`, such as `8080`, while `http.ListenAndServe` wants an address such as `:8080` — hence the `":" + port`.
3. The trick is in `fs.String`: its second argument is the value the flag has when it is *not* given on the command line. By passing the value from steps 1 and 2, the flag wins when it is given, and otherwise the environment or the default stays. `fs.String` returns a pointer, which is filled in by `fs.Parse(args)`.

`flag.ContinueOnError` makes `Parse` return an error for an unknown flag; the default behaviour of the package-level functions is to print a message and exit the whole program, which a test could not survive.

> **Secrets.** Passwords, API keys and other secrets must never be committed to version control — not even in a private repository, and not even "temporarily". Give them to the application through the environment, and in production keep them in the secret store of your hosting platform. A file called `.env` with `NAME=value` lines is a common convenience during development; if you use one, add it to `.gitignore`. Go's standard library does not read `.env` files, but third-party packages do, and many tools (Docker Compose, for one) understand them.

### Environments and safety

The application on a developer's computer, in staging and in production can all look identical. In the worst case, the only way to tell them apart is the address bar of the browser. It is not unheard of for a developer to "test" something on what they think is their local copy, and to find out that it was production — adding and deleting products in a web shop, or changing prices.

Configuration can make such accidents less likely. The application can show a big, impossible-to-miss banner in its administration pages when it runs in production, or use a different colour scheme in staging. Let us try this in an exercise.

### Exercise 4.4: Configuration

*Template: `exercises/part04/04_04_Configuration`*

The application reads its configuration with the function `loadConfig` in `config.go`. It has three settings:

| Field    | Default         | Environment variable | Flag    |
|----------|-----------------|----------------------|---------|
| `Env`    | `"development"` | `APP_ENV`            | `-env`  |
| `Addr`   | `":8080"`       | `PORT`               | `-addr` |
| `DBPath` | `"database.db"` | `DATABASE_PATH`      | `-db`   |

A flag overrides an environment variable, which overrides the default. An environment variable that is empty counts as not set. `PORT` holds only the number of the port: with `PORT=9000`, `Addr` becomes `":9000"`. The flag `-addr` takes a whole address, such as `:9090`.

1. Implement `loadConfig`, following the sketch above. Use a `flag.FlagSet` created with `flag.ContinueOnError`, so that an unknown flag is returned as an error. (Call `SetOutput(io.Discard)` on it if you do not want it to print usage messages in the tests.)
2. Register a handler for `GET /environment` that returns the name of the environment as plain text.
3. Change `templates/index.html` so that the page shows the name of the environment, and — only in production — the banner `<p class="warning">PRODUCTION</p>` at the top. In a template, `{{if eq .Env "production"}}` compares two values.

Try the application with different settings:

```
go run .
go run . -env staging -addr :9090
APP_ENV=production go run .
```

The last line is for Linux and macOS. In PowerShell, write `$env:APP_ENV = "production"; go run .` (the variable then stays set until you close the terminal or run `Remove-Item Env:APP_ENV`).

## 4.5 Testing Applications

> **Learning objectives**
>
> - You know what unit testing, integration testing and system testing mean.
> - You can write automated unit, integration and system tests in Go.

Tests make development easier, and they make later maintenance much easier. Testing can be roughly divided into three kinds: unit testing, integration testing and system testing. There are others too, such as usability and security testing, which we do not look at here.

**Unit tests** examine individual components of the application, and check that their interfaces work as intended. **Integration tests** check that components work together as they should. **System tests** check that the whole system works as required, through the same interface its users use — for a web application, through HTTP and the browser.

Go's `testing` package and `go test` command cover all three. You have been reading and running tests since Chapter 1; now we look at them more closely.

### Unit tests

A unit test examines the smallest testable parts of a program, such as a function or a method. When every type and function has one clear responsibility — the [single-responsibility principle](https://en.wikipedia.org/wiki/Single-responsibility_principle) — each responsibility can also be tested on its own.

Go tests live next to the code they test, in files ending in `_test.go`, and are functions whose names start with `Test` and that take a `*testing.T`. The money parser of the bank system in Chapter 3 is a good unit to test. Instead of writing one test function per input, Go programmers usually write a **table-driven test**: a slice of cases and a loop over them.

```go
func TestParseCents(t *testing.T) {
	tests := []struct {
		input string
		want  Cents
	}{
		{"12", 1200},
		{"12.3", 1230},
		{"12.34", 1234},
		{"0.05", 5},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := parseCents(tt.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("parseCents(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
```

`t.Run` runs each case as a *subtest* with its own name, so a failure reports exactly which input failed, and `go test -run 'TestParseCents/^12\.3$'` runs a single case. Each part of the pattern is a regular expression that may match anywhere in the name, so the shorter `'TestParseCents/12.3'` would also run the case `12.34`. `t.Errorf` reports a failure and continues; `t.Fatalf` reports it and stops the test. Adding a case is one line.

### Integration tests

An integration test checks that several components work together — for example a service, its repository and a real database. A Go test simply builds the components it needs, the same way `main` does. Since our repositories receive their `*sql.DB` from outside, a test can give them a fresh in-memory database. Here is a test of the `bankingService` of Section 4.3:

```go
func TestTransfer(t *testing.T) {
	db, err := openDatabase(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	accounts := &accountRepository{db: db}
	banking := &bankingService{accounts: accounts}
	_, err = db.Exec("INSERT INTO account (iban, balance) VALUES ('first', 200), ('second', 0)")
	if err != nil {
		t.Fatal(err) // without the accounts, the rest of the test would mean nothing
	}

	if err := banking.Transfer(context.Background(), "first", "second", 200); err != nil {
		t.Fatal(err)
	}

	assertBalance(t, db, "first", 0)
	assertBalance(t, db, "second", 200)
}
```

`t.Cleanup` registers a function that runs when the test ends, whether it passes or fails. Every test gets a database of its own, so tests cannot disturb each other, and nothing is left on the disk. Notice that the test checks the error of *every* step, also of the `INSERT` that only prepares the data: a preparation that fails silently makes the test fail later, in a confusing place.

> **Coming from Spring?** A Spring integration test starts the application context so that the components can be injected into the test, and uses a test profile to point them at an in-memory database. Here the test creates the three values itself, so there is nothing to start and no profile to choose.

The test above checks only that the money arrived. It does not check side effects: did the service move money to some third account as well? What happens when the source account does not have enough money? Good tests cover the edge cases and the failures, not just the happy path. Exercise 3.4's tests are an example.

Helper functions like `assertBalance` should call `t.Helper()` first. Then, when an assertion inside the helper fails, `go test` reports the line in the *test* that called the helper, which is the line you want to see.

### Testing handlers

The tests of the exercises have tested handlers with `httptest.NewRecorder`, which records the response of a handler without any network: a request goes in, through the router and the handler, and you examine the status, the headers and the body that come out.

```go
func TestMessagesPage(t *testing.T) {
	handler := newApplication(testDatabase(t)).routes()

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/messages", nil))

	if recorder.Code != http.StatusOK {
		t.Errorf("status should be 200, was %d", recorder.Code)
	}
	if !strings.Contains(recorder.Body.String(), "Awesome") {
		t.Error("the page should contain the text Awesome")
	}
}
```

The test checks the rendered HTML, which is what the user actually sees.

> **Coming from Spring?** The recorder is the closest Go equivalent of `MockMvc`. `MockMvc` can also inspect the *model* — the data a controller passed to its view — because Spring keeps it as a separate object. Our handlers pass data straight to `render`, so the tests look at the page instead.

### System tests

A system test exercises the application through the same interface its users use. A step closer to reality than the recorder is [`httptest.NewServer`](https://pkg.go.dev/net/http/httptest#NewServer), which starts a real HTTP server on a free port of the local machine. The test talks to it with an ordinary `http.Client`, over a real network connection:

```go
server := httptest.NewServer(newApplication(db).routes())
defer server.Close()

response, err := server.Client().PostForm(server.URL+"/actors", url.Values{"name": {"Uuno Turhapuro"}})
```

The client follows redirects the way a browser does: after the POST, it receives the `303 See Other`, sends a GET to the `Location`, and `response` is the page the user would end up seeing. Exercise 4.6 wraps this in a tiny "browser" type with methods such as `visit`, `submit` and `linkTo`, which lets a test read like a description of what a user does:

```go
b := startBrowser(t)
b.visit("/actors")
b.submit("/actors", url.Values{"name": {"Uuno Turhapuro"}})
if !b.contains("Uuno Turhapuro") {
	t.Error("the new actor should be listed")
}
```

One more step towards reality is a tool that drives a real browser: it clicks buttons, fills in fields and runs the page's JavaScript. [Selenium](https://www.selenium.dev/) is the best-known one, and Go has its own — [chromedp](https://github.com/chromedp/chromedp) controls Chrome, and [Playwright for Go](https://github.com/mxschmitt/playwright-go) controls Chrome, Firefox and WebKit. They are the right choice when a page depends on JavaScript, which ours do not before Section 7.1; they need a browser installed and are much slower than HTTP-level tests, so most projects have only a few of them.

> **Useful flags.** `go test ./...` runs the tests of every package under the current directory. `-v` lists every test, `-run Pattern` runs only matching tests, `-count=1` disables the cache of test results, `-race` turns on the race detector, and `-cover` reports how much of the code the tests executed. `go test -coverprofile=cover.out` followed by `go tool cover -html=cover.out` shows the coverage line by line in the browser.

### Exercise 4.5: Airports and Aircraft Test

*Template: `exercises/part04/04_05_AirportsAndAircraftTest`*

Remember the airports and aircraft of Exercise 3.3? This version of the application has a service layer: `airportService` in `service.go`. It has no tests, though, and the test files in the exercise folder contain only empty test functions that fail. Your task is to write the tests.

The file `helpers_test.go` contains helpers you can use:

| Helper | What it does |
|--------|--------------|
| `testDatabase(t)` | Returns an empty in-memory database (a `*sql.DB`) that is closed when the test ends. |
| `send(handler, method, target, form)` | Makes one request to the handler and returns the recorded response. `form` is a `url.Values` that is sent as a submitted form, or `nil`. |
| `page(t, handler, target)` | Fetches `target` with GET, fails the test unless the status is 200, and returns the body as a string. |
| `submit(t, handler, target, form, redirectTo)` | Posts `form` to `target`, and fails the test unless the answer is a redirect to `redirectTo`. |

**`airport_service_test.go`.** Test `airportService` with an in-memory database:

- `TestCreateSavesAirport`: when an airport is created with `Create`, it is stored in the database with the given identifier and name. Check this with an SQL query of your own.
- `TestListReturnsAllAirports`: `List` returns all airports in the database. Create a few airports first, so the database is certainly not empty.
- `TestCreateDoesNotDuplicateAirport`: creating an airport with an identifier that already exists does not add another airport. Precisely: the second `Create` returns the error `errDuplicateAirport` (defined in `service.go`; compare with `errors.Is`), and the database still contains exactly one airport with that identifier, with its original name. When you run this test, you will notice that `Create` does not have this check yet. Add it to `Create`; the repository method `ExistsByIdentifier` is there for it. The handler `createAirport` already answers `errDuplicateAirport` with `400 Bad Request`.

**`aircraft_routes_test.go`.** Test the aircraft pages through `newApplication(db).routes()`:

- `TestAircraftPageIsShown`: a GET request to `/aircraft` is answered with status 200 and the aircraft page.
- `TestPostingAircraftSavesIt`: a POST request to `/aircraft` with the form field `name` set to `HA-LOL` is answered with a redirect, after which the database contains an aircraft named `HA-LOL`. Check the database with a query of your own.
- `TestPostedAircraftIsListed`: after a POST request to `/aircraft` with the name `XP-55`, the page at `/aircraft` lists `XP-55`.

The exercise has no tests that test your tests. Make each of your tests fail at least once on purpose — change an expected value, comment out a line in the code under test — to see that it really tests something.

### Exercise 4.6: Movie Database Test

*Template: `exercises/part04/04_06_MovieDatabaseTest`*

The exercise folder contains an application for managing movies and actors. In this exercise you practise system testing with the browser of `browser_test.go`, which drives the application on a real test server. As in the previous exercise, you write the tests yourself.

The browser remembers the last page it loaded, and its methods work on that page:

| Method | What it does |
|--------|--------------|
| `startBrowser(t)` | Starts the application on a test server with an empty database, and returns a browser `b` for it. |
| `b.visit(path)` | Opens the page at `path`, for example `/actors`. |
| `b.submit(action, values)` | Sends a form to the address `action` with the given `url.Values` (or `nil` for a form without fields), and follows the redirect to the next page. |
| `b.contains(text)` | Tells whether the current page contains `text` (a `bool`). |
| `b.linkTo(text)` | Returns the address (the `href`) of the link whose text is `text`, such as `/actors/1`. |
| `b.actionOf(id)` | Returns the `action` of the form that contains the element with the given `id`, for example the id of its submit button. |
| `b.optionValue(text)` | Returns the `value` of the `<option>` whose text is `text`. |

`linkTo`, `actionOf` and `optionValue` fail the test if the page has no such element. The names of the form fields are in the pages in the folder `templates`: the actor form has `name`, the movie form has `name` and `lengthInMinutes`, and the form on an actor's page has `movieId`.

**Adding and removing an actor.** In `actor_test.go`, write the test `TestAddAndRemoveActor` with these steps:

1. Go to the actor page, `/actors`.
2. Check that the page does not contain the text "Uuno Turhapuro".
3. Send the actor form (`/actors`) with the name "Uuno Turhapuro".
4. Check that the page contains the text "Uuno Turhapuro".
5. Press the remove button of "Uuno Turhapuro". The button has the id `remove-` followed by the id of the actor. Get the id from the link to the actor's page — `b.linkTo("Uuno Turhapuro")` returns `/actors/` followed by the id — then find the address of the button's form with `actionOf`, and send that form with `submit`.
6. Check that the page does not contain the text "Uuno Turhapuro".

**Adding a movie, and an actor to the movie.** In `movie_test.go`, write the test `TestAddMovieAndActorToMovie` with these steps:

1. Go to the movie page, `/movies`.
2. Check that the page contains neither "Uuno Epsanjassa" nor "Uuno Turhapuro".
3. Send the movie form with the name "Uuno Epsanjassa" and the length 92.
4. Check that the page contains "Uuno Epsanjassa" but not "Uuno Turhapuro".
5. Go to the actor page and add the actor "Uuno Turhapuro".
6. Check that the page contains "Uuno Turhapuro".
7. Follow the link "Uuno Turhapuro" to the actor's own page.
8. Send the form of the button with the id `add-to-movie`, choosing the movie "Uuno Epsanjassa": the form field `movieId` gets the value that `optionValue` finds for the option.
9. Go to the movie page.
10. Check that the page contains both "Uuno Epsanjassa" and "Uuno Turhapuro".

Notice how deleting an actor also removes them from every movie: the join table `movie_actor` declares its foreign keys with `ON DELETE CASCADE` (Section 3.1), so when an actor or a movie is deleted, the database deletes the rows of the join table that refer to it.

> **Coming from Spring?** A JPA version of this application has to loop over the movies of the actor and remove the actor from each before deleting it. Here the schema says it once.

## 4.6 Deploying an Application to the Cloud

> **Learning objectives**
>
> - You know what an application needs in order to run on a server in the cloud.
> - You know how to build a Go application for another operating system and how to package it as a container image.
> - You know the options for running an application on the internet for everyone to see.

So far our applications have run on our own computers. Let us look at what it takes to put an application on the internet for everyone to use.

For years the easy answer was Heroku, whose free tier put countless small projects online; that free tier ended in 2022. Today, the most common way to run a small web application is to package it as a **container image** and give it to a platform that runs containers: for example [Google Cloud Run](https://cloud.google.com/run), [Fly.io](https://fly.io/), [Render](https://render.com/) or [Railway](https://railway.com/). Many of them have free allowances that are enough for a small project. Alternatively, you can rent a small virtual server and run the application on it yourself. Whatever you choose, the application needs the same few things.

### A single binary

Go makes the first step easy. `go build` produces a single executable file that contains the whole application — with our embedded templates and static files, really the *whole* application. You can even build it for another operating system and processor from your own computer, by setting two environment variables:

```
$ GOOS=linux GOARCH=amd64 go build -o myapp .
```

That is the form for Linux and macOS. PowerShell sets the variables on lines of their own, and they stay set until you close the terminal or remove them:

```
PS> $env:GOOS = "linux"; $env:GOARCH = "amd64"
PS> go build -o myapp .
PS> Remove-Item Env:GOOS, Env:GOARCH
```

Our SQLite driver is pure Go, so the binary does not need a C library either. Setting `CGO_ENABLED=0` makes sure of it, and the result is a *static* binary that runs on practically any Linux machine.

### What the platform expects

Hosting platforms expect a few things from the application. Most of them are good practice anyway.

**Read the port from the environment.** A platform tells the application which port to listen on, usually in the environment variable `PORT`. The `loadConfig` of Exercise 4.4 does exactly that.

**Speak plain HTTP.** Users reach the application at an `https://` address, but the encryption is not the application's job: the platform's own front server holds the certificate, *terminates* TLS, and passes each request on to the application as plain HTTP inside the platform's network. So the application keeps calling `ListenAndServe`, exactly as on your computer, and needs no certificate. Section 7.2 looks at HTTPS itself.

**Listen on all interfaces.** An address such as `:8080` listens on all network interfaces. `localhost:8080` would accept only connections from the same machine, which inside a container means from nobody.

**Log to standard output.** The platform collects everything the application prints and shows it in its logs; the `log` package writes to standard error by default, which platforms collect too. For structured logs that are easy to search, look at the standard library's [`log/slog`](https://pkg.go.dev/log/slog) package.

**Shut down gracefully.** When the platform stops or replaces the application, it sends it the signal `SIGTERM` and waits a few seconds before killing it. A well-behaved server stops accepting new connections and lets the requests in progress finish. `http.Server` has a `Shutdown` method for exactly this:

```go
func main() {
	cfg, err := loadConfig(os.Args[1:], os.Getenv)
	if err != nil {
		log.Fatal(err)
	}
	// ... open the database, create the application ...

	server := &http.Server{
		Addr:              cfg.Addr,
		Handler:           app.routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	// ctx is cancelled when the program receives Ctrl+C or SIGTERM.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("Listening on %s", cfg.Addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	<-ctx.Done() // wait for the signal
	log.Println("Shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Print(err)
	}
}
```

This `main` is longer than the ones we have written, and it uses two things we have not needed before: a goroutine that we start ourselves, and a channel. Section 7.4 covers both properly; here is what each step does.

1. **Create the server.** `http.ListenAndServe(addr, handler)` is a shortcut that creates an `http.Server` and starts it. Creating the server ourselves gives us a value whose `Shutdown` method we can call later. It also lets us set timeouts: `ReadHeaderTimeout` stops a client from keeping a connection open forever by sending its request headers one byte at a time.
2. **Ask to be told about signals.** `signal.NotifyContext` returns a context (Section 3.2 used one to cancel a query) that is cancelled when the program receives one of the listed signals: `os.Interrupt` is Ctrl+C, and `SIGTERM` is what a platform sends. `defer stop()` ends the listening for signals when `main` returns; after that, a second Ctrl+C stops the program at once, as usual.
3. **Serve in the background.** `ListenAndServe` does not return while the server runs, so `main` could never get to the waiting below it. `go func() { ... }()` defines a function without a name and starts it as a *goroutine*: it runs at the same time as the rest of `main`. (The server has started a goroutine for every request all along; this is the first one we start ourselves.) When `Shutdown` is called, `ListenAndServe` returns the error `http.ErrServerClosed`, which is not a failure, so the goroutine ignores it. Any other error means the server could not start — the port is taken, for example — and stops the program.
4. **Block until the signal.** `ctx.Done()` is a *channel*, and `<-ctx.Done()` waits until something arrives on it or it is closed. It is closed when the context is cancelled, so this one line means: sleep here until Ctrl+C or `SIGTERM`.
5. **Shut down with a deadline.** `Shutdown` stops accepting new connections and waits for the requests in progress to finish. It gets a *fresh* context with a timeout of ten seconds: `ctx` is no use here, because it is already cancelled, and `Shutdown` would give up immediately. If the requests are not done within ten seconds, `Shutdown` returns an error, and the program exits anyway.

Because this `main` ends by returning rather than by calling `log.Fatal`, deferred calls now run: a `defer db.Close()` after opening the database closes it properly on the way out.

**Offer a health check.** Many platforms check regularly that the application is alive, by requesting a path such as `/healthz` and expecting a `200 OK`. A handler that writes `ok` is often enough; one that also pings the database (`db.PingContext(r.Context())`) is better.

### A container image

A *container image* packages the application together with everything it needs to run, in a format that every container platform understands. Images are described in a `Dockerfile`. For a Go application, a *multi-stage build* is typical: the first stage compiles the program in an image that has Go installed, and the second copies only the finished binary into a tiny image.

```dockerfile
# Stage 1: build the program.
FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /app . && mkdir /data

# Stage 2: a minimal image with only the program in it.
FROM gcr.io/distroless/static-debian12
COPY --from=build /app /app
# An empty directory that the unprivileged user (id 65532) may write to.
COPY --from=build --chown=65532:65532 /data /data
WORKDIR /data
USER nonroot:nonroot
ENV PORT=8080 DATABASE_PATH=/data/database.db
EXPOSE 8080
ENTRYPOINT ["/app"]
```

The final image contains the static binary, CA certificates for HTTPS connections, and very little else — no shell, no package manager — which makes it small (a few tens of megabytes) and leaves little for an attacker to work with. `USER nonroot:nonroot` runs the program as an unprivileged user, which in this image has the id 65532. That user may not write to the root of the file system, where a container starts by default, so an application that creates `database.db` in its working directory would stop at once with "unable to open database file". The image therefore gets one directory that the user owns, `/data` — created in the build stage, because the final image has no shell to run `mkdir` with — and starts the program there. `DATABASE_PATH` says the same to an application that reads its configuration from the environment, as in Exercise 4.4. With [Docker](https://www.docker.com/) or [Podman](https://podman.io/) installed, you can build and run the image on your own computer:

```
$ docker build -t myapp .
$ docker run --rm -p 8080:8080 myapp
```

Container platforms build the image from the `Dockerfile` themselves, or accept an image you have pushed to a container registry. With Google Cloud Run, for example, `gcloud run deploy myapp --source .` builds the image in the cloud and starts the application at an HTTPS address; Fly.io has `fly launch` and `fly deploy`. Each platform has a getting-started guide for Go applications, and the steps change from time to time, so follow the platform's own documentation.

> **Try it yourself.** This section has no exercise with tests, because a test cannot check a deployment for you. If you have Docker or Podman, take an hour for this instead. Copy your solution of Exercise 4.4 into a folder of its own, and run `go mod init myapp` and `go mod tidy` in it. (1) Add a handler for `GET /healthz` that answers `ok`. (2) Replace the end of `main` with the graceful shutdown above, start the program, press Ctrl+C, and check that it prints "Shutting down". (3) Add the `Dockerfile` above, build the image and run it; open `http://localhost:8080/environment`. The program has no dependencies outside the standard library, so there is no `go.sum` file: write `COPY go.mod ./` instead of `COPY go.mod go.sum ./`, and leave out the line `RUN go mod download`. (4) Run it again as `docker run --rm -e APP_ENV=production -p 8080:8080 myapp`, and look for the banner on the front page. (5) Stop the container with `docker stop` from another terminal: that sends `SIGTERM`, and `docker logs` should show the same "Shutting down".

### Where does the data go?

There is one important catch. The file system of a container is *ephemeral*: when the platform restarts or replaces the container, every file written inside it is gone — including an SQLite database file. There are a few ways to deal with that:

- **A persistent volume.** Some platforms, such as Fly.io, can attach a disk that survives restarts. Mount it at `/data`, or wherever `DATABASE_PATH` points. On your own computer, `docker run --rm -p 8080:8080 -v myapp-data:/data myapp` does the same with a named volume. This suits SQLite well, as long as one instance of the application runs at a time.
- **A managed database service.** Every major cloud offers PostgreSQL as a service, and so do specialised providers. The application then connects over the network with a driver such as `github.com/jackc/pgx`, using a connection string from the environment. The repositories stay almost the same; the SQL needs small changes where the dialects differ, such as `$1` instead of `?` for parameters.
- **Replicating SQLite.** Tools such as [Litestream](https://litestream.io/) continuously copy an SQLite database to object storage, and restore it when the container starts.

When the database schema changes after the application is already in production, `CREATE TABLE IF NOT EXISTS` is no longer enough: the existing tables must be changed without losing their data. Such changes are made with *migrations* — numbered SQL scripts applied in order, with tools such as [goose](https://github.com/pressly/goose) or [golang-migrate](https://github.com/golang-migrate/migrate).

### Updating the application

Once the application runs, updating it is usually a matter of pushing a new version. Many platforms can watch a GitHub repository and deploy every new commit to `main`, or be called from a CI workflow after the tests have passed — the continuous deployment from Section 4.2. When something goes wrong, the platform's logs are the first place to look.

## 4.7 Summary

In this chapter we looked at media types and handled files: we served files from disk and from embedded folders, received uploads in multipart forms with a size limit, checked their real type with `http.DetectContentType`, stored them in `BLOB` columns, and sent them back with the right `Content-Type` and `Content-Disposition`. We looked briefly at how teams develop software: version control with branches and pull requests, continuous integration with GitHub Actions, and staging and production environments. We discussed MVC, the front controller and the layered architecture, moved application logic into services, and decoupled dependencies with small interfaces. We configured applications with environment variables and flags. We wrote unit tests, table-driven tests, integration tests against an in-memory database, handler tests with a recorder and system tests against a real test server. Finally, we prepared an application for the cloud: a static binary, the port from the environment, graceful shutdown, a container image, and a plan for the data.

In the next chapter we look at how a web application remembers its users between requests: cookies, sessions, authentication and authorization.

Before moving on, take a moment to reflect. Which kind of test — unit, integration or system — would have caught the bugs you made in the exercises of this book so far? Then write a multiple-choice question that would test whether another reader has understood why the browser's `Content-Type` for an uploaded file cannot be trusted, and answer it.
