# ADR-0021: Host-only HSTS, OnReady hooks on every Run, and health endpoint names

Status: Accepted

Decision: Oliver, 2026-12-06 13:38 CET, after a review of the production
guide found three places where it described a trap instead of the code
avoiding it. The HSTS value was the owner's choice among three options; the
other two were decided in the same session.

## Context

- `SecureWeb` (`HeadersMiddleware`) sent
  `Strict-Transport-Security: max-age=63072000; includeSubDomains; preload`
  whenever HyperServe terminated TLS. `includeSubDomains` makes browsers that
  visit the host refuse plain HTTP on every subdomain for two years, and the
  `preload` token lets anyone submit the domain to the list built into
  browsers, which takes months to leave. A library cannot know whether every
  subdomain of its host serves HTTPS. Generated projects use these headers.
  The only way out was to drop `SecureWeb` and lose its other headers.
- `WithOnReady` hooks ran only when `WithDeferredInit` was also set. Without
  it, `Run` marked the server ready at once and the hooks never ran, with no
  error or log line. The guide documented the gap in one sentence.
- `/healthz/` and `/livez/` both report whether the server is running
  (`handlers.go`), yet the guide's table described them as different checks.

## Decision

1. With TLS on, `SecureWeb` sends `max-age=63072000` and nothing else. A
   service that wants `includeSubDomains` or `preload` sets the header in its
   own middleware registered after `SecureWeb`, which overrides it. No option
   is added: the stronger value is a fact about the whole domain that only the
   application can state, and one line of middleware states it.
2. When `WithOnReady` hooks are set without `WithDeferredInit`, `Run` uses a
   no-op deferred step, so the hooks go through the same path: they run after
   the listener is active, application routes answer `503` until they
   succeed, and a failing hook stops the server unless
   `WithDeferredInitStopOnFailure(false)` is set. Under the MCP stdio
   transport the hooks are still ignored, now with the same warning as
   deferred initialization. `Handler()` is unchanged: it never ran either.
3. `/healthz/` stays an alias of `/livez/`. The guide says so and names
   `/livez/` for liveness probes and `/readyz/` for readiness probes. No route
   is renamed or removed.

## Consequences

- What still bounds the risk after the HSTS change: browsers that saw the old
  header keep enforcing it for its two-year lifetime, and a domain already on
  the preload list stays there until its owner asks to leave. The worst case
  is a site that relied on the old default silently losing subdomain and
  preload coverage for new visitors after it upgrades; the upgrade notes must
  say so and show the middleware line.
- An application that set `WithOnReady` without `WithDeferredInit` now runs
  its hooks for the first time. A hook that fails stops the server by
  default, and application routes answer `503` while the hooks run. The
  upgrade notes must say so.
- Both behaviour changes ship in the next v2 release as corrections of
  documented behaviour. Readiness, health endpoints and imports are otherwise
  unchanged.
