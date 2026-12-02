# go-net-http-file-transfer

## API docs (Swagger)

With the server running, open `http://localhost:8080/swagger/index.html`.

After changing handler annotations, regenerate the spec:

```sh
go install github.com/swaggo/swag/cmd/swag@latest
swag init -g main.go -o docs
```

## Initial administrator

On startup, the application checks whether an administrator account exists. If
none exists, it prompts in the terminal for an email address and a password of
at least eight characters. Password input is hidden. The same setup runs with
`go run .` and `air`. Start it from an interactive terminal; startup stops with
an error if no administrator exists and standard input is not a terminal.
