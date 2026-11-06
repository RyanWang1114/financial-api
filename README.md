# Financial API learning project

A Go and Gin project for learning HTTP routing, JSON responses, and request parameters. The runnable server has two demonstration endpoints. An unfinished user-account experiment is preserved under `experiments/auth/`.

## Run locally

Install Go 1.25.5 or newer, then run these commands from the repository root.

```sh
go mod download
go run .
```

The server listens on port `8081`. Open either URL in a browser, or use the examples below.

| Request | JSON response |
| --- | --- |
| `GET http://localhost:8081/ping` | `{"message":"pong"}` |
| `GET http://localhost:8081/hello/Ryan` | `{"message":"Hello Ryan"}` |

```sh
curl http://localhost:8081/ping
curl http://localhost:8081/hello/Ryan
```

In Windows PowerShell, use `curl.exe` for those commands. Press Ctrl+C in the server terminal to stop it. The greeting also accepts the original `?name=` query parameter as an override.

## Check the code

```sh
go test ./...
go build ./...
```

The HTTP tests check the health response, the greeting's path parameter, and its existing query override.

## Project layout

```text
main.go              Gin router and server entry point
main_test.go         HTTP handler tests
go.mod / go.sum      Dependencies
docs/                Original routing tutorial notes
experiments/auth/    Unfinished registration and login drafts
```

## Authentication experiment

The draft controller explores request validation, bcrypt password hashing, and database-backed registration and login. Its model and database connection files are unfinished. The draft uses `.go.txt` filenames so that it remains available to read while the working server can build on its own.

The current application implements the two endpoints listed above. Financial transactions, persistence, and account sessions remain future work.
