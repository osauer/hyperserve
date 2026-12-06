# Contributing

Keep changes focused, keep standard-library handler shapes, and prove public
behaviour at the boundary that changed. Read [Architecture](ARCHITECTURE.md)
first.

## Setup

```sh
git clone https://github.com/osauer/hyperserve.git
cd hyperserve
go install honnef.co/go/tools/cmd/staticcheck@v0.8.2
go install golang.org/x/vuln/cmd/govulncheck@v1.7.0
make check
```

`go.mod` records the required Go version, currently 1.27.4. `make help` lists
every target.

## Before a pull request

1. Branch from `main`; one concern per branch.
2. Add tests for the behaviour you changed.
3. Update documentation and examples when the public surface changes.
4. Run `make test`, which runs the check gate and then the unit tests. For a
   public API, protocol, concurrency or lifecycle
   change, also run `make test-race` and `make fuzz-smoke`.
5. Write an imperative commit subject of at most 72 characters, and say why in
   the body when the reason is not obvious.

A change to an exported API needs a throwaway consumer module that proves it,
in addition to repository tests. Never commit a local `replace` as evidence.

A change that contradicts an accepted decision record adds a new record that
supersedes it. Do not edit the old one.

## Releases

Publication requires an explicit instruction from the owner.

1. `make changelog-stub RELEASE_VERSION=v2.Y.Z`, then fill in the entry.
2. Set `targetVersion` in `internal/scaffold/generator.go` and the version in
   the install commands (`grep -rn 'v2\.' --include='*.md' --include='*.html' .`).
3. Commit and push to `main`.
4. `make release RELEASE_VERSION=v2.Y.Z`. It needs the `gh` CLI and a clean
   tree equal to `origin/main`. It waits for CI on that exact commit, tags it
   and publishes the GitHub release. A breaking release puts the
warning, the migration guide and the rollback pin before any upgrade command.

A local build does not prove publication. Afterwards, install
`hyperserve-init` at the new tag into an empty module cache and build the
application it generates, with no `replace`.

Tags are never moved. If the tag was pushed but the GitHub release failed,
check that the local and remote tags resolve to the same commit, then run only
`make release-publish RELEASE_VERSION=v2.Y.Z`.

## Issues

Open a [GitHub issue](https://github.com/osauer/hyperserve/issues) with the Go
version, operating system, a minimal reproduction, and expected versus actual
behaviour. Report security problems privately; see [SECURITY.md](SECURITY.md).
