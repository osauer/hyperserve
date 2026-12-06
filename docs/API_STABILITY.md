# API and release policy

HyperServe follows semantic versioning. The module is
`github.com/osauer/hyperserve/v2` and the current release is `v2.3.1`. See the
[upgrade notes](MIGRATING.md) and [ADR-0019](0019-v2-maintenance.md).

## Versions

- Patch releases fix defects without deliberately breaking the public contract.
- Minor releases add backward-compatible functionality.
- Breaking public API or behavior changes require a new major version, a
  matching Go module suffix, and migration instructions.

Two recorded exceptions, both released as corrections within the v2 line:

- `v2.3.0` refuses TLS 1.2 clients and weak certificate keys
  ([ADR-0020](0020-tls-hardening.md); owner's decision, 2026-12-05 12:52 CET).
- `v2.3.1` sends HSTS for the serving host only and runs `WithOnReady` hooks
  without `WithDeferredInit`
  ([ADR-0021](0021-hsts-ready-hooks-health.md); owner's decision,
  2026-12-06 14:05 CET).

Only the current release receives fixes. Old tags stay available for
reproducible builds.

## What is covered

- Exported Go APIs of the [public packages](../ARCHITECTURE.md#public-package-graph)
  and their documented behavior.
- The Go version in `go.mod`. Raising it is a migration step for consumers.

Not covered: `internal`, examples, benchmarks and generated project layouts.

## Ownership contracts

- Construction is deterministic unless the application explicitly binds files
  or environment.
- The application owns signals, root context, data and authorization.
- `Run(ctx)` follows application cancellation; handlers follow request context.
- Authentication and discovery visibility do not grant resource authorization.
- Rate-limit policy belongs to the application; default identity does not
  trust forwarding headers.

Changing one of these requires an ADR and tests at the affected boundary.

The proprietary routed-SSE transport is retained, deprecated and disabled by
default. It is separate from current MCP Streamable HTTP and ordinary HTTP SSE.
