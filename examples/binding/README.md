# binding

Three endpoints accept the same JSON payload and return the same 400 response
on validation failure. Use it to compare `JSONEcho`, `JSONHandler` and manual
`BindJSON`.

```sh
go run ./examples/binding
```

From another terminal:

```sh
curl -s -X POST localhost:8080/users \
     -H 'Content-Type: application/json' \
     -d '{"name":"Ada","email":"Ada@Example.com","age":36,"role":"admin"}'
```

The response carries an assigned `id` and the email in lower case. Change
`age` to 12 and the server returns 400 naming the failed field.
