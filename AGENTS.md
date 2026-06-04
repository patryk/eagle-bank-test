# Agent Guide — Eagle Bank REST API

This document contains key context for AI coding assistants working on this project.

## Project Overview

Go-based REST API for a fictional bank. Uses PostgreSQL, standard library HTTP routing, JWT auth, and bcrypt password hashing. Implements user/accounts/transactions management per the provided OpenAPI specification.

## Quick Reference

| Build | `mage test` (unit) / `mage testintegration` (integration) |
| Run | `mage up` (docker-compose + server) / `mage down` |
| Test DB | `docker-compose up -d` |
| CI | GitHub Actions (`.github/workflows/ci.yml`) |

## Architecture Decisions

- **Flat structure**: No service/repository layers. Handlers call `Store` methods directly.
- **Store interface** (`internal/store.go`): Enables testable handlers with hand-rolled mocks (`internal/helpers_test.go`).
- **Standard library routing**: Go 1.22+ `http.ServeMux` with path parameters. No external router.
- **SQL constants**: All queries in `const` blocks at the top of `internal/db.go`.
- **Soft deletes**: `users` and `accounts` use `deleted` column. `UPDATE ... SET deleted = TRUE` instead of `DELETE`.
- **Database triggers**: `BEFORE DELETE` triggers on `users`, `accounts`, and `transactions`, plus `BEFORE UPDATE` on `transactions`, prevent SQL-level mutation.
- **Currency immutability**: Account currency never changes after creation. Transactions must match account currency.

## Working on the Code

### Adding a new endpoint
1. Add handler method to the appropriate `internal/handlers_*.go` file
2. Add route in `cmd/main/main.go` (public) or wrap with `AuthMiddleware` (protected)
3. Add unit test in `internal/handlers_test.go` using `mockStore` from `helpers_test.go`
4. Run `go build ./... && go test ./... -count=1`

### Adding database logic
1. Add/modify SQL query `const` in `internal/db.go`
2. Update the `Store` interface in `internal/store.go`
3. Run `go build ./...` — if you added a `Store` method, update `mockStore` in `helpers_test.go`

### Adding migrations
- Create a new file in `migrations/` (do not modify already-applied migrations)
- Use `goose` up/down syntax with `+goose Up` / `+goose Down`

## Rules

- Never inline SQL inside methods
- Never use `DELETE FROM users/accounts` — use soft deletes (`UPDATE ... SET deleted = TRUE`)
- Never modify existing applied migrations
- Always filter `users` and `accounts` by `deleted = FALSE`
- Always validate transaction currency matches account currency
- Always return `BadRequestErrorResponse` for field-level validation errors
