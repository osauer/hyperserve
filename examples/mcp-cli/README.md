# mcp-cli

Despite the directory name, this is an MCP server, not a client. It shows how
an application can translate its own command-line flags into HyperServe
options. HyperServe itself does not parse flags.

```sh
go run ./examples/mcp-cli --mcp-dev
```

`curl http://localhost:8080/` reports that MCP is enabled in developer mode;
without the flag it reports that MCP is not enabled. The other flags are
`--mcp-observability`, `--mcp-transport=http|stdio` and `--port`.

Note: Do not expose the development preset on an untrusted network.
