# htmx-dynamic

A minimal server-rendered page that returns HTML partials in response to
HTMX-triggered requests. Use it when rendering and state should stay on the
server.

```sh
cd examples/htmx-dynamic
go run .
```

Open <http://localhost:8080> and click the button. HTMX issues a
`GET /dynamic-content`; the server returns a fragment with the current server
time.

Note: Run it from this directory; templates and static files are loaded from relative paths.
