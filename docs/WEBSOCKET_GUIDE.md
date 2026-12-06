# WebSocket

`github.com/osauer/hyperserve/v2/websocket` implements RFC 6455 for servers
and clients with no external dependency. The
[demo](../examples/websocket-demo/) is a complete server.

## Server

```go
upgrader := websocket.Upgrader{
    AllowedOrigins: []string{"https://app.example.com"},
    MaxMessageSize: 512 << 10,
}

func handle(w http.ResponseWriter, r *http.Request) {
    conn, err := upgrader.Upgrade(w, r, nil)
    if err != nil {
        return
    }
    defer conn.Close()
    // conn.ReadMessage / conn.WriteMessage
}
```

- **Origin is checked by default.** The zero-value upgrader accepts only an
  `Origin` that matches the request's scheme, host and port. The scheme comes
  from `r.TLS`, not from forwarding headers, so behind a TLS-terminating proxy
  you must set `AllowedOrigins` or `CheckOrigin`. Clients that send no
  `Origin`, as most non-browser clients do, also need `CheckOrigin`.
- **The origin check is not authentication.** Authenticate in `BeforeUpgrade`.
- **Messages over 1 MiB are rejected** unless you set `MaxMessageSize`.
- **Middleware around the route must preserve `http.Hijacker`.** HyperServe's
  own middleware does.

## Client

```go
conn, resp, err := websocket.Dial(ctx, "wss://relay.example.com/ws", &websocket.DialOptions{
    HTTPHeader: http.Header{"Authorization": {"Bearer " + token}},
})
if err != nil {
    return err // resp is non-nil when the peer answered with HTTP.
}
defer conn.Close()

err = conn.Write(ctx, websocket.TextMessage, []byte("online"))
messageType, payload, err := conn.Read(ctx)
```

- **Cancelling a `Read` or `Write` context closes the connection**, because a
  frame may be half sent.
- **One reader and one writer** may run at the same time, no more.
- **Set either `HTTPClient` or `NetDialer`/`TLSConfig`, not both.** With
  `HTTPClient`, its transport owns dialing, TLS and proxies, and its `Timeout`
  bounds only the opening handshake.
- **Compression is not supported**, and reconnection is yours to implement.
