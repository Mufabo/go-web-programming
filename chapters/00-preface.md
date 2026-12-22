# Preface

This book is an introduction to writing web applications that run on a server. It explains how the web works underneath — addresses, the HTTP protocol, HTML — and then teaches you to build web applications that answer requests, render pages, accept form submissions, store data in a database, remember who their users are and offer APIs to other programs. Along the way it discusses how such applications are structured, tested, secured, deployed and scaled.

The language of the book is **Go**, and the book uses the most recent release, Go 1.27. Go is a natural fit for the subject. Its standard library contains a complete, production-quality HTTP server and client (`net/http`), a safe HTML template engine (`html/template`), a database interface (`database/sql`), JSON support and a testing package with tools made for web handlers (`net/http/httptest`). Most of the book therefore needs no framework at all: you will see every moving part, and nothing happens "by magic".

## Where this book comes from

The structure, the order of topics and the exercise ideas follow the University of Helsinki course *Web-palvelinohjelmointi Java* ("Web Server Programming, Java"), written by Arto Hellas and Matti Luukkainen of the Agile Education Research Group and published on the MOOC.fi platform. The original course uses Java and the Spring Boot framework. Its material is licensed under Creative Commons BY-NC-SA 4.0, and this book is an adaptation released under the same license.

Turning a Spring course into a Go course is a translation in two senses. The Finnish text has been rewritten in English, and the technology has been replaced:

| Original course (Java) | This book (Go) |
|---|---|
| `Socket`, `ServerSocket` | `net.Dial`, `net.Listen` |
| Spring Boot controllers, `@GetMapping` | `net/http` handlers, `http.ServeMux` patterns |
| `@RequestParam`, `@PathVariable` | `r.URL.Query()`, `r.FormValue`, `r.PathValue` |
| Thymeleaf templates | `html/template` |
| Spring Data JPA, H2 | `database/sql`, SQLite |
| Spring dependency injection | Passing dependencies explicitly with structs and constructors |
| Spring profiles | Environment variables and flags |
| MockMvc, JUnit | `net/http/httptest`, `testing` |
| Spring Security | Sessions, cookies, `bcrypt` and middleware |
| Project Reactor | Goroutines, channels and server-sent events |

Some sections changed more than others. Where Spring does something for you behind an annotation, this book shows the few lines of Go that do the same thing in the open, and explains why. For readers who know the original technology, boxes titled **Coming from Spring?** compare the two. They are optional: the book needs no Java, and you lose nothing by skipping them. Facts that had aged since the original was written — the state of HTTP/2 and HTTP/3, for example — have been brought up to date.

## What you should know already

The original course assumes that its students have completed introductory and advanced programming courses and a course on databases. This book assumes roughly the same:

- **Go basics.** You can write and run Go programs: variables, functions, `if` and `for`, slices, maps, structs, pointers, methods, interfaces and packages. You have used `defer`, passed a function as a value (a function literal, or *closure*, such as `func() { ... }`), and handled errors, including comparing an error with `errors.Is`. If you know another language well, the official [Tour of Go](https://go.dev/tour/) covers what you need in an afternoon or two. You can also take a look at my [Extended Tour of Go](https://fatihs-ai-dumping-ground.duckdns.org/posts/20261025_extended-tour-of-go/), which is the "Tour of Go" with annotations from me.
- **SQL basics.** You can create a table and write `SELECT`, `INSERT`, `UPDATE` and `DELETE` statements, including simple joins. Chapter 3 goes further — foreign keys, `GROUP BY`, subqueries, transactions and indexes — and explains each of them as it appears, so a first databases course is helpful but not required.
- **A little HTML.** You have seen an HTML page before. Chapter 1 explains how a document is built, and Section 2.1 has a short primer on the elements the book uses.

The rest of Go is introduced where it is first needed: mutexes and data races in Section 2.1, struct embedding and `context.Context` in Chapter 3 (Section 3.2 has a box on what a context is), and goroutines and channels properly in Section 7.4. When one of them appears earlier in passing, the text says what you need to know at that point.

You do not need any earlier experience of web programming.

## How the book is organised

There are seven chapters. Each corresponds to one *part* of the original course, and is about a week of work.

| Chapter | Topics |
|---|---|
| 1 | How the Internet works: URIs, DNS, HTTP and HTML. A browser and a server with raw TCP. First web applications with `net/http`: paths and query parameters |
| 2 | Views with `html/template`, forms and the POST/Redirect/GET pattern, storing data in an SQL database, path variables |
| 3 | Several related tables, transactions, the N+1 query problem, limiting and ordering results |
| 4 | Media types and files, the software development process, application structure, configuration, testing, deploying to the cloud |
| 5 | Stateless HTTP and how to add state with cookies and sessions, authentication and authorization |
| 6 | Shared page layouts and stylesheets, validating input, REST APIs and JSON |
| 7 | JavaScript in the browser, web application security, scaling, concurrency with goroutines and streaming |

Each chapter starts with learning objectives and ends with a summary. Exercises are spread through the text, right after the material they practise.

## Setting up

You need three things.

**Go 1.27 or newer.** Download it from [go.dev/dl](https://go.dev/dl/) and follow the installation instructions for your operating system. Check the installation in a terminal:

```
$ go version
go version go1.27.4 linux/amd64
```

The exercise module declares `go 1.27`. If your installed Go is older but at least 1.21, the `go` command downloads the right toolchain automatically the first time you build an exercise.

**An editor with Go support.** Visual Studio Code with the official Go extension and JetBrains GoLand are both good choices. Any editor works, as long as you can run `go` commands in a terminal next to it.

**A browser with developer tools.** All current browsers include them. The book's instructions use Chrome or Firefox, but nothing depends on a particular browser.

Later chapters also use SQLite. You do not need to install it: the book uses a Go driver that includes SQLite as pure Go code, which `go` downloads like any other dependency.

**Or: a dev container.** If you would rather not install anything, the repository includes a [dev container](https://containers.dev/) in `.devcontainer/`: Go 1.27 with gopls, Delve and govulncheck, the `sqlite3` tool, and pandoc, with every exercise's dependencies downloaded and compiled in advance. With Docker installed, open the repository in Visual Studio Code and choose *Reopen in Container*, or open it in GitHub Codespaces, which needs only a browser. The exercise servers listen on port 8080 inside the container, and the editor forwards the port, so `http://localhost:8080` works in your own browser as usual.

## The exercises

Every exercise has a folder of starter code in the `exercises` directory, named after the exercise in the original course. The line *Template:* under each exercise heading names it: for Exercise 1.5 it is `exercises/part01/01_05_HelloPath`. All exercises belong to one Go module (`exercises/go.mod`), and each exercise is its own `main` package.

To work on an exercise, open a terminal in its folder. Run the program with

```
$ go run .
```

and run its tests with

```
$ go test
```

The tests of the unfinished starter code fail; when your solution is complete, they pass. Add `-v` to see each test by name. Every exercise has tests, but tests cannot see everything — how a page looks, for instance — so also try each program yourself in the browser.

Most exercises split the program into two files. `main.go` starts the server and usually needs no changes; your work goes into the other file (`routes.go`, `server.go` and so on), as the exercise says. The tests call your code directly, without starting a real server, so you can run them while the program itself is also running.

## License

This book is licensed under the [Creative Commons Attribution-NonCommercial-ShareAlike 4.0 International License](https://creativecommons.org/licenses/by-nc-sa/4.0/). You may share and adapt it for non-commercial purposes, as long as you credit the original authors and this adaptation and release your version under the same license. It is based on *Web-palvelinohjelmointi Java* by Arto Hellas and Matti Luukkainen, University of Helsinki, also licensed under CC BY-NC-SA 4.0.
