# State, Sessions and Security

After this chapter you know what it means that HTTP is stateless, and how web applications remember their users anyway. You know what cookies are and what they are used for, and you know the main legal rules that apply to them. You can build applications that keep data in a session. You know the difference between authentication and authorization, and you can build applications that ask users to log in, store passwords safely, protect pages with middleware, and give different users different rights — both in what pages show and in what the server allows.

Plan about a week for this chapter.

## 5.1 Stateless HTTP and Cookies

> **Learning objectives**
>
> - You can explain what it means that HTTP is *stateless*.
> - You know what cookies are and what they are used for.
> - You can build an application that uses cookies and sessions to recognise its users.
> - You know the main legal rules concerning cookies.

HTTP is a *stateless* protocol. Every request is a separate unit that has nothing to do with earlier requests. The decision goes back to the very first versions of HTTP: the content of a web page could be spread over many servers, and if the protocol had to keep track of the user's state, all those servers would have had to share it — complicated and inefficient. Statelessness has turned out to be a good decision. Most web traffic is fetching content that does not change, so servers do not need to reserve resources for remembering users, and the authors of servers and browsers have not had to build mechanisms for it into the protocol.

Many applications do need to recognise a user from one request to the next, though. A web shop must know whose shopping cart a request is about, and any service with logins must know who is logged in. A classic — and bad — way to do this has been to put an identifier in the address of every page, as a query parameter. The trouble is that anyone can edit the address.

> **Case: a query parameter for identification.** In one web shop — fortunately years ago — the shopping cart was identified by a number passed as a query parameter in every address. Adding a product to the cart was easy, since every request carried the parameter. Unfortunately, the carts had been numbered sequentially: person 1 had cart 1, person 2 had cart 2, and so on. Since anyone could look at anyone's cart just by changing the number in the address, the contents of the carts were sometimes very interesting.

The statelessness of HTTP does not force applications to be stateless. There are many ways to keep track of users, and by far the most common is the *cookie*.

### HTTP and cookies

Cookies are implemented with HTTP headers. When the server wants the browser to store a cookie, it adds a `Set-Cookie` header to its response:

```
Set-Cookie: session_id=7T3QZ2HNWRMW4ZAYEEQ4G6P5LB; Max-Age=86400; Path=/; HttpOnly; SameSite=Lax
```

The browser stores the cookie, and from then on adds it to every request it sends to the same site, in the `Cookie` header:

```
Cookie: session_id=7T3QZ2HNWRMW4ZAYEEQ4G6P5LB
```

A cookie has a name and a value, and some attributes that control where and how long the browser keeps sending it:

- `Max-Age` (in seconds) or `Expires` (a date) says how long the cookie lives. A cookie without either is a *session cookie*: the browser forgets it when it is closed.
- `Path` and `Domain` say which addresses the cookie is sent to.
- `Secure` means the cookie is sent only over encrypted HTTPS connections.
- `HttpOnly` means JavaScript running in the page cannot read the cookie — an important protection if an attacker ever manages to run scripts in your pages.
- `SameSite` controls whether the cookie is sent with requests that start on *another* site. With `Lax`, the browser sends it when the user follows a link to your site, but not with a form that another site submits to yours in the background. `Strict` is stricter still, and `None` sends it always (and requires `Secure`).

In Go, a handler sets a cookie with `http.SetCookie` and reads one with `r.Cookie`:

```go
func visits(w http.ResponseWriter, r *http.Request) {
	count := 0
	if cookie, err := r.Cookie("visits"); err == nil {
		count, _ = strconv.Atoi(cookie.Value)
	}
	count++

	http.SetCookie(w, &http.Cookie{Name: "visits", Value: strconv.Itoa(count), Path: "/", MaxAge: 3600})
	fmt.Fprintf(w, "Visits: %d", count)
}
```

`http.SetCookie` adds a `Set-Cookie` header, so like other headers, it must be called before the body is written.

This visit counter works, but it shows the weakness of storing data in cookies: the data lives on the user's computer, and the user can change it. Anyone can open the developer tools and set the counter to a million. For a visit counter that does not matter; for "this user is logged in as an administrator" it matters a great deal.

Cookies are both useful and dangerous. They make personalised services such as web shops possible, but they can also be used to follow users around the web. Analytics and advertising services place their cookies on many sites at once, and can then recognise the same browser on all of them. Developers need to be aware of this: an analytics script on a page that handles sensitive matters — health, for example — can leak information about its users to third parties, and there have been several news stories about exactly that.

> **Cookies in the developer tools.** Open the developer tools of your browser on the site of a large news organisation. In Chrome, the cookies are on the **Application** tab under **Storage → Cookies**; in Firefox, on the **Storage** tab. How many cookies does the browser send with a request to the site — and how many different companies set them?

### Sessions

Instead of storing data in the cookie itself, most applications store only an identifier there: a long, random *session id*. The data stays on the server, in a *session* that the id points to. When a request arrives with a session cookie, the server looks up the session and gives its data to the code that handles the request. If there is no cookie, or the session has expired, the server starts a new session and sends its id to the browser in a `Set-Cookie` header.

The session id must be impossible to guess. If ids were sequential, like the shopping carts in the story above, anyone could take over anyone else's session by changing one number. A good session id has at least 128 bits of randomness from a cryptographically secure source — exactly what Go's `crypto/rand.Text()` returns: 26 characters of base32 text, carrying 130 random bits.

Go's standard library has no session support. There are good libraries for it — [`github.com/alexedwards/scs`](https://github.com/alexedwards/scs) is a popular one — but a basic session manager is short enough to write and read, and doing so shows that there is nothing magical about sessions. The exercises of this chapter come with one, in the file `sessions.go`. Here are its main parts.

> **Coming from Spring?** Java's servlet API has sessions built in: a controller method that asks for an `HttpSession` parameter is handed the session of the request. The session manager below does the same job, with `Get` and `Put` in place of `getAttribute` and `setAttribute`.

The session manager keeps the sessions in a map from session id to session, protected by a mutex, since many requests use it at once:

```go
type sessionManager struct {
	mu        sync.Mutex
	sessions  map[string]*session
	lifetime  time.Duration // how long a session lives after it was started or renewed
	lastSweep time.Time     // when the expired sessions were last removed
	secure    bool          // whether the cookie gets the Secure attribute
}

type session struct {
	id      string
	values  map[string]any
	expires time.Time
}
```

A session lives for 24 hours, and its cookie has a `Max-Age` of the same length, so the browser and the server forget it at the same time. A browser that never comes back cannot tell the server so; the manager therefore goes through the map about once a minute, when a new session starts, and deletes the sessions that have expired. Without that sweep the map would only ever grow.

> **Eager and lazy sessions.** Our manager is *eager*: the middleware starts a session, and stores it in the map, for every request that arrives without a valid cookie — before it knows whether the handler will ever put anything into it. A crawler or a script that never sends the cookie back therefore leaves one empty session behind for each request it makes. The sweep limits how *long* such a session stays, 24 hours, but not how *many* there can be at once.
>
> Session libraries are usually *lazy*: they store a session and send the cookie only when a handler first saves a value. We do not do that here, for the sake of a simple interface. `Put(r, key, value)` takes only the request, but a lazy `Put` would also have to set the cookie, so it would need the `http.ResponseWriter` — and it would fail silently if the handler had already started writing the response, because headers cannot be added after that. Keep the trade-off in mind: for the exercises it does not matter, but an application on the open internet should use a lazy session store, limit the number of requests per client, or both.

The cookie is set with `HttpOnly` and `SameSite=Lax`. It does *not* get the `Secure` attribute by default, because the exercises are run over plain HTTP: some browsers refuse to store or send a `Secure` cookie over an unencrypted connection even to `localhost`, and the cookie-keeping client of the tests would have to pretend to use HTTPS. A session cookie that travels over unencrypted HTTP can be read by anyone on the way, so an application that is served over HTTPS — every real one — must switch the attribute on. In our manager that is the field `secure`: set `app.sessions.secure = true` when the configuration says the application runs in production.

A session holds its data in a `map[string]any`, so any kind of value can be stored in it. The interesting part is how a handler gets *its* session. The manager provides a *middleware* — a function that wraps a handler and runs code before it — that finds the session of every request, or starts a new one, and attaches it to the request:

```go
func (m *sessionManager) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s := m.find(r) // the session in the cookie, if it exists and has not expired
		if s == nil {
			s = m.start(w) // a new session, and a Set-Cookie with its id
		}
		ctx := context.WithValue(r.Context(), sessionContextKey{}, s)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
```

Every `*http.Request` carries a *context*, which can hold values for the duration of the request. `context.WithValue` makes a new context with the session in it, and `r.WithContext` a copy of the request with that context; the handler `next` receives the copy. A context finds its values by key, and the key here is a value of the empty struct type `sessionContextKey`, which `sessions.go` declares for this purpose alone. A key of a type that no other package can name cannot collide with a key that some other middleware uses, which a plain string such as `"session"` could. The methods `Get` and `Put` then find the session in the request's context:

```go
func (m *sessionManager) Get(r *http.Request, key string) any
func (m *sessionManager) Put(r *http.Request, key string, value any)
```

The middleware wraps the whole router, so every handler of the application can use the session:

```go
func (app *application) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", app.count)
	return app.sessions.Middleware(mux)
}
```

With all this in place, the visit counter keeps its count on the server, out of the user's reach:

```go
func (app *application) count(w http.ResponseWriter, r *http.Request) {
	visits, _ := app.sessions.Get(r, "count").(int)
	visits++
	app.sessions.Put(r, "count", visits)
	fmt.Fprintf(w, "Visits: %d", visits)
}
```

`Get` returns an `any`, so the handler uses a *type assertion*, `.(int)`, to get an `int` back. The two-value form `v, ok := x.(int)` never panics: if the session has no `count` yet, `Get` returns `nil`, the assertion fails, and `visits` is simply 0.

When a user makes their first request, the application answers "Visits: 1" and sends a session cookie. The next request carries the cookie, so the server finds the same session, and the answer is "Visits: 2".

### Exercise 5.1: Hello Session

*Template: `exercises/part05/05_01_HelloSession`*

Write an application that answers "Hello there!" to a visitor who has not visited the application before, and "Hello again!" to a visitor who has. A request to any path counts as a visit.

The exercise folder has the session manager in `sessions.go`, and `routes` already wraps the router with its middleware. Use `app.sessions.Get` and `app.sessions.Put` in the handler.

The tests use a small test client that remembers cookies between requests, like a browser does. Have a look at it in `routes_test.go`: every client is a separate "browser" with a session of its own.

> **Testing sessions in the browser.** A private or incognito window starts without any of your existing cookies, and forgets the ones it receives when you close it. That makes it easy to try what a new visitor sees. The session ends when its cookie expires, when the user deletes their cookies, or when the server forgets the session — with our in-memory session manager, also whenever the program restarts.

### Exercise 5.2: Reload Heroes

*Template: `exercises/part05/05_02_ReloadHeroes`*

Reload Heroes keeps track of how many times each visitor reloads the page. When a visitor arrives for the first time, they get a random name and their reload count is set to 1. Every later visit increases their count by one. The counts are stored in the database, and the page shows the visitor's name and count, and a scoreboard of the five visitors with the most reloads, most first.

Implement the handler `reload` in `routes.go`, and the repository methods you need in `reloads.go`:

- Keep the visitor's name in the session. If there is none, create one — something like `"hero-" + rand.Text()[:8]` — and put it in the session.
- Increase the visitor's count in the database by one (inserting a row with the count 1 for a new visitor), and show the new value. The count must come from the database: if the database says 41, the next visit shows 42.
- Fetch the five largest counts for the scoreboard, letting the database do the sorting and limiting.

> **Hint.** SQLite can insert-or-update and return the result in one statement: `INSERT INTO reload_status (name, reloads) VALUES (?, 1) ON CONFLICT (name) DO UPDATE SET reloads = reloads + 1 RETURNING reloads`. Run it with `QueryRow(...).Scan(&reloads)`.

### When should you use sessions?

A few facts about sessions:

- A session disappears when the user deletes their cookies, when the cookie expires, or when the server forgets it.
- Each browser and device has its own cookies, and therefore its own session: a phone and a laptop are two different visitors.
- Users can block cookies in their browser settings.

Sessions are convenient for data that may be lost: a shopping cart in progress, the choices made in a long form, who is logged in. If losing the data would be a problem, store it in the database.

Our session manager keeps sessions in memory. That is fine for learning, but it has three weaknesses. The sessions are lost whenever the program restarts. Two copies of the application on two servers would not share them. And, as the box "Eager and lazy sessions" above explained, nothing limits the number of empty sessions it holds. Real applications keep sessions in a database or a store such as Redis — `scs`, for example, supports many — or store the session data itself in the cookie, *signed* with a secret key so that the user cannot change it without the server noticing.

### Objects that belong to a session

Some data belongs to one user's visit as a whole: a shopping cart is the classic example. Such an object is simply a value stored in the session. A handler looks for the user's cart in the session, and creates one if there is none:

```go
func (app *application) cart(r *http.Request) *shoppingCart {
	cart, ok := app.sessions.Get(r, "cart").(*shoppingCart)
	if !ok {
		cart = newShoppingCart()
		app.sessions.Put(r, "cart", cart)
	}
	return cart
}
```

The session stores a *pointer* to the cart, so later changes to the cart are seen by every later request of the same user. And since the same user can have two requests in flight at once — two browser tabs, say — the cart protects its own data with a mutex.

> **Coming from Spring?** Spring gives a class a separate instance for every session with `@Scope("session")`, and injects the right one into the controller. The helper `cart` above does by hand what that annotation does.

### Exercise 5.3: EuroShopper

*Template: `exercises/part05/05_03_EuroShopper`*

In this exercise you add a shopping cart to a web shop.

**Part 1: the shopping cart.** Implement the type `shoppingCart` in `cart.go`. Its methods are placeholders; make them work:

- `Add(item Item)` adds one of the item to the cart.
- `Items()` returns a `map[Item]int` with the number of each item in the cart.
- `Entries()` returns the contents as a slice of `CartEntry` values, ordered by item name.
- `Total()` returns the total price of the cart.
- `Clear()` empties the cart.

Protect the cart's data with its mutex: lock it at the start of every method, as "Two requests at once" in Section 2.1 showed. One of the tests uses the cart from fifty goroutines at once. Run the tests with `go test -race` to let the race detector check your locking; without the flag, a missing lock can go unnoticed.

**Part 2: a cart for every session.** Give every session a cart of its own, and register these handlers:

- `GET /cart` shows `cart.html` with the entries and the total of the user's cart.
- `POST /cart/items/{id}` adds one of the item with the id `{id}` to the cart and redirects the browser to `/cart`. If there is no such item, answer with 404.

**Part 3: placing an order.** Register a handler for `POST /orders` that saves an order — the name and the address from the form, and every item of the cart with its count — and then empties the cart and redirects the browser to `/orders`. Save the order and its items in one transaction, with a new method in `orders.go`. An order with an empty cart is not saved; redirect the browser back to `/cart` instead.

Notice that the orders are stored in a table called `product_order`. `ORDER` is a reserved word in SQL, and a table named `order` would need quotes in every query. Other words to avoid as table names include `user` and `group`.

### Cookies and the law

In the European Union, the *ePrivacy Directive* requires that a website asks for the user's consent before storing information on the user's device or reading it from there — and cookies are the prime example. There is an exception for cookies that are *strictly necessary* for a service the user has asked for: a session cookie that keeps the user logged in, or one that remembers their shopping cart, needs no consent. Cookies for analytics, advertising and tracking do. The *General Data Protection Regulation* (GDPR) adds that a cookie identifier that can be linked to a person is personal data, with all the obligations that follow.

That is why so many sites show a cookie banner. A banner that only offers "Accept" does not meet the requirements: refusing must be as easy as accepting, and nothing beyond the strictly necessary cookies may be set before the user has chosen. The simplest way to stay on the right side of the rules is to set no unnecessary cookies at all. Other countries have their own rules; the details are a matter for lawyers, but developers should know the principles.

## 5.2 Authentication and Authorization

> **Learning objectives**
>
> - You can explain the difference between authentication and authorization.
> - You can build an application that asks users to log in.
> - You know how passwords must be stored, and can store them with bcrypt.
> - You can write middleware that protects paths, and give users different rights.

*Authentication* means finding out who the user is, typically when they log in. *Authorization* means checking that the user is allowed to do what they are trying to do.

Logging in is built on sessions. When a user logs in successfully, the application stores the user's name in the session. On every later request, the application looks in the session to see whether — and as whom — the user is logged in. If someone tries to open a page that requires a login without being logged in, the application sends them to the login page.

Almost every web framework has a login system. In Go, we build one from parts we already know: a form, a session, and middleware.

> **Coming from Spring?** Spring's login system is the project Spring Security. Once it is added to an application, every request passes through it before reaching a controller, and it redirects requests to protected paths to a login page that it provides itself; configuration says which paths are open and which require a login. This chapter builds the same pieces by hand, and its later "Coming from Spring?" boxes name the Spring Security feature each piece corresponds to. You can skip them all.

### Logging in

The login page is an ordinary form that sends the username and the password with a POST request:

```html
<form action="/login" method="post">
    <input type="hidden" name="next" value="{{.Next}}">
    <p><label>Username: <input type="text" name="username" autocomplete="username"></label></p>
    <p><label>Password: <input type="password" name="password" autocomplete="current-password"></label></p>
    <input type="submit" value="Log in">
</form>
```

The input type `password` hides what the user types. The `autocomplete` attributes help password managers fill in the form. The hidden field `next` remembers which page the user was trying to open, so the application can send them there after they have logged in. The address arrives at the login page as a query parameter, `/login?next=/messages`, and the handler that shows the page copies it into the form:

```go
type loginPage struct {
	Error string // an error message to show, if any
	Next  string // the address to return to after logging in
}

func (app *application) loginForm(w http.ResponseWriter, r *http.Request) {
	render(w, "login.html", loginPage{Next: r.URL.Query().Get("next")})
}
```

The handler that receives the form checks the username and the password, and if they are correct, stores the username in the session. Here `app.users` is whatever knows the users of the application — from Exercise 5.5 on, a repository with a method `Authenticate` that returns the error `errInvalidCredentials` for a wrong username or password — and `renderStatus` is a variant of `render` that takes the status code as a parameter; it is in `templates.go` of this chapter's exercises.

```go
const sessionUserKey = "username"

func (app *application) login(w http.ResponseWriter, r *http.Request) {
	username := r.FormValue("username")
	next := r.FormValue("next")

	err := app.users.Authenticate(username, r.FormValue("password"))
	if errors.Is(err, errInvalidCredentials) {
		renderStatus(w, http.StatusUnauthorized, "login.html",
			loginPage{Error: "Wrong username or password.", Next: next})
		return
	} else if err != nil {
		serverError(w, err)
		return
	}

	app.sessions.Renew(w, r) // a new session id for the logged-in user
	app.sessions.Put(r, sessionUserKey, username)
	http.Redirect(w, r, safeNext(next), http.StatusSeeOther)
}
```

Three details in this handler matter for security.

**The same message for every failure.** Whether the username does not exist or the password is wrong, the user gets the same "Wrong username or password", with the status `401 Unauthorized`. Different messages would tell an attacker which usernames exist. (The message is not the only thing that can give this away: so can the *time* the answer takes, as we will see in "Users in the database" below, and so, of course, can a page that lists the users.)

**A new session id after login.** `Renew` gives the session a new id. Without it, an attacker who managed to plant a session id in the victim's browser *before* the login — through a shared computer, for example — could use the same id afterwards, now logged in as the victim. This attack is called *session fixation*, and renewing the id on every change of privilege defeats it.

**Only local addresses in `next`.** If the application redirected blindly to whatever `next` contains, an attacker could send a link to your login page with `next=https://evil.example` — after logging in on your genuine page, the user would land on the attacker's look-alike site. This is called an *open redirect*. `safeNext` accepts only paths within the application, and replaces everything else with the front page:

```go
func safeNext(next string) string {
	if !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") {
		return "/" // not a path, or an address on another host
	}
	for _, c := range next {
		if c == '\\' || c < 0x20 || c == 0x7f {
			return "/"
		}
	}
	if u, err := url.Parse(next); err != nil || u.Scheme != "" || u.Host != "" {
		return "/"
	}
	return next
}
```

Checking that the value starts with a slash is not enough, because browsers are forgiving readers of addresses. A path starting with `//` is read as an address on another host. Browsers treat a backslash like a slash, so `/\evil.example` is the same thing. And they remove tabs and line breaks from an address before reading it, so `/<TAB>/evil.example` — sent as `next=%2F%09%2Fevil.example` — would pass a check that only looks at the first two characters, and still take the user to `evil.example`. `safeNext` therefore refuses every backslash and control character, and finally lets `url.Parse` confirm that the value has neither a scheme nor a host. The lesson is general: when checking input for safety, accept what you know to be good instead of trying to list everything that is bad.

Logging out ends the session:

```go
func (app *application) logout(w http.ResponseWriter, r *http.Request) {
	app.sessions.Destroy(w, r)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
```

Logging out changes the state of the server, so it is done with a POST request — a button in a form — not with a link: browsers and other programs may fetch links on their own, to preview them, for example.

A login form is also an invitation to guess. Nothing in the handler above stops a program from trying a thousand passwords a second for one username, so a real application *throttles* logins: after a few failures it makes the same username, or the same address, wait before the next attempt. The package [`golang.org/x/time/rate`](https://pkg.go.dev/golang.org/x/time/rate) has a rate limiter that suits the job — one limiter per username, kept in a map behind a mutex. The exercises leave throttling out.

> **Forms and other sites.** A session cookie is sent with every request to your site — which raises a question: what if a page on *another* site contains a form that posts to your application? The browser would send the user's session cookie along, and your application would think the user had submitted the form. This attack is called *cross-site request forgery* (CSRF). Our session cookie has `SameSite=Lax`, which stops browsers from sending it with cross-site POST requests, and that already blocks most such attacks. Since Go 1.25, `net/http` also offers [`http.CrossOriginProtection`](https://pkg.go.dev/net/http#CrossOriginProtection), middleware that rejects cross-origin state-changing requests using headers that modern browsers send. We return to CSRF and other attacks in Section 7.2.

### Middleware

Now the application knows who is logged in. How does it protect the pages that require a login? One option is to check at the beginning of every handler:

```go
func (app *application) listMessages(w http.ResponseWriter, r *http.Request) {
	if app.currentUser(r) == "" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	// ...
}
```

But repeating this in every handler is tedious, and sooner or later someone forgets it in one. A better tool is **middleware**: a function that takes a handler and returns a new handler, which does something before (or after) calling the original. We already met one — the session middleware. Here is middleware that lets only logged-in users through:

```go
// currentUser returns the name of the logged-in user, or "" for an anonymous visitor.
func (app *application) currentUser(r *http.Request) string {
	name, _ := app.sessions.Get(r, sessionUserKey).(string)
	return name
}

func (app *application) requireLogin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if app.currentUser(r) == "" {
			http.Redirect(w, r, "/login?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}
```

If no one is logged in, the middleware redirects to the login page, passing the current address as `next`, and never calls `next.ServeHTTP` — the protected handler does not run at all. Otherwise it passes the request on unchanged.

The signature `func(http.Handler) http.Handler` is the standard shape of middleware in Go, and because both the input and the output are handlers, middleware can be stacked: `app.sessions.Middleware(app.requireLogin(handler))`. Middleware is applied to the routes that need it when they are registered:

```go
mux.HandleFunc("GET /login", app.loginForm)
mux.HandleFunc("POST /login", app.login)
mux.HandleFunc("POST /logout", app.logout)
mux.Handle("GET /messages", app.requireLogin(http.HandlerFunc(app.listMessages)))
mux.Handle("POST /messages", app.requireLogin(http.HandlerFunc(app.addMessage)))
```

`mux.Handle` takes an `http.Handler` instead of a function; `http.HandlerFunc(app.listMessages)` turns the method into one. The login page is, of course, left open to everyone.

Many other things that should happen for every request are middleware too: logging the request, measuring how long it takes, recovering from panics, adding security headers. They all have the same shape. Here is one that writes a log line for every request, with the standard library's structured logger `log/slog`:

```go
func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r) // the wrapped handler does its work
		slog.Info("request", "method", r.Method, "path", r.URL.Path, "duration", time.Since(start))
	})
}
```

This one does its own work *after* calling `next`, when it knows how long the request took. `slog.Info` takes a message and pairs of names and values, and prints them as one line — `level=INFO msg=request method=GET path=/messages duration=1.2ms` — that both people and log-collecting programs can read. Wrapped around the whole router, outside the session middleware, it sees every request: `return logRequests(app.sessions.Middleware(mux))`.

> **Allow-listing or deny-listing?** Some login systems — Spring Security among them — protect *every* path by default, and the developer opens up the ones that should be public. That is safer than protecting paths one by one, where a forgotten path is open to everyone. In Go, you can get the same safety by wrapping the whole router in middleware that requires a login, except for a short list of public paths. For small applications like ours, protecting each route explicitly is clear enough — but check your list of routes when you add one.

### Storing passwords

Passwords must never be stored in plain text. Databases do leak — through bugs, stolen backups, careless employees — and the list of large services whose user databases have ended up in the wrong hands is long. Since many people use the same password in many places, a leaked plain-text password often opens the user's e-mail and social media accounts as well.

Encrypting the passwords is not the answer either: whoever steals the database may well steal the key too. Instead, passwords are stored as *hashes*: the output of a one-way function, from which the password cannot be computed back. When the user logs in, the application hashes the password they typed and compares the result with the stored hash.

Not just any hash function will do:

- **Each hash needs a salt.** Without one, the same password always gives the same hash, and attackers can look hashes up in huge precomputed tables of common passwords. A *salt* is a random value mixed into each password before hashing, and stored with the hash; it makes every hash unique, even for identical passwords.
- **The function must be slow.** General-purpose hash functions such as SHA-256 are designed to be fast, which lets an attacker try billions of guesses per second. Password hashing functions are deliberately slow, and their cost can be tuned upwards as computers get faster.

People are also predictable in their choice of passwords, which is why guessing works so well. (The webcomic xkcd has a famous strip on this, number 936, "Password Strength".)

**bcrypt** is a password hashing function with both properties. Go has it in the package [`golang.org/x/crypto/bcrypt`](https://pkg.go.dev/golang.org/x/crypto/bcrypt) — part of Go's extended standard library, maintained by the Go team, which you add with `go get golang.org/x/crypto`:

```go
hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
// store hash in the database

err = bcrypt.CompareHashAndPassword(storedHash, []byte(attempt))
// err == nil if the password is correct
```

`GenerateFromPassword` creates a random salt, hashes the password with it, and returns a string such as `$2a$10$N9qo8uLOickgx2ZMRZoMye...`, which contains the algorithm version (`2a`), the cost (`10`), the salt and the hash. `CompareHashAndPassword` reads the salt and cost from the stored hash, hashes the attempt the same way and compares the results in constant time — so that the time taken does not reveal how much of the hash matched. With the default cost of 10, hashing takes tens of milliseconds: unnoticeable at login, but painfully slow for an attacker who has to do it billions of times.

**Password length.** bcrypt only uses the first 72 bytes of a password, and Go's implementation returns an error for longer ones rather than silently ignoring the rest. The handler that lets a user choose a password must therefore check the length itself, and answer with a message for the user instead of letting the error from bcrypt turn into a `500`:

```go
if len(password) > 72 { // len counts bytes, which is what bcrypt limits
	http.Error(w, "The password may be at most 72 bytes long.", http.StatusBadRequest)
	return
}
```

A *minimum* length belongs in the same place. Current guidelines, such as the [NIST digital identity guidelines](https://pages.nist.gov/800-63-4/sp800-63b.html), put the weight on length — a long phrase is better than a short puzzle — and on refusing passwords known from leaks, while rules about mixing letters, digits and punctuation have fallen out of favour. Look up the minimum they currently ask for when you build a real login.

For new systems, **Argon2id** is the current first recommendation of security organisations such as OWASP; it is also in `golang.org/x/crypto`. bcrypt remains a sound and widely used choice.

### Exercise 5.4: Hello Authentication

*Template: `exercises/part05/05_04_HelloAuthentication`*

The exercise folder contains an application for showing messages. Your task is to protect it: no one but the user `maxwell_smart` may see or add messages. Maxwell's password is `kenkapuhelin` (Finnish for "shoe phone", the gadget of the television agent the user is named after).

This is the first exercise in which you write a whole login, so it is longer than the previous ones. These parts are ready:

- `templates/login.html`, the login form shown above, and the type `loginPage` in `auth.go`;
- `safeNext` and the constant `sessionUserKey` in `auth.go`, and the constant `maxwell` in `routes.go`;
- `render` and `renderStatus` in `templates.go`;
- the session manager, with `Get`, `Put`, `Renew` and `Destroy`;
- the field `passwordHash` of `application` in `routes.go`, still empty.

You write the rest, following the listings of this section:

1. **The password.** In `newApplication`, compute the bcrypt hash of Maxwell's password with `bcrypt.GenerateFromPassword` and store it in the field `passwordHash`. The password itself appears nowhere else in the program. (Computing the hash when the application starts is fine for this exercise. In a real application, users and their hashes live in a database, as in the next exercise.)
2. **The handlers**, in `auth.go`:
    - `loginForm` for `GET /login` shows `login.html` and passes the query parameter `next` on to the page.
    - `login` for `POST /login` checks the form fields `username` and `password`. There is no `app.users` in this exercise: compare the username with the constant `maxwell` (it is `maxwell_smart`) and the password with the stored hash, using `bcrypt.CompareHashAndPassword`. A wrong username or password shows the login page again with an error message and the status `401 Unauthorized`. The right ones renew the session, store the username in it, and redirect the browser to `safeNext(next)` — so to `/messages` when the form field `next` is `/messages`, and to `/` when it is empty or points to another site.
    - `logout` for `POST /logout` destroys the session and redirects to `/login`.
3. **The middleware.** Write `currentUser` and `requireLogin`, which redirects an anonymous visitor to `/login?next=` followed by the address they asked for.
4. **The routes.** Register the three handlers, and protect both `GET /messages` and `POST /messages` with `requireLogin`.

The tests check all of this: that anonymous visitors are redirected to the login page and the login form remembers where they were going, that a wrong username or password is answered with `401 Unauthorized`, that the right ones log Maxwell in and change his session id, that the password is checked against the hash in `passwordHash`, that a login cannot redirect to another site, and that logging out works.

### Users in the database

Real applications keep their users in a database, with a table such as:

```sql
CREATE TABLE IF NOT EXISTS account (
	id            INTEGER PRIMARY KEY,
	username      TEXT NOT NULL UNIQUE,
	password_hash TEXT NOT NULL
);
```

The table is called `account`, not `user`: `USER` is a reserved word in SQL, and a classic beginner's mistake. The `UNIQUE` constraint guarantees that two accounts cannot have the same username.

Creating an account stores a hash; logging in fetches the hash by username and compares:

```go
func (repo *accountRepository) Create(username, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = repo.db.Exec("INSERT INTO account (username, password_hash) VALUES (?, ?)", username, hash)
	return err
}

// dummyHash is compared with the password when the username does not exist.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("no such user"), bcrypt.DefaultCost)

func (repo *accountRepository) Authenticate(username, password string) error {
	var hash []byte
	err := repo.db.QueryRow("SELECT password_hash FROM account WHERE username = ?", username).Scan(&hash)
	if errors.Is(err, sql.ErrNoRows) {
		bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
		return errInvalidCredentials
	} else if err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword(hash, []byte(password)) != nil {
		return errInvalidCredentials
	}
	return nil
}
```

Why compare the password with a `dummyHash` when there is no such user? Because bcrypt is slow on purpose. If `Authenticate` returned at once for an unknown username, a failed login would take a fraction of a millisecond for a name that does not exist and tens of milliseconds for one that does — and an attacker could find out which usernames exist with a stopwatch, however carefully the error messages were worded. Doing the same amount of work in both cases closes that *timing* leak.

With the logged-in user's name in the session, a handler knows who made a request. A message, for example, can be stored with its author:

```go
_, err := app.db.Exec("INSERT INTO message (author, content) VALUES (?, ?)", app.currentUser(r), content)
```

### Exercise 5.5: Hello DB Authentication

*Template: `exercises/part05/05_05_HelloDbAuthentication`*

The exercise folder holds a complete application with accounts, logging in and messages. Accounts are created through the page `/accounts`. The login machinery of Exercise 5.4 is ready-made in `auth.go`, and you will find it in the following exercises too.

There is one serious problem: `accountRepository` in `accounts.go` stores the passwords in plain text, and compares them in plain text when users log in.

1. Start the application, create two accounts with the *same* password, and look at the table `account` in the database. The box "Looking inside the database" in Section 2.3 showed two ways to do that: the command-line tool, `sqlite3 database.db "SELECT * FROM account"`, or a database browser with a graphical interface.
2. Fix `Create` so that it stores a bcrypt hash, and `Authenticate` so that it compares with `bcrypt.CompareHashAndPassword`.
3. Delete `database.db`, start the application again, create the two accounts again and look at the database. The hashes should now differ, even though the passwords are the same. Why?

Two things in this application are simplified for the sake of the exercise, and you would not do them in a real one: the page `/accounts` shows the names of all accounts to anyone, which hands an attacker the list of usernames, and any password of 1–72 bytes is accepted, however short.

### Protecting some methods and paths

Protection does not have to be all or nothing. Often everyone may look, but only logged-in users may change things. Since every pattern of a `ServeMux` has a method, the GET and POST handlers of the same path can be protected differently:

```go
mux.HandleFunc("GET /reservations", app.listReservations)                                   // everyone
mux.Handle("POST /reservations", app.requireLogin(http.HandlerFunc(app.addReservation))) // logged-in users
```

### Exercise 5.6: Reservations

*Template: `exercises/part05/05_06_Reservations`*

Complete a reservation application, in which everyone can see the reservations but only logged-in users can make them. Logging in is ready, and the application creates two accounts for trying it out: `user1` and `user2`, whose passwords are the same as their names.

- `GET /reservations` shows `reservations.html` with all reservations, to anyone.
- `POST /reservations` adds a reservation for the logged-in user, with the dates from the form fields `start` and `end`, and redirects the browser to `/reservations`. Anonymous visitors are sent to the login page. A date that is not a valid `YYYY-MM-DD` date, or an end before the start, is answered with `400 Bad Request`.
- Reservations must not overlap. Both the start day and the end day belong to a reservation, so a reservation that shares even one day with an existing one is answered with `409 Conflict` and not stored.

Write a reservation repository in `reservations.go` and the handlers in `routes.go`.

> **When do two periods overlap?** It is easiest to think about when they do *not*: when one ends before the other starts. So two periods overlap exactly when each starts on or before the day the other ends: `existing.start <= new.end AND existing.end >= new.start`. Dates in the form `YYYY-MM-DD` compare correctly as text, so the condition works directly in SQL. Check for overlaps and insert the new reservation in the same transaction.

### Roles

Users often have different rights. In a web shop, anyone can browse products and fill a cart, but only logged-in users can place orders, and only the shop's staff can change products. Rights like these are usually given through *roles*: names such as `USER` or `ADMIN`, attached to accounts. The code of this chapter calls a role an *authority* — the name the original course's framework uses — so `hasAuthority(r, "ADMIN")` asks whether the user has the role `ADMIN`.

A user can have several roles, so they are stored in a table of their own:

```sql
CREATE TABLE IF NOT EXISTS account_authority (
	account_id INTEGER NOT NULL REFERENCES account (id),
	authority  TEXT NOT NULL,
	PRIMARY KEY (account_id, authority)
);
```

Letting only some roles reach a path is middleware again. `requireLogin` had nothing to configure; this one must be told *which* roles to let through, so it is a function that *creates* middleware from the allowed roles:

```go
func (app *application) requireAuthority(allowed ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return app.requireLogin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authorities, err := app.users.Authorities(app.currentUser(r))
			if err != nil {
				serverError(w, err)
				return
			}
			for _, authority := range authorities {
				if slices.Contains(allowed, authority) {
					next.ServeHTTP(w, r) // the user has one of the allowed roles
					return
				}
			}
			http.Error(w, "Forbidden", http.StatusForbidden)
		}))
	}
}

mux.Handle("GET /clients", app.requireAuthority("ADMIN")(http.HandlerFunc(app.listClients)))
```

There are three functions here, one inside the other, and each runs at a different time:

1. `requireAuthority("ADMIN")` runs once, when the routes are registered. It returns the middleware — the function on the second line — which remembers the list `allowed`.
2. The middleware is called at once with the handler to protect, `app.listClients`. It returns the handler on the third line, which remembers both `allowed` and `next`. A function that keeps using the variables of the function it was created in, as these two do, is called a *closure*.
3. That innermost handler runs for every request. It looks up the roles of the logged-in user with `app.users.Authorities`, a repository method that returns them as a slice, and calls `next.ServeHTTP` only if one of them is in `allowed`.

`requireAuthority` builds on `requireLogin`: the innermost handler is wrapped in it, so an anonymous visitor is first sent to log in. A user who is logged in but lacks the authority gets `403 Forbidden`. The difference between the two status codes is worth remembering: `401 Unauthorized` means "we do not know who you are" (despite its name, it is about authentication), while `403 Forbidden` means "we know who you are, and you may not do this".

> **Coming from Spring?** In Spring Security, this is one configuration line: `.requestMatchers("/clients").hasAuthority("ADMIN")`.

### Exercise 5.7: Only for the Selected

*Template: `exercises/part05/05_07_OnlyForTheSelected`*

The application has accounts with authorities: `larry` is a `USER`, `moe` is both `USER` and `ADMIN`, `curly` is an `ADMIN`, and `shemp` is only a `GUEST`. Each password is the same as the name. The repository already has the method `app.users.Authorities(username)`, which returns the authorities of a user and an error, but nothing uses it, and all paths are open to everyone.

Write the middleware `requireAuthority` that checks the user's authorities — if `Authorities` returns an error, answer with `serverError` — and protect the paths:

- Anyone may see `/happypath`.
- Only users with the authority `USER` or `ADMIN` may see `/secretpath`.
- Only users with the authority `ADMIN` may see `/adminpath`.

Anonymous visitors to the protected paths are redirected to the login page; logged-in users without the right authority — `shemp` on both protected paths, `larry` on `/adminpath` — are answered with `403 Forbidden`.

### Registration and logging in with other services

Verifying a user's identity requires a list of users, which usually means asking users to register. Requiring registration the moment someone arrives can drive many of them away, so it is a good idea to ask only when it is actually needed — when the user wants to save something, for example.

Registration brings two more features with it, which the exercises leave out. A user who has forgotten their password must be able to *reset* it, and since the application cannot tell them the old one — it only has the hash — it e-mails a link with a long random token, made like a session id, that is valid for a short time and for one use, and that lets its holder choose a new password. The same kind of link *verifies an e-mail address* when an account is created. Both make the user's mailbox a way into the account, which is one more reason to answer "if the address has an account, we have sent a message to it" whether or not the address is known.

A separate registration and yet another password are not always necessary, either. Many applications let users log in with an account they already have elsewhere — Google, Microsoft, GitHub, Apple — using the standards [OAuth 2.0](https://oauth.net/2/) and [OpenID Connect](https://openid.net/developers/how-connect-works/). The application then never sees the user's password at all; it receives proof of the user's identity from the other service. In Go, the package [`golang.org/x/oauth2`](https://pkg.go.dev/golang.org/x/oauth2) implements the OAuth 2.0 flow. *Passkeys*, based on the WebAuthn standard, are another modern alternative: the user logs in with a key stored on their phone or computer, unlocked with a fingerprint or a PIN, and there is no password to steal.

## 5.3 Authorization in Views and on the Server

> **Learning objectives**
>
> - You can show parts of a page only to some users.
> - You know why hiding things in the user interface is not enough, and can enforce rights on the server.

Protecting paths is not always enough. A page is often shared by many kinds of users, but shows some parts only to some of them: an "edit" button only for the author of a post, an administration menu only for administrators.

### Authorization in views

With `html/template`, the handler works out what the user may do and passes it to the template, which uses `if`:

```go
type messagesPage struct {
	Username string
	CanPost  bool
	Messages []string
}

page := messagesPage{
	Username: app.currentUser(r),
	CanPost:  app.hasAuthority(r, "POSTER"),
	// ...
}
```

```html
{{if .CanPost}}
<form action="/messages" method="post">
    <input type="text" name="content">
    <input type="submit" value="Send">
</form>
{{end}}
```

The helper `hasAuthority` answers whether the logged-in user has a given role. When the users are kept in memory, as in the next exercise, where `Authorities` returns only a slice, it is one line:

```go
func (app *application) hasAuthority(r *http.Request, authority string) bool {
	return slices.Contains(app.users.Authorities(app.currentUser(r)), authority)
}
```

For an anonymous visitor `currentUser` returns `""`, which has no roles, so the answer is `false`.

Keeping the decision in Go code, rather than in the template, keeps the templates simple and the rules in one place, where they can be tested.

> **Coming from Spring?** Spring applications decide this in the template itself, with an extension of Thymeleaf: an element with `sec:authorize="hasAuthority('ADMIN')"` is shown only to users with that authority.

> **Hiding is about usability, not security.** Hiding a form only makes the page clearer for users who cannot use it. Anyone can still send the request the form would have sent: by editing the page in the developer tools, with `curl`, or with a tool such as Postman. The same goes for everything in the browser, including JavaScript checks: they make an application pleasant to use, but they do not make it secure. Security is enforced on the server.

### Authorization on the server

Hiding the form must therefore always be backed up by a check in the handler — or in the service the handler calls — that refuses the request if the user lacks the right:

```go
func (app *application) addMessage(w http.ResponseWriter, r *http.Request) {
	if !app.hasAuthority(r, "POSTER") {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	// ... store the message
}
```

The check is an `if` at the start of the handler, as here, or the `requireAuthority` middleware on the route. Checks that depend on the data itself — "only the author may edit this post" — cannot be expressed at the route level at all, and belong in the handler or the service, after the post has been loaded.

> **Coming from Spring?** Spring calls a check inside the application *method-level* authorization, and declares it with annotations such as `@Secured("ADMIN")` on controller or service methods, which the framework checks before the method runs.

The most dangerous authorization bugs are the ones where an application checks *that* a user is logged in, but not *which* user. If the address `/messages/42/delete` deletes message 42 for any logged-in user, everyone can delete everyone's messages by changing the number — the shopping-cart story from the beginning of this chapter, in a new form. Security organisations rank broken access control as the most common serious weakness of web applications. Every request that reads or changes data must check that this particular user is allowed to read or change this particular data.

### Exercise 5.8: Hidden Fields

*Template: `exercises/part05/05_08_HiddenFields`*

The exercise folder contains a sketch of an application for showing messages. The login machinery is ready in `auth.go`, but the application has no users yet.

1. In `users.go`, implement `memoryUsers`, which keeps the users in memory, not in the database, in two maps: `hashes`, from username to the bcrypt hash of the password, and `authorities`, from username to the user's authorities. Create two users in `newMemoryUsers`: `user` with the password `password` and the authority `USER`, and `postman` with the password `pat` and the authority `POSTER`. Then implement `Authenticate`, which compares with `bcrypt.CompareHashAndPassword`, and `Authorities`.
2. Write the helper `hasAuthority` shown above, and change the handler `listMessages` and the page `messages.html` so that only users with the authority `POSTER` see the form for sending messages.
3. Register `POST /logout`, so that the logout button works.
4. Finally — and most importantly — make the handler `addMessage` refuse messages from users without the authority `POSTER`, with `403 Forbidden`. Hiding the form is not enough: one of the tests sends the request without the form.

## 5.4 Summary

In this chapter we saw that HTTP is stateless, and how cookies let applications recognise their users anyway: the `Set-Cookie` and `Cookie` headers, and attributes such as `HttpOnly` and `SameSite`. We built on cookies to keep data in server-side sessions, identified by long random ids, and handed sessions to handlers through middleware and the request context. We kept a shopping cart in the session, and looked at the legal rules for cookies. We built login and logout, renewed the session id on login, guarded against open redirects, and stored passwords as salted, slow bcrypt hashes. We protected routes with middleware, gave users authorities, and learned the difference between `401` and `403`. Finally, we hid parts of pages from users who cannot use them — and enforced the same rules on the server, where they actually protect something.

In the next chapter we look at how to build shared page layouts and styles, how to validate user input, and how to offer REST APIs that return JSON.

Before moving on, take a moment to reflect. Think of an application you use that lets you edit or delete things you own. What would happen if it checked only that you are logged in, and not that the thing is yours? Then write a multiple-choice question that would test whether another reader has understood why passwords are hashed with a salt and a slow function, and answer it yourself.
