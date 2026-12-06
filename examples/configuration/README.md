# configuration

When the same server field appears in a JSON file, the environment and a
functional option, which value wins? Server options apply from left to right;
later options win.

```sh
go run ./examples/configuration
```

The address is `:8084` in a file, `:8085` through `HS_PORT` and `:8086` as an
option. The program prints the result and exits:

```text
After defaults, file, and environment:
  address: :8085

After the application-owned address option:
  address: :8086
  /api gate: 10 requests/second, burst 20
```
