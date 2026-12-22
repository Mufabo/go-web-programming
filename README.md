# Web Server Programming with Go

An introduction to web server programming with **Go 1.27** and its standard library. It is an adaptation of the University of Helsinki course [Web-palvelinohjelmointi Java](https://github.com/rage/wepa-20) (MOOC.fi): the same seven-part structure and the same exercises, translated from Finnish to English and from Java/Spring Boot to Go — `net/http`, `html/template`, `database/sql`, `net/http/httptest` and friends.

## Contents

| Chapter | File | Topics | Status |
|---|---|---|---|
| — | [Preface](chapters/00-preface.md) | Origins, prerequisites, setup, how the exercises work | Written |
| 1 | [The Web and Your First Go Server](chapters/01-the-web-and-your-first-server.md) | URIs, DNS, HTTP, HTML, raw TCP client and server, `net/http`, paths, request parameters | Written (11 exercises) |
| 2 | [Views, Forms and Databases](chapters/02-views-forms-and-databases.md) | `html/template`, forms, POST/Redirect/GET, `database/sql` with SQLite, path variables | Written (12 exercises) |
| 3 | [Working with Several Tables](chapters/03-working-with-several-tables.md) | Foreign keys and join tables, joins, transactions, the N+1 problem, ordering and pagination | Written (7 exercises + the example app `03_00_BankSystem`) |
| 4 | [Files, Structure, Testing and Deployment](chapters/04-files-structure-testing-deployment.md) | Media types, file uploads, CI, layers and services, configuration, unit/integration/system tests, containers and the cloud | Written (6 exercises) |
| 5 | [State, Sessions and Security](chapters/05-state-sessions-and-security.md) | Cookies, sessions, login and logout, bcrypt, middleware, roles, authorization in views and on the server | Written (8 exercises) |
| 6 | [Layouts, Validation and REST](chapters/06-layouts-validation-and-rest.md) | Template composition, CSS and Bootstrap, form binding and validation, JSON REST APIs | Written (7 exercises) |
| 7 | [The Browser, Security, Scaling and Concurrency](chapters/07-the-browser-security-scaling-and-concurrency.md) | JavaScript, the DOM and `fetch`, OWASP and CSRF, caching and profiling, goroutines, channels and server-sent events | Written (7 exercises) |

Each chapter is one Markdown file in [`chapters/`](chapters). Each exercise has a starter folder under [`exercises/`](exercises), named after the corresponding exercise of the original course (for example `exercises/part01/01_05_HelloPath` for `Osa01_05.HelloPath`); names that referred to Java technology were changed, such as `02_01_HelloTemplates` for `Osa02_01.HelloThymeleaf`. From Chapter 2 on, the exercises use the pure-Go SQLite driver [`modernc.org/sqlite`](https://pkg.go.dev/modernc.org/sqlite), which `go` downloads on the first build. Exercise 7.7 (`07_07_Hardening`) is new in this book and has no counterpart in the original course. The original Java templates are at [Mufabo/wepa-exercises](https://github.com/Mufabo/wepa-exercises).

## Working on the exercises

All exercises belong to one Go module, `exercises/go.mod`. Each exercise is a `main` package:

```
cd exercises/part01/01_04_HelloWorld
go run .        # start the application on http://localhost:8080
go test         # run the exercise's tests
```

The tests of an unfinished template fail; they pass once the exercise is solved. (In Exercises 4.5 and 4.6, writing the tests *is* the exercise: their test functions fail until you write them.)

To check that all templates are formatted, pass `go vet` and compile (including their tests), run:

```
bash scripts/check-exercises.sh
```

## Dev container

[`.devcontainer/`](.devcontainer) defines a ready-made environment: Go 1.27 with gopls, Delve and govulncheck, `sqlite3`, and pandoc. The image downloads the exercise module's dependencies and compiles every exercise once, so `go test` and `go run .` work at once, even offline. Open the repository in VS Code with the Dev Containers extension and choose *Reopen in Container*, or start a GitHub Codespace. Port 8080 (the exercise servers) and 6060 (pprof, Chapter 7) are forwarded.

The image can also be used without an editor:

```
docker build -f .devcontainer/Dockerfile -t go-web-dev .
docker run --rm -it -p 8080:8080 -v "$PWD":/workspaces/go-web-programming -w /workspaces/go-web-programming go-web-dev
```

An exercise server inside the container must then listen on all interfaces, which `:8080` already does.

Delve can start a program or a test (`dlv debug`, `dlv test`, or the editor's debugger) without further setup. Attaching to a process that is already running needs the `SYS_PTRACE` capability and root: the dev container adds the capability, so `sudo dlv attach <pid>` works there. With plain `docker run`, add `--cap-add=SYS_PTRACE`.

## Building the book

The book is built into an EPUB with [pandoc](https://pandoc.org/):

```
bash scripts/build-epub.sh      # writes dist/go-web-programming.epub
```

The GitHub Actions workflow [`.github/workflows/epub-release.yml`](.github/workflows/epub-release.yml) checks the exercise templates and builds the EPUB on every push to `main`, every `v*` tag and every pull request (pushes to other branches do not start it):

- every push to `main` updates the rolling **`latest`** pre-release with a fresh EPUB;
- pushing a tag such as `v1.0.0` (or running the workflow by hand with a version) creates a **versioned release** with the EPUB attached;
- the EPUB of every run is also available as a workflow artifact.

## License

[CC BY-NC-SA 4.0](LICENSE), for the text of the book and for the exercise templates and example code alike. Adapted from *Web-palvelinohjelmointi Java* by Arto Hellas and Matti Luukkainen, Agile Education Research Group, University of Helsinki, licensed under CC BY-NC-SA 4.0.
