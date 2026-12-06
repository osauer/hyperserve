# catalogue

One in-memory collection is exposed through HTML, a JSON API, an MCP search
tool, and authenticated SSE. Use it to see one application serve several
interfaces from the same data.

```sh
go run ./examples/catalogue
```

Open http://127.0.0.1:8080, choose **Add a sample note**, and search its
filename. The JSON API reads the same collection:

```sh
curl -H 'Authorization: Bearer catalogue-demo' \
  http://127.0.0.1:8080/api/documents
```

Note: This teaching app uses the public token `catalogue-demo`; keep it on loopback. Startup rejects a non-loopback address.

Note: Storage is process-local and clears on restart. [policy.json](policy.json) sets the limits: 10 MiB per file, 50 MiB of file content in total, 100 documents.
