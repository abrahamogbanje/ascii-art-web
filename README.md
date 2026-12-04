# ascii-art-web

A small web app, written in Go, that turns text into ASCII art in the browser. A Go HTTP server renders an HTML form, takes the submitted text and a banner style, and returns the result on the same page.

Built as part of the 01-edu / Learn2Earn curriculum to practise the client-server request cycle with only the Go standard library (`net/http`, `html/template`).

## Features

- Three banner styles: `standard`, `shadow` and `thinkertoy` (stored in `banner/`)
- HTML form with a text box and banner radio buttons, rendered from `templates/index.html`
- Input validation with proper HTTP status codes instead of crashes
- Unit tests for the handlers and helpers
- No third-party dependencies

## Routes

| Route | Method | What it does |
|-------|--------|--------------|
| `/` | GET | Serves the form |
| `/ascii-art` | POST | Reads `text` and `banner`, returns the form with the ASCII art |

| Status | When |
|--------|------|
| 400 Bad Request | Empty text, or text with unsupported characters |
| 404 Not Found | Unknown banner, or any path other than `/` |
| 405 Method Not Allowed | Wrong HTTP method for the route |
| 500 Internal Server Error | Template or banner file cannot be loaded |

## Run it

Requires Go 1.22 or newer.

```bash
git clone https://github.com/abrahamogbanje/ascii-art-web.git
cd ascii-art-web
go run .
```

Then open http://localhost:8080/.

To use another port, set `PORT` including the leading colon, for example `PORT=:9000 go run .`. (The startup message always prints 8080, whatever port is actually used.)

## Run the tests

```bash
go test ./...
```

## Project layout

```text
main.go            Starts the server and registers the two routes
helper/            Handlers, input validation, banner loading and ASCII rendering
banner/            The three banner files
templates/         index.html (the form and result)
```

## What I learned

- How a browser form becomes an HTTP request, and how a handler reads it with `r.FormValue`
- Choosing correct status codes for bad input, missing resources and wrong methods
- Rendering HTML safely with `html/template`
- Testing HTTP handlers without starting a real server
