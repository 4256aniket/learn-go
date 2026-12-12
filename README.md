# Learn Go by doing

20 small, runnable lessons. Each folder covers one concept. Every `main.go` has
explanations in its comments, and at the bottom a **TRY THIS** list of exercises.

## Setup (one time)

```bash
# Debian/Ubuntu: the distro package works, but it is often an older version
sudo apt install golang-go

# Or get the latest from https://go.dev/dl and then:
sudo rm -rf /usr/local/go && sudo tar -C /usr/local -xzf go1.*.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.zshrc && source ~/.zshrc

go version   # check it worked (you need 1.24 or newer)
```

## How to use a lesson

From this `learn-go` folder:

```bash
go run ./01-hello-packages      # run a lesson
go test ./20-testing            # lesson 20 is run with tests
go vet ./...                    # check every lesson for common mistakes
```

Then:

1. Read `main.go` from top to bottom. The comments are the lesson.
2. Run it and match each line of output to the code that printed it.
3. Do the **TRY THIS** exercises at the bottom: change code, predict the result, then run it.
4. Break things on purpose. Go's compiler errors are short and clear, and reading them is part of learning.

Two lessons "fail" on purpose:

- **13** ends with an unrecovered `panic` to show what a crash looks like (exit status 2).
- **20** has a failing test: `FizzBuzz` has a bug for you to find and fix.

## Lessons

| #  | Folder                  | What you learn                                              |
|----|-------------------------|-------------------------------------------------------------|
| 01 | `01-hello-packages`     | Program structure, `package main`, imports, `fmt`           |
| 02 | `02-variables-types`    | `var`, `:=`, basic types, zero values, conversions          |
| 03 | `03-constants-iota`     | `const`, untyped constants, `iota` enums                    |
| 04 | `04-control-flow`       | `if`, `for` (Go's only loop), `switch`, labels              |
| 05 | `05-functions`          | Multiple returns, variadic, closures, functions as values   |
| 06 | `06-arrays-slices`      | Arrays vs slices, `len`/`cap`, `append`, shared memory      |
| 07 | `07-maps`               | Create, read, "comma ok", delete, iterate, sets             |
| 08 | `08-strings-runes`      | Bytes vs runes, UTF-8, `strings` package, `strings.Builder` |
| 09 | `09-structs-methods`    | Structs, methods, value vs pointer receivers, embedding     |
| 10 | `10-pointers`           | `&`, `*`, when to use pointers, `nil`                       |
| 11 | `11-interfaces`         | Implicit interfaces, type assertions, type switches         |
| 12 | `12-errors`             | `error` values, wrapping, `errors.Is` / `errors.As`         |
| 13 | `13-defer-panic-recover`| `defer` order, `panic`, `recover`                           |
| 14 | `14-generics`           | Type parameters, constraints, generic types                 |
| 15 | `15-goroutines`         | `go` keyword, `sync.WaitGroup`                              |
| 16 | `16-channels-select`    | Channels, buffering, `close`, `range`, `select`, timeouts   |
| 17 | `17-sync`               | Race conditions, `Mutex`, `RWMutex`, `Once`, atomics        |
| 18 | `18-context`            | Cancellation and timeouts with `context`                    |
| 19 | `19-packages-modules`   | Your own package, exported vs unexported names, `go.mod`    |
| 20 | `20-testing`            | Table-driven tests, benchmarks, `go test`                   |

Lessons 01–10 are the language core. 11–14 are Go's type system and error style.
15–18 are concurrency, which is what Go is best known for. 19–20 are how real projects are organised.

## Useful commands

```bash
go fmt ./...            # format all code the standard way
go doc fmt.Println      # read docs for anything in the terminal
go run -race ./17-sync  # detect data races (try it on lesson 17)
```
