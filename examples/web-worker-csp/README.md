# web-worker-csp

HyperServe's browser-header middleware blocks `blob:` worker sources by
default. This example opts into them for an application that deliberately
creates Web Workers from blob URLs.

```sh
go run ./examples/web-worker-csp
```

Open <http://localhost:8080> and click **Test Web Worker**; the page reports
that the worker ran. The response's `Content-Security-Policy` header contains
`worker-src 'self' blob:`.

Note: Leave the option off unless the application needs blob-backed workers. It widens the set of script execution sources allowed by the browser policy.
