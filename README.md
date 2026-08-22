# srev-cli

A small Go CLI for reversing text. By default it reverses runes; `--mode words` reverses the order of whitespace-separated words.

```sh
go run . alpha-beta --mode words
```

The command joins positional arguments with single spaces, so quote input when spacing matters.

Run the tests with `go test ./...`.
