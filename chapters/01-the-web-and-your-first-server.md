# The Web and Your First Go Server

After this chapter you will know, in broad terms, how the Internet works. You will be able to explain what URIs, DNS, HTTP and HTML are, and to name the parts of a URI called the *path* and the *query parameters*. You will know the two most important methods of the HTTP protocol, GET and POST, and recognise common requests and responses. You will understand the client–server model. You will write a simple browser and a simple server in Go using nothing but network connections, and then take your first steps with Go's `net/http` package by writing several web applications that answer requests.

Plan about a week for this chapter.

## 1.1 The Building Blocks of the Internet

> **Learning objectives**
>
> - You know in broad terms how the Internet works.
> - You can explain what a URI, DNS, HTTP and HTML are.
> - You can explain what the *path* and the *query parameters* of an address are.
> - You know the basic structure of GET and POST requests at the level of the HTTP protocol.
> - You recognise the parts of an HTTP response sent by a server.

The Internet as we use it through a browser rests on three pillars:

1. **Addresses.** Services, servers and resources are identified with text addresses (URIs, *Uniform Resource Identifiers*), and a service called DNS (*Domain Name System*) turns the human-friendly names in these addresses into network addresses.
2. **A protocol.** Browsers and servers exchange messages in an agreed format, HTTP (*HyperText Transfer Protocol*).
3. **A document language.** The documents themselves are written in a shared language, HTML (*HyperText Markup Language*).

Underneath these three lie the network itself and its protocols, such as TCP and IP. Those are the subject of a computer networks course; in this book we only need to know that they deliver bytes from one computer to another.

Even fetching a simple web page involves many steps. When you type an address into the browser's address bar and press Enter, roughly the following happens:

1. You type an address (a URI, also called a URL) into the address bar.
2. If the address contains a name such as `mooc.fi`, the browser asks a DNS server for the IP address that corresponds to the name.
3. The browser opens a connection to the server at that IP address and sends it an HTTP request.
4. The server receives the request and processes it. If the requested resource — for example an HTML page — exists, the server sends it back. If it does not, the server sends an error message.
5. The browser receives the server's response.
6. The browser processes the response. If it is an HTML page, the browser reads through it element by element and notices the other resources the page needs: images, stylesheets, JavaScript files and so on. Parts of the page can already be shown at this point.
7. The browser fetches each of those resources with its own HTTP request.
8. When the page and all its resources have been fetched and processed, the page is fully loaded.

Let us look at the terms in this list more closely.

### URIs and DNS: addresses and how they are resolved

A resource on the web is identified by its address. The address — a URI, or in everyday language a URL (*Uniform Resource Locator*) — contains both the name of the resource and its location, so that the right server and the right resource on it can be found among all the machines on the network.

The word *resource* dates from a time when web pages were mostly static documents, but today it means anything that can be fetched over the web: a page, an image, the result of a search, a piece of JSON data. The beginning of a URI looks like this:

```
protocol://host:port/
```

- `protocol`: the protocol used for the request, for example `http` or `https`. (The standard calls this part the *scheme*.)
- `host`: the computer to connect to. It can be an IP address or a name such as `mooc.fi` or `www.helsinki.fi`.
- `port`: if the port is left out, the request goes to the protocol's default port — 80 for HTTP and 443 for encrypted HTTP, that is, HTTPS.

After the host and port, an address can contain a path to the document, query parameters and an anchor. All of these, like the port, are optional:

```
path/document.extension?parameter=value&another=value#anchor
```

- `path`: the path to the resource on the server, for example `/en/news` in `https://www.helsinki.fi/en/news`.
- `document` and `.extension`: the resource and its file type, for example `list.pdf`. Modern web applications often leave these out, and the path alone identifies the resource.
- `parameter=value`: the *query parameters* — key–value pairs after the question mark that give the server extra information, for example a search term. Each key is separated from its value with `=`, and the pairs are separated from each other with `&`.
- `anchor`: tells the browser which part of the document to scroll to. The anchor is never sent to the server; the browser handles it on its own.

Together these identify the protocol, the computer and the resource on that computer.

When you type an address into the browser and press Enter, the browser makes a request to that address. Names are only for humans, so the browser first translates the name into an IP address. If the computer already knows the IP address — because it has looked it up recently — the browser can connect straight away. Otherwise it first asks a [DNS](https://en.wikipedia.org/wiki/Domain_Name_System) server, whose job is to turn names into IP addresses. You can ask DNS yourself with the `nslookup` command, which exists on Linux, macOS and Windows:

```
$ nslookup example.com
...
Name:    example.com
Address: 203.0.113.10
```

(The address you see will differ: large sites have many addresses, and they change over time. The documentation address `203.0.113.10` stands for "some address" throughout this book.)

IP addresses identify computers and make it possible to find them across the network. In practice, the browser opens a TCP connection to the computer at the IP address and speaks HTTP over it. HTTP is an *application layer* protocol; TCP is a *transport layer* protocol whose job is to make sure that the bytes arrive, in order. The browser does not talk to the server software "directly": the messages usually pass through several routers and other machines on the way.

### HTTP: how browsers and servers talk

HTTP is the protocol that web servers and browsers use to communicate. It follows the client–server model with a *request–response* pattern: for every request there is exactly one response. Each request is handled as a separate unit, and two consecutive requests from the same user are not automatically connected to each other. (Chapter 5 shows how web applications connect them anyway.)

In practice, an HTTP client — from now on, a *browser*, although it can be any program — sends a message to a server, which sends back a response that follows the HTTP protocol. There are three major versions of HTTP in use today. HTTP/1.1 is the oldest still in wide use, and it is also the simplest: its messages are plain text, so you can read and write them by hand. Its current specification is [RFC 9112](https://www.rfc-editor.org/rfc/rfc9112), and the meaning of methods, status codes and headers, shared by all versions, is specified in [RFC 9110](https://www.rfc-editor.org/rfc/rfc9110). We study HTTP/1.1 in this chapter; the newer versions are discussed at the end of this section.

#### The structure of an HTTP message: the request

HTTP/1.1 messages are text. A message consists of a *start line*, a set of *header* lines, an empty line and an optional *body*. Not every message has a body — for example, a response that only redirects the browser elsewhere usually does not. The empty line marks the end of the headers.

The first line of a message sent to the server — a *request* — contains the request method, the path of the requested resource and the HTTP version:

```
METHOD /PATH_TO_RESOURCE HTTP/version
header-1: value
header-2: value

optional body
```

The method tells the server what kind of request this is (for example `GET` or `POST`). The path tells where the resource is on the server, and it can contain the path, document and extension, and query parameters of the URI (for example `/news/index.html?limit=10`). The version tells which version of HTTP the client speaks (for example `HTTP/1.1`).

Here is the simplest possible request, in the format of the old HTTP/1.0: a single line and the empty line that ends it. Notice that by the time this message is sent, the connection to the server has already been opened: HTTP has nothing to do with opening connections.

```
GET /index.html HTTP/1.0

```

HTTP/1.0 is hardly used any more. Its successor, HTTP/1.1, makes it possible to run several servers behind one IP address, a technique called *virtual hosting*. The computer listening at the address may run several web sites itself, or it may act as a router that forwards each request to a machine inside, for example, a company's internal network.

Because one IP address can serve many sites, the path alone is not enough to find the right resource: it could belong to any of the sites. In HTTP/1.1, every request must therefore include a `Host` header that names the site:

```
GET /index.html HTTP/1.1
Host: www.example.com

```

When you visit an address by its name, the browser sends the name in the `Host` header, and the server at the IP address uses it to decide which site should answer.

> **A name finds an IP address, but an IP address may serve many sites.** If you look up a big news site with `nslookup` and type the resulting IP address straight into the browser, you will usually not get the news site. The address belongs to a *content delivery network* such as Amazon CloudFront, Cloudflare or Akamai: a service with machines all over the world that serves thousands of sites from the same addresses and spreads the load of popular sites over many computers. Without the `Host` header, the machine does not know which of its sites you want.

#### The structure of an HTTP message: the response

Every request that reaches a server gets some kind of response. (If the name in the address has no IP address in DNS, the request never gets that far, and the browser reports that it cannot find the server.)

The first line of a response contains the HTTP version, a *status code* and a short *reason phrase* that explains the code. Then come the headers, an empty line and an optional body:

```
HTTP/version status-code reason
header-1: value
header-2: value

optional body
```

For example:

```
HTTP/1.1 200 OK
Date: Thu, 26 Nov 2026 09:12:45 GMT
Server: nginx
Content-Length: 973
Content-Type: text/html; charset=utf-8

... body ...
```

When a server receives a request for a resource, it does whatever the request requires and finally sends a response. The browser first checks the status code — usually `200` (OK) — and then decides what to do with the response: for example, show the page in the body to the user.

#### HTTP status codes

A status code describes the outcome of the request with three digits. With status codes, the server reports problems or asks the client to do something more. The most common code is `200`, which says that everything went fine. The codes are divided into five classes by their first digit:

- `1xx`: informational (for example `100 Continue`)
- `2xx`: success (for example `200 OK`, `201 Created`)
- `3xx`: the client must do something more, usually go elsewhere (for example `301 Moved Permanently`, `302 Found`, or `304 Not Modified`, which means "use the copy in your cache")
- `4xx`: a problem with the request (for example `400 Bad Request`, `401 Unauthorized`, `403 Forbidden`, `404 Not Found`)
- `5xx`: a problem on the server (for example `500 Internal Server Error`)

Go's `net/http` package has a named constant for each code — `http.StatusOK`, `http.StatusNotFound` and so on — and you will use them a lot. A list of nearly all status codes can be found at [https://en.wikipedia.org/wiki/List_of_HTTP_status_codes](https://en.wikipedia.org/wiki/List_of_HTTP_status_codes).

#### Watching HTTP traffic yourself

You do not need a browser to make HTTP requests. The command-line tool `curl` is available on Linux and macOS and is included in Windows 10 and 11 (in PowerShell, type `curl.exe`, because plain `curl` is an alias for a different command). With the `-v` (*verbose*) flag, `curl` prints the request it sends, with lines starting with `>`, and the response headers it receives, with lines starting with `<`:

```
$ curl -v http://example.com/
*   Trying 203.0.113.10:80...
* Connected to example.com (203.0.113.10) port 80
> GET / HTTP/1.1
> Host: example.com
> User-Agent: curl/8.11.1
> Accept: */*
>
< HTTP/1.1 200 OK
< Content-Type: text/html
< Content-Length: 1256
< ...
<
<!doctype html>
<html>
<head>
    <title>Example Domain</title>
...
```

`curl` wrote a perfectly ordinary HTTP/1.1 request — method, path, version, `Host` header, two more headers and an empty line — and printed the response.

If you want to type the request yourself, you need a program that opens a TCP connection and passes your keystrokes through. On Linux and macOS, `nc` (*netcat*) does that; the classic tool for the job, `telnet`, works too where it is installed:

```
$ nc example.com 80
GET / HTTP/1.1
Host: example.com

HTTP/1.1 200 OK
Content-Type: text/html
...
```

Remember to end the request with an empty line: press Enter twice after the last header. If the server closes the connection before you have finished typing, write the request in a text editor and paste it in.

Many sites will answer such a request with a redirect instead of a page:

```
HTTP/1.1 301 Moved Permanently
Location: https://www.example.org/
Content-Length: 0
```

With a `301` status and a `Location` header, the server says that the content must be fetched elsewhere — here, over HTTPS. HTTPS traffic is encrypted, so you cannot type it by hand, but `openssl s_client -connect www.example.org:443` opens an encrypted connection and lets you type the plain-text request into it. If you have neither `nc` nor `openssl` at hand, do not worry: in Section 1.2 you write a small Go program that does the same job.

> **Browser developer tools.** Every modern browser includes developer tools; open them with F12 (or Cmd+Option+I on a Mac). On the **Network** tab you can see every request the browser makes, with its headers, its response and the time it took. Open the Network tab and reload a news site: a single page view causes dozens or even hundreds of requests, one for every image, stylesheet, script and font.

#### HTTP request methods

HTTP defines several request methods, of which `GET` and `POST` are by far the most used. A method sets rules and recommendations for how the message is built and how the server should process it.

**Fetching data: GET.** The GET method is used to fetch resources: when you type an address into the address bar and press Enter, the browser makes a GET request. A GET request needs no headers besides the `Host` header that HTTP/1.1 requires. Any query parameters are sent as part of the path:

```
GET /page.html?parameter=value HTTP/1.1
Host: server.example.com

```

**Sending data: POST.** The POST method is used to send data to the server. In practice, the difference to GET is that the parameters of a POST request travel in the request *body*. The headers describe the type and length of the body. Because the body can contain anything, POST requests can also carry images, videos and other files to the server.

```
POST /page.html HTTP/1.1
Host: server.example.com
Content-Type: application/x-www-form-urlencoded
Content-Length: 15

parameter=value
```

**Other methods.** Fetching a page or an image is practically always a GET request, and sending data through a form a POST request. HTTP defines other methods too, and they are used especially by programs that talk to servers (Chapter 6 makes heavy use of them):

- `PUT` asks the server to store or replace the resource at the path.
- `PATCH` asks the server to change part of a resource.
- `DELETE` asks the server to delete the resource.
- `HEAD` asks for the headers that a GET request would return, without the body.
- `OPTIONS` asks which methods and options the resource supports.

> **HTTP/2 and HTTP/3.** A web page consists of many resources, so fetching it takes many requests. HTTP/1.1 can reuse one connection for several requests one after another (*persistent connections*), but it cannot send them at the same time over one connection, so browsers open several connections in parallel. [HTTP/2](https://www.rfc-editor.org/rfc/rfc9113) (2015, revised 2022) solves this with *multiplexing*: many requests and responses travel over a single connection at the same time, in a compact binary format instead of text. HTTP/2 also introduced *server push*, which let a server send resources before the browser asked for them, but it saw little use and major browsers have since removed it. [HTTP/3](https://www.rfc-editor.org/rfc/rfc9114) (2022) keeps the ideas of HTTP/2 but replaces TCP with QUIC, a protocol built on UDP. QUIC still delivers the data reliably, but because it handles each stream separately, one lost packet no longer holds up all the other requests on the connection, and opening an encrypted connection takes fewer round trips. Today most browser traffic to large sites uses HTTP/2 or HTTP/3.
>
> All versions share the same *meaning*: methods, paths, status codes and headers work the same way. That is why we can study HTTP/1.1, whose text messages we can read, and know that everything carries over. The work of speaking the newer versions is done by the server software — for Go programs, by the `net/http` package, which supports HTTP/2 out of the box when the connection is encrypted.

### HTML: the shared document language

HTML is a markup language for describing the structure of a document: its text and its links to other documents. HTML consists of *elements*, which can be nested inside each other and placed one after another. A browser uses the elements as instructions for structuring the document and showing it to the user. An element is opened with a *tag* that starts with `<`, contains the name of the element and ends with `>`, for example `<p>`, and closed with a tag that has a slash after the `<`, for example `</p>`.

You can think of an HTML document as a tree. The root is the `<html>` element, and its children are `<head>` and `<body>`. Some elements never have content, such as `<meta>`, `<img>` and `<br>`; they have no closing tag.

The HTML standard is a "living standard" maintained by the WHATWG and updated continuously; you can read it at [https://html.spec.whatwg.org/](https://html.spec.whatwg.org/). For learning, the [MDN Web Docs](https://developer.mozilla.org/en-US/docs/Web/HTML) are friendlier.

```html
<!DOCTYPE html>
<html lang="en">
  <head>
    <meta charset="UTF-8">
    <title>Title shown in the browser tab</title>
  </head>
  <body>
    <p>
      Text inside a paragraph element, the paragraph inside the
      body element, the body inside the html element. The content
      of an element can span several lines.
    </p>
  </body>
</html>
```

The document above starts with a declaration of the document type (`<!DOCTYPE html>`), followed by the `<html>` element. Inside it are the head (`<head>`, containing the page title in `<title>`) and the body (`<body>`).

Elements can have *attributes* with values. Above, the `html` element has the attribute `lang`, which tells the language of the document. The head contains a `meta` element that gives the browser a hint: "this document uses the UTF-8 character encoding". Every document should have one.

Modern web pages contain much more than a tree of HTML elements. Linked resources such as images and stylesheets shape how a page looks, and scripts that run in the browser, written in JavaScript, have made the web an application platform. We return to stylesheets in Chapter 6 and to JavaScript in Chapter 7. But underneath, it is still the same three pillars: an address, an HTTP request and response, and an HTML document.

## 1.2 How a Web Server Works

> **Learning objectives**
>
> - You can explain the client–server model.
> - You know in broad terms how web servers and browsers work.
> - You can write a simple server and a simple browser in Go.

In this section we look at how web servers and browsers work. Web servers typically follow the client–server model, and servers and browsers talk to each other in HTTP. We also look at the tools Go offers for connecting to a server and for writing one.

### The client–server model

In the *client–server model*, clients use services offered by a server. The client and the server usually communicate over a network and run on different computers, often in different places. The server offers one or more services, which users reach through a client — on the web, the browser.

The browser shows the user interface of the application. The user does not need to know that all the data they see is not on their own computer: when the user does something, the browser asks the server for the data it needs. It is typical of the model that the server sends only what the client asks for, keeping the amount of data on the move small.

The client–server model makes distributed software possible: the users of a browser can be anywhere on the globe, while the server sits in one place — or, for a large service, in many places at once.

### Connecting to a server in Go

From a programmer's point of view, a network connection is much like a file: you can write to it and read from it. The difference is that the data you read does not come from a disk but from the program at the other end of the connection.

In Go, a connection to another computer is opened with the function [`net.Dial`](https://pkg.go.dev/net#Dial). It returns a [`net.Conn`](https://pkg.go.dev/net#Conn), which is both an `io.Writer` and an `io.Reader`. Everything in Go that writes to an `io.Writer` can therefore write to the network — `fmt.Fprintf`, for example — and everything that reads from an `io.Reader` can read from it.

```go
package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"os"
)

func main() {
	host := "example.com"

	// open a TCP connection to port 80 of the host
	conn, err := net.Dial("tcp", host+":80")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	// send the request to the server
	fmt.Fprintf(conn, "GET / HTTP/1.1\r\nHost: %s\r\nConnection: close\r\n\r\n", host)

	// copy everything the server sends to the screen
	if _, err := io.Copy(os.Stdout, conn); err != nil {
		log.Fatal(err)
	}
}
```

The program looks up the address of `example.com`, opens a connection to port 80 of that server and sends it the following message:

```
GET / HTTP/1.1
Host: example.com
Connection: close

```

Then it prints the server's response. Three details deserve attention.

- **Line endings.** HTTP lines end with a carriage return and a line feed, written `\r\n` in Go strings. Many servers also accept a bare `\n`, but you should not rely on it.
- **`Connection: close`.** HTTP/1.1 keeps connections open by default, so that the client can send another request over the same connection. `io.Copy` reads until the connection ends, so without this header our program would sit waiting until the server got tired of the idle connection — which can take a minute. The `Connection: close` header asks the server to close the connection after the response.
- **`defer conn.Close()`.** A connection uses resources on both computers. Closing it when the function returns is a good habit.

The documentation of the [`net`](https://pkg.go.dev/net) package describes connections in more detail.

### Exercise 1.1: Hello Browser!

*Template: `exercises/part01/01_01_HelloBrowser`*

The template contains a `main` function that calls `run(os.Stdin, os.Stdout)`. Implement `run`: it asks the user for an address, sends a request for the root path `/` to that address and prints the response. The user may type a host name, such as `example.com`, in which case port 80 is used, or a host and a port, such as `localhost:8080`. The function [`net.SplitHostPort`](https://pkg.go.dev/net#SplitHostPort) returns an error when the address has no port, which tells you which case you have.

Send the same kind of request as the example above: an HTTP/1.1 `GET` request with the headers `Host` and `Connection: close`. Without `Connection: close` the server keeps the connection open and your program never finishes reading.

Read the input from the `in` parameter (for example with `bufio.NewScanner(in)`) and write all output to `out`, not directly to `os.Stdout`. The tests feed the program their own input and examine its output.

Below is an example of how the program works. The user typed `example.com`. Print the two banners and the prompt as in the example: the tests look for the texts `THE INTERNETS!`, `Where to?` and `RESPONSE` in the output, and for the response that follows them.

```
================
 THE INTERNETS!
================
Where to? example.com

==========
 RESPONSE
==========
HTTP/1.1 200 OK
Content-Type: text/html
... more headers ...

<!doctype html>
<html>
<head>
    <title>Example Domain</title>
...
```

If the connection cannot be opened — for example, because the address does not exist or nothing is listening on the port — `run` must return the error.

### A server in Go

A server works much like the client above. The difference is that instead of connecting to another computer, the server *listens* on a port of its own computer and waits for others to connect. In Go, you start listening with [`net.Listen`](https://pkg.go.dev/net#Listen), which returns a [`net.Listener`](https://pkg.go.dev/net#Listener). When another computer connects, the listener's `Accept` method returns a `net.Conn` for talking to it — the same type the client got from `net.Dial`.

A web server typically first reads the request and then writes a response. Below is a simple server that handles a single request and then stops.

```go
package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
)

func main() {
	// listen on port 8080 of this computer
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	// wait until someone connects
	conn, err := listener.Accept()
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	// read the request line, for example "GET /hello HTTP/1.1"
	reader := bufio.NewReader(conn)
	requestLine, err := reader.ReadString('\n')
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print("Request: ", requestLine)

	// read the headers: they end with an empty line
	for {
		line, err := reader.ReadString('\n')
		if err != nil || line == "\r\n" || line == "\n" {
			break
		}
	}

	// write the response
	fmt.Fprint(conn, "HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\n\r\nHello from Go!\n")
}
```

The `Accept` method *blocks*: when it is called, the program stops and waits until somebody connects. Only then does `Accept` return the connection that the server uses to talk to the client.

Try the program on your own computer. It starts a server that listens on port 8080 of your computer. Make an HTTP request to it by opening the address `http://localhost:8080` in your browser. The name `localhost` always means "this computer".

> **Ports.** If the server does not start, there are a few possible reasons: (1) a firewall or other security software does not allow the program to open the port, (2) the port is already in use — another program, perhaps an earlier copy of your server that is still running, is listening on it — or (3) your user account is not allowed to open the port. A computer has ports 0–65535, and some systems — Linux by default, for example — let only an administrator listen on the ports below 1024. That is one reason why development servers use ports such as 8080 instead of 80. You can read more about ports on [Wikipedia](https://en.wikipedia.org/wiki/Port_(computer_networking)).

A real server must keep answering requests, one after another. A loop takes care of that:

```go
listener, err := net.Listen("tcp", ":8080")
if err != nil {
	log.Fatal(err)
}

for {
	// wait for the next connection
	conn, err := listener.Accept()
	if err != nil {
		log.Fatal(err)
	}

	// read the request ...
	// write the response ...

	conn.Close()
}
```

A server like this handles one request at a time: while it is busy with one client, the others wait. Real web servers handle many requests simultaneously. In many languages that requires threads or a complex event-driven design, but Go has a lightweight building block for it built into the language: the *goroutine*. Writing `go handle(conn)` instead of `handle(conn)` runs the function in a new goroutine and immediately continues the loop to wait for the next connection. Go's own HTTP server does exactly this, running every connection in its own goroutine. We take a closer look at goroutines in Section 7.4; until then, the servers we write ourselves handle one connection at a time.

### Exercise 1.2: Hello Server!

*Template: `exercises/part01/01_02_HelloServer`*

Write a web server. The template's `main.go` reads the file `index.html`, starts listening on port 8080 and calls the function `serve` in `server.go`, passing it the listener and the contents of the page. Implement `serve`.

`serve` accepts connections one after another. For each connection, it reads the request line and the header lines up to the empty line that ends them. Reading the whole request before answering matters: if a server closes a connection while unread data is still waiting in it, the client may receive an error instead of the response.

- If the requested path is `/quit`, close the connection and return `nil` from `serve`. The server stops.
- Otherwise, respond with the status code 200 and the contents of the page as the body, and close the connection. Include the headers `Content-Type: text/html; charset=utf-8` and `Content-Length`, whose value is the length of the body in bytes.

The path is the second field of the request line; `strings.Fields` splits a line into fields.

Do not stop the server with `os.Exit` or `log.Fatal`, now or in later exercises: return from `serve` instead. `os.Exit` ends the whole program immediately — including the tests that are running it.

Start the server with `go run .` and open `http://localhost:8080` in your browser to see the page. Then open `http://localhost:8080/quit` to stop it.

### Exercise 1.3: Hello Redirect Loop!

*Template: `exercises/part01/01_03_HelloRedirectLoop`*

Write another web server that listens on port 8080. Implement the function `serve` in `server.go`.

- If the requested path is `/quit`, the server stops: `serve` returns `nil`.
- Otherwise, the server answers every request with a status code that says the resource has moved (`302`), and with the server's own address, `http://localhost:8080`, in the `Location` header. The response must follow the HTTP protocol:

```
HTTP/1.1 302 Found
Location: http://localhost:8080
Content-Length: 0

```

While you are at it, find out how many requests your browser makes to the server before it realises that something is wrong. (Add a line to your server that prints each request line, and count.)

### From sockets to web applications

In this section we looked at how browsers and servers work, and wrote a simple browser and a simple server ourselves. From now on we assume that we have a browser, and we leave the low-level details of the protocol to a ready-made server: the one in Go's standard library. With a reliable browser and server in place, we can concentrate on what makes each application unique — its logic.

## 1.3 Web Applications with net/http

> **Learning objectives**
>
> - You know what the `net/http` package offers for building web applications.
> - You can explain what *inversion of control* means, and where it appears in a Go web application.
> - You can write a web application in Go that responds to requests.

Many languages build web applications on top of a large framework: Java has Spring, Python has Django, Ruby has Rails. Go is different. Its standard library contains the [`net/http`](https://pkg.go.dev/net/http) package, which provides a complete HTTP server — the same one that runs large production services — together with a *request router* that decides which code handles which request. Much of building a web application consists of using these library functions to define (1) which addresses the application answers to and (2) what it does with each request. The server itself, with all the details of HTTP/1.1 and HTTP/2, comes for free.

There are many third-party routers and frameworks for Go, and they can be useful in large projects. This book does not use them. The standard library is enough for everything the book covers, and it lets you see how every part works.

### Inversion of control

Before we write our first application, one idea that appears in all web programming — whatever the language — deserves a name.

**Inversion of control** is a principle found in frameworks and libraries: the responsibility for running the program, and for deciding when its parts are called, moves from the programmer to the framework. A program that reads input and prints output is in control: it decides what happens next. A web application is not. It waits, and whenever a request arrives, the server calls the right piece of the application's code. You write the pieces and tell the server about them; the server decides when they run. This is sometimes called the *Hollywood principle*: "don't call us, we'll call you". It means you do not have to deal with every detail yourself — but understanding how your program runs also requires some understanding of how the server works.

Large frameworks take the idea further and also create the application's objects and connect them to each other. Go programs do that part by hand, in plain code, and Section 2.3 gives the technique its name — *dependency injection* — when our applications get their first real dependency, a database.

You can read more about the idea in Martin Fowler's article [Inversion of Control Containers and the Dependency Injection pattern](https://martinfowler.com/articles/injection.html).

### Creating a Go project

A Go program lives in a *module*: a directory with a `go.mod` file that names the module and the Go version it needs. A new module is created with `go mod init`:

```
$ mkdir hello-web
$ cd hello-web
$ go mod init hello-web
go: creating new go.mod: module hello-web
```

Then write your code in `.go` files in the directory, and run the program with `go run .`. The `.` means "the package in this directory". When the program needs third-party packages, `go get` downloads them and records them in `go.mod`; for now, the standard library is all we need.

The exercise templates of this book are already set up: they all belong to one module, `exercises/go.mod`, so you can go straight to the code.

### The first web application

The first web application may look a little complicated at first. Here is an application that starts a server and answers every request with the text "Hello, world!":

```go
package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Hello, world!")
	})

	log.Println("Listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
```

Save it as `main.go` in your module, start it with `go run .`, and open `http://localhost:8080` in your browser. Let us go through the program piece by piece.

`http.NewServeMux()` creates a *request multiplexer* — a router. A `ServeMux` holds a list of *patterns*, each connected to a *handler*, and for every incoming request it finds the pattern that matches best and calls its handler.

`mux.HandleFunc` registers a handler. Its first argument is the pattern, `"GET /"`, which consists of an HTTP method and a path. The path `/` is special: it matches *every* path, so this handler handles all GET requests. (GET patterns also match HEAD requests; the server leaves out the body automatically.)

The second argument is the handler function itself. Every handler function has the same two parameters:

- `w http.ResponseWriter` is where the handler writes its response. It is an `io.Writer`, so `fmt.Fprint(w, ...)` writes text into the response body.
- `r *http.Request` describes the request: its method, its URL, its headers, its body and more.

Notice that the handler does not set a status code or any headers. If a handler writes a body without choosing a status, the server sends `200 OK`. It also looks at the beginning of the body to guess a `Content-Type` — here `text/plain; charset=utf-8` — and fills in the `Content-Length` and `Date` headers.

`http.ListenAndServe(":8080", mux)` starts the server on port 8080 and passes every request to `mux`. It only returns if something goes wrong — for example, if the port is already taken — so we pass its error to `log.Fatal`, which prints the error and ends the program.

This is inversion of control in action. Our code never reads from a connection or writes HTTP by hand, and `main` never calls the handler function. We only told the server *what* to do; the server decides *when*.

> **Handlers are interfaces.** Behind `HandleFunc` is one of the most important interfaces in Go:
>
> ```go
> type Handler interface {
> 	ServeHTTP(ResponseWriter, *Request)
> }
> ```
>
> Anything with a `ServeHTTP` method is a handler. A `ServeMux` is a handler too: its `ServeHTTP` method finds the right handler for the request and calls *its* `ServeHTTP`. That is why `ListenAndServe` accepts the mux. `HandleFunc` simply wraps a plain function into the type `http.HandlerFunc`, whose `ServeHTTP` method calls the function. You will see later how this simple interface makes it possible to stack handlers on top of each other.

As applications grow, it pays to separate starting the server from defining what the application does. The exercise templates of this book are split into two files. `main.go` starts the server:

```go
package main

import (
	"log"
	"net/http"
)

func main() {
	log.Println("Listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", routes()))
}
```

`routes.go` defines the application — which patterns it answers and how:

```go
package main

import (
	"fmt"
	"net/http"
)

func routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", hello)
	return mux
}

func hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Hello, world!")
}
```

Both files belong to the same `main` package, so `main` can call `routes` directly. A handler does not have to be an anonymous function; here it is an ordinary function, `hello`, which is passed to `HandleFunc` by name. The split also makes the application easy to test: the tests call `routes()` and send requests straight to the handler it returns, without starting a server or opening a port.

### Exercise 1.4: Hello World!

*Template: `exercises/part01/01_04_HelloWorld`*

Like so many programming courses, this one starts with a program that says `Hello World!`.

Implement the `routes` function in `routes.go` so that the application answers GET requests to *any* path with the text `Hello World!` — exactly that, without a line break at the end. (`fmt.Fprint` writes exactly what you give it; `fmt.Fprintln` would add a line break.)

Start the server with `go run .` in the exercise folder, open your browser at [http://localhost:8080](http://localhost:8080), and you should see the text "Hello World!". Then try some other address, such as `http://localhost:8080/anything/at/all`. Finally, run the tests with `go test`.

### How the tests work

Exercise 1.4 was the first whose tests call a handler, and almost every exercise from here on is tested the same way. Its tests look roughly like this:

```go
func TestAnyPathSaysHelloWorld(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/some/path", nil)

	routes().ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Errorf("status should be 200, was %d", recorder.Code)
	}
	if recorder.Body.String() != "Hello World!" {
		t.Errorf("body should be %q, was %q", "Hello World!", recorder.Body.String())
	}
}
```

The package [`net/http/httptest`](https://pkg.go.dev/net/http/httptest) provides two things that make testing web applications pleasant. `httptest.NewRequest` creates a request as if it had arrived at the server, and `httptest.NewRecorder` creates a `ResponseWriter` that records everything written to it: the status code, the headers and the body. The test calls the handler's `ServeHTTP` method directly — no server is started, no port is opened, and the test runs in a fraction of a millisecond. Because `routes()` returns an `http.Handler`, the test exercises exactly the same code as a real request would.

When a test fails, `go test` prints the message of the failed check — here, what the status or the body should have been and what it was. Open the test file of each exercise (`routes_test.go`) and read it when you are stuck. Tests are documentation too: they tell you exactly what the application is expected to do. Section 4.5 looks at testing web applications in depth, and from there on you write tests of your own.

### Stopping the server

A server started with `go run .` runs until you stop it. Stop it by pressing **Ctrl+C** in the terminal where it runs. Only one program at a time can listen on a port, so if you start a second server while the first is still running, the second one fails with an error such as `listen tcp :8080: bind: address already in use` (on Windows: `Only one usage of each socket address ... is normally permitted`).

If you have lost track of the terminal where an old server is running, find and stop it from the command line. On Linux and macOS, `lsof` shows the process that listens on port 8080:

```
$ lsof -i :8080
COMMAND    PID   USER   FD   TYPE  DEVICE SIZE/OFF NODE NAME
hello-web 9916   ada    3u  IPv6  0x6580      0t0  TCP *:http-alt (LISTEN)
$ kill 9916
```

On Windows, the same in PowerShell:

```powershell
Get-NetTCPConnection -LocalPort 8080 -State Listen | Select-Object OwningProcess
Stop-Process -Id 9916
```

Here the process ID (PID) was 9916; yours will differ.

### Paths

The pattern `"GET /"` handles requests to every path. Usually an application answers different paths in different ways, and each path gets its own handler. A pattern with any other path than `/` matches *exactly that path*. Below, requests to `/secret` are handled by a function that answers with the text `Kryptos`:

```go
func routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /secret", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Kryptos")
	})
	return mux
}
```

What about requests that no pattern matches, such as `/public`? The `ServeMux` answers them for you with `404 Not Found`. And if the path matches but the method does not — say, a POST request to `/secret` — it answers `405 Method Not Allowed`.

> **The rules of patterns.** A few more rules will be useful later. A pattern that ends in a slash, such as `/static/`, matches the path itself *and every path below it*, such as `/static/style.css`. That is why `/` matches everything. To match only the root path and nothing below it, write `/{$}`. Patterns can also contain *path variables* in curly braces, such as `/books/{id}`; we meet them in Section 2.4. When several patterns match a request, the most specific one wins: if you register both `GET /` and `GET /secret`, requests to `/secret` go to the second handler and everything else to the first. Methods in patterns, path variables and `{$}` were added to `ServeMux` in Go 1.22. Older code and tutorials often check `r.Method` and `r.URL.Path` by hand inside the handler instead; with a modern Go, you do not need to.

### Exercise 1.5: Hello Path

*Template: `exercises/part01/01_05_HelloPath`*

Implement the following in `routes.go`:

- A GET request to the path `/path` returns the text `Correct!`.

Requests to all other paths must be answered with status 404 — which the `ServeMux` does for you, as long as you do not register a pattern that is too broad.

One application can have many paths, each handled by its own handler. Below, the application defines three paths, each of which returns a short text:

```go
func routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /path", path)
	mux.HandleFunc("GET /route", route)
	mux.HandleFunc("GET /trail", trail)
	return mux
}

func path(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Path")
}

func route(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Route")
}

func trail(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Trail")
}
```

### Exercise 1.6: Hello Paths

*Template: `exercises/part01/01_06_HelloPaths`*

Implement the following in `routes.go`:

- A GET request to the path `/hello` returns the text `Hello`.
- A GET request to the path `/paths` returns the text `Paths`.
- A GET request to the root path `/` — and only to it — returns the text `Root`.

Requests to all other paths, such as `/hello/there` or `/nothing`, are answered with status 404. The box "The rules of patterns" above tells how to write a pattern that matches the root path and nothing below it.

### Query parameters

A client can send data to the server in *request parameters*. There are two kinds. *Query parameters* are part of the address; *form values* travel in the body of a POST request, and we meet them in Section 2.2. In this chapter we use query parameters. In the request `http://localhost:8080/secret?is=turnip`, there is a query parameter named `is` whose value is `turnip`.

Query parameters are added to an address by writing a question mark after the path, then the name of the parameter, an equals sign and the value. In Go, the parsed parameters are available from the request's URL: `r.URL.Query()` returns them as a [`url.Values`](https://pkg.go.dev/net/url#Values), and its `Get` method returns the value of one parameter.

The application below greets everyone who makes a request. It handles requests to the path `/hi`, and adds the value of the query parameter `name` to the greeting:

```go
package main

import (
	"fmt"
	"net/http"
)

func routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /hi", greet)
	return mux
}

func greet(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	fmt.Fprint(w, "Hi "+name+", how are you?")
}
```

A request to `http://localhost:8080/hi?name=Ada` now gets the response `Hi Ada, how are you?`.

Parameter values are *URL-encoded*: characters that have a special meaning in addresses, such as spaces, `&` and `=`, as well as all non-ASCII characters, are written as `%` followed by a hexadecimal code. A space can also be written as `+`. So the request `/hi?name=Ada%20Lovelace` greets `Ada Lovelace`. `Get` decodes the value for you.

What if the parameter is missing entirely? Then `Get` returns the empty string, and the application greets nobody: `Hi , how are you?`. Go does not treat a missing parameter as an error — it is up to your handler to decide whether it is one. (If you need to tell a missing parameter apart from an empty one, `r.URL.Query().Has("name")` tells whether it was present.)

> **`r.FormValue`.** You will also see parameters read with `r.FormValue("name")`. For a GET request it returns the same value as `r.URL.Query().Get("name")`, but it also finds parameters sent in the body of a POST request — and when the same name appears in both places, the value in the body wins. We use it with forms in Chapter 2.

### Exercise 1.7: Hello Request Param

*Template: `exercises/part01/01_07_HelloRequestParam`*

Implement the following in `routes.go`:

- A GET request to the path `/hello` returns the text `Hello ` followed by the value of the query parameter `param`. For example, a request to `/hello?param=world` returns `Hello world`.

When there are several parameters, they are separated with `&`. The address below has three parameters, `first`, `second` and `third`, whose values are `1`, `2` and `3`:

```
http://localhost:8080/secret?first=1&second=2&third=3
```

The handler reads each one by name:

```go
func secret(w http.ResponseWriter, r *http.Request) {
	params := r.URL.Query()
	fmt.Fprintf(w, "first: %s, second: %s, third: %s",
		params.Get("first"), params.Get("second"), params.Get("third"))
}
```

Note that `r.URL.Query()` parses the parameters again every time it is called, so when a handler reads several parameters, it is neater to call it once and keep the result in a variable, as above.

### Exercise 1.8: Greeting

*Template: `exercises/part01/01_08_Greeting`*

Implement the following in `routes.go`:

- A GET request to the path `/greet` has the query parameters `name` and `greeting`. The response contains first the greeting and then the name, separated by a comma and a space.

For example, a request to `/greet?greeting=Greetings&name=Earthling` returns the text `Greetings, Earthling`, and a request to `/greet?greeting=Oi&name=Mate` returns `Oi, Mate`. The order of the parameters in the address does not matter.

### All the parameters

Sometimes the names of the parameters are not known in advance. `url.Values` is a map — its type is `map[string][]string` — so you can loop over all the parameters like over any map. The values are slices because a parameter can appear several times in one address (`?tag=go&tag=web`).

There is one catch. Go deliberately iterates over maps in an unpredictable order, so a plain `for name := range params` loop lists the parameters in a different order from one request to the next. To get a stable order, sort the names first. The function `maps.Keys` returns an iterator over a map's keys, and `slices.Sorted` collects the values of an iterator into a sorted slice:

```go
import (
	"fmt"
	"maps"
	"net/http"
	"slices"
)

func names(w http.ResponseWriter, r *http.Request) {
	params := r.URL.Query()
	for _, name := range slices.Sorted(maps.Keys(params)) {
		fmt.Fprintln(w, name)
	}
}
```

A request to `/names?b=1&c=2&a=3` now returns the names `a`, `b` and `c`, each on its own line, always in that order.

There is nothing magical about reading parameters. The server reads the request line, `net/url` splits the part after the question mark at the `&` characters and decodes the names and values — work you could do yourself with the string functions you already know. The libraries simply save you from writing it again in every application.

### Exercise 1.9: Hello Request Params

*Template: `exercises/part01/01_09_HelloRequestParams`*

Implement the following in `routes.go`:

- A GET request to the path `/params` returns the names and values of all the query parameters, one parameter per line in the form `name=value`, sorted by name. If a parameter appears several times, show its first value (which is what `Get` returns). Every line, including the last, ends with a line break.

For example, a request to `/params?hello=world&it=works` returns

```
hello=world
it=works
```

and a request to `/params?tag=go&tag=web` returns the single line `tag=go`.

### Numbers as parameters

Query parameters always arrive as text. If a handler needs a number, it must convert the text, and the conversion can fail: anyone can type `?age=old` into the address bar. The function [`strconv.Atoi`](https://pkg.go.dev/strconv#Atoi) converts a string to an `int` and returns an error if the string is not a valid integer.

When a conversion fails, the request was faulty, and the right answer is the status code `400 Bad Request`. The function `http.Error` writes an error response with a given status code and message. Remember to `return` after calling it — `http.Error` does not stop the handler.

```go
func greetWithAge(w http.ResponseWriter, r *http.Request) {
	params := r.URL.Query()
	name := params.Get("name")

	age, err := strconv.Atoi(params.Get("age"))
	if err != nil {
		http.Error(w, "age must be a whole number", http.StatusBadRequest)
		return
	}

	fmt.Fprintf(w, "Hi %s, you are %d years old. Next year you will be %d.", name, age, age+1)
}
```

A missing parameter is handled by the same check: `Get` returns the empty string, and `strconv.Atoi("")` fails.

In Go, `int` is 64 bits wide on all the 64-bit platforms you are likely to use, so it holds values up to about 9.2 × 10¹⁸. A square overflows only when the number itself is larger than about three billion.

### Exercise 1.10: Square

*Template: `exercises/part01/01_10_Square`*

Implement the following in `routes.go`:

- A GET request to the path `/square` returns the square of the integer in the parameter `num`. For example, a request to `/square?num=12` returns `144`. The value is a number and must be handled as a number.
- If `num` is missing or is not an integer, the response has the status code 400 (Bad Request).

`fmt.Fprint(w, number)` writes a number as text.

### Exercise 1.11: Calculator

*Template: `exercises/part01/01_11_Calculator`*

Implement the following in `routes.go`:

- A GET request to the path `/add` adds the integers in the parameters `first` and `second` and returns the result.
- A GET request to the path `/multiply` multiplies the integers in the parameters `first` and `second` and returns the result.
- If either parameter is missing or is not an integer, the response has the status code 400 (Bad Request).

Both handlers have to read and convert the same two parameters. Consider writing a helper function for that, so that the code is not written twice.

## 1.4 Summary

In this chapter we looked at how the Internet works and at its key concepts: URIs, DNS, HTTP and HTML. We studied what HTTP requests and responses look like, wrote a simple browser and a simple server in Go with nothing but TCP connections, and saw how much work the standard library's `net/http` package takes off our hands. With it we wrote our first web applications: handlers registered for paths in a `ServeMux`, reading query parameters, converting them to numbers and answering faulty requests with an error status. We also met the idea of inversion of control, which runs through the rest of the book.

In the next chapter, our applications start returning real HTML pages built from templates, receive data from forms and store it in a database.

Before moving on, take a moment to reflect. Which part of this chapter was the most difficult, and why? Then write a question that would test whether another reader has understood the difference between a URI's path, its query parameters and its anchor — and answer it.
