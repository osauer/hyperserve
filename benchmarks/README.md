# Benchmarks

These compare two revisions on one machine. They are not capacity figures, and
the documentation makes no speed claim against other frameworks.

```sh
go test -run '^$' -bench . -benchmem -count=10 . > before.txt
# switch to the candidate revision
go test -run '^$' -bench . -benchmem -count=10 . > after.txt
benchstat before.txt after.txt
```

The same works for `./ratelimit`, `./mcp`, `./websocket` and `./mcp/builtin`.

`make benchmark-load` runs two loopback HTTP profiles, a minimal handler and
one with security headers and bearer authentication, and writes results with
the commit, Go version and platform to `benchmarks/results/` (ignored by Git).
It needs `go`, `git` and `curl`.

| Variable | Default | Meaning |
|---|---:|---|
| `BENCH_DURATION` | `5s` | Time per profile |
| `BENCH_THREADS` | `4` | `GOMAXPROCS` |
| `BENCH_CONNECTIONS` | `32` | Concurrent request workers |
| `BENCH_PORT` | `18080` | Loopback port |
| `BENCH_RESULTS_DIR` | timestamped directory | Output location |

Compare runs only when their recorded environment matches. Name a workload and
a measured regression before adding caching, pooling or a new knob.
