# htmx-stream

An HTMX page receiving a random number every 100 ms over Server-Sent Events.
Use it to see `sse.NewWriter` stream events to a browser.

```sh
cd examples/htmx-stream
go run .
```

Open <http://localhost:8080>; the box updates with every event. Closing the
tab cancels the request and stops the handler. `curl -N
http://localhost:8080/numbers/stream` shows the raw events.

Note: Run it from this directory. The page loads the HTMX SSE extension from unpkg.com, so the browser needs internet access.
