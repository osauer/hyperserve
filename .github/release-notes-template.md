HyperServe __VERSION__ is a Go server library on `net/http` for services that people and AI agents both use: web pages, a JSON API and MCP tools behind one authentication layer and one shutdown.

## What's new in __VERSION__

__HIGHLIGHTS__

## Install or upgrade

~~~sh
go get github.com/osauer/hyperserve/v2@__VERSION__
go install github.com/osauer/hyperserve/v2/cmd/hyperserve-init@__VERSION__
~~~

Canonical imports:

~~~go
github.com/osauer/hyperserve/v2
github.com/osauer/hyperserve/v2/auth
github.com/osauer/hyperserve/v2/jsonrpc
github.com/osauer/hyperserve/v2/mcp
github.com/osauer/hyperserve/v2/mcp/builtin
github.com/osauer/hyperserve/v2/ratelimit
github.com/osauer/hyperserve/v2/sse
github.com/osauer/hyperserve/v2/websocket
~~~

Only the latest stable release receives bug fixes and security updates.

See the [README](https://github.com/osauer/hyperserve#readme),
[upgrade notes](https://github.com/osauer/hyperserve/blob/__VERSION__/docs/MIGRATING.md),
[v2.0.x migration guide](https://github.com/osauer/hyperserve/blob/v2.3.0/docs/MIGRATING_V2_1.md),
[API stability policy](https://github.com/osauer/hyperserve/blob/main/docs/API_STABILITY.md),
and [production guide](https://github.com/osauer/hyperserve/blob/__VERSION__/docs/PRODUCTION.md).
