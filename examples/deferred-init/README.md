# deferred-init

This example keeps liveness separate from traffic readiness while a slow
startup task runs. Use it when a server must answer health probes before it is
ready for traffic.

```sh
go run ./examples/deferred-init
```

From another terminal while it starts:

```sh
curl -i http://localhost:9080/healthz/     # 200 immediately
curl -i http://localhost:9080/readyz/      # 503, then 200 after about 3 seconds
curl -i http://localhost:8080/api/users    # 503, then the JSON response
```
