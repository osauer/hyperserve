# Review guide

HyperServe is a public Go library: applications build their HTTP and MCP
servers on it. A review weighs a change by what it does to those applications.
The rules live in [CLAUDE.md](CLAUDE.md), [ARCHITECTURE.md](ARCHITECTURE.md)
and [API stability](docs/API_STABILITY.md); this page says what to look for.

## Important

- A transport that ignores cancellation, or a request whose size, time or
  nesting is unbounded.
- Authentication or authorization scope widened, or a principal reaching a
  route or tool it was not granted.
- File access that can leave its confined root.
- Lifecycle the library takes from the application: signals, the root
  context, process exit.
- A public API change without updated docs, examples and scaffold, or one
  that breaks a consumer outside a major version.
- A new direct dependency, or an optional builtin or rate limiting imported
  by the root package.
- Behaviour claimed in docs or a test name that no test exercises.

## How to report

- Every claim about behaviour cites the file and line that shows it, and says
  whether you observed it in a test run or concluded it from the source.
- When a defect is a pattern, list the other places it occurs.
- At most five style nits, after the findings that matter.

## Skip

`CHANGELOG.md` history, ADR text, generated files, and anything `make check`
already enforces (formatting, vet, staticcheck, govulncheck, architecture and
example gates).
