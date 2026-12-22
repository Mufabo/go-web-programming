# Layouts, Validation and REST

After this chapter you can build pages from reusable parts, and give those parts parameters. You know what stylesheets are, and you can use the Bootstrap library to lay out pages and style tables, forms and buttons. You can bind the values of a submitted form into a struct, validate them, and show the user helpful error messages. You know what REST and JSON are, you can build an application that offers a JSON API over HTTP, and you can use other services' APIs from your own application.

Plan about a week for this chapter.

## 6.1 Repeating Page Structures

> **Learning objectives**
>
> - You can define reusable parts of pages.
> - You can give the parts parameters.
> - You can build the pages of your applications from such parts.

The pages of our applications have all followed the same structure: a head with a title, a header, perhaps a menu or two, and then the content of the particular page. A page that lists values might look like this:

```html
<!DOCTYPE html>
<html lang="en">
    <head>
        <meta charset="UTF-8">
        <title>Title</title>
    </head>
    <body>
        <h1>Title</h1>
        <ul>
            {{range .}}<li>{{.}}</li>{{end}}
        </ul>
        <ul>
            <li><a href="/path1">Link 1</a></li>
            <li><a href="/path2">Link 2</a></li>
        </ul>
    </body>
</html>
```

and a page with a form like this:

```html
<!DOCTYPE html>
<html lang="en">
    <head>
        <meta charset="UTF-8">
        <title>Title</title>
    </head>
    <body>
        <h1>Title</h1>
        <form action="/path" method="post">
            <input type="text" name="value">
            <input type="submit" value="Add!">
        </form>
        <ul>
            <li><a href="/path1">Link 1</a></li>
            <li><a href="/path2">Link 2</a></li>
        </ul>
    </body>
</html>
```

There is a lot of repetition; only the content specific to each page changes. As an application grows, every page gets a copy of the same parts — and when the header or the menu needs to change, every page has to be edited separately. Let us look at how to reuse the repeating parts instead.

### Defining and using templates

We met the tool for this briefly in Chapter 3. A template file can *define* named templates with the `define` action, and any page can *include* a named template with the `template` action. Let us move the link list into a template of its own, in a file `templates/layout.html`:

```html
{{define "links"}}
<ul>
    <li><a href="/path1">Link 1</a></li>
    <li><a href="/path2">Link 2</a></li>
</ul>
{{end}}
```

Everything between `{{define "links"}}` and `{{end}}` becomes a template called `links`. A page includes it with `{{template "links"}}`:

```html
<!DOCTYPE html>
<html lang="en">
    <head>
        <meta charset="UTF-8">
        <title>Title</title>
    </head>
    <body>
        <h1>Title</h1>
        <ul>
            {{range .}}<li>{{.}}</li>{{end}}
        </ul>
        {{template "links"}}
    </body>
</html>
```

When the page is executed with the values 1, 2 and 3, the browser receives the same HTML as before: the `template` action is replaced with the output of the `links` template.

This works because our `render` helper parses every file in the `templates` folder into *one set* of templates. Every template in the set can include every other, whichever file it was defined in. A file can define several templates, and a template can include others in turn. By convention, files that only define partial templates get names such as `layout.html` or `partials.html`, but the name does not matter to the template engine.

> **Coming from Spring?** Thymeleaf calls such reusable parts *fragments*, defines them with `th:fragment="links"` and includes them with `th:replace="fragments/layout :: links"`. The idea is the same. A fragment can declare several named parameters, as in `header(title, user)`; a Go template receives exactly one value, as we see below.

### Semantic elements

In the examples so far, parts of pages have been plain `div` or `ul` elements. HTML has several elements that work like `div` but say what their content is: `header` for the header of a page or a section, `nav` for navigation links, `main` for the main content of the page (one per page), `section` and `article` for parts of the content, and `footer` for the bottom of the page. Using them makes pages easier to understand for people reading the code, for search engines, and especially for screen readers, which use them to let users jump between the parts of a page.

```html
{{define "header"}}
<header>
    <h1>Title</h1>
</header>
{{end}}

{{define "links"}}
<footer>
    <nav>
        <ul>
            <li><a href="/path1">Link 1</a></li>
            <li><a href="/path2">Link 2</a></li>
        </ul>
    </nav>
</footer>
{{end}}
```

```html
<body>
    {{template "header"}}
    <main>
        <ul>
            {{range .}}<li>{{.}}</li>{{end}}
        </ul>
    </main>
    {{template "links"}}
</body>
```

Any part of a page can be a template — even the whole `head` element with the character set and the title.

### Exercise 6.1: Hello Fragments

*Template: `exercises/part06/06_01_HelloFragments`*

The application has three pages, `index.html`, `list.html` and `form.html`. Look at them, find the parts they have in common, and move those parts into named templates in a new file, `templates/layout.html`. Then change the pages so that they include the shared parts with `{{template}}`.

When you are done, each shared part — the title, the header with its links, the introduction and the footer — must be written in exactly one file. The test reads the template files to check this, and checks that the pages still look the same in the browser.

### Templates with parameters

A template included with `{{template "name"}}` gets no data: inside it, dot is `nil`. To pass data, add a value after the name:

```html
{{define "header"}}
<header>
    <h1>{{.}}</h1>
</header>
{{end}}
```

```html
{{template "header" "Hello world!"}}
```

The value — any pipeline, such as a string, `.`, or `.Title` — becomes dot inside the included template. A page can therefore pass its own data on:

```html
{{template "header" .Title}}
{{template "messageList" .Messages}}
```

A template receives exactly one value. When it needs several, pass a struct that contains them, or the whole data of the page. Another common solution is a small helper function, often called `dict`, that builds a map from its arguments. Functions are made available to templates with a `template.FuncMap` *before* the templates are parsed:

```go
var templates = template.Must(template.New("").Funcs(template.FuncMap{
	// dict("Title", "Hello", "User", u) returns map[Title:Hello User:u].
	"dict": func(pairs ...any) (map[string]any, error) {
		if len(pairs)%2 != 0 {
			return nil, errors.New("dict needs pairs of keys and values")
		}
		m := map[string]any{}
		for i := 0; i < len(pairs); i += 2 {
			key, ok := pairs[i].(string)
			if !ok {
				return nil, errors.New("dict keys must be strings")
			}
			m[key] = pairs[i+1]
		}
		return m, nil
	},
}).ParseFS(templateFiles, "templates/*.html"))
```

```html
{{template "header" dict "Title" "Messages" "User" .Username}}
```

Inside `header`, the values are then `{{.Title}}` and `{{.User}}`.

> **Layouts with `block`.** Partials like `header` and `footer` are one way to share structure. The other is a *layout*: a base template that contains the whole page, with holes that each page fills in. The `block` action defines a template and includes it at the same time, so that it can be replaced:
>
> ```html
> {{/* base.html */}}
> <!DOCTYPE html>
> <html lang="en">
>     <head><meta charset="UTF-8"><title>{{block "title" .}}My site{{end}}</title></head>
>     <body>
>         <header><a href="/">My site</a></header>
>         <main>{{block "content" .}}{{end}}</main>
>     </body>
> </html>
> ```
>
> ```html
> {{/* list.html */}}
> {{define "title"}}The list{{end}}
> {{define "content"}}<ul>{{range .}}<li>{{.}}</li>{{end}}</ul>{{end}}
> ```
>
> There is one catch. Template names are global within a set, so if every page defines a template called `content`, they cannot all be in the same set — the last one parsed would win. The usual solution is a separate set for each page, built from the base and that one page:
>
> ```go
> page := template.Must(template.ParseFS(templateFiles, "templates/base.html", "templates/list.html"))
> page.ExecuteTemplate(w, "base.html", data)
> ```
>
> A program typically builds these sets once at startup and keeps them in a `map[string]*template.Template`, keyed by page. The exercises of this book use partials, which work with a single set.

### Exercise 6.2: Playlists

*Template: `exercises/part06/06_02_Playlists`*

The application manages tracks and playlists. It has three pages (`index.html`, `playlists.html`, `tracks.html`) and a file for shared templates, `layout.html`, which already defines the header.

1. Move the `head` element of the pages into a template called `head` in `layout.html`. Give it the title of the page as its parameter, so that a page includes it with `{{template "head" "Tracks"}}`.
2. Change the three pages to use the `head` template. Each page must keep its own title.
3. Move the table that lists the tracks on `tracks.html` into a template called `trackTable` in `layout.html`. Its parameter is the slice of tracks to list.
4. Change `tracks.html` to use `trackTable`.

The tests check that the templates exist, that they produce the right HTML for the parameters they get, and that the `head` element and the table are written only in `layout.html`.

## 6.2 Stylesheets and Layout

> **Learning objectives**
>
> - You know what stylesheets are, and what Bootstrap is.
> - You can add Bootstrap and stylesheets of your own to an application.
> - You can lay out pages in a grid with Bootstrap.
> - You can style elements such as buttons, tables and form fields with Bootstrap.

You may have noticed that our applications are not much to look at. The focus of this book is the server side, so the appearance of pages has been neglected entirely. Let us fix that a little.

HTML describes the structure and the content of a page; its appearance and layout are described with **CSS** (*Cascading Style Sheets*). A stylesheet consists of *rules*: a *selector* that says which elements a rule applies to, and *declarations* that say how they should look:

```css
h1 {
    color: #00758d;
}

.cell {
    padding: 10px;
    background-color: #eef;
}
```

The first rule applies to every `h1` element. The second applies to every element whose `class` attribute contains `cell` — a selector that starts with a dot matches a *class*. An element can have several classes, separated by spaces: `<div class="col-4 cell">`. "Cascading" refers to how the browser combines rules from several stylesheets and decides which one wins when they disagree.

A page loads a stylesheet with a `link` element in its head:

```html
<link rel="stylesheet" href="/static/style.css">
```

The stylesheet is a static file, served like the static files of Chapter 4:

```go
//go:embed static
var staticFiles embed.FS

mux.Handle("GET /static/", http.FileServerFS(staticFiles))
```

`http.FileServerFS` sets the `Content-Type` from the file extension — `text/css` for a `.css` file — which browsers require before they apply a stylesheet.

There are good guides to CSS online, such as the [MDN CSS guides](https://developer.mozilla.org/en-US/docs/Learn_web_development/Core/Styling_basics). In this book, we take a pragmatic shortcut and use a ready-made library of styles.

### Bootstrap

[Bootstrap](https://getbootstrap.com/) is one of the most widely used CSS libraries. It provides a grid system for laying out pages, and ready styles for buttons, tables, forms, navigation bars and much more. All you need to use it is a link to its stylesheet in the head of the page, and the `viewport` meta element, which makes pages adapt to the width of phones:

```html
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>My page</title>
    <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/bootstrap@5.3.9/dist/css/bootstrap.min.css">
    <link rel="stylesheet" href="/static/style.css">
</head>
```

Our own stylesheet comes *after* Bootstrap, so that its rules win where the two disagree. And since we just learned to share structure, the natural place for these lines is a `head` template.

> **Content delivery networks.** The Bootstrap stylesheet is not on our server; it is fetched from `cdn.jsdelivr.net`, a *content delivery network* (CDN) that hosts popular libraries on servers all over the world. That is convenient, but it has costs. Every visitor's browser contacts a third party, which learns the visitor's IP address — in 2022, a German court found a website in breach of the GDPR for loading fonts from a third-party server without consent. If the CDN is down or blocked, the page loses its styles. And if the CDN were ever compromised, it could send something else than you expect. A link can protect against the last risk with *Subresource Integrity*: an `integrity` attribute that contains a hash of the expected file, so that the browser refuses a file that does not match. The simplest way around all three is to download the file into your own `static` folder and serve it yourself.

### Grids

The most important Bootstrap class is `container`, which centres content and gives it a sensible maximum width that adapts to the size of the screen. Inside a container, the classes `row` and `col` build a *grid*.

A grid consists of rows, each a `div` with the class `row`. Inside a row are the cells. Bootstrap divides every row into 12 columns, and a cell with the class `col-N` is N columns wide: two cells with `col-6` fill a row, as do three with `col-4`. Below, the first cell takes half of the row, and the other two a quarter each:

```html
<div class="container">
    <div class="row">
        <div class="col-6">Half</div>
        <div class="col-3">Quarter</div>
        <div class="col-3">Quarter</div>
    </div>
</div>
```

A cell with just the class `col` lets Bootstrap share the width of the row equally between such cells. Classes such as `col-md-6` apply only on screens that are at least *medium* sized; on a phone, the cell then takes the full width. That is how one layout serves both large and small screens.

Classes of your own work together with Bootstrap's. With the `.cell` rule above in `style.css`, `<div class="col-6 cell">` gets both the width from Bootstrap and the padding and background colour from our stylesheet.

### Exercise 6.3: Layout

*Template: `exercises/part06/06_03_Layout`*

In `templates/index.html`, build the following four-row layout with Bootstrap's grid, inside the existing `container`:

- The first row has three cells of equal width (`col-4`).
- The second row has two cells: the first one sixth of the row wide (`col-2`), the second five sixths (`col-10`).
- The third row has two cells: the first five sixths wide, the second one sixth.
- The fourth row has four cells: one sixth, two sixths, two sixths and one sixth (`col-2`, `col-4`, `col-4`, `col-2`).

Write the letters A to K into the cells, so that the first cell of the first row contains A and the last cell of the last row contains K. Give every cell also the class `cell`, which `static/style.css` defines, so that you can see the cells. Write each row as `<div class="row">` and each cell as `<div class="col-N cell">X</div>`, as above. Make the browser window narrower and wider to see how the layout behaves.

### Styling elements

Bootstrap has ready styles for nearly every element of a user interface. A table gets them with the class `table`, form fields with `form-control`, their labels with `form-label`, and buttons with `btn` together with a variant such as `btn-primary` (the main action) or `btn-secondary`. The class `mb-3` (*margin bottom*, size 3) adds space below an element:

```html
<div class="container">
    <form action="/persons" method="post">
        <div class="mb-3">
            <label class="form-label" for="name">Name</label>
            <input type="text" class="form-control" id="name" name="name">
        </div>
        <div class="mb-3">
            <label class="form-label" for="email">Email</label>
            <input type="email" class="form-control" id="email" name="email">
        </div>
        <button type="submit" class="btn btn-primary">Save</button>
    </form>
</div>
```

The `for` attribute of a `label` refers to the `id` of the field it describes. Clicking the label then moves the focus to the field, and screen readers read the label when the field is focused — good practice in any form, styled or not.

The [Bootstrap documentation](https://getbootstrap.com/docs/5.3/getting-started/introduction/) shows every component with examples you can copy. Bootstrap is not the only option, either: modern CSS has powerful layout tools of its own (*flexbox* and *grid*), *classless* libraries such as Pico CSS style plain HTML without any classes at all, and *utility-first* libraries such as Tailwind CSS compose designs from many small classes.

### Exercise 6.4: Form

*Template: `exercises/part06/06_04_Form`*

The application lets you compare plain and Bootstrap-styled elements: `table1` and `table2` show the same table without and with the class `table`. Look at them first.

Then change `templates/form2.html` so that it contains the same form as `form1.html` — sent to `/form` with a text field called `name` — but styled with Bootstrap: the field has the class `form-control` and an `id`, it has a `label` with the class `form-label` whose `for` attribute is that id, and the submit button has the classes `btn btn-primary`.

## 6.3 Validating Input

> **Learning objectives**
>
> - You know why and how input is validated.
> - You can bind the values of a submitted form into a struct.
> - You can write validation rules and validate form data.
> - You can show the form again with the user's input and helpful error messages.

Validating data — checking that it is correct — is an essential part of most applications. We have already taken the first step: the data of our applications is described by types. A field of type `int` can only hold a number, and a handler that converts a form value with `strconv.Atoi` rejects anything that is not one.

Types are not enough, though. Suppose a person has a social security number, a name and an e-mail address, all strings. We want the social security number to be exactly 11 characters, the name 5 to 30 characters, and the e-mail address to be a valid address. In Go, we write such rules as ordinary code.

> **Coming from Spring?** Spring declares validation rules with annotations from the Bean Validation standard — `@NotEmpty`, `@Size(min = 5, max = 30)`, `@Email` — on the fields of a class, and fills an object from the form with `@ModelAttribute` before validating it with `@Valid`. This section builds both steps by hand: a small `bindForm` helper for the first, and a `Validate` method for the second.

> **Validate on the server.** HTML has validation features of its own: `<input type="email" required minlength="5">` makes the browser check the field before sending the form. They give users quick feedback and are worth using. But like everything in the browser, they can be bypassed — with the developer tools, with `curl`, with a program — so they never replace validation on the server. (The forms in the exercises have the attribute `novalidate`, which turns the browser's checks off, so that you can see the server's validation at work.)

### Binding a form into a struct

So far our handlers have read form values one by one with `r.FormValue`:

```go
person := Person{
	SSN:   strings.TrimSpace(r.FormValue("ssn")),
	Name:  strings.TrimSpace(r.FormValue("name")),
	Email: strings.TrimSpace(r.FormValue("email")),
}
```

With many fields, this gets repetitive. It would be handier if a function filled the whole struct from the form fields whose names match. There is no such feature in Go's standard library, but there is nothing magical about it. Go's [`reflect`](https://pkg.go.dev/reflect) package lets a program examine the fields of a struct while it runs, and *struct tags* let us attach the name of the form field to each struct field:

```go
type Person struct {
	SSN   string `form:"ssn"`
	Name  string `form:"name"`
	Email string `form:"email"`
}
```

The exercises of this section come with a function `bindForm` that uses the tags:

```go
var person Person
if err := bindForm(r, &person); err != nil {
	http.Error(w, err.Error(), http.StatusBadRequest)
	return
}
```

Here is its core. It loops over the fields of the struct, reads the `form` tag of each, and sets the field from the form value of that name:

```go
v := reflect.ValueOf(dst).Elem() // the struct that dst points to
for i := range v.NumField() {
	name := v.Type().Field(i).Tag.Get("form") // e.g. "ssn"
	value := strings.TrimSpace(r.PostForm.Get(name)) // the body of the request only
	if name == "" || value == "" {
		continue
	}
	field := v.Field(i)
	switch field.Kind() {
	case reflect.String:
		field.SetString(value)
	case reflect.Int, reflect.Int64:
		n, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return fmt.Errorf("the field %s must be a whole number", name)
		}
		field.SetInt(n)
	}
}
```

The helper reads `r.PostForm` where our handlers have used `r.FormValue`. The two differ in where they look: `r.FormValue(name)` parses the request by itself and returns a value from the body *or* from the query parameters of the address, whereas `r.PostForm` holds only the fields of the body — which is what a form handler means — and is filled only once `r.ParseForm()` has been called. `bindForm` calls `r.ParseForm()` as its first step, before the loop shown here.

Struct tags are the same mechanism that `encoding/json` uses for JSON, as we will see in Section 6.4. If you need more — nested structs, slices, dates — libraries such as [`github.com/go-playground/form`](https://github.com/go-playground/form) and [`github.com/gorilla/schema`](https://github.com/gorilla/schema) do this job thoroughly.

Reflection is powerful but has a cost: mistakes that the compiler would normally catch, such as a misspelt field, only show up when the program runs. Our `bindForm` guards against the mistakes it can foresee — it returns an error, rather than panicking, for a destination that is not a pointer to a struct, for a tagged field that is not exported, and for a field type it does not know — but only tests can show that such a helper really works with your types. Use reflection in small, well-tested helpers, not throughout an application.

### Exercise 6.5: Links

*Template: `exercises/part06/06_05_Links`*

The application stores and lists links. Change it so that the handler `create` uses `bindForm` (in `form.go`) instead of reading the form values one by one: add `form` tags to the fields of `Link`, and replace the three `r.FormValue` calls. The behaviour of the application must not change.

One of the tests also adds a link whose address is `javascript:alert(1)`. Look at the page source in the browser after you have tried it yourself: `html/template` knows that the value goes into an `href` attribute, and replaces the dangerous address with `#ZgotmplZ`.

### Validation rules as code

The rules themselves are ordinary Go code. A good shape is a method that checks the value and returns an error message for every invalid field, keyed by the name of the field — an empty map means the value is valid:

```go
func (p Person) Validate() map[string]string {
	errs := map[string]string{}
	if utf8.RuneCountInString(p.SSN) != 11 {
		errs["ssn"] = "The social security number must be 11 characters long."
	}
	if n := utf8.RuneCountInString(p.Name); n < 5 || n > 30 {
		errs["name"] = "The name must be 5 to 30 characters long."
	}
	if a, err := mail.ParseAddress(p.Email); err != nil || a.Address != p.Email {
		errs["email"] = "The email address is not valid."
	}
	return errs
}
```

Two details deserve attention.

**Characters, not bytes.** `len(s)` returns the length of a string in *bytes*, and Go strings are UTF-8, where a letter such as "ä" takes two bytes. `len("Åsa")` is 4, though the name has three letters. `utf8.RuneCountInString` counts characters.

**E-mail addresses are tricky.** Checking addresses with a home-made regular expression usually rejects valid addresses or accepts invalid ones. [`net/mail`](https://pkg.go.dev/net/mail)`.ParseAddress` parses addresses by the rules of the e-mail standard — so generously that it also accepts the form `Ada <ada@example.com>`, with a display name. Comparing the parsed address with the input rejects that form. The only real proof that an address works, of course, is sending a message to it and having the user click a link.

Validating in a separate method keeps the rules in one place, makes them easy to unit test, and lets the same rules be used wherever a `Person` is created — a form, a JSON API, an import script.

> **Validation libraries.** The library [`github.com/go-playground/validator`](https://github.com/go-playground/validator) brings declarative validation with struct tags to Go: ``Name string `validate:"required,min=5,max=30"` ``. It is popular in larger applications. For a handful of rules, plain code is easier to read and to change.

### Showing the errors

When validation fails, the user should see the form again — with what they typed still in the fields, and a message next to each invalid field. The handler re-renders the form with the values and the errors instead of redirecting:

```go
type formPage struct {
	Values Person
	Errors map[string]string
}

func (app *application) create(w http.ResponseWriter, r *http.Request) {
	var person Person
	if err := bindForm(r, &person); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if errs := person.Validate(); len(errs) > 0 {
		renderStatus(w, http.StatusUnprocessableEntity, "form.html", formPage{Values: person, Errors: errs})
		return
	}
	// ... save the person ...
	http.Redirect(w, r, "/persons", http.StatusSeeOther)
}
```

The status code `422 Unprocessable Entity` (renamed *Unprocessable Content* in the current HTTP standard) says that the request was well-formed but its content could not be accepted. Browsers show the page as usual; for programs and tests, the status code tells what happened.

The template fills the fields with the earlier values and shows an error only where there is one:

```html
<label for="name">Name</label>
<input type="text" id="name" name="name" value="{{.Values.Name}}">
{{with .Errors.name}}<span class="error">{{.}}</span>{{end}}
```

`{{with .Errors.name}}` looks up the key `name` in the map; if there is a message, the part up to `{{end}}` is shown with dot set to the message, and otherwise nothing is shown. `html/template` escapes the values in the `value` attributes, so whatever the user typed cannot break the page.

The handler that shows the empty form passes an empty `formPage{}`, so the fields start empty and there are no errors.

Notice that a failed validation does *not* follow the POST/Redirect/GET pattern. A redirect would make the browser send a new GET request, and the values and the errors of this request would be lost. Only the successful POST redirects. (If an application needs a message to survive a redirect — "Your registration was saved", for example — it can store a one-time *flash message* in the session and show it on the next page.)

> **The database as the last line of defence.** Validation in the application gives users good messages, but the database can enforce rules too: `NOT NULL`, `UNIQUE`, `CHECK (length(name) BETWEEN 5 AND 30)`, foreign keys. Rules in the database hold even when data arrives by some other route, and they protect against bugs in the application. Many applications use both.

### Exercise 6.6: Registration

*Template: `exercises/part06/06_06_Registration`*

The application is used to sign up for a party. At the moment, anyone can sign up with any data at all. Add validation:

- The name must be 4 to 50 characters long.
- The address must be 4 to 50 characters long.
- The e-mail address must be a valid address (without a display name).

Write the rules in the method `Validate` in `registration.go`. Then use it in the handler `register`: if any rule fails, show the form again with the status `422 Unprocessable Entity`, the values the user entered and the error messages; nothing is saved. If everything is valid, save the registration and redirect to `/success`, as now. The page `templates/form.html` is ready: it already shows the values and the errors it is given. No error messages may be shown for valid fields.

## 6.4 APIs and REST

> **Learning objectives**
>
> - You can explain what an API is in the context of web applications.
> - You can explain what REST and JSON are.
> - You can handle JSON data in Go.
> - You can build an application that offers JSON data through a REST API.
> - You can use a third-party service that offers JSON data from your own application.

So far our applications have produced pages for people to look at. Many applications instead — or in addition — offer an *API* (application programming interface): an interface for fetching and changing data, used primarily by other programs and their developers. A mobile app talks to its server through an API, a JavaScript front end fetches its data through one, and services all over the internet exchange data through APIs.

Let us start with one of the most popular ways to build them.

### Representational state transfer

*Representational State Transfer* ([REST](https://en.wikipedia.org/wiki/REST)) is an architectural style for building APIs, described by Roy Fielding in his doctoral dissertation in 2000. It describes applications in terms of *resources* — the concepts and data of the application: persons, books, calculations, anything — and their *representations*.

Every resource has an address. Collections of resources have addresses such as `/persons` or `/books`, and individual resources addresses such as `/books/2`. A resource is never sent over the wire as such; what travels is a *representation* of it, in a well-defined format such as HTML, JSON or XML. The client and the server communicate in the client–server style: the client sends requests, and the server processes them and answers.

> **"The" REST.** Today the term REST is used for almost any API that uses HTTP and JSON, whether or not it follows Fielding's ideas. Fielding himself has argued that an API is RESTful only if it is driven by *hypertext*: the responses contain links to the related resources and to the actions that are possible next, so that a client can navigate the API without hard-coding its addresses, as a person navigates the web. We return to this idea with the Richardson Maturity Model below.

### REST APIs over HTTP

REST APIs over HTTP typically have these properties:

1. A base address for each kind of resource, for example `/books`.
2. A media type that says how the representation is to be read, for example `application/json`.
3. HTTP methods for handling the resources: GET, POST, PUT, DELETE and so on.

An API for managing books might look like this:

| Request | Meaning |
|---|---|
| `GET /books` | Return all books. |
| `GET /books/{id}` | Return the book with the id `{id}`. |
| `POST /books` | Create a new book from the data in the body. Answer `201 Created`, with the address of the new book in the `Location` header. |
| `PUT /books/{id}` | Replace the book `{id}` with the data in the body. |
| `DELETE /books/{id}` | Delete the book `{id}`. |

Addresses contain *nouns* — `/books/2`, not `/getBook?id=2` — and the HTTP method says what to do with the resource. The methods have well-defined properties. GET is *safe*: it never changes anything, so clients, caches and crawlers may repeat it freely. PUT and DELETE are *idempotent*: doing them twice has the same effect as doing them once — deleting a book that is already deleted leaves it deleted. POST is neither: posting twice creates two books.

Status codes tell the client what happened: `200 OK`, `201 Created` for a new resource, `204 No Content` for success with nothing to return, `400 Bad Request` for a malformed request, `404 Not Found`, `409 Conflict` when the request conflicts with the current state (a name that is already taken, for example), and `422 Unprocessable Content` for well-formed data that fails validation. The last distinction is the same one we made for forms in Section 6.3: a body that cannot be read as the expected JSON at all is a `400`; a body that can be read, but whose values break a rule — an empty name, say — is a `422`.

### JSON

The format of the data is up to the developer, but by far the most popular format today is [JSON](https://www.json.org/) (*JavaScript Object Notation*). It is easy for JavaScript in the browser to use, and practically every language has support for it. A book with the id 2 might be represented as:

```json
{
  "id": 2,
  "name": "Harry Potter and the Chamber of Secrets"
}
```

A JSON *object* is written in curly braces and contains name–value pairs. The names are strings in double quotes; the values can be strings, numbers, `true`, `false`, `null`, arrays in square brackets, or other objects. A list of books is an array of objects: `[{"id": 1, "name": "..."}, {"id": 2, "name": "..."}]`.

### JSON in Go

Go's standard library handles JSON with the package [`encoding/json`](https://pkg.go.dev/encoding/json). `json.Marshal` turns a Go value into JSON, and `json.Unmarshal` (or a `json.Decoder`) turns JSON into a Go value. Struct tags control the names:

```go
type Book struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

data, err := json.Marshal(Book{ID: 2, Name: "Harry Potter and the Chamber of Secrets"})
// data is []byte(`{"id":2,"name":"Harry Potter and the Chamber of Secrets"}`)
```

Without the tags, the JSON names would be the Go names, `ID` and `Name`. Only exported fields are included. Three more tag options decide when a field is left out of the JSON:

| Tag | Leaves the field out when | Typical use |
|---|---|---|
| `json:"note,omitempty"` | it is *empty*: `false`, `0`, a nil pointer, or a string, slice or map of length zero | optional strings and lists |
| `json:"at,omitzero"` (since Go 1.24) | it has the zero value of its type | struct types such as `time.Time`, which `omitempty` never leaves out |
| `json:"-"` | always | fields that must never leave the server, such as a password hash |

One trap catches almost everyone once: a `nil` slice becomes `null` in JSON, not `[]`. A repository that finds no rows typically returns a `nil` slice, so an API that lists nothing would answer `null` — which many clients do not expect. Initialise an empty slice before encoding:

```go
if books == nil {
	books = []Book{}
}
```

A handler of a JSON API does two things again and again: it reads a JSON body into a struct, and it answers with a value encoded as JSON. Three small helpers do those jobs:

```go
// writeJSON sends v as JSON with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		log.Print(err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(body)
}

// writeError sends {"error": message} with the given status code.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// readJSON decodes the JSON object in the request body into dst.
func readJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("the body must contain a single JSON object")
	}
	return nil
}
```

`writeJSON` encodes the whole value before writing anything, so an encoding error can still become a clean 500. `readJSON` is careful about what it accepts: it limits the size of the body, rejects fields that the target struct does not have (so that a misspelt field name is an error rather than silently ignored), and rejects anything after the first object.

The last check is the second `Decode` call. A decoder reads one JSON value at a time from the body, so after the first `Decode` has read the object, a second one tries to read whatever follows — into an empty struct, because we do not care what it is. If the body has ended, that second call returns `io.EOF`, which is the only acceptable outcome; any other result means that something came after the object, as in `{"name": "Dune"} {"name": "Emma"}`.

> **Coming from Spring?** Spring does this conversion for you: a parameter marked `@RequestBody` is filled from the JSON in the request, and the return value of a method in a `@RestController` is sent as JSON. `readJSON` and `writeJSON` are the explicit form of the same two steps.

With these, a book API takes a few short handlers:

```go
mux.HandleFunc("GET /books", app.listBooks)
mux.HandleFunc("GET /books/{id}", app.getBook)
mux.HandleFunc("POST /books", app.createBook)
mux.HandleFunc("DELETE /books/{id}", app.deleteBook)
```

```go
func (app *application) createBook(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name string `json:"name"`
	}
	if err := readJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if input.Name == "" {
		writeError(w, http.StatusUnprocessableEntity, "the name is required")
		return
	}

	book, err := app.books.Create(input.Name)
	if err != nil {
		serverError(w, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/books/%d", book.ID))
	writeJSON(w, http.StatusCreated, book)
}

func (app *application) getBook(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "no such book")
		return
	}
	book, err := app.books.FindByID(id)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "no such book")
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, book)
}
```

`createBook` answers its two kinds of bad input differently, by the rule above: a body that `readJSON` cannot accept is a `400 Bad Request`, and a body that was read but has an empty name is a `422`. (The constant is still called `http.StatusUnprocessableEntity`, after the older name of the status.)

The input of `createBook` is an anonymous struct with only the fields a client may send. Decoding straight into a `Book` would let a client set the `id` too — and in a type with more fields, perhaps something it should never control, such as a role or a price. A separate input type is a simple guard against this *mass assignment* problem.

Go's method patterns in `ServeMux` make REST routes read almost like the table above. A request with a method that a path does not support gets `405 Method Not Allowed` with an `Allow` header automatically. Those automatic answers — like the `404` for a path that matches no pattern — have a plain-text body, not JSON. An API that promises JSON for every error has to wrap the router in middleware that writes them itself, or register a catch-all pattern `/` whose handler answers with a JSON `404`.

### Who is calling? Authentication for APIs

The book API above answers anyone. A real API usually needs to know who is calling, and there are two common ways to tell it.

- **The session cookie.** When the only client is JavaScript on pages of the same site, nothing new is needed. The browser sends the session cookie of Chapter 5 with the requests that a script makes to its own site, so the session middleware and `requireLogin` protect API routes exactly as they protect pages. The one difference is the answer to a visitor who is not logged in: a redirect to a login page is of no use to a script, so an API answers `401 Unauthorized` with a JSON error instead.
- **A token.** Other programs — a mobile app, a script, another company's server — have no browser and no login form. They are given a long random secret, an *API key* or *bearer token*, and send it with every request in a header: `Authorization: Bearer 3f9a...`. The server looks the token up, much as it looks up a session id, to find whose it is and what it may do. Like a password, a token is stored on the server only as a hash, is sent only over HTTPS, and can be revoked.

Cookies suit browsers because the browser stores and sends them by itself; tokens suit programs because a header is easy to set and is never sent anywhere automatically. The exercises of this chapter leave their APIs open, so that you can concentrate on the requests and the answers.

> **Trying an API.** An API without pages is tested with automated tests, and by hand with tools that send HTTP requests. `curl` does it from the command line:
>
> ```
> $ curl -i http://localhost:8080/books
> $ curl -i -X POST -H "Content-Type: application/json" -d '{"name": "Dune"}' http://localhost:8080/books
> $ curl -i -X DELETE http://localhost:8080/books/1
> ```
>
> `-i` shows the status line and the headers, `-X` sets the method, `-H` adds a header and `-d` sends a body. (In PowerShell, quote the JSON as `'{\"name\": \"Dune\"}'`, or use `Invoke-RestMethod`.) Graphical tools such as Postman, Insomnia and Bruno keep collections of requests, and editors such as VS Code and GoLand can send requests written in `.http` files.

### Changing resources and long lists

Two things that the book API leaves out come up in almost every real API.

**Changing a resource.** The table at the beginning of this section has `PUT /books/{id}`, which *replaces* the book: the body contains the whole new representation, and a field that is missing from it is set to its empty value. A handler for it looks like `createBook` with two differences: the id comes from the path, and the answer is `200 OK` with the changed book — or `404` if there is no such book. When clients want to change only some fields, APIs offer `PATCH /books/{id}` as well, whose body contains just the fields to change. PATCH is harder to implement than it looks, because the handler must tell a field that was left out from a field that was sent as empty; pointer fields in the input struct (`Name *string`), which stay `nil` when the field is absent, are the usual tool.

**Long lists.** `GET /books` returns every book, which stops being reasonable at a few thousand. APIs split long lists into pages with query parameters, just like the pages of Section 3.4: `GET /books?page=2&size=50`, with an upper limit on `size` that the server enforces. The answer then needs to tell the client whether there is more, for example by wrapping the list in an object such as `{"items": [...], "page": 2, "total": 1234}`.

### Exercise 6.7: Score Service

*Template: `exercises/part06/06_07_ScoreService`*

In this exercise you build a game score service with a REST API for games and their scores. **All input and output is JSON.** The starter code contains the types `Game` and `Score` with their JSON tags, repositories for both, and the helpers `writeJSON`, `writeError` and `readJSON` in `json.go`. Register the routes and write the handlers in `routes.go`.

**Part 1: games.**

- `POST /games` with a body such as `{"name": "Tetris"}` creates a game and answers `201 Created` with the game (including its id), and a `Location` header with the address of the new game, such as `/games/Tetris`. Use `url.PathEscape` for the name, since names can contain spaces. A body that is not JSON, or that has a field other than `name`, is answered with `400 Bad Request` — `readJSON` returns an error for both. A missing or empty name is answered with `422 Unprocessable Content`. A name that is already taken is answered with `409 Conflict`: `gameRepository.Create` returns the error `errDuplicate` (in `games.go`) for it, which you can recognise with `errors.Is`.
- `GET /games` returns all games as an array — an empty array `[]` when there are none.
- `GET /games/{name}` returns one game, found by its name, with `200 OK`.
- `DELETE /games/{name}` deletes the game (and with it, its scores) and answers `200 OK` with the deleted game.

**Part 2: scores.** Every score belongs to a game and has the points and the nickname of the player.

- `POST /games/{name}/scores` with a body such as `{"nickname": "ada", "points": 9001}` creates a score for the game and answers `201 Created` with the score. Points that are not a number, or an extra field, are answered with `400` (again, `readJSON` reports both); a missing or empty nickname with `422`.
- `GET /games/{name}/scores` lists the scores of the game — `[]` if it has none.
- `GET /games/{name}/scores/{id}` returns one score of the game, with `200 OK`.
- `DELETE /games/{name}/scores/{id}` deletes the score and answers `200 OK` with it.

Requests about a game that does not exist, or a score that does not exist *in that game*, are answered with `404 Not Found` — and so is a score `{id}` that is not a number, since it cannot name any score. Every error that your handlers report is answered with a JSON object such as `{"error": "no such game"}`. (The router's own answers for an unknown path or a wrong method stay as plain text; that is fine in this exercise.) The tests read the answers as JSON, so it does not matter whether you write them with `writeJSON` or with an encoder of your own.

This is a longer exercise: plan about twice the time of the others.

### Using other services

Our applications can use other services' APIs, too. Go's `net/http` package contains an HTTP client as well as a server, and with `encoding/json`, fetching data from an API takes a few lines. We did exactly this in the jokes exercise of Chapter 4; here are the pieces once more:

```go
type bookClient struct {
	client  *http.Client
	baseURL string
}

func (c *bookClient) Book(ctx context.Context, id int64) (Book, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/books/%d", c.baseURL, id), nil)
	if err != nil {
		return Book{}, err
	}
	request.Header.Set("Accept", "application/json")

	response, err := c.client.Do(request)
	if err != nil {
		return Book{}, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return Book{}, fmt.Errorf("book service answered %s", response.Status)
	}

	var book Book
	err = json.NewDecoder(response.Body).Decode(&book)
	return book, err
}
```

A few habits make such code robust:

- **Set a timeout.** The default `http.Client` waits forever. Create one with `&http.Client{Timeout: 5 * time.Second}`, and pass the request's context with `NewRequestWithContext`, so that the outgoing call is cancelled if the user's request is.
- **Check the status code.** `client.Do` returns an error only when no response arrived at all. A `404` or a `500` is a successful HTTP exchange that your code must check for itself.
- **Close the body.** Always `defer response.Body.Close()`, or the connection cannot be reused.
- **Wrap the API in a type of its own.** The rest of the application then depends on `bookClient` — or better, a small interface — rather than on URLs and JSON, and the tests can replace it with a fake, as in Chapter 4.

Sending data works the same way: encode the body with `json.Marshal`, create a request with `http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))`, and set the header `Content-Type: application/json`.

### The Richardson Maturity Model

Martin Fowler's article on the [Richardson Maturity Model](https://martinfowler.com/articles/richardsonMaturityModel.html) describes the maturity of REST APIs in levels:

- **Level 0** uses HTTP only as a transport for messages. A single address receives every request, and the content of the request decides what happens. This is not considered REST.
- **Level 1** introduces *resources*: separate addresses for separate things, such as `/books` and `/books/2`.
- **Level 2** uses HTTP methods and status codes as intended: GET to fetch, POST, PUT and DELETE to change, `201` when something is created, and so on. The important distinction is between requests that change data and requests that do not. Most APIs — including the one of Exercise 6.7 — are at this level.
- **Level 3** adds *hypermedia controls* ([HATEOAS](https://en.wikipedia.org/wiki/HATEOAS)): responses contain links to related resources and possible next actions, so that a client can discover the API by following links.

Fowler sums up the levels like this: level 1 handles complexity by dividing a large service into resources, level 2 removes unnecessary variation with a standard set of verbs, and level 3 makes the API discoverable. Fielding considers only level 3 to be real REST.

That said, a level 3 API is not automatically better than a level 2 one. An API can be poor at any level — and sometimes an application does not need an API at all. What the users of the API need decides what is worth building.

> **Generating APIs.** Writing every handler by hand is not the only way. A popular approach in Go is to describe the API in an [OpenAPI](https://www.openapis.org/) document, and generate Go code — types, routing and request parsing — from it with a tool such as [oapi-codegen](https://github.com/oapi-codegen/oapi-codegen). The same document produces documentation and client libraries in other languages.

> **Open data.** The web is full of open APIs waiting to be used. Collections can be found at, for example, [data.europa.eu](https://data.europa.eu/) for European public sector data, national open data portals such as [avoindata.fi](https://avoindata.suomi.fi/) in Finland, and the community-maintained [public-apis](https://github.com/public-apis/public-apis) list on GitHub.

## 6.5 Summary

In this chapter we built pages from reusable parts with `define` and `template`, passed parameters to them, and saw how layouts with `block` work. We styled pages with CSS, served our own stylesheet as a static file, and used Bootstrap's grid and components — keeping in mind what loading files from a CDN means for privacy and security. We bound form data into structs with a small reflection-based helper, wrote validation rules as plain Go code, counted characters rather than bytes, and showed the form again with the user's input and error messages and the status 422. Finally, we built a JSON REST API with `encoding/json`, method patterns and meaningful status codes, used other services' APIs with Go's HTTP client, and looked at the Richardson Maturity Model.

In the last chapter we look at what happens in the browser: JavaScript and how it talks to our APIs, the security of web applications, how applications scale to many users, and how Go's concurrency helps.

Before moving on, take a moment to reflect. Pick a service you use and think about what its API might look like: which resources, which addresses, which methods? Then write a question that would test whether another reader has understood why validation in the browser does not replace validation on the server, and answer it yourself.
