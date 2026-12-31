# Go tutorial for beginners: sitecheck

Companion repo for the Elite Dev News video "Golang Tutorial for Beginners".

Video: https://youtu.be/hZAPbq9zLMM

`sitecheck` is a tiny command-line tool. You give it a text file with one URL
per line, it checks every site at the same time and tells you which ones are up,
which are down, and how long each one took:

```
$ ./sitecheck urls.txt
UP    200                     0ms  http://127.0.0.1:18401/fast
UP    200                   802ms  http://127.0.0.1:18401/slow
UP    200                   601ms  http://127.0.0.1:18401/medium
DOWN  500                     1ms  http://127.0.0.1:18401/broken
DOWN  timeout              2000ms  http://127.0.0.1:18401/hang
DOWN  connection refused      0ms  http://127.0.0.1:18405/
3 up, 3 down in 2.00s
```

It is about 150 lines of Go, standard library only (no `go get`), in three files:

- `main.go`: flags, reading the file, printing the report, exit codes
- `check.go`: the `Result` struct and its methods, the URL-file parser,
  one HTTP check with a timeout, and the concurrent `checkAll`
- `check_test.go`: table-driven tests with `httptest` servers (no internet needed)

## Video

| Time | Chapter | Code |
|---|---|---|
| 1:05 | Install and first program | `go.mod`, `go run .`, `go build` |
| 3:15 | Variables, types and the strict compiler | |
| 5:07 | Slices, maps and reading a file | `check.go`: `parseURLs`, `readURLs` |
| 6:49 | Structs, methods and errors | `check.go`: `Result`, `Up`, `String`, `reason` |
| 8:21 | HTTP and timeouts | `check.go`: `check`, `main.go`: `http.Client{Timeout: ...}` |
| 10:02 | Goroutines and WaitGroup | `check.go`: `checkAll` |
| 13:01 | Tests and one binary | `check_test.go`, cross-compiling |

## You need

Go **1.27.5** or newer, from https://go.dev/dl/.

```bash
go version   # go version go1.27.5 linux/amd64
```

## Run it

```bash
go run . urls.example.txt              # check the sites in the example file
go run . -seq urls.example.txt         # one site at a time, to compare the time
go run . -timeout 500ms urls.example.txt
```

`urls.example.txt` lists a few public sites, so this one needs the internet.
Blank lines and lines starting with `#` are skipped.

Exit codes: `0` all sites up, `1` at least one site down, `2` usage error or
the URL file could not be read.

## Build, test, cross-compile

```bash
go build -o sitecheck .     # one binary, nothing else to install
go test ./...               # the tests start their own local servers
go test -race ./...         # same tests with the race detector
go vet ./...
gofmt -l .                  # prints nothing when the code is formatted

GOOS=windows GOARCH=amd64 go build -o sitecheck.exe .   # Windows
GOOS=darwin GOARCH=arm64 go build -o sitecheck-mac .    # Apple Silicon Mac
GOOS=linux GOARCH=arm64 go build -o sitecheck-arm .     # 64-bit ARM Linux
```

Plain `go build` names the binary after the last part of the module path
(`golang-tutorial-for-beginners`), which is why the commands above use `-o sitecheck`.

## How it works

- `checkAll` starts one goroutine per URL with `sync.WaitGroup.Go` (new in
  Go 1.25) and waits for all of them. Each goroutine writes only its own slot of
  the results slice, so the report keeps the order of the file and no lock is
  needed. `-seq` checks the sites one after another instead.
- The `http.Client` always has a timeout (`-timeout`, default 2s). The default
  `http.Get` has none and can wait forever on a server that never answers.
- A site is UP when it answers with a code below 400. Errors are shortened to
  `timeout` or `connection refused` with `errors.As` and `errors.Is`.

## License

MIT, see [LICENSE](LICENSE).
