# hello-world

This is the smallest complete HyperServe application: one handler, and Ctrl+C
shuts the server down in an orderly way. Start here.

```sh
go run ./examples/hello-world
```

From another terminal:

```sh
curl http://localhost:8080/
# Output: Hello, World from HyperServe!
```
