# json-api

This example puts method-aware routes, bounded JSON input, validation, error
responses, and concurrent in-memory state into one small TODO API. Use it as a
pattern for a CRUD API.

```sh
go run ./examples/json-api
```

Try one write and one read:

```sh
curl -sS -X POST http://localhost:8080/todos \
  -H 'Content-Type: application/json' \
  -d '{"title":"Buy groceries"}'

curl -sS http://localhost:8080/todos
```

The first returns the new todo with status 201; the second lists it together
with three seeded todos.
