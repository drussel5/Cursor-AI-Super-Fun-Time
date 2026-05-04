# AGENTS.md

## Cursor Cloud specific instructions

This repository is a Go-based Bookmark Manager API using the standard library (`net/http`) and SQLite (`modernc.org/sqlite`, pure Go).

### Environment

- **Go 1.22+** (may auto-upgrade toolchain to 1.25+ for modernc.org/sqlite)
- **Python 3.12** at `/usr/bin/python3`
- **Git 2.43**

### Project Structure

```
cmd/api/main.go         → entrypoint, wiring
internal/model/         → data structs
internal/repository/    → SQLite queries
internal/service/       → business logic, validation
internal/handler/       → HTTP handlers, middleware
```

### Common Commands

| Action | Command |
|--------|---------|
| Build | `go build ./...` |
| Run | `go run ./cmd/api/` |
| Lint | `go vet ./...` |
| Deps | `go mod tidy` |

### Dev Notes

- The server runs on `:8080` by default (override with `PORT` env var).
- SQLite database file defaults to `bookmarks.db` in the working directory (override with `DB_PATH` env var).
- The `bookmarks.db` file is gitignored; the schema auto-creates on startup.
- Go 1.22's method-based routing is used (`GET /bookmarks/{id}`), so Go 1.22+ is required.
