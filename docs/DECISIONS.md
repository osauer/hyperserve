# Decision history

[ADR-0019](0019-v2-maintenance.md) is the current integration contract.
The earlier records below preserve the decisions made at their dates; they
are not installation guides or current API references.

- [0001-minimal-external-dependencies](0001-minimal-external-dependencies.md)
- [0002-functional-options-pattern](0002-functional-options-pattern.md)
- [0003-layered-middleware-architecture](0003-layered-middleware-architecture.md)
- [0004-configuration-precedence-hierarchy](0004-configuration-precedence-hierarchy.md)
- [0005-separate-health-check-server](0005-separate-health-check-server.md)
- [0006-go-minimum-version](0006-go-minimum-version.md)
- [0007-template-system-integration](0007-template-system-integration.md)
- [0008-graceful-shutdown-design](0008-graceful-shutdown-design.md)
- [0009-single-package-architecture](0009-single-package-architecture.md)
- [0010-server-sent-events-support](0010-server-sent-events-support.md)
- [0011-mcp-protocol-support](0011-mcp-protocol-support.md)
- [0012-mcp-streamable-http-2026](0012-mcp-streamable-http-2026.md)
- [0013-explicit-configuration-binding](0013-explicit-configuration-binding.md)
- [0014-root-package-and-concern-subpackages](0014-root-package-and-concern-subpackages.md)
- [0015-single-current-release](0015-single-current-release.md)
- [0016-sse-writer](0016-sse-writer.md)

- [0017-v3-integrated-server](0017-v3-integrated-server.md) — integration retained; proposed module path superseded by ADR-0019.

- [0018-single-owner-module](0018-single-owner-module.md) — catalogue retained; module and version policy superseded by ADR-0019.

- [0020-tls-hardening](0020-tls-hardening.md) — TLS 1.3 only, post-quantum key exchange in every mode, certificate key check.

- [0021-hsts-ready-hooks-health](0021-hsts-ready-hooks-health.md) — host-only HSTS, OnReady hooks run without deferred init, `/healthz/` documented as an alias of `/livez/`.
