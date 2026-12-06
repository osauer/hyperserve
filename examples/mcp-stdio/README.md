# mcp-stdio

A standalone MCP server that communicates via stdio for hosts such as Claude
Desktop. It offers a calculator and read-only file
tools confined to a sandbox directory.

```sh
go build -o hyperserve-mcp-stdio ./examples/mcp-stdio

# Or install
go install github.com/osauer/hyperserve/v2/examples/mcp-stdio@v2.3.0
```

```sh
echo '{"jsonrpc":"2.0","id":1,"method":"tools/list"}' | ./hyperserve-mcp-stdio | jq
```

The reply lists `mcp__hyperserve__calculator`, `mcp__hyperserve__read_file`
and `mcp__hyperserve__list_directory`.

Note: The sandbox defaults to `~/.hyperserve-mcp/sandbox`, with two sample files; pass `-sandbox <path>` to choose another.

Note: Older clients may need `-protocol-version 2025-06-18`.
