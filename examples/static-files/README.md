# static-files

This example serves a selected asset directory at `/` and keeps a normal JSON
handler at `/api/status`. Use it when one server delivers a site and its API.

```sh
cd examples/static-files
go run .
```

Try the page, the API, and one response header:

```sh
curl http://localhost:8080/
curl http://localhost:8080/api/status   # {"status":"ok"}
curl -I http://localhost:8080/index.html | grep X-Content-Type-Options   # nosniff
```

Note: The paths are relative to this example directory; startup fails if the configured root is unavailable.
