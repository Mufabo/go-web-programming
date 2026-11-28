# The Browser, Security, Scaling and Concurrency

After this chapter you know the basics of JavaScript and how a script on a page uses the DOM to change what the user sees. You can write a page that fetches JSON from your Go server and sends JSON back, and you know why `textContent` is safer than `innerHTML`. You know the most common security risks of web applications and the tools that Go gives you against them. You know what scaling means, how caches and background work help an application serve more users, and where caching goes wrong. Finally, you can start work in goroutines, pass values between them in channels, and push events from the server to the browser as they happen.

The chapter is designed as about one week of work. It covers more topics than the earlier chapters, and covers each of them more lightly: every section is a starting point for a field that has books of its own.

## 7.1 Browser Software and JavaScript

> **Learning objectives**
>
> - You know what JavaScript is and where it runs.
> - You can change a page with JavaScript by reading and writing the DOM.
> - You can fetch JSON from a server and send JSON to it with `fetch`.
> - You know why data from the server is written into the page with `textContent`.

Until now every change on the page has meant a new request and a whole new page from the server. The user submits a form, the server redirects, the browser loads the next page. That is a sturdy way to build applications — it works without any code in the browser, the back button behaves, and every state has an address — and many applications need nothing more.

Some things, however, are awkward that way. A calculator should not reload the page every time a button is pressed. A list that updates while you look at it, a map that you drag, or a form that checks the username while you type all need code that runs *in the browser*. That code is written in [JavaScript](https://developer.mozilla.org/en-US/docs/Web/JavaScript), the only programming language that every browser runs. (Browsers also run [WebAssembly](https://webassembly.org/), and Go can be compiled to it with `GOOS=js GOARCH=wasm`, but WebAssembly modules still reach the page through JavaScript.)

JavaScript has little to do with Java apart from the name and some syntax borrowed from C. It is dynamically typed: variables have no types, values do. For our purposes a few constructs go a long way:

```javascript
// const declares a name that is not reassigned, let one that is.
const greeting = "Hello";
let count = 0;
count = count + 1;

// Functions can be declared with the function keyword...
function double(x) {
    return x * 2;
}

// ...or written as arrow functions, which are handy as arguments.
const triple = (x) => x * 3;

// Objects are written as in JSON, and arrays too.
const book = { title: "Learning Go", pages: 494 };
const numbers = [1, 2, 3];
console.log(book.title, numbers.map(double)); // Learning Go [2, 4, 6]

// Equality is ===. The older == converts types first ("1" == 1 is true),
// which is rarely what you want.
if (count === 1) {
    console.log(`${greeting}, the count is ${count}`);
}
```

The `console.log` output appears in the browser's developer tools (F12 in most browsers), in the *Console* tab. The console is also a place where you can type JavaScript and see the result at once — the quickest way to try things out. MDN's [JavaScript guide](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide) is a good next step when you want to learn the language properly.

### Scripts on a page

A script is added to a page with the `script` element. It can contain the code itself, but usually it refers to a file:

```html
<head>
    <meta charset="UTF-8">
    <title>Calculator</title>
    <script src="/static/calculator.js" defer></script>
</head>
```

The `defer` attribute tells the browser to run the script only after it has read the whole page. Without it, a script in the head runs before the body exists, and cannot find the elements it wants to use. (Older pages put their scripts at the end of the body for the same reason.)

The script is a static file, served just like the stylesheet in Chapter 6:

```go
//go:embed static
var staticFiles embed.FS

mux.Handle("GET /static/", http.FileServerFS(staticFiles))
```

`http.FileServerFS` chooses the `Content-Type` from the file extension, and sends `.js` files as `text/javascript`. The type matters: browsers refuse to run a module script that has any other type, and with the header `X-Content-Type-Options: nosniff` of [Section 7.2](#security-headers) they refuse ordinary scripts too. Go takes part of its table of extensions from the operating system, so the exercise templates of this chapter pin the type in `static.go` with `mime.AddExtensionType(".js", "text/javascript; charset=utf-8")`; then the answer is the same on every machine.

### The DOM

When the browser reads a page, it builds a tree of objects from it: the *Document Object Model*, or [DOM](https://developer.mozilla.org/en-US/docs/Web/API/Document_Object_Model). Each element becomes a node in the tree, and JavaScript can read and change the nodes. Whatever a script changes in the DOM changes on the screen at once.

The script reaches the DOM through the global object `document`. The most useful method is `document.getElementById`, which finds the element with the given `id`:

```html
<p>
    <label>First number: <input type="number" id="first" value="0"></label>
    <label>Second number: <input type="number" id="second" value="0"></label>
</p>
<p>
    <button type="button" id="plus">+</button>
</p>
<p>Result: <output id="result"></output></p>
```

```javascript
function readNumber(id) {
    return Number(document.getElementById(id).value);
}

function plus() {
    const sum = readNumber("first") + readNumber("second");
    document.getElementById("result").textContent = sum;
}

document.getElementById("plus").addEventListener("click", plus);
```

The value of an input field is always a string, so `readNumber` converts it with `Number`. Without the conversion, `+` would join the strings: `"1" + "2"` is `"12"` in JavaScript.

The last line is the important one. `addEventListener` registers a function as the *handler* of an event — here, a click on the button. The browser calls the function every time the event happens, much as a Go server calls a handler every time a request arrives. There are events for nearly everything: `input` when the value of a field changes, `submit` when a form is sent, `keydown`, `load`, and many more.

Older code often sets handlers in the HTML itself, as in `<button onclick="plus()">`. That works, but it mixes the code into the markup, and a [Content Security Policy](#security-headers) that forbids inline scripts — a good idea, as we will see — also forbids such attributes. We register handlers in the script.

### Exercise 7.1: Calculator

*Template: `exercises/part07/07_01_Calculator`*

The template contains a calculator page with two number fields and the buttons `+` and `*`, and the script `static/calculator.js` that makes them work. The Go side is ready.

Add the buttons `-` and `/` to the page in `templates/calculator.html`, with the ids `minus` and `divide`. In the script, write the functions `minus` and `divide` that show the difference and the quotient of the numbers, and register them as the click handlers of the new buttons with `addEventListener`, the way `plus` and `times` are registered.

Go tests cannot run JavaScript. The tests of this exercise check that the server sends the script with the right content type, and then read the page and the script as text: the page must have the two buttons with their ids and labels, and the script must define `minus` and `divide` with a body that is not empty, subtract and divide somewhere, find the buttons by their ids, and pass each function to `addEventListener` for the `click` event. Quote style, spacing and the choice between `function` and an arrow function do not matter. Such a check cannot tell whether the result is *right*, so open the page with `go run .` and try the buttons, too — the browser's console shows any errors in your script.

### Creating elements, and why textContent

A script can also add elements to the page. `document.createElement` creates an element that is not yet anywhere; `append` adds it as the last child of another element:

```javascript
const item = document.createElement("li");
item.textContent = "Learn JavaScript";
document.getElementById("tasks").append(item);
```

Elements also have the property `innerHTML`, which sets the content from a string of HTML. It is tempting — `list.innerHTML += "<li>" + name + "</li>"` is short — but it parses whatever is in the string as HTML. If `name` came from a user, and that user wrote `<img src=x onerror="...">`, the browser now runs their script on everyone's page. This is the same cross-site scripting attack that `html/template` protects us from on the server, and in the browser nothing protects us automatically.

`textContent` never parses anything: the string becomes text, whatever it contains. **Write data into the page with `textContent`,** and create elements with `createElement`. Keep `innerHTML` for markup written by yourself, if anywhere.

### Fetching data from the server

The `fetch` function makes an HTTP request from a script, and is the way a page talks to the JSON APIs of Chapter 6. A request takes time, and the browser does not stop to wait for it: `fetch` returns a *promise*, a value that will be ready later. Inside a function marked `async`, the keyword `await` waits for a promise without blocking the page:

```javascript
async function showRandomBook() {
    const response = await fetch("/books/random");
    if (!response.ok) {
        return;
    }
    const book = await response.json();
    document.getElementById("title").textContent = book.title;
}
```

`response.ok` is true when the status is in the 200s; like Go's HTTP client, `fetch` fails only when no response arrives at all, and leaves status codes to us. `response.json()` reads the body and parses it as JSON into a JavaScript object, whose fields are named as in the JSON — that is, by the `json` tags of the Go struct that produced it.

The `await` in JavaScript feels like the blocking calls of Go, but works differently. A Go handler that calls `client.Do` blocks its own goroutine while other goroutines go on. JavaScript in a page has a single thread; `await` suspends the function, returns control to the browser, and resumes the function when the response arrives. Between those moments the page keeps responding to the user.

Sending data works with a second argument that describes the request:

```javascript
const response = await fetch("/tasks", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ name: "Write tests" }),
});
const task = await response.json();
```

`JSON.stringify` turns an object into a JSON string, the reverse of `response.json()`. On the server, nothing changes: the handler reads the JSON body exactly as when the request came from `curl` or a test.

A form can be sent the same way. Listen for its `submit` event, stop the browser from sending the form and loading a new page with `event.preventDefault()`, and send the data with `fetch` instead:

```javascript
document.getElementById("task-form").addEventListener("submit", async (event) => {
    event.preventDefault();
    // read the fields, call fetch, update the page
});
```

### Exercise 7.2: Books

*Template: `exercises/part07/07_02_Books`*

The application keeps a list of books in memory and shows a form for adding new ones. The page has a table for one book, with the cells `title`, `author` and `pages`, and a button with the id `random`.

**Part 1: the server.** Add the route `GET /books/random` to `routes.go`. It returns a randomly chosen book as JSON, such as `{"title": "Learning Go", "author": "Jon Bodner", "pages": 494}`, with the `Content-Type` `application/json`. If there are no books, it answers `404 Not Found`. The function `rand.IntN` of the package `math/rand/v2` gives a random index.

**Part 2: the browser.** In `static/books.js`, write a function that fetches a book from `/books/random` and shows its title, author and pages in the table cells by setting their `textContent`. Register the function as the click handler of the `random` button. Do not use `innerHTML`: the titles come from users.

The tests check the server for real, and the script by its content, as in Exercise 7.1: it must call `fetch` with `/books/random`, read the JSON of the response, refer to the button and the three cells by their ids, assign to `textContent`, and stay away from `innerHTML`.

### Exercise 7.3: Tasks

*Template: `exercises/part07/07_03_Tasks`*

This time the Go code is ready. It offers a small JSON API: `GET /tasks` returns the tasks as an array of objects such as `{"id": 1, "name": "Learn JavaScript"}`, and `POST /tasks` with a body such as `{"name": "Write tests"}` creates a task and answers `201 Created` with it. The page has an empty list `<ul id="tasks">` and a form with the id `task-form` that has a text field with the id `task-name`.

Write `static/tasks.js`:

1. When the script runs, it fetches the tasks with `fetch("/tasks")` and adds a list item for each into the list. Create the items with `document.createElement("li")` and set their `textContent`.
2. When the form is submitted, the script stops the normal submission with `preventDefault()`, sends the new task to `/tasks` with `method: "POST"`, the header `"Content-Type": "application/json"` and a body made with `JSON.stringify`, and adds the task from the response to the list. The page should not reload.

The tests make sure the API still works and read the script as text. They look for the things listed above — in any quote style and spacing — and for the ids `tasks`, `task-form` and `task-name`, the `value` of the text field, and a call such as `append` that puts the new item into the list.

Try the page in the browser, and look at the *Network* tab of the developer tools while you add tasks: you can see each request and the JSON that travels in it.

### Passing data from Go to a script

Sometimes a script needs a value that the server knows when it renders the page — the coordinates of a location to show on a map, say. One way is to fetch it with a separate request. Another is to write it into the page. `html/template` makes the second way safe, because it knows the *context* of each value: inside a `<script>` element, values are written as JavaScript values.

```html
<script>
    const lat = {{.Latitude}};
    const name = {{.Name}};
</script>
```

If `Latitude` is the float `60.2` and `Name` is the string `Kumpula`, the page gets `const lat = 60.2;` and `const name = "Kumpula";` — the template adds the quotes itself. A name such as `</script><script>alert(1)</script>` is escaped so that it stays a harmless string. Structs, slices and maps are written as JSON. Do not add quotes around the action yourself, and never build JavaScript by concatenating strings in Go.

A third way is a `data-` attribute on an element, such as `<div id="map" data-lat="{{.Latitude}}">`, which a script reads with `element.dataset.lat`. Attributes keep the data in the markup and need no inline script at all.

### Requests from other origins

The scripts above fetch from the same server that sent the page. A script on another site cannot read our responses: the browser's [same-origin policy](https://developer.mozilla.org/en-US/docs/Web/Security/Same-origin_policy) lets a script read responses only from its own *origin* — the combination of scheme, host and port, such as `https://example.com:443`. Without the rule, any page you visit could fetch your webmail with your cookies and read it.

When an API *should* be usable from other sites, the server opts in with [Cross-Origin Resource Sharing](https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/CORS) (CORS) headers. The response header `Access-Control-Allow-Origin` names the origin that may read the response: one origin, or `*` for any. A server that allows several origins compares the request's `Origin` header with its list and echoes the one that matches — and because the response then depends on that header, it also says `Vary: Origin`, so that a cache does not hand a response made for one origin to another. For requests other than simple GETs and form posts — a POST with a JSON body, for example — the browser first sends a *preflight* request with the method `OPTIONS`, asking whether the real request is allowed. The preflight names the method it asks about in the header `Access-Control-Request-Method`, which sets it apart from an ordinary `OPTIONS` request. A small middleware answers both:

```go
func allowOrigin(origin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The response depends on the Origin header whether it matches or
		// not, and caches must know that.
		w.Header().Add("Vary", "Origin")
		if r.Header.Get("Origin") == origin {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
```

Allow specific origins rather than `*`, and remember that CORS only controls what *browsers* let scripts read. It is not access control: `curl` ignores it completely, so the API must still check who is asking.

> **Frameworks in the browser.** Writing the DOM by hand, as we did, is fine for small things. Larger browser applications are usually built with a library such as [React](https://react.dev/), [Vue](https://vuejs.org/) or [Svelte](https://svelte.dev/), in which you describe what the page should look like for the current data, and the library updates the DOM. The University of Helsinki's [Full Stack Open](https://fullstackopen.com/en/) course teaches that world in depth. At the other end, libraries such as [htmx](https://htmx.org/) let the server keep rendering HTML with `html/template`, and swap parts of the page from attributes in the markup — an approach that suits Go servers well.

## 7.2 Security of Web Applications

> **Learning objectives**
>
> - You know the most common security risks of web applications.
> - You know how HTTPS protects traffic, and how a Go server gets a certificate.
> - You can protect an application against cross-site request forgery, and set security headers.
> - You can check your dependencies for known vulnerabilities.

Security has come up in every chapter so far: placeholders against SQL injection in Chapter 2, escaping in `html/template` against cross-site scripting, bcrypt and sessions in Chapter 5, authorization on the server, validation that the browser cannot replace. This section collects the topic and adds what is missing.

### HTTPS

Plain HTTP travels as readable text. Anyone on the path between the browser and the server — the café's Wi-Fi, an internet provider, a compromised router — can read the passwords and session cookies, and can change the pages on the way. [HTTPS](https://developer.mozilla.org/en-US/docs/Glossary/HTTPS) is HTTP inside a [TLS](https://en.wikipedia.org/wiki/Transport_Layer_Security) connection. TLS encrypts the traffic, protects it from changes, and lets the browser check that it talks to the right server: the server presents a *certificate*, signed by a certificate authority that the browser trusts, which states the domain names the server may use.

Today there is no reason to serve anything over plain HTTP. Certificates are free from [Let's Encrypt](https://letsencrypt.org/), which issues them automatically with the ACME protocol. In practice the certificate is often handled before your program: a cloud platform, a load balancer or a reverse proxy such as [Caddy](https://caddyserver.com/) ends the TLS connection and passes plain HTTP to the Go server inside the private network. When the Go server faces the internet itself, it can serve TLS directly:

```go
log.Fatal(http.ListenAndServeTLS(":443", "cert.pem", "key.pem", handler))
```

and the package [`golang.org/x/crypto/acme/autocert`](https://pkg.go.dev/golang.org/x/crypto/acme/autocert) can even fetch and renew certificates from Let's Encrypt by itself. Go's TLS defaults are good: TLS 1.2 and 1.3, modern cipher suites, and since Go 1.24 a post-quantum key exchange, without any configuration.

Once the site is on HTTPS, two more steps finish the job. Redirect plain HTTP requests to HTTPS, and send the header `Strict-Transport-Security: max-age=31536000` ([HSTS](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Strict-Transport-Security)), which tells the browser to use only HTTPS for the site for a year, even when the user types `http://`. Mark session cookies `Secure` too, so that they are never sent over plain HTTP. Chapter 5 explained the attribute, and its session manager has a `secure` field for it: the field is off by default, because the exercises run on plain `http://localhost`, and must be turned on once the site is on HTTPS.

### The OWASP Top 10

The [Open Worldwide Application Security Project](https://owasp.org/) (OWASP) is a non-profit community that collects knowledge about the security of software. Its best-known publication is the [OWASP Top 10](https://owasp.org/www-project-top-ten/), a list of the most critical security risks of web applications, updated every few years from data about real applications. The categories of the 2025 edition are a good map of the field:

1. **Broken access control** — users can do or see what they should not: another user's account page by changing the id in the address, an admin action without the admin role. Chapter 5's rule applies: check authorization on the server, for every request, not by hiding links.
2. **Security misconfiguration** — default passwords, debug pages in production, detailed error messages to users, missing security headers.
3. **Software supply chain failures** — the holes come with code written by others: libraries with known vulnerabilities, dependencies from unknown sources, a compromised build tool. See [govulncheck](#known-vulnerabilities) below.
4. **Cryptographic failures** — sensitive data unencrypted in traffic or storage, weak algorithms, passwords hashed with a fast hash. Use HTTPS, and bcrypt or argon2 for passwords.
5. **Injection** — data is interpreted as code: SQL injection, command injection, and cross-site scripting. Use placeholders, `html/template` and `textContent`; never build queries, commands or markup by concatenating strings.
6. **Insecure design** — the flaw is in the plan, not the code: a password reset that asks for information anyone can find, a shop that trusts the price sent by the browser. Think about misuse while designing.
7. **Authentication failures** — weak passwords allowed, no limit on login attempts, session ids that survive logout or login.
8. **Software or data integrity failures** — trusting code or data without checking it: auto-updates without signatures, deserializing untrusted data into objects.
9. **Security logging and alerting failures** — attacks go unnoticed because nothing is logged, or nobody is told when the logs show trouble.
10. **Mishandling of exceptional conditions** — the program does the wrong thing when something fails: an error that is ignored, a check that lets the request through when it cannot be made, an error message that reveals the insides of the system. In Go terms: handle every `err`, and fail closed.

The list changes from edition to edition. The 2021 edition, for example, had *server-side request forgery* as a category of its own: the server fetches a URL given by the user, and the user points it at the internal network, such as a cloud provider's metadata service. A risk does not go away when its name leaves the list, so check the OWASP site for the current edition, and look at the older ones too. Besides the list, OWASP publishes [cheat sheets](https://cheatsheetseries.owasp.org/) with concrete advice on each topic, and they are worth reading before you build a login, a file upload or a password reset.

### Cross-site request forgery

One attack deserves a closer look, because the browser makes it easy. Suppose a user is logged in to our bank application, and visits a malicious site in another tab. That site contains a form that posts to our application, and a script submits it:

```html
<form action="https://bank.example.com/transfer" method="post">
    <input type="hidden" name="to" value="attacker">
    <input type="hidden" name="amount" value="1000">
</form>
<script>document.forms[0].submit();</script>
```

The browser sends the request with the user's session cookie, and to our server it looks like the user's own transfer. This is *cross-site request forgery* (CSRF): the attacker cannot read our responses, but can make the user's browser send requests that change things.

There are three layers of defense, and modern Go makes all of them easy:

- **SameSite cookies.** The session cookie of Chapter 5 is `SameSite=Lax`, which means the browser does not send it with POST requests that come from other sites. Most CSRF stops there. It is not a complete defense alone: older browsers ignore the attribute, and a "site" includes all subdomains, so a hostile `evil.example.com` counts as the same site as `bank.example.com`.
- **Checking where the request comes from.** Browsers tell the server where a request came from in the headers `Sec-Fetch-Site` (`same-origin`, `same-site`, `cross-site` or `none`) and `Origin`. Since Go 1.25 the standard library does the checking for us: [`http.CrossOriginProtection`](https://pkg.go.dev/net/http#CrossOriginProtection) rejects cross-origin requests that are not safe methods (GET, HEAD and OPTIONS pass), answering `403 Forbidden`.
- **Not changing state with GET.** All of the above lets GET requests through, because GET should not change anything — one more reason for the rule of Chapter 2.

Using `CrossOriginProtection` takes two lines:

```go
protection := http.NewCrossOriginProtection()
// protection.AddTrustedOrigin("https://partner.example.com") if needed
log.Fatal(http.ListenAndServe(":8080", protection.Handler(app.routes())))
```

Many frameworks, and older Go code, use *CSRF tokens* instead: a random value stored in the session and added to every form as a hidden field, which the server compares on every POST. Tokens still work, but the header-based check protects every handler at once, needs no changes to templates, and covers JSON APIs called with `fetch` as well.

### Security headers

Browsers have defenses of their own that the server switches on with response headers. A middleware sets them on every response:

```go
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Strict-Transport-Security", "max-age=31536000")
		next.ServeHTTP(w, r)
	})
}
```

The most powerful of these is the [Content Security Policy](https://developer.mozilla.org/en-US/docs/Web/HTTP/Guides/CSP) (CSP), which lists where the page may load scripts, styles, images and other resources from. `default-src 'self'` allows only our own origin. Above all, it forbids inline scripts and `onclick` attributes, so that even if an attacker manages to inject markup, the browser refuses to run their script. A CSP is easiest to adopt from the start; a page full of inline scripts and CDN links needs a longer policy, such as `script-src 'self' https://cdn.jsdelivr.net`. Some pages of this chapter's exercises are such pages: the location page of Exercise 7.4 and the message page of Exercise 7.6 have inline scripts, to keep each example in one file, and the map loads Leaflet from a CDN and its tiles from OpenStreetMap. Under the policy above the browser would run none of that. To put those pages behind it, move the scripts into files under `/static/`, pass the values from Go in `data-` attributes instead of an inline script, and list the other origins the page needs in the policy. `frame-ancestors 'none'` forbids other sites from showing our pages in a frame, which stops *clickjacking*, where a hostile site lays an invisible frame of our page under its own buttons.

`X-Content-Type-Options: nosniff` stops the browser from guessing content types — an uploaded "image" is not run as a script. `Referrer-Policy` limits how much of our addresses is sent to other sites when the user follows a link. Sites such as [securityheaders.com](https://securityheaders.com/) and the browser's developer tools show which headers a site sends.

### Known vulnerabilities

Our programs consist mostly of code written by others: the standard library, the SQLite driver, `x/crypto`. When a vulnerability is found in one of them, it is published in a vulnerability database. The Go team maintains one for Go modules, and the tool [govulncheck](https://go.dev/doc/security/vuln/) checks a program against it:

```bash
go run golang.org/x/vuln/cmd/govulncheck@latest ./...
```

Unlike many such tools, govulncheck looks at which functions the program actually calls, and reports a vulnerability only if the vulnerable code is reachable. It is easy to add to the CI pipeline of Chapter 4, so that every push is checked. Keep the Go version up to date too: security fixes to the standard library come in minor releases, such as 1.27.1.

### More defenses

A few more habits complete the picture:

- **Limit the rate of requests** to login and other sensitive endpoints, so that passwords cannot be guessed by the million. The package [`golang.org/x/time/rate`](https://pkg.go.dev/golang.org/x/time/rate) has a token bucket limiter for this.
- **Limit the size of requests** with `http.MaxBytesReader`, as in Chapter 4, and set the timeouts of the `http.Server` (`ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout`), so that slow clients cannot tie up the server.
- **Do not show internal errors to users.** Our `serverError` logs the error and answers with a generic message; a stack trace or an SQL error in the response helps attackers.
- **Keep secrets out of the code.** Read passwords and keys from the environment, as in Chapter 4, and never commit them.
- **Log security events** — logins, failed logins, permission errors — with `log/slog`, and look at the logs.

> **Learning more.** The University of Helsinki's [Cyber Security Base](https://cybersecuritybase.mooc.fi/) is a free online course series on the security of web applications. Its project asks you to write an application with deliberate holes from the OWASP list, and then to fix them — a good way to learn to see the holes in your own code.

## 7.3 Scaling Web Applications

> **Learning objectives**
>
> - You know what scaling means, and the difference between vertical and horizontal scaling.
> - You know how to find out where an application spends its time.
> - You can cache data on the server, and know when the cache must be emptied.
> - You know what HTTP caching, load balancing and background processing are.

An application *scales* when it can serve more users by getting more resources. Most of our applications serve one user — their developer — and spend nearly all their time waiting. A popular service may get thousands of requests per second, and every slow query and every unnecessary request is multiplied by that.

The first rule of scaling is to measure before changing anything. Programmers are notoriously bad at guessing where their programs spend time, and an optimization in the wrong place makes the code harder to read for nothing.

### Profiling

Go has a profiler built in. Importing the package `net/http/pprof` registers handlers on the default mux that let the `go tool pprof` command collect profiles from a running server. Serve them on a separate port that only you can reach — never on the public address:

```go
import _ "net/http/pprof"

func main() {
	go func() {
		// The profiling handlers, on localhost only.
		log.Println(http.ListenAndServe("localhost:6060", nil))
	}()
	// ... the application on :8080 with its own mux, as before
}
```

While the server is under load, this command samples for 30 seconds where the CPU time goes, and then shows the result in the browser, including a *flame graph*:

```bash
go tool pprof -http=:8081 "http://localhost:6060/debug/pprof/profile?seconds=30"
```

The quotes keep the shell from treating the `?` as a wildcard. Without `-http`, pprof opens a command prompt instead (try `top` and `web`). Either way it saves the profile in a file and prints its name, and `go tool pprof -http=:8081` followed by that file name opens it again later. Other profiles show memory allocations (`heap`), blocked goroutines (`block`) and lock contention (`mutex`). The last two stay empty until the program switches them on with `runtime.SetBlockProfileRate` and `runtime.SetMutexProfileFraction`. Load can be generated with a tool such as [hey](https://github.com/rakyll/hey) or [k6](https://k6.io/), and benchmarks written with `testing.B` measure single functions.

In web applications the answer is usually the database: a query without an index, or the N+1 problem of Chapter 3. `EXPLAIN QUERY PLAN` in SQLite (and `EXPLAIN` in other databases) shows whether a query uses an index, and an index on the columns used in `WHERE` and `JOIN` can turn a scan of a million rows into a few lookups.

### Vertical and horizontal scaling

When one server is not enough, there are two directions. *Vertical* scaling means a bigger server: more cores, more memory, faster disks. It needs no changes to the application, and a single modern server goes surprisingly far — a Go server that does its work in a few milliseconds can serve thousands of requests per second. But it has a ceiling, and a single server is a single point of failure.

*Horizontal* scaling means more servers running the same application. A *load balancer* in front of them receives every request and passes it to one of the servers, for example in turn (round robin) or to the least busy one. Servers can be added when load grows and removed when it falls; cloud platforms do this automatically. If one server breaks, the others go on.

Horizontal scaling has one big requirement: **the servers must not keep state that the others need.** Consider the sessions of Chapter 5, kept in a map in the memory of the process. With two servers, the user logs in on server A, and the next request goes to server B, which has never heard of the session. There are two ways out:

- *Sticky sessions*: the load balancer sends all requests of a user to the same server. Simple, but load spreads unevenly, and the sessions of a server are lost when it stops.
- *Shared state*: the sessions are kept where every server can reach them — in the database, or in a fast key-value store such as [Redis](https://redis.io/) or [Valkey](https://valkey.io/). The application servers become *stateless*, and any of them can serve any request. This is the usual choice.

The same goes for uploaded files (into object storage, not the local disk), caches, and in-memory counters. SQLite, our database, is a file on one machine; horizontally scaled applications use a database server such as PostgreSQL that all application servers connect to. Generating ids in the application is also easier with values that do not need a central counter, such as [UUIDs](https://www.rfc-editor.org/rfc/rfc9562) — version 7 UUIDs begin with a timestamp, so they sort by time and keep database indexes compact.

### Caching on the server

The fastest query is the one that is not made. A *cache* keeps the result of a slow operation, so that the next request with the same input can use it. Data that is read much more often than it changes — a product catalog, the list of locations of a weather service — is a good candidate.

A simple cache is a map guarded by a mutex, in a service between the handlers and the repository:

```go
type productService struct {
	products *productRepository

	mu    sync.Mutex
	cache map[int64]Product
}

func (s *productService) Get(id int64) (Product, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if p, ok := s.cache[id]; ok {
		return p, nil // a cache hit: no query at all
	}
	p, err := s.products.FindByID(id)
	if err != nil {
		return p, err
	}
	s.cache[id] = p
	return p, nil
}
```

The mutex matters: every request runs in a goroutine of its own, and Go maps must not be used by several goroutines at once. (Run the tests with `go test -race` to catch such mistakes; the race detector reports unsynchronized access.) Holding the lock during the query is the simplest correct choice. A busier service would release the lock while querying and accept that two requests sometimes fetch the same row, or use [`golang.org/x/sync/singleflight`](https://pkg.go.dev/golang.org/x/sync/singleflight), which merges concurrent fetches of the same key into one.

The hard part of caching is not storing values but knowing when they are no longer true. Phil Karlton's joke that cache invalidation is one of the two hard things in computer science is quoted so often because it keeps being right. There are a few strategies:

- **Empty the cache when the data changes.** When the application itself changes the data, it can remove the affected entries — or simply everything, which is crude but hard to get wrong.
- **Let entries expire.** Store a time with each entry and ignore entries older than, say, a minute. Users may see data that is a minute old, which is fine for a weather report and wrong for a bank balance.
- **Empty the cache on demand.** When other systems change the database behind the application's back, the application cannot know. An administrative endpoint that empties the cache is a blunt but common tool. It changes the state of the server, so it is a POST — and in a real application only administrators may call it.

A cache in the memory of the process also has the horizontal scaling problem: each server has its own cache, and emptying one leaves the others stale. Shared caches such as Redis solve that, at the price of a network round trip. And a cache that is never emptied grows without bound; real caches limit their size and evict the least recently used entries.

### Exercise 7.4: Weather Service

*Template: `exercises/part07/07_04_WeatherService`*

A weather institute has an application that lists observation locations and shows each on a map. The locations are read from the database on every request, and the database is slow. Add a cache to the application.

The handlers use a `locationService` in `locations.go`, which passes every call on to the repository. Change the service so that:

- `List` returns the list of all locations from the cache if it is there, and otherwise reads it from the database and stores it in the cache.
- `Get` does the same for single locations, keeping each location in the cache by its id. A location that does not exist is not cached.
- `Add` stores the new location and empties the cache, so that the list includes the new location.
- `Flush` empties the whole cache.

Then register the route `POST /flushcaches`, which empties the cache and redirects to `/locations` with `303 See Other`. The institute's other systems write locations straight into the database, and the administrators press the *Empty the cache* button on the list page after they do; the button is a small form that is already in `templates/locations.html`. (The original course used `GET /flushcaches`. Emptying a cache changes the state of the server, which a GET must not do: a link checker, a browser that preloads links or an image tag on another site could then empty the cache, and `http.CrossOriginProtection` lets every GET through.)

Remember the mutex: several requests can use the service at the same time.

The tests write into the database directly, past the application, and check that the pages show the cached data until the cache is emptied. The location page also shows how `html/template` writes values into a script: look at `templates/location.html`, and at the page source in the browser. The map comes from the [Leaflet](https://leafletjs.com/) library and the tiles from OpenStreetMap, so it needs an internet connection.

### Caching in HTTP

Browsers and proxies cache too, and HTTP has headers that tell them what they may keep. The most important is [`Cache-Control`](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Cache-Control):

- `Cache-Control: max-age=3600` — the response may be reused for an hour without asking the server.
- `Cache-Control: no-cache` — the response may be stored, but the browser must check with the server before reusing it.
- `Cache-Control: no-store` — do not store the response at all; for pages with personal or sensitive data.
- `private` and `public` say whether shared caches, such as a CDN, may keep the response, or only the user's own browser.

Checking with the server is cheap when the response has a *validator*. The server sends an `ETag` header, a short identifier of the content — a hash, or a version number. When the browser asks again, it sends the value back in `If-None-Match`, and if the content has not changed, the server answers `304 Not Modified` with no body. `http.ServeContent` does the comparing: when the handler has set an `ETag` header, it reads `If-None-Match` and answers `304` if the two match.

```go
func (app *application) report(w http.ResponseWriter, r *http.Request) {
	data, version := app.currentReport()
	w.Header().Set("ETag", `"`+version+`"`)
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeContent(w, r, "report.json", time.Time{}, bytes.NewReader(data))
}
```

Neither `ServeContent` nor the file servers invent an `ETag` themselves. What they can do without help is the older validator, the modification time: given one, they send `Last-Modified` and answer `304` to a matching `If-Modified-Since`. `http.FileServer` over a directory on disk gets the time from the file system. Files in an `embed.FS` have no modification time, so the `http.FileServerFS(staticFiles)` of our applications sends no validator at all, and the browser gets the whole file every time it asks. For embedded files, set `Cache-Control` yourself, in a middleware around the file server.

A common pattern for static files is to put a hash of the content in the file name, such as `app.3f9a2c.js`, and serve them with `Cache-Control: max-age=31536000, immutable`: the browser keeps them for a year, and a new version gets a new name. *Content delivery networks* (CDNs) take this further and keep copies of static files in data centers around the world, near the users.

### Background work and queues

Some work takes longer than a user wants to wait: sending email, resizing uploaded images, generating a report, calling a slow external service. The request handler should not do such work while the user stares at a spinning icon. Instead, it records that the work needs doing, answers at once, and the work is done in the background. The user sees the result later, by reloading the page, by a notification, or by an event pushed to the browser as in Section 7.4.

In Go, the simplest background worker is a goroutine, started with the keyword `go`. A function call with `go` in front of it runs concurrently with the rest of the program, and the caller continues at once:

```go
func (app *application) upload(w http.ResponseWriter, r *http.Request) {
	id := app.saveOriginal(r) // fast
	go app.makeThumbnails(id) // slow: in the background
	http.Redirect(w, r, "/images/"+id, http.StatusSeeOther)
}
```

Goroutines are cheap — a few kilobytes each — and a program can run hundreds of thousands of them. The `net/http` server itself starts one for every connection, which is why our handlers have been running concurrently all along. Three things need care with background goroutines:

- **Do not use the request after the handler returns.** The `http.ResponseWriter` and the request body are finished when the handler returns, and the request's context, `r.Context()`, is cancelled. A background job that needs a context should use its own, or `context.WithoutCancel(r.Context())`, which keeps the request's values but not its cancellation.
- **Guard shared data.** The goroutine and the handlers run at the same time, so data they share needs a mutex.
- **Know when the work is done.** A server that stops should first let the background work finish, and tests need to wait for it. A [`sync.WaitGroup`](https://pkg.go.dev/sync#WaitGroup) counts running goroutines: its method `Go` (since Go 1.25) starts a function in a goroutine and counts it, and `Wait` blocks until every counted goroutine has returned. One rule comes with it: while the group is empty, a call to `Go` must not run at the same time as `Wait`. During shutdown that means first stopping new requests with `server.Shutdown`, so that no handler can start more background work, and only then calling `Wait`.

```go
var background sync.WaitGroup

background.Go(func() { app.makeThumbnails(id) })
// ...
background.Wait() // for example during shutdown, after server.Shutdown has returned
```

Starting a goroutine per job is fine as long as jobs are few. When they may be many, a fixed number of *worker* goroutines that take jobs from a channel keeps the load under control. And when the work must survive a restart of the server, or be shared by several servers, jobs are stored outside the process: in a database table that workers poll, or in a *message queue* such as RabbitMQ, NATS or a cloud provider's queue service, from which separate worker programs take them. Queues also smooth out peaks: a burst of uploads waits in the queue instead of overwhelming the servers.

### Exercise 7.5: Calculations

*Template: `exercises/part07/07_05_Calculations`*

The application adds up lists of numbers. The work is heavy — the application pretends so with a two-second sleep — and the user has to wait for it before the page changes. Make the calculations run in the background.

In `routes.go`, the handler `create` stores a new calculation with the status `PROCESSING`, calls `process`, and redirects to the page of the calculation. `process` does the slow work and stores the result with the status `DONE`, or `FAILED` if the input contains something other than whole numbers.

Change `create` so that `process` runs in a goroutine of its own, and the user is redirected at once. The page of a calculation shows `PROCESSING` and reloads itself every second until the result is ready. Count the goroutine in the `WaitGroup` named `background` of the application, so that `waitForBackgroundWork` — which the tests call — waits until every calculation is done. Several calculations may run at the same time.

Look at how `process` uses the mutex: it does not hold the lock during the slow work, only while reading and writing the shared data.

### Service-oriented architecture

As an application grows, so does the team, and at some point a single program and a single database become a bottleneck for people as much as for computers. *Service-oriented architecture* splits the system into services, each responsible for one part of the domain — users, orders, payments, search — with its own data, communicating over APIs. A famous early example is Amazon, whose leadership is said to have required in the early 2000s that every team expose its data and functionality only through service interfaces, designed as if they might one day be offered to outside developers; Amazon Web Services grew out of that thinking.

The current form of the idea is *microservices*: many small services, each deployed on its own, often in containers as in Chapter 4. The benefits are real for large organizations — teams can deploy independently, services can be scaled separately, a failure in one part need not take down everything. So are the costs: every call between services is a network call that can fail or be slow, data is spread across databases with no transactions between them, and finding a bug may mean following a request through a dozen services. For a small team, a well-structured single application — a *modular monolith*, with clear packages and layers as in Chapter 4 — is usually the better start. Go is popular for both: it builds small, fast-starting binaries, and its standard library has the HTTP server and client that services need.

## 7.4 Concurrency and Streaming

> **Learning objectives**
>
> - You know what reactive programming means and why pure functions are easy to reason about.
> - You can pass values between goroutines with channels, and wait on several channels with `select`.
> - You know the ways a server can push data to the browser.
> - You can send server-sent events from a Go handler.

The original course of this book ends with a look at reactive programming with Spring WebFlux, a framework that lets a Java server handle many connections with few threads. Go's answer to the same problem is built into the language: goroutines and channels. We look at the ideas first, and then use them to push data from the server to the browser.

### Pure functions

A function is *pure* if its result depends only on its arguments, and it has no side effects: it changes no shared variables, writes no files, and makes no requests. Calling it twice with the same arguments gives the same result twice. Pure functions are easy to test, easy to reuse, and safe to call from many goroutines at once, because they share nothing.

Most of a web application cannot be pure — saving to the database is the whole point — but more of it can be than one might think. A function that reads the current time is not pure:

```go
func isOpen() bool {
	hour := time.Now().Hour()
	return hour >= 9 && hour < 17
}
```

Its result depends on when it is called, and the test for it passes or fails depending on the time of day. Passing the time in as an argument makes it pure, and testable:

```go
func isOpen(now time.Time) bool {
	hour := now.Hour()
	return hour >= 9 && hour < 17
}

// In the handler: isOpen(time.Now()). In the test: isOpen(nine o'clock).
```

The same trick works for randomness and configuration: push the impure parts — the clock, the database, the network — to the edges of the program, and keep the decisions in the middle pure.

### Reactive programming

The [Reactive Manifesto](https://www.reactivemanifesto.org/) of 2014 describes systems that are *responsive* (they answer quickly and consistently), *resilient* (they stay responsive when parts fail), *elastic* (they stay responsive when load varies, by adding and removing resources) and *message driven* (their parts communicate by passing messages asynchronously, which decouples them in time and space). Reactive programming is a style of writing such programs: rather than asking for data and waiting, a program describes how to react to streams of events — requests, messages, database rows, clicks — as they arrive.

Reactive frameworks in languages with heavyweight threads exist largely to avoid blocking a thread while waiting for I/O, since a thread per connection runs out of memory at tens of thousands of connections. Go solved that problem in the runtime: a goroutine that waits for the network costs only a few kilobytes, and the runtime parks it until data arrives. So Go code can be written in a plain, blocking style — read, then process, then write — and still handle a hundred thousand connections. The message-driven part of the manifesto, however, has a direct counterpart in Go: channels.

### Channels and select

A *channel* is a typed pipe between goroutines. One goroutine sends a value into it with `ch <- value`, another receives it with `value := <-ch`:

```go
results := make(chan int)

go func() {
	results <- slowCalculation() // send
}()

fmt.Println(<-results) // receive: waits until a value arrives
```

An unbuffered channel, as above, makes the sender and the receiver meet: the send waits until someone receives. A buffered channel, `make(chan int, 16)`, holds up to 16 values, and a send waits only when the buffer is full. A sender can `close` a channel to say that no more values will come, and `for value := range ch` receives until the channel is closed.

The Go proverb says: do not communicate by sharing memory; share memory by communicating. Instead of guarding a variable with a mutex, one goroutine can own the data, and others send it requests in a channel. Both styles are fine Go — a mutex is often simpler for a map, as in the weather service — but channels shine when goroutines must wait for events.

The `select` statement waits on several channel operations at once and does whichever is ready first:

```go
select {
case message := <-messages:
	fmt.Println("got", message)
case <-time.After(5 * time.Second):
	fmt.Println("nothing for five seconds")
case <-ctx.Done():
	return // cancelled
}
```

A `select` with a `default` case does not wait at all: if no other case is ready, it takes the default. That turns a send into a *try*: send if possible, otherwise move on.

```go
select {
case ch <- message:
default: // the buffer is full: drop the message
}
```

The case `<-ctx.Done()` is how Go programs notice cancellation. Every request has a context, `r.Context()`, whose `Done` channel is closed when the client goes away — the connection closes, or an HTTP/2 request is cancelled — and when the handler returns. A handler that waits for something should always also wait for that. A server that shuts down does *not* cancel the context: `Shutdown` waits for the handlers that are running, and a handler that should stop then needs a signal of its own, as we will see with streams.

### Pushing data to the browser

HTTP is a request-response protocol: the browser asks, the server answers. A chat, a live score or a notification needs the opposite — the server must tell the browser when something happens. There are three common ways:

- **Polling.** The browser asks again every few seconds, as the calculation page of Exercise 7.5 does. It is simple and works everywhere, but most requests find nothing new, and updates arrive up to one interval late.
- **Server-sent events** ([SSE](https://developer.mozilla.org/en-US/docs/Web/API/Server-sent_events)). The browser makes one request, and the server keeps the response open, writing events into it as they happen. Communication goes one way, from the server to the browser; the browser sends its own messages with ordinary requests. SSE is plain HTTP, so it works with proxies, cookies and authentication like any request, and the browser reconnects automatically if the connection breaks.
- **WebSockets** ([WebSocket](https://developer.mozilla.org/en-US/docs/Web/API/WebSockets_API)). The connection starts as HTTP and turns into a two-way channel for messages in both directions. Good for games and collaborative editing, where the browser sends a lot too. The Go standard library has no WebSocket server; [`github.com/coder/websocket`](https://github.com/coder/websocket) is a well-maintained package for it.

For updates from the server, SSE is the simplest that does the job, and a Go handler needs nothing beyond `net/http`.

### Server-sent events in Go

An event stream is a response with the content type `text/event-stream`. Each event is one or more lines of the form `data: ...`, followed by an empty line:

```text
data: Hello everyone

data: Second message

```

The handler writes the headers, then loops, writing each event and *flushing* it — normally the server buffers the response and sends it when the handler returns, which for a stream would be never. `http.NewResponseController(w).Flush()` sends what has been written so far:

```go
func (app *application) clock(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	rc := http.NewResponseController(w)

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case now := <-ticker.C:
			fmt.Fprintf(w, "data: %s\n\n", now.Format(time.TimeOnly))
			if err := rc.Flush(); err != nil {
				return
			}
		case <-r.Context().Done():
			return // the browser went away
		}
	}
}
```

In the browser, an [`EventSource`](https://developer.mozilla.org/en-US/docs/Web/API/EventSource) opens the stream and calls `onmessage` for each event:

```javascript
const events = new EventSource("/clock");
events.onmessage = (event) => {
    document.getElementById("time").textContent = event.data;
};
```

Each open stream occupies a goroutine on the server — a few kilobytes, so thousands of open streams are no problem. Two details matter in production. The server's `WriteTimeout` applies to streams too, and closes them when it runs out; a streaming handler can lift it for its own response with `rc.SetWriteDeadline(time.Time{})`. And `http.Server.Shutdown` waits for active connections to finish, which a stream never does by itself; the request context is not cancelled by `Shutdown`, so a stream handler should also watch a channel that is closed on shutdown — a function registered with `server.RegisterOnShutdown` can close it — or the server can be given a `BaseContext` that the program cancels when it begins to shut down.

Events can also have an `id:` line. When the browser reconnects, it sends the last id it saw in the `Last-Event-ID` header, so a server that keeps recent events can send the ones the browser missed. An `event:` line gives the event a name, which the browser can listen for with `events.addEventListener("name", ...)`.

### Broadcasting with a hub

A clock streams its own events. A chat must pass each message to every open stream. A common design is a *hub* that keeps a set of subscriber channels, one per open stream:

- The stream handler *subscribes*: it gets a new channel, and the hub adds it to the set. When the browser goes away, the handler *unsubscribes*, and the hub removes the channel.
- The handler that receives a new message *publishes* it: the hub sends it into every subscriber channel.
- Each stream handler waits in a `select` for a message from its own channel or for the end of its request, and writes each message to its browser.

One slow browser must not hold up everyone else. If a subscriber's channel is buffered, and the hub sends with a `select` that has a `default` case, a full buffer means that subscriber misses a message rather than blocking the publisher. Which is better — dropping messages, or disconnecting the slow subscriber — depends on the application; neither is waiting forever.

### Exercise 7.6: Live Messages

*Template: `exercises/part07/07_06_LiveMessages`*

The page of the application shows a list of messages and a form for sending one. Its script opens an `EventSource` to `/events` and adds each event to the list; the form sends messages to `POST /messages` with `fetch`. The handler of `POST /messages` is ready and publishes each message to the hub in `hub.go`. Open the page in two windows: when you are done, a message sent in one appears in both.

**Part 1: the hub.** In `hub.go`, complete the methods of the hub. The set of subscribers is a map from channel to an empty struct, guarded by a mutex.

- `subscribe` creates a buffered channel, adds it to the map and returns it.
- `unsubscribe` removes the channel from the map.
- `publish` sends the message into every subscriber's channel — but skips a subscriber whose buffer is full, rather than waiting for it.

**Part 2: the stream.** In `routes.go`, write the handler `events`. It sets the `Content-Type` to `text/event-stream`, subscribes to the hub, and flushes the response at once, so that the browser knows the stream is open. Then it waits in a loop for either a message from its channel, which it writes as `data: <message>` followed by an empty line and flushes, or the end of the request. Unsubscribe when the handler returns — `defer` is made for this.

The tests start a real server with `httptest.NewServer`, open two streams, send a message and read it from both. They also close a stream and check that the hub forgets it. Every step has a time limit of a few seconds: a handler that never flushes, or that does not return when the browser goes away, fails the test with a hint instead of hanging. Run the tests with `go test -race`, too.

## 7.5 Summary and Next Steps

In this chapter we stepped into the browser. We wrote JavaScript that reads and changes the DOM, registered event handlers with `addEventListener`, and used `fetch` with `async` and `await` to read JSON from our Go servers and to send JSON to them — writing data into the page with `textContent`, never `innerHTML`. We saw how `html/template` writes values safely into scripts, and how CORS lets other origins use an API.

We collected the security topics of the whole book and filled the gaps: HTTPS and certificates from Let's Encrypt, the OWASP Top 10, cross-site request forgery and `http.CrossOriginProtection`, security headers with a Content Security Policy, and govulncheck for known vulnerabilities. We looked at scaling: profiling with pprof, vertical and horizontal scaling and why it needs stateless servers, caching on the server and the trouble with invalidation, HTTP caching with `Cache-Control` and `ETag`, background work with goroutines and `WaitGroup`, queues, and service-oriented architecture. Finally, we wrote pure functions, passed messages in channels, waited on them with `select`, and pushed events to the browser with server-sent events and a hub.

This is the end of the book. You can now build a web application in Go from the first `ListenAndServe` to a deployed, tested service with a database, sessions, validation, a JSON API and a page that updates itself. A few directions to go from here:

- **The browser side in depth**: the University of Helsinki's [Full Stack Open](https://fullstackopen.com/en/) teaches React, Node.js, GraphQL, TypeScript and containers, and builds on what you know about HTTP and REST.
- **Security**: [Cyber Security Base](https://cybersecuritybase.mooc.fi/) goes deep into the attacks of Section 7.2 and how to find them in real code.
- **Go itself**: [Effective Go](https://go.dev/doc/effective_go), the [Go blog](https://go.dev/blog/), and Alex Edwards's books *Let's Go* and *Let's Go Further*, which build production-style web applications and APIs with the standard library, much as this book does.
- **Databases**: PostgreSQL with [`pgx`](https://github.com/jackc/pgx), migrations, and generating type-safe query code from SQL with [sqlc](https://sqlc.dev/).
- **Building something**: the best next step is an application of your own. Pick a problem you or your friends have, keep the first version small, and deploy it.

Before closing the book, take a moment to reflect one last time. Look back at your solutions to the first exercises of Chapter 1, and think about how you would write them now. Which topic of the book was the hardest, and which surprised you most? And try writing a multiple-choice question about this chapter that tests whether a classmate understands why a cache in the memory of one server causes trouble when the application runs on several.
