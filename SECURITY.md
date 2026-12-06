# Security policy

Only the latest release receives security fixes. There are no backports; older
tags stay available for reproducible builds.

## Reporting a vulnerability

Email **oliver.sauer@gmail.com**. Do not open a public issue. Include:

- the affected tag or commit;
- reproduction steps or a proof of concept;
- the kind of issue, such as authentication bypass, path traversal or denial
  of service.

You get an acknowledgment within 7 days and a fix or mitigation within 90
days, faster if the issue is being exploited. Disclosure is coordinated
through a GitHub Security Advisory, with a CVE where one applies.

## Scope

Every public package, configuration and the scaffold are in scope.

The server leaves authorization and trusted-proxy policy to the application.
A bypass in HyperServe's own authentication middleware, proxy-chain parser,
protocol validation or default-deny behaviour is still in scope.

Normally out of scope: findings that need write access to the operator's
machine, lack a concrete reproduction, or affect only forks and older tags.
