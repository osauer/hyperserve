# websocket-demo

A WebSocket echo server whose route remains an ordinary HTTP handler. Use it
as a starting point for a browser client on the same origin.

```sh
go run ./examples/websocket-demo
```

Then open <http://localhost:8080>. The embedded page connects to the same
origin, sends text, and displays the echoed response.

Note: Messages are limited to 512 KiB. For a cross-origin browser client, set `AllowedOrigins` to an explicit allowlist; see the [WebSocket guide](../../docs/WEBSOCKET_GUIDE.md).
